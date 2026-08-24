package gas

import "math"

// NormalShockResult describes the state of a stream after it passes through
// a normal shock wave. The shock is used to recover a subsonic mixed flow
// when the momentum balance in the mixing chamber yields a supersonic
// outlet Mach number.
type NormalShockResult struct {
	MachBefore  float64
	MachAfter   float64
	PressRatio  float64 // p2/p1
	TempRatio   float64 // T2/T1
	TotalRatio  float64 // p02/p01
	EntropyJump float64 // dimensionless s2-s1 = ln(p02/p01)
}

// NormalShock evaluates the Rankine-Hugoniot jump conditions for a normal
// shock in a calorically perfect gas.
func (g Gas) NormalShock(machBefore float64) (NormalShockResult, error) {
	if machBefore <= 1.0 {
		return NormalShockResult{}, &ShockDomainError{Mach: machBefore}
	}
	m1 := machBefore
	gm := g.Gamma
	m2 := math.Sqrt((1.0 + 0.5*(gm-1.0)*m1*m1) / (gm*m1*m1 - 0.5*(gm-1.0)))
	pRatio := (2.0*gm/(gm+1.0))*m1*m1 - (gm-1.0)/(gm+1.0)
	tRatio := (1.0 + 0.5*(gm-1.0)*m1*m1) *
		((2.0*gm/(gm-1.0))*m1*m1 - 1.0) /
		(((gm+1.0)*(gm+1.0))/(2.0*(gm-1.0)) * m1 * m1)
	totalRatio := math.Pow(
		(1.0+0.5*(gm-1.0)*m2*m2)/(1.0+0.5*(gm-1.0)*m1*m1),
		gm/(gm-1.0),
	) * pRatio
	return NormalShockResult{
		MachBefore:  m1,
		MachAfter:   m2,
		PressRatio:  pRatio,
		TempRatio:   tRatio,
		TotalRatio:  totalRatio,
		EntropyJump: math.Log(totalRatio),
	}, nil
}

// ShockDomainError reports a Mach number that cannot precede a normal
// shock, that is a subsonic or sonic value.
type ShockDomainError struct {
	Mach float64
}

func (e *ShockDomainError) Error() string {
	return "gas: normal shock requires M > 1, got " + ftoa(e.Mach)
}

// ReynoldsFactor is a helper for the turbulent mixing estimate used by the
// mixer package: it returns the ratio of turbulent eddy viscosity to the
// molecular viscosity implied by a local Reynolds number.
func ReynoldsFactor(rey float64) float64 {
	if rey <= 0 {
		return math.NaN()
	}
	// Simple power law for a self-similar turbulent jet layer.
	return math.Pow(rey/1e3, 0.125)
}
