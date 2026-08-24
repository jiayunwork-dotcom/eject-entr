package gas

import "math"

// IsentropicVelocity returns the velocity a stream acquires when it expands
// isentropically from a stagnation state at stagTemp to a static pressure
// equal to pStatic. The energy balance v^2/2 = cp*(T0 - T) together with the
// isentropic temperature ratio yields the closed form.
func (g Gas) IsentropicVelocity(stagTemp, pStatic, pStag float64) float64 {
	if pStatic <= 0 || pStag <= 0 || pStatic > pStag {
		return math.NaN()
	}
	ratio := g.IsentropicTempRatio(pStatic / pStag)
	return math.Sqrt(2.0 * g.Cp() * stagTemp * (1.0 - ratio))
}

// IsentropicTemperature returns the static temperature after an isentropic
// change of pressure from pStag down to pStatic.
func (g Gas) IsentropicTemperature(stagTemp, pStatic, pStag float64) float64 {
	if pStatic <= 0 || pStag <= 0 {
		return math.NaN()
	}
	return stagTemp * g.IsentropicTempRatio(pStatic/pStag)
}

// TemperatureFromVelocity recovers the static temperature of a stream with
// stagnation temperature T0 and velocity v: T = T0 - v^2/(2*cp).
func (g Gas) TemperatureFromVelocity(stagTemp, v float64) float64 {
	return stagTemp - v*v/(2.0*g.Cp())
}

// DynamicPressure returns the dynamic pressure 0.5*rho*v^2 for a stream of
// known static pressure, static temperature and velocity.
func (g Gas) DynamicPressure(pStatic, temp, v float64) float64 {
	rho := pStatic / (g.R * temp)
	return 0.5 * rho * v * v
}

// MachFromVelocity returns the Mach number of a stream.
func (g Gas) MachFromVelocity(v, temp float64) float64 {
	a := g.SoundSpeed(temp)
	if a <= 0 {
		return math.NaN()
	}
	return v / a
}

// VelocityFromMach returns the velocity for a Mach number at a given static
// temperature.
func (g Gas) VelocityFromMach(mach, temp float64) float64 {
	return mach * g.SoundSpeed(temp)
}

// SubcriticalFlux returns the mass flux per unit area for a stream that has
// expanded isentropically from p0 to p without choking:
//
//	m/A = p0 * (p/p0)^(1/gamma) * sqrt( (2*gamma/(gamma-1)) * (1-(p/p0)^((gamma-1)/gamma)) / (R*T0) )
//
// The result equals ChokedFlux at the critical pressure ratio and declines
// smoothly towards zero as the pressure ratio approaches one.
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

// MassFlux selects between the choked and the sub-critical flux formula
// depending on the pressure ratio. Above the critical ratio the stream is
// choked and the flux no longer depends on the downstream pressure.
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
