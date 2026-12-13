package bootstrap

import (
	"context"
	"fmt"
	"net"

	"github.com/eltonfullstack/saga-commerce/ms-orders/internal/config"
	grpchandler "github.com/eltonfullstack/saga-commerce/ms-orders/internal/handler/grpc"
	"github.com/eltonfullstack/saga-commerce/ms-orders/internal/infra"
	"github.com/eltonfullstack/saga-commerce/ms-orders/internal/usecase"

	orderv1 "github.com/eltonfullstack/saga-commerce/ms-orders/gen/order/v1"

	"google.golang.org/grpc"
)

func RunGRPC(ctx context.Context, cfg config.Config) error {
	inventoryClient, err := infra.NewInventoryGRPCClient(
		cfg.InventoryGRPCAddress,
	)
	if err != nil {
		return fmt.Errorf("initialize inventory grpc client: %w", err)
	}
	defer inventoryClient.Close()

	reserveStockUseCase := usecase.NewReserveStockUseCase(
		inventoryClient,
	)

	listener, err := net.Listen(
		"tcp",
		fmt.Sprintf(":%s", cfg.GRPCPort),
	)
	if err != nil {
		return fmt.Errorf("listen grpc: %w", err)
	}
	defer listener.Close()

	server := grpc.NewServer()

	handler := grpchandler.NewOrderHandler(
		reserveStockUseCase,
	)

	orderv1.RegisterOrderServiceServer(server, handler)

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
