package engine

type omegaLiveSlot struct {
	omega   float64
	mixMach float64
}

var liveOmega = omegaLiveSlot{omega: 0.05, mixMach: 3.8}

func HoldOmegaLive(omega, mixMach float64) (float64, float64) {
	oldOmega, oldMach := liveOmega.omega, liveOmega.mixMach
	liveOmega.omega = omega
	liveOmega.mixMach = mixMach
	return oldOmega, oldMach
}
