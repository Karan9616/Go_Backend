package order

import "time"
import "errors"

var (
	ErrCustomerRequired = errors.New("customer is mandatory")
	ErrNotFound         = errors.New("order not found")
	ErrProductNotFound  = errors.New("Product Not Found")
)

type Status string

const StatusPending Status = "pending"

type Order struct {
	ID         string    `json:"id"`
	Status     Status    `json:"status"`
	CustomerID string    `json:"customer_id"`
	TotalAmount int64      `json:"total_amount"`
    Items      []OrderItem `json:"items"`
	CreatedAt  time.Time `json:"created_at"`
}

type OrderItem struct {
    ID        int64  `json:"id"`
    ProductID string `json:"product_id"`
    Quantity  int    `json:"quantity"`
    UnitPrice int64  `json:"unit_price"`
}

type OrderItemInput struct {
	ProductID string `json:"product_id"`
	Quantity int `json:"quantity"`
}

type PlaceOrderRequest struct {
	Items []OrderItemInput `json:"items"`
}

