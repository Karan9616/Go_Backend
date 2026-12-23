
package order

import (
    "context"
    "database/sql"
    "errors"
    "fmt"
)

type PostgresRepository struct {
    db *sql.DB
}

func NewPostgresRepository(
    db *sql.DB,
) *PostgresRepository {
    return &PostgresRepository{
        db: db,
    }
}

var _ Repository = (*PostgresRepository)(nil)

func (r *PostgresRepository) Create(
    ctx context.Context,
    o Order,
) (Order, error) {

    tx, err := r.db.BeginTx(ctx, nil)
    if err != nil {
        return Order{}, err
    }

    defer tx.Rollback()

    // Insert order.
    _, err = tx.ExecContext(
        ctx,
        `
        INSERT INTO orders (
            id,
            customer_id,
            status,
            total_amount,
            created_at
        )
        VALUES ($1, $2, $3, $4, $5)
        `,
        o.ID,
        o.CustomerID,
        o.Status,
        o.TotalAmount,
        o.CreatedAt,
    )

    if err != nil {
        return Order{}, fmt.Errorf(
            "insert order: %w", err,
        )
    }

    // Insert individual order items.
    for i := range o.Items {

        item := &o.Items[i]

        _, err = tx.ExecContext(
            ctx,
            `
            INSERT INTO order_items (
                order_id,
                product_id,
                quantity,
                unit_price
            )
            VALUES ($1, $2, $3, $4)
            `,
            o.ID,
            item.ProductID,
            item.Quantity,
            item.UnitPrice,
        )

        if err != nil {
            return Order{}, fmt.Errorf(
                "insert order item: %w", err,
            )
        }
    }

    // Commit order and all items together.
    if err := tx.Commit(); err != nil {
        return Order{}, fmt.Errorf(
            "commit order: %w", err,
        )
    }

    return o, nil
}

// Retrieve order by ID.
func (r *PostgresRepository) ByID(
    ctx context.Context,
    id string,
) (Order, error) {

    var o Order

    err := r.db.QueryRowContext(
        ctx,
        `
        SELECT id, customer_id,
               status, total_amount, created_at
        FROM orders
        WHERE id = $1
        `,
        id,
    ).Scan(
        &o.ID,
        &o.CustomerID,
        &o.Status,
        &o.TotalAmount,
        &o.CreatedAt,
    )

    if errors.Is(err, sql.ErrNoRows) {
        return Order{}, ErrNotFound
    }

    if err != nil {
        return Order{}, err
    }

    items, err := r.getOrderItems(ctx, o.ID)
    if err != nil {
        return Order{}, err
    }

    o.Items = items

    return o, nil
}

// Retrieve order items.
func (r *PostgresRepository) getOrderItems(
    ctx context.Context,
    orderID string,
) ([]OrderItem, error) {

    rows, err := r.db.QueryContext(
        ctx,
        `
        SELECT id, product_id,
               quantity, unit_price
        FROM order_items
        WHERE order_id = $1
        ORDER BY id
        `,
        orderID,
    )

    if err != nil {
        return nil, err
    }

    defer rows.Close()

    items := make([]OrderItem, 0)

    for rows.Next() {

        var item OrderItem

        if err := rows.Scan(
            &item.ID,
            &item.ProductID,
            &item.Quantity,
            &item.UnitPrice,
        ); err != nil {
            return nil, err
        }

        items = append(items, item)
    }

    if err := rows.Err(); err != nil {
        return nil, err
    }

    return items, nil
}

// Retrieve all orders.
func (r *PostgresRepository) GetAllOrders(
    ctx context.Context,
) ([]Order, error) {

    rows, err := r.db.QueryContext(
        ctx,
        `
        SELECT id, customer_id,
               status, total_amount, created_at
        FROM orders
        ORDER BY created_at DESC
        `,
    )

    if err != nil {
        return nil, err
    }

    defer rows.Close()

    orders := make([]Order, 0)

    for rows.Next() {

        var o Order

        if err := rows.Scan(
            &o.ID,
            &o.CustomerID,
            &o.Status,
            &o.TotalAmount,
            &o.CreatedAt,
        ); err != nil {
            return nil, err
        }

        orders = append(orders, o)
    }

    if err := rows.Err(); err != nil {
        return nil, err
    }

    // Load items after closing the parent query.
    for i := range orders {

        items, err := r.getOrderItems(
            ctx,
            orders[i].ID,
        )

        if err != nil {
            return nil, err
        }

        orders[i].Items = items
    }

    return orders, nil
}




