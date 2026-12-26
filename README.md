# Saga Commerce

Projeto de comércio eletrônico composto por microsserviços em Go. O objetivo é
coordenar o processamento de pedidos com o padrão **Saga por orquestração**,
distribuindo as responsabilidades de estoque, pagamento e entrega entre serviços.

## Tecnologias

| Logo | Tecnologia | Objetivo no projeto |
| --- | --- | --- |
| <img src="https://cdn.jsdelivr.net/gh/devicons/devicon@latest/icons/go/go-original.svg" alt="Go" width="48" height="48" /> | Go | Linguagem utilizada para implementar os microsserviços. |
| <img src="https://cdn.jsdelivr.net/gh/devicons/devicon@latest/icons/docker/docker-original.svg" alt="Docker" width="48" height="48" /> | Docker e Docker Compose | Criar imagens e executar os serviços e sua infraestrutura em contêineres. |
| <img src="https://cdn.jsdelivr.net/gh/devicons/devicon@latest/icons/kubernetes/kubernetes-original.svg" alt="Kubernetes" width="48" height="48" /> | Kubernetes | Organizar as configurações de implantação dos microsserviços. |
| <img src="https://cdn.jsdelivr.net/gh/devicons/devicon@latest/icons/githubactions/githubactions-original.svg" alt="GitHub Actions" width="48" height="48" /> | GitHub Actions (planejado) | Automatizar fluxos de integração e entrega contínuas no GitHub. |
| <img src="https://raw.githubusercontent.com/awslabs/aws-icons-for-plantuml/main/dist/Containers/ElasticKubernetesService.png" alt="Amazon EKS" width="48" height="48" /> | Amazon EKS | Executar futuramente os microsserviços em um cluster Kubernetes gerenciado na AWS. |
| <img src="https://cdn.jsdelivr.net/gh/devicons/devicon@latest/icons/grpc/grpc-original.svg" alt="gRPC" width="48" height="48" /> | gRPC | Expor as APIs e permitir a comunicação entre microsserviços. |
| <img src="https://cdn.jsdelivr.net/gh/devicons/devicon@latest/icons/postgresql/postgresql-original.svg" alt="PostgreSQL" width="48" height="48" /> | PostgreSQL | Persistir dados relacionais em bancos separados para os serviços. |
| <img src="https://cdn.jsdelivr.net/gh/devicons/devicon@latest/icons/redis/redis-original.svg" alt="Redis" width="48" height="48" /> | Redis | Disponibilizar armazenamento em memória para o serviço de estoque. |
| <img src="https://cdn.jsdelivr.net/gh/devicons/devicon@latest/icons/mongodb/mongodb-original.svg" alt="MongoDB" width="48" height="48" /> | MongoDB | Disponibilizar armazenamento documental para o serviço de pagamentos. |
| <img src="https://cdn.jsdelivr.net/gh/devicons/devicon@latest/icons/opentelemetry/opentelemetry-original.svg" alt="OpenTelemetry" width="48" height="48" /> | OpenTelemetry | Instrumentar os serviços e coletar e encaminhar dados de telemetria. |
| <img src="https://cdn.jsdelivr.net/gh/devicons/devicon@latest/icons/prometheus/prometheus-original.svg" alt="Prometheus" width="48" height="48" /> | Prometheus | Coletar e consultar métricas. |
| <img src="https://cdn.jsdelivr.net/gh/devicons/devicon@latest/icons/grafana/grafana-original.svg" alt="Grafana" width="48" height="48" /> | Grafana | Visualizar e analisar dados de observabilidade. |
| <img src="https://raw.githubusercontent.com/grafana/loki/main/docs/sources/logo.png" alt="Loki" width="48" height="48" /> | Loki | Armazenar e consultar logs. |
| <img src="https://cdn.jsdelivr.net/gh/devicons/devicon@latest/icons/grafana/grafana-original.svg" alt="Grafana Tempo" width="48" height="48" /> | Grafana Tempo | Armazenar e consultar rastreamentos distribuídos. |

## Arquitetura de alto nível (HLD)

```mermaid
%%{init: {"theme": "base", "themeVariables": {"primaryColor": "#ffffff", "primaryTextColor": "#000000", "primaryBorderColor": "#222222", "lineColor": "#222222", "edgeLabelBackground": "#f4f4f4", "fontSize": "16px"}}}%%
flowchart LR
    subgraph Architecture[" "]
    Client["Cliente gRPC<br/>(ex.: Postman)"]
    Orders["ms-orders<br/>Orquestrador Saga"]
    Inventory["ms-inventory"]
    Payments["ms-payments"]
    Delivery["ms-delivery"]
    OrdersDB[("PostgreSQL<br/>orders")]
    InventoryDB[("PostgreSQL<br/>inventory")]
    PaymentsDB[("PostgreSQL<br/>payments")]
    DeliveryDB[("PostgreSQL<br/>delivery")]
    Redis[("Redis")]
    MongoDB[("MongoDB")]
    Collector["OpenTelemetry<br/>Collector"]
    Prometheus["Prometheus"]
    Tempo["Tempo"]
    Loki["Loki"]
    Grafana["Grafana"]

    Client -->|gRPC| Orders
    Orders -.->|gRPC: estoque| Inventory
    Orders -.->|gRPC: pagamento| Payments
    Orders -.->|gRPC: entrega| Delivery
    Orders --> OrdersDB
    Inventory --> InventoryDB
    Inventory --> Redis
    Payments --> PaymentsDB
    Payments --> MongoDB
    Delivery --> DeliveryDB
    Orders -->|traces OTLP| Collector
    Inventory -.->|telemetria planejada| Collector
    Payments -.->|telemetria planejada| Collector
    Delivery -.->|telemetria planejada| Collector
    Collector -->|traces| Tempo
    Collector -->|logs recebidos| Loki
    Prometheus -->|coleta métricas| Collector
    Grafana -->|consulta| Prometheus
    Grafana -->|consulta| Tempo
    Grafana -->|consulta| Loki
    end

    classDef component fill:#ffffff,stroke:#222222,color:#000000,stroke-width:1.5px
    classDef datastore fill:#d6ebcf,stroke:#222222,color:#000000,stroke-width:1.5px
    class Client,Inventory,Payments,Delivery,Collector,Prometheus,Tempo,Loki,Grafana component
    style Orders fill:#27CCF5,stroke:#222222,color:#000000,stroke-width:1.5px
    style Architecture fill:#f4f4f4,stroke:#f4f4f4,color:#f4f4f4
    class OrdersDB,InventoryDB,PaymentsDB,DeliveryDB,Redis,MongoDB datastore
    linkStyle default stroke:#222222,stroke-width:1.5px,color:#000000
```

As linhas pontilhadas representam integrações planejadas. Para a Saga, os
clientes gRPC estão configurados, mas a criação do pedido ainda não aciona
automaticamente os demais serviços nem executa compensações. As conexões de
`ms-inventory`, `ms-payments` e `ms-delivery` com os bancos são inicializadas,
mas isso não indica que suas operações já persistam dados.

Na observabilidade, o `ms-orders` exporta traces. O envio de telemetria pelos
demais microsserviços está previsto, mas ainda não está implementado. Os
pipelines de métricas e logs estão configurados no collector, sem implicar que
os serviços já enviem esses sinais.

## Padrões utilizados

| Padrão | Objetivo |
| --- | --- |
| **Saga** | Coordena uma transação distribuída por meio de transações locais em cada microsserviço. Se uma etapa falhar, ações de compensação podem desfazer os efeitos das etapas anteriores. Neste projeto, o `ms-orders` foi pensado como orquestrador, mas o fluxo completo e as compensações ainda não são executados automaticamente. |
| **CQRS (Command Query Responsibility Segregation)** | Separa operações que alteram o estado (comandos) das que consultam dados (consultas), permitindo tratar cada tipo de operação de forma independente. |
| **Transactional Outbox** | Grava a alteração de negócio e a mensagem a ser publicada na mesma transação do banco de dados. Um processo separado publica as mensagens pendentes, evitando inconsistências entre persistir os dados e notificar outros serviços. |
| **Circuit Breaker** | Interrompe temporariamente chamadas a um serviço que apresenta falhas repetidas. Isso evita chamadas inúteis e ajuda a limitar falhas em cascata, permitindo novas tentativas após um intervalo. |
| **Idempotência** | Garante que repetir uma operação com a mesma solicitação produza o mesmo efeito que executá-la uma única vez, evitando duplicidades em cenários como retries de chamadas. |

## Microsserviços

| Serviço | Responsabilidade | gRPC local |
| --- | --- | --- |
| [ms-orders](ms-orders/README.md) | Gerenciar pedidos e atuar como futuro orquestrador da saga. | `localhost:50051` |
| [ms-inventory](ms-inventory/) | Gerenciar operações de reserva e liberação de estoque. | `localhost:50052` |
| [ms-payments](ms-payments/) | Gerenciar a criação e o cancelamento de pagamentos. | `localhost:50053` |
| [ms-delivery](ms-delivery/) | Gerenciar a criação e a consulta de entregas. | `localhost:50054` |

O nome do diretório do serviço de pagamentos é `ms-payments`.

## Fluxo

Os diagramas apresentam o fluxo planejado da saga. O `ms-orders` coordena cada
etapa, e o pagamento é a transação pivô, executada pelo `ms-payments`. A
integração com um gateway de pagamento e a execução automática da saga e de suas
compensações ainda não estão implementadas.

### Caminho feliz

```mermaid
%%{init: {"theme": "base", "themeVariables": {"primaryColor": "#ffffff", "primaryTextColor": "#000000", "primaryBorderColor": "#222222", "lineColor": "#222222", "edgeLabelBackground": "#f4f4f4", "fontSize": "16px"}}}%%
flowchart TB
    subgraph Flow[" "]
    subgraph Reservation["1. Reserva de estoque"]
    direction LR
    OrdersStart["ms-orders<br/>Pedido criado"]
    Inventory["ms-inventory<br/>Reservar estoque"]
    OrdersInventory["ms-orders"]
    OrdersStart -->|Solicita reserva| Inventory
    Inventory -->|Estoque reservado| OrdersInventory
    end

    subgraph Payment["2. Pagamento - pivô"]
    direction LR
    Payments["ms-payments<br/>Criar pagamento"]
    Gateway["Gateway de pagamento<br/>Processar pagamento"]
    PaymentsResult["ms-payments"]
    Payments -->|Envia pagamento| Gateway
    Gateway -->|Pagamento aprovado| PaymentsResult
    end

    subgraph Shipping["3. Entrega"]
    direction LR
    OrdersPayment["ms-orders"]
    Delivery["ms-delivery<br/>Criar entrega"]
    OrdersDone["ms-orders<br/>Pedido confirmado"]
    OrdersPayment -->|Solicita entrega| Delivery
    Delivery -->|Entrega criada| OrdersDone
    end

    Reservation -->|Solicita pagamento| Payment
    Payment -->|Confirma pagamento| Shipping
    end

    classDef component fill:#ffffff,stroke:#222222,color:#000000,stroke-width:1.5px
    class Inventory,Payments,Gateway,PaymentsResult,Delivery component
    classDef orders fill:#27CCF5,stroke:#222222,color:#000000,stroke-width:1.5px
    class OrdersStart,OrdersInventory,OrdersPayment,OrdersDone orders
    style Flow fill:#f4f4f4,stroke:#f4f4f4,color:#f4f4f4
    style Reservation fill:#f4f4f4,stroke:#f4f4f4,color:#000000
    style Payment fill:#f4f4f4,stroke:#f4f4f4,color:#000000
    style Shipping fill:#f4f4f4,stroke:#f4f4f4,color:#000000
    linkStyle default stroke:#222222,stroke-width:1.5px,color:#000000
```

### Compensação por falha no pagamento

Se o pagamento falhar antes da conclusão da transação pivô, o `ms-orders`
solicitará a liberação do estoque reservado e marcará o pedido como falho após
a confirmação da liberação. A entrega não será criada.

```mermaid
%%{init: {"theme": "base", "themeVariables": {"primaryColor": "#ffffff", "primaryTextColor": "#000000", "primaryBorderColor": "#222222", "lineColor": "#222222", "edgeLabelBackground": "#f4f4f4", "fontSize": "16px"}}}%%
flowchart TB
    subgraph Compensation[" "]
    subgraph Failure["1. Falha no pagamento"]
    direction LR
    GatewayFailure["Gateway de pagamento<br/>Pagamento recusado"]
    PaymentsFailure["ms-payments<br/>Pagamento não processado"]
    OrdersFailure["ms-orders"]
    GatewayFailure -->|Recusa confirmada| PaymentsFailure
    PaymentsFailure -->|Informa falha| OrdersFailure
    end

    subgraph Release["2. Compensação"]
    direction LR
    OrdersRelease["ms-orders"]
    InventoryRelease["ms-inventory<br/>Liberar estoque"]
    OrdersFailed["ms-orders<br/>Pedido marcado como falho"]
    OrdersRelease -->|Solicita liberação| InventoryRelease
    InventoryRelease -->|Estoque liberado| OrdersFailed
    end

    Failure -->|Inicia compensação| Release
    end

    classDef component fill:#ffffff,stroke:#222222,color:#000000,stroke-width:1.5px
    class GatewayFailure,PaymentsFailure,InventoryRelease component
    classDef orders fill:#27CCF5,stroke:#222222,color:#000000,stroke-width:1.5px
    class OrdersFailure,OrdersRelease,OrdersFailed orders
    style Compensation fill:#f4f4f4,stroke:#f4f4f4,color:#f4f4f4
    style Failure fill:#f4f4f4,stroke:#f4f4f4,color:#000000
    style Release fill:#f4f4f4,stroke:#f4f4f4,color:#000000
    linkStyle default stroke:#222222,stroke-width:1.5px,color:#000000
```

Uma resposta desconhecida do gateway, como um timeout, não confirma a falha:
o resultado deverá ser consultado ou reconciliado antes da compensação. Após o
pagamento confirmado, falhas na entrega deverão ser tratadas com novas tentativas
ou recuperação, pois a transação pivô já terá sido concluída.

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
