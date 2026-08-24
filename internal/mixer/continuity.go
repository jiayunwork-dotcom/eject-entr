package mixer

import (
	"fmt"

	"eject-entr/internal/gas"
)

// ContinuityPressure returns the static pressure that satisfies mass
// continuity through the constant-area mixing outlet for a given mixed
// velocity and temperature:
//
//	p = (m_p + m_s) * R * T / (v * A)
//
// This is the closing equation of the ejector model: the mixing chamber
// pressure must be consistent with the area available to the mixed flow.
func ContinuityPressure(g gas.Gas, totalMass, tMix, vMix, area float64) (float64, error) {
	if area <= 0 {
		return 0, &UnphysicalStateError{Reason: "mixing area must be positive"}
	}
	if vMix <= 0 {
		return 0, &UnphysicalStateError{Reason: fmt.Sprintf("mixed velocity must be positive, got %g", vMix)}
	}
	p := totalMass * g.R * tMix / (vMix * area)
	if p <= 0 {
		return 0, &UnphysicalStateError{Reason: "continuity pressure is not positive"}
	}
	return p, nil
}

// AreaFromState is the inverse of ContinuityPressure: it returns the area
// required by a given mixed state. It is used to sanity-check the geometry
// after convergence.
func AreaFromState(g gas.Gas, totalMass, tMix, vMix, pMix float64) float64 {
	if pMix <= 0 || vMix <= 0 {
		return 0
	}
	return totalMass * g.R * tMix / (pMix * vMix)
}

// ContinuityResidual is the relative mismatch between the chamber area and
// the area implied by the converged mixed state. A converged solve has a
// residual close to zero.
func ContinuityResidual(g gas.Gas, totalMass, tMix, vMix, pMix, area float64) float64 {
	implied := AreaFromState(g, totalMass, tMix, vMix, pMix)
	if area <= 0 {
		return 1
	}
	return (implied - area) / area
}
