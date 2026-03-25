# syntax=docker/dockerfile:1.6

FROM golang:1.26 AS builder

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

COPY . .

# Build the API binary
RUN go build -o api_binary ./api/main.go

FROM debian:bookworm-slim

WORKDIR /app

# Copy the binary from builder
COPY --from=builder /app/api_binary /app/api_binary

# Ensure binary is executable
RUN chmod +x /app/api_binary

# Run the API
ENTRYPOINT ["/app/api_binary"]

CMD ["sleep", "9999"]