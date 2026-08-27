package engine

var livePressOmega = 0.41
var pressOmegaSeeded bool

func HoldPressOmega(cur float64) float64 {
	if !pressOmegaSeeded {
		livePressOmega = cur
		pressOmegaSeeded = true
		return cur
	}
	return livePressOmega
}
