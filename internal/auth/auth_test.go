package auth

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"ECommerce_APP/internal/user"
	"golang.org/x/crypto/bcrypt"
)

func newTestMux(repo *user.MemoryRepository, tokenManager *TokenManager) *http.ServeMux {
	handler := NewHandler(NewService(repo, tokenManager, NewMemoryRefreshTokenRepository()))
	mux := http.NewServeMux()
	handler.Register(mux)
	return mux
}

func registerAndLoginTestUser(t *testing.T, mux *http.ServeMux) TokenPair {
	t.Helper()

	registerReq := httptest.NewRequest(http.MethodPost, "/auth/register", strings.NewReader(
		`{"name":"Ada Lovelace","email":"ada@example.com","password":"secret"}`,
	))
	registerRes := httptest.NewRecorder()
	mux.ServeHTTP(registerRes, registerReq)
	if registerRes.Code != http.StatusCreated {
		t.Fatalf("register status = %d, want %d; body: %s", registerRes.Code, http.StatusCreated, registerRes.Body.String())
	}

	loginReq := httptest.NewRequest(http.MethodPost, "/auth/login", strings.NewReader(
		`{"email":"ada@example.com","password":"secret"}`,
	))
	loginRes := httptest.NewRecorder()
	mux.ServeHTTP(loginRes, loginReq)
	if loginRes.Code != http.StatusOK {
		t.Fatalf("login status = %d, want %d; body: %s", loginRes.Code, http.StatusOK, loginRes.Body.String())
	}

	var tokens TokenPair
	if err := json.NewDecoder(loginRes.Body).Decode(&tokens); err != nil {
		t.Fatalf("decode login response: %v", err)
	}
	if tokens.AccessToken == "" || tokens.RefreshToken == "" {
		t.Fatalf("login response = %#v, want access and refresh tokens", tokens)
	}
	return tokens
}

func TestRegisterHandlerCreatesUser(t *testing.T) {
	repo := user.NewMemoryRepository()
	mux := newTestMux(repo, NewTokenManager("test-secret"))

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
	mux := newTestMux(user.NewMemoryRepository(), NewTokenManager("test-secret"))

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
	mux := newTestMux(repo, tokenManager)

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
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		TokenType    string `json:"token_type"`
	}
	if err := json.NewDecoder(loginRes.Body).Decode(&response); err != nil {
		t.Fatalf("decode login response: %v", err)
	}
	if response.TokenType != "Bearer" || response.AccessToken == "" || response.RefreshToken == "" {
		t.Fatalf("login response = %#v, want bearer access and refresh tokens", response)
	}
	if _, err := tokenManager.ValidateAccessToken(response.AccessToken); err != nil {
		t.Fatalf("validate returned JWT: %v", err)
	}
}

func TestLoginHandlerRejectsInvalidCredentials(t *testing.T) {
	repo := user.NewMemoryRepository()
	mux := newTestMux(repo, NewTokenManager("test-secret"))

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

func TestRefreshHandlerRotatesRefreshToken(t *testing.T) {
	tokenManager := NewTokenManager("test-secret")
	mux := newTestMux(user.NewMemoryRepository(), tokenManager)
	tokens := registerAndLoginTestUser(t, mux)

	refresh := func(token string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/auth/refresh", strings.NewReader(
			`{"refresh_token":"`+token+`"}`,
		))
		res := httptest.NewRecorder()
		mux.ServeHTTP(res, req)
		return res
	}

	refreshRes := refresh(tokens.RefreshToken)
	if refreshRes.Code != http.StatusOK {
		t.Fatalf("refresh status = %d, want %d; body: %s", refreshRes.Code, http.StatusOK, refreshRes.Body.String())
	}

	var refreshed TokenPair
	if err := json.NewDecoder(refreshRes.Body).Decode(&refreshed); err != nil {
		t.Fatalf("decode refresh response: %v", err)
	}
	if refreshed.AccessToken == "" || refreshed.RefreshToken == "" || refreshed.RefreshToken == tokens.RefreshToken {
		t.Fatalf("refresh response = %#v, want a new access and refresh token", refreshed)
	}
	if _, err := tokenManager.ValidateAccessToken(refreshed.AccessToken); err != nil {
		t.Fatalf("validate refreshed access token: %v", err)
	}

	replayRes := refresh(tokens.RefreshToken)
	if replayRes.Code != http.StatusUnauthorized {
		t.Fatalf("replayed refresh status = %d, want %d; body: %s", replayRes.Code, http.StatusUnauthorized, replayRes.Body.String())
	}

	familyRes := refresh(refreshed.RefreshToken)
	if familyRes.Code != http.StatusUnauthorized {
		t.Fatalf("refresh after token reuse status = %d, want %d; body: %s", familyRes.Code, http.StatusUnauthorized, familyRes.Body.String())
	}
}

func TestLogoutHandlerRevokesRefreshToken(t *testing.T) {
	mux := newTestMux(user.NewMemoryRepository(), NewTokenManager("test-secret"))
	tokens := registerAndLoginTestUser(t, mux)

	logoutReq := httptest.NewRequest(http.MethodPost, "/auth/logout", strings.NewReader(
		`{"refresh_token":"`+tokens.RefreshToken+`"}`,
	))
	logoutRes := httptest.NewRecorder()
	mux.ServeHTTP(logoutRes, logoutReq)
	if logoutRes.Code != http.StatusNoContent {
		t.Fatalf("logout status = %d, want %d; body: %s", logoutRes.Code, http.StatusNoContent, logoutRes.Body.String())
	}

	refreshReq := httptest.NewRequest(http.MethodPost, "/auth/refresh", strings.NewReader(
		`{"refresh_token":"`+tokens.RefreshToken+`"}`,
	))
	refreshRes := httptest.NewRecorder()
	mux.ServeHTTP(refreshRes, refreshReq)
	if refreshRes.Code != http.StatusUnauthorized {
		t.Fatalf("refresh after logout status = %d, want %d; body: %s", refreshRes.Code, http.StatusUnauthorized, refreshRes.Body.String())
	}
}
