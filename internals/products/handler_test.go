package products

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
	created   db.GetProductRow
	createErr error
	product   db.GetProductRow
	getErr    error
}

func (f *fakeService) CreateProduct(context.Context, CreateProductsRequest, string) (db.GetProductRow, error) {
	return f.created, f.createErr
}

func (f *fakeService) GetProduct(context.Context, string) (db.GetProductRow, error) {
	return f.product, f.getErr
}

func TestGetProduct(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		service    *fakeService
		wantStatus int
	}{
		{"found", &fakeService{product: db.GetProductRow{Name: "Shirt", Status: "active"}}, http.StatusOK},
		{"missing", &fakeService{getErr: ErrNoProduct}, http.StatusNotFound},
		{"internal error", &fakeService{getErr: context.DeadlineExceeded}, http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequest(http.MethodGet, "/products/p1", nil)
			rec := httptest.NewRecorder()

			NewHandler(tt.service).GetProduct(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if tt.wantStatus == http.StatusOK && !strings.Contains(rec.Body.String(), "Shirt") {
				t.Fatalf("body = %s, want the product", rec.Body.String())
			}
		})
	}
}

func TestCreateProductRequiresAuthentication(t *testing.T) {
	t.Parallel()

	req := httptest.NewRequest(http.MethodPost, "/products", strings.NewReader(`{}`))
	rec := httptest.NewRecorder()

	NewHandler(&fakeService{}).CreateProduct(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
}

func TestCreateProductRejectsForeignStore(t *testing.T) {
	t.Parallel()

	secret := strings.Repeat("s", 32)
	token, err := tokens.GenerateAccessToken("user-123", secret)
	if err != nil {
		t.Fatalf("GenerateAccessToken() error = %v", err)
	}

	handler := mw.Auth(secret)(http.HandlerFunc(NewHandler(&fakeService{
		createErr: ErrNotStoreOwn,
	}).CreateProduct))

	body := `{
		"store_id": "store-1",
		"name": "Shirt",
		"status": "active",
		"category_id": "category-1",
		"variants": [{"price_in_kobo": 1000, "inventory": 2}]
	}`
	req := httptest.NewRequest(http.MethodPost, "/products", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403; body = %s", rec.Code, rec.Body.String())
	}
}
