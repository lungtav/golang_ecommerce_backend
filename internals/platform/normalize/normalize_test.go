package normalize

import "testing"

func TestEmail(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"lowercases", "Ada@Example.COM", "ada@example.com"},
		{"trims space", "  ada@example.com \t", "ada@example.com"},
		{"already normalized", "ada@example.com", "ada@example.com"},
		{"empty", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := Email(tt.input); got != tt.want {
				t.Fatalf("Email(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}
