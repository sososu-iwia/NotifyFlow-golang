FROM golang:1.22-alpine AS builder
WORKDIR /app
RUN apk add --no-cache git
COPY go.mod ./
RUN go mod tidy || true
COPY . .
RUN go get google.golang.org/grpc@v1.64.0
RUN go get google.golang.org/protobuf@v1.34.0
RUN go mod tidy
RUN go build -o payment-service ./cmd/payment-service

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/payment-service .
EXPOSE 8081 50051
CMD ["./payment-service"]
