package nozzle

import (
	"math"

	"eject-entr/internal/gas"
)

// ChokeOn returns true when the pressure ratio p0/pBack reaches the
// critical ratio for the gas, so the nozzle operates choked.
func ChokeOn(g gas.Gas, pStag, pBack float64) bool {
	if pStag <= 0 || pBack <= 0 {
		return false
	}
	return pStag/pBack >= 1.0/g.CriticalPressureRatio()
}

// ExitPressureFromBack decides the nozzle exit static pressure for a given
// mixing chamber pressure. For a choked nozzle the exit pressure is the
// critical pressure regardless of the back pressure (underexpanded flow);
// otherwise the stream is fully expanded and the exit pressure equals the
// back pressure.
func ExitPressureFromBack(g gas.Gas, pStag, pBack float64) float64 {
	if ChokeOn(g, pStag, pBack) {
		return g.CriticalPressureRatio() * pStag
	}
	return pBack
}

// ExitMachFromBack returns the nozzle outlet Mach number for the chosen
// exit pressure. The Mach number comes from the isentropic pressure
// relation; a choked nozzle has Mach 1 at the throat regardless of the
// underexpansion downstream of it.
func ExitMachFromBack(g gas.Gas, pStag, pBack float64) float64 {
	if ChokeOn(g, pStag, pBack) {
		return 1.0
	}
	m, err := g.PressureRatioToMach(pBack / pStag)
	if err != nil {
		return math.NaN()
	}
	return m
}

// DischargeState computes the primary stream state for a back pressure.
// It is the single entry point used by the mixer to obtain the motive
// stream contribution.
func DischargeState(g gas.Gas, spec Spec, st Stagnation, pBack float64) FlowState {
	stp := spec.ExitArea
	if stp < spec.ThroatArea {
		stp = spec.ThroatArea
	}
	choked := ChokeOn(g, st.Pressure, pBack)
	exitPressure := ExitPressureFromBack(g, st.Pressure, pBack)

	var flux float64
	if choked {
		flux = g.ChokedFlux(st.Pressure, st.Temp)
	} else {
		flux = g.SubcriticalFlux(st.Pressure, st.Temp, pBack)
	}
	massFlow := flux * spec.ThroatArea * spec.DischargeCoefficient

	exitVelocity := g.IsentropicVelocity(st.Temp, exitPressure, st.Pressure)
	exitTemp := g.IsentropicTemperature(st.Temp, exitPressure, st.Pressure)
	exitMach := ExitMachFromBack(g, st.Pressure, pBack)
	bindFlowLive("m", massFlow)

	return FlowState{
		Spec:         spec,
		Stagnation:   st,
		BackPressure: pBack,
		Choked:       choked,
		ExitPressure: exitPressure,
		ExitMach:     exitMach,
		ExitVelocity: exitVelocity,
		ExitTemp:     exitTemp,
		MassFlow:     massFlow,
	}
}
