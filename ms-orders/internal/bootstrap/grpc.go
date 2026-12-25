package bootstrap

import (
	"context"
	"fmt"
	"net"
	"time"

	"github.com/eltonfullstack/saga-commerce/ms-orders/internal/config"
	grpchandler "github.com/eltonfullstack/saga-commerce/ms-orders/internal/handler/grpc"
	"github.com/eltonfullstack/saga-commerce/ms-orders/internal/infra"
	"github.com/eltonfullstack/saga-commerce/ms-orders/internal/infra/observability"
	postgresinfra "github.com/eltonfullstack/saga-commerce/ms-orders/internal/infra/postgres"
	"github.com/eltonfullstack/saga-commerce/ms-orders/internal/usecase"

	orderv1 "github.com/eltonfullstack/saga-commerce/ms-orders/gen/order/v1"

	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc"
)

func RunGRPC(ctx context.Context, cfg config.Config) error {
	// OpenTelemetry
	shutdownTracer, err := observability.InitTracer(
		ctx,
		cfg.ServiceName,
		cfg.OTLPEndpoint,
	)
	if err != nil {
		return fmt.Errorf("initialize opentelemetry: %w", err)
	}

	defer func() {
		shutdownCtx, cancel := context.WithTimeout(
			context.Background(),
			5*time.Second,
		)
		defer cancel()

		_ = shutdownTracer(shutdownCtx)
	}()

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

	// Delivery gRPC client
	deliveryClient, err := infra.NewDeliveryGRPCClient(
		cfg.DeliveryGRPCAddress,
	)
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
	createDeliveryUseCase := usecase.NewCreateDeliveryUseCase(
		deliveryClient,
	)
	getDeliveryUseCase := usecase.NewGetDeliveryUseCase(
		deliveryClient,
	)

	// Order use cases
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

	// gRPC server with OpenTelemetry instrumentation
	server := grpc.NewServer(
		grpc.StatsHandler(otelgrpc.NewServerHandler()),
	)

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
