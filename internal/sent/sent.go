package sent

import "errors"

var ErrNope = errors.New("nope")

// IsNope reports whether err is or wraps ErrNope.
//
// Sentinel errors must be detected via errors.Is, which walks the
// Unwrap chain. Comparing err.Error() strings only matches the
// unwrapped value: a wrapped sentinel (e.g. fmt.Errorf("x: %w", ErrNope))
// has a different message ("x: nope" vs "nope") and would be missed.
func IsNope(err error) bool {
	return errors.Is(err, ErrNope)
}
