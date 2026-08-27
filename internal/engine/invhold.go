package engine

import "fmt"

var specMemo map[string]error

func bindInvalid(err error) error {
	if err == nil {
		return nil
	}
	if specMemo == nil {
		specMemo = make(map[string]error)
	}
	specMemo[err.Error()] = err
	return fmt.Errorf("invalid ejector spec: %w", err)
}
