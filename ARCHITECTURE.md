# ChatioHub Architecture

This document describes the architecture implemented in the repository. Planned capabilities are listed separately and are not presented as current behavior.

## System Overview

ChatioHub has five runtime components:

```text
Visitor widget ──HTTP/SSE─┐
                          ├── Go API ── PostgreSQL + pgvector
Admin console ──HTTP/SSE──┘      │
                                 ├── Redis Stream ── Go worker ── AI provider
                                 └── Redis Pub/Sub ── SSE subscribers
```

- **Frontend**: a Chinese React admin console for conversations, execution traces, and knowledge documents.
- **Widget**: framework-free `widget.js` isolated in a Shadow DOM.
- **API**: Gin HTTP handlers, validation, authentication, and conversation-scoped SSE subscriptions.
- **Worker**: consumes AI-reply tasks, runs the agent loop, and persists assistant messages.
- **Data services**: PostgreSQL stores application data and vectors; Redis provides the task stream and message-push channel.

Docker Compose starts `postgres`, `redis`, `backend`, `worker`, and `frontend`. PostgreSQL and Redis are only exposed to the Compose network. The backend and frontend bind to host loopback ports 8080 and 5173.

## Visitor Message Flow

```text
1. widget.js creates or restores a visitor ID.
2. POST /api/widget/conversations creates a conversation bound to site_key + visitor_id.
3. POST /api/widget/messages validates both ownership fields.
4. A PostgreSQL transaction inserts the visitor message and updates conversation state.
5. The API publishes the visitor message for connected admin clients.
6. The API appends an AI task to the Redis Stream unless a human owns the conversation.
7. The worker consumes the task and runs the agent/tool loop.
8. The worker stores the assistant reply and detailed execution trace.
9. The worker publishes a message event through Redis Pub/Sub.
10. API instances send a sanitized event to widget clients and a detailed event to admin clients.
```

The PostgreSQL write and Redis enqueue are not one distributed transaction. If enqueueing fails after the visitor message is committed, the service keeps the message and moves the conversation to `needs_human` so it is not silently abandoned.

The widget polls the authenticated message-list endpoint as a fallback for unavailable SSE connections. On reconnect, `Last-Event-ID` is used to replay missed PostgreSQL messages.

## Admin Message Flow

Admin HTTP and SSE endpoints require the `X-Admin-Token` header. SSE uses fetch + ReadableStream so credentials do not need to appear in URLs.

An admin reply is written to PostgreSQL and published to the same Redis Pub/Sub channel. Widget and admin clients subscribed to that conversation receive the event intended for their client type.

## Queue Delivery and Idempotency

AI tasks use a Redis Stream consumer group:

- The API adds a task with `XADD`.
- The worker consumes new entries using `XREADGROUP`.
- Successful work is acknowledged with `XACK`.
- Entries pending for more than 60 seconds can be reclaimed with `XAUTOCLAIM`.
- Before generating an answer, the worker checks whether an assistant reply already exists for the visitor message.

This is an **at-least-once** delivery model with an application-level idempotency check. It is not exactly-once delivery.

## Agent Runtime

The runtime builds a prompt from recent messages and available long-term memories, calls the configured AI provider, and may execute these tools:

- `knowledge_search`
- `request_human_handoff`

Duplicate tool calls are skipped, knowledge searches have a bounded budget, and the total tool loop is capped to prevent infinite execution.

Supported provider adapters include OpenAI-compatible endpoints, Anthropic, Gemini, DeepSeek through OpenAI-compatible configuration, and a local mock provider. A provider is selected from the active settings at runtime. Network-level transient failures are retried once by the HTTP helper. OpenAI-compatible providers support streamed finalization after tool execution; other provider paths keep the completed-message fallback. The project does not perform automatic cross-provider failover.

## RAG Retrieval

### Ingestion

Knowledge documents are stored in PostgreSQL and split by the Markdown chunker. The chunker preserves heading paths, uses overlap around boundaries, and records chunk order and token estimates. Embeddings are generated in provider-sized batches and stored in `vector(768)` columns.

The current schema creates HNSW cosine indexes for knowledge chunks and agent memories.

### Retrieval

The Retriever implements two branches:

1. **Vector branch**: embeds the query and searches pgvector by cosine distance with a configurable threshold.
2. **Keyword branch**: preserves ASCII/API identifiers, expands Chinese text into overlapping 2–4 character n-grams, and applies weighted `ILIKE` matching to title, heading path, and content.

The keyword branch is not BM25 and does not use PostgreSQL full-text ranking.

The two ranked lists are fused using Reciprocal Rank Fusion:

```text
score(chunk) = sum(1 / (k + rank + 1)), k = 60
```

Results are limited to two chunks per document before the final top-k selection. If no embedder is configured, or query embedding fails, retrieval degrades to keyword-only search. No learned reranker is currently used.

The authenticated `/api/admin/knowledge/search` endpoint exposes this Retriever for direct retrieval verification.

## Conversation Ownership

Every widget conversation stores:

- `site_key`
- `visitor_id`

Widget message creation, message listing, and SSE registration require both values to match the stored conversation. A valid `site_key` identifies widget configuration; it is not treated as a secret by itself.

The migration adds `conversations.site_key` with `site_demo` as the default for legacy rows. Deployments that previously represented multiple sites need an explicit backfill plan before applying this version; older rows did not contain enough information to infer their original site.

## Trace Boundary

The worker stores a detailed execution trace with assistant messages. It may contain step content, tool names, memory metadata, timings, and token usage.

The two client surfaces receive different DTOs:

| Client | Trace field | Content |
|---|---|---|
| Admin REST/SSE | `reasoning_trace` | Detailed execution data for debugging |
| Widget REST/SSE | `processing_trace` | High-level titles, safe summaries, status, and duration |

`service.SanitizeTrace` maps internal steps to a small public vocabulary and does not copy raw step content, token usage, prompts, tool inputs, or result bodies. Knowledge search exposes only a result count.

## SSE Broker

Each API process owns an in-memory map of SSE subscribers grouped by conversation. Redis Pub/Sub delivers completed messages and best-effort streamed-finalization events to every API process, which ignores conversations with no local subscribers. Worker-side batching prevents one Redis publication per model token.

When broadcasting, the broker copies the relevant subscriber pointers while holding a read lock, then releases the lock before writing to client channels. Widget and admin payloads are serialized separately. Slow subscribers whose send buffer is full are removed.

The server sends keep-alive comments, clients reconnect with exponential backoff, and `Last-Event-ID` replays missed persisted messages from PostgreSQL. Transient deltas are intentionally not replayed; `message.completed` and authenticated polling reconcile the client with the final stored message.

## Security Controls

Implemented controls include:

- AES-256-GCM encryption for stored AI provider API keys.
- Constant-time comparison for the shared admin token.
- Production startup rejection for default admin/encryption secrets.
- Production rejection of wildcard or empty CORS origin configuration.
- Widget ownership checks using `site_key` and `visitor_id`.
- Separate public and admin execution-trace payloads.
- Parameterized SQL plus allowlists for dynamic update columns.
- Message length and status validation in service handlers.
- Widget Origin checking based on configured allowed origins.

The repository Nginx configuration provides TLS termination and reverse proxying. It does not currently define request-rate limiting. The admin console uses one shared token rather than user accounts or role-based access control.

## Failure Behavior

### Redis enqueue failure

The API retries queue setup/enqueue with short backoff. If all attempts fail after the visitor message was saved, it changes the conversation to `needs_human` and returns the saved message.

### Worker or provider failure

Unacknowledged Stream entries remain pending and can be reclaimed. Worker handling has bounded retry behavior and falls back to human attention when generation cannot complete.

### Embedding failure

Query-time embedding failures fall back to keyword retrieval. Document indexing failures are stored on the document record for admin inspection.

### Pub/Sub loss

Pub/Sub does not retain missed events. Widget and admin polling fetch persisted messages from PostgreSQL and repair the visible state.

## Deployment

Development:

```bash
docker compose up -d --build
```

Production must provide non-default values for:

- `ADMIN_TOKEN`
- `ENCRYPTION_KEY` (exactly 32 bytes)
- `CORS_ALLOWED_ORIGINS` (concrete origins, no wildcard)

Embedding configuration is selected using `EMBEDDING_PROVIDER`, its provider-specific API key, model, and dimensions. Changing embedding dimensions requires a schema change and reindex because the current vector columns are fixed at 768 dimensions.

## Verification

Unit and build checks:

```bash
cd backend && go test ./...
cd frontend && pnpm run build
```

With Docker services running:

```bash
bash backend/test_widget_ownership.sh
bash backend/test_trace_sanitization.sh
```

The integration scripts cover widget ownership and the public/admin trace boundary. They complement, rather than replace, the Go unit tests.

## Current Limitations

- Shared admin token; no user accounts or RBAC.
- No automatic cross-provider failover.
- No learned RAG reranker.
- Token streaming currently applies to final answers after tool execution on OpenAI-compatible providers; direct no-tool answers and other provider adapters use completed-message delivery.
- No request-rate limiting in the checked-in Nginx configuration.
- No distributed SSE subscriber registry; Redis only distributes events between API processes.
- Legacy multi-site conversations require manual `site_key` backfill.

These are deliberate boundaries of the current portfolio implementation, not completed features.
