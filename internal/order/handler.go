package order

import (
	"encoding/json"
	"errors"
	"net/http"

	"ECommerce_APP/internal/auth"
	"ECommerce_APP/internal/platform/httpx"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Register(mux *http.ServeMux, authMiddleware *auth.Middleware) {
	mux.Handle("POST /orders", authMiddleware.Authenticate(authMiddleware.RequireRole("customer")(http.HandlerFunc(h.placeOrder))))
	mux.Handle("GET /orders", authMiddleware.Authenticate(http.HandlerFunc(h.getAllOrders)))
	mux.Handle("GET /orders/{id}", authMiddleware.Authenticate(http.HandlerFunc(h.getOrder)))
}

func (h *Handler) placeOrder(w http.ResponseWriter, r *http.Request) {

	// this function is used to create New Order Containing the Order{} struct by passing in the Customer Id , this is fine
	var req PlaceOrderRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	ctx := r.Context()
    

	// this ensures that customer can’t place an order on behalf of another user by changing customer_id in the JSON
	identity, ok := auth.GetIdentity(r.Context())
	if !ok {
		http.Error(w, "unauthenticated", http.StatusUnauthorized)
		return
	}
	if req.CustomerID != "" && req.CustomerID != identity.UserID {
		http.Error(w, "cannot place order for another user", http.StatusForbidden)
		return
	}
	req.CustomerID = identity.UserID

	order, err := h.svc.PlaceOrder(ctx, req)
	if err != nil {
		if errors.Is(err, ErrCustomerRequired) {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	httpx.WriteJson(w, http.StatusCreated, order)
}

func (h *Handler) getOrder(w http.ResponseWriter, r *http.Request) {
	order, err := h.svc.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			http.Error(w, "order not found", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	httpx.WriteJson(w, http.StatusOK, order)
}

func (h *Handler) getAllOrders(w http.ResponseWriter, r *http.Request) {
	orders, err := h.svc.GetAllOrders(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	httpx.WriteJson(w, http.StatusOK, orders)
}
