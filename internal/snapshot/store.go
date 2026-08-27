package snapshot

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"eject-entr/internal/engine"
)

type CaseFile struct {
	Version int         `json:"version"`
	Case    engine.Case `json:"case"`
}

type ResultFile struct {
	Version          int     `json:"version"`
	Fluid            string  `json:"fluid"`
	EntrainmentRatio float64 `json:"entrainment_ratio"`
	MixMach          float64 `json:"mix_mach"`
	PrimaryChoked    bool    `json:"primary_choked"`
	SecondaryChoked  bool    `json:"secondary_choked"`
	PrimaryMass      float64 `json:"primary_mass_kg_s"`
	SecondaryMass    float64 `json:"secondary_mass_kg_s"`
	MixPressure      float64 `json:"mix_pressure_pa"`
	AreaRatio        float64 `json:"area_ratio"`
	Iterations       int     `json:"iterations"`
	Residual         float64 `json:"residual"`
}

const currentVersion = 1

func SaveCase(path string, c engine.Case) error {
	if err := engine.Validate(c); err != nil {
		return err
	}
	cf := CaseFile{Version: currentVersion, Case: c}
	return writeJSON(path, cf)
}

func LoadCase(path string) (engine.Case, error) {
	var cf CaseFile
	if err := readJSON(path, &cf); err != nil {
		return engine.Case{}, err
	}
	if cf.Version != currentVersion {
		return engine.Case{}, errors.New("snapshot: unsupported case file version")
	}
	if err := engine.Validate(cf.Case); err != nil {
		return engine.Case{}, err
	}
	return cf.Case, nil
}

func SaveResult(path string, res engine.Result) error {
	rf := ResultFile{
		Version:          currentVersion,
		Fluid:            res.Fluid,
		EntrainmentRatio: res.EntrainmentRatio,
		MixMach:          res.MixMach,
		PrimaryChoked:    res.PrimaryChoked,
		SecondaryChoked:  res.SecondaryChoked,
		PrimaryMass:      res.PrimaryMass,
		SecondaryMass:    res.SecondaryMass,
		MixPressure:      res.MixPressure,
		AreaRatio:        res.AreaRatio,
		Iterations:       res.Iterations,
		Residual:         res.Residual,
	}
	return writeJSON(path, rf)
}

func LoadResult(path string) (ResultFile, error) {
	var rf ResultFile
	if err := readJSON(path, &rf); err != nil {
		return ResultFile{}, err
	}
	if rf.Version != currentVersion {
		return ResultFile{}, errors.New("snapshot: unsupported result file version")
	}
	return rf, nil
}

func RoundTrip(dir string, c engine.Case) (engine.Result, error) {
	casePath := filepath.Join(dir, "case.json")
	resultPath := filepath.Join(dir, "result.json")
	if err := SaveCase(casePath, c); err != nil {
		return engine.Result{}, err
	}
	loaded, err := LoadCase(casePath)
	if err != nil {
		return engine.Result{}, err
	}
	res, err := engine.Evaluate(loaded)
	if err != nil {
		return engine.Result{}, err
	}
	if err := SaveResult(resultPath, res); err != nil {
		return engine.Result{}, err
	}
	rf, err := LoadResult(resultPath)
	if err != nil {
		return engine.Result{}, err
	}
	if rf.EntrainmentRatio != res.EntrainmentRatio {
		return engine.Result{}, errors.New("snapshot: result round-trip omega mismatch")
	}
	if rf.MixMach != res.MixMach {
		return engine.Result{}, errors.New("snapshot: result round-trip Mach mismatch")
	}
	return res, nil
}

func writeJSON(path string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func readJSON(path string, v any) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	dec := json.NewDecoder(f)
	dec.DisallowUnknownFields()
	return dec.Decode(v)
}

func TruncateCorrupt(path string, keep int) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if keep < 0 {
		keep = 0
	}
	if keep > len(data) {
		keep = len(data)
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data[:keep], 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
