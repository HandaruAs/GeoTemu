package volunteer

import (
	"context"
	"errors"
	"sort"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// ---- fake ----

// Dua posko: 1 (token tokA) dan 2 (token tokB). Token berbentuk heksadesimal
// 48 karakter seperti yang dibuat aplikasi.
var (
	tokA = strings.Repeat("a1", 24)
	tokB = strings.Repeat("b2", 24)
)

type fakeRepo struct {
	tokens map[string]*PoskoRef // join_token -> posko
	vols   map[int64]*Volunteer
	hashes map[int64]string
	nextID int64
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{
		tokens: map[string]*PoskoRef{
			tokA: {ID: 1, Name: "Posko A"},
			tokB: {ID: 2, Name: "Posko B"},
		},
		vols:   map[int64]*Volunteer{},
		hashes: map[int64]string{},
		nextID: 100,
	}
}

func (f *fakeRepo) FindPoskoByJoinToken(_ context.Context, token string) (*PoskoRef, error) {
	p, ok := f.tokens[token]
	if !ok {
		return nil, ErrInvalidJoinToken
	}
	c := *p
	return &c, nil
}

func (f *fakeRepo) Create(_ context.Context, v *Volunteer, hash string) error {
	for _, x := range f.vols {
		if strings.EqualFold(x.Email, v.Email) {
			return ErrEmailTaken
		}
	}
	f.nextID++
	v.ID = f.nextID
	v.CreatedAt = time.Now()
	c := *v
	f.vols[v.ID] = &c
	f.hashes[v.ID] = hash
	return nil
}

func (f *fakeRepo) List(_ context.Context, poskoID int64, status string) ([]*Volunteer, error) {
	var out []*Volunteer
	for _, v := range f.vols {
		if v.PoskoID == poskoID && (status == "" || v.Status == status) {
			c := *v
			out = append(out, &c)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID > out[j].ID })
	return out, nil
}

func (f *fakeRepo) Find(_ context.Context, poskoID, id int64) (*Volunteer, error) {
	v, ok := f.vols[id]
	if !ok || v.PoskoID != poskoID {
		return nil, ErrNotFound
	}
	c := *v
	return &c, nil
}

func (f *fakeRepo) Decide(_ context.Context, poskoID, id int64, status, role string) (*Volunteer, error) {
	v, ok := f.vols[id]
	if !ok || v.PoskoID != poskoID {
		return nil, ErrNotFound
	}
	if v.Status != StatusPending {
		return nil, ErrNotPending
	}
	v.Status, v.AssignedRole = status, role
	c := *v
	return &c, nil
}

func newSvc() (*Service, *fakeRepo) {
	r := newFakeRepo()
	return NewService(r, Options{BcryptCost: bcrypt.MinCost}), r
}

func validInput() RegisterInput {
	return RegisterInput{
		JoinToken: tokA, Name: "  Siti Aminah ", Email: "  Siti@Example.COM ",
		Phone: "0812-3456-7890", Password: "rahasia-123", Skill: SkillLogistics,
	}
}

// daftar mendaftarkan relawan valid dengan email unik, lalu mengembalikan id-nya.
func daftar(t *testing.T, s *Service, token, email, skill string) int64 {
	t.Helper()
	in := validInput()
	in.JoinToken, in.Email, in.Skill = token, email, skill
	reg, err := s.Register(context.Background(), in)
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	return reg.Volunteer.ID
}

// ---- Register ----

func TestRegister_Sukses(t *testing.T) {
	s, r := newSvc()
	reg, err := s.Register(context.Background(), validInput())
	if err != nil {
		t.Fatal(err)
	}
	v := reg.Volunteer
	if v.Status != StatusPending || v.AssignedRole != "" {
		t.Errorf("relawan baru harus pending tanpa peran: %+v", v)
	}
	if v.PoskoID != 1 || reg.Posko.Name != "Posko A" {
		t.Errorf("posko harus berasal dari join_token: %+v / %+v", v, reg.Posko)
	}
	if v.Email != "siti@example.com" || v.Phone != "6281234567890" || v.Name != "Siti Aminah" {
		t.Errorf("masukan harus dinormalisasi: %+v", v)
	}
	h := r.hashes[v.ID]
	if h == "rahasia-123" || bcrypt.CompareHashAndPassword([]byte(h), []byte("rahasia-123")) != nil {
		t.Errorf("kata sandi harus disimpan sebagai hash bcrypt, dapat %q", h)
	}
}

func TestRegister_JoinTokenTidakValid(t *testing.T) {
	s, r := newSvc()
	for name, tok := range map[string]string{
		"kosong":          "",
		"bentuk salah":    "bukan-token",
		"huruf besar":     strings.ToUpper(tokA),
		"tidak terdaftar": strings.Repeat("c3", 24),
		"injeksi SQL":     "' OR '1'='1",
		"terlalu panjang": strings.Repeat("a", 65),
	} {
		in := validInput()
		in.JoinToken = tok
		if _, err := s.Register(context.Background(), in); !errors.Is(err, ErrInvalidJoinToken) {
			t.Errorf("%s: diharapkan ErrInvalidJoinToken, dapat %v", name, err)
		}
	}
	if len(r.vols) != 0 {
		t.Errorf("tidak boleh ada akun yang dibuat: %d", len(r.vols))
	}
}

func TestRegister_TokenLamaSetelahDiganti(t *testing.T) {
	s, r := newSvc()
	// koordinator membuat ulang join_token posko A
	baru := strings.Repeat("d4", 24)
	r.tokens[baru] = r.tokens[tokA]
	delete(r.tokens, tokA)

	if _, err := s.Register(context.Background(), validInput()); !errors.Is(err, ErrInvalidJoinToken) {
		t.Fatalf("token lama harus ditolak, dapat %v", err)
	}
	in := validInput()
	in.JoinToken = baru
	if _, err := s.Register(context.Background(), in); err != nil {
		t.Fatalf("token baru harus diterima: %v", err)
	}
}

func TestRegister_Validasi(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*RegisterInput)
		field  string
	}{
		{"nama kosong", func(i *RegisterInput) { i.Name = "  " }, "name"},
		{"nama 1 huruf", func(i *RegisterInput) { i.Name = "A" }, "name"},
		{"nama terlalu panjang", func(i *RegisterInput) { i.Name = strings.Repeat("a", 101) }, "name"},
		{"nama berisi baris baru", func(i *RegisterInput) { i.Name = "Siti\nAminah" }, "name"},
		{"email salah", func(i *RegisterInput) { i.Email = "bukan-email" }, "email"},
		{"email bentuk Nama <a@b.c>", func(i *RegisterInput) { i.Email = "Siti <siti@example.com>" }, "email"},
		{"telepon salah", func(i *RegisterInput) { i.Phone = "123" }, "phone"},
		{"telepon berisi huruf", func(i *RegisterInput) { i.Phone = "0812abc7890" }, "phone"},
		{"sandi pendek", func(i *RegisterInput) { i.Password = "short" }, "password"},
		{"sandi lebih dari 72 byte", func(i *RegisterInput) { i.Password = strings.Repeat("a", 73) }, "password"},
		{"sandi sama dengan email", func(i *RegisterInput) { i.Password = "siti@example.com" }, "password"},
		{"keahlian kosong", func(i *RegisterInput) { i.Skill = "" }, "skill"},
		{"keahlian tidak dikenal", func(i *RegisterInput) { i.Skill = "hacker" }, "skill"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s, r := newSvc()
			in := validInput()
			tc.mutate(&in)
			_, err := s.Register(context.Background(), in)
			var ve *ValidationError
			if !errors.As(err, &ve) {
				t.Fatalf("diharapkan ValidationError, dapat %v", err)
			}
			if _, ok := ve.Fields[tc.field]; !ok {
				t.Errorf("diharapkan error pada %q, dapat %v", tc.field, ve.Fields)
			}
			if len(r.vols) != 0 {
				t.Error("tidak boleh ada akun yang dibuat")
			}
		})
	}
}

func TestRegister_EmailSudahTerdaftar(t *testing.T) {
	s, _ := newSvc()
	daftar(t, s, tokA, "siti@example.com", SkillMedical)

	in := validInput()
	in.JoinToken, in.Email = tokB, "SITI@example.com" // beda posko, beda huruf besar
	if _, err := s.Register(context.Background(), in); !errors.Is(err, ErrEmailTaken) {
		t.Fatalf("diharapkan ErrEmailTaken, dapat %v", err)
	}
}

// ---- List ----

func TestList_HanyaPoskoSendiriDanFilterStatus(t *testing.T) {
	s, _ := newSvc()
	a1 := daftar(t, s, tokA, "a1@example.com", SkillLogistics)
	a2 := daftar(t, s, tokA, "a2@example.com", SkillMedical)
	daftar(t, s, tokB, "b1@example.com", SkillKitchen)
	if _, err := s.Approve(context.Background(), 1, a1, ""); err != nil {
		t.Fatal(err)
	}

	semua, _ := s.List(context.Background(), 1, "")
	if len(semua) != 2 {
		t.Fatalf("posko A punya 2 relawan, dapat %d", len(semua))
	}
	if semua[0].ID != a2 {
		t.Errorf("urutan harus terbaru dulu: %d", semua[0].ID)
	}
	if all, _ := s.List(context.Background(), 1, "all"); len(all) != 2 {
		t.Errorf("status all = semua, dapat %d", len(all))
	}
	if pending, _ := s.List(context.Background(), 1, StatusPending); len(pending) != 1 || pending[0].ID != a2 {
		t.Errorf("filter pending salah: %+v", pending)
	}
	for _, v := range semua {
		if v.PoskoID != 1 {
			t.Errorf("relawan posko lain bocor: %+v", v)
		}
	}
}

// ---- Approve / Reject ----

func TestApprove_PeranDefaultAdalahKeahlian(t *testing.T) {
	s, _ := newSvc()
	id := daftar(t, s, tokA, "a@example.com", SkillMedical)
	v, err := s.Approve(context.Background(), 1, id, "")
	if err != nil {
		t.Fatal(err)
	}
	if v.Status != StatusVerified || v.AssignedRole != SkillMedical {
		t.Errorf("harus verified dengan peran = keahlian: %+v", v)
	}
}

func TestApprove_KoordinatorMenetapkanPeran(t *testing.T) {
	s, _ := newSvc()
	id := daftar(t, s, tokA, "a@example.com", SkillMedical)
	v, err := s.Approve(context.Background(), 1, id, " field_assessment ")
	if err != nil {
		t.Fatal(err)
	}
	if v.AssignedRole != SkillFieldAssessment || v.Skill != SkillMedical {
		t.Errorf("peran koordinator harus menang, keahlian awal tetap: %+v", v)
	}
}

func TestApprove_PeranTidakValid(t *testing.T) {
	s, r := newSvc()
	id := daftar(t, s, tokA, "a@example.com", SkillMedical)
	_, err := s.Approve(context.Background(), 1, id, "admin")
	var ve *ValidationError
	if !errors.As(err, &ve) || ve.Fields["assigned_role"] == "" {
		t.Fatalf("diharapkan ValidationError assigned_role, dapat %v", err)
	}
	if r.vols[id].Status != StatusPending {
		t.Error("relawan harus tetap pending")
	}
}

func TestApproveReject_TidakBisaMemprosesRelawanPoskoLain(t *testing.T) {
	s, r := newSvc()
	id := daftar(t, s, tokB, "b@example.com", SkillKitchen) // relawan posko B

	// koordinator posko A (poskoID=1) mencoba
	if _, err := s.Approve(context.Background(), 1, id, ""); !errors.Is(err, ErrNotFound) {
		t.Errorf("approve lintas posko: diharapkan ErrNotFound, dapat %v", err)
	}
	if _, err := s.Reject(context.Background(), 1, id); !errors.Is(err, ErrNotFound) {
		t.Errorf("reject lintas posko: diharapkan ErrNotFound, dapat %v", err)
	}
	if r.vols[id].Status != StatusPending {
		t.Error("status relawan posko B tidak boleh berubah")
	}
}

func TestApproveReject_IdTidakAda(t *testing.T) {
	s, _ := newSvc()
	if _, err := s.Approve(context.Background(), 1, 999, ""); !errors.Is(err, ErrNotFound) {
		t.Errorf("approve: %v", err)
	}
	if _, err := s.Reject(context.Background(), 1, 999); !errors.Is(err, ErrNotFound) {
		t.Errorf("reject: %v", err)
	}
}

func TestReject(t *testing.T) {
	s, _ := newSvc()
	id := daftar(t, s, tokA, "a@example.com", SkillKitchen)
	v, err := s.Reject(context.Background(), 1, id)
	if err != nil {
		t.Fatal(err)
	}
	if v.Status != StatusRejected || v.AssignedRole != "" {
		t.Errorf("harus rejected tanpa peran: %+v", v)
	}
}

func TestSudahDiproses_TidakBisaDiubahLagi(t *testing.T) {
	s, _ := newSvc()
	ctx := context.Background()
	disetujui := daftar(t, s, tokA, "a@example.com", SkillLogistics)
	ditolak := daftar(t, s, tokA, "b@example.com", SkillLogistics)
	if _, err := s.Approve(ctx, 1, disetujui, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Reject(ctx, 1, ditolak); err != nil {
		t.Fatal(err)
	}

	for name, call := range map[string]func() error{
		"approve dua kali":      func() error { _, e := s.Approve(ctx, 1, disetujui, ""); return e },
		"reject yang disetujui": func() error { _, e := s.Reject(ctx, 1, disetujui); return e },
		"approve yang ditolak":  func() error { _, e := s.Approve(ctx, 1, ditolak, ""); return e },
		"reject dua kali":       func() error { _, e := s.Reject(ctx, 1, ditolak); return e },
	} {
		if err := call(); !errors.Is(err, ErrNotPending) {
			t.Errorf("%s: diharapkan ErrNotPending, dapat %v", name, err)
		}
	}
}
