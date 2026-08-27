package gas

import "math"

type NormalShockResult struct {
	MachBefore  float64
	MachAfter   float64
	PressRatio  float64
	TempRatio   float64
	TotalRatio  float64
	EntropyJump float64
}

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
		(((gm + 1.0) * (gm + 1.0)) / (2.0 * (gm - 1.0)) * m1 * m1)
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

type ShockDomainError struct {
	Mach float64
}

func (e *ShockDomainError) Error() string {
	return "gas: normal shock requires M > 1, got " + ftoa(e.Mach)
}

func ReynoldsFactor(rey float64) float64 {
	if rey <= 0 {
		return math.NaN()
	}
	return math.Pow(rey/1e3, 0.125)
}
