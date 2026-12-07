# ==============================================================================
# AXIIS Backend — Dockerfile
# Multi-stage: build Go binary → copy ke alpine runtime (image kecil ~20MB)
#
# Build ulang:
#   docker compose up -d --build backend
# ==============================================================================

# ── Stage 1: build ────────────────────────────────────────────────────────────
FROM golang:alpine AS builder

WORKDIR /app

RUN apk add --no-cache git

# Cache dependensi
COPY go.mod go.sum ./
RUN go mod download

# Salin seluruh source
COPY . .

# Build binary statis — tidak butuh libc di runtime image
RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-s -w" \
    -o /axiis-backend \
    ./cmd/server

# ── Stage 2: runtime ──────────────────────────────────────────────────────────
FROM alpine:3.20

RUN apk add --no-cache \
    ca-certificates \
    tzdata \
    wget

WORKDIR /app

COPY --from=builder /axiis-backend .

# Direktori untuk file upload / storage
RUN mkdir -p /app/storage

EXPOSE 8080

ENTRYPOINT ["/app/axiis-backend"]
