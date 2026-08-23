# ChatioHub

**AI-powered customer support platform with hybrid RAG retrieval and real-time messaging.**

Open-source customer service system built with Go + React, featuring tool-augmented agents, knowledge-based RAG, multi-provider AI integration, and SSE-driven conversations.

> This is a portfolio-focused full-stack project demonstrating asynchronous workers, hybrid retrieval, transactional writes, real-time delivery, and explicit public/admin data boundaries.

---

## Features

- **Embeddable Widget**: Vanilla JS widget (1 script tag) with shadow DOM isolation, multiple launcher styles, and responsive layouts
- **Tool-Augmented Agent**: Multi-turn loop with `knowledge_search` and `request_human_handoff` tools, protected against infinite loops with `maxToolCalls`
- **Hybrid RAG Retrieval**: Vector search (pgvector) + weighted n-gram/keyword matching (`ILIKE`), fused with RRF (Reciprocal Rank Fusion), with provenance for citations
- **Multi-Provider AI**: Runtime-selectable OpenAI-compatible, Anthropic, DeepSeek, Gemini, mock, and custom provider configurations
- **Real-Time Messaging**: Authenticated visitor/admin SSE, Redis Pub/Sub broadcast, Last-Event-ID replay, exponential backoff, and polling fallback
- **Human Handoff**: State-machine-driven (open → pending → needs_human → human_active → closed), AI failures trigger automatic escalation
- **Asynchronous AI Worker**: Redis Stream consumer group with pending-task recovery and idempotent assistant replies
- **Execution Tracing**: Full reasoning traces for admin review, sanitized processing steps for public widget
- **Security**: AES-256-GCM encryption for stored API keys, input validation, production CORS checks, message ownership validation, and trace sanitization

---

## Architecture

```
┌─────────────┐ SSE(visitor_id)  ┌─────────────┐ SSE(admin token)  ┌─────────────┐
│   Visitor   │ ◄──────────────── │   Server    │ ────────────────► │    Admin    │
│  widget.js  │      HTTP          │    (Go)     │       HTTP         │   Console   │
└─────────────┘                    └──────┬──────┘                    └─────────────┘
                                          │
                  ┌───────────────────────┼──────────────────────┐
                  │ Write (TX)             │ XADD Task            │ Pub/Sub
                  ▼                        ▼                      ▼
            ┌──────────┐            ┌────────────┐         ┌────────────┐
            │PostgreSQL│            │Redis Stream│         │Redis Pub/Sub│
            │ +pgvector│            │ (Job Queue) │         │ (Broadcast)│
            └──────────┘            └──────┬─────┘         └────────────┘
                 ▲                         │ XReadGroup           ▲
                 │ Chunk + Embed           ▼                      │ Publish
                 │                  ┌──────────┐                  │
                 └──────────────────│  Worker  │───Generate───────┘
                                    │  (Go AI) │
                                    └────┬─────┘
                                         ▼
                                  ┌──────────────┐
                                  │ Configured AI│
                                  │   Provider   │
                                  └──────────────┘
```

**Why Two Redis Patterns?**
- **Stream** (server → worker): At-least-once job delivery with consumer-group ACK, pending-task reclaim, and idempotent assistant-message checks
- **Pub/Sub** (worker → server): Event broadcast, all server instances receive, each filters by conversation and pushes to its local SSE subscribers

---

## Tech Stack

| Layer | Technology |
|-------|-----------|
| **Backend** | Go 1.21+, Gin (HTTP framework), pgx (PostgreSQL driver), go-redis |
| **Frontend** | React 19, TypeScript, TailwindCSS, Vite |
| **Widget** | Vanilla JS (framework-free, shadow DOM) |
| **Database** | PostgreSQL 16 with pgvector extension |
| **Queue & Events** | Redis 7 (Stream + Pub/Sub) |
| **Vector Search** | pgvector with HNSW index (cosine distance) |
| **Reverse Proxy** | Nginx (TLS termination and API/frontend proxying) |
| **AI Providers** | OpenAI, Anthropic, DeepSeek, Gemini, custom endpoints |
| **Embedding** | DashScope (Alibaba Cloud), OpenAI, Jina, custom |

---

## Key Design Decisions

| Decision | Rationale |
|----------|-----------|
| **Real agent loop, not fixed 2-turn** | Tool results may trigger new tool calls; `maxToolCalls=3` prevents infinite loops |
| **SSE for server push** | The browser sends messages over HTTP and receives conversation-scoped events over authenticated SSE; Last-Event-ID replays missed database rows |
| **Redis Stream + Pub/Sub separation** | Stream retains unacknowledged tasks for reclaim; Pub/Sub fans completed messages out to every API instance |
| **Hybrid RAG + RRF fusion** | Vector search (pgvector) finds semantic matches, keyword search (n-gram + ILIKE) finds exact terms; RRF ranks chunks matching both higher |
| **Chunk splitting with overlap** | Prevents context loss at split boundaries; both sides embed complete semantic units |
| **Message insert + conversation update in TX** | Crashes don't leave "message exists but conversation state stale" inconsistencies |
| **Production config validation** | `APP_ENV=production` enforces non-default `ADMIN_TOKEN` / `ENCRYPTION_KEY` / CORS; fails fast at startup |
| **Fetch-based SSE authentication** | Fetch + ReadableStream allows `site_key`, `visitor_id`, and admin token headers without putting credentials in URLs |
| **Sanitized traces for widget** | Full reasoning traces exposed to admin only; widget receives high-level processing steps without internal logic |

---

## Quick Start

### Prerequisites
- Docker & Docker Compose
- (Local dev) Go 1.21+ / Node.js 18+

### One-Command Launch

```bash
docker compose up -d --build
```

Starts: Backend (8080) / Worker / Frontend (5173) / PostgreSQL / Redis. PostgreSQL and Redis are internal Compose services and are not published to the host.

### Access

- **Admin Console**: http://localhost:5173/admin (development token: `dev-admin-token`)
- **Widget Lab**: http://localhost:5173/lab/widget (live widget sandbox)
- **RAG Playground**: http://localhost:5173/lab/rag (test hybrid retrieval)
- **Health Check**: `curl http://localhost:8080/api/system/health`

### Configure AI Provider

Admin → AI Providers → Add (OpenAI / Anthropic / DeepSeek), enter API key, set as default. Dev mode includes a Mock provider for testing without keys.

### Configure Embedding (RAG)

Set in `.env` or `docker-compose.yml`:
```env
EMBEDDING_PROVIDER=dashscope     # dashscope | openai | jina
DASHSCOPE_API_KEY=<your-api-key>
EMBEDDING_MODEL=text-embedding-v4
```

### Upload Knowledge Base

Admin → Knowledge → Upload Document → Markdown file → Auto chunk + index.

---

## Project Structure

```
chatio-hub/
├── backend/
│   ├── cmd/
│   │   ├── server/      # HTTP API server
│   │   └── worker/      # Background job worker
│   ├── internal/
│   │   ├── agent/       # Tool-augmented agent logic
│   │   ├── ai/          # Multi-provider AI router
│   │   ├── api/         # HTTP handlers & middleware
│   │   ├── config/      # Environment config loader
│   │   ├── embedding/   # Embedding provider abstraction
│   │   ├── model/       # Domain types
│   │   ├── rag/         # Hybrid retrieval & RRF fusion
│   │   ├── repository/  # Database access layer
│   │   ├── service/     # Business logic
│   │   └── storage/     # AES-256-GCM encryption
│   ├── test_widget_ownership.sh
│   └── test_trace_sanitization.sh
├── frontend/
│   ├── public/
│   │   └── widget.js    # Embeddable widget (vanilla JS)
│   └── src/
│       ├── components/  # React UI components
│       ├── pages/       # Admin pages
│       └── api.ts       # API client
└── docker-compose.yml
```

---

## API Documentation

### Widget API (Public)

```http
# Create conversation
POST /api/widget/conversations
{
  "site_key": "site_demo",
  "visitor_id": "visitor_uuid",
  "metadata": {}
}

# Send message
POST /api/widget/messages
{
  "site_key": "site_demo",
  "conversation_id": "conv_id",
  "visitor_id": "visitor_uuid",
  "content": "How do I deploy ChatioHub?"
}

# List messages (ownership validated)
GET /api/widget/conversations/{conversation_id}/messages
  ?site_key=site_demo
  &visitor_id=visitor_uuid
  &limit=50

# SSE (real-time updates)
GET /api/widget/conversations/{conversation_id}/events
X-Chatio-Site-Key: site_demo
X-Chatio-Visitor-ID: visitor_uuid
Last-Event-ID: {last_message_id} # optional reconnect cursor
```

### Admin API (Protected)

```http
# List conversations
GET /api/admin/conversations
  ?page=1&page_size=20&status=open
X-Admin-Token: {admin_token}

# Send admin message
POST /api/admin/conversations/{conversation_id}/messages
X-Admin-Token: {admin_token}
{
  "content": "How can I help you?"
}

# Search knowledge (RAG Playground)
GET /api/admin/knowledge/search
  ?query=deployment&top_k=5
X-Admin-Token: {admin_token}

# SSE (admin real-time)
GET /api/admin/conversations/{conversation_id}/events
X-Admin-Token: {admin_token}
Last-Event-ID: {last_message_id} # optional reconnect cursor
```

---

## Testing

### Unit Tests

```bash
cd backend
go test ./...
```

### Integration Tests

```bash
# Widget ownership validation
bash backend/test_widget_ownership.sh

# Trace sanitization
bash backend/test_trace_sanitization.sh
```

---

## Development

### Backend

```bash
cd backend
go run cmd/server/main.go
go run cmd/worker/main.go
```

### Frontend

```bash
cd frontend
npm install
npm run dev
```

### Environment Variables

See `.env.example` for all available options. Key settings:

```env
# Server
APP_ENV=development
HTTP_PORT=8080
ADMIN_TOKEN=dev-admin-token

# Database
POSTGRES_DSN=postgres://chatio:chatio@localhost:5432/chatio_hub?sslmode=disable
ENCRYPTION_KEY=<exactly-32-bytes-in-production>

# Redis
REDIS_ADDR=localhost:6379

# AI Provider
EMBEDDING_PROVIDER=dashscope
DASHSCOPE_API_KEY=<your-api-key>

# CORS
CORS_ALLOWED_ORIGINS=http://localhost:5173,http://localhost:3000
```

---

## Security Checklist

- [x] API key encryption (AES-256-GCM)
- [x] Admin token constant-time comparison
- [x] CORS origin validation (production enforces non-wildcard)
- [x] Input validation and parameterized database queries
- [x] Message ownership validation (`site_key` + `visitor_id`)
- [x] SSE auth (`site_key` + `visitor_id` for widget, token for admin)
- [x] Production config validation (fails fast on defaults)
- [x] Trace sanitization (sensitive data hidden from widget)

---

## Roadmap

- [ ] Multi-language support (i18n)
- [ ] File upload in widget (images, documents)
- [ ] Rerank model integration (BGE, Cohere)
- [ ] Conversation export (CSV, JSON)
- [ ] Metrics & analytics dashboard
- [ ] Mobile-first widget redesign
- [ ] Voice message support
- [ ] CSAT (Customer Satisfaction) surveys

---

## Contributing

Contributions welcome! Please open an issue or PR.

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

---

## License

MIT License - see [LICENSE](LICENSE) for details.

---

## Acknowledgments

- Built with [Go](https://golang.org/), [React](https://react.dev/), [PostgreSQL](https://www.postgresql.org/)
- Inspired by modern customer support platforms like Intercom, Zendesk, and Freshdesk
- pgvector extension by [pgvector/pgvector](https://github.com/pgvector/pgvector)
- Hybrid retrieval techniques from RAG research papers

---

**Made with ☕ by a full-stack developer passionate about production-grade systems.**
