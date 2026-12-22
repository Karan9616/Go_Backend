package auth

import (
    "context"
    "sync"
    "time"
)

type RefreshTokenRepository interface {
	Create(ctx context.Context, token RefreshToken) error

	ByHash(ctx context.Context, tokenHash string) (RefreshToken, error)

	Rotate(ctx context.Context,oldHash string,replacement RefreshToken,now time.Time,) error

	Revoke(ctx context.Context,tokenHash string) error
}

type MemoryRefreshTokenRepository struct {
    mu     sync.Mutex
    tokens map[string]RefreshToken
}

func NewMemoryRefreshTokenRepository() *MemoryRefreshTokenRepository {
    return &MemoryRefreshTokenRepository{
        tokens: make(map[string]RefreshToken),
    }
}

func (r *MemoryRefreshTokenRepository) Create(
    _ context.Context,
    token RefreshToken,
) error {

    r.mu.Lock()
    defer r.mu.Unlock()

    if _, exists := r.tokens[token.TokenHash]; exists {
        return ErrInvalidRefreshToken
    }

    r.tokens[token.TokenHash] = token
    return nil
}

func (r *MemoryRefreshTokenRepository) ByHash(
    _ context.Context,
    tokenHash string,
) (RefreshToken, error) {

    r.mu.Lock()
    defer r.mu.Unlock()

    token, exists := r.tokens[tokenHash]

    if !exists {
        return RefreshToken{}, ErrInvalidRefreshToken
    }

    return token, nil
}

func (r *MemoryRefreshTokenRepository) Rotate(
    _ context.Context,
    oldHash string,
    replacement RefreshToken,
    now time.Time,
) error {

    r.mu.Lock()
    defer r.mu.Unlock()

    oldToken, exists := r.tokens[oldHash]

    if !exists {
        return ErrInvalidRefreshToken
    }

    // Detect reuse of an already consumed token.
    if oldToken.Revoked {
        // Revoke every token belonging to this session.
        for hash, token := range r.tokens {
            if token.FamilyID == oldToken.FamilyID {
                token.Revoked = true
                r.tokens[hash] = token
            }
        }

        return ErrRefreshTokenReuse
    }

    if !now.Before(oldToken.ExpiresAt) {
        oldToken.Revoked = true
        r.tokens[oldHash] = oldToken

        return ErrInvalidRefreshToken
    }

    if replacement.FamilyID != oldToken.FamilyID ||
        replacement.UserID != oldToken.UserID {
        return ErrInvalidRefreshToken
    }

    if _, exists := r.tokens[replacement.TokenHash]; exists {
        return ErrInvalidRefreshToken
    }

    // Mark old token as consumed.
    oldToken.Revoked = true
    oldToken.ReplacedByHash = replacement.TokenHash

    r.tokens[oldHash] = oldToken

    // Save the replacement token.
    r.tokens[replacement.TokenHash] = replacement

    return nil
}

func (r *MemoryRefreshTokenRepository) Revoke(_ context.Context, tokenHash string,) error {

    r.mu.Lock()
    defer r.mu.Unlock()

    token, exists := r.tokens[tokenHash]

    if !exists {
        return ErrInvalidRefreshToken
    }

    token.Revoked = true
    r.tokens[tokenHash] = token

    return nil
}
