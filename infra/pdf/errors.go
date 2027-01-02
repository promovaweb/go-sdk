package pdf

import "errors"

var (
	// ErrEmptyDocument is returned when building or rendering a document with no content.
	ErrEmptyDocument = errors.New("pdf: empty document")

	// ErrInvalidOption is returned when PDF, screenshot, or renderer options are invalid.
	ErrInvalidOption = errors.New("pdf: invalid option")

	// ErrRenderFailed is returned when a Renderer fails to produce output.
	ErrRenderFailed = errors.New("pdf: render failed")
)
