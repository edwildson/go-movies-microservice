# go-movies-microservice

API REST de filmes em Go com arquitetura hexagonal, API Gateway, serviço Movies (gRPC + consumer), MongoDB e mensageria agnóstica (RabbitMQ ou SQS/LocalStack).

## Dependências

- [Docker](https://docs.docker.com/get-docker/) e Docker Compose
- (opcional, desenvolvimento local) Go 1.25+, `protoc`, `protoc-gen-go`, `protoc-gen-go-grpc`

## Como executar

POST/DELETE são **assíncronos** via broker. Escolha um perfil:

```bash
# RabbitMQ
make up-rabbitmq

# SQS via LocalStack
make up-sqs
```

Parar:

```bash
make down
```

Serviços:

| Serviço | Porta | Descrição |
|---------|-------|-----------|
| gateway | `8080` | API REST + Swagger (GET sync / POST-DELETE async) |
| movies | `50051` | gRPC + consumer de comandos |
| mongo | `27017` | MongoDB (seed automático) |
| rabbitmq | `5672` / `15672` | Broker (perfil `rabbitmq`) |
| localstack | `4566` | SQS (perfil `sqs`) |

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

Criar filme (async → `202 Accepted`):

```bash
curl -s -X POST http://localhost:8080/movies \
  -H 'Content-Type: application/json' \
  -d '{"title":"Inception","year":"2010"}'
```

Resposta:

```json
{"title":"Inception","year":"2010","status":"accepted"}
```

Remover filme (async soft delete → `202 Accepted`):

```bash
curl -s -X DELETE http://localhost:8080/movies/8
```

Resposta:

```json
{"id":8,"status":"accepted"}
```

O consumer aplica soft delete (`deleted_at`). Após processar, o filme deixa de aparecer em `GET`.

## Estrutura da solução

```text
.
├── data/movies.json
├── docker-compose.yml
├── pkg/messaging/                # porta agnóstica + rabbitmq/sqs
├── proto/movies/v1/
├── gen/go/movies/v1/
├── services/
│   ├── gateway/                  # HTTP → gRPC (reads) + publish (writes)
│   └── movies/                   # gRPC + consumer de eventos
└── Makefile
```

## Geração do contrato gRPC

```bash
make proto-tools
make proto
```

## Testes

```bash
make test
```

- Com mocks: use cases em `application`
- Sem mocks: domain, repositório in-memory e processor de eventos

## Kubernetes (opcional)

Manifestos em `deploy/kubernetes/`.

```bash
docker build -t movies-service:local -f services/movies/Dockerfile .
docker build -t movies-gateway:local -f services/gateway/Dockerfile .
kubectl apply -k deploy/kubernetes
```
