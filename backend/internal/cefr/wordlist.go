package cefr

import (
	"embed"
	"strings"

	"backend/internal/domain"

	"github.com/rotisserie/eris"
)

//go:embed data/oxford-3000.md data/oxford-5000.md data/cambridge-c2.md
var dataFS embed.FS

type WordList struct {
	levels map[string]domain.CEFRLevel
}

func (w *WordList) Lookup(normalizedWord string) (domain.CEFRLevel, bool) {
	level, ok := w.levels[normalizedWord]
	return level, ok
}

// Failures in compiled-in data are build or release defects.
func NewWordList() *WordList {
	merged := make(map[string]domain.CEFRLevel)
	for _, name := range []string{"data/oxford-3000.md", "data/oxford-5000.md", "data/cambridge-c2.md"} {
		raw, err := dataFS.ReadFile(name)
		if err != nil {
			panic("cefr: read embedded word list " + name + ": " + err.Error())
		}
		parsed, err := ParseMarkdown(string(raw))
		if err != nil {
			panic("cefr: parse embedded word list " + name + ": " + err.Error())
		}
		if len(parsed) == 0 {
			panic("cefr: embedded word list " + name + " produced zero entries")
		}
		for key, level := range parsed {
			merged[key] = merged[key].Harder(level)
		}
	}
	return &WordList{levels: merged}
}

// Alternative source formats include part-of-speech annotations such as `_(n.)`.
func ParseMarkdown(src string) (map[string]domain.CEFRLevel, error) {
	out := make(map[string]domain.CEFRLevel)
	current := domain.CEFRUnknown
	for _, line := range strings.Split(src, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if rest, ok := strings.CutPrefix(line, "## "); ok {
			level, valid := domain.ParseCEFRLevel(rest)
			if !valid {
				return nil, eris.Errorf("cefr: unrecognised level heading %q", rest)
			}
			current = level
			continue
		}
		if rest, ok := strings.CutPrefix(line, "- "); ok {
			if !current.IsValid() {
				return nil, eris.Errorf("cefr: word %q appears before any level heading", rest)
			}
			if idx := strings.Index(rest, "_("); idx >= 0 {
				rest = rest[:idx]
			}
			key := domain.NormalizeWord(rest)
			if key == "" {
				continue
			}
			out[key] = out[key].Harder(current)
		}
	}
	return out, nil
}
