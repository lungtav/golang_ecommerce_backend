package orders

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/lungtav/golang_ecommerce_backend/internals/platform/middleware"
	"github.com/lungtav/golang_ecommerce_backend/internals/platform/response"
)

type handler struct {
	service Service
}

func NewHandler(service Service) *handler {
	return &handler{service: service}
}

func (h *handler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	userId, ok := middleware.UserId(r.Context())

	if !ok {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	OrderResult, err := h.service.CreateOrder(r.Context(), userId)

	if err != nil {
		switch {
		case errors.Is(err, ErrEmptyCart):
			response.Error(w, http.StatusConflict, "no items in the cart")
			return
		case errors.Is(err, ErrNotEnoughStock):
			response.Error(w, http.StatusConflict, "your requested quantity is more than is available")
			return
		default:
			response.Error(w, http.StatusInternalServerError, "internal server error")
			return
		}
	}

	response.JSON(w, http.StatusCreated, map[string]any{
		"order": OrderResponse{
			ID:          OrderResult.ID,
			TotalInKobo: OrderResult.TotalInKobo,
		},
	})
}

func (h *handler) ListOrders(w http.ResponseWriter, r *http.Request) {
	userId, ok := middleware.UserId(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	limit, offset, ok := pagination(w, r)
	if !ok {
		return
	}

	orders, err := h.service.ListOrders(r.Context(), userId, limit, offset)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "internal server error")
		return
	}

	response.JSON(w, http.StatusOK, map[string]any{"orders": orders})
}

func (h *handler) GetOrder(w http.ResponseWriter, r *http.Request) {
	userId, ok := middleware.UserId(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	orderID := chi.URLParam(r, "orderId")

	order, err := h.service.GetOrder(r.Context(), orderID, userId)
	if err != nil {
		switch {
		case errors.Is(err, ErrOrderNotFound):
			response.Error(w, http.StatusNotFound, "order not found")
		default:
			response.Error(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}

	response.JSON(w, http.StatusOK, map[string]any{"order": order})
}

// pagination parses limit/offset query parameters with safe defaults.
func pagination(w http.ResponseWriter, r *http.Request) (limit, offset int32, ok bool) {
	limit, offset = 20, 0

	if raw := r.URL.Query().Get("limit"); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil || value < 1 || value > 100 {
			response.Error(w, http.StatusBadRequest, "limit must be between 1 and 100")
			return 0, 0, false
		}
		limit = int32(value)
	}

	if raw := r.URL.Query().Get("offset"); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil || value < 0 {
			response.Error(w, http.StatusBadRequest, "offset must be zero or greater")
			return 0, 0, false
		}
		offset = int32(value)
	}

	return limit, offset, true
}
