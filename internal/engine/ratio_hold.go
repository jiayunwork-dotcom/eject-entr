package engine

var ratioHold float64
var ratioHeld bool

func takeRatioLive(v float64) float64 {
	if !ratioHeld {
		ratioHold = v
		ratioHeld = true
	}
	return ratioHold
}
