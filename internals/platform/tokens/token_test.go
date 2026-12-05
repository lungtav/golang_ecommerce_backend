package tokens

import (
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestGenerateToken(t *testing.T) {
	t.Parallel()

	raw, hash, err := GenerateToken()
	if err != nil {
		t.Fatalf("GenerateToken() error = %v", err)
	}
	if raw == "" || hash == "" {
		t.Fatal("GenerateToken() returned an empty value")
	}
	if got := HashToken(raw); got != hash {
		t.Fatalf("HashToken() = %q, want %q", got, hash)
	}

	raw2, _, err := GenerateToken()
	if err != nil {
		t.Fatalf("GenerateToken() second call error = %v", err)
	}
	if raw == raw2 {
		t.Fatal("GenerateToken() returned a duplicate token")
	}
}

func TestHashTokenIsDeterministic(t *testing.T) {
	t.Parallel()

	if HashToken("abc") != HashToken("abc") {
		t.Fatal("HashToken() is not deterministic")
	}
	if HashToken("abc") == HashToken("abd") {
		t.Fatal("HashToken() collided for different input")
	}
}

func TestGenerateAndParseAccessToken(t *testing.T) {
	t.Parallel()

	secret := strings.Repeat("s", 32)

	raw, err := GenerateAccessToken("user-123", secret)
	if err != nil {
		t.Fatalf("GenerateAccessToken() error = %v", err)
	}

	claims, err := ParseAccessToken(raw, secret)
	if err != nil {
		t.Fatalf("ParseAccessToken() error = %v", err)
	}
	if claims.Subject != "user-123" {
		t.Fatalf("subject = %q, want user-123", claims.Subject)
	}
}

func TestParseAccessTokenRejectsWrongSecret(t *testing.T) {
	t.Parallel()

	raw, err := GenerateAccessToken("user-123", strings.Repeat("s", 32))
	if err != nil {
		t.Fatalf("GenerateAccessToken() error = %v", err)
	}

	if _, err := ParseAccessToken(raw, strings.Repeat("x", 32)); err == nil {
		t.Fatal("ParseAccessToken() accepted a token signed with another secret")
	}
}

func TestParseAccessTokenRejectsExpiredToken(t *testing.T) {
	t.Parallel()

	secret := strings.Repeat("s", 32)
	claims := jwt.RegisteredClaims{
		Subject:   "user-123",
		IssuedAt:  jwt.NewNumericDate(time.Now().Add(-2 * time.Hour)),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Hour)),
	}

	raw, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("signing token: %v", err)
	}

	if _, err := ParseAccessToken(raw, secret); err == nil {
		t.Fatal("ParseAccessToken() accepted an expired token")
	}
}

func TestParseAccessTokenRejectsUnexpectedAlgorithm(t *testing.T) {
	t.Parallel()

	secret := strings.Repeat("s", 32)
	claims := jwt.RegisteredClaims{
		Subject:   "user-123",
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
	}

	raw, err := jwt.NewWithClaims(jwt.SigningMethodHS512, claims).SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("signing token: %v", err)
	}

	if _, err := ParseAccessToken(raw, secret); err == nil {
		t.Fatal("ParseAccessToken() accepted a non-HS256 token")
	}
}

func TestParseAccessTokenRejectsMissingSubject(t *testing.T) {
	t.Parallel()

	secret := strings.Repeat("s", 32)
	claims := jwt.RegisteredClaims{
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
	}

	raw, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("signing token: %v", err)
	}

	if _, err := ParseAccessToken(raw, secret); err == nil {
		t.Fatal("ParseAccessToken() accepted a token without a subject")
	}
}
