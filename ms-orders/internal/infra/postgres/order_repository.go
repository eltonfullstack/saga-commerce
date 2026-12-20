package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	orderdomain "github.com/eltonfullstack/saga-commerce/ms-orders/internal/domain/order"
	"github.com/eltonfullstack/saga-commerce/ms-orders/internal/domain/valueobject"
	"github.com/eltonfullstack/saga-commerce/ms-orders/internal/repository"
	"github.com/jackc/pgx/v5"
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

func (r *OrderRepository) FindByID(
	ctx context.Context,
	id valueobject.OrderID,
) (orderdomain.Order, error) {
	var (
		orderID    string
		customerID string
		status     string
		createdAt  time.Time
		updatedAt  time.Time
	)

	err := r.db.QueryRow(
		ctx,
		`
        SELECT id, customer_id, status, created_at, updated_at
        FROM orders
        WHERE id = $1
        `,
		id.String(),
	).Scan(
		&orderID,
		&customerID,
		&status,
		&createdAt,
		&updatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return orderdomain.Order{}, fmt.Errorf(
			"%w: %s",
			repository.ErrorOrderNotFound,
			id.String())
	}

	if err != nil {
		return orderdomain.Order{}, fmt.Errorf("find order: %w", err)
	}

	parsedOrderID, err := valueobject.ParseOrderID(orderID)
	if err != nil {
		return orderdomain.Order{}, fmt.Errorf("parser order id: %w", err)
	}

	parsedCustomerID, err := valueobject.ParseCustomerID(customerID)
	if err != nil {
		return orderdomain.Order{}, fmt.Errorf("parse customer id: %w", err)
	}

	parsedStatus, err := orderdomain.ParseOrderStatus(status)
	if err != nil {
		return orderdomain.Order{}, fmt.Errorf("parse order status: %w", err)
	}

	rows, err := r.db.Query(
		ctx,
		`
        SELECT id, product_id, quantity
        FROM order_items
        WHERE order_id = $1
        ORDER BY id
        `,
		id.String(),
	)

	if err != nil {
		return orderdomain.Order{}, fmt.Errorf("find order items: %w", err)
	}

	defer rows.Close()

	items := make([]orderdomain.OrderItem, 0)

	for rows.Next() {
		var (
			itemID    string
			productID string
			quantity  int32
		)

		if err := rows.Scan(
			&itemID,
			&productID,
			&quantity,
		); err != nil {
			return orderdomain.Order{}, fmt.Errorf("scan order item: %w", err)
		}

		parsedItemID, err := valueobject.ParseOrderItemID(itemID)
		if err != nil {
			return orderdomain.Order{}, fmt.Errorf("parse order item id: %w", err)
		}

		parsedProductID, err := valueobject.ParseProductID(productID)
		if err != nil {
			return orderdomain.Order{}, fmt.Errorf("parse product id: %w", err)
		}

		parsedQuantity, err := valueobject.NewQuantity(quantity)
		if err != nil {
			return orderdomain.Order{}, fmt.Errorf("parse quantity: %w", err)
		}

		item, err := orderdomain.RestoreOrderItem(
			parsedItemID,
			parsedProductID,
			parsedQuantity,
		)

		if err != nil {
			return orderdomain.Order{}, fmt.Errorf("restore order item: %w", err)
		}

		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return orderdomain.Order{}, fmt.Errorf("iterate order items: %w", err)
	}

	order, err := orderdomain.RestoreOrder(
		parsedOrderID,
		parsedCustomerID,
		parsedStatus,
		items,
		createdAt,
		updatedAt,
	)

	if err != nil {
		return orderdomain.Order{}, fmt.Errorf("restore order: %w", err)
	}

	return order, nil
}
