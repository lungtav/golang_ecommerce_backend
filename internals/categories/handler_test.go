package categories

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/lungtav/golang_ecommerce_backend/internals/db"
)

type fakeService struct {
	createErr  error
	categories []db.ListCategoriesRow
	listErr    error
}

func (f *fakeService) CreateCategory(context.Context, string) error {
	return f.createErr
}

func (f *fakeService) ListCategories(context.Context) ([]db.ListCategoriesRow, error) {
	return f.categories, f.listErr
}

func TestCreateCategoryMapsConflict(t *testing.T) {
	t.Parallel()

	req := httptest.NewRequest(http.MethodPost, "/categories", strings.NewReader(`{"name":"shoes"}`))
	rec := httptest.NewRecorder()

	NewHandler(&fakeService{createErr: ErrConflictError}).CreateCategory(rec, req)

	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, want 409", rec.Code)
	}
}

func TestListCategories(t *testing.T) {
	t.Parallel()

	handler := NewHandler(&fakeService{
		categories: []db.ListCategoriesRow{{Name: "shoes"}},
	})

	req := httptest.NewRequest(http.MethodGet, "/categories", nil)
	rec := httptest.NewRecorder()

	handler.ListCategories(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "shoes") {
		t.Fatalf("body = %s, want the category name", rec.Body.String())
	}
}

func TestListCategoriesError(t *testing.T) {
	t.Parallel()

	handler := NewHandler(&fakeService{listErr: context.DeadlineExceeded})

	req := httptest.NewRequest(http.MethodGet, "/categories", nil)
	rec := httptest.NewRecorder()

	handler.ListCategories(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rec.Code)
	}
}
