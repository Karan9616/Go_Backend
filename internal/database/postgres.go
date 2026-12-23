
package database

import (
    "context"
    "database/sql"
    "fmt"
    "time"

    _ "github.com/jackc/pgx/v5/stdlib"
)

func NewPostgresDB(databaseURL string) (*sql.DB, error) {

    db, err := sql.Open("pgx", databaseURL)
    if err != nil {
        return nil, fmt.Errorf("open postgres: %w", err)
    }

    // Configure connection pool.
    db.SetMaxOpenConns(25)
    db.SetMaxIdleConns(10)

    db.SetConnMaxLifetime(30 * time.Minute)
    db.SetConnMaxIdleTime(5 * time.Minute)

    // Verify actual connectivity.
    ctx, cancel := context.WithTimeout(
        context.Background(),
        5*time.Second,
    )
    defer cancel()

    if err := db.PingContext(ctx); err != nil {
        db.Close()
        return nil, fmt.Errorf("ping postgres: %w", err)
    }

    return db, nil
}
