package engine

type Case struct {
	Fluid string  `json:"fluid,omitempty"`
	Gamma float64 `json:"gamma,omitempty"`
	GasR  float64 `json:"gas_constant,omitempty"`

	Primary   PrimarySpec   `json:"primary"`
	Secondary SecondarySpec `json:"secondary"`
	Mixer     MixerSpec     `json:"mixer"`
}

type PrimarySpec struct {
	StagnationPressurePa   float64 `json:"stagnation_pressure_pa,omitempty"`
	StagnationTemperatureK float64 `json:"stagnation_temperature_k,omitempty"`
	ThroatAreaM2           float64 `json:"throat_area_m2,omitempty"`
	ExitAreaM2             float64 `json:"exit_area_m2,omitempty"`
	DischargeCoefficient   float64 `json:"discharge_coefficient,omitempty"`
}

type SecondarySpec struct {
	StagnationPressurePa   float64 `json:"stagnation_pressure_pa,omitempty"`
	StagnationTemperatureK float64 `json:"stagnation_temperature_k,omitempty"`
}

type MixerSpec struct {
	AreaM2 float64 `json:"area_m2,omitempty"`
}

type PressureUnit string

type PrimarySpecWithUnit struct {
	StagnationPressure float64      `json:"stagnation_pressure,omitempty"`
	PressureUnit       PressureUnit `json:"pressure_unit,omitempty"`
	StagnationTemp     float64      `json:"stagnation_temperature_k,omitempty"`
	ThroatAreaM2       float64      `json:"throat_area_m2,omitempty"`
}

type SecondarySpecWithUnit struct {
	StagnationPressure float64      `json:"stagnation_pressure,omitempty"`
	PressureUnit       PressureUnit `json:"pressure_unit,omitempty"`
	StagnationTemp     float64      `json:"stagnation_temperature_k,omitempty"`
}

func (c Case) areaRatio() float64 {
	if c.Primary.ThroatAreaM2 <= 0 {
		return 0
	}
	return c.Mixer.AreaM2 / c.Primary.ThroatAreaM2
}
