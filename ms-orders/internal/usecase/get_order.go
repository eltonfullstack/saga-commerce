package usecase

import (
	"context"
	"fmt"

	orderdomain "github.com/eltonfullstack/saga-commerce/ms-orders/internal/domain/order"
	"github.com/eltonfullstack/saga-commerce/ms-orders/internal/domain/valueobject"
	"github.com/eltonfullstack/saga-commerce/ms-orders/internal/repository"
)

type GetOrderUseCase struct {
	orderRepository repository.OrderRepository
}

func NewGetOrderUseCase(
	orderRepository repository.OrderRepository,
) *GetOrderUseCase {
	return &GetOrderUseCase{
		orderRepository: orderRepository,
	}
}

func (uc *GetOrderUseCase) Execute(
	ctx context.Context,
	orderID string,
) (orderdomain.Order, error) {
	parsedOrderID, err := valueobject.ParseOrderID(orderID)
	if err != nil {
		return orderdomain.Order{}, fmt.Errorf("parse order id: %w", err)
	}

	order, err := uc.orderRepository.FindByID(ctx, parsedOrderID)
	if err != nil {
		return orderdomain.Order{}, fmt.Errorf("get order: %w", err)
	}

	return order, nil
}
