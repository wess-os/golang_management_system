package http

import (
	"encoding/json"
	"net/http"

	customMiddleware "github.com/wess-os/golang_management_system/internal/delivery/http/middleware"
	"github.com/wess-os/golang_management_system/internal/usecase"
)

type OrderHandler struct {
	orderUC *usecase.OrderUseCase
}

func NewOrderHandler(orderUC *usecase.OrderUseCase) *OrderHandler {
	return &OrderHandler{
		orderUC: orderUC,
	}
}

type createOrderRequest struct {
	Items []usecase.OrderItemInput `json:"items"`
}

func (h *OrderHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createOrderRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json body", http.StatusBadRequest)
		return
	}

	if len(req.Items) == 0 {
		http.Error(w, "order must have at least one item", http.StatusBadRequest)
		return
	}

	userID := r.Context().Value(customMiddleware.UserIDKey).(string)

	input := usecase.CreateOrderInput{
		UserID: userID,
		Items:  req.Items,
	}

	order, err := h.orderUC.Create(r.Context(), input)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(order)
}
