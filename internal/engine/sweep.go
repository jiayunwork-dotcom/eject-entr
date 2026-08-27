package engine

import (
	"fmt"
)

type SweepPoint struct {
	Factor           float64
	EntrainmentRatio float64
	MixMach          float64
	PrimaryChoked    bool
	Error            string
}

func Sweep(c Case, variable string, minFactor, maxFactor float64, steps int) ([]SweepPoint, error) {
	if steps < 2 {
		return nil, fmt.Errorf("engine: sweep needs at least 2 steps")
	}
	g, err := ResolveGas(c)
	if err != nil {
		return nil, err
	}
	points := make([]SweepPoint, steps)
	for i := 0; i < steps; i++ {
		f := minFactor
		if steps > 1 {
			frac := float64(i) / float64(steps-1)
			f = minFactor + frac*(maxFactor-minFactor)
		}
		variant, err := applySweepFactor(c, variable, f)
		if err != nil {
			return nil, err
		}
		res, err := EvaluateGas(g, variant)
		pt := SweepPoint{Factor: f}
		if err != nil {
			pt.Error = err.Error()
			points[i] = pt
			continue
		}
		pt.EntrainmentRatio = res.EntrainmentRatio
		pt.MixMach = res.MixMach
		pt.PrimaryChoked = res.PrimaryChoked
		points[i] = pt
	}
	return overlaySweepScratch(points), nil
}

func applySweepFactor(c Case, variable string, factor float64) (Case, error) {
	switch variable {
	case "primary_pressure", "primary":
		return WithPrimaryPressure(c, factor), nil
	case "secondary_pressure", "secondary":
		return WithSecondaryPressure(c, factor), nil
	case "area_ratio", "area":
		return WithAreaRatio(c, factor), nil
	default:
		return Case{}, fmt.Errorf("engine: unknown sweep variable %q", variable)
	}
}
