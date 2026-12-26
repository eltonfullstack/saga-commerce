# ms-orders

O `ms-orders` gerencia pedidos e é o serviço destinado a atuar como
**orquestrador da Saga** no Saga Commerce. Sua responsabilidade será coordenar
as etapas de estoque (`ms-inventory`), pagamento (`ms-payments`) e entrega
(`ms-delivery`), incluindo as compensações necessárias em caso de falha.

## Estado da implementação

Atualmente, o serviço expõe uma API gRPC para criar, consultar, confirmar,
cancelar e marcar pedidos como falhos, com persistência no PostgreSQL.
Há clientes gRPC e casos de uso configurados para os outros microsserviços,
mas **a orquestração automática da saga ainda não está implementada**:
`CreateOrder` não reserva estoque, não cria pagamento ou entrega e não executa
compensações. As alterações de status são realizadas por chamadas explícitas.

## Como executar

### Com Docker Compose

Na raiz do repositório, com Docker e Docker Compose instalados:

```bash
docker compose -f deployments/docker-compose.yml up -d --build
```

O PostgreSQL cria o banco `orders` automaticamente quando seu volume é
inicializado pela primeira vez, mas o Compose não aplica a migration.
Em um banco `orders` **novo, sem as tabelas do serviço**, execute uma vez:

```bash
docker compose -f deployments/docker-compose.yml exec -T postgres \
  psql -v ON_ERROR_STOP=1 -U saga_user -d orders \
  < ms-orders/migrations/000001_create_orders.up.sql
```

Em um banco existente, verifique o esquema e o histórico de migrations antes de
executar o SQL; esse comando não é idempotente. Depois da migration, o serviço
fica acessível em `localhost:50051`. Para verificar o estado e os logs:

```bash
docker compose -f deployments/docker-compose.yml ps
docker compose -f deployments/docker-compose.yml logs ms-orders
```

### Executando o serviço com Go

Com Go na versão indicada em [`go.mod`](go.mod), PostgreSQL acessível e a
migration aplicada, execute a partir da raiz:

```bash
go run ./ms-orders/cmd/grpc
```

As configurações podem ser definidas por variáveis de ambiente:

| Variável | Padrão local | Finalidade |
| --- | --- | --- |
| `GRPC_PORT` | `50051` | Porta do servidor gRPC. |
| `DATABASE_URL` | Conexão local com o banco `orders` | Conexão PostgreSQL; defina-a conforme seu ambiente. |
| `INVENTORY_GRPC_ADDRESS` | `localhost:50052` | Endereço do serviço de estoque. |
| `PAYMENT_GRPC_ADDRESS` | `localhost:50053` | Endereço do serviço de pagamentos. |
| `DELIVERY_GRPC_ADDRESS` | `localhost:50054` | Endereço do serviço de entregas. |
| `OTEL_SERVICE_NAME` | `ms-orders` | Nome do serviço na telemetria. |
| `OTEL_EXPORTER_OTLP_ENDPOINT` | `localhost:4317` | Endereço gRPC do OpenTelemetry Collector. |

Os endereços configurados pelo Compose usam os nomes dos serviços na rede
Docker; `localhost` é para processos executados na máquina anfitriã.

## Requisições no Postman

Esta API usa **gRPC**, não HTTP REST. Com o serviço em execução:

1. No Postman, crie uma requisição **gRPC** e informe `localhost:50051`.
2. Importe [`order.proto`](api/proto/order/v1/order.proto) e selecione o
   serviço `order.v1.OrderService`.
3. Escolha um método, preencha o campo **Message** com o payload e clique em
   **Invoke**.

Os exemplos abaixo usam os nomes dos campos do contrato `.proto`. Na
representação JSON do Protobuf, campos como `order_id` também podem aparecer
como `orderId`. Os IDs de pedidos nas respostas são gerados pelo serviço;
substitua-os pelos valores reais nas chamadas seguintes.

### CreateOrder

Cria e persiste um pedido com status inicial `PENDING`.

**Request:**

```json
{
  "customer_id": "550e8400-e29b-41d4-a716-446655440000",
  "items": [
    {
      "product_id": "550e8400-e29b-41d4-a716-446655440001",
      "quantity": 2
    }
  ]
}
```

**Response de exemplo:**

```json
{
  "orderId": "02119ab7-e14d-46f0-a9d2-22dd3e5568d4",
  "status": "PENDING"
}
```

O cliente e os produtos devem ter UUIDs válidos e diferentes do UUID zero.
É necessário pelo menos um item, com quantidade positiva; produtos não podem
ser repetidos no mesmo pedido.

### GetOrder

Consulta um pedido existente, incluindo seus itens.

**Request:**

```json
{
  "order_id": "02119ab7-e14d-46f0-a9d2-22dd3e5568d4"
}
```

**Response de exemplo:**

```json
{
  "orderId": "02119ab7-e14d-46f0-a9d2-22dd3e5568d4",
  "customerId": "550e8400-e29b-41d4-a716-446655440000",
  "status": "PENDING",
  "items": [
    {
      "productId": "550e8400-e29b-41d4-a716-446655440001",
      "quantity": 2
    }
  ]
}
```

### ConfirmOrder

Confirma um pedido que esteja em `PENDING`.

**Request:**

```json
{
  "order_id": "02119ab7-e14d-46f0-a9d2-22dd3e5568d4"
}
```

**Response de exemplo:**

```json
{
  "orderId": "02119ab7-e14d-46f0-a9d2-22dd3e5568d4",
  "status": "CONFIRMED"
}
```

### CancelOrder

Cancela um pedido que esteja em `PENDING`.

**Request:**

```json
{
  "order_id": "02119ab7-e14d-46f0-a9d2-22dd3e5568d4"
}
```

**Response de exemplo:**

```json
{
  "orderId": "02119ab7-e14d-46f0-a9d2-22dd3e5568d4",
  "status": "CANCELED"
}
```

### FailOrder

Marca como falho um pedido que esteja em `PENDING`.

**Request:**

```json
{
  "order_id": "02119ab7-e14d-46f0-a9d2-22dd3e5568d4"
}
```

**Response de exemplo:**

```json
{
  "orderId": "02119ab7-e14d-46f0-a9d2-22dd3e5568d4",
  "status": "FAILED"
}
```

As três alterações de status só são permitidas a partir de `PENDING`.
Para testar cada uma com sucesso, crie um pedido separado. Uma transição não
altera estoque, pagamento ou entrega na implementação atual.

### Erros gRPC

| Código | Exemplos |
| --- | --- |
| `InvalidArgument` | Campo obrigatório ausente, UUID malformado, quantidade inválida ou produtos duplicados. |
| `NotFound` | Pedido não encontrado na consulta ou atualização. |
| `FailedPrecondition` | Tentativa de alterar o status de um pedido que não está em `PENDING`. |
| `Internal` | Falha interna, como erro de persistência. |

## Testes

Na raiz do repositório:

```bash
go test ./ms-orders/...
go test -cover ./ms-orders/...
```

Os testes unitários de domínio, casos de uso e handler utilizam repositórios
falsos e não precisam de um banco ou de outros serviços em execução.
