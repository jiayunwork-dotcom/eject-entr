package gas

import (
	"math"
	"strconv"
)

// PressureRatioToMach returns the Mach number that corresponds to a given
// stagnation-to-static pressure ratio for isentropic flow:
//
//	p/p0 = (1 + (gamma-1)/2 * M^2)^(-gamma/(gamma-1))
//
// The static pressure must be strictly positive and lower than the
// stagnation pressure; otherwise the result is not a physical Mach number.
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

// MachToPressureRatio is the inverse of PressureRatioToMach.
func (g Gas) MachToPressureRatio(mach float64) float64 {
	if mach < 0 {
		return math.NaN()
	}
	return math.Pow(1.0+(g.Gamma-1.0)/2.0*mach*mach, -g.Gamma/(g.Gamma-1.0))
}

// MachToTemperatureRatio returns T/T0 from the Mach number.
func (g Gas) MachToTemperatureRatio(mach float64) float64 {
	return 1.0 / (1.0 + (g.Gamma-1.0)/2.0*mach*mach)
}

// TemperatureRatioToMach returns the Mach number implied by a given
// static-to-stagnation temperature ratio.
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

// IsentropicTempRatio returns T/T0 = (p/p0)^((gamma-1)/gamma) for an
// isentropic expansion or compression between two pressures.
func (g Gas) IsentropicTempRatio(pOverP0 float64) float64 {
	return math.Pow(pOverP0, (g.Gamma-1.0)/g.Gamma)
}

// IsentropicDensityRatio returns rho/rho0 = (p/p0)^(1/gamma).
func (g Gas) IsentropicDensityRatio(pOverP0 float64) float64 {
	return math.Pow(pOverP0, 1.0/g.Gamma)
}

// MachDomainError reports a ratio that cannot map to a real Mach number.
type MachDomainError struct {
	PressureRatio   float64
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
