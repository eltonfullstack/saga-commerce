package config

import "os"

type Config struct {
	GRPCPort string
}

func Load() Config {
	port := os.Getenv("GRPC_PORT")
	if port == "" {
		port = "50054"
	}

	return Config{
		GRPCPort: port,
	}
}
