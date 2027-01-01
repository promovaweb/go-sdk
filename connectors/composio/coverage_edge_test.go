package composio

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"
)

// TestEdgeBranchesForFullCoverage covers remaining defensive branches in
// extra.go, retry.go, marshal_body.go, presigned.go, tool_error.go, and the
// revoke_on_delete query option encoders.
func TestEdgeBranchesForFullCoverage(t *testing.T) {
	t.Parallel()

	// 1. extra.go decode error path.
	var ev WebhookEvent
	if err := json.Unmarshal([]byte(`"not-an-object"`), &ev); err == nil {
		t.Fatal("expected error unmarshaling string into WebhookEvent")
	}

	// 2. retry.go validation branches (MinDelay < 0, MaxDelay < 0, MinDelay > MaxDelay).
	if err := (RetryPolicy{MaxAttempts: 2, MinDelay: -1}).validate(); err == nil {
		t.Fatal("expected error for negative MinDelay")
	}
	if err := (RetryPolicy{MaxAttempts: 2, MaxDelay: -1}).validate(); err == nil {
		t.Fatal("expected error for negative MaxDelay")
	}
	if err := (RetryPolicy{MaxAttempts: 2, MinDelay: 2 * time.Second, MaxDelay: time.Second}).validate(); err == nil {
		t.Fatal("expected error for MinDelay > MaxDelay")
	}

	// 3. Delete*Options.toQuery encoders (revoke_on_delete).
	truth := true
	if q := (&AuthConfigDeleteOptions{RevokeOnDelete: &truth}).toQuery(); q.Get("revoke_on_delete") != "true" {
		t.Fatalf("AuthConfigDeleteOptions.toQuery() = %v", q)
	}
	if q := (&ConnectedAccountDeleteOptions{RevokeOnDelete: &truth}).toQuery(); q.Get("revoke_on_delete") != "true" {
		t.Fatalf("ConnectedAccountDeleteOptions.toQuery() = %v", q)
	}
	if q := (&ProjectDeleteOptions{RevokeOnDelete: &truth}).toQuery(); q.Get("revoke_on_delete") != "true" {
		t.Fatalf("ProjectDeleteOptions.toQuery() = %v", q)
	}

	// 4. marshal_body.go edge cases.
	c, _ := NewClient(
		WithAPIKey(NewSecret("ak_123456")),
		WithOrgAPIKey(NewSecret("ok_123456")),
		WithUserAPIKey(NewSecret("uk_123456")),
	)
	if s := c.collectCallSecrets(nil, authOrgAPIKey|authUserAPIKey); len(s) != 2 {
		t.Fatalf("collectCallSecrets(org|user) = %v, want 2", s)
	}
	var out []string
	collectSensitiveValues(reflect.Value{}, "", &out)
	var nilPtr *string
	collectSensitiveValues(reflect.ValueOf(nilPtr), "email", &out)
	type withDupExtra struct {
		APIKey Secret                     `json:"api_key,omitzero"`
		Extra  map[string]json.RawMessage `json:"-"`
	}
	dupIn := withDupExtra{
		APIKey: NewSecret("ak_real_123456"),
		Extra:  map[string]json.RawMessage{"api_key": json.RawMessage(`"ignored"`), "other": json.RawMessage(`1`)},
	}
	b, _, err := marshalRequestBody(&dupIn)
	if err != nil || !bytes.Contains(b, []byte("ak_real_123456")) {
		t.Fatalf("marshalRequestBody(&withDupExtra) = %s, %v", b, err)
	}

	// 5. presigned.go nil logger, https sanitizer fallback, and pipe write error.
	if s := sanitizePresignedError(errors.New("Put https://bucket.s3.amazonaws.com/k: EOF"), ""); strings.Contains(s.Error(), "https://") {
		t.Fatalf("sanitizePresignedError(https) leaked URL: %v", s)
	}
	closePipeClient, _ := NewClient(WithHTTPClient(&http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			_ = r.Body.Close()
			return nil, errors.New("rejected before read")
		}),
	}))
	_, _ = closePipeClient.PutPresigned(t.Context(), "https://s3.example.com/obj?sig=1", bytes.NewReader([]byte("payload")), nil)
	// Also cover nil logger on successful PutPresigned.
	okSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(okSrv.Close)
	bareClient, _ := NewClient()
	if _, err := bareClient.PutPresigned(t.Context(), okSrv.URL+"/ok?sig=1", bytes.NewReader([]byte("ok")), nil); err != nil {
		t.Fatalf("PutPresigned(ok, nil logger) error = %v", err)
	}
}

// TestExecutionLogQueryResponseLogsItemExtra verifies that unknown top-level
// fields such as user_id are preserved in Extra on log query items.
func TestExecutionLogQueryResponseLogsItemExtra(t *testing.T) {
	t.Parallel()
	var item ExecutionLogQueryResponseLogsItem
	if err := json.Unmarshal([]byte(`{"id":"log_1","status":"success","user_id":"user_bob"}`), &item); err != nil {
		t.Fatalf("Unmarshal error = %v", err)
	}
	if string(item.Extra["user_id"]) != `"user_bob"` {
		t.Fatalf("Extra[user_id] = %s, want %q", item.Extra["user_id"], "user_bob")
	}
	raw, err := json.Marshal(item)
	if err != nil {
		t.Fatalf("Marshal error = %v", err)
	}
	if !strings.Contains(string(raw), `"user_id":"user_bob"`) {
		t.Fatalf("Marshal output missing preserved user_id: %s", raw)
	}
}
