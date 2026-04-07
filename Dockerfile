FROM golang:1.21-alpine AS builder

WORKDIR /app

# Install build dependencies
RUN apk add --no-cache git tzdata

# Copy go mod and download dependencies
COPY go.mod go.sum* ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -o bot cmd/bot/main.go

# Final stage
FROM alpine:3.19

WORKDIR /app

# Add required certificates & tzdata
RUN apk add --no-cache ca-certificates tzdata

# Copy binary from builder
COPY --from=builder /app/bot .

# Expose port (for Webhook in production)
EXPOSE 8080

CMD ["./bot"]
