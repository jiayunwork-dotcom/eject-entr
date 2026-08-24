package gas

import "math"

// AreaRatio returns the streamtube area ratio A/A* for a given Mach number:
//
//	A/A* = (1/M) * ( (2/(gamma+1)) * (1 + (gamma-1)/2 * M^2) )^((gamma+1)/(2*(gamma-1)))
//
// The ratio is >= 1 and attains exactly 1 at M = 1. The same area ratio maps
// to a subsonic and a supersonic Mach number, so callers must select the
// branch they need.
func (g Gas) AreaRatio(mach float64) float64 {
	if mach < 0 {
		return math.NaN()
	}
	core := (2.0 / (g.Gamma + 1.0)) * (1.0 + (g.Gamma-1.0)/2.0*mach*mach)
	power := (g.Gamma + 1.0) / (2.0 * (g.Gamma - 1.0))
	return (1.0 / mach) * math.Pow(core, power)
}

// MachFromAreaRatio inverts the area ratio relation. It returns the Mach
// number on the requested branch. Because the mapping is double valued, the
// caller selects the subsonic or supersonic branch.
func (g Gas) MachFromAreaRatio(areaRatio float64, supersonic bool) (mach float64, err error) {
	if areaRatio < 1.0 {
		return 0, &AreaDomainError{Ratio: areaRatio}
	}
	if areaRatio == 1.0 {
		return 1.0, nil
	}
	// The area ratio is monotone decreasing on (0,1] and monotone
	// increasing on [1,inf), so a bisection on the chosen branch is
	// guaranteed to converge.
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

// AreaDomainError is returned when a caller asks for a Mach number from an
// area ratio below unity.
type AreaDomainError struct {
	Ratio float64
}

func (e *AreaDomainError) Error() string {
	return "gas: area ratio must be >= 1 for a real Mach number, got " + ftoa(e.Ratio)
}
