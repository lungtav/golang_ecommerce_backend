package sku

import (
	"strings"
	"testing"
)

func TestGenerate(t *testing.T) {
	t.Parallel()

	first, err := Generate()
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}

	if !strings.HasPrefix(first, "SKU-") {
		t.Fatalf("Generate() = %q, want SKU- prefix", first)
	}
	if len(first) != len("SKU-")+12 {
		t.Fatalf("Generate() = %q, want 12 hex characters after the prefix", first)
	}
	if first != strings.ToUpper(first) {
		t.Fatalf("Generate() = %q, want uppercase output", first)
	}

	second, err := Generate()
	if err != nil {
		t.Fatalf("Generate() second call error = %v", err)
	}
	if first == second {
		t.Fatal("Generate() returned a duplicate SKU")
	}
}
