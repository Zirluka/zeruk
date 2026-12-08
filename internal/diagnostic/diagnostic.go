package diagnostic

import "zeruk/internal/source"

type Diagnostic struct {
	Message string
	Span    source.Span
}