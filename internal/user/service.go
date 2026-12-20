package user

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
)

type Repository interface {
	Create(ctx context.Context, u User) (User,error)
	ByID(ctx context.Context, id string) (User, error)
	ByEmail(ctx context.Context, email string) (User, error)   // this interface is used to Authenticate the user during Login 
	List(ctx context.Context) ([]User, error)
}

// service.go file is mainly fo rhandling validation , Before hitting the request to memory
type Service struct {
	repo Repository
}

func NewServer(repo Repository) *Service {

	return &Service{
		repo: repo,
	}
}

func (s *Service) Get(ctx context.Context, id string) (User, error) {
	return s.repo.ByID(ctx, id)

}

func (s *Service) List(ctx context.Context) ([]User, error) {
	return s.repo.List(ctx)
}

func (s *Service) Create(ctx context.Context, payload createUserRequest) (User,error) {

	if payload.Name == "" {

		return User{},ErrNameRequired
	}
	idBytes := make([]byte, 16)
	if _, err := rand.Read(idBytes); err != nil {
		return User{}, fmt.Errorf("generate user id: %w", err)
	}
	newID := hex.EncodeToString(idBytes)

	newUser := User{
		ID:   newID,
		Name: payload.Name,
	}
	fmt.Println("Service Layer ===hey the New User is--> ", newUser.ID, newUser.Name)
	if _,err := s.repo.Create(ctx, newUser); err != nil {
		return User{},fmt.Errorf("create user:%w",err)
	}
	return newUser, nil
}
