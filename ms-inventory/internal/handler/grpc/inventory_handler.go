package handler

import (
	"context"

	inventoryv1 "github.com/eltonfullstack/saga-commerce/ms-inventory/gen/inventory/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type InventoryHandler struct {
	inventoryv1.UnimplementedInventoryServiceServer
}

func NewInventoryHandler() *InventoryHandler {
	return &InventoryHandler{}
}

func (h *InventoryHandler) ReserveStock(
	ctx context.Context,
	req *inventoryv1.ReserveStockRequest,
) (*inventoryv1.ReserveStockResponse, error) {
	return nil, status.Error(
		codes.Unimplemented,
		"Reserve stock not implemented",
	)
}

func (h *InventoryHandler) ReleaseStock(
	ctx context.Context,
	req *inventoryv1.ReleaseStockRequest,
) (*inventoryv1.ReleaseStockResponse, error) {
	return nil, status.Error(
		codes.Unimplemented,
		"Release stock not implemented",
	)
}
