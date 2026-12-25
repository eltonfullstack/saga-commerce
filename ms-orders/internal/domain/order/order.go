package order

import (
	"errors"
	"fmt"
	"time"

	"github.com/eltonfullstack/saga-commerce/ms-orders/internal/domain/valueobject"
)

var ErrInvalidOrderTransition = errors.New("invalid order transition")

type Order struct {
	id         valueobject.OrderID
	customerID valueobject.CustomerID
	status     OrderStatus
	items      []OrderItem
	createdAt  time.Time
	updatedAt  time.Time
}

func NewOrder(
	customerID valueobject.CustomerID,
	items []OrderItem,
) (Order, error) {
	if customerID.IsZero() {
		return Order{}, fmt.Errorf("customer id is required")
	}

	if len(items) == 0 {
		return Order{}, fmt.Errorf("order must have at least one item")
	}

	products := make(map[string]struct{}, len(items))

	for _, item := range items {
		if item.ID().IsZero() ||
			item.ProductID().IsZero() ||
			item.Quantity().Value() <= 0 {
			return Order{}, fmt.Errorf("order contains an invalid item")
		}

		productID := item.ProductID().String()

		if _, exists := products[productID]; exists {
			return Order{}, fmt.Errorf(
				"product %s already exists in order",
				productID,
			)
		}

		products[productID] = struct{}{}
	}

	now := time.Now().UTC()

	return Order{
		id:         valueobject.NewOrderID(),
		customerID: customerID,
		status:     OrderStatusPending,
		items:      append([]OrderItem(nil), items...),
		createdAt:  now,
		updatedAt:  now,
	}, nil
}

func RestoreOrder(
	id valueobject.OrderID,
	customerID valueobject.CustomerID,
	status OrderStatus,
	items []OrderItem,
	createdAt time.Time,
	updatedAt time.Time,
) (Order, error) {
	if id.IsZero() {
		return Order{}, fmt.Errorf("order is required")
	}

	if customerID.IsZero() {
		return Order{}, fmt.Errorf("customer id is required")
	}

	if !status.IsValid() {
		return Order{}, fmt.Errorf("invalid order status: %s", status)
	}

	if len(items) == 0 {
		return Order{}, fmt.Errorf("order must have at least one item")
	}

	products := make(map[string]struct{}, len(items))

	for _, item := range items {
		if item.ID().IsZero() ||
			item.ProductID().IsZero() ||
			item.Quantity().Value() <= 0 {
			return Order{}, fmt.Errorf("order contains an invalid item")
		}

		productID := item.ProductID().String()

		if _, exists := products[productID]; exists {
			return Order{}, fmt.Errorf("product %s already exists in order", productID)
		}

		products[productID] = struct{}{}
	}

	return Order{
		id:         id,
		customerID: customerID,
		status:     status,
		items:      append([]OrderItem(nil), items...),
		createdAt:  createdAt,
		updatedAt:  updatedAt,
	}, nil
}

func (o Order) ID() valueobject.OrderID {
	return o.id
}

func (o Order) CustomerID() valueobject.CustomerID {
	return o.customerID
}

func (o Order) Status() OrderStatus {
	return o.status
}

func (o Order) Items() []OrderItem {
	return append([]OrderItem(nil), o.items...)
}

func (o Order) CreatedAt() time.Time {
	return o.createdAt
}

func (o Order) UpdatedAt() time.Time {
	return o.updatedAt
}

func (o *Order) Confirm() error {
	if o.status != OrderStatusPending {
		return fmt.Errorf("%w: cannot confirm order with status %s", ErrInvalidOrderTransition, o.status)
	}

	o.status = OrderStatusConfirmed
	o.updatedAt = time.Now().UTC()

	return nil
}

func (o *Order) Cancel() error {
	if o.status != OrderStatusPending {
		return fmt.Errorf("%w: cannot confirm order with status %s", ErrInvalidOrderTransition, o.status)
	}

	o.status = OrderStatusCanceled
	o.updatedAt = time.Now().UTC()

	return nil
}

func (o *Order) Fail() error {
	if o.status != OrderStatusPending {
		return fmt.Errorf("%w: cannot confirm order with status %s", ErrInvalidOrderTransition, o.status)
	}

	o.status = OrderStatusFailed
	o.updatedAt = time.Now().UTC()

	return nil
}
