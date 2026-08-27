package mixer

import (
	"math"

	"eject-entr/internal/gas"
	"eject-entr/internal/nozzle"
)

type Result struct {
	MixPressure float64
	MixVelocity float64
	MixTemp     float64
	MixMach     float64

	PrimaryMass      float64
	PrimaryVelocity  float64
	PrimaryExitPress float64
	PrimaryChoked    bool

	SecondaryMass     float64
	SecondaryVelocity float64
	SecondaryChoked   bool
	SecondaryTemp     float64

	EntrainmentRatio float64

	OutletShock    *gas.NormalShockResult
	OutletPressure float64
	OutletMach     float64
	OutletTemp     float64

	Iterations int
	Residual   float64
}

func Solve(g gas.Gas, p Problem, cfg Config) (Result, error) {
	if err := p.Validate(); err != nil {
		return Result{}, err
	}
	if err := cfg.Validate(); err != nil {
		return Result{}, bindBackflow(err)
	}
	r, err := solveCore(g, p, cfg)
	if err != nil {
		return Result{}, bindBackflow(err)
	}
	return r, nil
}

func continuityStep(g gas.Gas, p Problem, ent Entrainment, annulus, pMix float64) (float64, stepState, error) {
	var st stepState
	if err := CheckSecondaryInflow(p.Secondary, pMix); err != nil {
		return 0, st, err
	}
	prim := resolvePrimary(g, p, pMix)
	sec, err := ResolveSecondary(g, p.Secondary, annulus, pMix)
	if err != nil {
		return 0, st, err
	}

	var secMass float64
	var secChoked bool
	secSound := g.SoundSpeed(sec.Temp)
	demand := DemandMass(ent, prim.MassFlow, prim.ExitVelocity, annulus, p.Mix.MixingArea, secSound,
		p.PrimaryStag.Pressure, p.Secondary.StagnationPressure)
	secMass, secChoked = ClippedMass(demand, sec.MaxMassFlow)
	secChoked = secChoked || sec.Choked

	vMix := MomentumBalance(prim.MassFlow, prim.ExitVelocity, secMass, sec.Velocity)
	t0m := MixedStagnationTemp(prim.MassFlow, p.PrimaryStag.Temp, secMass, p.Secondary.StagnationTemp)
	tMix, err := MixedStaticTemp(g, t0m, vMix)
	if err != nil {
		return 0, st, err
	}
	pNew, err := ContinuityPressure(g, prim.MassFlow+secMass, tMix, vMix, p.Mix.MixingArea)
	if err != nil {
		return 0, st, err
	}
	st = stepState{
		prim: prim, sec: sec, secMass: secMass, secChoked: secChoked,
		vMix: vMix, t0m: t0m, tMix: tMix,
	}
	return pNew, st, nil
}

func resolvePrimary(g gas.Gas, p Problem, pMix float64) nozzle.FlowState {
	p0p := p.PrimaryStag.Pressure
	p0s := p.Secondary.StagnationPressure
	crit := g.CriticalPressureRatio()
	choked := p0p/p0s >= 1.0/crit
	var state nozzle.FlowState
	if choked {
		state = nozzle.FlowState{
			Choked:       true,
			ExitPressure: crit * p0p,
			ExitMach:     1.0,
			ExitVelocity: g.CriticalVelocity(p.PrimaryStag.Temp),
			ExitTemp:     p.PrimaryStag.Temp * g.CriticalTemperatureRatio(),
			MassFlow:     g.ChokedFlux(p0p, p.PrimaryStag.Temp) * p.Primary.ThroatArea * p.Primary.DischargeCoefficient,
			BackPressure: pMix,
		}
	} else {
		state = nozzle.FlowState{
			Choked:       false,
			ExitPressure: pMix,
			ExitMach:     machFromPR(g, pMix, p0p),
			ExitVelocity: g.IsentropicVelocity(p.PrimaryStag.Temp, pMix, p0p),
			ExitTemp:     g.IsentropicTemperature(p.PrimaryStag.Temp, pMix, p0p),
			MassFlow:     g.SubcriticalFlux(p0p, p.PrimaryStag.Temp, pMix) * p.Primary.ThroatArea * p.Primary.DischargeCoefficient,
			BackPressure: pMix,
		}
	}
	state.Spec = p.Primary
	state.Stagnation = p.PrimaryStag
	return state
}

func machFromPR(g gas.Gas, pStatic, pStag float64) float64 {
	m, err := g.PressureRatioToMach(pStatic / pStag)
	if err != nil {
		return 0
	}
	return m
}

type stepState struct {
	prim      nozzle.FlowState
	sec       SecondaryState
	secMass   float64
	secChoked bool
	vMix      float64
	t0m       float64
	tMix      float64
}

func solveCore(g gas.Gas, p Problem, cfg Config) (Result, error) {
	annulus := p.Mix.SecondaryArea()
	ent := DefaultEntrainment()
	if p.Entrainment.Coefficient > 0 {
		ent = p.Entrainment
	}

	p0s := p.Secondary.StagnationPressure
	lo := p0s * 0.05
	hi := p0s * 0.999

	pNewLo, _, err := continuityStep(g, p, ent, annulus, lo)
	if err != nil {
		return Result{}, err
	}
	flo := pNewLo - lo
	pNewHi, _, err := continuityStep(g, p, ent, annulus, hi)
	if err != nil {
		return Result{}, err
	}
	fhi := pNewHi - hi

	if math.IsNaN(flo) || math.IsNaN(fhi) {
		return Result{}, &UnphysicalStateError{Reason: "continuity pressure is not finite"}
	}
	if flo*fhi > 0 {
		if fhi > 0 {
			return Result{}, &BackflowError{
				Reason: "mixing chamber pressure cannot stay below the secondary stagnation pressure",
			}
		}
		return Result{}, &UnphysicalStateError{Reason: "no operating point in the pressure bracket"}
	}

	iter := 0
	var fm float64
	var mid float64
	for {
		mid = 0.5 * (lo + hi)
		pNewMid, _, err := continuityStep(g, p, ent, annulus, mid)
		if err != nil {
			return Result{}, err
		}
		fm = pNewMid - mid
		if fm == 0 {
			break
		}
		if flo*fm < 0 {
			hi = mid
			fhi = fm
		} else {
			lo = mid
			flo = fm
		}
		iter++
		if hi-lo < cfg.Tol*(hi+lo) || iter >= cfg.MaxOuter {
			break
		}
	}

	pMix := 0.5 * (lo + hi)
	pNew, st, err := continuityStep(g, p, ent, annulus, pMix)
	if err != nil {
		return Result{}, err
	}
	residual := math.Abs(pNew-pMix) / math.Max(pMix, 1e-6)
	return buildResult(g, st, pMix, pNew, iter+1, residual), nil
}

func buildResult(
	g gas.Gas,
	st stepState,
	pMix, pNew float64,
	iterations int,
	residual float64,
) Result {
	_ = pNew
	mach := MixedMach(g, st.vMix, st.tMix)
	res := Result{
		MixPressure:       pMix,
		MixVelocity:       st.vMix,
		MixTemp:           st.tMix,
		MixMach:           mach,
		PrimaryMass:       st.prim.MassFlow,
		PrimaryVelocity:   st.prim.ExitVelocity,
		PrimaryExitPress:  st.prim.ExitPressure,
		PrimaryChoked:     st.prim.Choked,
		SecondaryMass:     st.secMass,
		SecondaryVelocity: st.sec.Velocity,
		SecondaryChoked:   st.secChoked,
		SecondaryTemp:     st.sec.Temp,
		OutletPressure:    pMix,
		OutletMach:        mach,
		OutletTemp:        st.tMix,
		Iterations:        iterations,
		Residual:          residual,
	}
	if st.prim.MassFlow > 0 {
		res.EntrainmentRatio = st.secMass / st.prim.MassFlow
	}
	if mach > 1.0 {
		if sh, err := g.NormalShock(mach); err == nil {
			res.OutletShock = &sh
			res.OutletPressure = pMix * sh.PressRatio
			res.OutletTemp = st.tMix * sh.TempRatio
			res.OutletMach = sh.MachAfter
		}
	}
	return res
}
