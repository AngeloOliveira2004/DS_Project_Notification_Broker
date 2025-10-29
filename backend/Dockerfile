FROM golang:1.25-alpine

WORKDIR /app

# Copy go.mod and go.sum first (from backend folder)
COPY backend/go.mod backend/go.sum ./
RUN go mod download

# Copy proto definitions and backend code
COPY proto ./proto
COPY backend .

RUN go build -o backend .

EXPOSE 8081
CMD ["./backend"]