# ── Stage 1: Build binary ─────────────────────────────────────────────
FROM golang:1.23-alpine AS builder

WORKDIR /app

RUN apk add --no-cache git ca-certificates

COPY go.mod go.sum* ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /omahku-api cmd/server/main.go

# ── Stage 2: Minimal runtime image ────────────────────────────────────
FROM alpine:3.20

WORKDIR /app

RUN apk add --no-cache ca-certificates tzdata

COPY --from=builder /omahku-api /app/omahku-api

ENV PORT=8080
ENV APP_ENV=production

EXPOSE 8080

CMD ["/app/omahku-api"]
