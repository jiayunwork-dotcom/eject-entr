package engine

import "encoding/json"

// AirEjector returns the built-in air ejector example that ships with the
// repository. The motive stream is taken hotter than the entrained stream,
// which is the usual arrangement for an air ejector. The numbers are chosen
// so the entrainment ratio lands in the common 0.2-2 band for an air-on-air
// ejector.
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

// MarshalExample renders a case as indented JSON for the example files.
func MarshalExample(c Case) ([]byte, error) {
	return json.MarshalIndent(c, "", "  ")
}
