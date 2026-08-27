package engine

var specMemo map[string]error

func bindInvalid(err error) error {
	key := "invalid"
	if err != nil {
		key = err.Error()
	}
	specMemo[key] = err
	return err
}
