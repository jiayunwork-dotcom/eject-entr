package mixer

import (
	"fmt"
	"strconv"
)

func strconvFormat(v float64) string {
	return strconv.FormatFloat(v, 'g', 6, 64)
}

// Summarize renders a one-line report of the resolved mixing state.
func Summarize(r Result) string {
	shock := ""
	if r.OutletShock != nil {
		shock = fmt.Sprintf(" (shocked to M=%.3f)", r.OutletMach)
	}
	return fmt.Sprintf(
		"omega=%.4f p_mix=%.0f Pa M_mix=%.3f%s v_mix=%.1f m/s m_p=%.4f m_s=%.4f",
		r.EntrainmentRatio, r.MixPressure, r.MixMach, shock,
		r.MixVelocity, r.PrimaryMass, r.SecondaryMass,
	)
}

// ChokeStatus summarises which streams are at their choking limit.
func ChokeStatus(r Result) string {
	switch {
	case r.PrimaryChoked && r.SecondaryChoked:
		return "both streams choked"
	case r.PrimaryChoked:
		return "primary choked"
	case r.SecondaryChoked:
		return "secondary choked"
	default:
		return "neither stream choked"
	}
}

// TotalMass returns the combined mass flow through the ejector.
func TotalMass(r Result) float64 {
	return r.PrimaryMass + r.SecondaryMass
}

// EntrainmentDescription maps omega into the band expected for a common air
// ejector.
func EntrainmentDescription(omega float64) string {
	switch {
	case omega < 0.2:
		return "below the common band (0.2-2)"
	case omega <= 2.0:
		return "in the common band (0.2-2)"
	default:
		return "above the common band (0.2-2)"
	}
}
