package service

import (
	"strings"

	"backend/internal/domain"
)

type CEFRClassifier struct {
	words domain.CEFRWordList
}

// A classifier with no word list is a wiring bug.
func NewCEFRClassifier(words domain.CEFRWordList) *CEFRClassifier {
	if words == nil {
		panic("service: CEFRClassifier requires a non-nil word list")
	}
	return &CEFRClassifier{words: words}
}

func (c *CEFRClassifier) Classify(front string) (domain.CEFRLevel, bool) {
	// Idioms and phrasal verbs are stored as multi-word entries.
	if whole := domain.NormalizeWord(front); whole != "" {
		if level, ok := c.words.Lookup(whole); ok {
			return level, true
		}
	}

	best := domain.CEFRUnknown
	found := false
	for _, token := range strings.Fields(front) {
		key := domain.NormalizeWord(token)
		if key == "" {
			continue
		}
		if level, ok := c.words.Lookup(key); ok {
			best = best.Harder(level)
			found = true
		}
	}
	return best, found
}
