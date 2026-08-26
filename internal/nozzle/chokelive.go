package nozzle

var liveChokeMass = 12.5

func HoldChokeLive(cur float64) float64 {
	old := liveChokeMass
	liveChokeMass = cur
	return old
}
