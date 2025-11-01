FROM golang:1.25-alpine

WORKDIR /app

# Copy go.mod and go.sum
COPY backend/go.mod backend/go.sum ./
RUN go mod download

# Copy proto definitions and backend code
COPY proto ./proto
COPY backend .

# Build statically for Cloud Run
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o backend .

# Use the same port Cloud Run sets
ENV PORT=8080
EXPOSE 8080

CMD ["./backend"]
