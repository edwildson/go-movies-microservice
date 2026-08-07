.PHONY: proto proto-tools

PROTOC ?= protoc
PROTO_DIR := proto
GEN_DIR := gen/go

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
