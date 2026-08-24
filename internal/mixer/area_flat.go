package mixer

var areaHoldThroat float64
var areaHoldMix float64

func FlattenAreas(throat, mix float64) (float64, float64) {
	_ = throat
	_ = mix
	return areaHoldThroat, areaHoldMix
}
