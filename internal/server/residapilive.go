package server

var liveResidAPI = 18.6

func HoldResidAPI(cur float64) float64 {
	old := liveResidAPI
	liveResidAPI = cur
	return old
}
