
package auth

import (
    "errors"
    "time"

    "github.com/golang-jwt/jwt/v5"
    "ECommerce_APP/internal/user"
     "crypto/rand"
    "crypto/sha256"
    "encoding/base64"
    "encoding/hex"
)

type Claims struct {
    UserID string    `json:"user_id"`
    Role   user.Role `json:"role"`

    jwt.RegisteredClaims
}

type TokenManager struct {
    secret []byte
}

func NewTokenManager(secret string) *TokenManager {
    return &TokenManager{
        secret: []byte(secret),
    }
}

func (tm *TokenManager) GenerateAccessToken(u user.User,) (string, error) {

    now := time.Now()

    claims := Claims{
        UserID: u.ID,
        Role:   u.Role,
        RegisteredClaims: jwt.RegisteredClaims{
            Subject:   u.ID,
            IssuedAt:  jwt.NewNumericDate(now),
            ExpiresAt: jwt.NewNumericDate(
                now.Add(15 * time.Minute),
            ),
            Issuer: "ecommerce-api",
        },
    }

    token := jwt.NewWithClaims(
        jwt.SigningMethodHS256,
        claims,
    )

    return token.SignedString(tm.secret)
}

func (tm *TokenManager) ValidateAccessToken(
    tokenString string,
) (*Claims, error) {

    token, err := jwt.ParseWithClaims(
        tokenString,
        &Claims{},
        func(token *jwt.Token) (any, error) {
            if token.Method != jwt.SigningMethodHS256 {
                return nil, errors.New("unexpected signing method")
            }

            return tm.secret, nil
        },
        jwt.WithIssuer("ecommerce-api"),
        jwt.WithExpirationRequired(),
    )

    if err != nil {
        return nil, err
    }

    claims, ok := token.Claims.(*Claims)
    if !ok || !token.Valid {
        return nil, errors.New("invalid token")
    }

    return claims, nil
}

// Refersh Token Generation and Validation

func GenerateRefreshToken() (string, error) {

    randomBytes := make([]byte, 32)

    if _, err := rand.Read(randomBytes); err != nil {
        return "", err
    }

    return base64.RawURLEncoding.EncodeToString(randomBytes), nil
}

// hashRefreshToken computes the SHA-256 hash of the given refresh token.
// For passwords, bcrypt is appropriate because passwords often have limited entropy and are guessable.

// For randomly generated 256-bit tokens, SHA-256 is appropriate because brute-forcing the token is computationally infeasible.
func HashRefreshToken(token string) string {

    hash := sha256.Sum256([]byte(token))

    return hex.EncodeToString(hash[:])
}