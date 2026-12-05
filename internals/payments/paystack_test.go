package payments

import (
	"context"
	"crypto/hmac"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestInitialize(t *testing.T) {
	t.Parallel()

	var gotAuth string
	var gotPayload InitializeRequest

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")

		if err := json.NewDecoder(r.Body).Decode(&gotPayload); err != nil {
			t.Errorf("decoding request: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{
			"status": true,
			"message": "Authorization URL created",
			"data": {
				"authorization_url": "https://checkout.paystack.com/abc",
				"access_code": "abc",
				"reference": "ref-1"
			}
		}`)
	}))
	defer server.Close()

	client := &PaystackClient{
		baseURL:            server.URL,
		PaystackSercretKey: "secret-key",
		http:               server.Client(),
	}

	url, err := client.Initialize(context.Background(), 150000, "ada@example.com", "ref-1")
	if err != nil {
		t.Fatalf("Initialize() error = %v", err)
	}

	if url != "https://checkout.paystack.com/abc" {
		t.Fatalf("authorization url = %q", url)
	}
	if gotAuth != "Bearer secret-key" {
		t.Fatalf("Authorization = %q, want Bearer secret-key", gotAuth)
	}
	if gotPayload.Amount != 150000 || gotPayload.Email != "ada@example.com" ||
		gotPayload.Currency != "NGN" || gotPayload.Reference != "ref-1" {
		t.Fatalf("unexpected payload: %+v", gotPayload)
	}
}

func TestInitializeProviderError(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnprocessableEntity)
		_, _ = io.WriteString(w, `{"status":false,"message":"invalid key","data":{}}`)
	}))
	defer server.Close()

	client := &PaystackClient{
		baseURL:            server.URL,
		PaystackSercretKey: "secret-key",
		http:               server.Client(),
	}

	if _, err := client.Initialize(context.Background(), 100, "ada@example.com", "ref-1"); err == nil {
		t.Fatal("Initialize() accepted an unsuccessful provider response")
	}
}

func TestVerifySignature(t *testing.T) {
	t.Parallel()

	secret := "webhook-secret"
	body := []byte(`{"event":"charge.success"}`)

	mac := hmac.New(sha512.New, []byte(secret))
	mac.Write(body)
	signature := hex.EncodeToString(mac.Sum(nil))

	if !VerifySignature(secret, body, signature) {
		t.Fatal("VerifySignature() rejected a valid signature")
	}
	if VerifySignature(secret, body, strings.Repeat("0", len(signature))) {
		t.Fatal("VerifySignature() accepted an invalid signature")
	}
	if VerifySignature("other-secret", body, signature) {
		t.Fatal("VerifySignature() accepted a signature from another secret")
	}
}
