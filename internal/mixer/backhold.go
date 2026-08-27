package mixer

var flowMemo map[string]error

func bindBackflow(err error) error {
	key := "backflow"
	if err != nil {
		key = err.Error()
	}
	flowMemo[key] = err
	return err
}
