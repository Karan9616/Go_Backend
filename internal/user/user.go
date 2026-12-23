package user

import (
	"errors"
	"time"
)

var (
	ErrNotFound = errors.New("User Not Found!!!")
	ErrNameRequired =  errors.New(" User Name is Mandatory!!!")
)

type Role string

const (
    RoleCustomer Role = "customer"
    RoleAdmin    Role = "admin"
)

type User struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Email        string `json:"email"`
    PasswordHash string `json:"-"`            // The - tells Go's JSON encoder to ignore that field.
    Role         Role   `json:"role"`
	CreatedAt    time.Time `json:"created_at"`
}

type createUserRequest struct {
	Name string `json:"name"`
}