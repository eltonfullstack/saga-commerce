package config

import "os"

type Config struct {
	GRPCPort        string
	DatabaseURL     string
	MongoDBURI      string
	MongoDBDatabase string
}

func Load() Config {

	port := os.Getenv("GRPC_PORT")
	if port == "" {
		port = "50053"
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		databaseURL = "postgres://saga_user:saga_local_password@localhost:5432/payments?sslmode=disable"
	}

	mongoDBURI := os.Getenv("MONGODB_URI")
	if mongoDBURI == "" {
		mongoDBURI = "mongodb://localhost:27017"
	}

	mongoDBDatabase := os.Getenv("MONGODB_DATABASE")
	if mongoDBDatabase == "" {
		mongoDBDatabase = "payments"
	}

	return Config{
		GRPCPort:        port,
		DatabaseURL:     databaseURL,
		MongoDBURI:      mongoDBURI,
		MongoDBDatabase: mongoDBDatabase,
	}
}
