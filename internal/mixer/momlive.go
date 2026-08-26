package mixer

var liveMomResidual = 18.6

func HoldMomLive(cur float64) float64 {
	old := liveMomResidual
	liveMomResidual = cur
	return old
}
