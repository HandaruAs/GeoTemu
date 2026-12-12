package magma

import "testing"

func TestExtractRadius(t *testing.T) {
	tests := []struct {
		name, text string
		meters     float64
	}{
		{"raung", "Tidak diperbolehkan mendekati pusat erupsi di kawah puncak dengan radius 3km dan menuruni kaldera.", 3000},
		{"semeru", "Tidak beraktivitas di sektor tenggara sejauh 13 km dari puncak. Tidak beraktivitas dalam radius 5 Km dari kawah/puncak Gunung Api Semeru.", 5000},
		{"decimal", "Dilarang beraktivitas dalam radius 1,5 kilometer dari kawah.", 1500},
		{"meters", "Dilarang mendekati puncak dalam radius 500 m.", 500},
		{"prevailing direction", "Dilarang beraktivitas dalam radius 5 km dari puncak ke arah tenggara.", 0},
		{"corridor", "Tidak beraktivitas di sektor tenggara sejauh 13 km dari puncak dan hingga 17 km sepanjang Besuk Kobokan.", 0},
		{"observation only", "Tidak teramati hujan abu dalam radius 5 km dari kawah.", 0},
		{"permission", "Kegiatan tidak dilarang dalam radius 5 km dari puncak.", 0},
		{"multiple radii", "Dilarang beraktivitas dalam radius 3 km dari kawah. Dilarang mendekati radius 5 km dari puncak.", 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual := extractRadius(tc.text, -8.108, 112.92)
			if tc.meters == 0 {
				if actual != nil {
					t.Fatalf("unexpected radius: %+v", actual)
				}
				return
			}
			if actual == nil || actual.Meters != tc.meters {
				t.Fatalf("radius = %+v, want %v m", actual, tc.meters)
			}
		})
	}
}
