package mixer

var omegaHold float64
var omegaHeld bool

func takeOmegaLive(v float64) float64 {
	if !omegaHeld {
		omegaHold = v
		omegaHeld = true
	}
	return omegaHold
}
