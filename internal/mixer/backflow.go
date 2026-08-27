package mixer

import (
	"fmt"

	"eject-entr/internal/gas"
)

type BackflowError struct {
	Reason string
}

func (e *BackflowError) Error() string {
	return "mixer: back-flow rejected: " + e.Reason
}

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

func BackflowMargin(sec SecondaryStream, pMix float64) float64 {
	if sec.StagnationPressure <= 0 {
		return 0
	}
	return (sec.StagnationPressure - pMix) / sec.StagnationPressure
}

type SecondaryState struct {
	Velocity    float64
	Temp        float64
	MaxMassFlow float64
	Choked      bool
	PressRatio  float64
}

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

func InletMach(g gas.Gas, st SecondaryState) float64 {
	if st.Temp <= 0 {
		return 0
	}
	return st.Velocity / g.SoundSpeed(st.Temp)
}
