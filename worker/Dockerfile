# -------- Stage 1: Build --------
FROM golang:1.26 AS builder

WORKDIR /app

# 1. Cache dependencies
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

# 2. Copy full project
COPY . .

# 3. Build both workers with cache
RUN --mount=type=cache,target=/root/.cache/go-build \
    go build -o email_worker ./worker/email/email_worker.go && \
    go build -o booking_worker ./worker/booking/booking_worker.go

# -------- Stage 2: Runtime --------
FROM debian:bookworm-slim

WORKDIR /app

# Copy only binaries
COPY --from=builder /app/email_worker .
COPY --from=builder /app/booking_worker .

# Default command (overridden in docker-compose)
CMD ["./email_worker"]