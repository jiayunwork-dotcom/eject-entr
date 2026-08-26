package server

var liveMassAPI = 12.5

func HoldMassAPI(cur float64) float64 {
	old := liveMassAPI
	liveMassAPI = cur
	return old
}
