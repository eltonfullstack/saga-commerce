package config

import "os"

type Config struct {
	GRPCPort      string
	DatabaseURL   string
	RedisAddress  string
	RedisPassword string
	RedisDB       int
}

func Load() Config {
	port := os.Getenv("GRPC_PORT")

	if port == "" {
		port = "50052"
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		databaseURL = "postgres://saga_user:saga_local_password@localhost:5432/inventory?sslmode=disable"
	}

	redisAddress := os.Getenv("REDIS_ADDRESS")
	if redisAddress == "" {
		redisAddress = "localhosr:6379"
	}

	redisPassword := os.Getenv("REDIS_PASSWORD")

	return Config{
		GRPCPort:      port,
		DatabaseURL:   databaseURL,
		RedisAddress:  redisAddress,
		RedisPassword: redisPassword,
		RedisDB:       0,
	}
}
