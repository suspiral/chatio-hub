# ChatIO Hub

**AI-first customer support hub with seamless human handoff.**

ChatIO Hub is a lightweight, self-hosted customer support platform that combines AI automation with human agent capabilities. It handles routine inquiries with AI while intelligently escalating complex cases to human support.

## ✨ Features (Phase 1)

### Core Capabilities
- **Web Widget**: Embeddable chat widget with real-time messaging
- **AI Auto-Reply**: Automatic responses powered by configurable AI providers
- **Human Handoff**: Seamless escalation from AI to human agents
- **Admin Dashboard**: Conversation management and real-time agent interface
- **FAQ Management**: Knowledge base for AI to reference
- **Multi-Provider AI**: Support for OpenAI, Anthropic, and custom providers

### State Machine
```
open → pending (visitor message)
pending → needs_human (AI failure)
needs_human → human_active (admin takeover)
human_active → open (return to AI)
any → closed (close conversation)
```

**Key behaviors:**
- In `human_active` state: visitor messages don't trigger AI
- In `closed` state: visitor messages are rejected
- WebSocket real-time push for both AI and admin messages

## 🚀 Quick Start

### Prerequisites
- Docker & Docker Compose
- Node.js 18+ (for local frontend dev)
- Go 1.21+ (for local backend dev)

### Start All Services

```bash
docker compose up -d --build
```

This starts:
- **Backend API** (port 8080)
- **Worker** (AI reply processor)
- **Frontend** (port 5173)
- **PostgreSQL** (port 5432)
- **Redis** (port 6379)

### Access the Application

- **Admin Dashboard**: http://localhost:5173
- **Widget Demo**: http://localhost:5173/examples/widget-test.html
- **Admin Token**: `dev-admin-token`

### Health Check

```bash
curl http://localhost:8080/api/system/health
curl http://localhost:8080/api/system/ready
```

## 📖 User Guide

### 1. Configure AI Provider

Open Admin Dashboard → AI Providers:

1. Click "Add Provider"
2. Select provider type (OpenAI/Anthropic/Custom)
3. Enter API key
4. Set as default
5. Test the connection

**Development mode:** A mock provider is pre-configured for testing without API keys.

### 2. Add FAQs (Optional)

FAQs help AI provide accurate answers:

1. Go to Admin Dashboard → FAQs
2. Add questions and answers
3. Add keywords for matching
4. Enable/disable as needed

### 3. Embed the Widget

Add to your website:

```html
<script>
  window.ChatioHub = {
    siteKey: "site_demo",
    apiBase: "http://localhost:8080"
  };
</script>
<script async src="http://localhost:5173/widget.js"></script>
```

### 4. Handle Conversations

**Visitor sends message:**
- Widget → Backend API → Redis Stream
- Worker picks up task → Calls AI → Saves reply
- Reply pushed via WebSocket → Appears in widget

**AI fails (rate limit, timeout, etc.):**
- Conversation status changes to `needs_human` (red badge)
- Admin sees alert in dashboard

**Admin takes over:**
1. Click "Take Over" → Status becomes `human_active` (blue)
2. Type reply and send
3. Visitor sees admin message in real-time
4. Further visitor messages don't trigger AI

**Return to AI:**
- Click "Return to AI" → Status becomes `open`
- Next visitor message triggers AI again

**Close conversation:**
- Click "Close" → Status becomes `closed`
- Visitor cannot send more messages

## 🛠️ Development

### Backend

```bash
cd backend
go mod tidy
go test ./...
go run ./cmd/server
```

Run worker in another terminal:

```bash
cd backend
go run ./cmd/worker
```

Environment variables (see `backend/.env.example`):
- `DATABASE_URL`: PostgreSQL connection string
- `REDIS_URL`: Redis connection string
- `ENCRYPTION_KEY`: For encrypting AI API keys
- `ADMIN_TOKEN`: Admin authentication token

### Frontend

```bash
cd frontend
npm install
npm run dev
```

Build for production:

```bash
npm run build
```

### Database Migrations

Migrations run automatically on backend startup. SQL files in `backend/migrations/`.

### Testing

**Backend tests:**
```bash
cd backend
go test ./...
```

**Frontend build check:**
```bash
cd frontend
npm run build
```

**Phase 1 acceptance test:**
See [PHASE1_CHECKLIST.md](./PHASE1_CHECKLIST.md) for manual testing guide.

## 📝 API Reference

### Widget API

**Create conversation:**
```
POST /api/widget/conversations
{
  "site_key": "site_demo",
  "visitor_id": "visitor-123"
}
```

**Send message:**
```
POST /api/widget/messages
{
  "site_key": "site_demo",
  "conversation_id": "conv-xyz",
  "visitor_id": "visitor-123",
  "content": "Hello"
}
```

**List messages:**
```
GET /api/widget/conversations/:id/messages?after_id=&limit=50
```

**WebSocket:**
```
ws://localhost:8080/api/widget/ws/:conversation_id
```

### Admin API

All admin endpoints require `Authorization: Bearer <token>` header.

**List conversations:**
```
GET /api/admin/conversations?page=1&page_size=20&keyword=&status=
```

**Update conversation status:**
```
PATCH /api/admin/conversations/:id
{
  "status": "human_active"  // open | needs_human | human_active | closed
}
```

**Send admin message:**
```
POST /api/admin/conversations/:id/messages
{
  "content": "How can I help you?"
}
```

**Manage FAQs:**
```
GET    /api/admin/faqs
POST   /api/admin/faqs
PATCH  /api/admin/faqs/:id
DELETE /api/admin/faqs/:id
```

**Manage AI Provider Settings:**
```
GET    /api/admin/ai-provider-settings
PUT    /api/admin/ai-provider-settings
DELETE /api/admin/ai-provider-settings/:id
```

## 🏗️ Architecture

```
┌─────────────┐         ┌─────────────┐
│   Widget    │ ◄─────► │   Backend   │
│ (Frontend)  │  HTTP/  │   (Go API)  │
└─────────────┘  WS     └─────────────┘
                              │
                   ┌──────────┴──────────┐
                   │                     │
              ┌────▼────┐          ┌────▼────┐
              │  Redis  │          │   PG    │
              │ Streams │          │   DB    │
              └────┬────┘          └─────────┘
                   │
              ┌────▼────┐
              │  Worker │
              │ (Go AI) │
              └─────────┘
                   │
              ┌────▼────┐
              │AI Model │
              │Provider │
              └─────────┘
```

**Components:**
- **Backend API**: REST API + WebSocket server
- **Worker**: Background job processor for AI replies
- **Frontend**: React SPA (admin dashboard + widget)
- **PostgreSQL**: Primary data store
- **Redis**: Message queue (Streams) and pub/sub

## 📦 Project Structure

```
chatio-hub/
├── backend/
│   ├── cmd/
│   │   ├── server/      # API server entrypoint
│   │   └── worker/      # Worker entrypoint
│   ├── internal/
│   │   ├── ai/          # AI provider abstraction
│   │   ├── api/         # HTTP handlers
│   │   ├── model/       # Domain models
│   │   ├── repository/  # Data access layer
│   │   ├── service/     # Business logic
│   │   ├── queue/       # Redis Streams wrapper
│   │   └── websocket/   # WebSocket hub
│   └── migrations/      # SQL migrations
├── frontend/
│   ├── src/
│   │   ├── pages/       # Admin pages
│   │   ├── widget/      # Widget embed code
│   │   └── components/  # Shared UI components
│   └── public/
└── docker-compose.yml   # Local dev stack
```

## 🔒 Security Notes

**For production:**
- Change `ADMIN_TOKEN` from default value
- Use strong `ENCRYPTION_KEY` (32 bytes base64)
- Enable HTTPS
- Configure `allowed_origins` in widget settings
- Set up proper firewall rules
- Use environment variables, not .env files

## 📄 License

MIT

## 🗺️ Roadmap

**Phase 1** (Current):
- ✅ Web widget with AI auto-reply
- ✅ Human handoff and admin interface
- ✅ FAQ management
- ✅ Multi-provider AI support

**Phase 2** (Planned):
- [ ] Agent assignment and routing
- [ ] Canned responses
- [ ] Conversation tags and notes
- [ ] Analytics dashboard
- [ ] Email channel
- [ ] Mobile app (admin)

**Phase 3** (Future):
- [ ] Team collaboration
- [ ] SLA tracking
- [ ] Advanced routing rules
- [ ] Custom integrations
- [ ] Multi-language support
