package config

import "os"

type Config struct {
	GRPCPort    string
	DatabaseURL string
}

func Load() Config {
	port := os.Getenv("GRPC_PORT")
	if port == "" {
		port = "50054"
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		databaseURL = "postgres://saga_user:saga_local_password@localhost:5432/delivery?sslmode=disable"
	}

	return Config{
		GRPCPort:    port,
		DatabaseURL: databaseURL,
	}
}
