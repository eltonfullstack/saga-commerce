package order

import "github.com/eltonfullstack/saga-commerce/ms-orders/internal/domain/valueobject"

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

func (i OrderItem) ID() valueobject.OrderItemID {
	return i.id
}

func (i OrderItem) ProductID() valueobject.ProductID {
	return i.productID
}

func (i OrderItem) Quantity() valueobject.Quantity {
	return i.quantity
}
