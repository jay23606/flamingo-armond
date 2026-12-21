package textdic

import (
	"strings"
	"testing"
	"unicode"
)

// Raw rune code points keep CJK literals ASCII in committed source.
func jpRune(runes ...rune) string { return string(runes) }

var (
	lexDefDog  = jpRune(0x72AC)
	lexDefCat  = jpRune(0x732B)
	lexDefBird = jpRune(0x9CE5)
)

func TestLexer_PeekIsNonDestructive_CRLF(t *testing.T) {
	t.Parallel()

	input := "alpha " + lexDefDog + "\r\n" +
		"beta " + lexDefCat + "\r\n" +
		"gamma " + lexDefBird + "\r\n"

	wantTokens := lexAll(t, newLexer(input))

	l2 := newLexer(input)
	for i := 0; i < 5; i++ {
		l2.Peek()
	}
	gotTokens := lexAll(t, l2)

	if len(gotTokens) != len(wantTokens) {
		t.Fatalf("token count: got %d want %d\ngot:  %+v\nwant: %+v",
			len(gotTokens), len(wantTokens), gotTokens, wantTokens)
	}
	for i, want := range wantTokens {
		got := gotTokens[i]
		if got.tok != want.tok || got.str != want.str || got.line != want.line {
			t.Errorf("token[%d]: got {tok:%d str:%q line:%d} want {tok:%d str:%q line:%d}",
				i, got.tok, got.str, got.line, want.tok, want.str, want.line)
		}
	}

	wordLines := make([]int, 0, 3)
	for _, tk := range gotTokens {
		if tk.tok == WORD {
			wordLines = append(wordLines, tk.line)
		}
	}
	if len(wordLines) != 3 {
		t.Fatalf("expected 3 WORD tokens, got %d (%+v)", len(wordLines), gotTokens)
	}
	for i, want := range []int{1, 2, 3} {
		if wordLines[i] != want {
			t.Errorf("WORD[%d] line: got %d want %d", i, wordLines[i], want)
		}
	}
}

func TestLexer_PeekDoesNotAdvanceCursor(t *testing.T) {
	t.Parallel()

	l := newLexer("hello")

	first := l.Peek()
	second := l.Peek()
	if first != second {
		t.Errorf("consecutive Peek calls returned different runes: %q vs %q", first, second)
	}
	if first != 'h' {
		t.Errorf("Peek returned %q, want 'h'", first)
	}

	r, _, err := l.input.ReadRune()
	if err != nil {
		t.Fatalf("ReadRune after Peek: %v", err)
	}
	if r != 'h' {
		t.Errorf("ReadRune after Peek returned %q, want 'h'", r)
	}
}

func TestLexer_UnrecognizedCharEmitsNewlineForRecovery(t *testing.T) {
	t.Parallel()

	l := newLexer("@broken\nword " + lexDefDog + "\n")

	var lval yySymType
	if tok := l.Lex(&lval); tok != NEWLINE {
		t.Fatalf("first token: got %d want NEWLINE", tok)
	}
	if l.lineNo != 2 {
		t.Errorf("lineNo after recovery newline: got %d want 2", l.lineNo)
	}
	if len(l.errors) != 1 {
		t.Fatalf("expected 1 lexer error, got %d (%+v)", len(l.errors), l.errors)
	}
	if pe, ok := l.errors[0].(parseError); !ok {
		t.Fatalf("lexer error type: got %T want parseError", l.errors[0])
	} else {
		if pe.Line != 1 {
			t.Errorf("error line: got %d want 1", pe.Line)
		}
		if !strings.Contains(pe.Message, "unrecognized character '@'") {
			t.Errorf("error message: got %q want unrecognized '@'", pe.Message)
		}
	}

	if tok := l.Lex(&lval); tok != WORD {
		t.Fatalf("second token: got %d want WORD", tok)
	}
	if lval.str != "word" {
		t.Errorf("WORD str: got %q want %q", lval.str, "word")
	}
	if lval.line != 2 {
		t.Errorf("WORD line: got %d want 2", lval.line)
	}
	if tok := l.Lex(&lval); tok != DEFINITION {
		t.Fatalf("third token: got %d want DEFINITION", tok)
	}
	if lval.str != lexDefDog {
		t.Errorf("DEFINITION str: got %q want %q", lval.str, lexDefDog)
	}
}

func TestLexer_WordStopsAtWhitespaceBeforeDefinitionParen(t *testing.T) {
	t.Parallel()

	l := newLexer("primary breadwinner (" + lexDefDog + ")\n")

	var lval yySymType
	if tok := l.Lex(&lval); tok != WORD {
		t.Fatalf("first token: got %d want WORD", tok)
	}
	if lval.str != "primary breadwinner" {
		t.Errorf("WORD str: got %q want %q", lval.str, "primary breadwinner")
	}
	if tok := l.Lex(&lval); tok != DEFINITION {
		t.Fatalf("second token: got %d want DEFINITION", tok)
	}
	wantDefinition := "(" + lexDefDog + ")"
	if lval.str != wantDefinition {
		t.Errorf("DEFINITION str: got %q want %q", lval.str, wantDefinition)
	}
}

func TestLexer_WordKeepsEmbeddedParenWithoutLeadingSpace(t *testing.T) {
	t.Parallel()

	l := newLexer("take(s) " + lexDefDog + "\n")

	var lval yySymType
	if tok := l.Lex(&lval); tok != WORD {
		t.Fatalf("first token: got %d want WORD", tok)
	}
	if lval.str != "take(s)" {
		t.Errorf("WORD str: got %q want %q", lval.str, "take(s)")
	}
	if tok := l.Lex(&lval); tok != DEFINITION {
		t.Fatalf("second token: got %d want DEFINITION", tok)
	}
	if lval.str != lexDefDog {
		t.Errorf("DEFINITION str: got %q want %q", lval.str, lexDefDog)
	}
}

type tokenRecord struct {
	tok  int
	str  string
	line int
}

func lexAll(t *testing.T, l *lexer) []tokenRecord {
	t.Helper()
	var out []tokenRecord
	for {
		var lval yySymType
		tok := l.Lex(&lval)
		if tok == 0 {
			break
		}
		out = append(out, tokenRecord{
			tok:  tok,
			str:  strings.TrimRightFunc(lval.str, unicode.IsSpace),
			line: lval.line,
		})
	}
	return out
}
