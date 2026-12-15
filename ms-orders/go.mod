module github.com/eltonfullstack/saga-commerce/ms-orders

go 1.27.3

require (
	github.com/eltonfullstack/saga-commerce/ms-delivery v0.0.0
	github.com/eltonfullstack/saga-commerce/ms-inventory v0.0.0
	github.com/eltonfullstack/saga-commerce/ms-payments v0.0.0
	google.golang.org/grpc v1.86.0
	google.golang.org/protobuf v1.36.12
)

require (
	golang.org/x/net v0.60.0 // indirect
	golang.org/x/sys v0.48.0 // indirect
	golang.org/x/text v0.42.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20260921155816-b14227669459 // indirect
)

replace github.com/eltonfullstack/saga-commerce/ms-inventory => ../ms-inventory

replace github.com/eltonfullstack/saga-commerce/ms-payments => ../ms-payments

replace github.com/eltonfullstack/saga-commerce/ms-delivery => ../ms-delivery
