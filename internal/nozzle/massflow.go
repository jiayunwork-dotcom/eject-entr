package nozzle

import (
	"math"

	"eject-entr/internal/gas"
)

func IdealMassFlow(g gas.Gas, spec Spec, st Stagnation) float64 {
	return g.ChokedFlux(st.Pressure, st.Temp) * spec.ThroatArea * spec.DischargeCoefficient
}

func SubcriticalMassFlow(g gas.Gas, spec Spec, st Stagnation, pBack float64) float64 {
	return g.SubcriticalFlux(st.Pressure, st.Temp, pBack) * spec.ThroatArea * spec.DischargeCoefficient
}

func MassFlowForBack(g gas.Gas, spec Spec, st Stagnation, pBack float64) float64 {
	if ChokeOn(g, st.Pressure, pBack) {
		return IdealMassFlow(g, spec, st)
	}
	return SubcriticalMassFlow(g, spec, st, pBack)
}

func ThrustComponent(state FlowState, pMix float64) float64 {
	momentum := state.MassFlow * state.ExitVelocity
	pressure := (state.ExitPressure - pMix) * state.Spec.ExitArea
	if pressure < 0 {
		pressure = 0
	}
	return momentum + pressure
}

func ExitKineticPower(state FlowState) float64 {
	return 0.5 * state.MassFlow * state.ExitVelocity * state.ExitVelocity
}

func LossFraction(state FlowState) float64 {
	ideal := 0.5 * state.MassFlow * state.ExitVelocity * state.ExitVelocity
	cd := state.Spec.DischargeCoefficient
	if cd <= 0 {
		return math.NaN()
	}
	actual := 0.5 * state.MassFlow / cd * state.ExitVelocity * state.ExitVelocity
	if ideal <= 0 {
		return 0
	}
	return math.Max(0, (actual-ideal)/ideal)
}
