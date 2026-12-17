package order

import "time"
import "errors"

var (
	ErrCustomerRequired = errors.New("customer is mandatory")
	ErrCustomerNotFound = errors.New("customer not found")
	ErrNotFound         = errors.New("order not found")
	ErrProductNotFound  = errors.New("Product Not Found")
	ErrInvalidQuantity  = errors.New("order item quantity must be positive")
)

type Status string

const StatusPending Status = "pending"

type Order struct {
	ID         string      `json:"id"`
	Status     Status      `json:"status"`
	CustomerID string      `json:"customer_id"`
	CreatedAt  time.Time   `json:"created_at"`
	Items      []OrderItem `json:"items,omitempty"`
}

type OrderItemInput struct {
	ProductID string `json:"product_id"`
	Quantity  int    `json:"quantity"`
}

type OrderItem struct {
	ProductID string `json:"product_id"`
	Quantity  int    `json:"quantity"`
	UnitPrice int    `json:"unit_price"`
}

type PlaceOrderRequest struct {
	CustomerID string           `json:"customer_id"`
	Items      []OrderItemInput `json:"items"`
}
