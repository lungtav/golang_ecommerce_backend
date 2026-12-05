package mailtemplate

import (
	"strings"
	"testing"
)

func TestVerifyEmail(t *testing.T) {
	t.Parallel()

	html := VerifyEmail("Ada", "https://shop.example/verify?token=abc")

	if !strings.Contains(html, "Ada") {
		t.Fatal("rendered email does not contain the recipient name")
	}
	if !strings.Contains(html, "https://shop.example/verify?token=abc") {
		t.Fatal("rendered email does not contain the verification URL")
	}
	if !strings.Contains(html, "15 minutes") {
		t.Fatal("rendered email does not contain the expiry text")
	}
}

func TestVerifyEmailEscapesInput(t *testing.T) {
	t.Parallel()

	html := VerifyEmail(`<script>alert(1)</script>`, "https://shop.example/verify")

	if strings.Contains(html, "<script>alert(1)</script>") {
		t.Fatal("rendered email contains unescaped user input")
	}
	if !strings.Contains(html, "&lt;script&gt;") {
		t.Fatal("rendered email does not contain escaped user input")
	}
}
