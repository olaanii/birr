# Multi-stage build for EthioWallet API
FROM golang:1.21-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git make gcc musl-dev

# Set working directory
WORKDIR /build

# Copy go mod files
COPY go.mod go.sum* ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the API binary
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -a -installsuffix cgo -ldflags="-w -s" -o ethiowallet-api ./cmd/api

# Final stage
FROM alpine:latest

# Install ca-certificates for HTTPS
RUN apk --no-cache add ca-certificates tzdata

# Set timezone
ENV TZ=Africa/Addis_Ababa

# Create non-root user
RUN addgroup -g 1000 ethiowallet && \
    adduser -D -u 1000 -G ethiowallet ethiowallet

# Set working directory
WORKDIR /app

# Copy binary from builder
COPY --from=builder /build/ethiowallet-api /app/ethiowallet-api

# Change ownership
RUN chown -R ethiowallet:ethiowallet /app

# Switch to non-root user
USER ethiowallet

# Expose port
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=10s --start-period=30s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/api/v1/health || exit 1

# Default command
CMD ["./ethiowallet-api"]
