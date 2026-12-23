package product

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
	p Product,
) error {

	query := `
        INSERT INTO products (
            id,
            name,
            price,
            stock
        )
        VALUES ($1, $2, $3, $4)
        ON CONFLICT (id) DO NOTHING
    `

	_, err := r.db.ExecContext(
		ctx,
		query,
		p.ID,
		p.Name,
		p.Price,
		p.Stock,
	)

	if err != nil {
		return fmt.Errorf(
			"create product: %w", err,
		)
	}

	return nil
}

func (r *PostgresRepository) ByID(
	ctx context.Context,
	id string,
) (Product, error) {

	query := `
        SELECT id, name, price,
               stock, created_at
        FROM products
        WHERE id = $1
    `

	var p Product

	err := r.db.QueryRowContext(
		ctx,
		query,
		id,
	).Scan(
		&p.ID,
		&p.Name,
		&p.Price,
		&p.Stock,
		&p.CreatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return Product{}, ErrNotFound
	}

	if err != nil {
		return Product{}, fmt.Errorf(
			"find product: %w", err,
		)
	}

	return p, nil
}

func (r *PostgresRepository) Get(
	ctx context.Context,
) ([]Product, error) {

	query := `
        SELECT id, name, price,
               stock, created_at
        FROM products
        ORDER BY created_at DESC
    `

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf(
			"get products: %w", err,
		)
	}

	defer rows.Close()

	products := make([]Product, 0)

	for rows.Next() {

		var p Product

		if err := rows.Scan(
			&p.ID,
			&p.Name,
			&p.Price,
			&p.Stock,
			&p.CreatedAt,
		); err != nil {
			return nil, err
		}

		products = append(products, p)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return products, nil
}
