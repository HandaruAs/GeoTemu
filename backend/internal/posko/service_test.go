package posko

import (
	"context"
	"errors"
	"regexp"
	"sort"
	"strings"
	"testing"
	"time"
)

// ---- fake ----

type fakeRepo struct {
	poskos map[int64]*Posko
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{poskos: map[int64]*Posko{
		1: {ID: 1, AreaSlug: "raung", Name: "Posko A", Address: "Jl A No. 1", Phone: "6281111111111",
			Lat: -8.1, Lng: 113.9, OperationalStatus: OperationalOpen, JoinToken: "tokenA-rahasia", UpdatedAt: time.Now()},
		2: {ID: 2, AreaSlug: "semeru", Name: "Posko B", Address: "Jl B No. 2", Phone: "6282222222222",
			Lat: -8.2, Lng: 112.9, OperationalStatus: OperationalOpen, JoinToken: "tokenB-rahasia", UpdatedAt: time.Now()},
	}}
}

func (f *fakeRepo) FindByID(_ context.Context, id int64) (*Posko, error) {
	p, ok := f.poskos[id]
	if !ok {
		return nil, ErrNotFound
	}
	c := *p
	return &c, nil
}

func (f *fakeRepo) Update(_ context.Context, id int64, p Patch) (*Posko, error) {
	x, ok := f.poskos[id]
	if !ok {
		return nil, ErrNotFound
	}
	if p.Name != nil {
		x.Name = *p.Name
	}
	if p.Address != nil {
		x.Address = *p.Address
	}
	if p.Phone != nil {
		x.Phone = *p.Phone
	}
	if p.OperationalStatus != nil {
		x.OperationalStatus = *p.OperationalStatus
	}
	if p.StockNote != nil {
		x.StockNote = *p.StockNote
	}
	if p.Lat != nil && p.Lng != nil {
		x.Lat, x.Lng = *p.Lat, *p.Lng
	}
	x.UpdatedAt = time.Now()
	c := *x
	return &c, nil
}

func (f *fakeRepo) SetJoinToken(_ context.Context, id int64, token string) error {
	x, ok := f.poskos[id]
	if !ok {
		return ErrNotFound
	}
	x.JoinToken = token
	return nil
}

func (f *fakeRepo) ListPublic(_ context.Context, areaSlug string) ([]*Posko, error) {
	ids := make([]int64, 0, len(f.poskos))
	for id := range f.poskos {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	out := []*Posko{}
	for _, id := range ids {
		p := *f.poskos[id]
		if areaSlug != "" && p.AreaSlug != areaSlug {
			continue
		}
		p.JoinToken = "" // meniru repository asli: tidak pernah memilih join_token
		out = append(out, &p)
	}
	return out, nil
}

func sp(s string) *string   { return &s }
func fp(v float64) *float64 { return &v }
func fieldsOf(t *testing.T, err error) map[string]string {
	t.Helper()
	var ve *ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("diharapkan *ValidationError, dapat %v", err)
	}
	return ve.Fields
}

// ---- update ----

func TestUpdateMine_Partial(t *testing.T) {
	svc := NewService(newFakeRepo())
	p, err := svc.UpdateMine(context.Background(), 1, Patch{OperationalStatus: sp("closed")})
	if err != nil {
		t.Fatalf("UpdateMine: %v", err)
	}
	if p.OperationalStatus != OperationalClosed {
		t.Errorf("status harus closed, dapat %q", p.OperationalStatus)
	}
	if p.Name != "Posko A" || p.Phone != "6281111111111" || p.Lat != -8.1 {
		t.Errorf("field lain tidak boleh berubah: %+v", p)
	}
}

func TestUpdateMine_NormalizesAndTrims(t *testing.T) {
	svc := NewService(newFakeRepo())
	p, err := svc.UpdateMine(context.Background(), 1, Patch{
		Name:  sp("  Posko Baru  "),
		Phone: sp("0812 1111 2222"),
		Lat:   fp(-8.2), Lng: fp(113.8),
	})
	if err != nil {
		t.Fatal(err)
	}
	if p.Name != "Posko Baru" || p.Phone != "6281211112222" || p.Lat != -8.2 || p.Lng != 113.8 {
		t.Errorf("hasil tidak sesuai: %+v", p)
	}
}

func TestUpdateMine_StockNoteSetAndClear(t *testing.T) {
	svc := NewService(newFakeRepo())
	p, _ := svc.UpdateMine(context.Background(), 1, Patch{StockNote: sp("Air bersih 200 galon")})
	if p.StockNote != "Air bersih 200 galon" {
		t.Fatalf("stok tidak tersimpan: %q", p.StockNote)
	}
	p, err := svc.UpdateMine(context.Background(), 1, Patch{StockNote: sp("   ")})
	if err != nil || p.StockNote != "" {
		t.Fatalf("stok harus bisa dikosongkan: %q, %v", p.StockNote, err)
	}
}

func TestUpdateMine_Validation(t *testing.T) {
	cases := []struct {
		name  string
		patch Patch
		field string
	}{
		{"body kosong", Patch{}, "body"},
		{"nama kosong", Patch{Name: sp("  ")}, "name"},
		{"nama ada baris baru", Patch{Name: sp("A\nB")}, "name"},
		{"alamat kepanjangan", Patch{Address: sp(strings.Repeat("x", 256))}, "address"},
		{"telepon salah", Patch{Phone: sp("abc")}, "phone"},
		{"status salah", Patch{OperationalStatus: sp("terbuka")}, "operational_status"},
		{"stok kepanjangan", Patch{StockNote: sp(strings.Repeat("x", 256))}, "stock_note"},
		{"lintang saja", Patch{Lat: fp(-8.1)}, "lng"},
		{"bujur saja", Patch{Lng: fp(113.9)}, "lat"},
		{"lintang di luar Indonesia", Patch{Lat: fp(51.5), Lng: fp(113.9)}, "lat"},
		{"bujur di luar Indonesia", Patch{Lat: fp(-8.1), Lng: fp(-8.1)}, "lng"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo := newFakeRepo()
			svc := NewService(repo)
			before := *repo.poskos[1]
			_, err := svc.UpdateMine(context.Background(), 1, tc.patch)
			if _, ok := fieldsOf(t, err)[tc.field]; !ok {
				t.Errorf("diharapkan error pada %q, dapat %v", tc.field, err)
			}
			if *repo.poskos[1] != before {
				t.Error("data tidak boleh berubah saat validasi gagal")
			}
		})
	}
}

func TestUpdateMine_NotFound(t *testing.T) {
	svc := NewService(newFakeRepo())
	if _, err := svc.UpdateMine(context.Background(), 999, Patch{Name: sp("X")}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("diharapkan ErrNotFound, dapat %v", err)
	}
}

// Inti "selesai kalau": mengubah posko 1 tidak boleh menyentuh posko 2.
func TestUpdateMine_OnlyTouchesOwnPosko(t *testing.T) {
	repo := newFakeRepo()
	svc := NewService(repo)
	beforeB := *repo.poskos[2]

	if _, err := svc.UpdateMine(context.Background(), 1, Patch{Name: sp("Diubah A"), OperationalStatus: sp("closed")}); err != nil {
		t.Fatal(err)
	}
	if *repo.poskos[2] != beforeB {
		t.Errorf("posko 2 ikut berubah: %+v", repo.poskos[2])
	}
}

// ---- join token ----

func TestRegenerateJoinToken(t *testing.T) {
	repo := newFakeRepo()
	svc := NewService(repo)
	old := repo.poskos[1].JoinToken

	t1, err := svc.RegenerateJoinToken(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`^[0-9a-f]{48}$`).MatchString(t1) {
		t.Errorf("token harus 48 karakter heksadesimal, dapat %q", t1)
	}
	if t1 == old || repo.poskos[1].JoinToken != t1 {
		t.Error("token lama harus tergantikan token baru")
	}
	if repo.poskos[2].JoinToken != "tokenB-rahasia" {
		t.Error("token posko lain tidak boleh berubah")
	}
	t2, _ := svc.RegenerateJoinToken(context.Background(), 1)
	if t2 == t1 {
		t.Error("dua kali regenerasi harus menghasilkan token berbeda")
	}
	if _, err := svc.RegenerateJoinToken(context.Background(), 999); !errors.Is(err, ErrNotFound) {
		t.Errorf("posko tidak ada: diharapkan ErrNotFound, dapat %v", err)
	}
}

// ---- public ----

func TestListPublic(t *testing.T) {
	svc := NewService(newFakeRepo())

	all, _ := svc.ListPublic(context.Background(), "")
	if len(all) != 2 {
		t.Fatalf("harus 2 posko, dapat %d", len(all))
	}
	for _, p := range all {
		if p.JoinToken != "" {
			t.Errorf("join_token tidak boleh ikut di daftar publik: %+v", p)
		}
	}
	raung, _ := svc.ListPublic(context.Background(), "raung")
	if len(raung) != 1 || raung[0].Name != "Posko A" {
		t.Errorf("filter wilayah salah: %+v", raung)
	}
}
