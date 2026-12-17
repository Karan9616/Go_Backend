package main

//entrypoint ,Server Setup
// main.go---> handle.go -----> Service.go -----> Memory.go

import (
	"ECommerce_APP/internal/order"
	"ECommerce_APP/internal/platform/postgres"
	"ECommerce_APP/internal/product"
	"ECommerce_APP/internal/user"
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return fmt.Errorf("DATABASE_URL must be set")
	}

	connectCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	db, err := postgres.Open(connectCtx, databaseURL)
	cancel()
	if err != nil {
		return err
	}
	defer db.Close()

	userRepo := postgres.NewUserRepository(db)
	userSvc := user.NewServer(userRepo)
	userHandler := user.NewHandler(userSvc)

	productRepo := postgres.NewProductRepository(db)
	productSvc := product.NewServer(productRepo)
	productHandler := product.NewHandler(productSvc)

	orderRepo := postgres.NewOrderRepository(db)
	orderSvc := order.NewServer(orderRepo, productRepo, userRepo)
	orderHandler := order.NewHandler(orderSvc)

	mux := http.NewServeMux()
	userHandler.Register(mux)
	orderHandler.Register(mux)
	productHandler.Register(mux)

	if err := product.Seed(context.Background(), productRepo); err != nil {
		return fmt.Errorf("seed products: %w", err)
	}
	srv := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Println("server listening on :8080")

	if err := srv.ListenAndServe(); err != nil {
		return fmt.Errorf("server failed to start: %w", err)
	}
	return nil
}
