package volunteer

import (
	"context"
	"errors"
	"os"
	"sync"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"geotemu/backend/internal/platform"
	"geotemu/backend/internal/user"
)

type itEnv struct {
	ctx   context.Context
	db    *gorm.DB
	vol   *Service
	users *user.Service
	repo  Repository
}

func newITEnv(t *testing.T) *itEnv {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL belum diisi")
	}
	db, err := gorm.Open(postgres.Open(url), &gorm.Config{Logger: logger.Discard})
	if err != nil {
		t.Fatalf("koneksi database: %v", err)
	}
	tokens, err := platform.NewTokenManager("0123456789abcdef0123456789abcdef", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	users, err := user.NewService(user.NewRepository(db), tokens, user.Options{BcryptCost: bcrypt.MinCost})
	if err != nil {
		t.Fatal(err)
	}
	repo := NewRepository(db)
	return &itEnv{
		ctx: context.Background(), db: db, users: users, repo: repo,
		vol: NewService(repo, Options{BcryptCost: bcrypt.MinCost}),
	}
}

// posko membuat posko + koordinator lewat modul user, dan menghapusnya
// (beserta semua akun di dalamnya, ON DELETE CASCADE) saat tes selesai.
func (e *itEnv) posko(t *testing.T, label string) (*user.Session, string) {
	t.Helper()
	suffix, _ := platform.RandomHex(4)
	lat, lng := -8.1, 113.9
	sess, err := e.users.RegisterCoordinator(e.ctx, user.RegisterCoordinatorInput{
		Name: "Koordinator " + label, Email: "koord-" + label + "-" + suffix + "@example.com",
		Phone: "081234567890", Password: "rahasia-123", Area: "raung",
		Posko: user.PoskoInput{Name: "Posko " + label + " " + suffix, Address: "Jl. Tes", Lat: &lat, Lng: &lng},
	})
	if err != nil {
		t.Fatalf("RegisterCoordinator: %v", err)
	}
	t.Cleanup(func() { e.db.Exec("DELETE FROM poskos WHERE id = ?", sess.Posko.ID) })
	return sess, sess.Posko.JoinToken
}

func (e *itEnv) daftar(t *testing.T, token, email, skill string) *Volunteer {
	t.Helper()
	reg, err := e.vol.Register(e.ctx, RegisterInput{
		JoinToken: token, Name: "Relawan Tes", Email: email,
		Phone: "081234567891", Password: "rahasia-123", Skill: skill,
	})
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	return reg.Volunteer
}

type dbUser struct {
	Role, Status, PasswordHash string
	Skill, AssignedRole        *string
	PoskoID                    int64
}

func (e *itEnv) row(t *testing.T, id int64) dbUser {
	t.Helper()
	var r dbUser
	if err := e.db.Raw(`SELECT role, status, password_hash, skill, assigned_role, posko_id FROM users WHERE id = ?`, id).Scan(&r).Error; err != nil {
		t.Fatal(err)
	}
	return r
}

func TestIntegration_AlurVerifikasiRelawan(t *testing.T) {
	e := newITEnv(t)
	coordA, tokenA := e.posko(t, "A")
	coordB, _ := e.posko(t, "B")
	sfx, _ := platform.RandomHex(4)
	email := "siti-" + sfx + "@example.com"

	// 1. daftar -> pending, role volunteer, posko dari join_token, sandi di-hash
	v := e.daftar(t, tokenA, email, SkillMedical)
	r := e.row(t, v.ID)
	if r.Role != "volunteer" || r.Status != StatusPending || r.PoskoID != coordA.Posko.ID {
		t.Fatalf("baris relawan salah: %+v", r)
	}
	if r.AssignedRole != nil || r.Skill == nil || *r.Skill != SkillMedical {
		t.Errorf("keahlian tersimpan, peran belum ditetapkan: %+v", r)
	}
	if r.PasswordHash == "rahasia-123" || bcrypt.CompareHashAndPassword([]byte(r.PasswordHash), []byte("rahasia-123")) != nil {
		t.Error("kata sandi harus tersimpan sebagai hash bcrypt")
	}

	// 2. email sama (beda huruf besar) ditolak oleh unique index
	_, err := e.vol.Register(e.ctx, RegisterInput{
		JoinToken: tokenA, Name: "Dobel", Email: "SITI-" + sfx + "@Example.com",
		Phone: "081234567892", Password: "rahasia-123", Skill: SkillKitchen,
	})
	if !errors.Is(err, ErrEmailTaken) {
		t.Errorf("email dobel: diharapkan ErrEmailTaken, dapat %v", err)
	}

	// 3. SELESAI KALAU: relawan pending tidak bisa login
	if _, err := e.users.Login(e.ctx, email, "rahasia-123"); !errors.Is(err, user.ErrAccountPending) {
		t.Fatalf("login relawan pending: diharapkan ErrAccountPending, dapat %v", err)
	}

	// 4. daftar pendaftar: hanya relawan posko A (koordinator tidak ikut)
	list, err := e.vol.List(e.ctx, coordA.Posko.ID, StatusPending)
	if err != nil || len(list) != 1 || list[0].ID != v.ID || list[0].Status != StatusPending {
		t.Fatalf("daftar pending posko A salah: %v %+v", err, list)
	}
	if other, _ := e.vol.List(e.ctx, coordB.Posko.ID, ""); len(other) != 0 {
		t.Errorf("posko B tidak boleh melihat relawan posko A: %+v", other)
	}

	// 5. koordinator posko B tidak bisa memproses relawan posko A
	if _, err := e.vol.Approve(e.ctx, coordB.Posko.ID, v.ID, ""); !errors.Is(err, ErrNotFound) {
		t.Errorf("approve lintas posko: diharapkan ErrNotFound, dapat %v", err)
	}
	if _, err := e.vol.Reject(e.ctx, coordB.Posko.ID, v.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("reject lintas posko: diharapkan ErrNotFound, dapat %v", err)
	}
	// id koordinator sendiri bukan relawan -> tidak bisa di-approve/reject
	if _, err := e.vol.Reject(e.ctx, coordA.Posko.ID, coordA.User.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("reject akun koordinator: diharapkan ErrNotFound, dapat %v", err)
	}
	if e.row(t, v.ID).Status != StatusPending || e.row(t, coordA.User.ID).Status != StatusVerified {
		t.Fatal("status tidak boleh berubah oleh percobaan di atas")
	}

	// 6. setujui (peran default = keahlian) -> sekarang bisa login sebagai relawan
	ok, err := e.vol.Approve(e.ctx, coordA.Posko.ID, v.ID, "")
	if err != nil || ok.Status != StatusVerified || ok.AssignedRole != SkillMedical {
		t.Fatalf("approve: %v %+v", err, ok)
	}
	sess, err := e.users.Login(e.ctx, email, "rahasia-123")
	if err != nil {
		t.Fatalf("login setelah disetujui: %v", err)
	}
	if sess.User.Role != platform.RoleVolunteer || sess.Posko.ID != coordA.Posko.ID {
		t.Errorf("sesi relawan salah: %+v", sess.User)
	}
	if _, err := e.users.Me(e.ctx, sess.User.ID); err != nil {
		t.Errorf("/me relawan: %v", err)
	}

	// 7. sudah diproses -> tidak bisa diubah lagi
	if _, err := e.vol.Approve(e.ctx, coordA.Posko.ID, v.ID, ""); !errors.Is(err, ErrNotPending) {
		t.Errorf("approve ulang: %v", err)
	}
	if _, err := e.vol.Reject(e.ctx, coordA.Posko.ID, v.ID); !errors.Is(err, ErrNotPending) {
		t.Errorf("reject setelah approve: %v", err)
	}
}

func TestIntegration_TolakDanPeranKoordinator(t *testing.T) {
	e := newITEnv(t)
	coord, token := e.posko(t, "T")
	sfx, _ := platform.RandomHex(4)

	// peran dari koordinator menimpa keahlian pilihan relawan
	a := e.daftar(t, token, "a-"+sfx+"@example.com", SkillKitchen)
	got, err := e.vol.Approve(e.ctx, coord.Posko.ID, a.ID, SkillFieldAssessment)
	if err != nil || got.AssignedRole != SkillFieldAssessment || got.Skill != SkillKitchen {
		t.Fatalf("approve dengan peran: %v %+v", err, got)
	}

	// tolak -> rejected, tanpa peran, tetap tidak bisa login
	b := e.daftar(t, token, "b-"+sfx+"@example.com", SkillLogistics)
	rej, err := e.vol.Reject(e.ctx, coord.Posko.ID, b.ID)
	if err != nil || rej.Status != StatusRejected || rej.AssignedRole != "" {
		t.Fatalf("reject: %v %+v", err, rej)
	}
	if r := e.row(t, b.ID); r.AssignedRole != nil {
		t.Errorf("assigned_role harus NULL setelah ditolak: %v", *r.AssignedRole)
	}
	if _, err := e.users.Login(e.ctx, "b-"+sfx+"@example.com", "rahasia-123"); !errors.Is(err, user.ErrAccountRejected) {
		t.Errorf("login relawan ditolak: diharapkan ErrAccountRejected, dapat %v", err)
	}
	if _, err := e.vol.Approve(e.ctx, coord.Posko.ID, b.ID, ""); !errors.Is(err, ErrNotPending) {
		t.Errorf("approve setelah ditolak: %v", err)
	}

	// filter status
	for status, want := range map[string]int{StatusVerified: 1, StatusRejected: 1, StatusPending: 0, "": 2} {
		list, err := e.vol.List(e.ctx, coord.Posko.ID, status)
		if err != nil || len(list) != want {
			t.Errorf("List(%q): %v, diharapkan %d, dapat %d", status, err, want, len(list))
		}
	}
}

func TestIntegration_JoinTokenLamaTidakBerlaku(t *testing.T) {
	e := newITEnv(t)
	coord, oldToken := e.posko(t, "J")
	sfx, _ := platform.RandomHex(4)

	newToken, _ := platform.RandomHex(24)
	if err := e.db.Exec("UPDATE poskos SET join_token = ? WHERE id = ?", newToken, coord.Posko.ID).Error; err != nil {
		t.Fatal(err)
	}
	_, err := e.vol.Register(e.ctx, RegisterInput{
		JoinToken: oldToken, Name: "Relawan Lama", Email: "lama-" + sfx + "@example.com",
		Phone: "081234567890", Password: "rahasia-123", Skill: SkillLogistics,
	})
	if !errors.Is(err, ErrInvalidJoinToken) {
		t.Errorf("token lama: diharapkan ErrInvalidJoinToken, dapat %v", err)
	}
	e.daftar(t, newToken, "baru-"+sfx+"@example.com", SkillLogistics)
}

// Dua koordinator menekan "setujui" dan "tolak" pada saat yang sama: tepat satu
// yang berhasil, yang lain ErrNotPending. Status akhir konsisten dengan pemenang.
func TestIntegration_KeputusanBersamaanHanyaSatuYangMenang(t *testing.T) {
	e := newITEnv(t)
	coord, token := e.posko(t, "R")
	sfx, _ := platform.RandomHex(4)

	for i := 0; i < 20; i++ {
		v := e.daftar(t, token, "race-"+sfx+"-"+string(rune('a'+i))+"@example.com", SkillLogistics)
		var wg sync.WaitGroup
		results := make([]error, 2)
		wg.Add(2)
		go func() {
			defer wg.Done()
			_, results[0] = e.repo.Decide(e.ctx, coord.Posko.ID, v.ID, StatusVerified, SkillLogistics)
		}()
		go func() {
			defer wg.Done()
			_, results[1] = e.repo.Decide(e.ctx, coord.Posko.ID, v.ID, StatusRejected, "")
		}()
		wg.Wait()

		wins := 0
		for _, err := range results {
			switch {
			case err == nil:
				wins++
			case !errors.Is(err, ErrNotPending):
				t.Fatalf("putaran %d: error tak terduga %v", i, err)
			}
		}
		if wins != 1 {
			t.Fatalf("putaran %d: tepat 1 pemenang diharapkan, dapat %d (%v)", i, wins, results)
		}
		final := e.row(t, v.ID)
		if (results[0] == nil) != (final.Status == StatusVerified) {
			t.Fatalf("putaran %d: status akhir %q tidak cocok dengan pemenang %v", i, final.Status, results)
		}
	}
}
