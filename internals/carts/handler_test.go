package carts

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/lungtav/golang_ecommerce_backend/internals/db"
	mw "github.com/lungtav/golang_ecommerce_backend/internals/platform/middleware"
	"github.com/lungtav/golang_ecommerce_backend/internals/platform/tokens"
)

type fakeService struct {
	addErr    error
	items     []db.GetCartItemsRow
	getErr    error
	updateErr error
	removeErr error
}

func (f *fakeService) AddToCart(context.Context, AddToCartRequest, string) error {
	return f.addErr
}

func (f *fakeService) GetCartItems(context.Context, string) ([]db.GetCartItemsRow, error) {
	return f.items, f.getErr
}

func (f *fakeService) UpdateCartItem(context.Context, string, string, int) error {
	return f.updateErr
}

func (f *fakeService) RemoveCartItem(context.Context, string, string) error {
	return f.removeErr
}

func authed(t *testing.T, handler http.Handler) (http.Handler, string) {
	t.Helper()

	secret := strings.Repeat("s", 32)
	token, err := tokens.GenerateAccessToken("user-123", secret)
	if err != nil {
		t.Fatalf("GenerateAccessToken() error = %v", err)
	}

	return mw.Auth(secret)(handler), token
}

func TestAddToCartRequiresAuthentication(t *testing.T) {
	t.Parallel()

	req := httptest.NewRequest(http.MethodPost, "/carts", strings.NewReader(`{}`))
	rec := httptest.NewRecorder()

	NewHandler(&fakeService{}).AddToCart(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
}

func TestAddToCartMapsServiceErrors(t *testing.T) {
	t.Parallel()

	body := `{"product_id":"p1","product_variant_id":"v1","quantity":2}`

	tests := []struct {
		name       string
		err        error
		wantStatus int
	}{
		{"product missing", ErrNoProduct, http.StatusNotFound},
		{"out of stock", ErrOutOfStock, http.StatusConflict},
		{"not enough stock", ErrNotEnoughStock, http.StatusConflict},
		{"success", nil, http.StatusOK},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			handler, token := authed(t, http.HandlerFunc(NewHandler(&fakeService{addErr: tt.err}).AddToCart))
			req := httptest.NewRequest(http.MethodPost, "/carts", strings.NewReader(body))
			req.Header.Set("Authorization", "Bearer "+token)
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d; body = %s", rec.Code, tt.wantStatus, rec.Body.String())
			}
		})
	}
}

func TestGetCartItemsReturnsEmptyList(t *testing.T) {
	t.Parallel()

	handler, token := authed(t, http.HandlerFunc(NewHandler(&fakeService{getErr: ErrNoCartItem}).GetCartItems))
	req := httptest.NewRequest(http.MethodGet, "/carts", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `"cart":[]`) {
		t.Fatalf("body = %s, want an empty cart array", rec.Body.String())
	}
}

func TestUpdateCartItemMapsServiceErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		err        error
		wantStatus int
	}{
		{"cart item missing", ErrNoCartItem, http.StatusNotFound},
		{"product missing", ErrNoProduct, http.StatusNotFound},
		{"not enough stock", ErrNotEnoughStock, http.StatusConflict},
		{"success", nil, http.StatusOK},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			handler, token := authed(t, http.HandlerFunc(NewHandler(&fakeService{updateErr: tt.err}).UpdateCartItem))
			req := httptest.NewRequest(http.MethodPatch, "/carts/v1", strings.NewReader(`{"quantity":3}`))
			req.Header.Set("Authorization", "Bearer "+token)
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d; body = %s", rec.Code, tt.wantStatus, rec.Body.String())
			}
		})
	}
}

func TestRemoveCartItem(t *testing.T) {
	t.Parallel()

	handler, token := authed(t, http.HandlerFunc(NewHandler(&fakeService{}).RemoveCartItem))
	req := httptest.NewRequest(http.MethodDelete, "/carts/v1", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
}

func TestGetCartItemsSuccess(t *testing.T) {
	t.Parallel()

	handler, token := authed(t, http.HandlerFunc(NewHandler(&fakeService{
		items: []db.GetCartItemsRow{{ProductName: "Shirt", Quantity: 2, PriceInKobo: 5000, LineTotal: 10000}},
	}).GetCartItems))
	req := httptest.NewRequest(http.MethodGet, "/carts", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "Shirt") {
		t.Fatalf("body = %s, want the product name", rec.Body.String())
	}
}
