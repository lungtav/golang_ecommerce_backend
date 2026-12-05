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
	result OrderResult
	err    error
}

func (f *fakeService) CreateOrder(context.Context, string) (OrderResult, error) {
	return f.result, f.err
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
