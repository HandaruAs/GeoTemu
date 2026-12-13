package routing

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
)

func lahar(share float64) *exposure {
	return &exposure{Layers: []hazardLayer{{HazardKey: "lahar", InsideShare: share}}}
}

func names(routes []route) []string {
	result := make([]string, len(routes))
	for i, candidate := range routes {
		result[i] = candidate.Name
	}
	return result
}

func TestHigherLaharShareRanksLast(t *testing.T) {
	routes := []route{
		{Name: "pendek", KM: 3, Exposure: lahar(0.30)},
		{Name: "jauh", KM: 12, Exposure: lahar(0.02)},
	}
	slices.SortStableFunc(routes, byExposure)
	if want := []string{"jauh", "pendek"}; !slices.Equal(names(routes), want) {
		t.Fatalf("urutan salah: %v", names(routes))
	}
}

func TestSameLaharBucketOrdersByDistance(t *testing.T) {
	routes := []route{
		{Name: "jauh", KM: 12, Exposure: lahar(0.01)},
		{Name: "dekat", KM: 3, Exposure: lahar(0.04)},
	}
	slices.SortStableFunc(routes, byExposure)
	if want := []string{"dekat", "jauh"}; !slices.Equal(names(routes), want) {
		t.Fatalf("urutan salah: %v", names(routes))
	}
}

func TestUnknownExposureOrdersByDistance(t *testing.T) {
	routes := []route{
		{Name: "jauh", KM: 12},
		{Name: "dekat", KM: 3},
	}
	slices.SortStableFunc(routes, byExposure)
	if want := []string{"dekat", "jauh"}; !slices.Equal(names(routes), want) {
		t.Fatalf("urutan salah: %v", names(routes))
	}
}

func TestExposureFillsRoutesFromService(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/route-exposure" {
			t.Errorf("jalur permintaan salah: %s", r.URL.Path)
		}
		var payload struct {
			Area   string `json:"area"`
			Routes []struct {
				Line [][2]float64 `json:"line"`
			} `json:"routes"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Errorf("payload tidak terbaca: %v", err)
		}
		if payload.Area != "semeru" || len(payload.Routes) != 1 || len(payload.Routes[0].Line) != 2 {
			t.Errorf("payload tidak sesuai: %+v", payload)
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"calibrated":false,"exposures":[{"area":"semeru","length_m":100,`+
			`"layers":[{"hazard_key":"lahar","inside_share":0.2}]}]}`)
	}))
	defer server.Close()

	h := handler{client: server.Client(), url: server.URL}
	routes := []route{{Line: [][2]float64{{-8.1, 112.9}, {-8.2, 113.0}}}}
	h.exposure(context.Background(), "semeru", routes)
	if routes[0].Exposure == nil || len(routes[0].Exposure.Layers) != 1 {
		t.Fatalf("paparan tidak terisi: %+v", routes[0].Exposure)
	}
	if share := routes[0].Exposure.Layers[0].InsideShare; share != 0.2 {
		t.Fatalf("porsi lahar salah: %v", share)
	}
}

func TestExposureFailureLeavesRoutesWithoutExposure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer server.Close()

	h := handler{client: server.Client(), url: server.URL}
	routes := []route{{Line: [][2]float64{{-8.1, 112.9}, {-8.2, 113.0}}}}
	h.exposure(context.Background(), "semeru", routes)
	if routes[0].Exposure != nil {
		t.Fatalf("paparan seharusnya kosong saat layanan gagal: %+v", routes[0].Exposure)
	}
}
