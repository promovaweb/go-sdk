package asaas

import (
	"net/http"
	"testing"
)

// BenchmarkClientGet measures the hot path of an authenticated GET request
// against an in-memory RoundTripper.
func BenchmarkClientGet(b *testing.B) {
	transport := roundTripFunc(func(_ *http.Request) (*http.Response, error) {
		return jsonHTTPResponse(http.StatusOK, `{"id":"cus_1","name":"Alice","email":"a@asaas.example"}`, http.Header{
			"X-Request-Id": []string{"req_bench"},
		}), nil
	})
	client, err := NewClient(
		WithHTTPClient(&http.Client{Transport: transport}),
		WithAuth(APIKeyAuth(NewSecret("sk_bench"))),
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
