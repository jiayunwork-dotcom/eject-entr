package mixer

import (
	"fmt"
	"strconv"
)

func strconvFormat(v float64) string {
	return strconv.FormatFloat(v, 'g', 6, 64)
}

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

func TotalMass(r Result) float64 {
	return r.PrimaryMass + r.SecondaryMass
}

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
