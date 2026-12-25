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
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{
		IsoLevel: pgx.RepeatableRead, // Abre uma transação com isolamento REPEATABLE READ
	})
	if err != nil {
		return orderdomain.Order{}, fmt.Errorf(
			"begin find order transaction: %w",
			err,
		)
	}

	defer tx.Rollback(ctx)

	var (
		orderID    string
		customerID string
		status     string
		createdAt  time.Time
		updatedAt  time.Time
	)

	err = tx.QueryRow(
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
			id.String(),
		)
	}

	if err != nil {
		return orderdomain.Order{}, fmt.Errorf("find order: %w", err)
	}

	parsedOrderID, err := valueobject.ParseOrderID(orderID)
	if err != nil {
		return orderdomain.Order{}, fmt.Errorf("parse order id: %w", err)
	}

	parsedCustomerID, err := valueobject.ParseCustomerID(customerID)
	if err != nil {
		return orderdomain.Order{}, fmt.Errorf("parse customer id: %w", err)
	}

	parsedStatus, err := orderdomain.ParseOrderStatus(status)
	if err != nil {
		return orderdomain.Order{}, fmt.Errorf("parse order status: %w", err)
	}

	rows, err := tx.Query(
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
			rows.Close()
			return orderdomain.Order{}, fmt.Errorf("scan order item: %w", err)
		}

		parsedItemID, err := valueobject.ParseOrderItemID(itemID)
		if err != nil {
			rows.Close()
			return orderdomain.Order{}, fmt.Errorf("parse order item id: %w", err)
		}

		parsedProductID, err := valueobject.ParseProductID(productID)
		if err != nil {
			rows.Close()
			return orderdomain.Order{}, fmt.Errorf("parse product id: %w", err)
		}

		parsedQuantity, err := valueobject.NewQuantity(quantity)
		if err != nil {
			rows.Close()
			return orderdomain.Order{}, fmt.Errorf("parse quantity: %w", err)
		}

		item, err := orderdomain.RestoreOrderItem(
			parsedItemID,
			parsedProductID,
			parsedQuantity,
		)
		if err != nil {
			rows.Close()
			return orderdomain.Order{}, fmt.Errorf("restore order item: %w", err)
		}

		items = append(items, item)
	}

	rowsErr := rows.Err()
	rows.Close()

	if rowsErr != nil {
		return orderdomain.Order{}, fmt.Errorf("iterate order items: %w", rowsErr)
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

	if err := tx.Commit(ctx); err != nil {
		return orderdomain.Order{}, fmt.Errorf(
			"commit find order transaction: %w",
			err,
		)
	}

	return order, nil
}

func (r *OrderRepository) Update(
	ctx context.Context,
	order orderdomain.Order,
) error {
	query := `
		UPDATE orders
		SET
			status = $1,
			updated_at = $2
		WHERE id = $3
	`

	commandTag, err := r.db.Exec(
		ctx,
		query,
		order.Status(),
		order.UpdatedAt(),
		order.ID().String(),
	)
	if err != nil {
		return fmt.Errorf("update order: %w", err)
	}

	if commandTag.RowsAffected() == 0 {
		return fmt.Errorf(
			"%w: %s",
			repository.ErrorOrderNotFound,
			order.ID().String(),
		)
	}

	return nil
}
