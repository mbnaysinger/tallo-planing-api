# ---------- Build ----------
FROM golang:1.26-alpine AS builder

WORKDIR /app

# Cache de dependências
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Binário estático (sem CGO) para rodar em imagem mínima
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /tallo-planning-api ./cmd/tallo-planning-api

# ---------- Runtime ----------
FROM alpine:3.21

RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S app && adduser -S app -G app

WORKDIR /app

COPY --from=builder /tallo-planning-api ./tallo-planning-api
# As migrations rodam automaticamente no start (golang-migrate, source file://db/migrations)
COPY --from=builder /app/db/migrations ./db/migrations

USER app

# Configuração via ambiente (ver README):
# DATABASE_URL (obrigatória) | JWT_SECRET (obrigatória, idêntica ao nayz-auth)
# NAYZ_AUTH_GRPC_URL (default localhost:50051) | PORT (default 8081)
EXPOSE 8081

ENTRYPOINT ["./tallo-planning-api"]
