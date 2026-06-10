# ChatioHub

ChatioHub is a lightweight AI customer support hub. The first MVP focuses on the Web Widget channel and the core AI reply pipeline.

## Backend Quick Start

Start dependencies and backend:

```powershell
docker compose up -d --build
```

Health endpoints:

```powershell
curl http://localhost:8080/api/system/health
curl http://localhost:8080/api/system/ready
```

Local backend development:

```powershell
cd backend
go mod tidy
go test ./...
go run ./cmd/server
```

The backend expects PostgreSQL and Redis to be available. See [backend/.env.example](backend/.env.example) for configuration.

