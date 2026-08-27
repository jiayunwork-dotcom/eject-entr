package gas

import "math"

func (g Gas) IsentropicVelocity(stagTemp, pStatic, pStag float64) float64 {
	if pStatic <= 0 || pStag <= 0 || pStatic > pStag {
		return math.NaN()
	}
	ratio := g.IsentropicTempRatio(pStatic / pStag)
	return math.Sqrt(2.0 * g.Cp() * stagTemp * (1.0 - ratio))
}

func (g Gas) IsentropicTemperature(stagTemp, pStatic, pStag float64) float64 {
	if pStatic <= 0 || pStag <= 0 {
		return math.NaN()
	}
	return stagTemp * g.IsentropicTempRatio(pStatic/pStag)
}

func (g Gas) TemperatureFromVelocity(stagTemp, v float64) float64 {
	return stagTemp - v*v/(2.0*g.Cp())
}

func (g Gas) DynamicPressure(pStatic, temp, v float64) float64 {
	rho := pStatic / (g.R * temp)
	return 0.5 * rho * v * v
}

func (g Gas) MachFromVelocity(v, temp float64) float64 {
	a := g.SoundSpeed(temp)
	if a <= 0 {
		return math.NaN()
	}
	return v / a
}

func (g Gas) VelocityFromMach(mach, temp float64) float64 {
	return mach * g.SoundSpeed(temp)
}

func (g Gas) SubcriticalFlux(pStag, stagTemp, pStatic float64) float64 {
	if pStatic <= 0 || pStag <= 0 || pStatic > pStag {
		return math.NaN()
	}
	pr := pStatic / pStag
	head := math.Pow(pr, 1.0/g.Gamma)
	loss := 1.0 - math.Pow(pr, (g.Gamma-1.0)/g.Gamma)
	coef := (2.0 * g.Gamma) / ((g.Gamma - 1.0) * g.R * stagTemp)
	return pStag * head * math.Sqrt(coef*loss)
}

func (g Gas) MassFlux(pStag, stagTemp, pStatic float64) (flux float64, choked bool) {
	if pStatic <= 0 || pStag <= 0 {
		return math.NaN(), false
	}
	pr := pStatic / pStag
	crit := g.CriticalPressureRatio()
	if pr <= crit {
		return g.ChokedFlux(pStag, stagTemp), true
	}
	return g.SubcriticalFlux(pStag, stagTemp, pStatic), false
}
