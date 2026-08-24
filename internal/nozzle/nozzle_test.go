package nozzle

import (
	"math"
	"testing"

	"eject-entr/internal/gas"
)

// TestChokedDischarge verifies that a choked nozzle fixes the mass flow by
// the stagnation state and the throat area, independent of the back
// pressure.
func TestChokedDischarge(t *testing.T) {
	g := gas.Air()
	spec := New(5e-4)
	st := Stagnation{Pressure: 400000, Temp: 400}
	a := DischargeState(g, spec, st, 30000)
	b := DischargeState(g, spec, st, 80000)
	if !a.Choked || !b.Choked {
		t.Errorf("expected both states choked, got %v %v", a.Choked, b.Choked)
	}
	if math.Abs(a.MassFlow-b.MassFlow)/b.MassFlow > 1e-9 {
		t.Errorf("choked mass flow depends on back pressure: %g vs %g", a.MassFlow, b.MassFlow)
	}
	if math.Abs(a.ExitVelocity-b.ExitVelocity) > 1e-9 {
		t.Errorf("choked exit velocity depends on back pressure: %g vs %g", a.ExitVelocity, b.ExitVelocity)
	}
}

// TestSubcriticalDischarge verifies the nozzle is fully expanded and the
// exit pressure equals the back pressure below the choke point.
func TestSubcriticalDischarge(t *testing.T) {
	g := gas.Air()
	spec := New(5e-4)
	st := Stagnation{Pressure: 120000, Temp: 400}
	a := DischargeState(g, spec, st, 90000)
	if a.Choked {
		t.Fatalf("expected un-choked discharge, got choked")
	}
	if math.Abs(a.ExitPressure-90000) > 1e-6 {
		t.Errorf("exit pressure %g does not match back pressure 90000", a.ExitPressure)
	}
	if a.MassFlow <= 0 || a.ExitVelocity <= 0 {
		t.Errorf("un-choked discharge must have positive flow, got m=%g v=%g", a.MassFlow, a.ExitVelocity)
	}
}

// TestChokedMassFlowMatchesFlux checks the nozzle mass flow equals the
// choked flux times the throat area and discharge coefficient.
func TestChokedMassFlowMatchesFlux(t *testing.T) {
	g := gas.Air()
	spec := New(5e-4).WithDischargeCoefficient(0.95)
	st := Stagnation{Pressure: 300000, Temp: 350}
	a := DischargeState(g, spec, st, 20000)
	want := g.ChokedFlux(st.Pressure, st.Temp) * spec.ThroatArea * 0.95
	if math.Abs(a.MassFlow-want)/want > 1e-9 {
		t.Errorf("mass flow %g does not match choked flux scaling %g", a.MassFlow, want)
	}
}

// TestInvalidAreaRejected verifies that non-positive geometry returns an
// error.
func TestInvalidAreaRejected(t *testing.T) {
	spec := New(-1e-3)
	if err := spec.Validate(); err == nil {
		t.Errorf("expected error for negative throat area, got nil")
	}
	spec = New(5e-4).WithExitArea(3e-4)
	if err := spec.Validate(); err == nil {
		t.Errorf("expected error for exit area below throat area, got nil")
	}
}

// TestVelocityRatioBounded checks the velocity ratio stays in a physical
// band across choke and sub-critical conditions.
func TestVelocityRatioBounded(t *testing.T) {
	g := gas.Air()
	spec := New(5e-4)
	st := Stagnation{Pressure: 400000, Temp: 400}
	for _, pBack := range []float64{20000, 50000, 100000, 200000, 300000} {
		a := DischargeState(g, spec, st, pBack)
		vr := VelocityRatio(g, a)
		if vr <= 0 || vr > 1.000001 {
			t.Errorf("velocity ratio %g outside (0,1] at back pressure %g", vr, pBack)
		}
	}
}

// TestExitMachOnBranch checks the exit Mach number is one at choke and
// below one in the sub-critical band.
func TestExitMachOnBranch(t *testing.T) {
	g := gas.Air()
	spec := New(5e-4)
	st := Stagnation{Pressure: 120000, Temp: 400}
	choked := DischargeState(g, spec, st, 40000)
	if math.Abs(choked.ExitMach-1.0) > 1e-9 {
		t.Errorf("choked exit Mach %g not 1", choked.ExitMach)
	}
	sub := DischargeState(g, spec, st, 100000)
	if sub.ExitMach >= 1 || sub.ExitMach <= 0 {
		t.Errorf("sub-critical exit Mach %g not in (0,1)", sub.ExitMach)
	}
}
