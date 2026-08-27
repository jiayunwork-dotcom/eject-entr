package gas

import "math"

type StagnationState struct {
	Pressure float64
	Temp     float64
}

func (s StagnationState) Validate() error {
	if s.Pressure <= 0 {
		return &PressureError{Name: "stagnation pressure", Value: s.Pressure}
	}
	if s.Temp <= 0 {
		return &TempError{Value: s.Temp}
	}
	return nil
}

type PressureError struct {
	Name  string
	Value float64
}

func (e *PressureError) Error() string {
	return "gas: " + e.Name + " must be positive, got " + ftoa(e.Value)
}

type TempError struct {
	Value float64
}

func (e *TempError) Error() string {
	return "gas: stagnation temperature must be positive, got " + ftoa(e.Value)
}

func ConvertPressure(value float64, from, to string) (float64, error) {
	pa, err := PressureToPascal(value, from)
	if err != nil {
		return 0, err
	}
	switch to {
	case "pa":
		return pa, nil
	case "kpa":
		return pa / 1000.0, nil
	case "bar":
		return pa / 100000.0, nil
	case "atm":
		return pa / 101325.0, nil
	case "psia":
		return pa / 6894.757, nil
	default:
		return 0, &UnitError{Unit: to}
	}
}

func PressureToPascal(value float64, unit string) (float64, error) {
	switch unit {
	case "pa", "pascal", "Pa":
		return value, nil
	case "kpa", "kPa":
		return value * 1000.0, nil
	case "bar":
		return value * 100000.0, nil
	case "atm":
		return value * 101325.0, nil
	case "psia":
		return value * 6894.757, nil
	default:
		return 0, &UnitError{Unit: unit}
	}
}

type UnitError struct {
	Unit string
}

func (e *UnitError) Error() string {
	return "gas: unsupported pressure unit " + e.Unit
}

func FormatPressure(pa float64) string {
	if pa >= 1e6 {
		return trimFloat(pa/1e6) + " MPa"
	}
	if pa >= 1e3 {
		return trimFloat(pa/1e3) + " kPa"
	}
	return trimFloat(pa) + " Pa"
}

func trimFloat(v float64) string {
	if math.Abs(v-math.Round(v)) < 1e-9 {
		return ftoa(math.Round(v))
	}
	return ftoa(v)
}
