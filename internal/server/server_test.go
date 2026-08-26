package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const sampleCase = `{
  "fluid": "air",
  "primary": {
    "stagnation_pressure_pa": 400000,
    "stagnation_temperature_k": 400,
    "throat_area_m2": 0.0005
  },
  "secondary": {
    "stagnation_pressure_pa": 101325,
    "stagnation_temperature_k": 300
  },
  "mixer": {
    "area_m2": 0.0015
  }
}`

func TestHealthEndpoint(t *testing.T) {
	mux := New()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("code=%d", rr.Code)
	}
	var body map[string]string
	if err := json.NewDecoder(rr.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body["status"] != "ok" {
		t.Fatalf("%v", body)
	}
}

func TestRatioEndpoint(t *testing.T) {
	mux := New()
	req := httptest.NewRequest(http.MethodPost, "/api/ratio", strings.NewReader(sampleCase))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String())
	}
	var resp ratioResponse
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatal(err)
	}
	if resp.EntrainmentRatio < 0.2 || resp.EntrainmentRatio > 2.0 {
		t.Fatalf("omega=%v", resp.EntrainmentRatio)
	}
	if resp.MixMach <= 0 {
		t.Fatalf("mach=%v", resp.MixMach)
	}
}

func TestRatioBadMethod(t *testing.T) {
	mux := New()
	req := httptest.NewRequest(http.MethodGet, "/api/ratio", nil)
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusMethodNotAllowed {
		t.Fatalf("code=%d", rr.Code)
	}
}

func TestTrendsEndpoint(t *testing.T) {
	mux := New()
	body := `{"case":` + sampleCase + `,"kind":"primary","factor":1.1}`
	req := httptest.NewRequest(http.MethodPost, "/api/trends", strings.NewReader(body))
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String())
	}
	var resp trendResponse
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatal(err)
	}
	if resp.Before <= 0 || resp.After <= 0 {
		t.Fatalf("before=%v after=%v", resp.Before, resp.After)
	}
}

func TestSweepEndpoint(t *testing.T) {
	mux := New()
	body := `{"case":` + sampleCase + `,"variable":"primary_pressure","min_factor":0.9,"max_factor":1.1,"steps":5}`
	req := httptest.NewRequest(http.MethodPost, "/api/sweep", strings.NewReader(body))
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String())
	}
	var resp sweepResponse
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatal(err)
	}
	if len(resp.Points) != 5 {
		t.Fatalf("points=%d", len(resp.Points))
	}
}
