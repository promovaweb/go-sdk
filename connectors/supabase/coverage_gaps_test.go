package supabase

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// zeroOnceReader returns (0, nil) once and then (0, io.EOF).
type zeroOnceReader struct {
	// done reports whether the zero-byte read already occurred.
	done bool
}

// Read returns (0, nil) on the first call and (0, io.EOF) thereafter.
func (z *zeroOnceReader) Read([]byte) (int, error) {
	if !z.done {
		z.done = true
		return 0, nil
	}
	return 0, io.EOF
}

// Close is a no-op closer.
func (z *zeroOnceReader) Close() error { return nil }

// failAfterNWriter fails Write after n calls.
type failAfterNWriter struct {
	// allow is the number of Write calls that succeed before returning an error.
	allow int
}

// Write succeeds allow times and then returns io.ErrClosedPipe.
func (f *failAfterNWriter) Write(p []byte) (int, error) {
	if f.allow > 0 {
		f.allow--
		return len(p), nil
	}
	return 0, io.ErrClosedPipe
}

// TestCoverageBranches exercises edge branches across RetryPolicy, StreamableFile,
// QueryReadOnly, encodeFormBody, extra helpers, activityReader, and streaming.
func TestCoverageBranches(t *testing.T) {
	t.Parallel()

	// RetryPolicy validation branches.
	for _, p := range []RetryPolicy{
		{MaxAttempts: 2, MinDelay: -time.Second},
		{MaxAttempts: 2, MaxDelay: -time.Second},
		{MaxAttempts: 2, MinDelay: 2 * time.Second, MaxDelay: time.Second},
	} {
		if err := p.validate(); err == nil {
			t.Errorf("RetryPolicy%+v.validate() = nil, want error", p)
		}
	}

	// StreamableFile JSON round-trip and error.
	var sf StreamableFile
	if err := json.Unmarshal([]byte(`{"extra_k":"v"}`), &sf); err != nil {
		t.Fatalf("StreamableFile Unmarshal: %v", err)
	}
	if b, err := json.Marshal(sf); err != nil || !strings.Contains(string(b), `"extra_k":"v"`) {
		t.Fatalf("StreamableFile Marshal = %s, %v", string(b), err)
	}
	if err := json.Unmarshal([]byte(`"bad"`), &sf); err == nil {
		t.Error("expected StreamableFile error on non-object")
	}

	// AnalyticsError invalid string and invalid object JSON directly via UnmarshalJSON.
	var ae AnalyticsError
	if err := ae.UnmarshalJSON([]byte(`"bad`)); err == nil {
		t.Error("expected AnalyticsError invalid string error")
	}
	if err := ae.UnmarshalJSON([]byte(`{"code":"not-a-number"}`)); err == nil {
		t.Error("expected AnalyticsError invalid object error")
	}

	// encodeFormBody with unexported, ignored, and untagged fields.
	type formTest struct {
		hidden  string
		Ignored string `json:"-"`
		Plain   string
	}
	vals, _ := encodeFormBody(formTest{hidden: "x", Ignored: "y", Plain: "z"})
	if vals.Get("Plain") != "z" || vals.Get("Ignored") != "" {
		t.Fatalf("encodeFormBody = %v", vals)
	}

	// extra.go: untagged field, isZeroValue on struct without IsZero, isEmptyValue default kind.
	type extraEdge struct {
		Plain string
		Sub   struct{ X int }  `json:"sub,omitzero"`
		Tok   Secret           `json:"tok"`
		Sub2  struct{ Y int }  `json:"sub2,omitempty"`
		Unset Nullable[string] `json:"unset"`
	}
	b, secs, err := marshalWireJSON(extraEdge{Plain: "hi", Tok: NewSecret("sec_edge_123")})
	if err != nil || len(secs) != 1 || !strings.Contains(string(b), `"Plain":"hi"`) {
		t.Fatalf("marshalWireJSON extraEdge = %s, %v, %v", string(b), secs, err)
	}

	// activityReader exact-limit EOF and zero-byte probe branches.
	_, idle := newIdleTimer(t.Context(), time.Second)
	defer idle.Stop()
	arEOF := &activityReader{rc: io.NopCloser(strings.NewReader("ab")), idle: idle, maxBytes: 2}
	buf := make([]byte, 2)
	if n, rErr := arEOF.Read(buf); n != 2 || rErr != nil {
		t.Fatalf("arEOF first read = %d, %v", n, rErr)
	}
	if n, rErr := arEOF.Read(buf); n != 0 || !errors.Is(rErr, io.EOF) {
		t.Fatalf("arEOF second read = %d, %v", n, rErr)
	}
	arZero := &activityReader{rc: &zeroOnceReader{}, idle: idle, maxBytes: 1, readBytes: 1}
	if n, rErr := arZero.Read(buf); n != 0 || !errors.Is(rErr, io.EOF) {
		t.Fatalf("arZero probe = %d, %v", n, rErr)
	}

	// writeMultipartBody write failure branches (WriteField, CreatePart, part.Write).
	for _, allow := range []int{0, 1, 3} {
		mw := multipart.NewWriter(&failAfterNWriter{allow: allow})
		wErr := writeMultipartBody(mw,
			[]multipartField{{name: "meta", value: "{}"}},
			[]MultipartFile{{FieldName: "file", Filename: "a.ts", Reader: strings.NewReader("hello")}},
			[]string{"text/plain"},
			idle,
		)
		if wErr == nil {
			t.Errorf("writeMultipartBody(allow=%d) succeeded, want error", allow)
		}
	}

	// QueryReadOnly with non-empty SQL + doMultipart/doStream invalid HTTP method + connect error.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/hang-headers" {
			<-r.Context().Done()
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{"n":1}]`))
	}))
	defer srv.Close()

	mgmt, err := NewManagementClient(
		WithBaseURL(srv.URL),
		WithAccessToken(NewSecret("sbp_cov_token_123")),
		WithTimeout(30*time.Millisecond),
		WithRetry(NoRetry()),
	)
	if err != nil {
		t.Fatalf("NewManagementClient: %v", err)
	}
	if _, _, err := mgmt.Database.QueryReadOnly(t.Context(), "abcdefghijklmnopqrst", ReadOnlyQueryBody{Query: "SELECT 1"}); err != nil {
		t.Fatalf("QueryReadOnly: %v", err)
	}
	if _, err := mgmt.tr.doMultipart(t.Context(), "BAD\nMETHOD", []string{"v1"}, nil, nil, nil, nil); err == nil {
		t.Error("doMultipart bad method succeeded, want error")
	}
	if _, err := mgmt.tr.doMultipart(t.Context(), http.MethodPost, []string{"v1"}, nil, nil, []MultipartFile{{Filename: ""}}, nil); err == nil {
		t.Error("doMultipart bad file succeeded, want error")
	}
	if _, _, err := mgmt.tr.doStream(t.Context(), requestOptions{method: "BAD\nMETHOD", pathSegments: []string{"v1"}}, nil); err == nil {
		t.Error("doStream bad method succeeded, want error")
	}
	// doStream idle timeout before response headers arrive.
	if _, _, err := mgmt.tr.doStream(t.Context(), requestOptions{method: http.MethodGet, pathSegments: []string{"v1", "hang-headers"}}, nil); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("doStream hang-headers = %v, want DeadlineExceeded", err)
	}
	// extractSQLRedactions ignores empty and malformed raw JSON parameters,
	// and buildValueReplacer ignores short variants.
	if got := extractSQLRedactions("", []json.RawMessage{json.RawMessage(`   `), json.RawMessage(`{bad`), json.RawMessage(`"ab"`)}); len(got) != 0 {
		t.Fatalf("extractSQLRedactions = %v, want empty", got)
	}
	if r := buildValueReplacer([]string{"ab"}, 3); r != nil {
		t.Fatal("buildValueReplacer with only short values should return nil")
	}

	// doStream non-timeout network error (closed server).
	closedSrv := httptest.NewServer(http.NotFoundHandler())
	closedURL := closedSrv.URL
	closedSrv.Close()
	closedMgmt, _ := NewManagementClient(WithBaseURL(closedURL), WithAccessToken(NewSecret("sbp_closed_123")), WithRetry(NoRetry()))
	if _, _, err := closedMgmt.tr.doStream(t.Context(), requestOptions{method: http.MethodGet, pathSegments: []string{"v1"}}, nil); err == nil {
		t.Error("doStream closed server succeeded, want error")
	}
}
