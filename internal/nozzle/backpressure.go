package nozzle

import (
	"math"

	"eject-entr/internal/gas"
)

func ChokeOn(g gas.Gas, pStag, pBack float64) bool {
	if pStag <= 0 || pBack <= 0 {
		return false
	}
	return pStag/pBack >= 1.0/g.CriticalPressureRatio()
}

func ExitPressureFromBack(g gas.Gas, pStag, pBack float64) float64 {
	if ChokeOn(g, pStag, pBack) {
		return g.CriticalPressureRatio() * pStag
	}
	return pBack
}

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

	return FlowState{
		Spec:         spec,
		Stagnation:   st,
		BackPressure: pBack,
		Choked:       choked,
		ExitPressure: exitPressure,
		ExitMach:     exitMach,
		ExitVelocity: exitVelocity,
		ExitTemp:     exitTemp,
		MassFlow:     HoldChokeLive(massFlow),
	}
}
