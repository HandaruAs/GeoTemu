package magma

import (
	"context"
	"errors"
)

type Volcano struct {
	Code      string   `json:"ga_code"`
	Name      string   `json:"ga_nama_gapi"`
	District  string   `json:"ga_kab_gapi"`
	Province  string   `json:"ga_prov_gapi"`
	Elevation *float64 `json:"ga_elev_gapi"`
	Latitude  *float64 `json:"ga_lat_gapi"`
	Longitude *float64 `json:"ga_lon_gapi"`
	Level     int      `json:"ga_status"`
	Since     struct {
		Date string `json:"date"`
	} `json:"since"`
}

func (s *Service) refreshCatalog(ctx context.Context) error {
	var items []Volcano
	if err := s.client.Get(ctx, "/v2/volcano/list", nil, true, &items); err != nil {
		return err
	}
	if len(items) == 0 {
		return errors.New("katalog gunung MAGMA kosong")
	}
	s.catalog.Set(items, s.opt.Now())
	return nil
}
