package engine

import (
	"math"
	"strings"
	"testing"

	"eject-entr/internal/mixer"
)

// TestExampleInCommonBand checks the shipped air ejector example produces
// an entrainment ratio in the common 0.2-2 band.
func TestExampleInCommonBand(t *testing.T) {
	r, err := Evaluate(AirEjector())
	if err != nil {
		t.Fatalf("Evaluate(example) error: %v", err)
	}
	if r.EntrainmentRatio < 0.2 || r.EntrainmentRatio > 2.0 {
		t.Errorf("omega = %g outside the common band (0.2, 2)", r.EntrainmentRatio)
	}
	if r.MixMach <= 0 {
		t.Errorf("mixed Mach number %g not positive", r.MixMach)
	}
}

// TestPrimaryPressureRaisesEntrainment pins the behavioural rule that
// raising the working stagnation pressure while the primary stream is
// un-choked raises omega.
func TestPrimaryPressureRaisesEntrainment(t *testing.T) {
	c := AirEjector()
	c.Mixer.AreaM2 = 1.5 * c.Primary.ThroatAreaM2
	c.Primary.StagnationPressurePa = 120000
	low, err := Evaluate(c)
	if err != nil {
		t.Fatalf("Evaluate(low) error: %v", err)
	}
	c.Primary.StagnationPressurePa = 130000
	high, err := Evaluate(c)
	if err != nil {
		t.Fatalf("Evaluate(high) error: %v", err)
	}
	if low.PrimaryChoked {
		t.Fatalf("low-pressure case should be un-choked, got choked")
	}
	if high.PrimaryChoked {
		t.Fatalf("high-pressure case should be un-choked, got choked")
	}
	if high.EntrainmentRatio <= low.EntrainmentRatio {
		t.Errorf("omega %.6f at p0p=130000 should exceed omega %.6f at p0p=120000",
			high.EntrainmentRatio, low.EntrainmentRatio)
	}
}

// TestAreaRatioRaisesEntrainment pins the behavioural rule that a larger
// mixing-to-throat area ratio raises omega before hitting a limit.
func TestAreaRatioRaisesEntrainment(t *testing.T) {
	base, err := Evaluate(AirEjector())
	if err != nil {
		t.Fatalf("Evaluate(base) error: %v", err)
	}
	wider := WithAreaRatio(AirEjector(), 1.3)
	widerR, err := Evaluate(wider)
	if err != nil {
		t.Fatalf("Evaluate(wider) error: %v", err)
	}
	if widerR.EntrainmentRatio <= base.EntrainmentRatio {
		t.Errorf("omega %.6f at larger area ratio should exceed omega %.6f at base",
			widerR.EntrainmentRatio, base.EntrainmentRatio)
	}
}

// TestSecondaryPressureLimit verifies that lowering the secondary pressure
// does not raise omega beyond the secondary choking limit.
func TestSecondaryPressureLimit(t *testing.T) {
	base, err := Evaluate(AirEjector())
	if err != nil {
		t.Fatalf("Evaluate(base) error: %v", err)
	}
	lower := WithSecondaryPressure(AirEjector(), 0.9)
	lowerR, err := Evaluate(lower)
	if err != nil {
		t.Fatalf("Evaluate(lower) error: %v", err)
	}
	if lowerR.EntrainmentRatio > base.EntrainmentRatio {
		t.Errorf("omega %.6f at lower secondary pressure should not exceed omega %.6f at base",
			lowerR.EntrainmentRatio, base.EntrainmentRatio)
	}
}

// TestChokedEntrainmentCapped verifies that once the primary stream chokes,
// raising the supply pressure does not make omega grow without bound.
func TestChokedEntrainmentCapped(t *testing.T) {
	base, err := Evaluate(AirEjector())
	if err != nil {
		t.Fatalf("Evaluate(base) error: %v", err)
	}
	up := WithPrimaryPressure(AirEjector(), 1.2)
	upR, err := Evaluate(up)
	if err != nil {
		t.Fatalf("Evaluate(up) error: %v", err)
	}
	if !base.PrimaryChoked || !upR.PrimaryChoked {
		t.Fatalf("both cases must run with the primary choked")
	}
	if upR.EntrainmentRatio > base.EntrainmentRatio*(1+1e-9) {
		t.Errorf("omega %.6f at higher supply should be capped at omega %.6f",
			upR.EntrainmentRatio, base.EntrainmentRatio)
	}
}

// TestBackflowError verifies that a too-low secondary pressure produces a
// back-flow error instead of a bogus entrainment number.
func TestBackflowError(t *testing.T) {
	c := WithSecondaryPressure(AirEjector(), 0.7)
	_, err := Evaluate(c)
	if err == nil {
		t.Fatalf("expected back-flow error for p0s x0.7, got nil")
	}
	if !strings.Contains(err.Error(), "back-flow") && !strings.Contains(err.Error(), "backflow") {
		t.Errorf("error message %q should mention back-flow", err.Error())
	}
}

// TestInvalidInputRejected checks every invalid input class surfaces as an
// error: zero working pressure, negative throat area, negative secondary
// pressure, area ratio at or below unity.
func TestInvalidInputRejected(t *testing.T) {
	cases := []struct {
		name string
		mut  func(*Case)
	}{
		{"zero primary pressure", func(c *Case) { c.Primary.StagnationPressurePa = 0 }},
		{"negative primary pressure", func(c *Case) { c.Primary.StagnationPressurePa = -20000 }},
		{"negative throat area", func(c *Case) { c.Primary.ThroatAreaM2 = -1e-3 }},
		{"negative secondary pressure", func(c *Case) { c.Secondary.StagnationPressurePa = -10000 }},
		{"area ratio equal to one", func(c *Case) { c.Mixer.AreaM2 = c.Primary.ThroatAreaM2 }},
		{"primary below secondary", func(c *Case) {
			c.Primary.StagnationPressurePa = 50000
			c.Secondary.StagnationPressurePa = 100000
		}},
	}
	for _, tc := range cases {
		c := AirEjector()
		tc.mut(&c)
		if _, err := Evaluate(c); err == nil {
			t.Errorf("%s: expected an error, got nil", tc.name)
		}
	}
}

// TestSecondaryMassNotZero verifies the secondary stream mass is not
// silently dropped when the secondary flow path exists.
func TestSecondaryMassNotZero(t *testing.T) {
	r, err := Evaluate(AirEjector())
	if err != nil {
		t.Fatalf("Evaluate error: %v", err)
	}
	if r.SecondaryMass <= 0 {
		t.Errorf("secondary mass %g must be positive", r.SecondaryMass)
	}
}

// TestMomentumConservationAtEngineLevel checks the momentum balance holds
// for the engine result.
func TestMomentumConservationAtEngineLevel(t *testing.T) {
	r, err := Evaluate(AirEjector())
	if err != nil {
		t.Fatalf("Evaluate error: %v", err)
	}
	mr := mixer.Result{
		PrimaryMass:       r.PrimaryMass,
		PrimaryVelocity:   r.PrimaryVelocity,
		SecondaryMass:     r.SecondaryMass,
		SecondaryVelocity: r.SecondaryVelocity,
		MixVelocity:       r.MixVelocity,
	}
	if res := mixer.MomentumResidual(mr); math.Abs(res) > 1e-12 {
		t.Errorf("momentum residual %g not near zero", res)
	}
}

// TestOutputFieldsPresent checks the report includes omega, the choking
// status and the mixed Mach number as required by the CLI contract.
func TestOutputFieldsPresent(t *testing.T) {
	c := AirEjector()
	r, err := Evaluate(c)
	if err != nil {
		t.Fatalf("Evaluate error: %v", err)
	}
	report := Report(c, r)
	for _, field := range []string{"omega", "entrainment", "choked", "Mach"} {
		if !strings.Contains(report, field) {
			t.Errorf("report is missing %q", field)
		}
	}
	if !strings.Contains(ShortReport(r), "omega") {
		t.Errorf("short report is missing omega")
	}
}

// TestParseJSON checks the case file schema parses correctly.
func TestParseJSON(t *testing.T) {
	data := []byte(`{
	  "fluid": "air",
	  "primary": {"stagnation_pressure_pa": 400000, "stagnation_temperature_k": 400, "throat_area_m2": 0.0005},
	  "secondary": {"stagnation_pressure_pa": 101325, "stagnation_temperature_k": 300},
	  "mixer": {"area_m2": 0.0015}
	}`)
	c, err := Parse(data)
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}
	if c.Primary.ThroatAreaM2 != 0.0005 || c.Mixer.AreaM2 != 0.0015 {
		t.Errorf("parsed areas wrong: %+v", c)
	}
	r, err := Evaluate(c)
	if err != nil {
		t.Fatalf("Evaluate(parsed) error: %v", err)
	}
	if r.EntrainmentRatio <= 0 {
		t.Errorf("parsed case produced omega %g", r.EntrainmentRatio)
	}
}
