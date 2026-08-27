package engine

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"

	"eject-entr/internal/gas"
)

func LoadFile(path string) (Case, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Case{}, fmt.Errorf("engine: cannot read case file %s: %w", path, err)
	}
	c, err := Parse(data)
	if err != nil {
		return Case{}, fmt.Errorf("engine: %s: %w", path, err)
	}
	return c, nil
}

func Parse(data []byte) (Case, error) {
	var c Case
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&c); err != nil {
		return parseWithUnits(data)
	}
	var extra any
	if err := dec.Decode(&extra); err != nil && !errors.Is(err, io.EOF) {
		return Case{}, fmt.Errorf("engine: trailing data after case: %w", err)
	}
	return c, nil
}

func parseWithUnits(data []byte) (Case, error) {
	var legacy struct {
		Fluid     string                `json:"fluid,omitempty"`
		Gamma     float64               `json:"gamma,omitempty"`
		GasR      float64               `json:"gas_constant,omitempty"`
		Primary   PrimarySpecWithUnit   `json:"primary"`
		Secondary SecondarySpecWithUnit `json:"secondary"`
		Mixer     MixerSpec             `json:"mixer"`
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&legacy); err != nil {
		return Case{}, fmt.Errorf("engine: invalid case JSON: %w", err)
	}
	unit := string(legacy.Primary.PressureUnit)
	if unit == "" {
		unit = string(legacy.Secondary.PressureUnit)
	}
	if unit == "" {
		unit = "pa"
	}
	pp, err := gas.PressureToPascal(legacy.Primary.StagnationPressure, unit)
	if err != nil {
		return Case{}, err
	}
	sp, err := gas.PressureToPascal(legacy.Secondary.StagnationPressure, unit)
	if err != nil {
		return Case{}, err
	}
	return Case{
		Fluid: legacy.Fluid,
		Gamma: legacy.Gamma,
		GasR:  legacy.GasR,
		Primary: PrimarySpec{
			StagnationPressurePa:   pp,
			StagnationTemperatureK: legacy.Primary.StagnationTemp,
			ThroatAreaM2:           legacy.Primary.ThroatAreaM2,
		},
		Secondary: SecondarySpec{
			StagnationPressurePa:   sp,
			StagnationTemperatureK: legacy.Secondary.StagnationTemp,
		},
		Mixer: legacy.Mixer,
	}, nil
}

func (c Case) Clone() Case {
	return c
}
