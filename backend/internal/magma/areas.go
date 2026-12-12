package magma

import (
	"context"
	"log"

	"gorm.io/gorm"
)

// LoadAreas membaca pemetaan area -> gunung dari tabel areas
// (kolom volcano_code dan volcano_name, migrasi 000010). Area tanpa
// volcano_code diabaikan. Dibaca sekali saat server mulai; area baru
// butuh restart. Bila kolom belum ada atau hasilnya kosong, dipakai
// DefaultAreas supaya server tetap jalan.
func LoadAreas(ctx context.Context, db *gorm.DB) []Area {
	var rows []struct {
		Slug        string
		VolcanoCode string
		VolcanoName string
	}
	err := db.WithContext(ctx).Raw(
		`SELECT slug, volcano_code, volcano_name
		   FROM areas
		  WHERE volcano_code IS NOT NULL AND volcano_code <> ''
		  ORDER BY slug`).Scan(&rows).Error
	if err != nil {
		log.Printf("magma: gagal membaca areas.volcano_code (%v); memakai pemetaan bawaan", err)
		return DefaultAreas()
	}
	if len(rows) == 0 {
		log.Printf("magma: tidak ada area dengan volcano_code; memakai pemetaan bawaan")
		return DefaultAreas()
	}
	out := make([]Area, 0, len(rows))
	for _, r := range rows {
		out = append(out, Area{Slug: r.Slug, Code: r.VolcanoCode, Name: r.VolcanoName})
	}
	return out
}
