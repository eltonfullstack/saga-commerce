package bootstrap

import (
	"context"
	"fmt"
	"net"

	orderv1 "github.com/eltonfullstack/saga-commerce/ms-orders/gen/order/v1"
	"github.com/eltonfullstack/saga-commerce/ms-orders/internal/config"
	grpchandler "github.com/eltonfullstack/saga-commerce/ms-orders/internal/handler/grpc"
	"google.golang.org/grpc"
)

func RunGRPC(ctx context.Context, cfg config.Config) error {
	listener, err := net.Listen(
		"tcp",
		fmt.Sprintf(":%s", cfg.GRPCPort),
	)
	if err != nil {
		return fmt.Errorf("listen grpc: %w", err)
	}
	defer listener.Close()

	server := grpc.NewServer()

	handler := grpchandler.NewOrderHandler()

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
