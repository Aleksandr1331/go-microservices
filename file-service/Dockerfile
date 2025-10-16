FROM golang:1.25-alpine AS builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -o file-service ./cmd/

# Runtime stage
FROM alpine:3.20
WORKDIR /app

COPY --from=builder /app/file-service .

RUN mkdir -p /app/uploads

EXPOSE 8080
CMD ["./file-service"]
