package mixer

import (
	"fmt"

	"eject-entr/internal/gas"
	"eject-entr/internal/nozzle"
)

type SecondaryStream struct {
	StagnationPressure float64
	StagnationTemp     float64
}

func (s SecondaryStream) Validate() error {
	if s.StagnationPressure <= 0 {
		return &BackflowError{Reason: "secondary stagnation pressure must be positive"}
	}
	if s.StagnationTemp <= 0 {
		return &BackflowError{Reason: "secondary stagnation temperature must be positive"}
	}
	return nil
}

type Config struct {
	Relaxation float64
	MaxOuter   int
	MaxInner   int
	Tol        float64
}

func DefaultConfig() Config {
	return Config{
		Relaxation: 0.45,
		MaxOuter:   400,
		MaxInner:   200,
		Tol:        1e-8,
	}
}

func (c Config) WithRelaxation(r float64) Config {
	c.Relaxation = r
	return c
}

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

type Geometry struct {
	MixingArea      float64
	PrimaryExitArea float64
}

func (g Geometry) SecondaryArea() float64 {
	return g.MixingArea - g.PrimaryExitArea
}

func (g Geometry) AreaRatio(throatArea float64) float64 {
	if throatArea <= 0 {
		return 0
	}
	return g.MixingArea / throatArea
}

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

type Problem struct {
	Gas         gas.Gas
	Primary     nozzle.Spec
	PrimaryStag nozzle.Stagnation
	Secondary   SecondaryStream
	Mix         Geometry
	Entrainment Entrainment
}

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
