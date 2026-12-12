package magma

import (
	"strings"
	"testing"
)

func TestPlainText(t *testing.T) {
	cases := []struct{ name, in, want string }{
		{"kosong", "", ""},
		{"paragraf", "<p>Satu</p><p>Dua</p>", "Satu\nDua"},
		{"atribut dibuang", `<p style="text-align: justify;" class="MsoNormal">Isi</p>`, "Isi"},
		{"daftar", "<ul><li>A</li><li>B</li></ul>", "- A\n- B"},
		{"entitas", "a &amp; b, 30&deg;C", "a & b, 30°C"},
		{"komentar Word", "<!-- [if !supportLists]--><strong>Kesimpulan</strong>", "Kesimpulan"},
		{"script dibuang", "<script>alert(1)</script>Hai", "Hai"},
		{"style dibuang", "<style>p{color:red}</style>Hai", "Hai"},
		{"br", "Baris 1<br>Baris 2<br/>Baris 3", "Baris 1\nBaris 2\nBaris 3"},
		{"tanda lebih kecil biasa tidak hilang", "amplitudo < 5 mm dan > 2 mm", "amplitudo < 5 mm dan > 2 mm"},
		{"nbsp", "x&nbsp;&nbsp;y", "x y"},
		{"baris kosong berlebih", "<p>A</p><p></p><p></p><p>B</p>", "A\n\nB"},
		{"teks biasa dengan baris baru", "Rekomendasi\n1. Satu\n2. Dua", "Rekomendasi\n1. Satu\n2. Dua"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := PlainText(tc.in); got != tc.want {
				t.Errorf("PlainText(%q) = %q, mau %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestPlainText_TidakAdaTagTersisa(t *testing.T) {
	in := `<p style="x">a</p><img src=x onerror=alert(1)><a href="javascript:alert(1)">klik</a>`
	if got := PlainText(in); strings.Contains(got, "<") || got != "a\nklik" {
		t.Errorf("hasil tidak bersih: %q", got)
	}
}

func TestSafeURL(t *testing.T) {
	if safeURL("https://magma.esdm.go.id/x") == "" {
		t.Error("https harus lolos")
	}
	for _, bad := range []string{"", "javascript:alert(1)", "http://x.id", "data:text/html,hi", "//x.id"} {
		if got := safeURL(bad); got != "" {
			t.Errorf("safeURL(%q) harus kosong, dapat %q", bad, got)
		}
	}
}
