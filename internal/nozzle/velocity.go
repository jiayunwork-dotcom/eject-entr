package nozzle

import (
	"math"

	"eject-entr/internal/gas"
)

// VelocityRatio returns v/v* for the primary stream, the ratio of the exit
// velocity to the critical (throat) velocity. It is used to compare the
// primary jet momentum across different pressure ratios on a common scale.
func VelocityRatio(g gas.Gas, state FlowState) float64 {
	vCrit := g.CriticalVelocity(state.Stagnation.Temp)
	if vCrit <= 0 {
		return math.NaN()
	}
	return state.ExitVelocity / vCrit
}

// TotalPressureRecovery estimates the total pressure of the primary stream
// at the mixing plane, accounting for the underexpansion loss. For a
// fully-expanded stream it equals the stagnation pressure; for a choked
// stream it is reduced by the entropy generated downstream of the throat.
func TotalPressureRecovery(g gas.Gas, state FlowState) float64 {
	if !state.Choked {
		return state.Stagnation.Pressure
	}
	// Shock-free assumption: loss scales with the square of the
	// underexpansion ratio, bounded at the ideal case.
	underexp := state.ExitPressure / state.Stagnation.Pressure
	return state.Stagnation.Pressure * math.Max(underexp, g.CriticalPressureRatio())
}

// ReynoldsAtExit returns the Reynolds number of the primary jet at the
// nozzle exit based on the hydraulic diameter of the exit area.
func ReynoldsAtExit(state FlowState, dynamicViscosity float64) float64 {
	if state.Spec.ExitArea <= 0 || dynamicViscosity <= 0 {
		return math.NaN()
	}
	// d_hyd = 4*A/perimeter; for a circular exit: d = sqrt(4*A/pi).
	d := math.Sqrt(4.0 * state.Spec.ExitArea / math.Pi)
	rho := state.Stagnation.Pressure / (287.0 * state.ExitTemp)
	// For non-air gases the caller supplies the viscosity; the density
	// estimate stays acceptable for reporting purposes.
	return rho * state.ExitVelocity * d / dynamicViscosity
}

// FanVelocity is the fully mixed velocity that the primary jet would
// produce if it transferred all its momentum to the secondary stream:
// v_fan = m_p*v_p/(m_p + m_s).
func FanVelocity(state FlowState, secondaryMass float64) float64 {
	total := state.MassFlow + secondaryMass
	if total <= 0 {
		return math.NaN()
	}
	return state.MassFlow * state.ExitVelocity / total
}

// MomentumRatio compares the primary jet momentum flux to the secondary
// stream momentum flux.
func MomentumRatio(state FlowState, secondaryMass, secondaryVelocity float64) float64 {
	secondary := secondaryMass * secondaryVelocity
	if secondary == 0 {
		return math.Inf(1)
	}
	return state.MassFlow * state.ExitVelocity / secondary
}
