package chatwoottest

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// failingBodyReader always returns an I/O error to test request body read guards.
type failingBodyReader struct{}

// Read returns an error immediately.
func (failingBodyReader) Read([]byte) (int, error) { return 0, errors.New("body read failed") }

// TestServerBodyValidationAndPathHelpers verifies that body read errors return
// HTTP 400 and that root paths split to nil.
func TestServerBodyValidationAndPathHelpers(t *testing.T) {
	t.Parallel()

	if got := splitPath("/"); got != nil {
		t.Fatalf("splitPath(\"/\") = %v, want nil", got)
	}

	req1 := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/api/v1/accounts/1/campaigns", io.NopCloser(failingBodyReader{}))
	rec1 := httptest.NewRecorder()
	if validateCampaignEnvelope(rec1, req1) {
		t.Fatal("expected validateCampaignEnvelope to reject failing body reader")
	}
	if rec1.Code != http.StatusBadRequest {
		t.Fatalf("validateCampaignEnvelope status = %d, want 400", rec1.Code)
	}

	req2 := httptest.NewRequestWithContext(context.Background(), http.MethodPut, "/api/v1/profile", io.NopCloser(failingBodyReader{}))
	rec2 := httptest.NewRecorder()
	if validateOptionalJSONBody(rec2, req2) {
		t.Fatal("expected validateOptionalJSONBody to reject failing body reader")
	}
	if rec2.Code != http.StatusBadRequest {
		t.Fatalf("validateOptionalJSONBody status = %d, want 400", rec2.Code)
	}
}
