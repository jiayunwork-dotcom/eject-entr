package nozzle

import (
	"math"

	"eject-entr/internal/gas"
)

// IdealMassFlow returns the ideal choked mass flow of the nozzle for the
// stagnation state and throat area:
//
//	m = p0*A_t*Cd * sqrt(gamma/(R*T0)) * (2/(gamma+1))^((gamma+1)/(2*(gamma-1)))
func IdealMassFlow(g gas.Gas, spec Spec, st Stagnation) float64 {
	return g.ChokedFlux(st.Pressure, st.Temp) * spec.ThroatArea * spec.DischargeCoefficient
}

// SubcriticalMassFlow returns the nozzle flow when the pressure ratio is
// below the critical value, using the fully-expanded exit pressure.
func SubcriticalMassFlow(g gas.Gas, spec Spec, st Stagnation, pBack float64) float64 {
	return g.SubcriticalFlux(st.Pressure, st.Temp, pBack) * spec.ThroatArea * spec.DischargeCoefficient
}

// MassFlowForBack selects the correct flow formula for a back pressure.
func MassFlowForBack(g gas.Gas, spec Spec, st Stagnation, pBack float64) float64 {
	if ChokeOn(g, st.Pressure, pBack) {
		return IdealMassFlow(g, spec, st)
	}
	return SubcriticalMassFlow(g, spec, st, pBack)
}

// ThrustComponent returns the momentum plus static-pressure thrust of the
// nozzle exit:
//
//	F = m*v + (p_e - p_mix)*A_e
//
// The static-pressure term is active only when the nozzle is choked and the
// exit pressure is above the mixing chamber pressure.
func ThrustComponent(state FlowState, pMix float64) float64 {
	momentum := state.MassFlow * state.ExitVelocity
	pressure := (state.ExitPressure - pMix) * state.Spec.ExitArea
	if pressure < 0 {
		pressure = 0
	}
	return momentum + pressure
}

// ExitKineticPower is the kinetic power of the motive jet, useful for
// efficiency reporting.
func ExitKineticPower(state FlowState) float64 {
	return 0.5 * state.MassFlow * state.ExitVelocity * state.ExitVelocity
}

// LossFraction compares the ideal kinetic energy to the actual one given a
// discharge coefficient. With Cd = 1 the two agree by construction.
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
