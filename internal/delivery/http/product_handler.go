package http

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgtype"

	customMiddleware "github.com/wess-os/golang_management_system/internal/delivery/http/middleware"

	"github.com/wess-os/golang_management_system/internal/repository"
	"github.com/wess-os/golang_management_system/internal/usecase"
)

type ProductHandler struct {
	productUC *usecase.ProductUseCase
}

func NewProductHandler(productUC *usecase.ProductUseCase) *ProductHandler {
	return &ProductHandler{
		productUC: productUC,
	}
}

type createProductRequest struct {
	Name          string  `json:"name"`
	Description   string  `json:"description"`
	Price         float64 `json:"price"`
	StockQuantity int32   `json:"stock_quantity"`
}

func (h *ProductHandler) Create(w http.ResponseWriter, r *http.Request) {
	role := r.Context().Value(customMiddleware.UserRoleKey).(string)
	if role != "admin" {
		http.Error(w, "forbidden: only admins can create products", http.StatusForbidden)
		return
	}

	var req createProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json body", http.StatusBadRequest)
		return
	}

	var pgPrice pgtype.Numeric
	pgPrice.Scan(fmt.Sprintf("%f", req.Price))

	var pgDesc pgtype.Text
	if req.Description != "" {
		pgDesc = pgtype.Text{String: req.Description, Valid: true}
	}

	product, err := h.productUC.Create(r.Context(), repository.CreateProductParams{
		Name:          req.Name,
		Description:   pgDesc,
		Price:         pgPrice,
		StockQuantity: req.StockQuantity,
	})

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(product)
}

func (h *ProductHandler) List(w http.ResponseWriter, r *http.Request) {
	products, err := h.productUC.List(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(products)
}

func (h *ProductHandler) Update(w http.ResponseWriter, r *http.Request) {
	role := r.Context().Value(customMiddleware.UserRoleKey).(string)
	if role != "admin" {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}

	productID := chi.URLParam(r, "id")

	var req createProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json body", http.StatusBadRequest)
		return
	}

	var pgPrice pgtype.Numeric
	pgPrice.Scan(fmt.Sprintf("%f", req.Price))

	var pgDesc pgtype.Text
	if req.Description != "" {
		pgDesc = pgtype.Text{String: req.Description, Valid: true}
	}

	var pgID pgtype.UUID
	pgID.Scan(productID)

	product, err := h.productUC.Update(r.Context(), usecase.UpdateProductParams{
		ID:          pgID,
		Name:        req.Name,
		Description: pgDesc,
		Price:       pgPrice,
	})

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(product)
}

func (h *ProductHandler) Delete(w http.ResponseWriter, r *http.Request) {
	role := r.Context().Value(customMiddleware.UserRoleKey).(string)
	if role != "admin" {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}

	productID := chi.URLParam(r, "id")

	if err := h.productUC.Delete(r.Context(), productID); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
