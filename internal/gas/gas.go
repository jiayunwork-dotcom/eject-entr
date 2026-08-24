package gas

import (
	"fmt"
	"math"
)

// Gas describes a calorically perfect gas. The ratio of specific heats and
// the specific gas constant fully define the thermodynamic state changes
// used by the isentropic relations in this package.
type Gas struct {
	// Name is a short identifier such as "air" or "helium". It is only
	// used for reporting and carries no numerical weight.
	Name string
	// Gamma is the ratio of specific heats cp/cv.
	Gamma float64
	// R is the specific gas constant in J/(kg*K).
	R float64
}

// Air returns the standard dry air model at room conditions.
func Air() Gas {
	return Gas{Name: "air", Gamma: 1.4, R: 287.0}
}

// Helium returns the monatomic helium model.
func Helium() Gas {
	return Gas{Name: "helium", Gamma: 1.667, R: 2077.1}
}

// New builds a gas descriptor from explicit values.
func New(name string, gamma, r float64) Gas {
	return Gas{Name: name, Gamma: gamma, R: r}
}

// Cp returns the constant-pressure specific heat cp = gamma*R/(gamma-1).
func (g Gas) Cp() float64 {
	return g.Gamma * g.R / (g.Gamma - 1.0)
}

// Cv returns the constant-volume specific heat cv = R/(gamma-1).
func (g Gas) Cv() float64 {
	return g.R / (g.Gamma - 1.0)
}

// Validate checks that the gas descriptor is usable for flow computation.
// A zero or negative gamma, or a non-positive gas constant, would corrupt
// every downstream calculation, so they are rejected up front.
func (g Gas) Validate() error {
	if g.Gamma <= 1.0 {
		return fmt.Errorf("gas: ratio of specific heats must be greater than 1, got %g", g.Gamma)
	}
	if g.R <= 0 {
		return fmt.Errorf("gas: specific gas constant must be positive, got %g", g.R)
	}
	return nil
}

// SoundSpeed returns the local speed of sound a = sqrt(gamma*R*T).
func (g Gas) SoundSpeed(temp float64) float64 {
	return sqrtf(g.Gamma * g.R * temp)
}

// CriticalPressureRatio returns the stagnation-to-static pressure ratio at
// which a stream chokes, that is (2/(gamma+1))^(gamma/(gamma-1)).
func (g Gas) CriticalPressureRatio() float64 {
	return powf(2.0/(g.Gamma+1.0), g.Gamma/(g.Gamma-1.0))
}

// CriticalTemperatureRatio returns T*/T0 at the throat, 2/(gamma+1).
func (g Gas) CriticalTemperatureRatio() float64 {
	return 2.0 / (g.Gamma + 1.0)
}

// CriticalDensityRatio returns rho*/rho0 at the throat,
// (2/(gamma+1))^(1/(gamma-1)).
func (g Gas) CriticalDensityRatio() float64 {
	return powf(2.0/(g.Gamma+1.0), 1.0/(g.Gamma-1.0))
}

// CriticalVelocity returns the throat velocity for a given stagnation
// temperature. The flow reaches the local speed of sound at the throat,
// so the velocity equals sqrt(2*cp*T0*(gamma-1)/(gamma+1)).
func (g Gas) CriticalVelocity(stagTemp float64) float64 {
	return sqrtf(2.0*g.Cp()*stagTemp*(g.Gamma-1.0) / (g.Gamma + 1.0))
}

// ChokedFlux returns the mass flux per unit area at the throat for a choked
// stream:
//
//	m/A = p0 * sqrt(gamma/(R*T0)) * (2/(gamma+1))^((gamma+1)/(2*(gamma-1)))
//
// It is used to bound the primary nozzle flow and the secondary inlet flow
// once either stream is operating at a pressure ratio beyond the critical
// value.
func (g Gas) ChokedFlux(stagPressure, stagTemp float64) float64 {
	base := sqrtf(g.Gamma / (g.R * stagTemp))
	cr := powf(2.0/(g.Gamma+1.0), (g.Gamma+1.0)/(2.0*(g.Gamma-1.0)))
	return stagPressure * base * cr
}

func sqrtf(v float64) float64 {
	if v < 0 {
		return 0
	}
	return math.Sqrt(v)
}

func powf(base, exp float64) float64 {
	return math.Pow(base, exp)
}
