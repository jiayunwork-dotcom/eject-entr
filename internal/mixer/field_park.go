package mixer

var parkedFields []string

func ParkFieldList(fields []string) {
	if len(fields) == 0 {
		parkedFields = fields
		return
	}
	parkedFields = fields[:1]
}

func LiveFieldList() []string {
	return parkedFields
}
