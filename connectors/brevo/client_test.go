package brevo

import (
	"net/http"
	"strings"
	"testing"
)

// TestNewClientUsesDefaultBaseURL proves that NewClient defaults to the
// official Brevo API v3 production base URL and attaches all service handles.
func TestNewClientUsesDefaultBaseURL(t *testing.T) {
	t.Parallel()

	var gotURL string
	transport := roundTripFunc(func(r *http.Request) (*http.Response, error) {
		gotURL = r.URL.String()
		return jsonHTTPResponse(http.StatusOK, `{"id":"item_1","name":"Alice","email":"a@brevo.example"}`, nil), nil
	})
	client, err := NewClient(
		WithHTTPClient(&http.Client{Transport: transport}),
		WithRetry(NoRetry()),
	)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	if client.baseURL.String() != defaultBaseURL {
		t.Fatalf("baseURL = %q, want %q", client.baseURL.String(), defaultBaseURL)
	}
	if _, _, err := testGetItem(t.Context(), client, "item_1"); err != nil {
		t.Fatalf("testGetItem() error = %v", err)
	}
	if !strings.HasPrefix(gotURL, defaultBaseURL+"/") {
		t.Fatalf("request URL = %q, want prefix %q", gotURL, defaultBaseURL+"/")
	}
}

// BenchmarkClientGet measures the hot path of an authenticated GET request
// against an in-memory RoundTripper.
func BenchmarkClientGet(b *testing.B) {
	transport := roundTripFunc(func(_ *http.Request) (*http.Response, error) {
		return jsonHTTPResponse(http.StatusOK, `{"id":"item_1","name":"Alice","email":"a@brevo.example"}`, http.Header{
			"X-Request-Id": []string{"req_bench"},
		}), nil
	})
	client, err := NewClient(
		WithHTTPClient(&http.Client{Transport: transport}),
		WithAPIKey(NewSecret("xkeysib-bench-000000")),
		WithRetry(NoRetry()),
	)
	if err != nil {
		b.Fatalf("NewClient() error = %v", err)
	}

	ctx := b.Context()
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		if _, _, err := testGetItem(ctx, client, "item_1"); err != nil {
			b.Fatalf("testGetItem() error = %v", err)
		}
	}
}
