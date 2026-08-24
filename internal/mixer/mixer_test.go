package mixer

import (
	"math"
	"testing"

	"eject-entr/internal/gas"
	"eject-entr/internal/nozzle"
)

func airProblem(p0p, t0p, p0s, t0s, throatArea, mixArea float64) Problem {
	return Problem{
		Gas: gas.Air(),
		Primary: nozzle.Spec{
			ThroatArea:           throatArea,
			ExitArea:             throatArea,
			DischargeCoefficient: 1.0,
		},
		PrimaryStag: nozzle.Stagnation{Pressure: p0p, Temp: t0p},
		Secondary:   SecondaryStream{StagnationPressure: p0s, StagnationTemp: t0s},
		Mix:         Geometry{MixingArea: mixArea, PrimaryExitArea: throatArea},
	}
}

// TestMomentumConservation checks that the converged state satisfies the
// momentum balance m_p*v_p + m_s*v_s = (m_p+m_s)*v_mix to machine precision.
func TestMomentumConservation(t *testing.T) {
	g := gas.Air()
	prob := airProblem(400000, 400, 101325, 300, 5e-4, 1.5e-3)
	r, err := Solve(g, prob, DefaultConfig())
	if err != nil {
		t.Fatalf("Solve error: %v", err)
	}
	residual := MomentumResidual(r)
	if math.Abs(residual) > 1e-12 {
		t.Errorf("momentum residual %g not near zero", residual)
	}
	left := r.PrimaryMass*r.PrimaryVelocity + r.SecondaryMass*r.SecondaryVelocity
	right := (r.PrimaryMass + r.SecondaryMass) * r.MixVelocity
	if math.Abs(left-right) > 1e-9 {
		t.Errorf("momentum mismatch: left=%g right=%g", left, right)
	}
}

// TestBackflowRejected verifies that a secondary pressure at or below the
// chamber pressure is reported as back-flow rather than silently computed.
func TestBackflowRejected(t *testing.T) {
	g := gas.Air()
	// Lower the secondary pressure until the chamber cannot stay below it.
	prob := airProblem(400000, 400, 101325, 300, 5e-4, 1.5e-3)
	prob.Secondary.StagnationPressure = 70000
	_, err := Solve(g, prob, DefaultConfig())
	if err == nil {
		t.Fatalf("expected a back-flow error for p0s=70000, got nil")
	}
}

// TestBackflowAtZeroDriving verifies a problem without any driving pressure
// difference is rejected by validation.
func TestBackflowAtZeroDriving(t *testing.T) {
	g := gas.Air()
	prob := airProblem(101325, 400, 101325, 300, 5e-4, 1.5e-3)
	_, err := Solve(g, prob, DefaultConfig())
	if err == nil {
		t.Fatalf("expected an error when primary pressure equals secondary pressure, got nil")
	}
}

// TestEntrainmentClipped verifies the secondary mass never exceeds the
// isentropic capacity of the annulus.
func TestEntrainmentClipped(t *testing.T) {
	g := gas.Air()
	prob := airProblem(400000, 400, 101325, 300, 5e-4, 1.5e-3)
	r, err := Solve(g, prob, DefaultConfig())
	if err != nil {
		t.Fatalf("Solve error: %v", err)
	}
	annulus := prob.Mix.SecondaryArea()
	cap := g.ChokedFlux(prob.Secondary.StagnationPressure, prob.Secondary.StagnationTemp) * annulus
	if r.SecondaryMass > cap*(1+1e-9) {
		t.Errorf("secondary mass %g exceeds geometric capacity %g", r.SecondaryMass, cap)
	}
}

// TestPositiveEntrainment verifies the secondary stream mass is positive
// for a normal operating point.
func TestPositiveEntrainment(t *testing.T) {
	g := gas.Air()
	prob := airProblem(400000, 400, 101325, 300, 5e-4, 1.5e-3)
	r, err := Solve(g, prob, DefaultConfig())
	if err != nil {
		t.Fatalf("Solve error: %v", err)
	}
	if r.SecondaryMass <= 0 {
		t.Errorf("secondary mass %g must be positive", r.SecondaryMass)
	}
	if r.EntrainmentRatio <= 0 {
		t.Errorf("entrainment ratio %g must be positive", r.EntrainmentRatio)
	}
}

// TestUnchokedEntrainmentRises checks the behavioural rule that raising the
// working pressure while the primary stream is un-choked raises omega.
func TestUnchokedEntrainmentRises(t *testing.T) {
	g := gas.Air()
	low := airProblem(120000, 400, 101325, 300, 5e-4, 7.5e-4)
	high := low
	high.PrimaryStag.Pressure = 130000
	rLow, err := Solve(g, low, DefaultConfig())
	if err != nil {
		t.Fatalf("Solve(low) error: %v", err)
	}
	rHigh, err := Solve(g, high, DefaultConfig())
	if err != nil {
		t.Fatalf("Solve(high) error: %v", err)
	}
	if rLow.PrimaryChoked {
		t.Fatalf("low-pressure case unexpectedly choked")
	}
	if rHigh.PrimaryChoked {
		t.Fatalf("high-pressure case unexpectedly choked")
	}
	if rHigh.EntrainmentRatio <= rLow.EntrainmentRatio {
		t.Errorf("omega %.6f at p0p=130000 should exceed omega %.6f at p0p=120000",
			rHigh.EntrainmentRatio, rLow.EntrainmentRatio)
	}
}

// TestChokedEntrainmentCapped verifies that once the primary stream chokes,
// raising the supply pressure does not make omega grow without bound.
func TestChokedEntrainmentCapped(t *testing.T) {
	g := gas.Air()
	base := airProblem(400000, 400, 101325, 300, 5e-4, 1.5e-3)
	rBase, err := Solve(g, base, DefaultConfig())
	if err != nil {
		t.Fatalf("Solve(base) error: %v", err)
	}
	up := base
	up.PrimaryStag.Pressure = 480000
	rUp, err := Solve(g, up, DefaultConfig())
	if err != nil {
		t.Fatalf("Solve(up) error: %v", err)
	}
	if !rBase.PrimaryChoked || !rUp.PrimaryChoked {
		t.Fatalf("both cases must run with the primary choked")
	}
	if rUp.EntrainmentRatio > rBase.EntrainmentRatio*(1+1e-9) {
		t.Errorf("omega %.6f at higher supply exceeds omega %.6f at base", rUp.EntrainmentRatio, rBase.EntrainmentRatio)
	}
}
