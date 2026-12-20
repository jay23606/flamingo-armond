package textdic

import (
	"fmt"
	"io"
	"strings"
	"unicode"
)

// Explicitly recognize U+3000 in case a future Go release reclassifies it.
const ideographicSpace rune = 0x3000

type lexer struct {
	input     *strings.Reader
	lineNo    int
	tokenLine int
	errors    []error
}

func newLexer(input string) *lexer {
	return &lexer{input: strings.NewReader(input), lineNo: 1, tokenLine: 1}
}

// Seek avoids depending on the reader's UnreadRune semantics.
func (l *lexer) Peek() rune {
	offset, err := l.input.Seek(0, io.SeekCurrent)
	if err != nil {
		return 0
	}
	r, _, readErr := l.input.ReadRune()
	if readErr != nil {
		return 0
	}
	l.input.Seek(offset, io.SeekStart) //nolint:errcheck
	return r
}

func (l *lexer) isNewLine(r rune) bool {
	return r == '\n' || r == '\r'
}

func (l *lexer) IsWhitespace(r rune) bool {
	return unicode.IsSpace(r) || r == ideographicSpace
}

// Existing dictionary headwords use hyphens, colons, semicolons, and backslashes.
// Numbers matched by isJapanese would stall lexWord because it stops without consuming them.
func (l *lexer) isEnglishAndWhitespace(r rune) bool {
	return unicode.IsLetter(r) && r < unicode.MaxASCII || l.IsWhitespace(r) || (unicode.IsNumber(r) && !l.isJapanese(r)) || strings.ContainsRune("-;:\\", r)
}

func (l *lexer) isJapanese(r rune) bool {
	return unicode.Is(unicode.Hiragana, r) || unicode.Is(unicode.Katakana, r) || unicode.Is(unicode.Han, r) || (r >= 0x3000 && r <= 0x303F) || (r >= 0xFF00 && r <= 0xFFEF)
}

// Dictionaries use '(' and '[' to prefix or bracket Japanese definitions.
func (l *lexer) canStartDefinition(r rune) bool {
	return l.isJapanese(r) || r == '(' || r == '['
}

func (l *lexer) Lex(lval *yySymType) int {
	r, err := l.skipWhiteSpace()
	if err == io.EOF {
		return 0
	}
	if err != nil {
		l.Error("read: " + err.Error())
		return 0
	}

	if l.isNewLine(r) {
		if r == '\r' && l.Peek() == '\n' {
			l.input.ReadRune() //nolint:errcheck
		}
		l.tokenLine = l.lineNo
		l.lineNo++
		return NEWLINE
	}
	l.tokenLine = l.lineNo
	if l.isEnglishAndWhitespace(r) {
		return l.lexWord(lval)
	}
	if l.canStartDefinition(r) {
		return l.lexDefinition(lval)
	}
	snippet, tok := l.recoverLineForUnrecognized(r)
	l.errors = append(l.errors, parseError{
		Line:    l.tokenLine,
		Message: fmt.Sprintf("unrecognized character %q", r),
		Kind:    SkipKindUnrecognized,
		Snippet: snippet,
	})
	return tok
}

func (l *lexer) lexRun(stop func(rune) bool) string {
	var b strings.Builder
	l.input.UnreadRune()
	for {
		r, _, err := l.input.ReadRune()
		if err != nil {
			if err != io.EOF {
				// UnreadRune is only valid after a successful ReadRune.
				l.Error("read: " + err.Error())
			}
			break
		}
		if stop(r) {
			l.input.UnreadRune()
			break
		}
		b.WriteRune(r)
	}
	return strings.TrimRightFunc(b.String(), unicode.IsSpace)
}

func (l *lexer) lexWord(lval *yySymType) int {
	var b strings.Builder
	l.input.UnreadRune()
	var prev rune
	for {
		r, _, err := l.input.ReadRune()
		if err != nil {
			if err != io.EOF {
				l.Error("read: " + err.Error())
			}
			break
		}
		if l.isJapanese(r) || l.isNewLine(r) || ((r == '(' || r == '[') && l.IsWhitespace(prev)) {
			l.input.UnreadRune()
			break
		}
		b.WriteRune(r)
		prev = r
	}
	lval.str = strings.TrimRightFunc(b.String(), unicode.IsSpace)
	lval.line = l.lineNo
	return WORD
}

func (l *lexer) lexDefinition(lval *yySymType) int {
	lval.str = l.lexRun(l.isNewLine)
	lval.line = l.lineNo
	return DEFINITION
}

// The grammar has no error production, so emitting NEWLINE lets its blank-line production recover malformed lines.
func (l *lexer) recoverLineForUnrecognized(first rune) (string, int) {
	var b strings.Builder
	b.WriteRune(first)
	for {
		r, _, err := l.input.ReadRune()
		if err != nil {
			if err != io.EOF {
				l.Error("read: " + err.Error())
			}
			return b.String(), NEWLINE
		}
		if l.isNewLine(r) {
			if r == '\r' && l.Peek() == '\n' {
				l.input.ReadRune() //nolint:errcheck
			}
			l.tokenLine = l.lineNo
			l.lineNo++
			return b.String(), NEWLINE
		}
		b.WriteRune(r)
	}
}

func (l *lexer) skipWhiteSpace() (rune, error) {
	for {
		r, _, err := l.input.ReadRune()
		if err != nil || !l.IsWhitespace(r) || l.isNewLine(r) {
			return r, err
		}
	}
}

// lineNo may have advanced past the offending line terminator.
func (l *lexer) Error(e string) {
	line := l.tokenLine
	if line < 1 {
		line = l.lineNo
	}
	l.errors = append(l.errors, parseError{Line: line, Message: e, Kind: SkipKindHard, Snippet: ""})
}
