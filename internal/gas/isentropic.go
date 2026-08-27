package gas

import (
	"math"
	"strconv"
)

func (g Gas) PressureRatioToMach(pOverP0 float64) (float64, error) {
	if pOverP0 <= 0 || pOverP0 > 1.0 {
		return 0, &MachDomainError{PressureRatio: pOverP0}
	}
	term := math.Pow(pOverP0, (1.0-g.Gamma)/g.Gamma)
	mach := math.Sqrt((2.0 / (g.Gamma - 1.0)) * (term - 1.0))
	if math.IsNaN(mach) {
		return 0, &MachDomainError{PressureRatio: pOverP0}
	}
	return mach, nil
}

func (g Gas) MachToPressureRatio(mach float64) float64 {
	if mach < 0 {
		return math.NaN()
	}
	return math.Pow(1.0+(g.Gamma-1.0)/2.0*mach*mach, -g.Gamma/(g.Gamma-1.0))
}

func (g Gas) MachToTemperatureRatio(mach float64) float64 {
	return 1.0 / (1.0 + (g.Gamma-1.0)/2.0*mach*mach)
}

func (g Gas) TemperatureRatioToMach(tOverT0 float64) (float64, error) {
	if tOverT0 <= 0 || tOverT0 > 1.0 {
		return 0, &MachDomainError{TemperatureRatio: tOverT0}
	}
	mach := math.Sqrt((2.0 / (g.Gamma - 1.0)) * (1.0/tOverT0 - 1.0))
	if math.IsNaN(mach) {
		return 0, &MachDomainError{TemperatureRatio: tOverT0}
	}
	return mach, nil
}

func (g Gas) IsentropicTempRatio(pOverP0 float64) float64 {
	return math.Pow(pOverP0, (g.Gamma-1.0)/g.Gamma)
}

func (g Gas) IsentropicDensityRatio(pOverP0 float64) float64 {
	return math.Pow(pOverP0, 1.0/g.Gamma)
}

type MachDomainError struct {
	PressureRatio    float64
	TemperatureRatio float64
}

func (e *MachDomainError) Error() string {
	if e.PressureRatio != 0 {
		return "gas: static/stagnation pressure ratio " + ftoa(e.PressureRatio) +
			" outside the physical range (0,1]"
	}
	return "gas: static/stagnation temperature ratio " + ftoa(e.TemperatureRatio) +
		" outside the physical range (0,1]"
}

func ftoa(v float64) string {
	return strconv.FormatFloat(v, 'g', -1, 64)
}

func strconvFormat(v float64) string {
	return ftoa(v)
}
