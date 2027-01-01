package hubspot

import (
	"net/http"
	"strings"
	"testing"
)

// TestNewClientUsesEnvironmentBaseURL proves that NewClient derives its
// default base URL directly from Environment.BaseURL() for each environment,
// and that newClientFromConfig rejects an invalid environment base URL.
func TestNewClientUsesEnvironmentBaseURL(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		env  Environment
		opts []Option
	}{
		{name: "default_production", env: Production},
		{name: "explicit_production", env: Production, opts: []Option{WithEnvironment(Production)}},
		{name: "explicit_sandbox", env: Sandbox, opts: []Option{WithEnvironment(Sandbox)}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var gotURL string
			transport := roundTripFunc(func(r *http.Request) (*http.Response, error) {
				gotURL = r.URL.String()
				return jsonHTTPResponse(http.StatusOK, `{"id":"cus_1","name":"Alice","email":"a@hubspot.example"}`, nil), nil
			})
			opts := append([]Option{
				WithHTTPClient(&http.Client{Transport: transport}),
				WithRetry(NoRetry()),
			}, tc.opts...)
			client, err := NewClient(opts...)
			if err != nil {
				t.Fatalf("NewClient() error = %v", err)
			}
			wantBase := tc.env.BaseURL()
			if client.baseURL.String() != wantBase {
				t.Fatalf("baseURL = %q, want %q", client.baseURL.String(), wantBase)
			}
			if _, _, err := testGetItem(t.Context(), client, "item_1"); err != nil {
				t.Fatalf("testGetItem() error = %v", err)
			}
			if !strings.HasPrefix(gotURL, wantBase+"/") {
				t.Fatalf("request URL = %q, want prefix %q", gotURL, wantBase+"/")
			}
		})
	}

	if _, err := newClientFromConfig(config{env: Environment("invalid")}); err == nil {
		t.Fatal("newClientFromConfig(invalid env) = nil, want error")
	}
}

// BenchmarkClientGet measures the hot path of an authenticated GET request
// against an in-memory RoundTripper.
func BenchmarkClientGet(b *testing.B) {
	transport := roundTripFunc(func(_ *http.Request) (*http.Response, error) {
		return jsonHTTPResponse(http.StatusOK, `{"id":"cus_1","name":"Alice","email":"a@hubspot.example"}`, http.Header{
			"X-Request-Id": []string{"req_bench"},
		}), nil
	})
	client, err := NewClient(
		WithHTTPClient(&http.Client{Transport: transport}),
		WithAuth(BearerAuth(NewSecret("sk_bench"))),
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
