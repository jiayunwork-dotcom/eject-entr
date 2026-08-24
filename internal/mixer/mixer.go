package mixer

import (
	"fmt"

	"eject-entr/internal/gas"
	"eject-entr/internal/nozzle"
)

// SecondaryStream is the entrained flow supplied to the mixing chamber.
type SecondaryStream struct {
	StagnationPressure float64 // absolute, Pa
	StagnationTemp     float64 // K
}

// Validate rejects a secondary stream that cannot enter the chamber.
func (s SecondaryStream) Validate() error {
	if s.StagnationPressure <= 0 {
		return &BackflowError{Reason: "secondary stagnation pressure must be positive"}
	}
	if s.StagnationTemp <= 0 {
		return &BackflowError{Reason: "secondary stagnation temperature must be positive"}
	}
	return nil
}

// Config controls the numerical search. The defaults are chosen so the
// fixed-point iteration converges for typical air ejector conditions.
type Config struct {
	// Relaxation damps the mixing pressure update, 0 < r < 1.
	Relaxation float64
	// MaxOuter is the iteration cap for the mixing pressure loop.
	MaxOuter int
	// MaxInner is the iteration cap for the velocity search.
	MaxInner int
	// Tol is the relative convergence tolerance.
	Tol float64
}

// DefaultConfig returns the standard solver settings.
func DefaultConfig() Config {
	return Config{
		Relaxation: 0.45,
		MaxOuter:   400,
		MaxInner:   200,
		Tol:        1e-8,
	}
}

// WithRelaxation returns a copy of the config with a different damping
// factor.
func (c Config) WithRelaxation(r float64) Config {
	c.Relaxation = r
	return c
}

// Validate ensures the config values are usable.
func (c Config) Validate() error {
	if c.Relaxation <= 0 || c.Relaxation >= 1 {
		return fmt.Errorf("mixer: relaxation must be in (0,1), got %g", c.Relaxation)
	}
	if c.MaxOuter < 1 || c.MaxInner < 1 {
		return fmt.Errorf("mixer: iteration caps must be positive")
	}
	if c.Tol <= 0 {
		return fmt.Errorf("mixer: tolerance must be positive")
	}
	return nil
}

// Geometry bundles the areas that define the mixing chamber.
type Geometry struct {
	// MixingArea is the constant-area duct cross section, m^2.
	MixingArea float64
	// PrimaryExitArea is the primary nozzle outlet area, m^2. The
	// secondary inlet annulus is MixingArea - PrimaryExitArea.
	PrimaryExitArea float64
}

// SecondaryArea returns the annulus available for the secondary stream.
func (g Geometry) SecondaryArea() float64 {
	return g.MixingArea - g.PrimaryExitArea
}

// AreaRatio returns the mixing chamber to throat area ratio, the classic
// ejector design parameter.
func (g Geometry) AreaRatio(throatArea float64) float64 {
	if throatArea <= 0 {
		return 0
	}
	return g.MixingArea / throatArea
}

// Validate rejects geometry with no secondary flow path.
func (g Geometry) Validate() error {
	if g.MixingArea <= 0 {
		return fmt.Errorf("mixer: mixing chamber area must be positive, got %g", g.MixingArea)
	}
	if g.PrimaryExitArea <= 0 {
		return fmt.Errorf("mixer: primary exit area must be positive, got %g", g.PrimaryExitArea)
	}
	if g.SecondaryArea() <= 0 {
		return fmt.Errorf("mixer: secondary annulus must be positive, got %g", g.SecondaryArea())
	}
	return nil
}

// Problem bundles every input required by the solver.
type Problem struct {
	Gas       gas.Gas
	Primary   nozzle.Spec
	PrimaryStag nozzle.Stagnation
	Secondary SecondaryStream
	Mix       Geometry
	// Entrainment optionally overrides the shear law. A zero value
	// selects the default coefficient.
	Entrainment Entrainment
}

// Validate checks the whole problem before the iteration starts.
func (p Problem) Validate() error {
	if err := p.Gas.Validate(); err != nil {
		return err
	}
	if err := p.Primary.Validate(); err != nil {
		return err
	}
	if err := p.PrimaryStag.Validate(); err != nil {
		return err
	}
	if err := p.Secondary.Validate(); err != nil {
		return err
	}
	if err := p.Mix.Validate(); err != nil {
		return err
	}
	if p.PrimaryStag.Pressure <= p.Secondary.StagnationPressure {
		return &BackflowError{Reason: "primary stagnation pressure must exceed the secondary stagnation pressure"}
	}
	return nil
}
