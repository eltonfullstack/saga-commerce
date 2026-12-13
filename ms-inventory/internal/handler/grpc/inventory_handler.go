package handler

import (
	"context"
	"fmt"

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
	if req == nil {
		return nil, status.Error(
			codes.InvalidArgument,
			"request is required",
		)
	}

	if req.GetOrderId() == "" {
		return nil, status.Error(
			codes.InvalidArgument,
			"order id is required",
		)
	}

	if len(req.GetItems()) == 0 {
		return nil, status.Error(
			codes.InvalidArgument,
			"at least one item is required",
		)
	}

	fmt.Printf(
		"[Inventory] Reserving stock for order: %s | Items: %d\n",
		req.GetOrderId(),
		len(req.GetItems()),
	)

	return &inventoryv1.ReserveStockResponse{
		ReservationId: "reservation-" + req.GetOrderId(),
		Reserved:      true,
	}, nil
}

func (h *InventoryHandler) ReleaseStock(
	ctx context.Context,
	req *inventoryv1.ReleaseStockRequest,
) (*inventoryv1.ReleaseStockResponse, error) {
	if req == nil {
		return nil, status.Error(
			codes.InvalidArgument,
			"request is required",
		)
	}

	if req.GetReservationId() == "" {
		return nil, status.Error(
			codes.InvalidArgument,
			"reservation id is required",
		)
	}

	if req.GetOrderId() == "" {
		return nil, status.Error(
			codes.InvalidArgument,
			"order id is required",
		)
	}

	fmt.Printf(
		"[Inventory] Releasing reservation: %s | Order: %s\n",
		req.GetReservationId(),
		req.GetOrderId(),
	)

	return &inventoryv1.ReleaseStockResponse{
		Released: true,
	}, nil
}
