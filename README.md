# go-movies-microservice

API REST de filmes em Go com arquitetura hexagonal, API Gateway, serviço Movies (gRPC) e MongoDB.

## Geração do contrato gRPC

```bash
make proto
```

Requer `protoc`, `protoc-gen-go` e `protoc-gen-go-grpc` (`make proto-tools`).
