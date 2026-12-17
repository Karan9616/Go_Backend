package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"ECommerce_APP/internal/order"
)

type OrderRepository struct {
	db *sql.DB
}

func NewOrderRepository(db *sql.DB) *OrderRepository {
	return &OrderRepository{db: db}
}

func (r *OrderRepository) Create(ctx context.Context, o order.Order) (order.Order, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return order.Order{}, fmt.Errorf("begin order transaction: %w", err)
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `
		INSERT INTO orders (id, status, customer_id, created_at)
		VALUES ($1, $2, $3, $4)`,
		o.ID, o.Status, o.CustomerID, o.CreatedAt,
	)
	if err != nil {
		return order.Order{}, fmt.Errorf("insert order: %w", err)
	}
	for _, item := range o.Items {
		_, err := tx.ExecContext(ctx, `
			INSERT INTO order_items (order_id, product_id, quantity, unit_price)
			VALUES ($1, $2, $3, $4)`,
			o.ID, item.ProductID, item.Quantity, item.UnitPrice,
		)
		if err != nil {
			return order.Order{}, fmt.Errorf("insert order item: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return order.Order{}, fmt.Errorf("commit order: %w", err)
	}
	return o, nil
}

func (r *OrderRepository) ByID(ctx context.Context, id string) (order.Order, error) {
	var o order.Order
	err := r.db.QueryRowContext(ctx, `
		SELECT id, status, customer_id, created_at FROM orders WHERE id = $1`, id,
	).Scan(&o.ID, &o.Status, &o.CustomerID, &o.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return order.Order{}, order.ErrNotFound
	}
	if err != nil {
		return order.Order{}, fmt.Errorf("select order: %w", err)
	}
	items, err := r.items(ctx, o.ID)
	if err != nil {
		return order.Order{}, err
	}
	o.Items = items
	return o, nil
}

func (r *OrderRepository) GetAllOrders(ctx context.Context) ([]order.Order, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT o.id, o.status, o.customer_id, o.created_at,
		       oi.product_id, oi.quantity, oi.unit_price
		FROM orders o
		LEFT JOIN order_items oi ON oi.order_id = o.id
		ORDER BY o.created_at DESC, o.id, oi.product_id`)
	if err != nil {
		return nil, fmt.Errorf("list orders: %w", err)
	}
	defer rows.Close()

	orders := make([]order.Order, 0)
	indices := make(map[string]int)
	for rows.Next() {
		var o order.Order
		var productID sql.NullString
		var quantity, unitPrice sql.NullInt64
		if err := rows.Scan(&o.ID, &o.Status, &o.CustomerID, &o.CreatedAt,
			&productID, &quantity, &unitPrice); err != nil {
			return nil, fmt.Errorf("scan order: %w", err)
		}
		index, ok := indices[o.ID]
		if !ok {
			index = len(orders)
			indices[o.ID] = index
			o.Items = make([]order.OrderItem, 0)
			orders = append(orders, o)
		}
		if productID.Valid {
			orders[index].Items = append(orders[index].Items, order.OrderItem{
				ProductID: productID.String,
				Quantity:  int(quantity.Int64),
				UnitPrice: int(unitPrice.Int64),
			})
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate orders: %w", err)
	}
	return orders, nil
}

func (r *OrderRepository) items(ctx context.Context, orderID string) ([]order.OrderItem, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT product_id, quantity, unit_price
		FROM order_items WHERE order_id = $1 ORDER BY product_id`, orderID)
	if err != nil {
		return nil, fmt.Errorf("list order items: %w", err)
	}
	defer rows.Close()

	items := make([]order.OrderItem, 0)
	for rows.Next() {
		var item order.OrderItem
		if err := rows.Scan(&item.ProductID, &item.Quantity, &item.UnitPrice); err != nil {
			return nil, fmt.Errorf("scan order item: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate order items: %w", err)
	}
	return items, nil
}
