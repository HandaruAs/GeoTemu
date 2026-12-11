package user

import (
	"fmt"
	"net/mail"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Batas panjang mengikuti ukuran kolom di migrasi.
const (
	maxNameLen    = 100
	maxEmailLen   = 150
	maxPoskoName  = 150
	maxAddressLen = 255
	minPasswordB  = 8
	maxPasswordB  = 72 // batas bcrypt: lebih dari 72 byte akan terpotong/ditolak
)

// Kotak kasar wilayah Indonesia, hanya untuk menolak koordinat yang jelas salah
// (mis. lintang dan bujur tertukar).
const (
	minLat, maxLat = -11.5, 6.5
	minLng, maxLng = 94.5, 141.5
)

var (
	slugRe       = regexp.MustCompile(`^[a-z0-9-]{1,50}$`)
	phoneCharsRe = regexp.MustCompile(`^\+?[0-9\s\-().]+$`)
	phoneNormRe  = regexp.MustCompile(`^62[1-9][0-9]{7,12}$`)
)

// registerData adalah masukan yang sudah dibersihkan dan divalidasi.
type registerData struct {
	name, email, phone, password string
	areaSlug                     string
	poskoName, poskoAddress      string
	poskoPhone                   string
	lat, lng                     float64
}

func hasControl(s string) bool {
	for _, r := range s {
		if unicode.IsControl(r) {
			return true
		}
	}
	return false
}

func checkText(f map[string]string, key, val string, max int) {
	switch {
	case val == "":
		f[key] = "Wajib diisi."
	case utf8.RuneCountInString(val) > max:
		f[key] = fmt.Sprintf("Maksimal %d karakter.", max)
	case hasControl(val):
		f[key] = "Mengandung karakter yang tidak diperbolehkan."
	}
}

// normalizeEmail memangkas spasi, mengubah ke huruf kecil, dan menolak bentuk
// seperti "Nama <a@b.c>" yang lolos di mail.ParseAddress.
func normalizeEmail(s string) (string, bool) {
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "" || len(s) > maxEmailLen {
		return "", false
	}
	addr, err := mail.ParseAddress(s)
	if err != nil || addr.Address != s {
		return "", false
	}
	at := strings.LastIndex(s, "@")
	if at < 1 || !strings.Contains(s[at+1:], ".") {
		return "", false
	}
	return s, true
}

// normalizePhone mengubah nomor Indonesia ke format internasional tanpa '+'
// (08123456789 / +62 812-3456-789 -> 628123456789), siap dipakai untuk wa.me.
func normalizePhone(s string) (string, bool) {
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

func validateRegister(in RegisterCoordinatorInput) (registerData, map[string]string) {
	f := map[string]string{}
	var d registerData

	d.name = strings.TrimSpace(in.Name)
	checkText(f, "name", d.name, maxNameLen)
	if _, bad := f["name"]; !bad && utf8.RuneCountInString(d.name) < 2 {
		f["name"] = "Minimal 2 karakter."
	}

	if e, ok := normalizeEmail(in.Email); ok {
		d.email = e
	} else {
		f["email"] = "Format email tidak valid."
	}

	if p, ok := normalizePhone(in.Phone); ok {
		d.phone = p
	} else {
		f["phone"] = "Nomor telepon tidak valid. Contoh: 081234567890."
	}

	d.password = in.Password
	switch {
	case len(d.password) < minPasswordB:
		f["password"] = fmt.Sprintf("Minimal %d karakter.", minPasswordB)
	case len(d.password) > maxPasswordB:
		f["password"] = fmt.Sprintf("Maksimal %d karakter.", maxPasswordB)
	case d.email != "" && strings.EqualFold(d.password, d.email):
		f["password"] = "Kata sandi tidak boleh sama dengan email."
	}

	d.areaSlug = strings.TrimSpace(in.Area)
	if !slugRe.MatchString(d.areaSlug) {
		f["area"] = "Wilayah tidak valid."
	}

	d.poskoName = strings.TrimSpace(in.Posko.Name)
	checkText(f, "posko.name", d.poskoName, maxPoskoName)
	d.poskoAddress = strings.TrimSpace(in.Posko.Address)
	checkText(f, "posko.address", d.poskoAddress, maxAddressLen)

	// Kontak posko opsional; kalau kosong dipakai nomor koordinator.
	if strings.TrimSpace(in.Posko.Phone) == "" {
		d.poskoPhone = d.phone
	} else if p, ok := normalizePhone(in.Posko.Phone); ok {
		d.poskoPhone = p
	} else {
		f["posko.phone"] = "Nomor telepon posko tidak valid."
	}

	if in.Posko.Lat == nil {
		f["posko.lat"] = "Wajib diisi."
	} else if *in.Posko.Lat < minLat || *in.Posko.Lat > maxLat {
		f["posko.lat"] = "Lintang harus berada di wilayah Indonesia."
	} else {
		d.lat = *in.Posko.Lat
	}
	if in.Posko.Lng == nil {
		f["posko.lng"] = "Wajib diisi."
	} else if *in.Posko.Lng < minLng || *in.Posko.Lng > maxLng {
		f["posko.lng"] = "Bujur harus berada di wilayah Indonesia."
	} else {
		d.lng = *in.Posko.Lng
	}

	return d, f
}
