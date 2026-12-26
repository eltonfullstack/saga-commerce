# Saga Commerce

Projeto de comércio eletrônico composto por microsserviços em Go. O objetivo é
coordenar o processamento de pedidos com o padrão **Saga por orquestração**,
distribuindo as responsabilidades de estoque, pagamento e entrega entre serviços.

## Microsserviços

| Serviço | Responsabilidade | gRPC local |
| --- | --- | --- |
| [ms-orders](ms-orders/README.md) | Gerenciar pedidos e atuar como futuro orquestrador da saga. | `localhost:50051` |
| [ms-inventory](ms-inventory/) | Gerenciar operações de reserva e liberação de estoque. | `localhost:50052` |
| [ms-payments](ms-payments/) | Gerenciar a criação e o cancelamento de pagamentos. | `localhost:50053` |
| [ms-delivery](ms-delivery/) | Gerenciar a criação e a consulta de entregas. | `localhost:50054` |

O nome do diretório do serviço de pagamentos é `ms-payments`.

## Arquitetura e comunicação

Os serviços expõem APIs **gRPC**, com contratos definidos em Protocol Buffers
nos respectivos diretórios `api/proto`. O `ms-orders` possui clientes gRPC
para os demais serviços. O fluxo pretendido é coordenar estoque, pagamento e
entrega a partir de um pedido, incluindo compensações quando necessário.

**Estado atual:** a criação de um pedido apenas o valida e persiste como
`PENDING`. Os clientes e casos de uso para os outros serviços estão
configurados, mas `CreateOrder` ainda não executa a saga automaticamente nem
realiza compensações. A confirmação, o cancelamento e a marcação de falha são
operações explícitas sobre o pedido.

O ambiente Docker Compose inclui PostgreSQL, Redis e MongoDB. O PostgreSQL
possui bancos separados para os serviços; Redis é configurado para
`ms-inventory` e MongoDB para `ms-payments`.

## Execução local

É necessário ter Docker e Docker Compose. Na raiz do projeto:

```bash
docker compose -f deployments/docker-compose.yml up -d --build
```

O Compose cria os bancos PostgreSQL na inicialização de um volume novo, mas
**não executa automaticamente as migrations**. Para criar as tabelas de pedidos
e consultar exemplos de requisição, siga o [guia do ms-orders](ms-orders/README.md).

## Observabilidade

O ambiente inclui OpenTelemetry Collector, Prometheus, Grafana, Tempo e Loki.
Os serviços estão configurados para exportar telemetria para o collector.
O Grafana fica disponível em `http://localhost:3000` quando a stack estiver
em execução; consulte o [Docker Compose](deployments/docker-compose.yml) para
as configurações locais.

## Estrutura

- [`ms-orders/`](ms-orders/): pedidos e futura orquestração da saga.
- [`ms-inventory/`](ms-inventory/): estoque.
- [`ms-payments/`](ms-payments/): pagamentos.
- [`ms-delivery/`](ms-delivery/): entregas.
- [`deployments/`](deployments/): Docker Compose e configurações de infraestrutura
  e observabilidade.

Para executar os testes unitários de pedidos a partir da raiz:

```bash
go test ./ms-orders/...
```
