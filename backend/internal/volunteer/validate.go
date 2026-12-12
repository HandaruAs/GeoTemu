package volunteer

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"geotemu/backend/internal/platform"
)

// Batas panjang mengikuti ukuran kolom di migrasi.
const (
	maxNameLen   = 100
	minPasswordB = 8
	maxPasswordB = 72 // batas bcrypt
)

// join_token dibuat dari RandomHex(24) = 48 karakter heksadesimal huruf kecil.
// Rentang dibuat longgar; token yang bentuknya salah langsung ditolak tanpa
// menyentuh database.
var joinTokenRe = regexp.MustCompile(`^[0-9a-f]{16,64}$`)

type registerData struct {
	joinToken, name, email, phone, password, skill string
}

func isSkill(s string) bool {
	for _, v := range Skills {
		if s == v {
			return true
		}
	}
	return false
}

// validateRegister membersihkan dan memvalidasi masukan pendaftaran. Bentuk
// join_token yang salah tidak dilaporkan sebagai error kolom, tetapi sebagai
// ErrInvalidJoinToken oleh service.
func validateRegister(in RegisterInput) (registerData, map[string]string) {
	f := map[string]string{}
	var d registerData

	d.joinToken = strings.TrimSpace(in.JoinToken)

	d.name = strings.TrimSpace(in.Name)
	if m := platform.TextProblem(d.name, maxNameLen); m != "" {
		f["name"] = m
	} else if utf8.RuneCountInString(d.name) < 2 {
		f["name"] = "Minimal 2 karakter."
	}

	if e, ok := platform.NormalizeEmail(in.Email); ok {
		d.email = e
	} else {
		f["email"] = "Format email tidak valid."
	}

	if p, ok := platform.NormalizePhone(in.Phone); ok {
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

	d.skill = strings.TrimSpace(in.Skill)
	if !isSkill(d.skill) {
		f["skill"] = "Pilih salah satu: " + strings.Join(Skills, ", ") + "."
	}

	return d, f
}

// validateRole memeriksa peran yang ditetapkan koordinator saat menyetujui.
// Kosong berarti "pakai keahlian yang dipilih relawan".
func validateRole(role string) (string, map[string]string) {
	role = strings.TrimSpace(role)
	if role != "" && !isSkill(role) {
		return "", map[string]string{"assigned_role": "Pilih salah satu: " + strings.Join(Skills, ", ") + "."}
	}
	return role, nil
}
