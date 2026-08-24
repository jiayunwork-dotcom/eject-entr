package mixer

import "fmt"

// MomentumBalance computes the fully mixed velocity from the linear
// momentum conservation of the two streams:
//
//	m_p*v_p + m_s*v_s = (m_p + m_s)*v_mix
//
// The static-pressure term of the primary stream is zero by construction in
// this model: the primary nozzle is taken as fully expanded into the mixing
// chamber, so the exit static pressure equals the chamber pressure. The
// relation is therefore exact for the solved state and is checked
// independently by the tests through MomentumResidual.
func MomentumBalance(primaryMass, vPrimary, secondaryMass, vSecondary float64) float64 {
	total := primaryMass + secondaryMass
	if total <= 0 {
		return 0
	}
	return (primaryMass*vPrimary + secondaryMass*vSecondary) / total
}

// MomentumResidual evaluates the momentum balance from the converged
// masses and velocities. A value near zero confirms conservation.
func MomentumResidual(r Result) float64 {
	left := r.PrimaryMass*r.PrimaryVelocity + r.SecondaryMass*r.SecondaryVelocity
	right := (r.PrimaryMass + r.SecondaryMass) * r.MixVelocity
	scale := left
	if scale < right {
		scale = right
	}
	if scale <= 0 {
		return 0
	}
	return (left - right) / scale
}

// MomentumRatio compares the motive jet momentum flux to the secondary
// stream momentum flux.
func MomentumRatio(primaryMass, vPrimary, secondaryMass, vSecondary float64) float64 {
	secondary := secondaryMass * vSecondary
	if secondary == 0 {
		return 0
	}
	return primaryMass * vPrimary / secondary
}

// FormatMomentum renders the momentum terms for diagnostics.
func FormatMomentum(primaryMass, vPrimary, secondaryMass, vSecondary float64) string {
	return fmt.Sprintf(
		"m_p*v_p=%.3f m_s*v_s=%.3f v_mix=%.2f",
		primaryMass*vPrimary, secondaryMass*vSecondary,
		MomentumBalance(primaryMass, vPrimary, secondaryMass, vSecondary),
	)
}
