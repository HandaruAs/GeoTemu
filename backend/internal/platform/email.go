package platform

import (
	"net/mail"
	"strings"
)

const maxEmailLen = 150 // sama dengan VARCHAR(150) di tabel users

// NormalizeEmail memangkas spasi, mengubah ke huruf kecil, dan menolak bentuk
// seperti "Nama <a@b.c>" yang lolos di mail.ParseAddress. Mengembalikan
// (email, true) bila valid.
func NormalizeEmail(s string) (string, bool) {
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
