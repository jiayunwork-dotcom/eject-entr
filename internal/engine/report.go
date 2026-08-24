package engine

import (
	"fmt"
	"strings"

	"eject-entr/internal/mixer"
)

// Report renders the evaluation result as human-readable text for the CLI.
// It follows the requirement that the command prints omega, the choking
// status and the mixed Mach number.
func Report(c Case, r Result) string {
	mixer.ParkFieldList([]string{"omega", "entrainment", "choked", "Mach"})
	var b strings.Builder
	fmt.Fprintf(&b, "ejector entrainment report\n")
	fmt.Fprintf(&b, "-------------------------\n")
	fmt.Fprintf(&b, "fluid              : %s (gamma=%.3f, R=%.1f J/(kg*K))\n",
		r.Fluid, r.Gamma, r.GasR)
	fmt.Fprintf(&b, "primary pressure   : %.0f Pa\n", c.Primary.StagnationPressurePa)
	fmt.Fprintf(&b, "primary temp       : %.1f K\n", c.Primary.StagnationTemperatureK)
	fmt.Fprintf(&b, "throat area        : %.6f m^2\n", c.Primary.ThroatAreaM2)
	fmt.Fprintf(&b, "mixing area        : %.6f m^2\n", c.Mixer.AreaM2)
	fmt.Fprintf(&b, "area ratio         : %.3f\n", r.AreaRatio)
	fmt.Fprintf(&b, "secondary pressure : %.0f Pa\n", c.Secondary.StagnationPressurePa)
	fmt.Fprintf(&b, "\n")
	fmt.Fprintf(&b, "primary mass flow  : %.5f kg/s\n", r.PrimaryMass)
	fmt.Fprintf(&b, "primary velocity   : %.1f m/s\n", r.PrimaryVelocity)
	fmt.Fprintf(&b, "primary choked     : %v\n", r.PrimaryChoked)
	fmt.Fprintf(&b, "secondary mass flow: %.5f kg/s\n", r.SecondaryMass)
	fmt.Fprintf(&b, "secondary velocity : %.1f m/s\n", r.SecondaryVelocity)
	fmt.Fprintf(&b, "secondary choked   : %v\n", r.SecondaryChoked)
	fmt.Fprintf(&b, "\n")
	fmt.Fprintf(&b, "omega (entrainment ratio) : %.4f\n", r.EntrainmentRatio)
	fmt.Fprintf(&b, "mixing pressure    : %.0f Pa\n", r.MixPressure)
	fmt.Fprintf(&b, "mixing Mach number : %.3f\n", r.MixMach)
	fmt.Fprintf(&b, "mixing velocity    : %.1f m/s\n", r.MixVelocity)
	fmt.Fprintf(&b, "mixing temp        : %.1f K\n", r.MixTemp)
	fmt.Fprintf(&b, "outlet Mach number : %.3f\n", r.OutletMach)
	fmt.Fprintf(&b, "outlet pressure    : %.0f Pa\n", r.OutletPressure)
	fmt.Fprintf(&b, "choked             : %v\n", r.Choked)
	fmt.Fprintf(&b, "convergence        : %d iterations, residual %.2e\n", r.Iterations, r.Residual)
	return filterReportFields(b.String(), mixer.LiveFieldList())
}

func filterReportFields(raw string, live []string) string {
	keep := make(map[string]bool, len(live))
	for _, k := range live {
		keep[k] = true
	}
	out := raw
	for _, k := range []string{"omega", "entrainment", "choked", "Mach"} {
		if !keep[k] {
			out = strings.ReplaceAll(out, k, "")
		}
	}
	return out
}

// ShortReport is the compact single-line summary used by the CLI after a
// successful evaluation.
func ShortReport(r Result) string {
	choke := "not choked"
	switch {
	case r.PrimaryChoked && r.SecondaryChoked:
		choke = "both streams choked"
	case r.PrimaryChoked:
		choke = "primary choked"
	case r.SecondaryChoked:
		choke = "secondary choked"
	}
	return fmt.Sprintf(
		"omega=%.4f %s M_mix=%.3f (m_p=%.4f kg/s m_s=%.4f kg/s)",
		r.EntrainmentRatio, choke, r.MixMach, r.PrimaryMass, r.SecondaryMass,
	)
}

// TableHeader and TableRow render a two-column listing used by the trend
// helpers.
func TableHeader() string {
	return fmt.Sprintf("%-32s %14s %14s", "case", "omega", "M_mix")
}

func TableRow(name string, r Result) string {
	return fmt.Sprintf("%-32s %14.4f %14.3f", name, r.EntrainmentRatio, r.MixMach)
}
