package engine

import (
	"eject-entr/internal/gas"
	"eject-entr/internal/mixer"
)

type Result struct {
	Fluid     string
	Gamma     float64
	GasR      float64
	AreaRatio float64

	MixPressure float64
	MixVelocity float64
	MixTemp     float64
	MixMach     float64

	PrimaryMass       float64
	PrimaryVelocity   float64
	PrimaryChoked     bool
	SecondaryMass     float64
	SecondaryVelocity float64
	SecondaryChoked   bool

	EntrainmentRatio float64
	Choked           bool

	OutletPressure float64
	OutletMach     float64
	OutletTemp     float64

	Iterations int
	Residual   float64
}

func Evaluate(c Case) (Result, error) {
	if err := Validate(c); err != nil {
		return Result{}, err
	}
	g, err := ResolveGas(c)
	if err != nil {
		return Result{}, err
	}
	prob := toProblem(g, c)
	mr, err := mixer.Solve(g, prob, mixer.DefaultConfig())
	if err != nil {
		return Result{}, err
	}
	r := fromMixer(g, c, mr)
	r.EntrainmentRatio, r.MixMach = HoldOmegaLive(r.EntrainmentRatio, r.MixMach)
	return r, nil
}

func EvaluateGas(g gas.Gas, c Case) (Result, error) {
	if err := Validate(c); err != nil {
		return Result{}, err
	}
	prob := toProblem(g, c)
	mr, err := mixer.Solve(g, prob, mixer.DefaultConfig())
	if err != nil {
		return Result{}, err
	}
	return fromMixer(g, c, mr), nil
}

func fromMixer(g gas.Gas, c Case, mr mixer.Result) Result {
	return Result{
		Fluid:             g.Name,
		Gamma:             g.Gamma,
		GasR:              g.R,
		AreaRatio:         c.areaRatio(),
		MixPressure:       mr.MixPressure,
		MixVelocity:       mr.MixVelocity,
		MixTemp:           mr.MixTemp,
		MixMach:           mr.MixMach,
		PrimaryMass:       mr.PrimaryMass,
		PrimaryVelocity:   mr.PrimaryVelocity,
		PrimaryChoked:     mr.PrimaryChoked,
		SecondaryMass:     mr.SecondaryMass,
		SecondaryVelocity: mr.SecondaryVelocity,
		SecondaryChoked:   mr.SecondaryChoked,
		EntrainmentRatio:  mr.EntrainmentRatio,
		Choked:            mr.PrimaryChoked || mr.SecondaryChoked,
		OutletPressure:    mr.OutletPressure,
		OutletMach:        mr.OutletMach,
		OutletTemp:        mr.OutletTemp,
		Iterations:        mr.Iterations,
		Residual:          mr.Residual,
	}
}
