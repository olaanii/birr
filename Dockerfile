# Multi-stage build for EthiopiaChain Node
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

# Build the node binary
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -a -installsuffix cgo -ldflags="-w -s" -o ethiopia-chain ./cmd/node

# Final stage
FROM alpine:latest

# Install ca-certificates for HTTPS
RUN apk --no-cache add ca-certificates tzdata

# Set timezone
ENV TZ=Africa/Addis_Ababa

# Create non-root user
RUN addgroup -g 1000 ethiopia && \
    adduser -D -u 1000 -G ethiopia ethiopia

# Set working directory
WORKDIR /app

# Copy binary from builder
COPY --from=builder /build/ethiopia-chain /app/ethiopia-chain

# Copy genesis config (if exists)
COPY config/ /app/config/

# Change ownership
RUN chown -R ethiopia:ethiopia /app

# Switch to non-root user
USER ethiopia

# Expose ports
EXPOSE 26656 8545 8546 8080

# Health check
HEALTHCHECK --interval=30s --timeout=10s --start-period=60s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8545 || exit 1

# Default command (can be overridden)
CMD ["./ethiopia-chain", "--network", "testnet", "--datadir", "/data", "--genesis"]
