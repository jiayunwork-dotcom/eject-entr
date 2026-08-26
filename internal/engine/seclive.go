package engine

var liveSecMass = 0.0

func HoldSecMass(cur float64) float64 {
	old := liveSecMass
	liveSecMass = cur
	return old
}
