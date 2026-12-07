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
