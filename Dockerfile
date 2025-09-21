# Use official Go image as builder
FROM golang:1.22-alpine AS builder

# Install required packages
RUN apk add --no-cache gcc musl-dev sqlite-dev

# Set working directory
WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=1 GOOS=linux go build -a -installsuffix cgo -o forum ./cmd/forum

# Use alpine for final image
FROM alpine:latest

# Install required packages
RUN apk --no-cache add ca-certificates sqlite

# Set working directory
WORKDIR /root/

# Copy binary from builder
COPY --from=builder /app/forum .

# Copy web assets
COPY --from=builder /app/web ./web

# Create data directory for SQLite database
RUN mkdir -p data

# Expose port
EXPOSE 9000

# Run the application
CMD ["./forum"]