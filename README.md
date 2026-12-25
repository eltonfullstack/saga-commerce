Saga Commerce

SEQUENCIA DE IMPLEMENTAÇOES PARA A COMUNICAÇÃO ORDERS + (INVENTORY, PAYMENT E DELIVERY)

01 - Config.go (Adicionar o endereço do serviço o quel queremos consumir)
02 - Criar a interface DeliveryGateway (Usecase)
03 - Criar em Usecase: create_delivery.go e get_delivery.go
04 - Criar delivery_grpc_client.go, na camada internal/infra (implementando os métodos CreateDelivery e GetDelivery)
05 - configurar a dependência do módulo ms-delivery no ms-orders + Dockerfile

Alterar o go.mod
go mod edit \
  -require=github.com/eltonfullstack/saga-commerce/ms-delivery@v0.0.0

go mod edit \
  -replace=github.com/eltonfullstack/saga-commerce/ms-delivery=../ms-delivery

Atualizar as dependencias:
GOWORK=off go mod tidy

Alterar o Dockerfile do ms-orders
COPY ms-orders/go.mod ms-orders/go.sum ./ms-orders/
COPY ms-inventory/go.mod ms-inventory/go.sum ./ms-inventory/
COPY ms-delivery/go.mod ms-delivery/go.sum ./ms-delivery/ (Adicionado)

WORKDIR /app/ms-orders

RUN go mod download

COPY ms-orders/ ./
COPY ms-inventory/ /app/ms-inventory/
COPY ms-delivery/ /app/ms-delivery/ (Adicionado)

Validar a compilação:
go build ./...

docker compose -f deployments/docker-compose.yml build ms-orders

06 - Bootstrap (grpc.go)

07 - DeliveryHandler

08 - Verificar bootstrap Delivery

09 - Docker compose
DELIVERY_GRPC_ADDRESS: "ms-delivery:50054"

10 - Criar cliente de diagnóstico

BANCO DE DADOS

01 - Criar o connection.go (infra/postgres)
02 - Implementar a inicialização no postgres no Bootstrap
03 - 


protoc \
  --proto_path=api/proto \
  --go_out=gen \
  --go_opt=paths=source_relative \
  --go-grpc_out=gen \
  --go-grpc_opt=paths=source_relative \
  order/v1/order.proto
