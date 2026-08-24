package mixer

import (
	"fmt"

	"eject-entr/internal/gas"
)

// MixedStagnationTemp is the mass-weighted total temperature of the two
// streams after perfect mixing:
//
//	T0m = (m_p*T0p + m_s*T0s) / (m_p + m_s)
//
// It is exact when both streams share the same specific heat, which holds
// for the single-fluid model used here.
func MixedStagnationTemp(primaryMass, primaryT0, secondaryMass, secondaryT0 float64) float64 {
	total := primaryMass + secondaryMass
	if total <= 0 {
		return 0
	}
	return (primaryMass*primaryT0 + secondaryMass*secondaryT0) / total
}

// MixedStaticTemp recovers the static temperature of the mixed stream from
// its total temperature and velocity: T = T0m - v^2/(2*cp).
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

// MixedSoundSpeed is the speed of sound in the mixed stream.
func MixedSoundSpeed(g gas.Gas, tMix float64) float64 {
	return g.SoundSpeed(tMix)
}

// MixedMach is the Mach number of the mixed stream.
func MixedMach(g gas.Gas, vMix, tMix float64) float64 {
	a := MixedSoundSpeed(g, tMix)
	if a <= 0 {
		return 0
	}
	return vMix / a
}

// UnphysicalStateError reports a mixed state that cannot exist.
type UnphysicalStateError struct {
	Reason string
}

func (e *UnphysicalStateError) Error() string {
	return "mixer: unphysical mixed state: " + e.Reason
}
