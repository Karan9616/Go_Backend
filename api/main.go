package main

//entrypoint ,Server Setup
// main.go---> handle.go -----> Service.go -----> Memory.go

import (
	"ECommerce_APP/internal/auth"
	"ECommerce_APP/internal/order"
	"ECommerce_APP/internal/product"
	"ECommerce_APP/internal/user"
	"context"
	"errors"
	"os"
	"strings"
	"time"

	"log"
	"net/http"

	"github.com/joho/godotenv"
)

func main() {
	//STORAGE ---> SERVICE ---> TRANSPORT LAYER

	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Println("failed to load .env: ", err)
		log.Println("Set the JWT Secret in the environment variable")
	}

	ctx := context.Background()

	tokenSecret := os.Getenv("JWT_SECRET")
	if strings.TrimSpace(tokenSecret) == "" {
		log.Fatal("JWT_SECRET must be set")
	}

	userRepo := user.NewMemoryRepository()
	userSvc := user.NewServer(userRepo)
	userHandler := user.NewHandler(userSvc)

	tokenManager := auth.NewTokenManager(tokenSecret)

	// Create refresh-token repository.
	refreshTokenRepo := auth.NewMemoryRefreshTokenRepository()

	// Inject both repositories and the token manager.
	authSvc := auth.NewService(
		userRepo,
		tokenManager,
		refreshTokenRepo,
	)
	authHandler := *auth.NewHandler(authSvc)

	//Setting up Middleware
	authMiddleware := auth.NewMiddleware(tokenManager)

	productRepo := product.NewMemoryRepository()
	productSvc := product.NewServer(productRepo)
	productHandler := product.NewHandler(productSvc)

	orderRepo := order.NewMemoryRepository()
	orderSvc := order.NewServer(orderRepo, productRepo)
	orderHandler := order.NewHandler(orderSvc)

	mux := http.NewServeMux()
	authHandler.Register(mux)
	userHandler.Register(mux)
	orderHandler.Register(mux, authMiddleware)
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
