package engine

import (
	"fmt"

	"eject-entr/internal/gas"
	"eject-entr/internal/mixer"
	"eject-entr/internal/nozzle"
)

// ValidationError aggregates every input problem found in a case. The
// message lists the first offending field so the CLI can echo a precise
// reason to the user.
type ValidationError struct {
	Field string
	Value float64
	Why   string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("engine: invalid %s = %g (%s)", e.Field, e.Value, e.Why)
}

// ResolveGas builds the gas model from the case, consulting the reference
// table when the case does not carry explicit gamma and R.
func ResolveGas(c Case) (gas.Gas, error) {
	if c.Gamma > 0 && c.GasR > 0 {
		return gas.New(c.Fluid, c.Gamma, c.GasR), nil
	}
	if c.Fluid == "" {
		return gas.Gas{}, &ValidationError{Field: "fluid", Value: 0, Why: "provide fluid name or explicit gamma/R"}
	}
	ref, ok := gas.Lookup(c.Fluid)
	if !ok {
		return gas.Gas{}, &ValidationError{Field: "fluid", Value: 0, Why: "unknown gas, provide gamma and gas_constant instead"}
	}
	return gas.FromReference(ref), nil
}

// Validate checks every field of a case against the physical constraints of
// the model. Each failing field returns a ValidationError with a reason
// that the CLI prints verbatim.
func Validate(c Case) error {
	g, err := ResolveGas(c)
	if err != nil {
		return err
	}
	if err := g.Validate(); err != nil {
		return err
	}
	if c.Primary.StagnationPressurePa <= 0 {
		return &ValidationError{
			Field: "primary.stagnation_pressure", Value: c.Primary.StagnationPressurePa,
			Why: "stagnation pressure must be positive",
		}
	}
	if c.Primary.StagnationTemperatureK <= 0 {
		return &ValidationError{
			Field: "primary.stagnation_temperature", Value: c.Primary.StagnationTemperatureK,
			Why: "stagnation temperature must be positive",
		}
	}
	if c.Primary.ThroatAreaM2 <= 0 {
		return &ValidationError{
			Field: "primary.throat_area", Value: c.Primary.ThroatAreaM2,
			Why: "throat area must be positive",
		}
	}
	if c.Primary.ExitAreaM2 > 0 && c.Primary.ExitAreaM2 < c.Primary.ThroatAreaM2 {
		return &ValidationError{
			Field: "primary.exit_area", Value: c.Primary.ExitAreaM2,
			Why: "exit area cannot be smaller than the throat area",
		}
	}
	if c.Secondary.StagnationPressurePa <= 0 {
		return &ValidationError{
			Field: "secondary.stagnation_pressure", Value: c.Secondary.StagnationPressurePa,
			Why: "secondary stagnation pressure must be positive",
		}
	}
	if c.Secondary.StagnationTemperatureK <= 0 {
		return &ValidationError{
			Field: "secondary.stagnation_temperature", Value: c.Secondary.StagnationTemperatureK,
			Why: "secondary stagnation temperature must be positive",
		}
	}
	if c.Mixer.AreaM2 <= 0 {
		return &ValidationError{
			Field: "mixer.area", Value: c.Mixer.AreaM2,
			Why: "mixing chamber area must be positive",
		}
	}
	if c.areaRatio() <= 1.0 {
		return &ValidationError{
			Field: "mixer.area / primary.throat_area", Value: c.areaRatio(),
			Why: "area ratio must be greater than 1 to leave a secondary annulus",
		}
	}
	if c.Primary.StagnationPressurePa <= c.Secondary.StagnationPressurePa {
		return &ValidationError{
			Field: "primary.stagnation_pressure", Value: c.Primary.StagnationPressurePa,
			Why: "primary pressure must exceed the secondary pressure to drive entrainment",
		}
	}
	return nil
}

// toProblem converts a validated case into the mixer problem form.
func toProblem(g gas.Gas, c Case) mixer.Problem {
	cd := c.Primary.DischargeCoefficient
	if cd <= 0 {
		cd = 1.0
	}
	exitArea := c.Primary.ExitAreaM2
	if exitArea <= 0 {
		exitArea = c.Primary.ThroatAreaM2
	}
	return mixer.Problem{
		Gas: g,
		Primary: nozzle.Spec{
			ThroatArea:           c.Primary.ThroatAreaM2,
			ExitArea:             exitArea,
			DischargeCoefficient: cd,
		},
		PrimaryStag: nozzle.Stagnation{
			Pressure: c.Primary.StagnationPressurePa,
			Temp:     c.Primary.StagnationTemperatureK,
		},
		Secondary: mixer.SecondaryStream{
			StagnationPressure: c.Secondary.StagnationPressurePa,
			StagnationTemp:     c.Secondary.StagnationTemperatureK,
		},
		Mix: mixer.Geometry{
			MixingArea:      c.Mixer.AreaM2,
			PrimaryExitArea: exitArea,
		},
	}
}
