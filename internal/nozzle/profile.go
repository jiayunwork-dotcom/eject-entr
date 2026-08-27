package nozzle

import (
	"fmt"

	"eject-entr/internal/gas"
)

type ProfilePoint struct {
	X        float64
	Mach     float64
	Pressure float64
	Temp     float64
	Area     float64
	Velocity float64
}

func Profile(g gas.Gas, spec Spec, st Stagnation, pBack float64, stations int) ([]ProfilePoint, error) {
	if stations < 2 {
		return nil, fmt.Errorf("nozzle: at least two profile stations required, got %d", stations)
	}
	state := DischargeState(g, spec, st, pBack)
	exitMach := state.ExitMach
	if exitMach <= 0 || exitMach > 1 {
		exitMach = 1.0
	}
	points := make([]ProfilePoint, 0, stations)
	for i := 0; i < stations; i++ {
		mach := float64(i) / float64(stations-1) * exitMach
		if mach < 1e-6 {
			mach = 0.0
		}
		p, t := g.StaticFromStagnation(st.Pressure, st.Temp, mach)
		v := g.VelocityFromMach(mach, t)
		points = append(points, ProfilePoint{
			X:        float64(i) * 0.01,
			Mach:     mach,
			Pressure: p,
			Temp:     t,
			Velocity: v,
			Area:     spec.ThroatArea * g.AreaRatio(mach),
		})
	}
	return points, nil
}

func Summarize(state FlowState) string {
	return fmt.Sprintf(
		"primary: m=%.4f kg/s v=%.1f m/s M=%.3f p_exit=%.0f Pa choked=%v",
		state.MassFlow, state.ExitVelocity, state.ExitMach, state.ExitPressure, state.Choked,
	)
}
