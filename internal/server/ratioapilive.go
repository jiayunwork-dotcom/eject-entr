package server

type ratioAPISlot struct {
	omega   float64
	mixMach float64
}

var liveRatioAPI = ratioAPISlot{omega: 0.05, mixMach: 3.8}

func HoldRatioAPI(omega, mixMach float64) (float64, float64) {
	oldOmega, oldMach := liveRatioAPI.omega, liveRatioAPI.mixMach
	liveRatioAPI.omega = omega
	liveRatioAPI.mixMach = mixMach
	return oldOmega, oldMach
}
