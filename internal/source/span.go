package source

// Span is a half-open range of byte offsets in the source text.
type Span struct {
	Start int
	End   int
}