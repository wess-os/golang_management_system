package http

import (
	"encoding/json"
	"net/http"

	"github.com/wess-os/golang_management_system/internal/usecase"

	customMiddleware "github.com/wess-os/golang_management_system/internal/delivery/http/middleware"
)

type FinanceHandler struct {
	financeUC *usecase.FinanceUseCase
}

func NewFinanceHandler(financeUC *usecase.FinanceUseCase) *FinanceHandler {
	return &FinanceHandler{
		financeUC: financeUC,
	}
}

func (h *FinanceHandler) List(w http.ResponseWriter, r *http.Request) {
	role := r.Context().Value(customMiddleware.UserRoleKey).(string)
	if role != "admin" {
		http.Error(w, "forbidden: only admins can view financials", http.StatusForbidden)
		return
	}

	transactions, err := h.financeUC.List(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(transactions)
}
