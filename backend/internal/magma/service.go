package magma

import (
	"context"
	"errors"
	"log"
	"net/url"
	"time"
)

// Area menghubungkan wilayah di tabel areas dengan gunung api di MAGMA.
// Code adalah kode gunung MAGMA (mis. RAU = Raung), Name adalah nama gunung
// persis seperti di daftar tingkat aktivitas MAGMA (mis. "Raung"), bukan nama
// kawasan. Pemetaan memakai kode tetap, bukan jarak: radius akan menjadi
// tafsiran kita tentang "relevan", sedangkan data harus ditampilkan apa adanya.
type Area struct {
	Slug string
	Code string
	Name string
}

// DefaultAreas dipakai bila kolom areas.volcano_code belum ada atau kosong.
func DefaultAreas() []Area {
	return []Area{
		{Slug: "raung", Code: "RAU", Name: "Raung"},
		{Slug: "semeru", Code: "SMR", Name: "Semeru"},
	}
}

type Options struct {
	Interval   time.Duration    // jeda antar putaran refresh (default 2 menit)
	StaleAfter time.Duration    // data lebih tua dari ini ditandai stale (default 15 menit)
	Pause      time.Duration    // jeda antar permintaan dalam satu putaran
	Now        func() time.Time // bisa diganti di test
}

// Snapshot adalah isi cache beserta waktu pengambilan dan penanda kedaluwarsa.
type Snapshot[T any] struct {
	Data      T
	FetchedAt time.Time
	Stale     bool
}

type Service struct {
	catalog Cell[[]Volcano]
	client  Client
	areas   []Area
	opt     Options

	levels   Cell[[]LevelGroupDTO]
	eruption Cell[*EruptionDTO]
	quake    Cell[*QuakeDTO]
	ground   Cell[*GroundDTO]
	areaEv   map[string]*Cell[*EruptionDTO] // dibuat sekali di NewService, setelah itu hanya dibaca
}

func NewService(client Client, areas []Area, opt Options) *Service {
	if opt.Interval <= 0 {
		opt.Interval = 2 * time.Minute
	}
	if opt.StaleAfter <= 0 {
		opt.StaleAfter = 15 * time.Minute
	}
	if opt.Now == nil {
		opt.Now = time.Now
	}
	s := &Service{
		client: client,
		areas:  areas,
		opt:    opt,
		areaEv: make(map[string]*Cell[*EruptionDTO], len(areas)),
	}
	for _, a := range areas {
		s.areaEv[a.Slug] = &Cell[*EruptionDTO]{}
	}
	return s
}

// ---------- penarikan data ----------

// Run menarik data sekarang lalu berulang tiap Interval sampai ctx selesai.
// Jalankan di goroutine sendiri.
func (s *Service) Run(ctx context.Context) {
	s.Refresh(ctx)
	t := time.NewTicker(s.opt.Interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			s.Refresh(ctx)
		}
	}
}

type step struct {
	name string
	fn   func(context.Context) error
}

// Refresh menarik semua dataset satu per satu. Kegagalan satu dataset tidak
// menghapus nilai lamanya (tetap tampil, makin tua, lalu ditandai stale).
// Bila token hilang/ditolak atau kena batas, putaran dihentikan supaya MAGMA
// tidak ditekan terus.
func (s *Service) Refresh(ctx context.Context) {
	steps := []step{
		{"tingkat aktivitas", s.refreshLevels},
		{"letusan terkini", s.refreshEruption},
		{"gempa terkini", s.refreshQuake},
		{"gerakan tanah terkini", s.refreshGround},
	}
	for _, a := range s.areas {
		a := a
		steps = append(steps, step{"letusan " + a.Name, func(ctx context.Context) error {
			return s.refreshAreaEruption(ctx, a)
		}})
	}
	steps = append(steps, step{"katalog gunung", s.refreshCatalog})

	for i, st := range steps {
		if ctx.Err() != nil {
			return
		}
		if i > 0 {
			sleepCtx(ctx, s.opt.Pause)
		}
		if err := st.fn(ctx); err != nil {
			log.Printf("magma: %s: %v", st.name, err)
			if errors.Is(err, ErrNoToken) || errors.Is(err, ErrUnauthorized) || errors.Is(err, ErrRateLimited) {
				return
			}
		}
	}
}

func sleepCtx(ctx context.Context, d time.Duration) {
	if d <= 0 {
		return
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
	case <-t.C:
	}
}

func (s *Service) refreshLevels(ctx context.Context) error {
	var raw rawLevels
	if err := s.client.Get(ctx, "/v2/volcano/list/status-date", nil, true, &raw); err != nil {
		return err
	}
	if len(raw.Latest) == 0 {
		return errors.New("respons tingkat aktivitas kosong; data lama dipertahankan")
	}
	s.levels.Set(toLevels(raw), s.opt.Now())
	return nil
}

func (s *Service) refreshEruption(ctx context.Context) error {
	var env struct {
		Data rawEruption `json:"data"`
	}
	if err := s.client.Get(ctx, "/v2/volcano/ven/latest", nil, true, &env); err != nil {
		return err
	}
	if env.Data.ID == "" {
		return errors.New("respons letusan terkini tidak berisi data")
	}
	s.eruption.Set(toEruption(env.Data), s.opt.Now())
	return nil
}

func (s *Service) refreshQuake(ctx context.Context) error {
	var env struct {
		Data rawQuake `json:"data"`
	}
	if err := s.client.Get(ctx, "/v2/earthquake-tsunami/latest", nil, true, &env); err != nil {
		return err
	}
	if env.Data.ID == "" {
		return errors.New("respons gempa terkini tidak berisi data")
	}
	s.quake.Set(toQuake(env.Data), s.opt.Now())
	return nil
}

func (s *Service) refreshGround(ctx context.Context) error {
	var env struct {
		Data rawGround `json:"data"`
	}
	if err := s.client.Get(ctx, "/v2/ground-movement/latest", nil, true, &env); err != nil {
		return err
	}
	if env.Data.Laporan.ID == "" {
		return errors.New("respons gerakan tanah terkini tidak berisi data")
	}
	s.ground.Set(toGround(env.Data), s.opt.Now())
	return nil
}

// refreshAreaEruption mengambil halaman pertama kejadian letusan satu gunung
// lalu memilih yang terbaru menurut waktu UTC-nya.
func (s *Service) refreshAreaEruption(ctx context.Context, a Area) error {
	var env struct {
		Data []rawEruption `json:"data"`
	}
	q := url.Values{}
	q.Set("code", a.Code)
	if err := s.client.Get(ctx, "/v2/volcano/ven/filter", q, true, &env); err != nil {
		return err
	}
	var latest *rawEruption
	for i := range env.Data {
		e := &env.Data[i]
		if e.ID == "" {
			continue
		}
		if latest == nil || newer(e.ISODatetime, latest.ISODatetime) {
			latest = e
		}
	}
	cell := s.areaEv[a.Slug]
	if latest == nil {
		cell.Set(nil, s.opt.Now()) // tidak ada kejadian letusan pada daftar MAGMA
		return nil
	}
	cell.Set(toEruption(*latest), s.opt.Now())
	return nil
}

// ---------- pembacaan ----------

func snap[T any](c *Cell[T], now time.Time, staleAfter time.Duration) (Snapshot[T], bool) {
	v, at, ok := c.Get()
	if !ok {
		var zero Snapshot[T]
		return zero, false
	}
	return Snapshot[T]{Data: v, FetchedAt: at, Stale: now.Sub(at) > staleAfter}, true
}

func (s *Service) Levels() (Snapshot[[]LevelGroupDTO], bool) {
	return snap(&s.levels, s.opt.Now(), s.opt.StaleAfter)
}

func (s *Service) LatestEruption() (Snapshot[*EruptionDTO], bool) {
	return snap(&s.eruption, s.opt.Now(), s.opt.StaleAfter)
}

func (s *Service) LatestQuake() (Snapshot[*QuakeDTO], bool) {
	return snap(&s.quake, s.opt.Now(), s.opt.StaleAfter)
}

func (s *Service) LatestGround() (Snapshot[*GroundDTO], bool) {
	return snap(&s.ground, s.opt.Now(), s.opt.StaleAfter)
}

// AreaStatus: Level dan Eruption nil bila datanya belum pernah berhasil diambil.
type AreaStatus struct {
	Area     Area
	Level    *Snapshot[*AreaLevelDTO]
	Eruption *Snapshot[*EruptionDTO]
}

// Area mengembalikan (nil, false) bila slug tidak dikenal.
func (s *Service) Area(slug string) (*AreaStatus, bool) {
	var area *Area
	for i := range s.areas {
		if s.areas[i].Slug == slug {
			area = &s.areas[i]
			break
		}
	}
	if area == nil {
		return nil, false
	}
	now, stale := s.opt.Now(), s.opt.StaleAfter
	st := &AreaStatus{Area: *area}

	if lv, ok := snap(&s.levels, now, stale); ok {
		st.Level = &Snapshot[*AreaLevelDTO]{Data: findLevel(lv.Data, area.Name), FetchedAt: lv.FetchedAt, Stale: lv.Stale}
	}
	if ev, ok := snap(s.areaEv[slug], now, stale); ok {
		st.Eruption = &ev
	}
	return st, true
}
