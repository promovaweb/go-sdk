package brevo

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

// TestWireHelpersFullCoverage exercises marshalRequestBody, collectSensitive,
// revealForWire, collectPathQueryPII, Decimal edge cases, idleTimeoutCancel,
// doMultipart, and doDownload error paths.
func TestWireHelpersFullCoverage(t *testing.T) {
	t.Parallel()

	// marshalRequestBody(nil)
	b, s, p, err := marshalRequestBody(nil)
	if err != nil || b != nil || s != nil || p != nil {
		t.Fatalf("marshalRequestBody(nil) = (%v, %v, %v, %v)", b, s, p, err)
	}

	// Struct containing Secret inside pointer, slice, map, and nested structs
	// (including omitzero, json:"-", untagged field, and non-secret nested struct).
	type plainNested struct {
		Label string `json:"label"`
	}
	type secretCarrier struct {
		unexported string
		Ignored    string `json:"-"`
		Untagged   string
		PtrPlain   *plainNested      `json:"ptr_plain,omitzero"`
		Omitted    Secret            `json:"omitted,omitzero"`
		ZeroDec    Decimal           `json:"zero_dec,omitzero"`
		Direct     Secret            `json:"direct"`
		Ptr        *Secret           `json:"ptr,omitzero"`
		NilPtr     *Secret           `json:"nil_ptr"`
		Slice      []Secret          `json:"slice"`
		NilSlice   []Secret          `json:"nil_slice"`
		Map        map[string]Secret `json:"map"`
		NilMap     map[string]Secret `json:"nil_map"`
		Plain      plainNested       `json:"plain"`
		Meta       map[string]any    `json:"attributes"`
		Email      string            `json:"email"`
		CountU     uint64            `json:"phone_uint"`
		ScoreF     float64           `json:"phone_float"`
	}
	ptrSec := NewSecret("ptr-secret-123456")
	payload := secretCarrier{
		unexported: "skip",
		Ignored:    "skip",
		Untagged:   "keep",
		Direct:     NewSecret("direct-secret-123"),
		Ptr:        &ptrSec,
		Slice:      []Secret{NewSecret("slice-secret-123")},
		Map:        map[string]Secret{"k": NewSecret("map-secret-12345")},
		Plain:      plainNested{Label: "ok"},
		Meta:       map[string]any{"phone": "+5511999998888", "cpf": int64(12345678901), "nested": map[string]any{"u": uint64(987654), "f": 456.78}},
		Email:      "alice@brevo.example",
		CountU:     11988887777,
		ScoreF:     987.65,
	}
	wireBytes, sens, piiVals, err := marshalRequestBody(payload)
	if err != nil {
		t.Fatalf("marshalRequestBody: %v", err)
	}
	wireStr := string(wireBytes)
	for _, want := range []string{"direct-secret-123", "ptr-secret-123456", "slice-secret-123", "map-secret-12345", `"Untagged":"keep"`} {
		if !strings.Contains(wireStr, want) {
			t.Fatalf("wire JSON missing %q: %s", want, wireStr)
		}
	}
	if len(sens) < 4 || len(piiVals) < 5 {
		t.Fatalf("expected >=4 secrets and >=5 pii values, got secrets=%v pii=%v", sens, piiVals)
	}

	// collectPathQueryPII with phone path segment and PII query params.
	pii := collectPathQueryPII([]string{"contacts", "+5511999998888"}, url.Values{
		"email": {"bob@brevo.example"},
		"limit": {"10"},
	})
	if len(pii) != 2 {
		t.Fatalf("collectPathQueryPII = %v, want 2 items", pii)
	}

	// Decimal.UnmarshalJSON malformed quoted string and MarshalJSON valid decimal.
	var dec Decimal
	if uErr := dec.UnmarshalJSON([]byte(`"unclosed`)); uErr == nil {
		t.Fatal("expected error for malformed quoted decimal")
	}
	dec = Decimal("12.34")
	mb, err := dec.MarshalJSON()
	if err != nil || string(mb) != "12.34" {
		t.Fatalf("Decimal.MarshalJSON = (%s, %v)", string(mb), err)
	}

	// idleTimeoutCancel fires when idle elapses.
	synctest.Test(t, func(t *testing.T) {
		ctx, ctrl := newIdleTimeoutContext(t.Context(), 10*time.Millisecond)
		defer ctrl.Stop()
		time.Sleep(20 * time.Millisecond)
		synctest.Wait()
		if ctx.Err() == nil {
			t.Fatal("expected idle timeout context to be canceled")
		}
	})

	// doMultipart edge cases: nil ctx, invalid path, auth error, empty 204,
	// invalid JSON, too-large response, out == nil, client headers, read error.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/v3/empty":
			w.WriteHeader(http.StatusNoContent)
		case "/v3/badjson":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{not json`))
		case "/v3/big":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(strings.Repeat("x", 100)))
		case "/v3/ok":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"ok":true}`))
		case "/v3/dl-err":
			w.Header().Set("Content-Length", "50")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("short"))
		}
	}))
	defer srv.Close()

	c, err := NewClient(
		WithBaseURL(srv.URL+"/v3"),
		WithHeader("X-Custom", "1"),
		WithMaxResponseBytes(32),
		WithRetry(NoRetry()),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	var nilCtx context.Context
	if _, err := c.doMultipart(nilCtx, []string{"ok"}, nil, UploadFile{Filename: "a.txt", Body: strings.NewReader("hi")}, nil); err == nil {
		t.Fatal("expected error for nil ctx in doMultipart")
	}
	if _, err := c.doMultipart(t.Context(), []string{".."}, nil, UploadFile{Filename: "a.txt", Body: strings.NewReader("hi")}, nil); err == nil {
		t.Fatal("expected error for bad path segment in doMultipart")
	}
	var out map[string]any
	if _, err := c.doMultipart(t.Context(), []string{"empty"}, nil, UploadFile{Filename: "a.txt", Body: strings.NewReader("hi")}, &out); !errors.Is(err, ErrWriteResponseUnreadable) {
		t.Fatalf("expected ErrWriteResponseUnreadable on 204, got %v", err)
	}
	if _, err := c.doMultipart(t.Context(), []string{"badjson"}, nil, UploadFile{Filename: "a.txt", Body: strings.NewReader("hi")}, &out); !errors.Is(err, ErrWriteResponseUnreadable) {
		t.Fatalf("expected ErrWriteResponseUnreadable on bad json, got %v", err)
	}
	if _, err := c.doMultipart(t.Context(), []string{"big"}, nil, UploadFile{Filename: "a.txt", Body: strings.NewReader("hi")}, &out); !errors.Is(err, ErrWriteResponseUnreadable) {
		t.Fatalf("expected ErrWriteResponseUnreadable on oversized body, got %v", err)
	}
	if _, err := c.doMultipart(t.Context(), []string{"ok"}, nil, UploadFile{Filename: "a.txt", Body: strings.NewReader("hi")}, nil); err != nil {
		t.Fatalf("doMultipart(out=nil): %v", err)
	}
	// Reader error during multipart copy.
	if _, err := c.doMultipart(t.Context(), []string{"ok"}, nil, UploadFile{Filename: "a.txt", Body: errReader{}}, nil); err == nil {
		t.Fatal("expected error from failing upload reader")
	}

	// doDownload edge cases: nil ctx, invalid path, client headers, truncated body, transport error.
	var dlBuf bytes.Buffer
	if _, err := c.doDownload(nilCtx, []string{"ok"}, nil, &dlBuf); err == nil {
		t.Fatal("expected error for nil ctx in doDownload")
	}
	if _, err := c.doDownload(t.Context(), []string{".."}, nil, &dlBuf); err == nil {
		t.Fatal("expected error for bad path segment in doDownload")
	}
	if _, err := c.doDownload(t.Context(), []string{"dl-err"}, nil, &dlBuf); err == nil {
		t.Fatal("expected error for truncated download body")
	}

	// Auth errors on both doMultipart and doDownload.
	cAuthErr, _ := NewClient(
		WithBaseURL(srv.URL+"/v3"),
		WithAuth(AuthenticatorFunc(func(context.Context, *http.Request) error {
			return errors.New("auth boom")
		})),
		WithRetry(NoRetry()),
	)
	if _, err := cAuthErr.doMultipart(t.Context(), []string{"ok"}, nil, UploadFile{Filename: "a.txt", Body: strings.NewReader("hi")}, nil); err == nil {
		t.Fatal("expected auth error in doMultipart")
	}
	if _, err := cAuthErr.doDownload(t.Context(), []string{"ok"}, nil, &dlBuf); err == nil {
		t.Fatal("expected auth error in doDownload")
	}

	// Transport error on doDownload.
	cNetErr, _ := NewClient(
		WithBaseURL(srv.URL+"/v3"),
		WithHTTPClient(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
			return nil, errors.New("dial failed")
		})}),
		WithRetry(NoRetry()),
	)
	if _, err := cNetErr.doDownload(t.Context(), []string{"ok"}, nil, &dlBuf); err == nil {
		t.Fatal("expected transport error in doDownload")
	}
}

// errReader always returns an error from Read.
type errReader struct{}

// Read returns a synthetic I/O error.
func (errReader) Read([]byte) (int, error) {
	return 0, errors.New("synthetic read error")
}
