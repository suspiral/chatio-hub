package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"chatio-hub/backend/internal/model"
	"chatio-hub/backend/internal/storage"
)

var (
	ErrNotFound                    = errors.New("not found")
	ErrConversationNotAIControlled = errors.New("conversation is controlled by a human or closed")
)

type Repository struct {
	db            *pgxpool.Pool
	encryptionKey string
}

func New(db *pgxpool.Pool, encryptionKey string) *Repository {
	return &Repository{
		db:            db,
		encryptionKey: encryptionKey,
	}
}

// DB returns the underlying database connection pool.
func (r *Repository) DB() *pgxpool.Pool {
	return r.db
}

func NewID() string {
	return uuid.NewString()
}

func (r *Repository) Migrate(ctx context.Context) error {
	// pg_advisory_xact_lock is transaction-scoped: acquired and released with the
	// transaction below, so it cannot leak onto an idle pooled connection the way
	// the old session-scoped pg_advisory_lock did (Exec returns the connection to
	// the pool still holding the lock, a later unlock on a different connection
	// would be a no-op and the worker could hang waiting on the idle lock owner).
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin migration tx: %w", err)
	}
	defer tx.Rollback(ctx) // no-op after Commit; releases the xact lock too

	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(42424201)`); err != nil {
		return fmt.Errorf("acquire migration lock: %w", err)
	}

	statements := []string{
		`CREATE TABLE IF NOT EXISTS conversations (
			id TEXT PRIMARY KEY,
			visitor_id TEXT NOT NULL,
			channel TEXT NOT NULL DEFAULT 'web_widget',
			status TEXT NOT NULL DEFAULT 'open',
			title TEXT NOT NULL DEFAULT '',
			metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
			last_message_at TIMESTAMPTZ,
			created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
			deleted_at TIMESTAMPTZ
		)`,
		`ALTER TABLE conversations ADD COLUMN IF NOT EXISTS site_key TEXT NOT NULL DEFAULT 'site_demo'`,
		`CREATE INDEX IF NOT EXISTS idx_conversations_visitor_id ON conversations(visitor_id)`,
		`CREATE INDEX IF NOT EXISTS idx_conversations_site_key ON conversations(site_key)`,
		`CREATE INDEX IF NOT EXISTS idx_conversations_status ON conversations(status)`,
		`CREATE INDEX IF NOT EXISTS idx_conversations_last_message_at ON conversations(last_message_at DESC)`,
		`CREATE TABLE IF NOT EXISTS messages (
			id TEXT PRIMARY KEY,
			conversation_id TEXT NOT NULL REFERENCES conversations(id),
			sender_type TEXT NOT NULL,
			content TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT 'sent',
			external_id TEXT,
			reply_to_message_id TEXT REFERENCES messages(id),
			metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
			created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
			deleted_at TIMESTAMPTZ
		)`,
		`CREATE INDEX IF NOT EXISTS idx_messages_conversation_created ON messages(conversation_id, created_at)`,
		`CREATE INDEX IF NOT EXISTS idx_messages_conversation_cursor ON messages(conversation_id, created_at, id) WHERE deleted_at IS NULL`,
		`CREATE UNIQUE INDEX IF NOT EXISTS uq_messages_external_id ON messages(conversation_id, external_id) WHERE external_id IS NOT NULL`,
		`CREATE INDEX IF NOT EXISTS idx_messages_reply_to ON messages(reply_to_message_id)`,
		// Add unique constraint for assistant replies to ensure idempotency
		`CREATE UNIQUE INDEX IF NOT EXISTS uq_messages_assistant_reply ON messages(reply_to_message_id) WHERE sender_type = 'assistant' AND reply_to_message_id IS NOT NULL`,
		`CREATE TABLE IF NOT EXISTS widget_settings (
			id TEXT PRIMARY KEY,
			site_key TEXT NOT NULL UNIQUE,
			site_name TEXT NOT NULL,
			welcome_message TEXT NOT NULL,
			primary_color TEXT NOT NULL DEFAULT '#18181b',
			position TEXT NOT NULL DEFAULT 'bottom-right',
			launcher_style TEXT NOT NULL DEFAULT 'pill',
			language TEXT NOT NULL DEFAULT 'zh-CN',
			allowed_origins TEXT[] NOT NULL DEFAULT '{}',
			metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
			created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`ALTER TABLE widget_settings ADD COLUMN IF NOT EXISTS rotating_text TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE widget_settings ADD COLUMN IF NOT EXISTS appearance JSONB`,
		`CREATE TABLE IF NOT EXISTS ai_provider_settings (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			provider_type TEXT NOT NULL,
			base_url TEXT NOT NULL DEFAULT '',
			api_key_encrypted TEXT NOT NULL DEFAULT '',
			model TEXT NOT NULL DEFAULT '',
			headers JSONB NOT NULL DEFAULT '{}'::jsonb,
			request_template JSONB NOT NULL DEFAULT '{}'::jsonb,
			response_path TEXT NOT NULL DEFAULT '',
			timeout_seconds INT NOT NULL DEFAULT 30,
			enabled BOOLEAN NOT NULL DEFAULT true,
			created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE INDEX IF NOT EXISTS idx_ai_provider_settings_enabled ON ai_provider_settings(enabled)`,
		`ALTER TABLE ai_provider_settings ADD COLUMN IF NOT EXISTS is_default BOOLEAN NOT NULL DEFAULT false`,
		`ALTER TABLE conversations ADD COLUMN IF NOT EXISTS assigned_to TEXT`,
		`ALTER TABLE conversations ADD COLUMN IF NOT EXISTS handoff_requested_at TIMESTAMPTZ`,
		`ALTER TABLE conversations ADD COLUMN IF NOT EXISTS handoff_reason TEXT`,
		`CREATE TABLE IF NOT EXISTS handoff_events (
			id TEXT PRIMARY KEY,
			conversation_id TEXT NOT NULL REFERENCES conversations(id) ON DELETE CASCADE,
			requested_by TEXT NOT NULL,
			reason TEXT,
			assigned_to TEXT,
			status TEXT NOT NULL DEFAULT 'requested',
			created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE INDEX IF NOT EXISTS idx_handoff_events_conversation ON handoff_events(conversation_id)`,
		`CREATE INDEX IF NOT EXISTS idx_handoff_events_status ON handoff_events(status)`,
		`CREATE EXTENSION IF NOT EXISTS vector`,
		// Knowledge base: documents are split into chunks, each chunk embedded
		// for vector retrieval. The embedding column length (768) must match the
		// configured embedder's Dimensions(); switching models requires altering
		// the column and reindexing.
		`CREATE TABLE IF NOT EXISTS documents (
			id TEXT PRIMARY KEY,
			title TEXT NOT NULL,
			source_type TEXT NOT NULL DEFAULT 'manual',
			source_url TEXT NOT NULL DEFAULT '',
			content TEXT NOT NULL DEFAULT '',
			status TEXT NOT NULL DEFAULT 'indexing',
			chunk_count INT NOT NULL DEFAULT 0,
			error TEXT NOT NULL DEFAULT '',
			created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE INDEX IF NOT EXISTS idx_documents_status ON documents(status)`,
		`CREATE TABLE IF NOT EXISTS knowledge_chunks (
			id TEXT PRIMARY KEY,
			document_id TEXT NOT NULL REFERENCES documents(id) ON DELETE CASCADE,
			content TEXT NOT NULL,
			chunk_index INT NOT NULL,
			token_count INT NOT NULL DEFAULT 0,
			embedding vector(768),
			embedding_model TEXT,
			embedding_dimensions INT,
			created_at TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE INDEX IF NOT EXISTS idx_knowledge_chunks_document ON knowledge_chunks(document_id)`,
		`ALTER TABLE knowledge_chunks ADD COLUMN IF NOT EXISTS heading_path TEXT[] NOT NULL DEFAULT '{}'`,
		// HNSW gives sub-linear vector search; cosine distance matches the
		// <=> operator used by SearchKnowledgeByVector.
		`CREATE INDEX IF NOT EXISTS idx_knowledge_chunks_embedding ON knowledge_chunks USING hnsw (embedding vector_cosine_ops)`,
	}

	// Run all schema statements inside the transaction so a failure at
	// statement N rolls back statements 1..N-1 too. Without this the DB could
	// be left half-migrated and the next start would rely on IF NOT EXISTS to
	// skip the done ones — which works for additive changes but breaks on any
	// destructive/rename change.
	for _, statement := range statements {
		if _, err := tx.Exec(ctx, statement); err != nil {
			return fmt.Errorf("run migration statement: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit migration tx: %w", err)
	}

	return r.seedDefaults(ctx)
}

func (r *Repository) seedDefaults(ctx context.Context) error {
	// Seed records make the local demo usable immediately after the first boot.
	// They are no-ops on later starts because of the conflict/exists checks.

	// Default theme: Tech Dynamic (wordmark-ring with rotation)
	defaultAppearance := `{
		"launcher_type": "wordmark-ring",
		"panel_layout": "popup",
		"size": 60,
		"position": "bottom-right",
		"background_style": "solid",
		"enable_rotation": true,
		"rotation_speed": 0.5,
		"rotation_text": "CHATIOHUB • AI SUPPORT • ",
		"icon_type": "text",
		"icon_content": "AI",
		"primary_color": "#0066FF"
	}`

	_, err := r.db.Exec(ctx, `
		INSERT INTO widget_settings (
			id, site_key, site_name, welcome_message, primary_color,
			position, launcher_style, language, allowed_origins, appearance
		)
		VALUES ($1, 'site_demo', 'ChatioHub Demo', '你好，有什么可以帮你？', '#0066FF',
			'bottom-right', 'wordmark-ring', 'zh-CN', ARRAY[
				'https://chatiohub.com',
				'https://www.chatiohub.com',
				'http://localhost:5173',
				'http://localhost:3000',
				'http://localhost:3001',
				'http://localhost:3002',
				'http://localhost:3003',
				'http://localhost:3004',
				'http://127.0.0.1:5173',
				'http://127.0.0.1:3000',
				'http://127.0.0.1:3001',
				'http://127.0.0.1:3002',
				'http://127.0.0.1:3003',
				'http://127.0.0.1:3004'
			], $2::jsonb)
		ON CONFLICT (site_key) DO NOTHING
	`, NewID(), defaultAppearance)
	if err != nil {
		return fmt.Errorf("seed widget settings: %w", err)
	}

	_, err = r.db.Exec(ctx, `
		INSERT INTO ai_provider_settings (
			id, name, provider_type, base_url, model, enabled, is_default, timeout_seconds
		)
		SELECT $1, 'Mock Provider', 'mock', '', 'mock-customer-service', true, true, 15
		WHERE NOT EXISTS (SELECT 1 FROM ai_provider_settings)
	`, NewID())
	if err != nil {
		return fmt.Errorf("seed ai provider settings: %w", err)
	}

	_, err = r.db.Exec(ctx, `
		UPDATE ai_provider_settings
		SET is_default = true
		WHERE id = (
			SELECT id FROM ai_provider_settings
			WHERE NOT EXISTS (SELECT 1 FROM ai_provider_settings WHERE is_default = true)
			ORDER BY created_at ASC
			LIMIT 1
		)
	`)
	if err != nil {
		return fmt.Errorf("set default provider: %w", err)
	}

	return nil
}

func (r *Repository) GetWidgetSettings(ctx context.Context, siteKey string) (*model.WidgetSettings, error) {
	row := r.db.QueryRow(ctx, `
		SELECT id, site_key, site_name, welcome_message, primary_color, position,
			launcher_style, rotating_text, language, allowed_origins, appearance, created_at, updated_at
		FROM widget_settings
		WHERE site_key = $1
	`, siteKey)

	settings, err := scanWidgetSettings(row)
	if err != nil {
		return nil, err
	}
	ensureAppearanceDefaults(settings)
	return settings, nil
}

func (r *Repository) GetDefaultWidgetSettings(ctx context.Context) (*model.WidgetSettings, error) {
	row := r.db.QueryRow(ctx, `
		SELECT id, site_key, site_name, welcome_message, primary_color, position,
			launcher_style, rotating_text, language, allowed_origins, appearance, created_at, updated_at
		FROM widget_settings
		ORDER BY created_at ASC
		LIMIT 1
	`)
	settings, err := scanWidgetSettings(row)
	if err != nil {
		return nil, err
	}
	ensureAppearanceDefaults(settings)
	return settings, nil
}

func (r *Repository) UpdateWidgetSettings(ctx context.Context, settings model.WidgetSettings) (*model.WidgetSettings, error) {
	if settings.SiteKey == "" {
		settings.SiteKey = "site_demo"
	}
	id := settings.ID
	if id == "" {
		current, err := r.GetWidgetSettings(ctx, settings.SiteKey)
		if err == nil {
			id = current.ID
		} else {
			id = NewID()
		}
	}

	syncLegacyFields(&settings)
	appearanceJSON, err := json.Marshal(settings.Appearance)
	if err != nil {
		return nil, fmt.Errorf("序列化 Widget 外观配置: %w", err)
	}

	row := r.db.QueryRow(ctx, `
		INSERT INTO widget_settings (
			id, site_key, site_name, welcome_message, primary_color,
			position, launcher_style, rotating_text, language, allowed_origins, appearance, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, now())
		ON CONFLICT (site_key) DO UPDATE SET
			site_name = EXCLUDED.site_name,
			welcome_message = EXCLUDED.welcome_message,
			primary_color = EXCLUDED.primary_color,
			position = EXCLUDED.position,
			launcher_style = EXCLUDED.launcher_style,
			rotating_text = EXCLUDED.rotating_text,
			language = EXCLUDED.language,
			allowed_origins = EXCLUDED.allowed_origins,
			appearance = EXCLUDED.appearance,
			updated_at = now()
		RETURNING id, site_key, site_name, welcome_message, primary_color,
			position, launcher_style, rotating_text, language, allowed_origins, appearance, created_at, updated_at
	`, id, settings.SiteKey, settings.SiteName, settings.WelcomeMessage, settings.PrimaryColor,
		settings.Position, settings.LauncherStyle, settings.RotatingText, settings.Language, settings.AllowedOrigins, appearanceJSON)

	updated, err := scanWidgetSettings(row)
	if err != nil {
		return nil, err
	}
	ensureAppearanceDefaults(updated)
	return updated, nil
}

func (r *Repository) CreateConversation(ctx context.Context, siteKey, visitorID string, channel string, title string) (*model.Conversation, error) {
	if channel == "" {
		channel = model.ChannelWebWidget
	}
	id := NewID()
	row := r.db.QueryRow(ctx, `
		INSERT INTO conversations (id, site_key, visitor_id, channel, status, title, last_message_at)
		VALUES ($1, $2, $3, $4, $5, $6, now())
		RETURNING id, site_key, visitor_id, channel, status, title, last_message_at, created_at, updated_at
	`, id, siteKey, visitorID, channel, model.ConversationStatusOpen, title)

	conversation, err := scanConversation(row)
	if err != nil {
		return nil, err
	}
	return conversation, nil
}

func (r *Repository) GetConversation(ctx context.Context, conversationID string) (*model.Conversation, error) {
	row := r.db.QueryRow(ctx, `
		SELECT c.id, c.site_key, c.visitor_id, c.channel, c.status, c.title, c.last_message_at, c.created_at, c.updated_at
		FROM conversations c
		WHERE c.id = $1 AND c.deleted_at IS NULL
	`, conversationID)
	return scanConversation(row)
}

func (r *Repository) GetMessage(ctx context.Context, messageID string) (*model.Message, error) {
	row := r.db.QueryRow(ctx, `
		SELECT id, conversation_id, sender_type, content, status, external_id,
			reply_to_message_id, metadata, created_at, updated_at
		FROM messages
		WHERE id = $1 AND deleted_at IS NULL
	`, messageID)
	return scanMessage(row)
}

func (r *Repository) ListConversations(ctx context.Context, page int, pageSize int, status string, keyword string) ([]model.Conversation, int, error) {
	page, pageSize = normalizePage(page, pageSize)
	offset := (page - 1) * pageSize
	where := []string{"c.deleted_at IS NULL"}
	args := []any{}
	if status != "" {
		args = append(args, status)
		where = append(where, fmt.Sprintf("c.status = $%d", len(args)))
	}
	if keyword != "" {
		args = append(args, "%"+keyword+"%")
		where = append(where, fmt.Sprintf("(c.title ILIKE $%d OR c.visitor_id ILIKE $%d OR lm.content ILIKE $%d)", len(args), len(args), len(args)))
	}
	whereSQL := strings.Join(where, " AND ")

	countSQL := fmt.Sprintf(`
		SELECT COUNT(*)
		FROM conversations c
		LEFT JOIN LATERAL (
			SELECT content FROM messages m
			WHERE m.conversation_id = c.id AND m.deleted_at IS NULL
			ORDER BY m.created_at DESC
			LIMIT 1
		) lm ON true
		WHERE %s
	`, whereSQL)
	var total int
	if err := r.db.QueryRow(ctx, countSQL, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// The lateral join reads the latest message once per conversation so the
	// admin list can show a useful preview without loading every message.
	args = append(args, pageSize, offset)
	querySQL := fmt.Sprintf(`
		SELECT c.id, c.site_key, c.visitor_id, c.channel, c.status, c.title, COALESCE(lm.content, ''),
			c.last_message_at, c.created_at, c.updated_at
		FROM conversations c
		LEFT JOIN LATERAL (
			SELECT content FROM messages m
			WHERE m.conversation_id = c.id AND m.deleted_at IS NULL
			ORDER BY m.created_at DESC
			LIMIT 1
		) lm ON true
		WHERE %s
		ORDER BY c.last_message_at DESC NULLS LAST, c.created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereSQL, len(args)-1, len(args))

	rows, err := r.db.Query(ctx, querySQL, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := []model.Conversation{}
	for rows.Next() {
		var item model.Conversation
		if err := rows.Scan(&item.ID, &item.SiteKey, &item.VisitorID, &item.Channel, &item.Status, &item.Title, &item.LastMessage, &item.LastMessageAt, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	return items, total, rows.Err()
}

func (r *Repository) UpdateConversationStatus(ctx context.Context, conversationID string, status string) (*model.Conversation, error) {
	row := r.db.QueryRow(ctx, `
		UPDATE conversations
		SET status = $2, updated_at = now()
		WHERE id = $1 AND deleted_at IS NULL
		RETURNING id, site_key, visitor_id, channel, status, title, last_message_at, created_at, updated_at
	`, conversationID, status)
	return scanConversation(row)
}

// UpdateConversationTitleIfDefault 仅在会话仍使用默认标题（空或“新会话”）时更新标题，
// 避免覆盖管理员手动编辑过的会话名称。
func (r *Repository) UpdateConversationTitleIfDefault(ctx context.Context, conversationID string, title string) (bool, error) {
	tag, err := r.db.Exec(ctx, `
		UPDATE conversations
		SET title = $2, updated_at = now()
		WHERE id = $1 AND deleted_at IS NULL AND (title = '' OR title = '新会话')
	`, conversationID, title)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

func (r *Repository) CreateMessage(ctx context.Context, msg model.Message) (*model.Message, error) {
	if msg.ID == "" {
		msg.ID = NewID()
	}
	if msg.Status == "" {
		msg.Status = model.MessageStatusSent
	}

	// Insert the message and update the conversation's status/last_message_at in
	// a single transaction so a crash between the two statements cannot leave a
	// persisted message with a stale conversation row.
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin message tx: %w", err)
	}
	defer tx.Rollback(ctx)

	// Serialize reasoning_trace to JSON for metadata
	var metadataJSON []byte
	if msg.ReasoningTrace != nil {
		metadataJSON, err = json.Marshal(map[string]interface{}{
			"reasoning_trace": msg.ReasoningTrace,
		})
		if err != nil {
			return nil, fmt.Errorf("marshal reasoning trace: %w", err)
		}
	} else {
		metadataJSON = []byte("{}")
	}

	row := tx.QueryRow(ctx, `
		INSERT INTO messages (
			id, conversation_id, sender_type, content, status, external_id, reply_to_message_id, metadata
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (conversation_id, external_id) WHERE external_id IS NOT NULL
		DO UPDATE SET updated_at = messages.updated_at
		RETURNING id, conversation_id, sender_type, content, status, external_id,
			reply_to_message_id, metadata, created_at, updated_at
	`, msg.ID, msg.ConversationID, msg.SenderType, msg.Content, msg.Status, msg.ExternalID, msg.ReplyToMessageID, metadataJSON)

	created, err := scanMessage(row)
	if err != nil {
		return nil, fmt.Errorf("insert message: %w", err)
	}

	_, err = tx.Exec(ctx, `
		UPDATE conversations
		SET status = $2, last_message_at = $3, updated_at = now()
		WHERE id = $1
	`, created.ConversationID, conversationStatusAfterMessage(created.SenderType), created.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("update conversation after message: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit message tx: %w", err)
	}
	return created, nil
}

// CreateAssistantReply creates an assistant reply message with idempotency guarantee.
// It uses reply_to_message_id as a unique constraint to prevent duplicate AI replies.
// If a reply already exists for the given reply_to_message_id, it returns the existing message.
func (r *Repository) CreateAssistantReply(ctx context.Context, msg model.Message) (*model.Message, error) {
	if msg.ID == "" {
		msg.ID = NewID()
	}
	if msg.Status == "" {
		msg.Status = model.MessageStatusSent
	}
	if msg.SenderType != model.MessageSenderAssistant {
		return nil, fmt.Errorf("CreateAssistantReply: sender_type must be assistant, got %s", msg.SenderType)
	}
	if msg.ReplyToMessageID == nil || *msg.ReplyToMessageID == "" {
		return nil, fmt.Errorf("CreateAssistantReply: reply_to_message_id is required")
	}

	// Serialize reasoning_trace to JSON for metadata
	var metadataJSON []byte
	var err error
	if msg.ReasoningTrace != nil {
		metadataJSON, err = json.Marshal(map[string]interface{}{
			"reasoning_trace": msg.ReasoningTrace,
		})
		if err != nil {
			return nil, fmt.Errorf("marshal reasoning trace: %w", err)
		}
	} else {
		metadataJSON = []byte("{}")
	}

	// Use a transaction to ensure atomicity
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin assistant reply tx: %w", err)
	}
	defer tx.Rollback(ctx)

	// Try to insert the assistant reply with unique constraint on reply_to_message_id
	// If it already exists, return the existing message (idempotency)
	row := tx.QueryRow(ctx, `
		INSERT INTO messages (
			id, conversation_id, sender_type, content, status, external_id, reply_to_message_id, metadata
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (reply_to_message_id) WHERE sender_type = 'assistant' AND reply_to_message_id IS NOT NULL
		DO UPDATE SET updated_at = messages.updated_at
		RETURNING id, conversation_id, sender_type, content, status, external_id,
			reply_to_message_id, metadata, created_at, updated_at
	`, msg.ID, msg.ConversationID, msg.SenderType, msg.Content, msg.Status, msg.ExternalID, msg.ReplyToMessageID, metadataJSON)

	created, err := scanMessage(row)
	if err != nil {
		return nil, fmt.Errorf("insert assistant reply: %w", err)
	}

	// Keep the state check in the same transaction as the insert. If an admin
	// took over while the model was generating, the zero-row result rolls the
	// assistant insert back instead of publishing a late AI reply. needs_human
	// remains eligible so the agent can send its handoff explanation without
	// clearing the handoff request.
	var conversationStatus string
	err = tx.QueryRow(ctx, `
		UPDATE conversations
		SET status = CASE
			WHEN status = $3 THEN $4
			ELSE status
		END,
		last_message_at = $1,
		updated_at = $1
		WHERE id = $2 AND status NOT IN ($5, $6)
		RETURNING status
	`, created.CreatedAt, created.ConversationID,
		model.ConversationStatusPending, model.ConversationStatusOpen,
		model.ConversationStatusHumanActive, model.ConversationStatusClosed,
	).Scan(&conversationStatus)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrConversationNotAIControlled
	}
	if err != nil {
		return nil, fmt.Errorf("update conversation: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit assistant reply tx: %w", err)
	}
	return created, nil
}

func (r *Repository) CreateVisitorMessage(ctx context.Context, msg model.Message, targetStatus string) (*model.Message, error) {
	if msg.ID == "" {
		msg.ID = NewID()
	}
	msg.SenderType = model.MessageSenderVisitor
	msg.Status = model.MessageStatusSent

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin visitor message tx: %w", err)
	}
	defer tx.Rollback(ctx)

	created := &model.Message{}
	err = tx.QueryRow(ctx, `
		INSERT INTO messages (id, conversation_id, sender_type, content, status, external_id, reply_to_message_id, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, now(), now())
		ON CONFLICT (conversation_id, external_id) WHERE external_id IS NOT NULL
		DO UPDATE SET updated_at = messages.updated_at
		RETURNING id, conversation_id, sender_type, content, status, external_id, reply_to_message_id, created_at, updated_at
	`, msg.ID, msg.ConversationID, msg.SenderType, msg.Content, msg.Status, msg.ExternalID, msg.ReplyToMessageID).Scan(
		&created.ID, &created.ConversationID, &created.SenderType, &created.Content,
		&created.Status, &created.ExternalID, &created.ReplyToMessageID, &created.CreatedAt, &created.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("insert visitor message: %w", err)
	}

	_, err = tx.Exec(ctx, `
		UPDATE conversations
		SET status = $2, last_message_at = $3, updated_at = now()
		WHERE id = $1
	`, created.ConversationID, targetStatus, created.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("update conversation after visitor message: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit visitor message tx: %w", err)
	}
	return created, nil
}

func (r *Repository) CreateAdminMessage(ctx context.Context, msg model.Message) (*model.Message, error) {
	msg.ID = NewID()
	msg.SenderType = model.MessageSenderAdmin
	msg.Status = model.MessageStatusSent

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin admin message tx: %w", err)
	}
	defer tx.Rollback(ctx)

	created := &model.Message{}
	err = tx.QueryRow(ctx, `
		INSERT INTO messages (id, conversation_id, sender_type, content, status, external_id, reply_to_message_id, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, now(), now())
		RETURNING id, conversation_id, sender_type, content, status, external_id, reply_to_message_id, created_at, updated_at
	`, msg.ID, msg.ConversationID, msg.SenderType, msg.Content, msg.Status, msg.ExternalID, msg.ReplyToMessageID).Scan(
		&created.ID, &created.ConversationID, &created.SenderType, &created.Content,
		&created.Status, &created.ExternalID, &created.ReplyToMessageID, &created.CreatedAt, &created.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("insert admin message: %w", err)
	}

	_, err = tx.Exec(ctx, `
		UPDATE conversations
		SET status = $2, last_message_at = $3, updated_at = now()
		WHERE id = $1
	`, created.ConversationID, model.ConversationStatusHumanActive, created.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("update conversation after admin message: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit admin message tx: %w", err)
	}
	return created, nil
}

func (r *Repository) AssistantReplyExists(ctx context.Context, userMessageID string) (bool, error) {
	// Worker retries should not create multiple assistant replies for the same
	// user message, so reply_to_message_id is used as the idempotency anchor.
	var exists bool
	err := r.db.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM messages
			WHERE reply_to_message_id = $1
				AND sender_type = 'assistant'
				AND deleted_at IS NULL
		)
	`, userMessageID).Scan(&exists)
	return exists, err
}

func (r *Repository) ListMessages(ctx context.Context, conversationID string, afterID string, limit int) ([]model.Message, error) {
	items, _, err := r.ListMessagesPage(ctx, conversationID, afterID, "", limit)
	return items, err
}

// ListMessagesPage returns a stable page ordered from oldest to newest.
// afterID is used by SSE reconnect to fetch newer messages; beforeID is used by
// conversation history to fetch the page immediately preceding the cursor.
// At most one cursor may be provided.
func (r *Repository) ListMessagesPage(ctx context.Context, conversationID, afterID, beforeID string, limit int) ([]model.Message, bool, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	if afterID != "" && beforeID != "" {
		return nil, false, errors.New("after_id and before_id are mutually exclusive")
	}

	args := []any{conversationID}
	where := "conversation_id = $1 AND deleted_at IS NULL"
	descendingWindow := false

	if afterID != "" {
		args = append(args, afterID)
		where += fmt.Sprintf(` AND (created_at, id) > (
			SELECT created_at, id FROM messages
			WHERE id = $%d AND conversation_id = $1 AND deleted_at IS NULL
		)`, len(args))
	} else {
		descendingWindow = true
		if beforeID != "" {
			args = append(args, beforeID)
			where += fmt.Sprintf(` AND (created_at, id) < (
				SELECT created_at, id FROM messages
				WHERE id = $%d AND conversation_id = $1 AND deleted_at IS NULL
			)`, len(args))
		}
	}

	// Fetch one extra row to compute has_more exactly. Initial and before pages
	// take the nearest rows in descending order, then the outer query restores
	// natural conversation order.
	args = append(args, limit+1)
	limitArg := len(args)
	order := "ORDER BY created_at ASC, id ASC"
	query := fmt.Sprintf(`
		SELECT id, conversation_id, sender_type, content, status, external_id,
			reply_to_message_id, metadata, created_at, updated_at
		FROM messages
		WHERE %s
		%s
		LIMIT $%d
	`, where, order, limitArg)
	if descendingWindow {
		query = fmt.Sprintf(`
		SELECT id, conversation_id, sender_type, content, status, external_id,
			reply_to_message_id, metadata, created_at, updated_at
		FROM (
			SELECT *
			FROM messages
			WHERE %s
			ORDER BY created_at DESC, id DESC
			LIMIT $%d
		) subq
		ORDER BY created_at ASC, id ASC
	`, where, limitArg)
	}

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()

	items := []model.Message{}
	for rows.Next() {
		item, err := scanMessage(rows)
		if err != nil {
			return nil, false, err
		}
		items = append(items, *item)
	}
	if err := rows.Err(); err != nil {
		return nil, false, err
	}

	hasMore := len(items) > limit
	if hasMore {
		if descendingWindow {
			// The extra row is the oldest row in the returned ascending slice.
			items = items[1:]
		} else {
			items = items[:limit]
		}
	}
	return items, hasMore, nil
}

func (r *Repository) ListRecentMessages(ctx context.Context, conversationID string, limit int) ([]model.Message, error) {
	if limit <= 0 {
		limit = 20
	}
	// Fetch newest rows first for the limit, then reorder ascending so the
	// prompt/history is sent to the model in natural conversation order.
	rows, err := r.db.Query(ctx, `
		SELECT id, conversation_id, sender_type, content, status, external_id,
			reply_to_message_id, metadata, created_at, updated_at
		FROM (
			SELECT *
			FROM messages
			WHERE conversation_id = $1 AND deleted_at IS NULL
			ORDER BY created_at DESC
			LIMIT $2
		) recent
		ORDER BY created_at ASC
	`, conversationID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []model.Message{}
	for rows.Next() {
		item, err := scanMessage(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *item)
	}
	return items, rows.Err()
}

func (r *Repository) GetAIProviderSettings(ctx context.Context) (*model.AIProviderSettings, error) {
	row := r.db.QueryRow(ctx, `
		SELECT id, name, provider_type, base_url, api_key_encrypted, model, headers,
			request_template, response_path, timeout_seconds, enabled, is_default, created_at, updated_at
		FROM ai_provider_settings
		WHERE enabled = true
		ORDER BY is_default DESC, created_at DESC
		LIMIT 1
	`)
	return r.scanAIProviderSettingsWithDecryption(row)
}

func (r *Repository) ListAIProviderSettings(ctx context.Context) ([]model.AIProviderSettings, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, name, provider_type, base_url, api_key_encrypted, model, headers,
			request_template, response_path, timeout_seconds, enabled, is_default, created_at, updated_at
		FROM ai_provider_settings
		ORDER BY is_default DESC, created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []model.AIProviderSettings
	for rows.Next() {
		item, err := r.scanAIProviderSettingsWithDecryption(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *item)
	}
	return items, rows.Err()
}

func (r *Repository) UpdateAIProviderSettings(ctx context.Context, settings model.AIProviderSettings) (*model.AIProviderSettings, error) {
	if settings.ID == "" {
		settings.ID = NewID()
	}
	headersJSON, err := json.Marshal(settings.Headers)
	if err != nil {
		return nil, fmt.Errorf("序列化供应商请求头: %w", err)
	}
	templateJSON, err := json.Marshal(settings.RequestTemplate)
	if err != nil {
		return nil, fmt.Errorf("序列化供应商请求模板: %w", err)
	}

	encryptedKey := ""
	if settings.APIKey != "" {
		var err error
		encryptedKey, err = storage.EncryptSecret(settings.APIKey, r.encryptionKey)
		if err != nil {
			return nil, fmt.Errorf("failed to encrypt api key: %w", err)
		}
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	if settings.IsDefault {
		if _, err := tx.Exec(ctx, `UPDATE ai_provider_settings SET is_default = false WHERE is_default = true`); err != nil {
			return nil, fmt.Errorf("清除默认 AI 供应商: %w", err)
		}
	}

	row := tx.QueryRow(ctx, `
		INSERT INTO ai_provider_settings (
			id, name, provider_type, base_url, api_key_encrypted, model, headers,
			request_template, response_path, timeout_seconds, enabled, is_default, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, now())
		ON CONFLICT (id) DO UPDATE SET
			name = EXCLUDED.name,
			provider_type = EXCLUDED.provider_type,
			base_url = EXCLUDED.base_url,
			api_key_encrypted = COALESCE(NULLIF(EXCLUDED.api_key_encrypted, ''), ai_provider_settings.api_key_encrypted),
			model = EXCLUDED.model,
			headers = EXCLUDED.headers,
			request_template = EXCLUDED.request_template,
			response_path = EXCLUDED.response_path,
			timeout_seconds = EXCLUDED.timeout_seconds,
			enabled = EXCLUDED.enabled,
			is_default = EXCLUDED.is_default,
			updated_at = now()
		RETURNING id, name, provider_type, base_url, api_key_encrypted, model, headers,
			request_template, response_path, timeout_seconds, enabled, is_default, created_at, updated_at
	`, settings.ID, settings.Name, settings.ProviderType, settings.BaseURL, encryptedKey, settings.Model,
		headersJSON, templateJSON, settings.ResponsePath, settings.TimeoutSeconds, settings.Enabled, settings.IsDefault)

	result, err := r.scanAIProviderSettingsWithDecryption(row)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return result, nil
}

func (r *Repository) DeleteAIProviderSettings(ctx context.Context, id string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var wasDefault bool
	err = tx.QueryRow(ctx, `DELETE FROM ai_provider_settings WHERE id = $1 RETURNING is_default`, id).Scan(&wasDefault)
	if err != nil {
		return err
	}

	if wasDefault {
		if _, err := tx.Exec(ctx, `
			UPDATE ai_provider_settings
			SET is_default = true
			WHERE id = (
				SELECT id FROM ai_provider_settings
				WHERE enabled = true
				ORDER BY created_at DESC
				LIMIT 1
			)
		`); err != nil {
			return fmt.Errorf("设置新的默认 AI 供应商: %w", err)
		}
	}

	return tx.Commit(ctx)
}

func scanConversation(row pgx.Row) (*model.Conversation, error) {
	var item model.Conversation
	err := row.Scan(&item.ID, &item.SiteKey, &item.VisitorID, &item.Channel, &item.Status, &item.Title, &item.LastMessageAt, &item.CreatedAt, &item.UpdatedAt)
	return &item, err
}

func scanMessage(row pgx.Row) (*model.Message, error) {
	var item model.Message
	var metadataJSON []byte
	err := row.Scan(&item.ID, &item.ConversationID, &item.SenderType, &item.Content, &item.Status, &item.ExternalID, &item.ReplyToMessageID, &metadataJSON, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		return nil, err
	}
	// Extract reasoning_trace from metadata
	if len(metadataJSON) > 0 {
		var metadata map[string]interface{}
		if err := json.Unmarshal(metadataJSON, &metadata); err == nil {
			if traceData, ok := metadata["reasoning_trace"]; ok {
				// Re-marshal and unmarshal to convert map to struct
				if traceBytes, err := json.Marshal(traceData); err == nil {
					var trace model.ReasoningTrace
					if err := json.Unmarshal(traceBytes, &trace); err == nil {
						item.ReasoningTrace = &trace
					}
				}
			}
		}
	}
	return &item, nil
}

func scanWidgetSettings(row pgx.Row) (*model.WidgetSettings, error) {
	var item model.WidgetSettings
	var appearanceJSON []byte
	err := row.Scan(&item.ID, &item.SiteKey, &item.SiteName, &item.WelcomeMessage, &item.PrimaryColor, &item.Position, &item.LauncherStyle, &item.RotatingText, &item.Language, &item.AllowedOrigins, &appearanceJSON, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		return nil, err
	}
	if len(appearanceJSON) > 0 {
		var app model.WidgetAppearance
		if err := json.Unmarshal(appearanceJSON, &app); err == nil {
			item.Appearance = &app
		}
	}
	return &item, nil
}

func ensureAppearanceDefaults(settings *model.WidgetSettings) {
	if settings.Appearance == nil {
		settings.Appearance = &model.WidgetAppearance{
			LauncherType:    settings.LauncherStyle,
			Size:            48,
			Position:        settings.Position,
			BackgroundStyle: "solid",
			EnableRotation:  settings.RotatingText != "",
			RotationSpeed:   0.5,
			RotationText:    settings.RotatingText,
			IconType:        "preset",
			IconContent:     "chat",
			PrimaryColor:    settings.PrimaryColor,
		}
		if settings.LauncherStyle == "circle-with-text" {
			settings.Appearance.LauncherType = "wordmark-ring"
			settings.Appearance.Size = 118
			settings.Appearance.BackgroundStyle = "transparent"
		}
	}
}

func syncLegacyFields(settings *model.WidgetSettings) {
	if settings.Appearance != nil {
		settings.PrimaryColor = settings.Appearance.PrimaryColor
		settings.Position = settings.Appearance.Position
		settings.RotatingText = settings.Appearance.RotationText
		if settings.Appearance.LauncherType == "wordmark-ring" {
			settings.LauncherStyle = "circle-with-text"
		} else {
			settings.LauncherStyle = settings.Appearance.LauncherType
		}
	}
}

func (r *Repository) scanAIProviderSettingsWithDecryption(row pgx.Row) (*model.AIProviderSettings, error) {
	var item model.AIProviderSettings
	var headers []byte
	var template []byte
	var encryptedKey string
	err := row.Scan(&item.ID, &item.Name, &item.ProviderType, &item.BaseURL, &encryptedKey, &item.Model, &headers, &template, &item.ResponsePath, &item.TimeoutSeconds, &item.Enabled, &item.IsDefault, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		return nil, err
	}
	if len(headers) > 0 {
		if err := json.Unmarshal(headers, &item.Headers); err != nil {
			return nil, fmt.Errorf("解析供应商请求头: %w", err)
		}
	}
	if len(template) > 0 {
		if err := json.Unmarshal(template, &item.RequestTemplate); err != nil {
			return nil, fmt.Errorf("解析供应商请求模板: %w", err)
		}
	}
	// Decrypt API key
	if encryptedKey != "" {
		decrypted, err := storage.DecryptSecret(encryptedKey, r.encryptionKey)
		if err != nil {
			return nil, fmt.Errorf("failed to decrypt api key: %w", err)
		}
		item.APIKey = decrypted
	}
	return &item, nil
}

func normalizePage(page int, pageSize int) (int, int) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	return page, pageSize
}

func conversationStatusAfterMessage(senderType string) string {
	if senderType == model.MessageSenderVisitor {
		return model.ConversationStatusPending
	}
	return model.ConversationStatusOpen
}

// RequestHandoff 在同一事务中更新会话状态并记录转人工事件。
func (r *Repository) RequestHandoff(ctx context.Context, conversationID, requestedBy, reason string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("开始转人工事务: %w", err)
	}
	defer tx.Rollback(ctx)

	tag, err := tx.Exec(ctx, `
		UPDATE conversations
		SET status = $1, handoff_requested_at = now(), handoff_reason = $2, updated_at = now()
		WHERE id = $3
	`, model.ConversationStatusNeedsHuman, reason, conversationID)
	if err != nil {
		return fmt.Errorf("更新会话转人工状态: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO handoff_events (id, conversation_id, requested_by, reason, status)
		VALUES ($1, $2, $3, $4, 'requested')
	`, NewID(), conversationID, requestedBy, reason)
	if err != nil {
		return fmt.Errorf("创建转人工事件: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("提交转人工事务: %w", err)
	}
	return nil
}

func (r *Repository) AcceptHandoff(ctx context.Context, conversationID string, agentID string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, `
		UPDATE conversations
		SET status = $1, assigned_to = $2, updated_at = now()
		WHERE id = $3
	`, model.ConversationStatusHumanActive, agentID, conversationID)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, `
		UPDATE handoff_events
		SET status = 'accepted', assigned_to = $1, updated_at = now()
		WHERE conversation_id = $2 AND status = 'requested'
	`, agentID, conversationID)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}
