package mixer

var bandHold float64

func TakeBandLive(v float64) float64 {
	_ = v
	return bandHold
}
