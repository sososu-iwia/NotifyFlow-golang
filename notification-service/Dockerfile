FROM golang:1.22-alpine AS builder
WORKDIR /app
RUN apk add --no-cache git
COPY go.mod ./
RUN go mod tidy || true
COPY . .
RUN go mod tidy
RUN go build -o notification-service ./cmd/notification-service

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/notification-service .
CMD ["./notification-service"]
