package lexer

import (
	"testing"

	"zeruk/internal/source"
	"zeruk/internal/token"
)

func TestLexEmptyInput(t *testing.T) {
	tokens, diagnostics := Lex(source.File{Text: ""})

	if len(diagnostics) != 0 {
		t.Fatalf("expected no diagnostics, got %v", diagnostics)
	}

	if len(tokens) != 1 {
		t.Fatalf("expected one token, got %d", len(tokens))
	}

	want := token.Token{
		Kind:    token.EOF,
		Literal: "",
		Span:    source.Span{Start: 0, End: 0},
	}
	if got := tokens[0]; got != want {
		t.Fatalf("expected token %+v, got %+v", want, got)
	}
}