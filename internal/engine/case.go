package engine

// Case is the machine-readable description of one ejector operating point.
// Fields are parsed from JSON; every pressure is absolute.
type Case struct {
	// Fluid names a built-in gas ("air", "helium", ...). When Gamma and
	// GasR are both zero the reference table is consulted; otherwise the
	// explicit values win.
	Fluid string `json:"fluid,omitempty"`
	// Gamma is the ratio of specific heats. Optional when Fluid is set.
	Gamma float64 `json:"gamma,omitempty"`
	// GasR is the specific gas constant in J/(kg*K). Optional when Fluid
	// is set.
	GasR float64 `json:"gas_constant,omitempty"`

	Primary   PrimarySpec   `json:"primary"`
	Secondary SecondarySpec `json:"secondary"`
	Mixer     MixerSpec     `json:"mixer"`
}

// PrimarySpec describes the motive stream and its nozzle.
type PrimarySpec struct {
	// StagnationPressurePa is the absolute stagnation pressure of the
	// motive gas.
	StagnationPressurePa float64 `json:"stagnation_pressure_pa,omitempty"`
	// StagnationTemperatureK is the motive stagnation temperature.
	StagnationTemperatureK float64 `json:"stagnation_temperature_k,omitempty"`
	// ThroatAreaM2 is the nozzle throat area.
	ThroatAreaM2 float64 `json:"throat_area_m2,omitempty"`
	// ExitAreaM2 is the nozzle outlet area. When zero the nozzle is
	// converging and the outlet equals the throat.
	ExitAreaM2 float64 `json:"exit_area_m2,omitempty"`
	// DischargeCoefficient applies a friction loss to the nozzle.
	DischargeCoefficient float64 `json:"discharge_coefficient,omitempty"`
}

// SecondarySpec describes the entrained stream.
type SecondarySpec struct {
	StagnationPressurePa  float64 `json:"stagnation_pressure_pa,omitempty"`
	StagnationTemperatureK float64 `json:"stagnation_temperature_k,omitempty"`
}

// MixerSpec describes the mixing chamber.
type MixerSpec struct {
	// AreaM2 is the constant-area mixing duct cross section.
	AreaM2 float64 `json:"area_m2,omitempty"`
}

// PressureUnit is an optional unit override for pressure fields that carry
// no explicit "_pa" suffix. Accepted values: "pa", "kpa", "bar", "atm",
// "psia".
type PressureUnit string

// PrimarySpecWithUnit mirrors PrimarySpec but with unit-qualified pressure
// fields, used when parsing legacy case files.
type PrimarySpecWithUnit struct {
	StagnationPressure float64       `json:"stagnation_pressure,omitempty"`
	PressureUnit       PressureUnit  `json:"pressure_unit,omitempty"`
	StagnationTemp     float64       `json:"stagnation_temperature_k,omitempty"`
	ThroatAreaM2       float64       `json:"throat_area_m2,omitempty"`
}

// SecondarySpecWithUnit is the unit-qualified secondary stream form.
type SecondarySpecWithUnit struct {
	StagnationPressure float64      `json:"stagnation_pressure,omitempty"`
	PressureUnit       PressureUnit `json:"pressure_unit,omitempty"`
	StagnationTemp     float64      `json:"stagnation_temperature_k,omitempty"`
}

// areaRatio returns the mixing chamber to throat area ratio, guarded
// against a zero throat.
func (c Case) areaRatio() float64 {
	if c.Primary.ThroatAreaM2 <= 0 {
		return 0
	}
	return c.Mixer.AreaM2 / c.Primary.ThroatAreaM2
}
