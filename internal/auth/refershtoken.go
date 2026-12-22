package auth

import (
    
    "errors"
    "time"
)

var (
    ErrInvalidRefreshToken = errors.New("invalid refresh token")
    ErrRefreshTokenReuse   = errors.New("refresh token reuse detected")
)

type RefreshToken struct {
    TokenHash     string
    UserID        string
    FamilyID      string
    ExpiresAt     time.Time
    Revoked       bool
    ReplacedByHash string
}
// TokenHash	SHA-256 hash of the actual refresh token
// UserID	Identifies the user who owns the session
// FamilyID	Groups refresh tokens belonging to the same login session
// ExpiresAt	When the refresh token expires
// Revoked	Whether the token has already been used or revoked
// ReplacedByHash	Identifies the replacement token after rotation