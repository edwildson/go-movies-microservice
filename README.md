# go-movies-microservice

API REST de filmes em Go com arquitetura hexagonal, API Gateway, serviço Movies (gRPC) e MongoDB.

## Dependências

- [Docker](https://docs.docker.com/get-docker/) e Docker Compose
- (opcional, desenvolvimento local) Go 1.25+, `protoc`, `protoc-gen-go`, `protoc-gen-go-grpc`

## Como executar

Suba toda a stack com um único comando:

```bash
docker compose up --build
```

Serviços:

| Serviço | Porta | Descrição |
|---------|-------|-----------|
| gateway | `8080` | API REST + Swagger |
| movies | `50051` | gRPC MovieService |
| mongo | `27017` | MongoDB (seed automático com `data/movies.json`) |

Swagger UI: [http://localhost:8080/swagger/](http://localhost:8080/swagger/)

## Exemplos com curl

Listar filmes (paginado):

```bash
curl -s 'http://localhost:8080/movies?page=1&page_size=10'
```

Buscar por id:

```bash
curl -s http://localhost:8080/movies/8
```

Criar filme:

```bash
curl -s -X POST http://localhost:8080/movies \
  -H 'Content-Type: application/json' \
  -d '{"title":"Inception","year":"2010"}'
```

Remover filme (soft delete):

```bash
curl -i -X DELETE http://localhost:8080/movies/8
```

O `DELETE` marca o filme como removido (`deleted_at`) sem apagar o documento. Filmes soft-deleted deixam de aparecer em `GET /movies` e `GET /movies/{id}`.

## Estrutura da solução

```text
.
├── data/movies.json              # dataset do teste
├── docker-compose.yml
├── proto/movies/v1/              # contrato Protobuf
├── gen/go/movies/v1/             # stubs gerados
├── services/
│   ├── gateway/                  # API Gateway (HTTP → gRPC)
│   │   └── internal/
│   │       ├── adapters/httpapi
│   │       ├── adapters/grpcclient
│   │       ├── application
│   │       ├── domain
│   │       └── ports
│   └── movies/                   # microsserviço Movies
│       └── internal/
│           ├── adapters/grpcserver
│           ├── adapters/mongodb
│           ├── adapters/memory
│           ├── application
│           ├── domain
│           └── ports
└── Makefile
```

Arquitetura hexagonal: regras de negócio em `domain`/`application`, dependências externas isoladas em `adapters`, contratos em `ports`.

## Geração do contrato gRPC

```bash
make proto-tools
make proto
```

## Testes

```bash
go test ./services/movies/...
go test ./services/gateway/...
```

- Com mocks: use cases em `application`
- Sem mocks: domain e repositório in-memory

## Kubernetes (opcional)

Manifestos em `deploy/kubernetes/`.

```bash
docker build -t movies-service:local -f services/movies/Dockerfile .
docker build -t movies-gateway:local -f services/gateway/Dockerfile .
kubectl apply -k deploy/kubernetes
```
