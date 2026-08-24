package engine

import "fmt"

func flattenMixErr(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("ejector solve rejected")
}
