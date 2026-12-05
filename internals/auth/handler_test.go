package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/lungtav/golang_ecommerce_backend/internals/db"
)

type fakeService struct {
	signUpUser    db.User
	signUpErr     error
	signInUser    db.GetUserByEmailRow
	signInAccess  string
	signInRefresh string
	signInErr     error
	verifyErr     error
	refreshErr    error
}

func (f *fakeService) SignUp(context.Context, SignUpRequest) (db.User, error) {
	return f.signUpUser, f.signUpErr
}

func (f *fakeService) ResendVerification(context.Context, ResendVerificationRequest) error {
	return nil
}

func (f *fakeService) VerifyEmail(context.Context, VerifyEmailRequest) error {
	return f.verifyErr
}

func (f *fakeService) SignIn(context.Context, SignInRequest) (db.GetUserByEmailRow, string, string, error) {
	return f.signInUser, f.signInAccess, f.signInRefresh, f.signInErr
}

func (f *fakeService) Refresh(context.Context, RefreshRequest) (string, string, error) {
	return "", "", f.refreshErr
}

func (f *fakeService) Logout(context.Context, LogoutRequest) error {
	return nil
}

func TestSignUpHandler(t *testing.T) {
	t.Parallel()

	body := `{
		"email": "ada@example.com",
		"name": "Ada",
		"password": "password123",
		"confirm_password": "password123"
	}`

	tests := []struct {
		name       string
		service    *fakeService
		wantStatus int
	}{
		{
			name: "created",
			service: &fakeService{signUpUser: db.User{
				Name:  "Ada",
				Email: "ada@example.com",
			}},
			wantStatus: http.StatusCreated,
		},
		{
			name:       "email taken",
			service:    &fakeService{signUpErr: ErrEmailTaken},
			wantStatus: http.StatusConflict,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequest(http.MethodPost, "/auth/sign-up", strings.NewReader(body))
			rec := httptest.NewRecorder()

			NewHandler(tt.service).SignUp(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d; body = %s", rec.Code, tt.wantStatus, rec.Body.String())
			}
		})
	}
}

func TestSignInHandler(t *testing.T) {
	t.Parallel()

	body := `{"email":"ada@example.com","password":"password123"}`

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		service := &fakeService{
			signInUser: db.GetUserByEmailRow{
				Name:            "Ada",
				Email:           "ada@example.com",
				EmailVerifiedAt: pgtype.Timestamptz{Time: time.Now(), Valid: true},
			},
			signInAccess:  "access-token",
			signInRefresh: "refresh-token",
		}

		req := httptest.NewRequest(http.MethodPost, "/auth/sign-in", strings.NewReader(body))
		rec := httptest.NewRecorder()

		NewHandler(service).SignIn(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200; body = %s", rec.Code, rec.Body.String())
		}
		if !strings.Contains(rec.Body.String(), "access-token") {
			t.Fatal("response does not contain the access token")
		}
	})

	t.Run("invalid credentials", func(t *testing.T) {
		t.Parallel()

		req := httptest.NewRequest(http.MethodPost, "/auth/sign-in", strings.NewReader(body))
		rec := httptest.NewRecorder()

		NewHandler(&fakeService{signInErr: ErrInvalidCredentials}).SignIn(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want 401", rec.Code)
		}
		if strings.Contains(rec.Body.String(), "ada@example.com") {
			t.Fatal("response leaks the attempted email")
		}
	})
}

func TestVerifyEmailHandlerRejectsMissingToken(t *testing.T) {
	t.Parallel()

	req := httptest.NewRequest(http.MethodPost, "/auth/verify-email", nil)
	rec := httptest.NewRecorder()

	NewHandler(&fakeService{}).VerifyEmail(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
}

func TestRefreshHandlerRejectsInvalidToken(t *testing.T) {
	t.Parallel()

	req := httptest.NewRequest(http.MethodPost, "/auth/refresh", strings.NewReader(`{"refresh_token":"bad"}`))
	rec := httptest.NewRecorder()

	NewHandler(&fakeService{refreshErr: ErrInvalidToken}).Refresh(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
}
