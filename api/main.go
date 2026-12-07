package main

//entrypoint ,Server Setup
// main.go---> handle.go -----> Service.go -----> Memory.go

import (
	"ECommerce_APP/internal/user"
	"time"

	"log"
	"net/http"
)

type server struct {
	addr string
}


func main() {
	//STORAGE ---> SERVICE ---> TRANSPORT LAYER
    
	userRepo := user.NewMemoryRepository()
	userSvc := user.NewServer(userRepo)
    userHandler := user.NewHandler(userSvc)

	
	mux := http.NewServeMux()
	userHandler.Register(mux)

	srv := &http.Server{
		Addr: ":8080",
		Handler: mux,
		ReadHeaderTimeout:  5 * time.Second,
	}

	log.Println("Server is Running")

	// ListenAndServe starts the server with the address and HTTP handler.
	if err := srv.ListenAndServe(); err != nil {
		log.Fatal("server failed to start",err)
	}
}
