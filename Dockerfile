# Multi-stage Docker build for Fragment Go application
FROM golang:1.24-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git nodejs npm

# Install Bun for Tailwind CSS
RUN npm install -g bun

# Install templ CLI
RUN go install github.com/a-h/templ/cmd/templ@v0.3.977

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Generate templ files
RUN templ generate

# Build Tailwind CSS
RUN bunx @tailwindcss/cli -i public/input.css -o public/output.css

# Build Go binary
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o fragment-go main.go

# Final stage
FROM alpine:latest

# Install runtime dependencies
RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copy binary from builder
COPY --from=builder /app/fragment-go .
COPY --from=builder /app/public ./public/

# Create non-root user
RUN adduser -D -g '' appuser
USER appuser

# Expose port (Railway will override with PORT env var)
EXPOSE 8080

# Start the application
CMD ["./fragment-go"]
