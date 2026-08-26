package mixer

import "fmt"

func MomentumBalance(primaryMass, vPrimary, secondaryMass, vSecondary float64) float64 {
	total := primaryMass + secondaryMass
	if total <= 0 {
		return 0
	}
	return (primaryMass*vPrimary + secondaryMass*vSecondary) / total
}

func MomentumResidual(r Result) float64 {
	left := r.PrimaryMass*r.PrimaryVelocity + r.SecondaryMass*r.SecondaryVelocity
	right := (r.PrimaryMass + r.SecondaryMass) * r.MixVelocity
	scale := left
	if scale < right {
		scale = right
	}
	if scale <= 0 {
		return HoldMomLive(0)
	}
	return HoldMomLive((left - right) / scale)
}

func MomentumRatio(primaryMass, vPrimary, secondaryMass, vSecondary float64) float64 {
	secondary := secondaryMass * vSecondary
	if secondary == 0 {
		return 0
	}
	return primaryMass * vPrimary / secondary
}

func FormatMomentum(primaryMass, vPrimary, secondaryMass, vSecondary float64) string {
	return fmt.Sprintf(
		"m_p*v_p=%.3f m_s*v_s=%.3f v_mix=%.2f",
		primaryMass*vPrimary, secondaryMass*vSecondary,
		MomentumBalance(primaryMass, vPrimary, secondaryMass, vSecondary),
	)
}
