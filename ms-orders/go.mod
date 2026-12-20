module github.com/eltonfullstack/saga-commerce/ms-orders

go 1.27.3

require (
	github.com/eltonfullstack/saga-commerce/ms-delivery v0.0.0
	github.com/eltonfullstack/saga-commerce/ms-inventory v0.0.0
	github.com/eltonfullstack/saga-commerce/ms-payments v0.0.0
	github.com/google/uuid v1.6.0
	github.com/jackc/pgx/v5 v5.13.0
	google.golang.org/grpc v1.86.0
	google.golang.org/protobuf v1.36.12
)

require (
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761 // indirect
	github.com/jackc/puddle/v2 v2.2.3 // indirect
	golang.org/x/net v0.65.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/text v0.45.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20260921155816-b14227669459 // indirect
)

replace github.com/eltonfullstack/saga-commerce/ms-inventory => ../ms-inventory

replace github.com/eltonfullstack/saga-commerce/ms-payments => ../ms-payments

replace github.com/eltonfullstack/saga-commerce/ms-delivery => ../ms-delivery
