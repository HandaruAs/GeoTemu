package platform

import (
	"strings"
	"testing"
)

func TestNormalizeEmail(t *testing.T) {
	ok := map[string]string{
		"budi@example.com":      "budi@example.com",
		"  Budi@Example.COM  ":  "budi@example.com",
		"a.b+tag@sub.domain.id": "a.b+tag@sub.domain.id",
	}
	for in, want := range ok {
		if got, valid := NormalizeEmail(in); !valid || got != want {
			t.Errorf("NormalizeEmail(%q) = %q, %v; mau %q, true", in, got, valid, want)
		}
	}

	bad := []string{
		"", "   ", "tanpa-at", "@example.com", "budi@", "budi@localhost",
		"Budi <budi@example.com>", "a@b.c\nBcc: x@y.z",
		strings.Repeat("a", 150) + "@example.com",
	}
	for _, in := range bad {
		if got, valid := NormalizeEmail(in); valid {
			t.Errorf("NormalizeEmail(%q) = %q, true; seharusnya ditolak", in, got)
		}
	}
}
