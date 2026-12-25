package infra

import (
	"context"
	"fmt"
	"strings"

	inventoryv1 "github.com/eltonfullstack/saga-commerce/ms-inventory/gen/inventory/v1"
	"github.com/eltonfullstack/saga-commerce/ms-orders/internal/usecase"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type InventoryGRPCClient struct {
	conn   *grpc.ClientConn
	client inventoryv1.InventoryServiceClient
}

func NewInventoryGRPCClient(address string) (*InventoryGRPCClient, error) {
	if strings.TrimSpace(address) == "" {
		return nil, fmt.Errorf("inventory grpc address is required")
	}

	conn, err := grpc.NewClient(
		address,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithStatsHandler(otelgrpc.NewClientHandler()),
	)
	if err != nil {
		return nil, fmt.Errorf("create inventory grpc connection: %w", err)
	}

	client := inventoryv1.NewInventoryServiceClient(conn)

	return &InventoryGRPCClient{
		conn:   conn,
		client: client,
	}, nil
}

func (c *InventoryGRPCClient) ReserveStock(
	ctx context.Context,
	input usecase.ReserveStockInput,
) (usecase.ReserveStockOutput, error) {
	items := make([]*inventoryv1.StockItem, 0, len(input.Items))

	for _, item := range input.Items {
		items = append(items, &inventoryv1.StockItem{
			ProductId: item.ProductID,
			Quantity:  item.Quantity,
		})
	}

	response, err := c.client.ReserveStock(ctx, &inventoryv1.ReserveStockRequest{
		OrderId: input.OrderID,
		Items:   items,
	})
	if err != nil {
		return usecase.ReserveStockOutput{}, fmt.Errorf("reserve inventory stock: %w", err)
	}

	if response == nil {
		return usecase.ReserveStockOutput{}, fmt.Errorf("reserve inventory stock: empty response")
	}

	return usecase.ReserveStockOutput{
		ReservationID: response.ReservationId,
		Reserved:      response.Reserved,
	}, nil
}

func (c *InventoryGRPCClient) ReleaseStock(
	ctx context.Context,
	reservationID string,
	orderID string,
) (bool, error) {
	response, err := c.client.ReleaseStock(ctx, &inventoryv1.ReleaseStockRequest{
		ReservationId: reservationID,
		OrderId:       orderID,
	})
	if err != nil {
		return false, fmt.Errorf("release inventory stock: %w", err)
	}

	if response == nil {
		return false, fmt.Errorf("release inventory stock: empty response")
	}

	return response.Released, nil
}

func (c *InventoryGRPCClient) Close() error {
	return c.conn.Close()
}
