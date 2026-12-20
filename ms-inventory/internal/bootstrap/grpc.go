package bootstrap

import (
	"context"
	"fmt"
	"net"

	inventoryv1 "github.com/eltonfullstack/saga-commerce/ms-inventory/gen/inventory/v1"
	"github.com/eltonfullstack/saga-commerce/ms-inventory/internal/config"
	grpchandler "github.com/eltonfullstack/saga-commerce/ms-inventory/internal/handler/grpc"
	postgresinfra "github.com/eltonfullstack/saga-commerce/ms-inventory/internal/infra/postgres"
	redisinfra "github.com/eltonfullstack/saga-commerce/ms-inventory/internal/infra/redis"
	"google.golang.org/grpc"
)

func RunGRPC(ctx context.Context, cfg config.Config) error {

	dbPool, err := postgresinfra.NewConnection(
		ctx,
		cfg.DatabaseURL,
	)
	if err != nil {
		return fmt.Errorf("initialize postgres connection: %w", err)
	}
	defer dbPool.Close()

	redisClient, err := redisinfra.NewConnection(
		ctx,
		cfg.RedisAddress,
		cfg.RedisPassword,
		cfg.RedisDB,
	)
	if err != nil {
		return fmt.Errorf("initialize redis connection: %w", err)
	}
	defer redisClient.Close()

	listener, err := net.Listen(
		"tcp",
		fmt.Sprintf(":%s", cfg.GRPCPort),
	)
	if err != nil {
		return fmt.Errorf("listen grpc: %w", err)
	}
	defer listener.Close()

	server := grpc.NewServer()

	handler := grpchandler.NewInventoryHandler()

	inventoryv1.RegisterInventoryServiceServer(server, handler)

	errCh := make(chan error, 1)

	go func() {
		errCh <- server.Serve(listener)
	}()

	select {
	case <-ctx.Done():
		server.GracefulStop()
		return nil

	case err := <-errCh:
		return fmt.Errorf("serve grpc: %w", err)
	}
}
