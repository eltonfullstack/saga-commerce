package postgres

import (
	"context"
	"fmt"

	orderdomain "github.com/eltonfullstack/saga-commerce/ms-orders/internal/domain/order"
	"github.com/jackc/pgx/v5/pgxpool"
)

type OrderRepository struct {
	db *pgxpool.Pool
}

func NewOrderRepository(db *pgxpool.Pool) *OrderRepository {
	return &OrderRepository{
		db: db,
	}
}

func (r *OrderRepository) Create(
	ctx context.Context,
	order orderdomain.Order,
) error {

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin create order transaction: %w", err)
	}

	defer tx.Rollback(ctx)

	_, err = tx.Exec(
		ctx,
		`
			INSERT INTO orders (
				id,
				customer_id,
				status,
				created_at,
				updated_at
			)
			VALUES ($1, $2, $3, $4, $5)
		`,
		order.ID().String(),
		order.CustomerID().String(),
		order.Status(),
		order.CreatedAt(),
		order.UpdatedAt(),
	)

	if err != nil {
		return fmt.Errorf("insert order: %w", err)
	}

	for _, item := range order.Items() {
		_, err = tx.Exec(
			ctx,
			`
				INSERT INTO order_items (
					id,
					order_id,
					product_id,
					quantity
				)
				VALUES ($1, $2, $3, $4)
			`,
			item.ID().String(),
			order.ID().String(),
			item.ProductID().String(),
			item.Quantity().Value(),
		)
		if err != nil {
			return fmt.Errorf("insert order item: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit create order transaction: %w", err)
	}

	return nil
}
