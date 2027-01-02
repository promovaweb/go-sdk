// Package browserless implements the pdf.Renderer interface over the
// Browserless REST API (/pdf, /screenshot, and /content) using only the Go
// standard library.
//
// Authentication tokens are automatically redacted from APIError values,
// endpoint strings, and transport errors so secrets never leak into logs.
package browserless
