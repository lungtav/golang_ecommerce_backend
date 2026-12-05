package request

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type testPayload struct {
	Name string `json:"name" validate:"required,min=2"`
}

func TestDecodeValid(t *testing.T) {
	t.Parallel()

	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"name":"Ada"}`))
	rec := httptest.NewRecorder()

	var payload testPayload
	if !Decode(rec, req, &payload, 1<<10) {
		t.Fatalf("Decode() = false, body = %s", rec.Body.String())
	}
	if payload.Name != "Ada" {
		t.Fatalf("payload.Name = %q, want Ada", payload.Name)
	}
}

func TestDecodeRejectsInvalidJSON(t *testing.T) {
	t.Parallel()

	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"name":`))
	rec := httptest.NewRecorder()

	var payload testPayload
	if Decode(rec, req, &payload, 1<<10) {
		t.Fatal("Decode() accepted malformed JSON")
	}
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestDecodeRejectsValidationFailure(t *testing.T) {
	t.Parallel()

	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"name":"A"}`))
	rec := httptest.NewRecorder()

	var payload testPayload
	if Decode(rec, req, &payload, 1<<10) {
		t.Fatal("Decode() accepted a payload that failed validation")
	}
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestDecodeRejectsOversizedBody(t *testing.T) {
	t.Parallel()

	body := `{"name":"` + strings.Repeat("a", 2048) + `"}`
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
	rec := httptest.NewRecorder()

	var payload testPayload
	if Decode(rec, req, &payload, 1<<10) {
		t.Fatal("Decode() accepted an oversized body")
	}
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusRequestEntityTooLarge)
	}
}
