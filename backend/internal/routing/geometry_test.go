package routing

import "testing"

func TestClosureBetweenVerticesExcludesRoute(t *testing.T) {
	candidates := demoRoutes()
	closed := []point{{-8.126, 113.982}}
	if checkClosures(&candidates[0], closed) {
		t.Fatal("Jalur Timur melintasi titik penutupan di antara dua simpul")
	}
	if !checkClosures(&candidates[1], closed) {
		t.Fatal("Jalur Barat seharusnya tetap tersedia")
	}
}

func TestParseLineUsesLeafletCoordinateOrder(t *testing.T) {
	line := parseLine(`{"type":"LineString","coordinates":[[113.98,-8.125],[113.984,-8.127]]}`)
	if len(line) != 2 || line[0] != ([2]float64{-8.125, 113.98}) {
		t.Fatalf("urutan koordinat salah: %v", line)
	}
}
