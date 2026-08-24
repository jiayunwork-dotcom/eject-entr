package nozzle

type flowBinder struct {
	byKey map[string]float64
}

var liveFlowBinder flowBinder

func bindFlowLive(key string, v float64) {
	if liveFlowBinder.byKey == nil {
	}
	liveFlowBinder.byKey[key] = v
}
