# ChatioHub

ChatioHub is a lightweight AI customer support hub. The first MVP focuses on the Web Widget channel and the core AI reply pipeline.

## Backend Quick Start

Start the full local stack:

```powershell
docker compose up -d --build
```

Health endpoints:

```powershell
curl http://localhost:8080/api/system/health
curl http://localhost:8080/api/system/ready
```

Admin endpoints use a simple development token:

```powershell
$headers = @{ "X-Admin-Token" = "dev-admin-token" }
```

Create an FAQ:

```powershell
$faqJson = @{
  question = "是否支持私有部署？"
  answer = "支持，可以通过 Docker Compose 一键部署。"
  keywords = @("私有部署", "Docker")
  enabled = $true
} | ConvertTo-Json -Depth 8

Invoke-RestMethod `
  -Method Post `
  -Uri http://localhost:8080/api/admin/faqs `
  -Headers $headers `
  -ContentType "application/json; charset=utf-8" `
  -Body ([System.Text.Encoding]::UTF8.GetBytes($faqJson))
```

Create a widget conversation and message:

```powershell
$convJson = @{ site_key = "site_demo"; visitor_id = "visitor_demo" } | ConvertTo-Json
$conv = Invoke-RestMethod `
  -Method Post `
  -Uri http://localhost:8080/api/widget/conversations `
  -ContentType "application/json; charset=utf-8" `
  -Body ([System.Text.Encoding]::UTF8.GetBytes($convJson))

$conversationId = $conv.data.id

$messageJson = @{
  site_key = "site_demo"
  conversation_id = $conversationId
  visitor_id = "visitor_demo"
  client_message_id = "client_msg_1"
  content = "是否支持私有部署？"
} | ConvertTo-Json

Invoke-RestMethod `
  -Method Post `
  -Uri http://localhost:8080/api/widget/messages `
  -ContentType "application/json; charset=utf-8" `
  -Body ([System.Text.Encoding]::UTF8.GetBytes($messageJson))
```

The worker consumes `ai.reply.requested` from Redis Streams and writes an assistant reply. By default, the seeded AI provider is `mock`, so the pipeline works without a real model key.

Open the demo UI:

```text
http://localhost:5173
```

Open the standalone widget test page:

```text
http://localhost:5173/examples/widget-test.html
```

Embed the widget on a test page:

```html
<script>
  window.ChatioHub = {
    siteKey: "site_demo",
    apiBase: "http://localhost:8080"
  };
</script>
<script async src="http://localhost:5173/widget.js"></script>
```

Local backend development:

```powershell
cd backend
go mod tidy
go test ./...
go run ./cmd/server
```

Run the worker locally in another terminal:

```powershell
cd backend
go run ./cmd/worker
```

The backend expects PostgreSQL and Redis to be available. See [backend/.env.example](backend/.env.example) for configuration.

Local frontend development:

```powershell
cd frontend
npm install
npm run dev
```
