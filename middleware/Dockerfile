FROM golang:1.25-alpine

WORKDIR /app

# Copy go.mod and go.sum for dependency resolution
COPY middleware/go.mod middleware/go.sum ./
RUN go mod download

# Copy proto definitions and middleware source
COPY proto ./proto
COPY middleware .

# Build the middleware binary
RUN go build -o middleware .

EXPOSE 8080
CMD ["./middleware"]