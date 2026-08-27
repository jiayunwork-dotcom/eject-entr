package gas

import "math"

type MachSpan int

const (
	Subsonic MachSpan = iota
	Transonic
	Supersonic
)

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

func (g Gas) StagnationPressure(pStatic, mach float64) float64 {
	return pStatic * math.Pow(1.0+(g.Gamma-1.0)/2.0*mach*mach, g.Gamma/(g.Gamma-1.0))
}

func (g Gas) StagnationTemp(temp, mach float64) float64 {
	return temp * (1.0 + (g.Gamma-1.0)/2.0*mach*mach)
}

func (g Gas) StaticFromStagnation(p0, t0, mach float64) (p, t float64) {
	factor := 1.0 / (1.0 + (g.Gamma-1.0)/2.0*mach*mach)
	return p0 * math.Pow(factor, g.Gamma/(g.Gamma-1.0)), t0 * factor
}

func (g Gas) ImpulseFunction(p, area, mach float64) float64 {
	return p * area * (1.0 + g.Gamma*mach*mach)
}
