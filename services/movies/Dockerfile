# Build from repository root:
# docker build -f services/movies/Dockerfile .
FROM golang:1.25-alpine AS builder

WORKDIR /src
RUN apk add --no-cache git ca-certificates

COPY gen/go ./gen/go
COPY pkg/messaging ./pkg/messaging
COPY services/movies ./services/movies
COPY data/movies.json ./data/movies.json

WORKDIR /src/services/movies
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/movies ./cmd/server

FROM alpine:3.21
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=builder /out/movies /app/movies
COPY --from=builder /src/data/movies.json /data/movies.json

ENV MOVIES_GRPC_ADDR=:50051 \
    MONGO_URI=mongodb://mongo:27017 \
    MONGO_DB=movies \
    MONGO_COLLECTION=movies \
    MOVIES_SEED_FILE=/data/movies.json \
    MESSAGING_BROKER=rabbitmq \
    MESSAGING_QUEUE=movies.commands

EXPOSE 50051
ENTRYPOINT ["/app/movies"]
