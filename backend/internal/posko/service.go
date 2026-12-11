package posko

import (
	"context"
	"strings"

	"geotemu/backend/internal/platform"
)

// Batas panjang mengikuti ukuran kolom di migrasi.
const (
	maxNameLen    = 150
	maxAddressLen = 255
	maxStockLen   = 255
	joinTokenByte = 24 // 48 karakter heksadesimal, muat di VARCHAR(64)
)

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service { return &Service{repo: repo} }

// Mine membaca posko milik koordinator (poskoID berasal dari token).
func (s *Service) Mine(ctx context.Context, poskoID int64) (*Posko, error) {
	return s.repo.FindByID(ctx, poskoID)
}

// UpdateMine memvalidasi dan menerapkan perubahan parsial pada posko milik
// koordinator. Tidak ada parameter "posko mana": hanya poskoID dari token.
func (s *Service) UpdateMine(ctx context.Context, poskoID int64, in Patch) (*Posko, error) {
	f := map[string]string{}
	var out Patch

	if in.Name != nil {
		v := strings.TrimSpace(*in.Name)
		if m := platform.TextProblem(v, maxNameLen); m != "" {
			f["name"] = m
		} else {
			out.Name = &v
		}
	}
	if in.Address != nil {
		v := strings.TrimSpace(*in.Address)
		if m := platform.TextProblem(v, maxAddressLen); m != "" {
			f["address"] = m
		} else {
			out.Address = &v
		}
	}
	if in.Phone != nil {
		if p, ok := platform.NormalizePhone(*in.Phone); ok {
			out.Phone = &p
		} else {
			f["phone"] = "Nomor telepon tidak valid. Contoh: 081234567890."
		}
	}
	if in.OperationalStatus != nil {
		v := strings.TrimSpace(*in.OperationalStatus)
		if v != OperationalOpen && v != OperationalClosed {
			f["operational_status"] = "Harus \"open\" atau \"closed\"."
		} else {
			out.OperationalStatus = &v
		}
	}
	if in.StockNote != nil {
		v := strings.TrimSpace(*in.StockNote)
		if v != "" {
			if m := platform.TextProblem(v, maxStockLen); m != "" {
				f["stock_note"] = m
			}
		}
		if _, bad := f["stock_note"]; !bad {
			out.StockNote = &v // "" = dikosongkan
		}
	}

	// Lintang dan bujur hanya boleh diubah bersamaan, agar titik tidak
	// berpindah setengah-setengah.
	switch {
	case in.Lat != nil && in.Lng == nil:
		f["lng"] = "Lintang dan bujur harus dikirim bersamaan."
	case in.Lng != nil && in.Lat == nil:
		f["lat"] = "Lintang dan bujur harus dikirim bersamaan."
	case in.Lat != nil && in.Lng != nil:
		if m := platform.LatProblem(*in.Lat); m != "" {
			f["lat"] = m
		}
		if m := platform.LngProblem(*in.Lng); m != "" {
			f["lng"] = m
		}
		if _, bad := f["lat"]; !bad {
			if _, bad := f["lng"]; !bad {
				lat, lng := *in.Lat, *in.Lng
				out.Lat, out.Lng = &lat, &lng
			}
		}
	}

	if in.Name == nil && in.Address == nil && in.Phone == nil && in.OperationalStatus == nil &&
		in.StockNote == nil && in.Lat == nil && in.Lng == nil {
		f["body"] = "Tidak ada field yang diubah."
	}
	if len(f) > 0 {
		return nil, &ValidationError{Fields: f}
	}

	return s.repo.Update(ctx, poskoID, out)
}

// RegenerateJoinToken membuat join_token baru; token lama langsung tidak berlaku.
func (s *Service) RegenerateJoinToken(ctx context.Context, poskoID int64) (string, error) {
	tok, err := platform.RandomHex(joinTokenByte)
	if err != nil {
		return "", err
	}
	if err := s.repo.SetJoinToken(ctx, poskoID, tok); err != nil {
		return "", err
	}
	return tok, nil
}

// ListPublic dipakai endpoint tanpa login. Repository menjamin JoinToken tidak ikut.
func (s *Service) ListPublic(ctx context.Context, areaSlug string) ([]*Posko, error) {
	return s.repo.ListPublic(ctx, areaSlug)
}
