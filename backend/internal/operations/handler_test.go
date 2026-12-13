package operations

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"geotemu/backend/internal/platform"
)

func testRouter(t *testing.T) (*gin.Engine, *platform.TokenManager) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	tokens, err := platform.NewTokenManager(strings.Repeat("x", 32), time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	router := gin.New()
	NewHandler(nil, t.TempDir(), 2<<20).Routes(router.Group("/api"), tokens)
	return router, tokens
}

func issueTestToken(t *testing.T, tokens *platform.TokenManager, role string) string {
	t.Helper()
	token, _, err := tokens.Issue(1, 1, role)
	if err != nil {
		t.Fatal(err)
	}
	return token
}

func TestCoordinatorOperationsRequireCoordinatorRole(t *testing.T) {
	router, tokens := testRouter(t)
	volunteerToken := issueTestToken(t, tokens, platform.RoleVolunteer)

	for _, test := range []struct {
		name   string
		token  string
		status int
	}{
		{name: "unauthenticated", status: http.StatusUnauthorized},
		{name: "volunteer", token: volunteerToken, status: http.StatusForbidden},
	} {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, "/api/coordinator/incidents", nil)
			if test.token != "" {
				request.Header.Set("Authorization", "Bearer "+test.token)
			}
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)
			if response.Code != test.status {
				t.Fatalf("status = %d, want %d: %s", response.Code, test.status, response.Body)
			}
			if response.Header().Get("Cache-Control") != "no-store" {
				t.Fatalf("private response missing no-store header: %v", response.Header())
			}
		})
	}
}

func TestVolunteerAccessRoutesRequireVolunteerRole(t *testing.T) {
	router, tokens := testRouter(t)
	coordinatorToken := issueTestToken(t, tokens, platform.RoleCoordinator)

	for _, test := range []struct {
		name   string
		token  string
		status int
	}{
		{name: "unauthenticated", status: http.StatusUnauthorized},
		{name: "coordinator", token: coordinatorToken, status: http.StatusForbidden},
	} {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, "/api/volunteer/access-routes", nil)
			if test.token != "" {
				request.Header.Set("Authorization", "Bearer "+test.token)
			}
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)
			if response.Code != test.status {
				t.Fatalf("status = %d, want %d: %s", response.Code, test.status, response.Body)
			}
		})
	}
}

func TestPublicRoadReportsRejectInvalidAreaBeforeDatabase(t *testing.T) {
	router, _ := testRouter(t)
	request := httptest.NewRequest(http.MethodGet, "/api/road-reports?area=../secret", nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400: %s", response.Code, response.Body)
	}
}

func TestRoadReportRejectsNonImageUploadBeforeDatabase(t *testing.T) {
	router, tokens := testRouter(t)
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	fields := map[string]string{
		"location_name": "Jalan contoh",
		"lat":           "-8.1",
		"lng":           "113.9",
		"severity":      "moderate",
		"description":   "Perlu pemeriksaan",
	}
	for key, value := range fields {
		if err := writer.WriteField(key, value); err != nil {
			t.Fatal(err)
		}
	}
	file, err := writer.CreateFormFile("photo", "not-an-image.txt")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.Write([]byte("not an image")); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	request := httptest.NewRequest(http.MethodPost, "/api/volunteer/road-reports", &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	request.Header.Set("Authorization", "Bearer "+issueTestToken(t, tokens, platform.RoleVolunteer))
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400: %s", response.Code, response.Body)
	}
}

func TestParseReporterLocation(t *testing.T) {
	tests := []struct {
		name         string
		lat          string
		lng          string
		accuracy     string
		wantErr      bool
		wantGPS      bool
		wantAccuracy bool
	}{
		{name: "manual report without reporter GPS"},
		{name: "valid GPS", lat: "-8.1", lng: "113.9", accuracy: "12.5", wantGPS: true, wantAccuracy: true},
		{name: "missing longitude", lat: "-8.1", wantErr: true},
		{name: "out of range", lat: "-91", lng: "113.9", wantErr: true},
		{name: "accuracy without GPS", accuracy: "12", wantErr: true},
		{name: "invalid accuracy", lat: "-8.1", lng: "113.9", accuracy: "NaN", wantErr: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			lat, lng, accuracy, err := parseReporterLocation(test.lat, test.lng, test.accuracy)
			if (err != nil) != test.wantErr {
				t.Fatalf("parseReporterLocation() error = %v, wantErr %t", err, test.wantErr)
			}
			if test.wantErr {
				return
			}
			if (lat != nil && lng != nil) != test.wantGPS {
				t.Fatalf("GPS coordinates present = %t, want %t", lat != nil && lng != nil, test.wantGPS)
			}
			if (accuracy != nil) != test.wantAccuracy {
				t.Fatalf("accuracy present = %t, want %t", accuracy != nil, test.wantAccuracy)
			}
			if test.wantGPS && (*lat != -8.1 || *lng != 113.9) {
				t.Fatalf("coordinates = %v, %v; want -8.1, 113.9", *lat, *lng)
			}
			if test.wantAccuracy && *accuracy != 12.5 {
				t.Fatalf("accuracy = %v, want 12.5", *accuracy)
			}
		})
	}
}

func TestValidLineAndArea(t *testing.T) {
	if !validLine(json.RawMessage(`{"type":"LineString","coordinates":[[113.9,-8.1],[113.95,-8.12]]}`)) {
		t.Fatal("expected valid GeoJSON LineString")
	}
	if validLine(json.RawMessage(`{"type":"Point","coordinates":[113.9,-8.1]}`)) {
		t.Fatal("Point must not be accepted as route geometry")
	}
	if validArea("raung") == false || validArea("../secret") {
		t.Fatal("area slug validation failed")
	}
}

func TestValidTaskTransition(t *testing.T) {
	tests := []struct {
		current string
		next    string
		want    bool
	}{
		{current: "invited", next: "accepted", want: true},
		{current: "accepted", next: "in_progress", want: true},
		{current: "in_progress", next: "done", want: true},
		{current: "accepted", next: "done", want: false},
		{current: "released", next: "accepted", want: false},
	}
	for _, test := range tests {
		if got := validTaskTransition(test.current, test.next); got != test.want {
			t.Errorf("validTaskTransition(%q, %q) = %t, want %t", test.current, test.next, got, test.want)
		}
	}
}
