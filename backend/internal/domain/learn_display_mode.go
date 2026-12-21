package domain

import (
	"strings"

	"github.com/rotisserie/eris"
)

type LearnDisplayMode string

const (
	LearnDisplayFlipToReveal  LearnDisplayMode = "flip_to_reveal"
	LearnDisplayAlwaysVisible LearnDisplayMode = "always_visible"
)

// Keep this default in sync with the frontend constant.
const DefaultLearnDisplayMode = LearnDisplayFlipToReveal

func ParseLearnDisplayMode(s string) (LearnDisplayMode, error) {
	switch LearnDisplayMode(strings.TrimSpace(s)) {
	case LearnDisplayFlipToReveal:
		return LearnDisplayFlipToReveal, nil
	case LearnDisplayAlwaysVisible:
		return LearnDisplayAlwaysVisible, nil
	default:
		return "", eris.Errorf("domain: invalid learn display mode %q", s)
	}
}

func (m LearnDisplayMode) String() string { return string(m) }
