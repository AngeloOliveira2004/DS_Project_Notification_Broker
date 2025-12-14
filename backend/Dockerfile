# -------------------------------
# Stage 1: Build
# -------------------------------
FROM golang:1.24-alpine AS builder

# Install git and necessary tools
RUN apk add --no-cache git ca-certificates tzdata

# Set working directory
WORKDIR /app

# Copy go.mod and go.sum first to leverage Docker cache
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy all source code
COPY . .

# Build the Go binary
RUN go build -o backend ./main.go

# -------------------------------
# Stage 2: Run
# -------------------------------
FROM alpine:3.18

# Install tzdata for timezone support
RUN apk add --no-cache tzdata ca-certificates

# Set working directory
WORKDIR /app

# Copy binary from builder
COPY --from=builder /app/backend .

# Copy any additional required files (e.g., .env, configs)
COPY .env ./

# Expose the port
EXPOSE 8080

# Run the backend
CMD ["./backend"]