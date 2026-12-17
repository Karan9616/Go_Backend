package user

import (
	"ECommerce_APP/internal/platform/httpx"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

// this file is mainly for handling the User HTTP request and then send request to Service.go file
// handle.go -----> Service.go -----> Memory.go

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /users", h.list)
	mux.HandleFunc("POST /users", h.create)
	mux.HandleFunc("GET /users/{id}", h.get)

}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	fmt.Println(" Hey I want to see the  context is --->", ctx)
	usersList, err := h.svc.List(ctx)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	httpx.WriteJson(w, http.StatusOK, usersList)
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := r.PathValue("id")
	foundUser, err := h.svc.Get(ctx, id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			http.Error(w, "user not found", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	httpx.WriteJson(w, http.StatusOK, foundUser)
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req createUserRequest
	// the below step is reading Json from request body and converting it into the
	// also make sure teh Decode(&req) , it passes a pointer to req for the decoder to fill in.
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON request body", http.StatusBadRequest)
		return
	}
	newUser, err := h.svc.Create(ctx, req)
	if err != nil {
		http.Error(w, "user not created", http.StatusInternalServerError) //500
		return
	}
	httpx.WriteJson(w, http.StatusCreated, newUser)
}
