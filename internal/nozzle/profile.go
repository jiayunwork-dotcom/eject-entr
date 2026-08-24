package nozzle

import (
	"fmt"

	"eject-entr/internal/gas"
)

// ProfilePoint is one station along the nozzle axis.
type ProfilePoint struct {
	X         float64 // axial distance from the throat, m
	Mach      float64
	Pressure  float64 // static pressure, Pa
	Temp      float64
	Area      float64
	Velocity  float64
}

// Profile samples the nozzle expansion between the stagnation state and
// the exit. The stations are placed on the isentropic path at Mach numbers
// that are uniform in the interval [Mmin, Mmax]. It is used only for
// diagnostics and does not affect the solver.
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

// Summarize renders a compact single-line description of a FlowState.
func Summarize(state FlowState) string {
	return fmt.Sprintf(
		"primary: m=%.4f kg/s v=%.1f m/s M=%.3f p_exit=%.0f Pa choked=%v",
		state.MassFlow, state.ExitVelocity, state.ExitMach, state.ExitPressure, state.Choked,
	)
}
