package products

import (
	"log/slog"
	"net/http"

	"github.com/LakunleD/ecommerce-order/internal/json"
)

type handler struct {
	service Service
}

func NewHandler(service Service) *handler {
	return &handler{
		service: service,
	}
}

func (h *handler) ListProducts(w http.ResponseWriter, r *http.Request) {
	products, err := h.service.ListProducts(r.Context())
	if err != nil {
		slog.Error("An error occurred", "error", err)
		return
	}
	json.Write(w, http.StatusOK, products)
}
