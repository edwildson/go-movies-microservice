# Build from repository root:
# docker build -f services/gateway/Dockerfile .
FROM golang:1.25-alpine AS builder

WORKDIR /src
RUN apk add --no-cache git ca-certificates

COPY gen/go ./gen/go
COPY pkg/messaging ./pkg/messaging
COPY services/gateway ./services/gateway

WORKDIR /src/services/gateway
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/gateway ./cmd/server

FROM alpine:3.21
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=builder /out/gateway /app/gateway

ENV GATEWAY_HTTP_ADDR=:8080 \
    MOVIES_GRPC_ADDR=movies:50051 \
    MESSAGING_BROKER=rabbitmq \
    MESSAGING_QUEUE=movies.commands

EXPOSE 8080
ENTRYPOINT ["/app/gateway"]
