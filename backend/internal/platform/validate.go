package platform

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Kotak kasar wilayah Indonesia, hanya untuk menolak koordinat yang jelas salah
// (mis. lintang dan bujur tertukar).
const (
	minLat, maxLat = -11.5, 6.5
	minLng, maxLng = 94.5, 141.5
)

var (
	phoneCharsRe = regexp.MustCompile(`^\+?[0-9\s\-().]+$`)
	phoneNormRe  = regexp.MustCompile(`^62[1-9][0-9]{7,12}$`)
)

// HasControl true bila teks memuat karakter kontrol (termasuk baris baru).
func HasControl(s string) bool {
	for _, r := range s {
		if unicode.IsControl(r) {
			return true
		}
	}
	return false
}

// TextProblem memeriksa teks satu baris yang sudah di-trim. Mengembalikan
// pesan masalah, atau "" bila teks valid.
func TextProblem(val string, max int) string {
	switch {
	case val == "":
		return "Wajib diisi."
	case utf8.RuneCountInString(val) > max:
		return fmt.Sprintf("Maksimal %d karakter.", max)
	case HasControl(val):
		return "Mengandung karakter yang tidak diperbolehkan."
	}
	return ""
}

// NormalizePhone mengubah nomor Indonesia ke format internasional tanpa '+'
// (08123456789 / +62 812-3456-789 -> 628123456789), siap dipakai untuk wa.me.
func NormalizePhone(s string) (string, bool) {
	s = strings.TrimSpace(s)
	if !phoneCharsRe.MatchString(s) {
		return "", false
	}
	var b strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	d := b.String()
	if strings.HasPrefix(d, "0") {
		d = "62" + d[1:]
	}
	if !phoneNormRe.MatchString(d) {
		return "", false
	}
	return d, true
}

// LatProblem dan LngProblem mengembalikan pesan bila nilai di luar kotak Indonesia.
func LatProblem(v float64) string {
	if v < minLat || v > maxLat {
		return "Lintang harus berada di wilayah Indonesia."
	}
	return ""
}

func LngProblem(v float64) string {
	if v < minLng || v > maxLng {
		return "Bujur harus berada di wilayah Indonesia."
	}
	return ""
}
