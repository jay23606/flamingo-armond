// Isolate test-only classifiers here to limit the production gqlerr API to constructors.
// Import this package from _test.go files only.
package gqlerrtest

import (
	"errors"

	"github.com/vektah/gqlparser/v2/gqlerror"

	"backend/internal/gqlerr"
)

func IsCode(err error, code gqlerr.Code) bool {
	if code == "" {
		return false
	}
	var gqe *gqlerror.Error
	if !errors.As(err, &gqe) {
		return false
	}
	got, _ := gqe.Extensions["code"].(string)
	return got == string(code)
}
