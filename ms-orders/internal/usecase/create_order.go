package usecase

import (
	"context"
	"errors"
	"fmt"

	orderdomain "github.com/eltonfullstack/saga-commerce/ms-orders/internal/domain/order"
	"github.com/eltonfullstack/saga-commerce/ms-orders/internal/domain/valueobject"
	"github.com/eltonfullstack/saga-commerce/ms-orders/internal/repository"
)

var ErrInvalidCreateOrderInput = errors.New("invalid create order input")

type CreateOrderItemInput struct {
	ProductID string
	Quantity  int32
}

type CreateOrderUseCase struct {
	orderRepository repository.OrderRepository
}

func NewCreateOrderUseCase(
	orderRepository repository.OrderRepository,
) *CreateOrderUseCase {
	return &CreateOrderUseCase{
		orderRepository: orderRepository,
	}
}

func (uc *CreateOrderUseCase) Execute(
	ctx context.Context,
	customerID string,
	items []CreateOrderItemInput,
) (orderdomain.Order, error) {

	customer, err := valueobject.ParseCustomerID(customerID)
	if err != nil {
		return orderdomain.Order{}, fmt.Errorf("%w: parse customer id: %w", ErrInvalidCreateOrderInput, err)
	}

	orderItems := make([]orderdomain.OrderItem, 0, len(items))

	for _, item := range items {
		productID, err := valueobject.ParseProductID(item.ProductID)
		if err != nil {
			return orderdomain.Order{}, fmt.Errorf("%w: parse product id: %w", ErrInvalidCreateOrderInput, err)
		}

		quantity, err := valueobject.NewQuantity(item.Quantity)
		if err != nil {
			return orderdomain.Order{}, fmt.Errorf("%w: create quantity: %w", ErrInvalidCreateOrderInput, err)
		}

		orderItem := orderdomain.NewOrderItem(
			productID,
			quantity,
		)

		orderItems = append(orderItems, orderItem)
	}

	order, err := orderdomain.NewOrder(customer, orderItems)
	if err != nil {
		return orderdomain.Order{}, fmt.Errorf("%w: create order: %w", ErrInvalidCreateOrderInput, err)
	}

	if err := uc.orderRepository.Create(ctx, order); err != nil {
		return orderdomain.Order{}, fmt.Errorf("persist order: %w", err)
	}

	return order, nil
}
