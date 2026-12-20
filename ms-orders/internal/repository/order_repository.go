package repository

import (
	"context"
	"errors"

	orderdomain "github.com/eltonfullstack/saga-commerce/ms-orders/internal/domain/order"
	"github.com/eltonfullstack/saga-commerce/ms-orders/internal/domain/valueobject"
)

var ErrorOrderNotFound = errors.New("order not found")

type OrderRepository interface {
	Create(ctx context.Context, order orderdomain.Order) error
	FindByID(ctx context.Context, id valueobject.OrderID) (orderdomain.Order, error)
	// Update(ctx context.Context, order orderdomain.Order) error
}
