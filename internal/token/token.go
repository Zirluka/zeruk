package token

import (
	"zeruk/internal/source"
)

// Kind identifies the category of a token.
type Kind uint16

const (
	Invalid Kind = iota
	EOF
	Identifier
)

type Token struct {
	Kind    Kind
	Literal string
	Span    source.Span
}
