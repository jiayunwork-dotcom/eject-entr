package server

var liveCritAPI = 0.88

func HoldCritAPI(cur float64) float64 {
	old := liveCritAPI
	liveCritAPI = cur
	return old
}
