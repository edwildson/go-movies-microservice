.PHONY: help proto proto-tools test test-gateway test-movies test-messaging up up-rabbitmq up-sqs down

PROTOC ?= protoc
PROTO_DIR := proto
GEN_DIR := gen/go

help:
	@echo "Targets:"
	@echo "  make up              - sobe stack com RabbitMQ (alias de up-rabbitmq)"
	@echo "  make up-rabbitmq     - sobe mongo + rabbitmq + movies + gateway"
	@echo "  make up-sqs          - sobe mongo + localstack + movies + gateway"
	@echo "  make down            - para todos os containers"
	@echo "  make test            - roda testes de gateway, movies e messaging"
	@echo "  make proto           - gera stubs gRPC a partir do .proto"
	@echo "  make proto-tools     - instala protoc-gen-go e protoc-gen-go-grpc"

proto-tools:
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

proto:
	@mkdir -p $(GEN_DIR)
	$(PROTOC) \
		--proto_path=$(PROTO_DIR) \
		--go_out=$(GEN_DIR) --go_opt=module=github.com/edwildson/go-movies-microservice/gen/go \
		--go-grpc_out=$(GEN_DIR) --go-grpc_opt=module=github.com/edwildson/go-movies-microservice/gen/go \
		$(PROTO_DIR)/movies/v1/movies.proto

test-gateway:
	go test ./services/gateway/...

test-movies:
	go test ./services/movies/...

test-messaging:
	go test ./pkg/messaging/...

test: test-gateway test-movies test-messaging

up: up-rabbitmq

up-rabbitmq:
	MESSAGING_BROKER=rabbitmq docker compose --profile rabbitmq up --build

up-sqs:
	MESSAGING_BROKER=sqs docker compose --profile sqs up --build

down:
	docker compose --profile rabbitmq --profile sqs down
