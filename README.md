# Saga Commerce

## Sequência de implementações — comunicação Orders + Inventory, Payments e Delivery

### Integração do ms-delivery com ms-orders

1. Config.go — adicionar o endereço do serviço que queremos consumir.
2. Criar a interface `DeliveryGateway` no Use Case.
3. Criar os Use Cases:
   - `create_delivery.go`
   - `get_delivery.go`
4. Criar `delivery_grpc_client.go` na camada `internal/infra`, implementando os métodos `CreateDelivery` e `GetDelivery`.
5. Configurar a dependência do módulo `ms-delivery` no `ms-orders` e atualizar o Dockerfile.

#### Configuração do módulo

```bash
go mod edit \
  -require=github.com/eltonfullstack/saga-commerce/ms-delivery@v0.0.0

go mod edit \
  -replace=github.com/eltonfullstack/saga-commerce/ms-delivery=../ms-delivery
```

Atualizar as dependências:

```bash
GOWORK=off go mod tidy
```

#### Alterações no Dockerfile do ms-orders

```dockerfile
COPY ms-orders/go.mod ms-orders/go.sum ./ms-orders/
COPY ms-inventory/go.mod ms-inventory/go.sum ./ms-inventory/
COPY ms-delivery/go.mod ms-delivery/go.sum ./ms-delivery/

WORKDIR /app/ms-orders

RUN go mod download

COPY ms-orders/ ./
COPY ms-inventory/ /app/ms-inventory/
COPY ms-delivery/ /app/ms-delivery/
```

Validar a compilação:

```bash
go build ./...

docker compose -f deployments/docker-compose.yml build ms-orders
```

6. Bootstrap (`grpc.go`).
7. DeliveryHandler.
8. Verificar bootstrap do Delivery.
9. Configurar Docker Compose:

```yaml
DELIVERY_GRPC_ADDRESS: "ms-delivery:50054"
```

10. Criar cliente de diagnóstico.

### Banco de dados

1. Criar `connection.go` em `internal/infra/postgres`.
2. Implementar a inicialização do PostgreSQL no Bootstrap.

### Geração do código Protobuf

```bash
protoc \
  --proto_path=api/proto \
  --go_out=gen \
  --go_opt=paths=source_relative \
  --go-grpc_out=gen \
  --go-grpc_opt=paths=source_relative \
  order/v1/order.proto
```

---

## Observabilidade

Tecnologias utilizadas:

- OpenTelemetry
- Prometheus
- Grafana
- Tempo
- Loki

### Dependências Go

```bash
go get \
  go.opentelemetry.io/otel \
  go.opentelemetry.io/otel/sdk \
  go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc \
  go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc
```

### Componentes da stack

- **OpenTelemetry Collector:** recebe e encaminha os dados de telemetria.
- **Tempo:** armazenamento e consulta de traces.
- **Prometheus:** coleta e consulta de métricas.
- **Loki:** armazenamento e consulta de logs.
- **Grafana:** visualização e análise dos dados de observabilidade.


### Payload request order
{
  "customer_id": "550e8400-e29b-41d4-a716-446655440000",
  "items": [
    {
      "product_id": "550e8400-e29b-41d4-a716-446655440001",
      "quantity": 2
    }
  ]
}

### Response Create
{
    "order_id": "02119ab7-e14d-46f0-a9d2-22dd3e5568d4",
    "status": "PENDING"
}

Na criação de pedidos, dados inválidos (como UUIDs inválidos, quantidade
não positiva ou produtos duplicados) retornam o código gRPC `InvalidArgument`.
Falhas internas, como erros de persistência, retornam `Internal`.

### GET Order by ID
{
    "order_id": "02119ab7-e14d-46f0-a9d2-22dd3e5568d4"
}

### Response GET
{
    "items": [
        {
            "product_id": "550e8400-e29b-41d4-a716-446655440001",
            "quantity": 2
        }
    ],
    "order_id": "02119ab7-e14d-46f0-a9d2-22dd3e5568d4",
    "customer_id": "550e8400-e29b-41d4-a716-446655440000",
    "status": "FAILED"
}

### Confirmar, cancelar ou marcar pedido como falho

No Postman, crie uma requisição **gRPC**, informe `localhost:50051` e importe
o arquivo [`order.proto`](ms-orders/api/proto/order/v1/order.proto). Selecione
o serviço `order.v1.OrderService` e um dos métodos abaixo:

| Ação | Método | Status retornado |
| --- | --- | --- |
| Confirmar | `ConfirmOrder` | `CONFIRMED` |
| Cancelar | `CancelOrder` | `CANCELED` |
| Marcar como falho | `FailOrder` | `FAILED` |

Os três métodos recebem o mesmo payload na aba **Message**:

```json
{
  "order_id": "02119ab7-e14d-46f0-a9d2-22dd3e5568d4"
}
```

Substitua `order_id` pelo ID retornado ao criar o pedido e clique em **Invoke**.
Por exemplo, a resposta de `ConfirmOrder` será:

```json
{
  "orderId": "02119ab7-e14d-46f0-a9d2-22dd3e5568d4",
  "status": "CONFIRMED"
}
```

Cada operação só é permitida para pedidos com status `PENDING`. Para testar
os três métodos com sucesso, crie um pedido separado para cada teste. Use
`GetOrder` com o mesmo payload para consultar o status do pedido.