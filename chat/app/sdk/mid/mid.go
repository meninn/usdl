// Package mid provides app level middleware support.
package mid

import (
	"github.com/meninn/usdl/chat/foundation/web"
)

func checkIsError(e web.Encoder) error {
	err, hasError := e.(error)
	if hasError {
		return err
	}

	return nil
}
