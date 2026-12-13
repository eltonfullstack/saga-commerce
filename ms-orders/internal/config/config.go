package config

import "os"

type Config struct {
	GRPCPort             string
	InventoryGRPCAddress string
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

	return Config{
		GRPCPort:             port,
		InventoryGRPCAddress: inventoryAddress,
	}
}
