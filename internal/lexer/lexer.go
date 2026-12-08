package lexer

import (
	"zeruk/internal/diagnostic"
	"zeruk/internal/source"
	"zeruk/internal/token"
)

func Lex(file source.File) ([]token.Token, []diagnostic.Diagnostic) {
	end := len(file.Text)
	eof := token.Token{
		Kind: token.EOF,
		Span: source.Span{
			Start: end,
			End:   end,
		},
	}

	return []token.Token{eof}, nil
}
