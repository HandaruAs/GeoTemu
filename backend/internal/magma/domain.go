// Package magma membaca data resmi dari API MAGMA (PVMBG) lewat backend,
// menyimpannya di cache, dan menyajikannya apa adanya ke frontend.
//
// Prinsip yang dijaga di seluruh paket ini (Ketentuan Teknis pasal 8):
//   - Status dan tingkat aktivitas diteruskan persis seperti dari MAGMA,
//     tanpa ditafsirkan ulang atau diprakirakan.
//   - Setiap respons membawa sumber, waktu pengambilan, penanda kedaluwarsa
//     (stale), dan keterangan bahwa aplikasi ini bukan kanal peringatan resmi.
//   - Teks HTML dari MAGMA diubah menjadi teks biasa sebelum keluar, jadi
//     frontend tidak pernah menerima markup dari pihak luar.
//   - Semua permintaan ke MAGMA hanya dari backend. Token dibaca dari
//     file/env di sisi server dan tidak pernah dikirim ke klien.
package magma

const (
	// SourceLabel wajib tampil di setiap informasi kebencanaan.
	SourceLabel = "MAGMA Indonesia, PVMBG"
	// Disclaimer wajib tampil di setiap informasi kebencanaan.
	Disclaimer = "Aplikasi ini bukan kanal peringatan resmi PVMBG. Rujuk MAGMA Indonesia (magma.esdm.go.id) untuk informasi dan peringatan resmi."
)
