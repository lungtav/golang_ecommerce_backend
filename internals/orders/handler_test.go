package orders

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	mw "github.com/lungtav/golang_ecommerce_backend/internals/platform/middleware"
	"github.com/lungtav/golang_ecommerce_backend/internals/platform/tokens"
)

type fakeService struct {
	result    OrderResult
	err       error
	orders    []OrderSummary
	listErr   error
	detail    OrderDetail
	detailErr error
}

func (f *fakeService) CreateOrder(context.Context, string) (OrderResult, error) {
	return f.result, f.err
}

func (f *fakeService) ListOrders(context.Context, string, int32, int32) ([]OrderSummary, error) {
	return f.orders, f.listErr
}

func (f *fakeService) GetOrder(context.Context, string, string) (OrderDetail, error) {
	return f.detail, f.detailErr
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

func TestCreateOrderRequiresAuthentication(t *testing.T) {
	t.Parallel()

	req := httptest.NewRequest(http.MethodPost, "/orders", nil)
	rec := httptest.NewRecorder()

	NewHandler(&fakeService{}).CreateOrder(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
}

func TestListOrders(t *testing.T) {
	t.Parallel()

	handler, token := authed(t, http.HandlerFunc(NewHandler(&fakeService{
		orders: []OrderSummary{{Status: "successful", AmountInKobo: 12500, Currency: "NGN"}},
	}).ListOrders))

	req := httptest.NewRequest(http.MethodGet, "/orders?limit=10&offset=0", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body = %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"amount_in_kobo":12500`) {
		t.Fatalf("body = %s, want the order total", rec.Body.String())
	}
}

func TestListOrdersRejectsInvalidPagination(t *testing.T) {
	t.Parallel()

	handler, token := authed(t, http.HandlerFunc(NewHandler(&fakeService{}).ListOrders))
	req := httptest.NewRequest(http.MethodGet, "/orders?limit=500", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
}

func TestGetOrder(t *testing.T) {
	t.Parallel()

	handler, token := authed(t, http.HandlerFunc(NewHandler(&fakeService{
		detail: OrderDetail{
			OrderSummary: OrderSummary{Status: "successful", AmountInKobo: 12500, Currency: "NGN"},
			Items:        []OrderItem{{ProductName: "Shirt", Quantity: 2, PriceInKobo: 6250}},
		},
	}).GetOrder))

	req := httptest.NewRequest(http.MethodGet, "/orders/order-1", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body = %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "Shirt") {
		t.Fatalf("body = %s, want the order item", rec.Body.String())
	}
}

func TestGetOrderNotFound(t *testing.T) {
	t.Parallel()

	handler, token := authed(t, http.HandlerFunc(NewHandler(&fakeService{detailErr: ErrOrderNotFound}).GetOrder))
	req := httptest.NewRequest(http.MethodGet, "/orders/missing", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
}

func TestCreateOrderMapsServiceErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		err        error
		wantStatus int
	}{
		{"empty cart", ErrEmptyCart, http.StatusConflict},
		{"not enough stock", ErrNotEnoughStock, http.StatusConflict},
		{"success", nil, http.StatusCreated},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			handler, token := authed(t, http.HandlerFunc(NewHandler(&fakeService{
				result: OrderResult{TotalInKobo: 12500},
				err:    tt.err,
			}).CreateOrder))

			req := httptest.NewRequest(http.MethodPost, "/orders", nil)
			req.Header.Set("Authorization", "Bearer "+token)
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d; body = %s", rec.Code, tt.wantStatus, rec.Body.String())
			}
			if tt.err == nil && !strings.Contains(rec.Body.String(), `"total_in_kobo":12500`) {
				t.Fatalf("body = %s, want the order total", rec.Body.String())
			}
		})
	}
}
