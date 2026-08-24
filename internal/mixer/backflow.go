package mixer

import (
	"fmt"

	"eject-entr/internal/gas"
)

// BackflowError is returned when the secondary stream cannot enter the
// mixing chamber. This happens when the chamber static pressure reaches the
// secondary stagnation pressure, or when the momentum balance has no
// positive secondary flow solution.
type BackflowError struct {
	Reason string
}

func (e *BackflowError) Error() string {
	return "mixer: back-flow rejected: " + e.Reason
}

// CheckSecondaryInflow decides whether the secondary stream still has a
// positive driving pressure difference.
func CheckSecondaryInflow(sec SecondaryStream, pMix float64) error {
	if pMix >= sec.StagnationPressure {
		return &BackflowError{
			Reason: fmt.Sprintf(
				"mixing chamber pressure %.0f Pa reached secondary stagnation pressure %.0f Pa",
				pMix, sec.StagnationPressure,
			),
		}
	}
	return nil
}

// BackflowMargin returns the fraction of the secondary driving pressure
// that remains available: (p0s - p_mix)/p0s. It is positive for a healthy
// entrainment and approaches zero near back-flow.
func BackflowMargin(sec SecondaryStream, pMix float64) float64 {
	if sec.StagnationPressure <= 0 {
		return 0
	}
	return (sec.StagnationPressure - pMix) / sec.StagnationPressure
}

// SecondaryState is the resolved state of the entrained stream at the
// mixing plane.
type SecondaryState struct {
	Velocity      float64 // m/s
	Temp          float64 // K
	MaxMassFlow   float64 // kg/s, set by the inlet area and choking
	Choked        bool
	PressRatio    float64 // p_mix/p0s
}

// ResolveSecondary computes the secondary stream acceleration into the
// mixing chamber at pressure pMix. The annulus area comes from the chamber
// geometry.
func ResolveSecondary(g gas.Gas, sec SecondaryStream, annulus, pMix float64) (SecondaryState, error) {
	if annulus <= 0 {
		return SecondaryState{}, &BackflowError{Reason: "secondary annulus must be positive"}
	}
	if err := CheckSecondaryInflow(sec, pMix); err != nil {
		return SecondaryState{}, err
	}
	pr := pMix / sec.StagnationPressure
	crit := g.CriticalPressureRatio()
	var st SecondaryState
	st.PressRatio = pr
	if pr <= crit {
		st.Choked = true
		st.Velocity = g.CriticalVelocity(sec.StagnationTemp)
		st.Temp = sec.StagnationTemp * g.CriticalTemperatureRatio()
		st.MaxMassFlow = g.ChokedFlux(sec.StagnationPressure, sec.StagnationTemp) * annulus
		return st, nil
	}
	st.Choked = false
	st.Velocity = g.IsentropicVelocity(sec.StagnationTemp, pMix, sec.StagnationPressure)
	st.Temp = g.IsentropicTemperature(sec.StagnationTemp, pMix, sec.StagnationPressure)
	st.MaxMassFlow = g.SubcriticalFlux(sec.StagnationPressure, sec.StagnationTemp, pMix) * annulus
	return st, nil
}

// InletMach returns the Mach number of the secondary stream at the mixing
// plane.
func InletMach(g gas.Gas, st SecondaryState) float64 {
	if st.Temp <= 0 {
		return 0
	}
	return st.Velocity / g.SoundSpeed(st.Temp)
}
