package magma

import (
	"html"
	"regexp"
	"strings"
)

var (
	reComment = regexp.MustCompile(`(?s)<!--.*?-->`)
	reScript  = regexp.MustCompile(`(?is)<script[^>]*>.*?</script>`)
	reStyle   = regexp.MustCompile(`(?is)<style[^>]*>.*?</style>`)
	reBreak   = regexp.MustCompile(`(?i)<\s*(br\s*/?|/p|/div|/h[1-6]|/tr)\s*>`)
	reLi      = regexp.MustCompile(`(?i)<\s*li(\s[^>]*)?>`)
	// Tag harus diawali huruf (atau "/" lalu huruf) supaya teks biasa seperti
	// "amplitudo < 5 mm" tidak ikut terhapus.
	reTag    = regexp.MustCompile(`</?[a-zA-Z][^>]*>`)
	reSpaces = regexp.MustCompile(`[ \t\x{00a0}]+`)
	reBlank  = regexp.MustCompile(`\n{3,}`)
)

// PlainText mengubah HTML dari MAGMA (mis. <p style="...">, komentar Word)
// menjadi teks biasa dengan baris baru antar paragraf. Isi kalimatnya tidak
// diubah; hanya markup yang dibuang. Hasilnya WAJIB ditampilkan sebagai teks,
// bukan HTML.
func PlainText(s string) string {
	if s == "" {
		return ""
	}
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	s = reComment.ReplaceAllString(s, "")
	s = reScript.ReplaceAllString(s, "")
	s = reStyle.ReplaceAllString(s, "")
	s = reLi.ReplaceAllString(s, "\n- ")
	s = reBreak.ReplaceAllString(s, "\n")
	s = reTag.ReplaceAllString(s, "")
	s = html.UnescapeString(s)
	s = reSpaces.ReplaceAllString(s, " ")

	lines := strings.Split(s, "\n")
	for i, l := range lines {
		lines[i] = strings.TrimSpace(l)
	}
	s = strings.Join(lines, "\n")
	s = reBlank.ReplaceAllString(s, "\n\n")
	return strings.TrimSpace(s)
}

// safeURL hanya meloloskan tautan https, supaya skema berbahaya
// (javascript:, data:) dari pihak luar tidak pernah sampai ke frontend.
func safeURL(s string) string {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(strings.ToLower(s), "https://") {
		return s
	}
	return ""
}
