FROM golang:1.25-alpine AS builder

WORKDIR /src/backend

ARG GOPROXY=https://proxy.golang.org,direct
ENV GOPROXY=${GOPROXY}

COPY backend/go.mod backend/go.sum ./
RUN go mod download

COPY backend/ ./
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/server ./cmd/server
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/worker ./cmd/worker

FROM alpine:3.21

WORKDIR /app

RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S app \
    && adduser -S app -G app
ENV TZ=Asia/Shanghai
COPY --from=builder /out/server /app/server
COPY --from=builder /out/worker /app/worker

USER app
EXPOSE 8080

CMD ["/app/server"]
