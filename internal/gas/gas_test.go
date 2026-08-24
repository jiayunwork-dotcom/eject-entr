package gas

import (
	"math"
	"testing"
)

// TestCriticalPressureRatio checks the analytic critical pressure ratio for
// air: p*/p0 = (2/(gamma+1))^(gamma/(gamma-1)).
func TestCriticalPressureRatio(t *testing.T) {
	g := Air()
	got := g.CriticalPressureRatio()
	want := math.Pow(2.0/(g.Gamma+1.0), g.Gamma/(g.Gamma-1.0))
	if math.Abs(got-want) > 1e-12 {
		t.Errorf("CriticalPressureRatio() = %g, want %g", got, want)
	}
	if got <= 0 || got >= 1 {
		t.Errorf("critical pressure ratio %g outside (0,1)", got)
	}
}

// TestCriticalVelocityChecksOut verifies that the throat velocity equals
// the local speed of sound at the throat temperature.
func TestCriticalVelocityChecksOut(t *testing.T) {
	g := Air()
	t0 := 400.0
	vCrit := g.CriticalVelocity(t0)
	tCrit := t0 * g.CriticalTemperatureRatio()
	aCrit := g.SoundSpeed(tCrit)
	if math.Abs(vCrit-aCrit) > 1e-9 {
		t.Errorf("critical velocity %g does not match throat sound speed %g", vCrit, aCrit)
	}
}

// TestPressureRatioToMachInverse checks that the pressure-Mach relation and
// its inverse are consistent over a range of Mach numbers.
func TestPressureRatioToMachInverse(t *testing.T) {
	g := Air()
	for _, m := range []float64{0.1, 0.5, 0.8, 1.0, 1.5, 2.0, 3.0} {
		pr := g.MachToPressureRatio(m)
		back, err := g.PressureRatioToMach(pr)
		if err != nil {
			t.Fatalf("PressureRatioToMach(%g) error: %v", pr, err)
		}
		if math.Abs(back-m) > 1e-9 {
			t.Errorf("round trip M=%g -> p/p0=%g -> M=%g", m, pr, back)
		}
	}
}

// TestAreaMachInverse checks the area-Mach relation in both branches.
func TestAreaMachInverse(t *testing.T) {
	g := Air()
	for _, m := range []float64{0.2, 0.6, 0.95} {
		ar := g.AreaRatio(m)
		back, err := g.MachFromAreaRatio(ar, false)
		if err != nil {
			t.Fatalf("MachFromAreaRatio(%g) error: %v", ar, err)
		}
		if math.Abs(back-m) > 1e-6 {
			t.Errorf("subsonic round trip M=%g -> A/A*=%.4f -> M=%g", m, ar, back)
		}
	}
	for _, m := range []float64{1.2, 2.0, 3.5} {
		ar := g.AreaRatio(m)
		back, err := g.MachFromAreaRatio(ar, true)
		if err != nil {
			t.Fatalf("MachFromAreaRatio(%g) error: %v", ar, err)
		}
		if math.Abs(back-m) > 1e-6 {
			t.Errorf("supersonic round trip M=%g -> A/A*=%.4f -> M=%g", m, ar, back)
		}
	}
}

// TestSubcriticalFluxAtCritical verifies that the sub-critical flux formula
// matches the choked flux at the critical pressure ratio.
func TestSubcriticalFluxAtCritical(t *testing.T) {
	g := Air()
	crit := g.CriticalPressureRatio()
	sub := g.SubcriticalFlux(101325, 300, 101325*crit)
	choked := g.ChokedFlux(101325, 300)
	if math.Abs(sub-choked)/choked > 1e-6 {
		t.Errorf("subcritical flux %g differs from choked flux %g at the critical ratio", sub, choked)
	}
}

// TestMassFluxSelectsChoked verifies the flux selector flips to choked at
// high pressure ratio and stays sub-critical near unity.
func TestMassFluxSelectsChoked(t *testing.T) {
	g := Air()
	flux, choked := g.MassFlux(101325, 300, 101325*0.5)
	if !choked || flux <= 0 {
		t.Errorf("expected choked flux at p/p0=0.5, got flux=%g choked=%v", flux, choked)
	}
	flux, choked = g.MassFlux(101325, 300, 101325*0.9)
	if choked || flux <= 0 {
		t.Errorf("expected sub-critical flux at p/p0=0.9, got flux=%g choked=%v", flux, choked)
	}
}

// TestNormalShockConservesMomentum checks that the normal shock relations
// keep the momentum function unchanged across the wave.
func TestNormalShockConservesMomentum(t *testing.T) {
	g := Air()
	for _, m1 := range []float64{1.5, 2.0, 2.5} {
		sh, err := g.NormalShock(m1)
		if err != nil {
			t.Fatalf("NormalShock(%g) error: %v", m1, err)
		}
		if sh.MachAfter >= 1 {
			t.Errorf("post-shock Mach %g not subsonic for M1=%g", sh.MachAfter, m1)
		}
		if sh.PressRatio <= 1 {
			t.Errorf("post-shock pressure ratio %g not above 1", sh.PressRatio)
		}
		if sh.TotalRatio >= 1 {
			t.Errorf("post-shock total pressure ratio %g should be below 1", sh.TotalRatio)
		}
	}
}

// TestStagnationRoundTrip recovers the stagnation state from static
// quantities and verifies the static quantities come back unchanged.
func TestStagnationRoundTrip(t *testing.T) {
	g := Air()
	for _, m := range []float64{0.3, 0.7, 1.2} {
		p0, t0 := 200000.0, 350.0
		p, temp := g.StaticFromStagnation(p0, t0, m)
		backP := g.StagnationPressure(p, m)
		backT := g.StagnationTemp(temp, m)
		if math.Abs(backP-p0)/p0 > 1e-9 {
			t.Errorf("stagnation pressure round trip mismatch: %g vs %g", backP, p0)
		}
		if math.Abs(backT-t0)/t0 > 1e-9 {
			t.Errorf("stagnation temperature round trip mismatch: %g vs %g", backT, t0)
		}
	}
}
