package mixer

import (
	"fmt"

	"eject-entr/internal/gas"
)

func MixedStagnationTemp(primaryMass, primaryT0, secondaryMass, secondaryT0 float64) float64 {
	total := primaryMass + secondaryMass
	if total <= 0 {
		return 0
	}
	return (primaryMass*primaryT0 + secondaryMass*secondaryT0) / total
}

func MixedStaticTemp(g gas.Gas, t0Mixed, vMix float64) (float64, error) {
	t := g.TemperatureFromVelocity(t0Mixed, vMix)
	if t <= 0 {
		return 0, &UnphysicalStateError{
			Reason: fmt.Sprintf(
				"mixed static temperature would be %.1f K (v_mix=%.1f m/s exceeds the available enthalpy)",
				t, vMix,
			),
		}
	}
	return t, nil
}

func MixedSoundSpeed(g gas.Gas, tMix float64) float64 {
	return g.SoundSpeed(tMix)
}

func MixedMach(g gas.Gas, vMix, tMix float64) float64 {
	a := MixedSoundSpeed(g, tMix)
	if a <= 0 {
		return 0
	}
	return vMix / a
}

type UnphysicalStateError struct {
	Reason string
}

func (e *UnphysicalStateError) Error() string {
	return "mixer: unphysical mixed state: " + e.Reason
}
