package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/eltonfullstack/saga-commerce/ms-payments/internal/bootstrap"
	"github.com/eltonfullstack/saga-commerce/ms-payments/internal/config"
)

func main() {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	cfg := config.Load()

	log.Printf("Starting payments gRPC server on port: %s", cfg.GRPCPort)

	if err := bootstrap.RunGRPC(ctx, cfg); err != nil {
		log.Fatalf("payments server failed: %v", err) // %v valor em formato padrão
	}

	log.Println("payments gRPC server stopped")
}
