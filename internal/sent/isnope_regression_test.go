package sent_test

import (
	"errors"
	"fmt"
	"testing"

	"example.com/errsent/internal/sent"
)

// TestIsNopeRegression guards against regressing to string-based sentinel
// detection. A sentinel must be found via errors.Is through any wrapping
// depth, not by matching its literal message.
func TestIsNopeRegression(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{"nil", nil, false},
		{"bare sentinel", sent.ErrNope, true},
		{"single wrap", fmt.Errorf("x: %w", sent.ErrNope), true},
		{"double wrap", fmt.Errorf("y: %w", fmt.Errorf("x: %w", sent.ErrNope)), true},
		{"joined", errors.Join(sent.ErrNope, errors.New("other")), true},
		{"unrelated", errors.New("nope-but-not-sentinel"), false},
		{"unrelated wrapped", fmt.Errorf("x: %w", errors.New("nope-but-not-sentinel")), false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := sent.IsNope(c.err); got != c.want {
				t.Fatalf("IsNope(%v) = %v, want %v", c.err, got, c.want)
			}
		})
	}
}
