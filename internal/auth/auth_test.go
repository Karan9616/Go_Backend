package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"ECommerce_APP/internal/user"
	"golang.org/x/crypto/bcrypt"
)

func TestRegisterHandlerCreatesUser(t *testing.T) {
	repo := user.NewMemoryRepository()
	handler := NewHandler(NewService(repo))
	mux := http.NewServeMux()
	handler.Register(mux)

	req := httptest.NewRequest(http.MethodPost, "/auth/register", strings.NewReader(
		`{"name":"Ada Lovelace","email":"ada@example.com","password":"secret"}`,
	))
	res := httptest.NewRecorder()
	mux.ServeHTTP(res, req)

	if res.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d; body: %s", res.Code, http.StatusCreated, res.Body.String())
	}
	if got, want := res.Body.String(), "User is created : ada@example.com"; got != want {
		t.Fatalf("body = %q, want %q", got, want)
	}
	if got, want := res.Header().Get("Content-Type"), "text/plain; charset=utf-8"; got != want {
		t.Fatalf("Content-Type = %q, want %q", got, want)
	}

	created, err := repo.ByEmail(context.Background(), "ada@example.com")
	if err != nil {
		t.Fatalf("find created user: %v", err)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(created.PasswordHash), []byte("secret")); err != nil {
		t.Fatalf("password was not stored as a valid hash: %v", err)
	}
}

func TestRegisterHandlerRejectsInvalidRequest(t *testing.T) {
	handler := NewHandler(NewService(user.NewMemoryRepository()))
	mux := http.NewServeMux()
	handler.Register(mux)

	req := httptest.NewRequest(http.MethodPost, "/auth/register", strings.NewReader(
		`{"name":"Ada","email":"not-an-email","password":"secret"}`,
	))
	res := httptest.NewRecorder()
	mux.ServeHTTP(res, req)

	if res.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", res.Code, http.StatusBadRequest)
	}
}
