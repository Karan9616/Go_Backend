package main

type User struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type createUserRequest struct {
	Name string `json:"name"`
}

var users = map[string]User{
	"550e8400-e29b-41d4-a716-446655440000": {ID: "550e8400-e29b-41d4-a716-446655440000", Name: "Tiago"},
	"7c9e6679-7425-40de-944b-e07fc1f90ae7": {ID: "7c9e6679-7425-40de-944b-e07fc1f90ae7", Name: "John"},
	"f47ac10b-58cc-4372-a567-0e02b2c3d479": {ID: "f47ac10b-58cc-4372-a567-0e02b2c3d479", Name: "Jade"},
	"9b2c3d4e-5f60-4a71-8b92-c3d4e5f60718": {ID: "9b2c3d4e-5f60-4a71-8b92-c3d4e5f60718", Name: "Thor"},
	"2d7f6a91-3c84-4e50-a1b2-6f9d8c7e5a43": {ID: "2d7f6a91-3c84-4e50-a1b2-6f9d8c7e5a43", Name: "Mia"},
}
