package engine

import (
	"testing"
)

func TestPrimaryPressureSweepReturnsPoints(t *testing.T) {
	c := AirEjector()
	c.Mixer.AreaM2 = 1.5 * c.Primary.ThroatAreaM2
	c.Primary.StagnationPressurePa = 120000
	points, err := Sweep(c, "primary_pressure", 0.95, 1.05, 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(points) != 5 {
		t.Fatalf("points=%d", len(points))
	}
	for i, p := range points {
		if p.Error != "" {
			t.Fatalf("point %d error: %s", i, p.Error)
		}
		if p.EntrainmentRatio <= 0 || p.MixMach <= 0 {
			t.Fatalf("point %d omega=%v mach=%v", i, p.EntrainmentRatio, p.MixMach)
		}
	}
	if points[len(points)-1].EntrainmentRatio <= points[0].EntrainmentRatio {
		t.Fatalf("omega %.6f -> %.6f should rise in un-choked band",
			points[0].EntrainmentRatio, points[len(points)-1].EntrainmentRatio)
	}
}

func TestSweepRejectsUnknownVariable(t *testing.T) {
	if _, err := Sweep(AirEjector(), "unknown", 0.9, 1.1, 3); err == nil {
		t.Fatal("expected error")
	}
}
