package bootstrap

import (
	"context"
	"fmt"
	"net"

	paymentv1 "github.com/eltonfullstack/saga-commerce/ms-payments/gen/payment/v1"
	"github.com/eltonfullstack/saga-commerce/ms-payments/internal/config"
	grpchandler "github.com/eltonfullstack/saga-commerce/ms-payments/internal/handler/grpc"
	mongodbinfra "github.com/eltonfullstack/saga-commerce/ms-payments/internal/infra/mongodb"
	postgresinfra "github.com/eltonfullstack/saga-commerce/ms-payments/internal/infra/postgres"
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

	mongoClient, err := mongodbinfra.NewConnection(
		ctx,
		cfg.MongoDBURI,
	)
	if err != nil {
		return fmt.Errorf("initialize mongodb connection: %w", err)
	}
	defer func() {
		if err := mongoClient.Disconnect(context.Background()); err != nil {
			fmt.Printf("disconnect mongodb: %v\n", err)
		}
	}()

	listener, err := net.Listen(
		"tcp",
		fmt.Sprintf(":%s", cfg.GRPCPort),
	)
	if err != nil {
		return fmt.Errorf("listen grpc: %w", err)
	}
	defer listener.Close()

	server := grpc.NewServer()

	handler := grpchandler.NewPaymentHandler()

	paymentv1.RegisterPaymentServiceServer(server, handler)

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
