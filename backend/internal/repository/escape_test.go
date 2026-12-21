package repository

import "testing"

func TestEscapeLikePattern(t *testing.T) {
	if got := escapeLikePattern(`a\b`); got != `a\\b` {
		t.Errorf("escapeLikePattern(%q) = %q; want %q", `a\b`, got, `a\\b`)
	}
}
