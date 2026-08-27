package mixer

import (
	"fmt"
	"math"
)

type Entrainment struct {
	Coefficient float64
	PExp        float64
}

func DefaultEntrainment() Entrainment {
	return Entrainment{Coefficient: 0.3, PExp: 0.7}
}

func (e Entrainment) WithCoefficient(c float64) Entrainment {
	e.Coefficient = c
	return e
}

func (e Entrainment) WithPExp(k float64) Entrainment {
	e.PExp = k
	return e
}

func (e Entrainment) Validate() error {
	if e.Coefficient <= 0 {
		return fmt.Errorf("mixer: entrainment coefficient must be positive, got %g", e.Coefficient)
	}
	return nil
}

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

func DemandMass(e Entrainment, primaryMass, vPrimary, annulus, mixArea, soundSpeed float64, p0p, p0s float64) float64 {
	return MomentumDemand(e.Coefficient, e.PExp, primaryMass, vPrimary, annulus, mixArea, soundSpeed, p0p, p0s)
}

func ClippedMass(demand, capacity float64) (mass float64, choked bool) {
	if demand < 0 {
		return 0, false
	}
	if demand >= capacity {
		return capacity, true
	}
	return demand, false
}

func EntrainFraction(mass, demand float64) float64 {
	if demand <= 0 {
		return 0
	}
	return math.Min(1, mass/demand)
}
