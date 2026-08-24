package mixer

import (
	"fmt"
	"math"
)

// Entrainment describes the secondary mass flow law of the ejector.
//
// The secondary stream is driven by the momentum flux of the primary jet:
// the entrained mass is proportional to the primary mass flow times the
// jet velocity, scaled by the share of the chamber cross-section open to
// the secondary stream and by the local speed of sound:
//
//	m_s = C * m_p * v_p * (A_s/A_m) / a_s
//
// This gives an entrainment ratio omega = m_s/m_p proportional to v_p, so
// a faster primary jet entrains more secondary mass while the primary
// stream is un-choked; once the nozzle chokes, v_p is pinned at the throat
// velocity and the entrainment stops growing. The result is clipped at the
// isentropic capacity of the annulus, which is what limits the secondary
// stream when its pressure is too low.
type Entrainment struct {
	// Coefficient C scales the momentum-driven entrainment.
	Coefficient float64
	// PExp is the exponent on the driving pressure ratio p0p/p0s. A
	// positive value makes the entrainment grow with the working
	// pressure while the primary stream is un-choked.
	PExp float64
}

// DefaultEntrainment returns the calibrated momentum-entrainment law.
func DefaultEntrainment() Entrainment {
	return Entrainment{Coefficient: 0.3, PExp: 0.7}
}

// WithCoefficient returns a copy with a different scaling factor.
func (e Entrainment) WithCoefficient(c float64) Entrainment {
	e.Coefficient = c
	return e
}

// WithPExp returns a copy with a different pressure-ratio exponent.
func (e Entrainment) WithPExp(k float64) Entrainment {
	e.PExp = k
	return e
}

// Validate rejects a non-positive coefficient.
func (e Entrainment) Validate() error {
	if e.Coefficient <= 0 {
		return fmt.Errorf("mixer: entrainment coefficient must be positive, got %g", e.Coefficient)
	}
	return nil
}

// MomentumDemand returns the momentum-driven secondary mass demand:
// m_s = C * (p0p/p0s)^a * m_p * v_p * (A_s/A_m) / a_s.
func MomentumDemand(c float64, pExp float64, primaryMass, vPrimary, annulus, mixArea, soundSpeed float64, p0p, p0s float64) float64 {
	if annulus <= 0 || mixArea <= 0 || soundSpeed <= 0 || p0s <= 0 {
		return 0
	}
	pr := 1.0
	if p0p > 0 && pExp > 0 {
		pr = math.Pow(p0p/p0s, pExp)
	}
	return c * pr * primaryMass * vPrimary * (annulus / mixArea) / soundSpeed
}

// DemandMass returns the characteristic secondary mass demand.
func DemandMass(e Entrainment, primaryMass, vPrimary, annulus, mixArea, soundSpeed float64, p0p, p0s float64) float64 {
	v := MomentumDemand(e.Coefficient, e.PExp, primaryMass, vPrimary, annulus, mixArea, soundSpeed, p0p, p0s)
	bindEntrLive("ms", v)
	return v
}

// ClippedMass applies the annulus capacity limit to the demand. When the
// demand reaches the capacity the secondary stream is choked and the
// returned flag is true.
func ClippedMass(demand, capacity float64) (mass float64, choked bool) {
	if demand < 0 {
		return 0, false
	}
	if demand >= capacity {
		return capacity, true
	}
	return demand, false
}

// EntrainFraction returns the ratio of the actual entrained mass to the
// characteristic demand, useful for diagnostics.
func EntrainFraction(mass, demand float64) float64 {
	if demand <= 0 {
		return 0
	}
	return math.Min(1, mass/demand)
}
