package user

import "errors"

var (
	ErrNotFound = errors.New("User Not Found!!!")
	ErrNameRequired =  errors.New(" User Name is Mandatory!!!")
)

type User struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type createUserRequest struct {
	Name string `json:"name"`
}