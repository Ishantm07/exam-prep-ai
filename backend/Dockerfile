# Build Stage
FROM golang:1.24-alpine AS builder

WORKDIR /app

# Copy go mod and sum files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application (CGO disabled for PostgreSQL-only production build)
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o examprep-backend ./cmd/server/

# Run Stage
FROM alpine:latest

# Install runtime dependencies
RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

# Copy binary from builder
COPY --from=builder /app/examprep-backend .

# Create uploads directory
RUN mkdir -p uploads

# Expose port (Render injects PORT env var)
EXPOSE 8080

# Command to run
CMD ["./examprep-backend"]
