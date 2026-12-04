package main

import (
	"encoding/json"
	"fmt"

	"log"
	"net/http"
	"uuid"
)

type server struct {
	addr string
}

func (s *server) getUsersHandler(w http.ResponseWriter, r *http.Request) {
	//200 status code
	usersList := []User{}
	for _, user := range users {
		usersList = append(usersList, user)

	}

	writeJson(w, http.StatusOK, usersList)
	
}

func (s * server) createUserHandler(w http.ResponseWriter, r *http.Request){
	var req createUserRequest
		// the below step is reading Json from request body and converting it into the
		// also make sure teh Decode(&req) , it passes a pointer to req for the decoder to fill in.
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid JSON request body", http.StatusBadRequest)
			return
		}

		if req.Name == "" {
			http.Error(w, "The User name canot be empty!!!", http.StatusBadRequest)
			return
		}
		newID := uuid.New().String()

		newUser := User{
			ID:   newID,
			Name: req.Name,
		}
		fmt.Println("hey the New User is--> ", newUser.ID, newUser.Name)
		users[newID] = newUser

		writeJson(w, http.StatusCreated, newUser)
		
}

func (s *server) getUserByIdHandler(w http.ResponseWriter, r *http.Request) {
		
			id := r.PathValue("id")

			user, exists := users[id]
			if !exists {
				http.Error(w, "user not found", http.StatusNotFound)
				return
			}
			

			writeJson(w, http.StatusOK, user)
}

func main() {
	srv := &server{addr: ":8080"}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /users",srv.getUsersHandler )
	mux.HandleFunc("POST /users",srv.createUserHandler)
	mux.HandleFunc("GET /users/{id}",srv.getUserByIdHandler)

	log.Println("Server is Running")

	// ListenAndServe starts the server with the address and HTTP handler.
	if err := http.ListenAndServe(srv.addr, mux); err != nil {
		log.Fatal(err)
	}
}
