package snapshot

import (
	"os"
	"path/filepath"
	"testing"

	"eject-entr/internal/engine"
)

func TestCaseRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "case.json")
	c := engine.AirEjector()
	if err := SaveCase(path, c); err != nil {
		t.Fatal(err)
	}
	got, err := LoadCase(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.Primary.StagnationPressurePa != c.Primary.StagnationPressurePa {
		t.Fatalf("pressure=%v", got.Primary.StagnationPressurePa)
	}
}

func TestResultRoundTripHitsDisk(t *testing.T) {
	dir := t.TempDir()
	res, err := RoundTrip(dir, engine.AirEjector())
	if err != nil {
		t.Fatal(err)
	}
	if res.EntrainmentRatio <= 0 {
		t.Fatalf("omega=%v", res.EntrainmentRatio)
	}
	if _, err := os.Stat(filepath.Join(dir, "case.json")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "result.json")); err != nil {
		t.Fatal(err)
	}
}

func TestCorruptCaseRejected(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "case.json")
	if err := SaveCase(path, engine.AirEjector()); err != nil {
		t.Fatal(err)
	}
	if err := TruncateCorrupt(path, 12); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadCase(path); err == nil {
		t.Fatal("expected corrupt reject")
	}
}

func TestAtomicReplaceKeepsReadable(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "case.json")
	c := engine.AirEjector()
	if err := SaveCase(path, c); err != nil {
		t.Fatal(err)
	}
	c.Primary.StagnationPressurePa = 450000
	if err := SaveCase(path, c); err != nil {
		t.Fatal(err)
	}
	got, err := LoadCase(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.Primary.StagnationPressurePa != 450000 {
		t.Fatalf("got %v", got.Primary.StagnationPressurePa)
	}
}
