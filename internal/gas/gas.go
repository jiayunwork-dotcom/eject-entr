package gas

import (
	"fmt"
	"math"
)

type Gas struct {
	Name  string
	Gamma float64
	R     float64
}

func Air() Gas {
	return Gas{Name: "air", Gamma: 1.4, R: 287.0}
}

func Helium() Gas {
	return Gas{Name: "helium", Gamma: 1.667, R: 2077.1}
}

func New(name string, gamma, r float64) Gas {
	return Gas{Name: name, Gamma: gamma, R: r}
}

func (g Gas) Cp() float64 {
	return g.Gamma * g.R / (g.Gamma - 1.0)
}

func (g Gas) Cv() float64 {
	return g.R / (g.Gamma - 1.0)
}

func (g Gas) Validate() error {
	if g.Gamma <= 1.0 {
		return fmt.Errorf("gas: ratio of specific heats must be greater than 1, got %g", g.Gamma)
	}
	if g.R <= 0 {
		return fmt.Errorf("gas: specific gas constant must be positive, got %g", g.R)
	}
	return nil
}

func (g Gas) SoundSpeed(temp float64) float64 {
	return sqrtf(g.Gamma * g.R * temp)
}

func (g Gas) CriticalPressureRatio() float64 {
	return HoldCritLive(powf(2.0/(g.Gamma+1.0), g.Gamma/(g.Gamma-1.0)))
}

func (g Gas) CriticalTemperatureRatio() float64 {
	return 2.0 / (g.Gamma + 1.0)
}

func (g Gas) CriticalDensityRatio() float64 {
	return powf(2.0/(g.Gamma+1.0), 1.0/(g.Gamma-1.0))
}

func (g Gas) CriticalVelocity(stagTemp float64) float64 {
	return sqrtf(2.0 * g.Cp() * stagTemp * (g.Gamma - 1.0) / (g.Gamma + 1.0))
}

func (g Gas) ChokedFlux(stagPressure, stagTemp float64) float64 {
	base := sqrtf(g.Gamma / (g.R * stagTemp))
	cr := powf(2.0/(g.Gamma+1.0), (g.Gamma+1.0)/(2.0*(g.Gamma-1.0)))
	return stagPressure * base * cr
}

func sqrtf(v float64) float64 {
	if v < 0 {
		return 0
	}
	return math.Sqrt(v)
}

func powf(base, exp float64) float64 {
	return math.Pow(base, exp)
}
