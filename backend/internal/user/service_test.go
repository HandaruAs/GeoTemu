package user

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// ---- fakes ----

type fakeRepo struct {
	areas  map[string]int64
	users  map[int64]*User
	poskos map[int64]*Posko
	next   int64
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{
		areas:  map[string]int64{"raung": 1, "semeru": 2},
		users:  map[int64]*User{},
		poskos: map[int64]*Posko{},
	}
}

func (f *fakeRepo) AreaIDBySlug(_ context.Context, slug string) (int64, error) {
	id, ok := f.areas[slug]
	if !ok {
		return 0, ErrAreaNotFound
	}
	return id, nil
}

func (f *fakeRepo) CreateCoordinator(_ context.Context, p *Posko, u *User) error {
	for _, e := range f.users {
		if strings.EqualFold(e.Email, u.Email) {
			return ErrEmailTaken
		}
	}
	f.next++
	p.ID, u.ID, u.PoskoID = f.next, f.next, f.next
	pc, uc := *p, *u
	f.poskos[p.ID] = &pc
	f.users[u.ID] = &uc
	return nil
}

func (f *fakeRepo) FindByEmail(_ context.Context, email string) (*User, error) {
	for _, u := range f.users {
		if strings.EqualFold(u.Email, email) {
			c := *u
			return &c, nil
		}
	}
	return nil, ErrNotFound
}

func (f *fakeRepo) FindByID(_ context.Context, id int64) (*User, error) {
	u, ok := f.users[id]
	if !ok {
		return nil, ErrNotFound
	}
	c := *u
	return &c, nil
}

func (f *fakeRepo) FindPosko(_ context.Context, id int64) (*Posko, error) {
	p, ok := f.poskos[id]
	if !ok {
		return nil, ErrNotFound
	}
	c := *p
	return &c, nil
}

type fakeTokens struct{}

func (fakeTokens) Issue(userID, poskoID int64, role string) (string, time.Time, error) {
	return fmt.Sprintf("tok-%d-%d-%s", userID, poskoID, role), time.Now().Add(time.Hour), nil
}

func newTestService(t *testing.T, invite string) (*Service, *fakeRepo) {
	t.Helper()
	repo := newFakeRepo()
	svc, err := NewService(repo, fakeTokens{}, Options{InviteCode: invite, BcryptCost: bcrypt.MinCost})
	if err != nil {
		t.Fatalf("NewService: %v", err)
	}
	return svc, repo
}

func f64(v float64) *float64 { return &v }

func validInput() RegisterCoordinatorInput {
	return RegisterCoordinatorInput{
		Name:     "Budi Santoso",
		Email:    "Budi@Example.com",
		Phone:    "0812-3456-7890",
		Password: "rahasia-123",
		Area:     "raung",
		Posko: PoskoInput{
			Name:    "Posko Utama Sumberwringin",
			Address: "Jl. Raya Sumberwringin No. 14",
			Lat:     f64(-8.1195),
			Lng:     f64(113.972),
		},
	}
}

func fieldsOf(t *testing.T, err error) map[string]string {
	t.Helper()
	var ve *ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("diharapkan *ValidationError, dapat %v", err)
	}
	return ve.Fields
}

// ---- register ----

func TestRegisterCoordinator_Success(t *testing.T) {
	svc, repo := newTestService(t, "")
	sess, err := svc.RegisterCoordinator(context.Background(), validInput())
	if err != nil {
		t.Fatalf("RegisterCoordinator: %v", err)
	}
	if sess.Token == "" || sess.ExpiresAt.IsZero() {
		t.Fatal("token dan masa berlaku harus terisi")
	}
	u := sess.User
	if u.Email != "budi@example.com" {
		t.Errorf("email harus huruf kecil, dapat %q", u.Email)
	}
	if u.Phone != "6281234567890" {
		t.Errorf("telepon harus dinormalkan, dapat %q", u.Phone)
	}
	if u.Role != "coordinator" || u.Status != StatusVerified {
		t.Errorf("role/status salah: %s/%s", u.Role, u.Status)
	}
	if u.PasswordHash == "" || u.PasswordHash == "rahasia-123" {
		t.Error("kata sandi harus tersimpan sebagai hash")
	}
	if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte("rahasia-123")) != nil {
		t.Error("hash tidak cocok dengan kata sandi")
	}
	p := sess.Posko
	if p.AreaSlug != "raung" || p.AreaID != 1 || p.OperationalStatus != OperationalOpen {
		t.Errorf("posko salah: %+v", p)
	}
	if len(p.JoinToken) != 48 {
		t.Errorf("join token harus 48 karakter, dapat %d", len(p.JoinToken))
	}
	if p.Phone != u.Phone {
		t.Error("kontak posko harus jatuh ke nomor koordinator bila kosong")
	}
	if len(repo.users) != 1 || len(repo.poskos) != 1 {
		t.Error("harus tepat satu user dan satu posko")
	}
}

func TestRegisterCoordinator_DuplicateEmailIgnoresCase(t *testing.T) {
	svc, _ := newTestService(t, "")
	if _, err := svc.RegisterCoordinator(context.Background(), validInput()); err != nil {
		t.Fatal(err)
	}
	in := validInput()
	in.Email = "  BUDI@example.COM "
	if _, err := svc.RegisterCoordinator(context.Background(), in); !errors.Is(err, ErrEmailTaken) {
		t.Fatalf("diharapkan ErrEmailTaken, dapat %v", err)
	}
}

func TestRegisterCoordinator_Validation(t *testing.T) {
	cases := []struct {
		name  string
		mod   func(*RegisterCoordinatorInput)
		field string
	}{
		{"nama kosong", func(i *RegisterCoordinatorInput) { i.Name = "  " }, "name"},
		{"email salah", func(i *RegisterCoordinatorInput) { i.Email = "bukan-email" }, "email"},
		{"email bentuk nama", func(i *RegisterCoordinatorInput) { i.Email = "Budi <b@x.com>" }, "email"},
		{"telepon salah", func(i *RegisterCoordinatorInput) { i.Phone = "123" }, "phone"},
		{"sandi pendek", func(i *RegisterCoordinatorInput) { i.Password = "abc123" }, "password"},
		{"sandi lebih dari 72 byte", func(i *RegisterCoordinatorInput) { i.Password = strings.Repeat("a", 73) }, "password"},
		{"sandi sama dengan email", func(i *RegisterCoordinatorInput) { i.Password = "budi@example.com" }, "password"},
		{"wilayah tidak valid", func(i *RegisterCoordinatorInput) { i.Area = "../etc" }, "area"},
		{"nama posko kosong", func(i *RegisterCoordinatorInput) { i.Posko.Name = "" }, "posko.name"},
		{"alamat terlalu panjang", func(i *RegisterCoordinatorInput) { i.Posko.Address = strings.Repeat("x", 256) }, "posko.address"},
		{"telepon posko salah", func(i *RegisterCoordinatorInput) { i.Posko.Phone = "abc" }, "posko.phone"},
		{"lintang kosong", func(i *RegisterCoordinatorInput) { i.Posko.Lat = nil }, "posko.lat"},
		{"lintang di luar Indonesia", func(i *RegisterCoordinatorInput) { i.Posko.Lat = f64(51.5) }, "posko.lat"},
		{"bujur tertukar", func(i *RegisterCoordinatorInput) { i.Posko.Lng = f64(-8.1) }, "posko.lng"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc, repo := newTestService(t, "")
			in := validInput()
			tc.mod(&in)
			_, err := svc.RegisterCoordinator(context.Background(), in)
			if _, ok := fieldsOf(t, err)[tc.field]; !ok {
				t.Errorf("diharapkan error pada %q, dapat %v", tc.field, err)
			}
			if len(repo.users) != 0 || len(repo.poskos) != 0 {
				t.Error("tidak boleh ada data tersimpan saat validasi gagal")
			}
		})
	}
}

func TestRegisterCoordinator_InviteCode(t *testing.T) {
	svc, _ := newTestService(t, "kode-rahasia")

	in := validInput()
	if _, err := svc.RegisterCoordinator(context.Background(), in); !errors.Is(err, ErrInvalidInviteCode) {
		t.Fatalf("tanpa kode: diharapkan ErrInvalidInviteCode, dapat %v", err)
	}
	in.InviteCode = "salah"
	if _, err := svc.RegisterCoordinator(context.Background(), in); !errors.Is(err, ErrInvalidInviteCode) {
		t.Fatalf("kode salah: diharapkan ErrInvalidInviteCode, dapat %v", err)
	}
	in.InviteCode = "kode-rahasia"
	if _, err := svc.RegisterCoordinator(context.Background(), in); err != nil {
		t.Fatalf("kode benar harus lolos: %v", err)
	}
}

func TestRegisterCoordinator_UnknownArea(t *testing.T) {
	svc, _ := newTestService(t, "")
	in := validInput()
	in.Area = "tidak-ada"
	if _, err := svc.RegisterCoordinator(context.Background(), in); !errors.Is(err, ErrAreaNotFound) {
		t.Fatalf("diharapkan ErrAreaNotFound, dapat %v", err)
	}
}

// ---- login ----

func registered(t *testing.T) (*Service, *fakeRepo) {
	t.Helper()
	svc, repo := newTestService(t, "")
	if _, err := svc.RegisterCoordinator(context.Background(), validInput()); err != nil {
		t.Fatal(err)
	}
	return svc, repo
}

func TestLogin_Success(t *testing.T) {
	svc, _ := registered(t)
	sess, err := svc.Login(context.Background(), " BUDI@example.com ", "rahasia-123")
	if err != nil {
		t.Fatalf("Login: %v", err)
	}
	if sess.Token == "" || sess.Posko.Name != "Posko Utama Sumberwringin" {
		t.Errorf("sesi tidak lengkap: %+v", sess)
	}
}

func TestLogin_WrongPasswordAndUnknownEmailLookAlike(t *testing.T) {
	svc, _ := registered(t)
	_, e1 := svc.Login(context.Background(), "budi@example.com", "salah-salah")
	_, e2 := svc.Login(context.Background(), "tidak-ada@example.com", "rahasia-123")
	_, e3 := svc.Login(context.Background(), "bukan-email", "rahasia-123")
	for i, err := range []error{e1, e2, e3} {
		if !errors.Is(err, ErrInvalidCredentials) {
			t.Errorf("kasus %d: diharapkan ErrInvalidCredentials, dapat %v", i, err)
		}
	}
}

func TestLogin_PendingAndRejected(t *testing.T) {
	svc, repo := registered(t)
	for _, u := range repo.users {
		u.Status = StatusPending
	}
	if _, err := svc.Login(context.Background(), "budi@example.com", "rahasia-123"); !errors.Is(err, ErrAccountPending) {
		t.Fatalf("pending: diharapkan ErrAccountPending, dapat %v", err)
	}
	// Status tidak boleh bocor ke orang yang tidak tahu kata sandinya.
	if _, err := svc.Login(context.Background(), "budi@example.com", "salah-salah"); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("sandi salah pada akun pending: diharapkan ErrInvalidCredentials, dapat %v", err)
	}
	for _, u := range repo.users {
		u.Status = StatusRejected
	}
	if _, err := svc.Login(context.Background(), "budi@example.com", "rahasia-123"); !errors.Is(err, ErrAccountRejected) {
		t.Fatalf("rejected: diharapkan ErrAccountRejected, dapat %v", err)
	}
}

// ---- me ----

func TestMe(t *testing.T) {
	svc, repo := registered(t)

	p, err := svc.Me(context.Background(), 1)
	if err != nil || p.User.Email != "budi@example.com" || p.Posko.ID != 1 {
		t.Fatalf("Me: %+v, %v", p, err)
	}

	if _, err := svc.Me(context.Background(), 999); !errors.Is(err, ErrUnauthorized) {
		t.Errorf("user tidak ada: diharapkan ErrUnauthorized, dapat %v", err)
	}

	repo.users[1].Status = StatusRejected
	if _, err := svc.Me(context.Background(), 1); !errors.Is(err, ErrUnauthorized) {
		t.Errorf("akun ditolak: diharapkan ErrUnauthorized, dapat %v", err)
	}
}

// ---- normalisasi ----

func TestNormalizePhone(t *testing.T) {
	ok := map[string]string{
		"081234567890":      "6281234567890",
		"0812-3456-7890":    "6281234567890",
		"+62 812 3456 7890": "6281234567890",
		"6281234567890":     "6281234567890",
		"(0812) 3456.7890":  "6281234567890",
	}
	for in, want := range ok {
		if got, valid := normalizePhone(in); !valid || got != want {
			t.Errorf("normalizePhone(%q) = %q, %v; mau %q", in, got, valid, want)
		}
	}
	for _, in := range []string{"", "123", "abc", "0812abc3456", "+1 415 555 0100", "0062812345678", "08"} {
		if got, valid := normalizePhone(in); valid {
			t.Errorf("normalizePhone(%q) seharusnya ditolak, dapat %q", in, got)
		}
	}
}
