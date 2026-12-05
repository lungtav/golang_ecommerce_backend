package products

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/lungtav/golang_ecommerce_backend/internals/platform/middleware"
	"github.com/lungtav/golang_ecommerce_backend/internals/platform/request"
	"github.com/lungtav/golang_ecommerce_backend/internals/platform/response"
)

type handler struct {
	service Service
}

func NewHandler(service Service) *handler {
	return &handler{service: service}
}

func (h *handler) CreateProduct(w http.ResponseWriter, r *http.Request) {
	userId, ok := middleware.UserId(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req CreateProductsRequest

	if !request.Decode(w, r, &req, 1<<10) {
		return
	}

	product, err := h.service.CreateProduct(r.Context(), req, userId)

	if err != nil {
		switch {
		case errors.Is(err, ErrNoStore):
			response.Error(w, http.StatusNotFound, "store doesn't exist")
			return
		case errors.Is(err, ErrNoCategory):
			response.Error(w, http.StatusNotFound, "category doesn't exist")
			return
		case errors.Is(err, ErrNotStoreOwn):
			response.Error(w, http.StatusForbidden, "you do not own this store")
			return
		default:
			response.Error(w, http.StatusInternalServerError, "internal server error")
			return
		}
	}

	response.JSON(w, http.StatusCreated, map[string]any{"product": product})
}

func (h *handler) GetProduct(w http.ResponseWriter, r *http.Request) {
	productID := chi.URLParam(r, "productId")

	product, err := h.service.GetProduct(r.Context(), productID)
	if err != nil {
		switch {
		case errors.Is(err, ErrNoProduct):
			response.Error(w, http.StatusNotFound, "product not found")
		default:
			response.Error(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}

	response.JSON(w, http.StatusOK, map[string]any{"product": product})
}
