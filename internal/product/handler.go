package product

// in this create funtion to create Product and get Product by ID .
// teh Product Schema is already declared

import (
	"errors"
	"net/http"

	"ECommerce_APP/internal/platform/httpx"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /products", h.getproducts)
	mux.HandleFunc("GET /products/{id}", h.getProductById)
}

func (h *Handler) getProductById(w http.ResponseWriter, r *http.Request) {
	order, err := h.svc.GetProductByID(r.Context(), r.PathValue("id"))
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

func (h *Handler) getproducts(w http.ResponseWriter, r *http.Request) {
	usersList, err := h.svc.GetAllProducts(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	httpx.WriteJson(w, http.StatusOK, usersList)
}
