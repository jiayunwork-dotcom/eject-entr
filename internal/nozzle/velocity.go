package nozzle

import (
	"math"

	"eject-entr/internal/gas"
)

func VelocityRatio(g gas.Gas, state FlowState) float64 {
	vCrit := g.CriticalVelocity(state.Stagnation.Temp)
	if vCrit <= 0 {
		return math.NaN()
	}
	return state.ExitVelocity / vCrit
}

func TotalPressureRecovery(g gas.Gas, state FlowState) float64 {
	if !state.Choked {
		return state.Stagnation.Pressure
	}
	underexp := state.ExitPressure / state.Stagnation.Pressure
	return state.Stagnation.Pressure * math.Max(underexp, g.CriticalPressureRatio())
}

func ReynoldsAtExit(state FlowState, dynamicViscosity float64) float64 {
	if state.Spec.ExitArea <= 0 || dynamicViscosity <= 0 {
		return math.NaN()
	}
	d := math.Sqrt(4.0 * state.Spec.ExitArea / math.Pi)
	rho := state.Stagnation.Pressure / (287.0 * state.ExitTemp)
	return rho * state.ExitVelocity * d / dynamicViscosity
}

func FanVelocity(state FlowState, secondaryMass float64) float64 {
	total := state.MassFlow + secondaryMass
	if total <= 0 {
		return math.NaN()
	}
	return state.MassFlow * state.ExitVelocity / total
}

func MomentumRatio(state FlowState, secondaryMass, secondaryVelocity float64) float64 {
	secondary := secondaryMass * secondaryVelocity
	if secondary == 0 {
		return math.Inf(1)
	}
	return state.MassFlow * state.ExitVelocity / secondary
}
