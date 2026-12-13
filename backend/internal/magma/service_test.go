package magma

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"
)

// ---------- fixture (dipangkas dari contoh di koleksi Postman resmi) ----------

const (
	pathLevels   = "/v2/volcano/list/status-date"
	pathEruption = "/v2/volcano/ven/latest"
	pathQuake    = "/v2/earthquake-tsunami/latest"
	pathGround   = "/v2/ground-movement/latest"
	pathVenRAU   = "/v2/volcano/ven/filter?code=RAU"
	pathVenSMR   = "/v2/volcano/ven/filter?code=SMR"
)

const levelsJSON = `{"url":"https://vsi.esdm.go.id","latest":[
 {"level":1,"status":"Level I (Normal)","jumlah":2,"daftar_gunungapi":[{"name":"Agung","date":"2026-07-14"},{"name":"Raung","date":"2026-07-14"}]},
 {"level":2,"status":"Level II (Waspada)","jumlah":0,"daftar_gunungapi":[]},
 {"level":3,"status":"Level III (Siaga)","jumlah":1,"daftar_gunungapi":[{"name":"Semeru","date":"2026-07-15"}]},
 {"level":4,"status":"Level IV (Awas)","jumlah":0,"daftar_gunungapi":[]}]}`

const eruptionJSON = `{"success":true,"data":{"id":"ven-smr-1","code_ga":"SMR","nama_gunung_api":"Semeru",
 "latitude":-8.108,"longitude":112.922,"elevation":3676.0,
 "local_datetime":"2026-12-05 12:39:00","time_zone":"WIB","iso_datetime":"2026-12-05T05:39:00Z",
 "tingkat_aktivitas":"Level III (Siaga)",
 "rekomendasi":"Rekomendasi\n1. Tidak melakukan aktivitas apapun di sektor tenggara.",
 "deskripsi":{"visual":"<p>Telah terjadi <b>erupsi</b> G. Semeru.</p>","instrumental":"Erupsi terekam di seismograf."},
 "share":{"url":"https://magma.esdm.go.id/volcano/eruption-notice/ven-smr-1"}}}`

const venRAUJSON = `{"data":[
 {"id":"ven-rau-lama","code_ga":"RAU","nama_gunung_api":"Raung","iso_datetime":"2025-01-01T00:00:00Z","tingkat_aktivitas":"Level II (Waspada)","rekomendasi":"lama","deskripsi":"teks lama"},
 {"id":"ven-rau-baru","code_ga":"RAU","nama_gunung_api":"Raung","iso_datetime":"2026-11-30T03:00:00Z","local_datetime":"2026-11-30 10:00:00","time_zone":"WIB","tingkat_aktivitas":"Level II (Waspada)","rekomendasi":"<p>baru</p>","deskripsi":"deskripsi berupa teks"},
 {"id":"ven-rau-tengah","code_ga":"RAU","nama_gunung_api":"Raung","iso_datetime":"2026-06-01T00:00:00Z","tingkat_aktivitas":"Level I (Normal)","rekomendasi":"tengah"}
],"links":{"next":null},"meta":{"total":3}}`

const venSMRJSON = `{"data":[],"links":{},"meta":{"total":0}}`

const quakeJSON = `{"success":true,"data":{"id":"eq-1","judul":"Gempa Bumi Tektonik M 5,5","deskripsi":"<p style=\"text-align: justify;\">Gempa bumi terjadi pada hari Senin &amp; berpusat di laut.</p>",
 "rekomendasi":"<p>1. Masyarakat tetap tenang.</p><p>2. Hindari bangunan retak.</p>",
 "local_datetime":"2026-12-07 08:00:00","time_zone":"WIB","magnitude":5.5,"kedalaman":130.0,"latitude":-8.5,"longitude":112.1,
 "lokasi":"Laut selatan Jawa","kota_terdekat":"Lumajang","berpotensi_tsunami":false,"intensitas":null,
 "share":{"url":"https://magma.esdm.go.id/earthquake/eq-1"}}}`

const groundJSON = `{"success":true,"data":{"laporan":{"id":"gm-1","judul":"Gerakan Tanah di Kab. X","local_datetime":"2026-12-06 10:00:00","iso_datetime":"2026-12-06T03:00:00Z","updated_at":"Diperbarui pada 6 Desember 2026","deskripsi":"<p>Longsor <i>bahan rombakan</i>.</p>"},
 "rekomendasi":["<p>Warga menjauhi tebing.</p>","<p>Waspada hujan lebat.</p>"],
 "share":{"url":"javascript:alert(1)"}}}`

// ---------- fake ----------

type fakeClient struct {
	mu    sync.Mutex
	resp  map[string]string
	err   map[string]error
	calls map[string]int
	auth  map[string]bool
}

func newFakeClient() *fakeClient {
	return &fakeClient{
		resp: map[string]string{
			pathLevels: levelsJSON, pathEruption: eruptionJSON, pathQuake: quakeJSON, pathGround: groundJSON,
			"/v2/volcano/list": `[{"ga_code":"SMR","ga_nama_gapi":"Semeru","ga_lat_gapi":-8.108,"ga_lon_gapi":112.92}]`,
			pathVenRAU: venRAUJSON, pathVenSMR: venSMRJSON,
		},
		err:   map[string]error{},
		calls: map[string]int{},
		auth:  map[string]bool{},
	}
}

func (f *fakeClient) Get(_ context.Context, path string, q url.Values, auth bool, out any) error {
	key := path
	if len(q) > 0 {
		key += "?" + q.Encode()
	}
	f.mu.Lock()
	f.calls[key]++
	f.auth[key] = auth
	err := f.err[key]
	body, ok := f.resp[key]
	f.mu.Unlock()
	if err != nil {
		return err
	}
	if !ok {
		return ErrNotFound
	}
	return json.Unmarshal([]byte(body), out)
}

type fakeClock struct{ t time.Time }

func (c *fakeClock) Now() time.Time          { return c.t }
func (c *fakeClock) Advance(d time.Duration) { c.t = c.t.Add(d) }

func newTestService(t *testing.T) (*Service, *fakeClient, *fakeClock) {
	t.Helper()
	fc := newFakeClient()
	clock := &fakeClock{t: time.Date(2026, 12, 12, 9, 0, 0, 0, time.UTC)}
	svc := NewService(fc, DefaultAreas(), Options{
		Interval: 2 * time.Minute, StaleAfter: 15 * time.Minute, Now: clock.Now,
	})
	return svc, fc, clock
}

// ---------- tes ----------

func TestRefresh_MengisiSemuaDataset(t *testing.T) {
	svc, fc, _ := newTestService(t)
	svc.Refresh(context.Background())

	lv, ok := svc.Levels()
	if !ok || len(lv.Data) != 4 || lv.Data[2].Status != "Level III (Siaga)" {
		t.Fatalf("levels salah: %+v ok=%v", lv, ok)
	}

	er, ok := svc.LatestEruption()
	if !ok {
		t.Fatal("letusan terkini harus ada")
	}
	e := er.Data
	if e.ActivityLevel != "Level III (Siaga)" || e.VolcanoName != "Semeru" || e.TimeZone != "WIB" {
		t.Errorf("letusan salah: %+v", e)
	}
	if !strings.Contains(e.Recommendation, "sektor tenggara") || strings.Contains(e.DescriptionVisual, "<") {
		t.Errorf("rekomendasi/deskripsi salah: %q / %q", e.Recommendation, e.DescriptionVisual)
	}
	if e.DescriptionVisual != "Telah terjadi erupsi G. Semeru." {
		t.Errorf("deskripsi visual harus teks biasa: %q", e.DescriptionVisual)
	}
	if e.SourceURL != "https://magma.esdm.go.id/volcano/eruption-notice/ven-smr-1" {
		t.Errorf("source_url: %q", e.SourceURL)
	}

	q, _ := svc.LatestQuake()
	if strings.Contains(q.Data.Description, "<") || !strings.Contains(q.Data.Description, "Senin & berpusat") {
		t.Errorf("deskripsi gempa harus teks biasa dan entitas terdekode: %q", q.Data.Description)
	}
	if q.Data.Recommendation != "1. Masyarakat tetap tenang.\n2. Hindari bangunan retak." {
		t.Errorf("rekomendasi gempa: %q", q.Data.Recommendation)
	}
	if q.Data.Magnitude != 5.5 || q.Data.TsunamiPotential {
		t.Errorf("gempa salah: %+v", q.Data)
	}

	g, _ := svc.LatestGround()
	if len(g.Data.Recommendations) != 2 || g.Data.Recommendations[0] != "Warga menjauhi tebing." {
		t.Errorf("rekomendasi gerakan tanah: %+v", g.Data.Recommendations)
	}
	if g.Data.SourceURL != "" {
		t.Errorf("tautan berbahaya harus dibuang: %q", g.Data.SourceURL)
	}

	// semua panggilan yang butuh token memang membawa token
	for key, used := range fc.auth {
		if !used {
			t.Errorf("%s dipanggil tanpa token", key)
		}
	}
}

func TestArea_StatusDanLetusanTerbaru(t *testing.T) {
	svc, _, _ := newTestService(t)

	if _, known := svc.Area("tidak-ada"); known {
		t.Error("slug tak dikenal harus (nil,false)")
	}
	st, known := svc.Area("raung")
	if !known || st.Level != nil || st.Eruption != nil {
		t.Fatalf("sebelum refresh dataset harus kosong: %+v", st)
	}

	svc.Refresh(context.Background())

	st, _ = svc.Area("raung")
	if st.Level == nil || st.Level.Data.Status != "Level I (Normal)" || st.Level.Data.Since != "2026-07-14" {
		t.Errorf("level Raung salah: %+v", st.Level)
	}
	if st.Eruption == nil || st.Eruption.Data == nil || st.Eruption.Data.ID != "ven-rau-baru" {
		t.Errorf("harus memilih letusan terbaru menurut waktu UTC: %+v", st.Eruption)
	}
	if st.Eruption.Data.Recommendation != "baru" || st.Eruption.Data.DescriptionVisual != "deskripsi berupa teks" {
		t.Errorf("rekomendasi/deskripsi (bentuk teks) salah: %+v", st.Eruption.Data)
	}

	sem, _ := svc.Area("semeru")
	if sem.Level == nil || sem.Level.Data.Level != 3 {
		t.Errorf("level Semeru salah: %+v", sem.Level)
	}
	// MAGMA tidak mencantumkan kejadian letusan: item null, tetapi tetap ada waktu ambil
	if sem.Eruption == nil || sem.Eruption.Data != nil {
		t.Errorf("tanpa kejadian: Eruption harus ada dengan Data nil: %+v", sem.Eruption)
	}
}

func TestArea_GunungTidakAdaDiDaftarLevel(t *testing.T) {
	svc, fc, _ := newTestService(t)
	fc.resp[pathLevels] = `{"latest":[{"level":1,"status":"Level I (Normal)","jumlah":1,"daftar_gunungapi":[{"name":"Agung","date":"2026-07-14"}]}]}`
	svc.Refresh(context.Background())
	st, _ := svc.Area("raung")
	if st.Level == nil || st.Level.Data != nil {
		t.Errorf("gunung tak ada di daftar: Level harus ada dengan Data nil, dapat %+v", st.Level)
	}
}

func TestRefresh_KegagalanMempertahankanDataLama(t *testing.T) {
	svc, fc, clock := newTestService(t)
	svc.Refresh(context.Background())
	first, _ := svc.LatestEruption()

	clock.Advance(5 * time.Minute)
	fc.err[pathEruption] = errors.New("MAGMA mati")
	svc.Refresh(context.Background())

	er, ok := svc.LatestEruption()
	if !ok || er.Data.ID != "ven-smr-1" || !er.FetchedAt.Equal(first.FetchedAt) {
		t.Errorf("data lama harus dipertahankan dengan waktu ambil lama: %+v", er)
	}
	lv, _ := svc.Levels()
	if !lv.FetchedAt.After(er.FetchedAt) {
		t.Error("dataset lain yang berhasil harus ikut diperbarui")
	}
}

func TestStale(t *testing.T) {
	svc, _, clock := newTestService(t)
	svc.Refresh(context.Background())

	clock.Advance(14 * time.Minute)
	if er, _ := svc.LatestEruption(); er.Stale {
		t.Error("14 menit belum boleh stale")
	}
	clock.Advance(2 * time.Minute)
	er, _ := svc.LatestEruption()
	if !er.Stale {
		t.Error("16 menit harus stale")
	}
	if st, _ := svc.Area("raung"); !st.Level.Stale || !st.Eruption.Stale {
		t.Error("data area juga harus ditandai stale")
	}
}

func TestRefresh_BerhentiBilaTokenBermasalah(t *testing.T) {
	for _, e := range []error{ErrNoToken, ErrUnauthorized, ErrRateLimited} {
		svc, fc, _ := newTestService(t)
		fc.err[pathLevels] = e
		svc.Refresh(context.Background())
		if fc.calls[pathEruption] != 0 || fc.calls[pathVenRAU] != 0 {
			t.Errorf("%v: putaran harus berhenti, MAGMA tidak boleh ditekan lagi", e)
		}
		if _, ok := svc.Levels(); ok {
			t.Errorf("%v: tidak boleh ada data", e)
		}
	}
}

func TestRefresh_ResponsKosongTidakMenimpaDataLama(t *testing.T) {
	svc, fc, clock := newTestService(t)
	svc.Refresh(context.Background())

	clock.Advance(time.Minute)
	fc.resp[pathLevels] = `{"latest":[]}`
	fc.resp[pathEruption] = `{"success":true,"data":{}}`
	svc.Refresh(context.Background())

	if lv, _ := svc.Levels(); len(lv.Data) != 4 {
		t.Errorf("level lama harus bertahan: %+v", lv.Data)
	}
	if er, _ := svc.LatestEruption(); er.Data.ID != "ven-smr-1" {
		t.Errorf("letusan lama harus bertahan: %+v", er.Data)
	}
}

func TestRefresh_KegagalanBiasaTidakMenghentikanDatasetLain(t *testing.T) {
	svc, fc, _ := newTestService(t)
	fc.err[pathLevels] = errors.New("boom")
	svc.Refresh(context.Background())
	if _, ok := svc.LatestQuake(); !ok {
		t.Error("gempa harus tetap terisi walau level gagal")
	}
}

func TestRefresh_TidakMemanggilEndpointDiLuarDaftar(t *testing.T) {
	svc, fc, _ := newTestService(t)
	svc.Refresh(context.Background())
	allowed := map[string]bool{pathLevels: true, pathEruption: true, pathQuake: true, pathGround: true, pathVenRAU: true, pathVenSMR: true, "/v2/volcano/list": true}
	for key := range fc.calls {
		if !allowed[key] {
			t.Errorf("endpoint di luar rencana dipanggil: %s", key)
		}
	}
	if len(fc.calls) != len(allowed) {
		t.Errorf("jumlah endpoint berbeda: %d", len(fc.calls))
	}
}

func TestNormalizeISO(t *testing.T) {
	cases := map[string]string{
		"2026-11-25T12:21:00+07:00": "2026-11-25T05:21:00Z",
		"2026-12-05T05:39:00Z":      "2026-12-05T05:39:00Z",
		"  2026-12-05T05:39:00Z ":   "2026-12-05T05:39:00Z",
		"":                          "",
		"bukan tanggal":             "bukan tanggal",
	}
	for in, want := range cases {
		if got := normalizeISO(in); got != want {
			t.Errorf("normalizeISO(%q) = %q, mau %q", in, got, want)
		}
	}
}

// Urutan teks menyesatkan bila offsetnya berbeda: "10:00+07:00" (=03:00Z)
// lebih lama dari "04:00Z", walau secara teks tampak lebih besar.
func TestNewer_MembandingkanWaktuBukanTeks(t *testing.T) {
	a, b := "2026-11-30T10:00:00+07:00", "2026-11-30T04:00:00Z"
	if newer(a, b) || !newer(b, a) {
		t.Error("harus dibandingkan sebagai waktu")
	}
	if !newer("2026-12-01T00:00:00Z", "2026-11-30T00:00:00Z") {
		t.Error("urutan biasa harus tetap benar")
	}
}

func TestGround_WaktuUTCSungguhanUTC(t *testing.T) {
	svc, fc, _ := newTestService(t)
	fc.resp[pathGround] = `{"success":true,"data":{"laporan":{"id":"gm-2","judul":"X","local_datetime":"2026-11-25 12:21:00","iso_datetime":"2026-11-25T12:21:00+07:00"},"rekomendasi":[],"share":{}}}`
	svc.Refresh(context.Background())
	g, _ := svc.LatestGround()
	if g.Data.OccurredAtUTC != "2026-11-25T05:21:00Z" {
		t.Errorf("occurred_at_utc harus UTC: %q", g.Data.OccurredAtUTC)
	}
}

func TestArea_LetusanTerbaruMeskipOffsetBerbeda(t *testing.T) {
	svc, fc, _ := newTestService(t)
	fc.resp[pathVenRAU] = `{"data":[
	 {"id":"lebih-lama","nama_gunung_api":"Raung","iso_datetime":"2026-11-30T10:00:00+07:00"},
	 {"id":"lebih-baru","nama_gunung_api":"Raung","iso_datetime":"2026-11-30T04:00:00Z"}]}`
	svc.Refresh(context.Background())
	st, _ := svc.Area("raung")
	if st.Eruption == nil || st.Eruption.Data == nil || st.Eruption.Data.ID != "lebih-baru" {
		t.Errorf("harus memilih yang benar-benar terbaru: %+v", st.Eruption)
	}
}

func TestIncidentSnapshot(t *testing.T) {
	svc, _, clock := newTestService(t)
	if _, _, ok := svc.IncidentSnapshot("raung", "ven-rau-baru"); ok {
		t.Fatal("sebelum refresh cache kosong, harus ok=false")
	}

	svc.Refresh(context.Background())

	if _, _, ok := svc.IncidentSnapshot("raung", ""); ok {
		t.Fatal("ref kosong harus ok=false")
	}
	if _, _, ok := svc.IncidentSnapshot("raung", "tidak-cocok"); ok {
		t.Fatal("ref tidak cocok harus ok=false")
	}
	if _, _, ok := svc.IncidentSnapshot("gunung-lain", "ven-rau-baru"); ok {
		t.Fatal("area tidak ada di cache harus ok=false")
	}

	raw, at, ok := svc.IncidentSnapshot("raung", "ven-rau-baru")
	if !ok {
		t.Fatal("ref cocok dengan ID letusan harus ok=true")
	}
	if at.IsZero() {
		t.Fatal("fetchedAt tidak boleh kosong")
	}
	var doc struct {
		Data struct {
			Slug           string `json:"slug"`
			Level          *struct {
				Stale bool `json:"stale"`
			} `json:"level"`
			LatestEruption *struct {
				Stale bool `json:"stale"`
				Item  struct {
					ID string `json:"id"`
				} `json:"item"`
			} `json:"latest_eruption"`
		} `json:"data"`
		Meta      Meta   `json:"meta"`
		FetchedAt string `json:"fetched_at"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("snapshot bukan JSON valid: %v", err)
	}
	if doc.Data.Slug != "raung" || doc.Data.LatestEruption == nil || doc.Data.LatestEruption.Item.ID != "ven-rau-baru" {
		t.Fatalf("isi snapshot tidak sesuai: %s", raw)
	}
	if doc.Meta.Source != SourceLabel || doc.FetchedAt == "" {
		t.Fatalf("snapshot harus memuat SourceLabel dan fetched_at: %s", raw)
	}
	if doc.Data.LatestEruption.Stale {
		t.Fatal("data baru tidak boleh stale")
	}

	// Ref cocok dengan tanggal status level (Since) juga diterima.
	if _, _, ok := svc.IncidentSnapshot("semeru", "2026-07-15"); !ok {
		t.Fatal("ref cocok dengan Level.Since harus ok=true")
	}

	// Data yang sudah melewati StaleAfter tetap dikembalikan dengan flag stale=true.
	clock.Advance(20 * time.Minute)
	rawStale, _, ok := svc.IncidentSnapshot("raung", "ven-rau-baru")
	if !ok {
		t.Fatal("data stale harus tetap ok=true")
	}
	if err := json.Unmarshal(rawStale, &doc); err != nil {
		t.Fatalf("snapshot stale bukan JSON valid: %v", err)
	}
	if doc.Data.Level == nil || !doc.Data.Level.Stale || doc.Data.LatestEruption == nil || !doc.Data.LatestEruption.Stale {
		t.Fatalf("flag stale harus true pada snapshot kedaluwarsa: %s", rawStale)
	}
}
