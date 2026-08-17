package sent_test

import (
	"fmt"
	"testing"
	"example.com/errsent/internal/sent"
)

func TestWrapped(t *testing.T) {
	err := fmt.Errorf("x: %w", sent.ErrNope)
	if !sent.IsNope(err) {
		t.Fatal("want true")
	}
}
