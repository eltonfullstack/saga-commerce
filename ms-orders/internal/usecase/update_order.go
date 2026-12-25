package usecase

import (
	"context"
	"fmt"

	"github.com/eltonfullstack/saga-commerce/ms-orders/internal/domain/order"
	"github.com/eltonfullstack/saga-commerce/ms-orders/internal/domain/valueobject"
	"github.com/eltonfullstack/saga-commerce/ms-orders/internal/repository"
)

type UpdateOrderUseCase struct {
	orderRepository repository.OrderRepository
}

func NewUpdateOrderUseCase(
	orderRepository repository.OrderRepository,
) *UpdateOrderUseCase {
	return &UpdateOrderUseCase{
		orderRepository: orderRepository,
	}
}

func (uc *UpdateOrderUseCase) Confirm(
	ctx context.Context,
	orderID string,
) error {
	return uc.updateStatus(ctx, orderID, order.OrderStatusConfirmed)
}

func (uc *UpdateOrderUseCase) Cancel(
	ctx context.Context,
	orderID string,
) error {
	return uc.updateStatus(ctx, orderID, order.OrderStatusCanceled)
}

func (uc *UpdateOrderUseCase) Fail(
	ctx context.Context,
	orderID string,
) error {
	return uc.updateStatus(ctx, orderID, order.OrderStatusFailed)
}

func (uc *UpdateOrderUseCase) updateStatus(
	ctx context.Context,
	orderID string,
	newStatus order.OrderStatus,
) error {

	parsedOrderID, err := valueobject.ParseOrderID(orderID)
	if err != nil {
		return fmt.Errorf("parse order id: %w", err)
	}

	currentOrder, err := uc.orderRepository.FindByID(ctx, parsedOrderID)
	if err != nil {
		return fmt.Errorf("find order: %w", err)
	}

	switch newStatus {
	case order.OrderStatusConfirmed:
		err = currentOrder.Confirm()

	case order.OrderStatusCanceled:
		err = currentOrder.Cancel()

	case order.OrderStatusFailed:
		err = currentOrder.Fail()

	default:
		return fmt.Errorf("unsupported order status: %s", newStatus)
	}

	if err != nil {
		return fmt.Errorf("change order status: %w", err)
	}

	if err := uc.orderRepository.Update(ctx, currentOrder); err != nil {
		return fmt.Errorf("persist order update: %w", err)
	}

	return nil
}
