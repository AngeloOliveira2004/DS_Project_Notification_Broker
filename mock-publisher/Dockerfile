# -------------------------------
# Stage 1: Build
# -------------------------------
FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o mock-publisher ./main.go

# -------------------------------
# Stage 2: Run
# -------------------------------
FROM alpine:3.18

WORKDIR /app

COPY --from=builder /app/mock-publisher .

# Expose nothing; this just publishes messages
CMD ["./mock-publisher"]