package main

//entrypoint ,Server Setup
// main.go---> handle.go -----> Service.go -----> Memory.go

import (
	"ECommerce_APP/internal/auth"
	"ECommerce_APP/internal/order"
	"ECommerce_APP/internal/product"
	"ECommerce_APP/internal/user"
	"context"
	"time"

	"log"
	"net/http"
)

func main() {
	//STORAGE ---> SERVICE ---> TRANSPORT LAYER

	ctx := context.Background()

	

	

	userRepo := user.NewMemoryRepository()
	userSvc := user.NewServer(userRepo)
	userHandler := user.NewHandler(userSvc)

	authSvc := auth.NewService(userRepo)
	authHandler := *auth.NewHandler(authSvc)

	productRepo := product.NewMemoryRepository()
	productSvc := product.NewServer(productRepo)
	productHandler := product.NewHandler(productSvc)

	orderRepo := order.NewMemoryRepository()
	orderSvc := order.NewServer(orderRepo, productRepo)
	orderHandler := order.NewHandler(orderSvc)

	mux := http.NewServeMux()
	authHandler.Register(mux)
	userHandler.Register(mux)
	orderHandler.Register(mux)
	productHandler.Register(mux)

	if err := product.Seed(ctx, productRepo); err != nil {
		log.Fatal("products no seeded")
	}
	log.Println("Product List has been Seeded")
	srv := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Println("Server is Running")

	// ListenAndServe starts the server with the address and HTTP handler.
	if err := srv.ListenAndServe(); err != nil {
		log.Fatal("server failed to start", err)
	}
}
