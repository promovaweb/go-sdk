// Package pdf provides a programmatic PDF document builder with customizable
// HTML/CSS layouts, print-ready @page styling, XSS-safe text escaping, and a
// pluggable Renderer interface.
//
// It uses only the Go standard library (zero external dependencies) and ships
// with a thread-safe MemoryRenderer for fast, offline testing.
package pdf
