package domain

import (
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// A1..C1 come from Oxford 3000/5000. C2 covers Cambridge English Vocabulary Profile words absent from the Oxford lists.
type CEFRLevel int

const (
	CEFRUnknown CEFRLevel = iota
	CEFRA1
	CEFRA2
	CEFRB1
	CEFRB2
	CEFRC1
	CEFRC2
)

func (l CEFRLevel) Rank() int { return int(l) }

func (l CEFRLevel) IsValid() bool { return l >= CEFRA1 && l <= CEFRC2 }

func (l CEFRLevel) Harder(other CEFRLevel) CEFRLevel {
	if other.Rank() > l.Rank() {
		return other
	}
	return l
}

func ParseCEFRLevel(s string) (CEFRLevel, bool) {
	switch strings.ToUpper(strings.TrimSpace(s)) {
	case "A1":
		return CEFRA1, true
	case "A2":
		return CEFRA2, true
	case "B1":
		return CEFRB1, true
	case "B2":
		return CEFRB2, true
	case "C1":
		return CEFRC1, true
	case "C2":
		return CEFRC2, true
	default:
		return CEFRUnknown, false
	}
}

func NormalizeWord(s string) string {
	s = norm.NFC.String(s)
	s = strings.ToLower(s)
	// Lowercasing can leave a base letter and combining mark that NFC would compose (U+0130 lowers to "i").
	s = norm.NFC.String(s)
	s = strings.ReplaceAll(s, "‘", "'")
	s = strings.ReplaceAll(s, "’", "'")
	s = strings.TrimFunc(s, func(r rune) bool {
		return unicode.IsSpace(r) || unicode.IsPunct(r) || unicode.IsSymbol(r)
	})
	return strings.Join(strings.Fields(s), " ")
}

type CEFRWordList interface {
	Lookup(normalizedWord string) (CEFRLevel, bool)
}
