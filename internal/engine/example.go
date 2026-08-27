package engine

import "encoding/json"

func AirEjector() Case {
	return Case{
		Fluid: "air",
		Primary: PrimarySpec{
			StagnationPressurePa:   400000,
			StagnationTemperatureK: 400,
			ThroatAreaM2:           0.0005,
		},
		Secondary: SecondarySpec{
			StagnationPressurePa:   101325,
			StagnationTemperatureK: 300,
		},
		Mixer: MixerSpec{
			AreaM2: 0.0015,
		},
	}
}

func MarshalExample(c Case) ([]byte, error) {
	return json.MarshalIndent(c, "", "  ")
}
