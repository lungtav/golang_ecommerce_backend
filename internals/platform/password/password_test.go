package password

import "testing"

func TestHashAndCompare(t *testing.T) {
	t.Parallel()

	hash, err := Hash("correct horse battery staple")
	if err != nil {
		t.Fatalf("Hash() error = %v", err)
	}
	if hash == "correct horse battery staple" {
		t.Fatal("Hash() returned the plaintext password")
	}
	if !Compare("correct horse battery staple", hash) {
		t.Fatal("Compare() rejected the correct password")
	}
	if Compare("wrong password", hash) {
		t.Fatal("Compare() accepted the wrong password")
	}
}

func TestHashUsesUniqueSalt(t *testing.T) {
	t.Parallel()

	first, err := Hash("same-password")
	if err != nil {
		t.Fatalf("Hash() error = %v", err)
	}
	second, err := Hash("same-password")
	if err != nil {
		t.Fatalf("Hash() error = %v", err)
	}
	if first == second {
		t.Fatal("Hash() produced identical hashes; expected a unique salt per call")
	}
}
