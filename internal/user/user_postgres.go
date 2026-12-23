
package user

import (
    "context"
    "database/sql"
    "errors"
    "fmt"
)

type PostgresRepository struct {
    db *sql.DB
}

func NewPostgresRepository(db *sql.DB) *PostgresRepository {
    return &PostgresRepository{
        db: db,
    }
}

var _ Repository = (*PostgresRepository)(nil)

// Create user
func (r *PostgresRepository) Create(
    ctx context.Context,
    u User,
) (User, error) {

    query := `
        INSERT INTO users (
            id,
            name,
            email,
            password_hash,
            role
        )
        VALUES (
            $1,
            $2,
            $3,
			$4,
            $5
        )
        RETURNING created_at
    `

    err := r.db.QueryRowContext(
        ctx,
        query,
        u.ID,
        u.Name,
        u.Email,
        u.PasswordHash,
        u.Role,
    ).Scan(&u.CreatedAt)

    if err != nil {
        return User{}, fmt.Errorf(
            "insert user: %w", err,
        )
    }

    return u, nil
}

// Find user by ID
func (r *PostgresRepository) ByID(
    ctx context.Context,
    id string,
) (User, error) {

    query := `
        SELECT id, name,
               email, password_hash, role
        FROM users
        WHERE id = $1
    `

    var u User

    err := r.db.QueryRowContext(
        ctx,
        query,
        id,
    ).Scan(
        &u.ID,
        &u.Name,
        &u.Email,
        &u.PasswordHash,
        &u.Role,
    )

    if errors.Is(err, sql.ErrNoRows) {
        return User{}, ErrNotFound
    }

    if err != nil {
        return User{}, fmt.Errorf(
            "find user: %w", err,
        )
    }

    return u, nil
}

// Find user by email
func (r *PostgresRepository) ByEmail(
    ctx context.Context,
    email string,
) (User, error) {

    query := `
        SELECT id, name,
               email, password_hash, role
        FROM users
        WHERE LOWER(email) = LOWER($1)
    `

    var u User

    err := r.db.QueryRowContext(
        ctx,
        query,
        email,
    ).Scan(
        &u.ID,
        &u.Name,
        &u.Email,
        &u.PasswordHash,
        &u.Role,
    )

    if errors.Is(err, sql.ErrNoRows) {
        return User{}, ErrNotFound
    }

    if err != nil {
        return User{}, fmt.Errorf(
            "find user by email: %w", err,
        )
    }

    return u, nil
}

// List all users
func (r *PostgresRepository) List(
    ctx context.Context,
) ([]User, error) {

    query := `
        SELECT id, name,
               email, password_hash, role
        FROM users
        ORDER BY id
    `

    rows, err := r.db.QueryContext(ctx, query)
    if err != nil {
        return nil, fmt.Errorf(
            "list users: %w", err,
        )
    }
    defer rows.Close()

    users := make([]User, 0)

    for rows.Next() {

        var u User

        if err := rows.Scan(
            &u.ID,
            &u.Name,
            &u.Email,
            &u.PasswordHash,
            &u.Role,
        ); err != nil {
            return nil, err
        }

        users = append(users, u)
    }

    if err := rows.Err(); err != nil {
        return nil, err
    }

    return users, nil
}
