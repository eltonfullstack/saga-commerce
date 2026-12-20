package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/eltonfullstack/saga-commerce/ms-inventory/internal/bootstrap"
	"github.com/eltonfullstack/saga-commerce/ms-inventory/internal/config"
)

func main() {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	cfg := config.Load()

	log.Printf("Starting inventory gRPC server on port: %s", cfg.GRPCPort)

	if err := bootstrap.RunGRPC(ctx, cfg); err != nil {
		log.Fatalf("Inventory server failed: %v", err) // %v valor em formato padrão
	}
}
