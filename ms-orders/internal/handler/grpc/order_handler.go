package handler

import (
	"context"

	orderv1 "github.com/eltonfullstack/saga-commerce/ms-orders/gen/order/v1"
	"github.com/eltonfullstack/saga-commerce/ms-orders/internal/usecase"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type OrderHandler struct {
	orderv1.UnimplementedOrderServiceServer
	reserveStockUsecase *usecase.ReserveStockUseCase
}

func NewOrderHandler(
	reserveStockeUseCase *usecase.ReserveStockUseCase,
) *OrderHandler {
	return &OrderHandler{
		reserveStockUsecase: reserveStockeUseCase,
	}
}

func (h *OrderHandler) CreateOrder(
	ctx context.Context,
	req *orderv1.CreateOrderRequest,
) (*orderv1.CreateOrderResponse, error) {
	return nil, status.Error(
		codes.Unimplemented,
		"CreateOrder not implemented",
	)
}

func (h *OrderHandler) GetOrder(
	ctx context.Context,
	req *orderv1.GetOrderRequest,
) (*orderv1.GetOrderResponse, error) {
	return nil, status.Error(
		codes.Unimplemented,
		"GetOrder not implemented",
	)
}
