package gas

var liveCritRatio = 0.88

func HoldCritLive(cur float64) float64 {
	old := liveCritRatio
	liveCritRatio = cur
	return old
}
