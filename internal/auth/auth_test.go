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
	handler := NewHandler(NewService(repo, NewTokenManager("test-secret")))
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
	handler := NewHandler(NewService(user.NewMemoryRepository(), NewTokenManager("test-secret")))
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

func TestLoginHandlerReturnsJWTForValidPassword(t *testing.T) {
	repo := user.NewMemoryRepository()
	tokenManager := NewTokenManager("test-secret")
	handler := NewHandler(NewService(repo, tokenManager))
	mux := http.NewServeMux()
	handler.Register(mux)

	registerReq := httptest.NewRequest(http.MethodPost, "/auth/register", strings.NewReader(
		`{"name":"Ada Lovelace","email":"ada@example.com","password":" secret "}`,
	))
	registerRes := httptest.NewRecorder()
	mux.ServeHTTP(registerRes, registerReq)
	if registerRes.Code != http.StatusCreated {
		t.Fatalf("register status = %d, want %d; body: %s", registerRes.Code, http.StatusCreated, registerRes.Body.String())
	}

	loginReq := httptest.NewRequest(http.MethodPost, "/auth/login", strings.NewReader(
		`{"email":"ada@example.com","password":" secret "}`,
	))
	loginRes := httptest.NewRecorder()
	mux.ServeHTTP(loginRes, loginReq)
	if loginRes.Code != http.StatusOK {
		t.Fatalf("login status = %d, want %d; body: %s", loginRes.Code, http.StatusOK, loginRes.Body.String())
	}

	var response struct {
		AccessToken string `json:"access_token"`
		TokenType   string `json:"token_type"`
	}
	if err := json.NewDecoder(loginRes.Body).Decode(&response); err != nil {
		t.Fatalf("decode login response: %v", err)
	}
	if response.TokenType != "Bearer" || response.AccessToken == "" {
		t.Fatalf("login response = %#v, want bearer token", response)
	}
	if _, err := tokenManager.ValidateAccessToken(response.AccessToken); err != nil {
		t.Fatalf("validate returned JWT: %v", err)
	}
}

func TestLoginHandlerRejectsInvalidCredentials(t *testing.T) {
	repo := user.NewMemoryRepository()
	handler := NewHandler(NewService(repo, NewTokenManager("test-secret")))
	mux := http.NewServeMux()
	handler.Register(mux)

	registerReq := httptest.NewRequest(http.MethodPost, "/auth/register", strings.NewReader(
		`{"name":"Ada Lovelace","email":"ada@example.com","password":"secret"}`,
	))
	registerRes := httptest.NewRecorder()
	mux.ServeHTTP(registerRes, registerReq)

	for _, body := range []string{
		`{"email":"ada@example.com","password":"incorrect"}`,
		`{"email":"unknown@example.com","password":"secret"}`,
	} {
		loginReq := httptest.NewRequest(http.MethodPost, "/auth/login", strings.NewReader(body))
		loginRes := httptest.NewRecorder()
		mux.ServeHTTP(loginRes, loginReq)

		if loginRes.Code != http.StatusUnauthorized {
			t.Errorf("login status = %d, want %d; body: %s", loginRes.Code, http.StatusUnauthorized, loginRes.Body.String())
		}
	}
}
