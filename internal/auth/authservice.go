package auth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log"

	"ECommerce_APP/internal/user"

	"golang.org/x/crypto/bcrypt"
)

type Repository interface {
	Create(ctx context.Context, u user.User) (user.User, error)
	ByEmail(ctx context.Context, email string) (user.User, error)
}

type Service struct {
	repo         Repository
	tokenManager *TokenManager
}

func NewService(userrepo Repository, tokenManager *TokenManager) *Service {
	return &Service{repo: userrepo, tokenManager: tokenManager}
}

func (s *Service) Register(ctx context.Context, req RegisterRequest) (user.User, error) {
	if err := validateRegisterRequest(req); err != nil {
		return user.User{}, err
	}

	_, err := s.repo.ByEmail(ctx, req.Email)
	if err == nil {
		return user.User{}, ErrEmailTaken
	}
	if !errors.Is(err, user.ErrNotFound) {
		return user.User{}, fmt.Errorf("check registered email: %w", err)
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return user.User{}, fmt.Errorf("hash password: %w", err)
	}

	idBytes := make([]byte, 16)
	if _, err := rand.Read(idBytes); err != nil {
		return user.User{}, fmt.Errorf("generate user id: %w", err)
	}

	created, err := s.repo.Create(ctx, user.User{
		ID:           hex.EncodeToString(idBytes),
		Name:         req.Name,
		Email:        req.Email,
		PasswordHash: string(passwordHash),
		Role:         user.RoleCustomer,
	})
	if err != nil {
		return user.User{}, fmt.Errorf("create user: %w", err)
	}
	return created, nil
}

func (s *Service) Login(ctx context.Context, req LoginRequest) (string, error) {
	if err := validateLoginRequest(req); err != nil {
		return "", err
	}

	u, err := s.repo.ByEmail(ctx, req.Email)
	if errors.Is(err, user.ErrNotFound) {
		return "", ErrInvalidCredentials
	}
	if err != nil {
		return "", fmt.Errorf("find user by email: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(req.Password)); err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) || errors.Is(err, bcrypt.ErrHashTooShort) {
			return "", ErrInvalidCredentials
		}
		return "", fmt.Errorf("compare password hash: %w", err)
	}

	token, err := s.tokenManager.GenerateAccessToken(u)
	log.Println("HEy the JWT token for USER Email:",u.Email,"JWT TOKEN --->",token)
	if err != nil {
		return "", fmt.Errorf("generate access token: %w", err)
	}
	return token, nil
}