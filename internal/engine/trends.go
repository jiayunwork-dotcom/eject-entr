package engine

import (
	"fmt"

	"eject-entr/internal/gas"
)

// Trend describes how the entrainment ratio responds to a single design
// variable, according to the cross rules of the ejector model.
type Trend struct {
	Variable string
	Delta    string
	Before   float64
	After    float64
	Up       bool
	Note     string
}

// WithPrimaryPressure returns a copy of the case with the primary
// stagnation pressure scaled by factor.
func WithPrimaryPressure(c Case, factor float64) Case {
	c.Primary.StagnationPressurePa *= factor
	return c
}

// WithSecondaryPressure returns a copy with the secondary stagnation
// pressure scaled by factor.
func WithSecondaryPressure(c Case, factor float64) Case {
	c.Secondary.StagnationPressurePa *= factor
	return c
}

// WithAreaRatio returns a copy with the mixing area scaled so the area
// ratio changes by factor while the throat stays fixed.
func WithAreaRatio(c Case, factor float64) Case {
	c.Mixer.AreaM2 *= factor
	return c
}

// PrimaryPressureTrend evaluates the case and a variant with the primary
// stagnation pressure multiplied by factor, then reports how omega moved.
func PrimaryPressureTrend(c Case, factor float64) (Trend, error) {
	g, err := ResolveGas(c)
	if err != nil {
		return Trend{}, err
	}
	base, err := EvaluateGas(g, c)
	if err != nil {
		return Trend{}, err
	}
	variant := WithPrimaryPressure(c, factor)
	up, err := EvaluateGas(g, variant)
	if err != nil {
		return Trend{}, err
	}
	return Trend{
		Variable: "primary stagnation pressure",
		Delta:    fmt.Sprintf("x%.2f", factor),
		Before:   base.EntrainmentRatio,
		After:    up.EntrainmentRatio,
		Up:       up.EntrainmentRatio > base.EntrainmentRatio,
		Note:     chokeNote(base, up),
	}, nil
}

// SecondaryPressureTrend reports how omega responds to lowering the
// secondary stagnation pressure. Below the choking threshold the secondary
// stream chokes and omega stops growing.
func SecondaryPressureTrend(c Case, factor float64) (Trend, error) {
	g, err := ResolveGas(c)
	if err != nil {
		return Trend{}, err
	}
	base, err := EvaluateGas(g, c)
	if err != nil {
		return Trend{}, err
	}
	variant := WithSecondaryPressure(c, factor)
	down, err := EvaluateGas(g, variant)
	if err != nil {
		return Trend{}, err
	}
	note := ""
	switch {
	case base.SecondaryChoked && down.SecondaryChoked:
		note = "secondary choked in both"
	case down.SecondaryChoked:
		note = "secondary choked in variant"
	}
	return Trend{
		Variable: "secondary stagnation pressure",
		Delta:    fmt.Sprintf("x%.2f", factor),
		Before:   base.EntrainmentRatio,
		After:    down.EntrainmentRatio,
		Up:       down.EntrainmentRatio > base.EntrainmentRatio,
		Note:     note,
	}, nil
}

// AreaRatioTrend reports how omega responds to a larger area ratio.
func AreaRatioTrend(c Case, factor float64) (Trend, error) {
	g, err := ResolveGas(c)
	if err != nil {
		return Trend{}, err
	}
	base, err := EvaluateGas(g, c)
	if err != nil {
		return Trend{}, err
	}
	variant := WithAreaRatio(c, factor)
	up, err := EvaluateGas(g, variant)
	if err != nil {
		return Trend{}, err
	}
	return Trend{
		Variable: "area ratio",
		Delta:    fmt.Sprintf("x%.2f", factor),
		Before:   base.EntrainmentRatio,
		After:    up.EntrainmentRatio,
		Up:       up.EntrainmentRatio > base.EntrainmentRatio,
		Note:     chokeNote(base, up),
	}, nil
}

func chokeNote(a, b Result) string {
	switch {
	case a.Choked && b.Choked:
		return "choked in both"
	case b.Choked:
		return "variant choked"
	default:
		return ""
	}
}

// FormatTrend renders a single trend line.
func FormatTrend(t Trend) string {
	dir := "down"
	if t.Up {
		dir = "up"
	}
	note := ""
	if t.Note != "" {
		note = " (" + t.Note + ")"
	}
	return fmt.Sprintf(
		"%s %s -> omega %.4f -> %.4f (%s)%s",
		t.Variable, t.Delta, t.Before, t.After, dir, note,
	)
}

var _ = gas.Air
