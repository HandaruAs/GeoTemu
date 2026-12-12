package magma

import (
	"encoding/json"
	"strings"
	"time"
)

// ---------- bentuk mentah dari MAGMA ----------
//
// Decoder sengaja toleran: field yang tidak dikenal diabaikan, dan beberapa
// field yang bentuknya bisa berbeda antar-endpoint (teks atau objek, string
// atau angka) memakai tipe fleksibel di bawah, supaya satu perubahan kecil di
// MAGMA tidak mengosongkan seluruh dataset.

type flexString string

func (f *flexString) UnmarshalJSON(b []byte) error {
	var s string
	if json.Unmarshal(b, &s) == nil {
		*f = flexString(s)
		return nil
	}
	*f = flexString(strings.TrimSpace(string(b)))
	return nil
}

type flexList []string

func (l *flexList) UnmarshalJSON(b []byte) error {
	var arr []string
	if json.Unmarshal(b, &arr) == nil {
		*l = arr
		return nil
	}
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	if s != "" {
		*l = flexList{s}
	}
	return nil
}

type flexDesc struct{ Visual, Instrumental string }

func (d *flexDesc) UnmarshalJSON(b []byte) error {
	var s string
	if json.Unmarshal(b, &s) == nil {
		d.Visual = s
		return nil
	}
	var o struct {
		Visual       flexString `json:"visual"`
		Instrumental flexString `json:"instrumental"`
	}
	if err := json.Unmarshal(b, &o); err != nil {
		return err
	}
	d.Visual, d.Instrumental = string(o.Visual), string(o.Instrumental)
	return nil
}

// volcanoRef menerima "Agung" (string) maupun {"name":"Agung","date":"..."}.
type volcanoRef struct{ Name, Date string }

func (v *volcanoRef) UnmarshalJSON(b []byte) error {
	var s string
	if json.Unmarshal(b, &s) == nil {
		v.Name = s
		return nil
	}
	var o struct {
		Name string `json:"name"`
		Date string `json:"date"`
	}
	if err := json.Unmarshal(b, &o); err != nil {
		return err
	}
	v.Name, v.Date = o.Name, o.Date
	return nil
}

type rawLevels struct {
	Latest []struct {
		Level  int          `json:"level"`
		Status string       `json:"status"`
		Jumlah int          `json:"jumlah"`
		Daftar []volcanoRef `json:"daftar_gunungapi"`
	} `json:"latest"`
}

type rawShare struct {
	URL string `json:"url"`
}

type rawEruption struct {
	ID             string   `json:"id"`
	Code           string   `json:"code_ga"`
	Name           string   `json:"nama_gunung_api"`
	Lat            float64  `json:"latitude"`
	Lng            float64  `json:"longitude"`
	LocalDatetime  string   `json:"local_datetime"`
	TimeZone       string   `json:"time_zone"`
	ISODatetime    string   `json:"iso_datetime"`
	Level          string   `json:"tingkat_aktivitas"`
	Recommendation string   `json:"rekomendasi"`
	Description    flexDesc `json:"deskripsi"`
	Share          rawShare `json:"share"`
}

type rawQuake struct {
	ID             string   `json:"id"`
	Title          string   `json:"judul"`
	Description    string   `json:"deskripsi"`
	Recommendation string   `json:"rekomendasi"`
	LocalDatetime  string   `json:"local_datetime"`
	TimeZone       string   `json:"time_zone"`
	Magnitude      float64  `json:"magnitude"`
	Depth          float64  `json:"kedalaman"`
	Lat            float64  `json:"latitude"`
	Lng            float64  `json:"longitude"`
	Location       string   `json:"lokasi"`
	Nearest        string   `json:"kota_terdekat"`
	Tsunami        bool     `json:"berpotensi_tsunami"`
	Share          rawShare `json:"share"`
}

type rawGround struct {
	Laporan struct {
		ID            string `json:"id"`
		Title         string `json:"judul"`
		LocalDatetime string `json:"local_datetime"`
		TimeZone      string `json:"time_zone"`
		ISODatetime   string `json:"iso_datetime"`
		UpdatedAt     string `json:"updated_at"`
		Description   string `json:"deskripsi"`
	} `json:"laporan"`
	Recommendations flexList `json:"rekomendasi"`
	Share           rawShare `json:"share"`
}

// ---------- bentuk yang dikirim ke frontend ----------

type VolcanoLevelDTO struct {
	Name  string `json:"name"`
	Since string `json:"since"` // tanggal berlaku level, dari MAGMA
}

type LevelGroupDTO struct {
	Level     int               `json:"level"`
	Status    string            `json:"status"` // persis dari MAGMA, mis. "Level III (Siaga)"
	Count     int               `json:"count"`
	Volcanoes []VolcanoLevelDTO `json:"volcanoes"`
}

type AreaLevelDTO struct {
	Volcano string `json:"volcano"`
	Level   int    `json:"level"`
	Status  string `json:"status"`
	Since   string `json:"since"`
}

type EruptionDTO struct {
	ID                      string  `json:"id"`
	VolcanoCode             string  `json:"volcano_code"`
	VolcanoName             string  `json:"volcano_name"`
	ActivityLevel           string  `json:"activity_level"` // persis dari MAGMA
	OccurredAt              string  `json:"occurred_at"`    // waktu setempat, lihat time_zone
	TimeZone                string  `json:"time_zone"`
	OccurredAtUTC           string  `json:"occurred_at_utc"`
	Latitude                float64 `json:"latitude"`
	Longitude               float64 `json:"longitude"`
	DescriptionVisual       string  `json:"description_visual"`
	DescriptionInstrumental string  `json:"description_instrumental"`
	Recommendation          string  `json:"recommendation"`
	SourceURL               string  `json:"source_url"`
}

type QuakeDTO struct {
	ID               string  `json:"id"`
	Title            string  `json:"title"`
	OccurredAt       string  `json:"occurred_at"`
	TimeZone         string  `json:"time_zone"`
	Magnitude        float64 `json:"magnitude"`
	DepthKm          float64 `json:"depth_km"`
	Latitude         float64 `json:"latitude"`
	Longitude        float64 `json:"longitude"`
	Location         string  `json:"location"`
	NearestPlace     string  `json:"nearest_place"`
	TsunamiPotential bool    `json:"tsunami_potential"` // persis dari MAGMA
	Description      string  `json:"description"`
	Recommendation   string  `json:"recommendation"`
	SourceURL        string  `json:"source_url"`
}

type GroundDTO struct {
	ID              string   `json:"id"`
	Title           string   `json:"title"`
	OccurredAt      string   `json:"occurred_at"`
	TimeZone        string   `json:"time_zone"`
	OccurredAtUTC   string   `json:"occurred_at_utc"`
	UpdatedNote     string   `json:"updated_note"`
	Description     string   `json:"description"`
	Recommendations []string `json:"recommendations"`
	SourceURL       string   `json:"source_url"`
}

// ---------- pemetaan ----------

// normalizeISO mengubah waktu ber-offset (mis. "2026-11-25T12:21:00+07:00",
// yang dikirim MAGMA untuk gerakan tanah) menjadi UTC ("...Z") pada saat
// yang sama, supaya field occurred_at_utc benar-benar UTC untuk semua jenis
// data. Bila bukan RFC 3339, nilai dikembalikan apa adanya.
func normalizeISO(s string) string {
	s = strings.TrimSpace(s)
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return s
	}
	return t.UTC().Format(time.RFC3339)
}

// newer: apakah waktu a lebih baru dari b. Dibandingkan sebagai waktu (bukan
// teks) karena offset yang berbeda membuat urutan teks menyesatkan.
func newer(a, b string) bool {
	ta, errA := time.Parse(time.RFC3339, strings.TrimSpace(a))
	tb, errB := time.Parse(time.RFC3339, strings.TrimSpace(b))
	if errA == nil && errB == nil {
		return ta.After(tb)
	}
	return a > b
}

func toLevels(r rawLevels) []LevelGroupDTO {
	out := make([]LevelGroupDTO, 0, len(r.Latest))
	for _, g := range r.Latest {
		vs := make([]VolcanoLevelDTO, 0, len(g.Daftar))
		for _, v := range g.Daftar {
			vs = append(vs, VolcanoLevelDTO{Name: v.Name, Since: v.Date})
		}
		out = append(out, LevelGroupDTO{Level: g.Level, Status: g.Status, Count: g.Jumlah, Volcanoes: vs})
	}
	return out
}

func findLevel(groups []LevelGroupDTO, volcano string) *AreaLevelDTO {
	want := strings.TrimSpace(volcano)
	for _, g := range groups {
		for _, v := range g.Volcanoes {
			if strings.EqualFold(strings.TrimSpace(v.Name), want) {
				return &AreaLevelDTO{Volcano: v.Name, Level: g.Level, Status: g.Status, Since: v.Since}
			}
		}
	}
	return nil
}

func toEruption(r rawEruption) *EruptionDTO {
	return &EruptionDTO{
		ID:                      r.ID,
		VolcanoCode:             r.Code,
		VolcanoName:             r.Name,
		ActivityLevel:           strings.TrimSpace(r.Level),
		OccurredAt:              r.LocalDatetime,
		TimeZone:                r.TimeZone,
		OccurredAtUTC:           normalizeISO(r.ISODatetime),
		Latitude:                r.Lat,
		Longitude:               r.Lng,
		DescriptionVisual:       PlainText(r.Description.Visual),
		DescriptionInstrumental: PlainText(r.Description.Instrumental),
		Recommendation:          PlainText(r.Recommendation),
		SourceURL:               safeURL(r.Share.URL),
	}
}

func toQuake(r rawQuake) *QuakeDTO {
	return &QuakeDTO{
		ID:               r.ID,
		Title:            strings.TrimSpace(r.Title),
		OccurredAt:       r.LocalDatetime,
		TimeZone:         r.TimeZone,
		Magnitude:        r.Magnitude,
		DepthKm:          r.Depth,
		Latitude:         r.Lat,
		Longitude:        r.Lng,
		Location:         strings.TrimSpace(r.Location),
		NearestPlace:     strings.TrimSpace(r.Nearest),
		TsunamiPotential: r.Tsunami,
		Description:      PlainText(r.Description),
		Recommendation:   PlainText(r.Recommendation),
		SourceURL:        safeURL(r.Share.URL),
	}
}

func toGround(r rawGround) *GroundDTO {
	recs := make([]string, 0, len(r.Recommendations))
	for _, h := range r.Recommendations {
		if t := PlainText(h); t != "" {
			recs = append(recs, t)
		}
	}
	l := r.Laporan
	return &GroundDTO{
		ID:              l.ID,
		Title:           strings.TrimSpace(l.Title),
		OccurredAt:      l.LocalDatetime,
		TimeZone:        l.TimeZone,
		OccurredAtUTC:   normalizeISO(l.ISODatetime),
		UpdatedNote:     strings.TrimSpace(l.UpdatedAt),
		Description:     PlainText(l.Description),
		Recommendations: recs,
		SourceURL:       safeURL(r.Share.URL),
	}
}
