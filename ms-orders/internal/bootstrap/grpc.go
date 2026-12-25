package bootstrap

import (
	"context"
	"fmt"
	"net"

	"github.com/eltonfullstack/saga-commerce/ms-orders/internal/config"
	grpchandler "github.com/eltonfullstack/saga-commerce/ms-orders/internal/handler/grpc"
	"github.com/eltonfullstack/saga-commerce/ms-orders/internal/infra"
	"github.com/eltonfullstack/saga-commerce/ms-orders/internal/usecase"

	postgresinfra "github.com/eltonfullstack/saga-commerce/ms-orders/internal/infra/postgres"

	orderv1 "github.com/eltonfullstack/saga-commerce/ms-orders/gen/order/v1"

	"google.golang.org/grpc"
)

func RunGRPC(ctx context.Context, cfg config.Config) error {
	// PostgreSQL connection
	dbPool, err := postgresinfra.NewConnection(
		ctx,
		cfg.DatabaseURL,
	)
	if err != nil {
		return fmt.Errorf("initialize postgres connection: %w", err)
	}
	defer dbPool.Close()

	// Order repository
	orderRepository := postgresinfra.NewOrderRepository(dbPool)

	// Inventory gRPC client
	inventoryClient, err := infra.NewInventoryGRPCClient(
		cfg.InventoryGRPCAddress,
	)
	if err != nil {
		return fmt.Errorf("initialize inventory grpc client: %w", err)
	}
	defer inventoryClient.Close()

	// Payments gRPC client
	paymentClient, err := infra.NewPaymentGRPCClient(
		cfg.PaymentGRPCAddress,
	)
	if err != nil {
		return fmt.Errorf("initialize payment grpc client: %w", err)
	}
	defer paymentClient.Close()

	deliveryClient, err := infra.NewDeliveryGRPCClient(cfg.DeliveryGRPCAddress)
	if err != nil {
		return fmt.Errorf("initialize delivery grpc client: %w", err)
	}
	defer deliveryClient.Close()

	// Inventory use case
	reserveStockUseCase := usecase.NewReserveStockUseCase(
		inventoryClient,
	)

	// Payments use cases
	createPaymentUseCase := usecase.NewCreatePaymentUseCase(
		paymentClient,
	)

	cancelPaymentUseCase := usecase.NewCancelPaymentUseCase(
		paymentClient,
	)

	// Delivery use cases
	createDeliveryUseCase := usecase.NewCreateDeliveryUseCase(deliveryClient)
	getDeliveryUseCase := usecase.NewGetDeliveryUseCase(deliveryClient)

	// Order use case
	createOrderUseCase := usecase.NewCreateOrderUseCase(orderRepository)
	getOrderUseCase := usecase.NewGetOrderUseCase(orderRepository)
	updateUseCase := usecase.NewUpdateOrderUseCase(orderRepository)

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
		createPaymentUseCase,
		cancelPaymentUseCase,
		createDeliveryUseCase,
		getDeliveryUseCase,
		createOrderUseCase,
		getOrderUseCase,
		updateUseCase,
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
