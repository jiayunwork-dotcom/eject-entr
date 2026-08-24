package gas

import "math"

// MachSpan classifies a Mach number band used by the reporting layer.
type MachSpan int

const (
	// Subsonic means M < 0.8.
	Subsonic MachSpan = iota
	// Transonic means 0.8 <= M <= 1.2.
	Transonic
	// Supersonic means M > 1.2.
	Supersonic
)

// ClassifyMach returns the span of a Mach number.
func ClassifyMach(m float64) MachSpan {
	switch {
	case m < 0.8:
		return Subsonic
	case m <= 1.2:
		return Transonic
	default:
		return Supersonic
	}
}

// String implements fmt.Stringer.
func (s MachSpan) String() string {
	switch s {
	case Subsonic:
		return "subsonic"
	case Transonic:
		return "transonic"
	default:
		return "supersonic"
	}
}

// MachError estimates the relative error between the Mach number inferred
// from the pressure ratio and the Mach number inferred from the velocity.
// A mismatch indicates the expansion is not purely isentropic.
func (g Gas) MachError(pOverP0, v, temp float64) float64 {
	mFromP, err := g.PressureRatioToMach(pOverP0)
	if err != nil {
		return math.NaN()
	}
	mFromV := g.MachFromVelocity(v, temp)
	if mFromV < 0 {
		return math.NaN()
	}
	base := math.Max(math.Abs(mFromP), math.Abs(mFromV))
	if base < 1e-12 {
		return 0
	}
	return math.Abs(mFromP-mFromV) / base
}

// StagnationPressure recovers the stagnation pressure from static pressure
// and Mach number: p0 = p * (1 + (gamma-1)/2 M^2)^(gamma/(gamma-1)).
func (g Gas) StagnationPressure(pStatic, mach float64) float64 {
	return pStatic * math.Pow(1.0+(g.Gamma-1.0)/2.0*mach*mach, g.Gamma/(g.Gamma-1.0))
}

// StagnationTemp recovers the stagnation temperature from static
// temperature and Mach number.
func (g Gas) StagnationTemp(temp, mach float64) float64 {
	return temp * (1.0 + (g.Gamma-1.0)/2.0*mach*mach)
}

// StaticFromStagnation converts a stagnation quantity to the static one.
func (g Gas) StaticFromStagnation(p0, t0, mach float64) (p, t float64) {
	factor := 1.0 / (1.0 + (g.Gamma-1.0)/2.0*mach*mach)
	return p0 * math.Pow(factor, g.Gamma/(g.Gamma-1.0)), t0 * factor
}

// ImpulseFunction returns the mass-flow impulse function
// I = p*A*(1 + gamma*M^2), which is conserved across a constant-area
// duct when the flow is adiabatic and frictionless.
func (g Gas) ImpulseFunction(p, area, mach float64) float64 {
	return p * area * (1.0 + g.Gamma*mach*mach)
}
