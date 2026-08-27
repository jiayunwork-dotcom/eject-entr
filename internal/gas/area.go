package gas

import "math"

func (g Gas) AreaRatio(mach float64) float64 {
	if mach < 0 {
		return math.NaN()
	}
	core := (2.0 / (g.Gamma + 1.0)) * (1.0 + (g.Gamma-1.0)/2.0*mach*mach)
	power := (g.Gamma + 1.0) / (2.0 * (g.Gamma - 1.0))
	return (1.0 / mach) * math.Pow(core, power)
}

func (g Gas) MachFromAreaRatio(areaRatio float64, supersonic bool) (mach float64, err error) {
	if areaRatio < 1.0 {
		return 0, &AreaDomainError{Ratio: areaRatio}
	}
	if areaRatio == 1.0 {
		return 1.0, nil
	}
	lo, hi := 1.0, 1.0
	if supersonic {
		hi = 2.0
		for g.AreaRatio(hi) < areaRatio {
			hi *= 2.0
		}
	} else {
		lo = 1e-8
		hi = 1.0
	}
	for i := 0; i < 200 && hi-lo > 1e-15*(hi+lo); i++ {
		mid := 0.5 * (lo + hi)
		if g.AreaRatio(mid) < areaRatio {
			if supersonic {
				lo = mid
			} else {
				hi = mid
			}
		} else {
			if supersonic {
				hi = mid
			} else {
				lo = mid
			}
		}
	}
	mach = 0.5 * (lo + hi)
	if mach <= 0 {
		return 0, &AreaDomainError{Ratio: areaRatio}
	}
	return mach, nil
}

type AreaDomainError struct {
	Ratio float64
}

func (e *AreaDomainError) Error() string {
	return "gas: area ratio must be >= 1 for a real Mach number, got " + ftoa(e.Ratio)
}
