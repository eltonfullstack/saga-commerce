package order

import (
	"fmt"

	"github.com/eltonfullstack/saga-commerce/ms-orders/internal/domain/valueobject"
)

type OrderItem struct {
	id        valueobject.OrderItemID
	productID valueobject.ProductID
	quantity  valueobject.Quantity
}

func NewOrderItem(
	productID valueobject.ProductID,
	quantity valueobject.Quantity,
) OrderItem {
	return OrderItem{
		id:        valueobject.NewOrderItemID(),
		productID: productID,
		quantity:  quantity,
	}
}

func RestoreOrderItem(
	id valueobject.OrderItemID,
	productID valueobject.ProductID,
	quantity valueobject.Quantity,
) (OrderItem, error) {
	if id.IsZero() {
		return OrderItem{}, fmt.Errorf("order item id is required")
	}

	if productID.IsZero() {
		return OrderItem{}, fmt.Errorf("product id is required")
	}

	if quantity.Value() <= 0 {
		return OrderItem{}, fmt.Errorf("quantity must be grater than zero")
	}

	return OrderItem{
		id:        id,
		productID: productID,
		quantity:  quantity,
	}, nil
}

func (i OrderItem) ID() valueobject.OrderItemID {
	return i.id
}

func (i OrderItem) ProductID() valueobject.ProductID {
	return i.productID
}

func (i OrderItem) Quantity() valueobject.Quantity {
	return i.quantity
}
