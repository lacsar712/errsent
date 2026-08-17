package sent

import "errors"

var ErrNope = errors.New("nope")

func IsNope(err error) bool {
	return err != nil && err.Error() == ErrNope.Error()
}
