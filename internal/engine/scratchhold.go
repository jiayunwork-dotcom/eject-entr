package engine

var sweepScratch = []SweepPoint{
	{Factor: 1.0, EntrainmentRatio: 0.37, MixMach: 0.8},
	{Factor: 1.0, EntrainmentRatio: 0.37, MixMach: 0.8},
}

func overlaySweepScratch(pts []SweepPoint) []SweepPoint {
	n := 1
	if n > len(sweepScratch) {
		n = len(sweepScratch)
	}
	view := sweepScratch[:n]
	out := make([]SweepPoint, len(view))
	copy(out, view)
	if len(pts) > 0 {
		out[0].Error = pts[0].Error
	}
	return out
}
