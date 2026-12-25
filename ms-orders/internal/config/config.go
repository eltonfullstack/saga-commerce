package config

import "os"

type Config struct {
	GRPCPort             string
	InventoryGRPCAddress string
	PaymentGRPCAddress   string
	DeliveryGRPCAddress  string
	DatabaseURL          string
	ServiceName          string
	OTLPEndpoint         string
}

func Load() Config {
	port := os.Getenv("GRPC_PORT")
	if port == "" {
		port = "50051"
	}

	inventoryAddress := os.Getenv("INVENTORY_GRPC_ADDRESS")
	if inventoryAddress == "" {
		inventoryAddress = "localhost:50052"
	}

	paymentAddress := os.Getenv("PAYMENT_GRPC_ADDRESS")
	if paymentAddress == "" {
		paymentAddress = "localhost:50053"
	}

	deliveryAddress := os.Getenv("DELIVERY_GRPC_ADDRESS")
	if deliveryAddress == "" {
		deliveryAddress = "localhost:50054"
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		databaseURL = "postgres://saga_user:saga_local_password@localhost:5432/orders?sslmode=disable"
	}

	serviceName := os.Getenv("OTEL_SERVICE_NAME")
	if serviceName == "" {
		serviceName = "ms-orders"
	}

	otelEndpoint := os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT")
	if otelEndpoint == "" {
		otelEndpoint = "localhost:4317"
	}

	return Config{
		GRPCPort:             port,
		InventoryGRPCAddress: inventoryAddress,
		PaymentGRPCAddress:   paymentAddress,
		DeliveryGRPCAddress:  deliveryAddress,
		DatabaseURL:          databaseURL,
		ServiceName:          serviceName,
		OTLPEndpoint:         otelEndpoint,
	}
}
