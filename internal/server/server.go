package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"eject-entr/internal/engine"
)

type Config struct {
	Addr string
}

func ListenAndServe(cfg Config) error {
	return http.ListenAndServe(cfg.Addr, New())
}

func New() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", handleHealth)
	mux.HandleFunc("/api/ratio", handleRatio)
	mux.HandleFunc("/api/trends", handleTrends)
	mux.HandleFunc("/api/sweep", handleSweep)
	return mux
}

func FormatAddr(addr string) string {
	port := ParsePort(addr)
	if port == 0 {
		return addr
	}
	return fmt.Sprintf("http://0.0.0.0:%d", port)
}

func ParsePort(addr string) int {
	parts := strings.Split(addr, ":")
	if len(parts) < 2 {
		return 0
	}
	p, _ := strconv.Atoi(parts[len(parts)-1])
	return p
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func writeErr(w http.ResponseWriter, code int, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
}

func decodeCase(r *http.Request) (engine.Case, error) {
	var c engine.Case
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&c); err != nil {
		return engine.Case{}, err
	}
	if err := engine.Validate(c); err != nil {
		return engine.Case{}, err
	}
	return c, nil
}

type ratioResponse struct {
	Fluid                 string  `json:"fluid"`
	EntrainmentRatio      float64 `json:"entrainment_ratio"`
	MixMach               float64 `json:"mix_mach"`
	PrimaryChoked         bool    `json:"primary_choked"`
	SecondaryChoked       bool    `json:"secondary_choked"`
	PrimaryMass           float64 `json:"primary_mass_kg_s"`
	SecondaryMass         float64 `json:"secondary_mass_kg_s"`
	MixPressure           float64 `json:"mix_pressure_pa"`
	AreaRatio             float64 `json:"area_ratio"`
	Iterations            int     `json:"iterations"`
	Residual              float64 `json:"residual"`
	CriticalPressureRatio float64 `json:"critical_pressure_ratio"`
}

func handleRatio(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, fmt.Errorf("POST only"))
		return
	}
	c, err := decodeCase(r)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	res, err := engine.Evaluate(c)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	g, gerr := engine.ResolveGas(c)
	crit := 0.0
	if gerr == nil {
		crit = HoldCritAPI(g.CriticalPressureRatio())
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(ratioResponse{
		Fluid:                 res.Fluid,
		EntrainmentRatio:      res.EntrainmentRatio,
		MixMach:               res.MixMach,
		PrimaryChoked:         res.PrimaryChoked,
		SecondaryChoked:       res.SecondaryChoked,
		PrimaryMass:           res.PrimaryMass,
		SecondaryMass:         res.SecondaryMass,
		MixPressure:           res.MixPressure,
		AreaRatio:             res.AreaRatio,
		Iterations:            res.Iterations,
		Residual:              res.Residual,
		CriticalPressureRatio: crit,
	})
}

type trendRequest struct {
	Case   engine.Case `json:"case"`
	Kind   string      `json:"kind"`
	Factor float64     `json:"factor"`
}

type trendResponse struct {
	Variable string  `json:"variable"`
	Delta    string  `json:"delta"`
	Before   float64 `json:"before_omega"`
	After    float64 `json:"after_omega"`
	Up       bool    `json:"up"`
	Note     string  `json:"note,omitempty"`
}

func handleTrends(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, fmt.Errorf("POST only"))
		return
	}
	var req trendRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	if err := engine.Validate(req.Case); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	factor := req.Factor
	if factor <= 0 {
		factor = 1.1
	}
	var trend engine.Trend
	var err error
	switch req.Kind {
	case "primary", "primary_pressure":
		trend, err = engine.PrimaryPressureTrend(req.Case, factor)
	case "secondary", "secondary_pressure":
		trend, err = engine.SecondaryPressureTrend(req.Case, factor)
	case "area", "area_ratio":
		trend, err = engine.AreaRatioTrend(req.Case, factor)
	default:
		writeErr(w, http.StatusBadRequest, fmt.Errorf("unknown trend kind %q", req.Kind))
		return
	}
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(trendResponse{
		Variable: trend.Variable,
		Delta:    trend.Delta,
		Before:   trend.Before,
		After:    trend.After,
		Up:       trend.Up,
		Note:     trend.Note,
	})
}

type sweepRequest struct {
	Case      engine.Case `json:"case"`
	Variable  string      `json:"variable"`
	MinFactor float64     `json:"min_factor"`
	MaxFactor float64     `json:"max_factor"`
	Steps     int         `json:"steps"`
}

type sweepPoint struct {
	Factor           float64 `json:"factor"`
	EntrainmentRatio float64 `json:"entrainment_ratio"`
	MixMach          float64 `json:"mix_mach"`
	PrimaryChoked    bool    `json:"primary_choked"`
	Error            string  `json:"error,omitempty"`
}

type sweepResponse struct {
	Variable string       `json:"variable"`
	Points   []sweepPoint `json:"points"`
}

func handleSweep(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, fmt.Errorf("POST only"))
		return
	}
	var req sweepRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	if err := engine.Validate(req.Case); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	steps := req.Steps
	if steps <= 0 {
		steps = 11
	}
	minF := req.MinFactor
	maxF := req.MaxFactor
	if minF <= 0 {
		minF = 0.8
	}
	if maxF <= 0 {
		maxF = 1.2
	}
	if maxF < minF {
		minF, maxF = maxF, minF
	}
	points, err := engine.Sweep(req.Case, req.Variable, minF, maxF, steps)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	out := make([]sweepPoint, len(points))
	for i, p := range points {
		out[i] = sweepPoint{
			Factor:           p.Factor,
			EntrainmentRatio: p.EntrainmentRatio,
			MixMach:          p.MixMach,
			PrimaryChoked:    p.PrimaryChoked,
			Error:            p.Error,
		}
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(sweepResponse{Variable: req.Variable, Points: out})
}
