package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	
)

type PostgresRefreshTokenRepository struct {
	db *sql.DB
}

func NewPostgresRefreshTokenRepository(
	db *sql.DB,
) *PostgresRefreshTokenRepository {

	return &PostgresRefreshTokenRepository{
		db: db,
	}
}

var _ RefreshTokenRepository = (*PostgresRefreshTokenRepository)(nil)

func (r *PostgresRefreshTokenRepository) Create(
	ctx context.Context,
	token RefreshToken,
) error {

	query := `
        INSERT INTO refresh_tokens (
            token_hash,
            user_id,
            family_id,
            expires_at,
            revoked
        )
        VALUES ($1, $2, $3, $4, $5)
    `

	_, err := r.db.ExecContext(
		ctx,
		query,
		token.TokenHash,
		token.UserID,
		token.FamilyID,
		token.ExpiresAt,
		token.Revoked,
	)

	if err != nil {
		return fmt.Errorf(
			"create refresh token: %w", err,
		)
	}

	return nil
}

func (r *PostgresRefreshTokenRepository) ByHash(
	ctx context.Context,
	tokenHash string,
) (RefreshToken, error) {

	query := `
        SELECT
            token_hash,
            user_id,
            family_id,
            expires_at,
            revoked,
            COALESCE(replaced_by_hash, '')
        FROM refresh_tokens
        WHERE token_hash = $1
    `

	var token RefreshToken

	err := r.db.QueryRowContext(
		ctx,
		query,
		tokenHash,
	).Scan(
		&token.TokenHash,
		&token.UserID,
		&token.FamilyID,
		&token.ExpiresAt,
		&token.Revoked,
		&token.ReplacedByHash,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return RefreshToken{}, ErrInvalidRefreshToken
	}

	if err != nil {
		return RefreshToken{}, fmt.Errorf(
			"find refresh token: %w", err,
		)
	}

	return token, nil
}

func (r *PostgresRefreshTokenRepository) Rotate(
	ctx context.Context,
	oldHash string,
	replacement RefreshToken,
	now time.Time,
) error {

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	defer tx.Rollback()

	var oldToken RefreshToken

	query := `
        SELECT
            token_hash,
            user_id,
            family_id,
            expires_at,
            revoked
        FROM refresh_tokens
        WHERE token_hash = $1
        FOR UPDATE
    `

	err = tx.QueryRowContext(
		ctx,
		query,
		oldHash,
	).Scan(
		&oldToken.TokenHash,
		&oldToken.UserID,
		&oldToken.FamilyID,
		&oldToken.ExpiresAt,
		&oldToken.Revoked,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return ErrInvalidRefreshToken
	}

	if err != nil {
		return fmt.Errorf(
			"lock old refresh token: %w", err,
		)
	}

	// Detect token reuse.
	if oldToken.Revoked {

		_, err = tx.ExecContext(
			ctx,
			`
            UPDATE refresh_tokens
            SET revoked = TRUE
            WHERE family_id = $1
            `,
			oldToken.FamilyID,
		)

		if err != nil {
			return err
		}

		if err := tx.Commit(); err != nil {
			return err
		}

		return ErrRefreshTokenReuse
	}

	// Check expiry.
	if !now.Before(oldToken.ExpiresAt) {

		_, err = tx.ExecContext(
			ctx,
			`
            UPDATE refresh_tokens
            SET revoked = TRUE
            WHERE token_hash = $1
            `,
			oldHash,
		)

		if err != nil {
			return err
		}

		if err := tx.Commit(); err != nil {
			return err
		}

		return ErrInvalidRefreshToken
	}

	// Validate replacement belongs to same session.
	if replacement.UserID != oldToken.UserID ||
		replacement.FamilyID != oldToken.FamilyID {
		return ErrInvalidRefreshToken
	}


	// Insert replacement token.
	_, err = tx.ExecContext(
		ctx,
		`
        INSERT INTO refresh_tokens (
            token_hash,
            user_id,
            family_id,
            expires_at,
            revoked
        )
        VALUES ($1, $2, $3, $4, FALSE)
        `,
		replacement.TokenHash,
		replacement.UserID,
		replacement.FamilyID,
		replacement.ExpiresAt,
	)

	if err != nil {
		return fmt.Errorf(
			"insert replacement token: %w", err,
		)
	}

	// 2. Update old token to point to replacement.
	_, err = tx.ExecContext(
		ctx,
		`
    UPDATE refresh_tokens
    SET revoked = TRUE,
        replaced_by_hash = $1
    WHERE token_hash = $2
    `,
		replacement.TokenHash,
		oldHash,
	)

	if err != nil {
		return fmt.Errorf("update old token: %w", err)
	}

	// Both operations succeed together.
	if err := tx.Commit(); err != nil {
		return fmt.Errorf(
			"commit refresh rotation: %w", err,
		)
	}

	return nil
}

func (r *PostgresRefreshTokenRepository) Revoke(
	ctx context.Context,
	tokenHash string,
) error {

	result, err := r.db.ExecContext(
		ctx,
		`
        UPDATE refresh_tokens
        SET revoked = TRUE
        WHERE token_hash = $1
        `,
		tokenHash,
	)

	if err != nil {
		return fmt.Errorf(
			"revoke refresh token: %w", err,
		)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrInvalidRefreshToken
	}

	return nil
}
