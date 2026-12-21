
package auth

// Your server needs to:
// 1. Read the Authorization header.
// 2. Extract the token.
// 3. Validate its signature.
// 4. Check its expiration.
// 5. Extract the user ID and role.
// 6. Make this identity available to the handler.
// 7. Allow or reject the request.
// We should not repeat this logic inside every handler.

// Instead, create reusable middleware.

import (
    "context"
    "net/http"
    "strings"
)

type contextKey string

const userContextKey contextKey = "authenticated_user"

type Identity struct {
    UserID string
    Role   string
}

type Middleware struct {
    tokens *TokenManager
}

func NewMiddleware(tokens *TokenManager) *Middleware {
    return &Middleware{
        tokens: tokens,
    }
}

func (m *Middleware) Authenticate(next http.Handler,) http.Handler {

    return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request,) {

        authHeader := r.Header.Get("Authorization")

        parts := strings.Fields(authHeader)

        if len(parts) != 2 ||
            !strings.EqualFold(parts[0], "Bearer") {

            http.Error(
                w,
                "missing or invalid authorization header",
                http.StatusUnauthorized,
            )
            return
        }

        claims, err := m.tokens.ValidateAccessToken(parts[1])

        if err != nil {
            http.Error(
                w,
                "invalid or expired token",
                http.StatusUnauthorized,
            )
            return
        }

        identity := Identity{
            UserID: claims.UserID,
            Role:   string(claims.Role),
        }

        ctx := context.WithValue(
            r.Context(),
            userContextKey,
            identity,
        )

        next.ServeHTTP(w, r.WithContext(ctx))
    })
}

func GetIdentity(ctx context.Context) (Identity, bool) {

    identity, ok := ctx.Value(userContextKey).(Identity)

    return identity, ok
}

// Why It Returns func(http.Handler) http.Handler
// Compare the signatures of your two middleware methods:

// Authenticate(next http.Handler) http.Handler — takes next directly.

// RequireRole(allowedRoles ...string) func(http.Handler) http.Handler — takes configuration arguments first, and returns the actual middleware function.

// This is the standard Go configurable middleware pattern. By wrapping the func(http.Handler) http.Handler inside a factory method, you can configure reusable role guards upfront and apply them cleanly to routes:
func (m *Middleware) RequireRole(allowedRoles ...string,) func(http.Handler) http.Handler {

    return func(next http.Handler) http.Handler {

        return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request,) {

            identity, ok := GetIdentity(r.Context())

            if !ok {
                http.Error(
                    w,
                    "unauthenticated",
                    http.StatusUnauthorized,
                )
                return
            }

            allowed := false

            for _, role := range allowedRoles {
                if identity.Role == role {
                    allowed = true
                    break
                }
            }

            if !allowed {
                http.Error(
                    w,
                    "forbidden",
                    http.StatusForbidden,
                )
                return
            }

            next.ServeHTTP(w, r)
        })
    }
}
