package server

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// MaxRequestBodyBytes is the default maximum HTTP request body size (1 MiB).
const MaxRequestBodyBytes int64 = 1 << 20

// CSP is the default Content Security Policy applied to every response.
const CSP = "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: https:; font-src 'self' data:; connect-src 'self'; frame-ancestors 'none'; base-uri 'self'; form-action 'self'; object-src 'none'"

// SecurityHeaders are added to every response that does not already define them.
var SecurityHeaders = map[string]string{
	"Content-Security-Policy":    CSP,
	"X-Frame-Options":            "DENY",
	"Referrer-Policy":            "no-referrer",
	"X-Content-Type-Options":     "nosniff",
	"Cross-Origin-Opener-Policy": "same-origin",
}

// ValidationIssue describes a single invalid field in a request body.
type ValidationIssue struct {
	Path    string `json:"path"`
	Message string `json:"message"`
}

// APIErrorDetail is the inner error object of APIErrorBody.
type APIErrorDetail struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Issues  []ValidationIssue `json:"issues,omitempty"`
}

// APIErrorBody is the standard error envelope returned by non-2xx API responses.
type APIErrorBody struct {
	Error APIErrorDetail `json:"error"`
}

// HTTPError is a structured route error rendered as APIErrorBody.
type HTTPError struct {
	Status  int
	Code    string
	Message string
	Issues  []ValidationIssue
	Headers map[string]string
}

// Error implements the error interface.
func (e *HTTPError) Error() string { return e.Message }

// ApplySecurityHeaders adds SecurityHeaders to h without overriding existing headers.
func ApplySecurityHeaders(h http.Header) {
	for k, v := range SecurityHeaders {
		if h.Get(k) == "" {
			h.Set(k, v)
		}
	}
}

// WriteJSON writes a JSON response with Cache-Control: no-store.
func WriteJSON(w http.ResponseWriter, status int, data any, headers ...map[string]string) {
	body, err := json.Marshal(data)
	if err != nil {
		body = []byte(`{"error":{"code":"internal","message":"Unexpected server error."}}`)
		status = http.StatusInternalServerError
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	for _, hdrs := range headers {
		for k, v := range hdrs {
			w.Header().Set(k, v)
		}
	}
	w.WriteHeader(status)
	_, _ = w.Write(body)
}

// WriteNoContent writes a 204 No Content response with optional headers.
func WriteNoContent(w http.ResponseWriter, headers ...map[string]string) {
	for _, hdrs := range headers {
		for k, v := range hdrs {
			w.Header().Set(k, v)
		}
	}
	w.WriteHeader(http.StatusNoContent)
}

// WriteError converts an error into an APIErrorBody HTTP response.
func WriteError(w http.ResponseWriter, err error) {
	var he *HTTPError
	if errors.As(err, &he) {
		WriteJSON(w, he.Status, APIErrorBody{
			Error: APIErrorDetail{
				Code:    he.Code,
				Message: he.Message,
				Issues:  he.Issues,
			},
		}, he.Headers)
		return
	}
	var maxBytesErr *http.MaxBytesError
	if errors.As(err, &maxBytesErr) {
		WriteJSON(w, http.StatusRequestEntityTooLarge, APIErrorBody{
			Error: APIErrorDetail{
				Code:    "payload_too_large",
				Message: "Request body is too large.",
			},
		})
		return
	}
	WriteJSON(w, http.StatusInternalServerError, APIErrorBody{
		Error: APIErrorDetail{
			Code:    "internal",
			Message: "Unexpected server error.",
		},
	})
}

func readBodyBytes(r *http.Request) ([]byte, error) {
	data, err := io.ReadAll(r.Body)
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			return nil, &HTTPError{
				Status:  http.StatusRequestEntityTooLarge,
				Code:    "payload_too_large",
				Message: "Request body is too large.",
			}
		}
		return nil, &HTTPError{
			Status:  http.StatusBadRequest,
			Code:    "invalid",
			Message: "Could not read request body.",
		}
	}
	return data, nil
}

func originOfURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return ""
	}
	return strings.ToLower(u.Scheme) + "://" + strings.ToLower(u.Host)
}

func corsHeaders(r *http.Request, publicURL string, allowedOrigins map[string]bool) map[string]string {
	origins := r.Header.Values("Origin")
	if len(origins) != 1 || strings.TrimSpace(origins[0]) == "" {
		return nil
	}
	origin := strings.TrimRight(strings.TrimSpace(origins[0]), "/")
	normOrigin := strings.ToLower(origin)
	pubOrigin := originOfURL(publicURL)
	if normOrigin != pubOrigin && !allowedOrigins[normOrigin] {
		return nil
	}
	return map[string]string{
		"Access-Control-Allow-Origin":   origin,
		"Access-Control-Allow-Methods":  "GET, POST, PUT, DELETE, OPTIONS",
		"Access-Control-Allow-Headers":  "Authorization, Content-Type, X-Tenant-ID, Mcp-Protocol-Version, Mcp-Session-Id",
		"Access-Control-Expose-Headers": "WWW-Authenticate, Mcp-Session-Id",
		"Access-Control-Max-Age":        "600",
		"Vary":                          "Origin",
	}
}
