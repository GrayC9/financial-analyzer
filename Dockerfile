# Builder stage
FROM golang:1.24-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git ca-certificates

# Set working directory
WORKDIR /app

# Copy go mod files first for better caching
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o finance-app ./cmd/server/main.go

# Runtime stage
FROM alpine:3.19

# Install ca-certificates for HTTPS requests
RUN apk update && apk --no-cache add ca-certificates

# Set working directory
WORKDIR /app

# Copy binary from builder
COPY --from=builder /app/finance-app .

# Copy migrations folder (needed for database setup)
COPY --from=builder /app/migrations ./migrations

# Copy web folder (static files and templates)
COPY --from=builder /app/web ./web

# Expose application port
EXPOSE 8081

# Run the application
CMD ["./finance-app"]
