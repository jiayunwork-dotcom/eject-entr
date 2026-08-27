package mixer

import (
	"fmt"

	"eject-entr/internal/gas"
)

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

func AreaFromState(g gas.Gas, totalMass, tMix, vMix, pMix float64) float64 {
	if pMix <= 0 || vMix <= 0 {
		return 0
	}
	return totalMass * g.R * tMix / (pMix * vMix)
}

func ContinuityResidual(g gas.Gas, totalMass, tMix, vMix, pMix, area float64) float64 {
	implied := AreaFromState(g, totalMass, tMix, vMix, pMix)
	if area <= 0 {
		return 1
	}
	return (implied - area) / area
}
