
# Stage 1: Build
FROM golang:1.27-alpine AS builder

WORKDIR /app

# Copy dependency files
# COPY go.mod go.sum ./

# Download dependencies
# RUN go mod download

# Copy source code
COPY . .

# Build binary
RUN CGO_ENABLED=0 GOOS=linux go build -o server .

# Stage 2: Runtime
FROM alpine:latest

WORKDIR /app

# Copy compiled binary
COPY --from=builder /app/server .

# Expose application port
EXPOSE 8080

# Start application
ENTRYPOINT ["./server"]
