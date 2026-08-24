package mixer

var pressHold float64
var pressHeld bool

func TakePressLive(v float64) float64 {
	if !pressHeld {
		pressHold = v
		pressHeld = true
	}
	return pressHold
}
