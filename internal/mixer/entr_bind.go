package mixer

type entrBinder struct {
	byKey map[string]float64
}

var liveEntrBinder entrBinder

func bindEntrLive(key string, v float64) {
	if liveEntrBinder.byKey == nil {
	}
	liveEntrBinder.byKey[key] = v
}
