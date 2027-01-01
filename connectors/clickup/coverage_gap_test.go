package clickup

import (
	"bytes"
	"context"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"
)

// TestIteratorErrorAndBreakBranches covers error propagation, early break,
// and zero-cursor termination across all pagination helpers and iterators.
func TestIteratorErrorAndBreakBranches(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("fail") == "1" || r.Header.Get("X-Fail") == "1" {
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"err":"boom","ECODE":"ERR_500"}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasSuffix(r.URL.Path, "/comment"):
			_, _ = w.Write([]byte(`{"comments":[{"id":"","date":"0"}]}`))
		default:
			_, _ = w.Write([]byte(`{"tasks":[{"id":"t1"}],"docs":[{"id":"d1"}],"data":[{"id":"x1"}],"next_cursor":"c2"}`))
		}
	}))
	t.Cleanup(srv.Close)

	failClient, _ := NewClient(
		WithBaseURL(srv.URL),
		WithPersonalToken(NewSecret("pk_iter_123456")),
		WithHeader("X-Fail", "1"),
		WithRetry(NoRetry()),
	)
	ctx := context.Background()

	// All 9 iterators error propagation.
	for _, err := range failClient.Tasks.All(ctx, "l1", nil) {
		if err == nil {
			t.Fatal("Tasks.All expected error")
		}
	}
	for _, err := range failClient.Tasks.AllFiltered(ctx, "ws1", nil) {
		if err == nil {
			t.Fatal("Tasks.AllFiltered expected error")
		}
	}
	for _, err := range failClient.Views.AllTasks(ctx, "v1", nil) {
		if err == nil {
			t.Fatal("Views.AllTasks expected error")
		}
	}
	s0 := int64(1700000000000)
	for _, err := range failClient.Comments.AllTaskComments(ctx, "t1", &CommentsListTaskCommentsOptions{Start: &s0, StartID: "c0"}) {
		if err == nil {
			t.Fatal("Comments.AllTaskComments expected error")
		}
	}
	for _, err := range failClient.Comments.AllChatViewComments(ctx, "v1", nil) {
		if err == nil {
			t.Fatal("Comments.AllChatViewComments expected error")
		}
	}
	for _, err := range failClient.Docs.All(ctx, "ws1", nil) {
		if err == nil {
			t.Fatal("Docs.All expected error")
		}
	}
	for _, err := range failClient.Chat.AllChannels(ctx, "ws1", nil) {
		if err == nil {
			t.Fatal("Chat.AllChannels expected error")
		}
	}
	for _, err := range failClient.Chat.AllMessages(ctx, "ws1", "ch1", nil) {
		if err == nil {
			t.Fatal("Chat.AllMessages expected error")
		}
	}
	for _, err := range failClient.Attachments.All(ctx, "ws1", "tasks", "t1", nil) {
		if err == nil {
			t.Fatal("Attachments.All expected error")
		}
	}

	// Early break in paginateCursor and paginateComments + zero cursor stop.
	okClient, _ := NewClient(
		WithBaseURL(srv.URL),
		WithPersonalToken(NewSecret("pk_iter_123456")),
		WithRetry(NoRetry()),
	)
	for _, err := range okClient.Docs.All(ctx, "ws1", nil) {
		if err != nil {
			t.Fatalf("Docs.All break: %v", err)
		}
		break
	}
	for _, err := range okClient.Comments.AllTaskComments(ctx, "t1", nil) {
		if err != nil {
			t.Fatalf("AllTaskComments zero cursor: %v", err)
		}
	}
	// Early break inside paginateComments.
	for _, err := range paginateComments(ctx, CommentCursor{}, func(_ context.Context, _ CommentCursor) ([]int, error) {
		return []int{1, 2}, nil
	}, func(v int) CommentCursor {
		return CommentCursor{Start: EpochMillis(v), StartID: StringID(strconv.Itoa(v))}
	}) {
		if err != nil {
			t.Fatalf("paginateComments break: %v", err)
		}
		break
	}
}

// TestRequestRetryAndMultipartGaps covers remaining reachable branches in
// request.go (RetryAfter, RateLimit.Reset, MaxDelay cap, deadline abort,
// waitRetry cancel, non-retryable status, JSON encode error, multipart out==nil,
// multipart headers, multipart auth error, multipart size limit, parseErrorItems caps).
func TestRequestRetryAndMultipartGaps(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	// 1. Non-retryable 400 stops immediately even with retries enabled.
	srv400 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"err":"bad","ECODE":"BAD_001"}`))
	}))
	t.Cleanup(srv400.Close)
	cRetry, _ := NewClient(
		WithBaseURL(srv400.URL),
		WithPersonalToken(NewSecret("pk_gap_123456")),
		WithHeader("X-Custom", "1"),
		WithRetry(RetryPolicy{MaxAttempts: 3, MinDelay: time.Microsecond, MaxDelay: 50 * time.Millisecond}),
	)
	if _, _, err := cRetry.Workspaces.List(ctx); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("expected ErrBadRequest, got %v", err)
	}

	// 2. RetryAfter <= MaxDelay retries; RetryAfter > MaxDelay returns immediately.
	calls := 0
	srvRA := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls++
		if calls == 1 {
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		if calls == 2 {
			w.Header().Set("Retry-After", "120")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		_, _ = w.Write([]byte(`{}`))
	}))
	t.Cleanup(srvRA.Close)
	cRA, _ := NewClient(
		WithBaseURL(srvRA.URL),
		WithPersonalToken(NewSecret("pk_gap_123456")),
		WithRetry(RetryPolicy{MaxAttempts: 3, MinDelay: time.Microsecond, MaxDelay: time.Second}),
	)
	cRA.now = func() time.Time { return time.Unix(1700000000, 0).UTC() }
	if _, _, err := cRA.Workspaces.List(ctx); !errors.Is(err, ErrRateLimited) || calls != 2 {
		t.Fatalf("RetryAfter cap: calls=%d err=%v", calls, err)
	}

	// 3. 429 with X-RateLimit-Reset <= MaxDelay retries; > MaxDelay stops immediately.
	baseNow := time.Now().UTC().Add(2 * time.Second).Truncate(time.Second)
	rlCalls := 0
	srvRL := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		rlCalls++
		if rlCalls == 1 {
			w.Header().Set("X-RateLimit-Reset", strconv.FormatInt(baseNow.Unix()+1, 10))
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		if rlCalls == 2 {
			w.Header().Set("X-RateLimit-Reset", strconv.FormatInt(baseNow.Unix()+500, 10))
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		_, _ = w.Write([]byte(`{}`))
	}))
	t.Cleanup(srvRL.Close)
	cRL, _ := NewClient(
		WithBaseURL(srvRL.URL),
		WithPersonalToken(NewSecret("pk_gap_123456")),
		WithRetry(RetryPolicy{MaxAttempts: 3, MinDelay: time.Microsecond, MaxDelay: 2 * time.Second}),
	)
	cRL.now = func() time.Time { return baseNow }
	// Short deadline aborts before sleeping 1s.
	shortCtx, cancelShort := context.WithDeadline(ctx, baseNow.Add(500*time.Millisecond))
	defer cancelShort()
	if _, _, err := cRL.Workspaces.List(shortCtx); !errors.Is(err, ErrRateLimited) {
		t.Fatalf("deadline abort expected ErrRateLimited, got %v", err)
	}

	// 4. Retry on 429 with X-RateLimit-Reset == 1ms succeeds with fast wait, and > MaxDelay aborts.
	rlCalls = 0
	cRL2, _ := NewClient(
		WithBaseURL(srvRL.URL),
		WithPersonalToken(NewSecret("pk_gap_123456")),
		WithRetry(RetryPolicy{MaxAttempts: 3, MinDelay: time.Microsecond, MaxDelay: 2 * time.Second}),
	)
	cRL2.now = func() time.Time { return baseNow.Add(999 * time.Millisecond) }
	// Attempt 1 sleeps 1ms, attempt 2 hits > MaxDelay and stops.
	if _, _, err := cRL2.Workspaces.List(ctx); !errors.Is(err, ErrRateLimited) {
		t.Fatalf("expected ErrRateLimited on attempt 2, got %v", err)
	}

	// 5. Retry on RetryAfter <= MaxDelay and waitRetry canceled.
	srv503 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Retry-After", "10")
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	t.Cleanup(srv503.Close)
	cWaitCancel, _ := NewClient(
		WithBaseURL(srv503.URL),
		WithPersonalToken(NewSecret("pk_gap_123456")),
		WithRetry(RetryPolicy{MaxAttempts: 2, MinDelay: time.Second, MaxDelay: 20 * time.Second}),
	)
	cancelWaitCtx, cancelWait := context.WithCancel(ctx)
	time.AfterFunc(20*time.Millisecond, cancelWait)
	if _, _, err := cWaitCancel.Workspaces.List(cancelWaitCtx); !errors.Is(err, context.Canceled) {
		t.Fatalf("waitRetry cancel expected context.Canceled, got %v", err)
	}

	// 6. Retryable network error (io.ErrUnexpectedEOF) triggers backoffDelay on callErr branch,
	// and deadline abort on callErr returns callErr immediately.
	netAttempts := 0
	cNet, _ := NewClient(
		WithBaseURL("http://127.0.0.1:1"),
		WithHTTPClient(&http.Client{Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
			netAttempts++
			if netAttempts == 1 {
				return nil, io.ErrUnexpectedEOF
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     make(http.Header),
				Body:       io.NopCloser(strings.NewReader(`{}`)),
			}, nil
		})}),
		WithRetry(RetryPolicy{MaxAttempts: 2, MinDelay: time.Microsecond, MaxDelay: time.Millisecond}),
	)
	if _, _, err := cNet.Workspaces.List(ctx); err != nil || netAttempts != 2 {
		t.Fatalf("retryable network error: attempts=%d err=%v", netAttempts, err)
	}
	cNetDeadline, _ := NewClient(
		WithBaseURL("http://127.0.0.1:1"),
		WithHTTPClient(&http.Client{Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
			return nil, io.ErrUnexpectedEOF
		})}),
		WithRetry(RetryPolicy{MaxAttempts: 3, MinDelay: 10 * time.Second, MaxDelay: 10 * time.Second}),
	)
	cNetDeadline.now = func() time.Time { return time.Now().UTC().Add(time.Hour) }
	dlCtx, cancelDL := context.WithTimeout(ctx, 2*time.Second)
	defer cancelDL()
	if _, _, err := cNetDeadline.Workspaces.List(dlCtx); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("callErr deadline abort expected io.ErrUnexpectedEOF, got %v", err)
	}

	// 7. GET body read error (ErrResponseTooLarge) returns readErr directly (not ErrWriteResponseUnreadable).
	cBig, _ := NewClient(
		WithBaseURL("http://127.0.0.1:1"),
		WithMaxResponseBytes(4),
		WithRetry(NoRetry()),
		WithHTTPClient(&http.Client{Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     make(http.Header),
				Body:       io.NopCloser(strings.NewReader(`{"data":"too_long"}`)),
			}, nil
		})}),
	)
	if _, _, err := cBig.Workspaces.List(ctx); !errors.Is(err, ErrResponseTooLarge) {
		t.Fatalf("GET too large expected ErrResponseTooLarge, got %v", err)
	}

	// 8. do() with invalid path segment and unmarshalable body and invalid method.
	if _, err := cBig.do(ctx, requestOptions{method: http.MethodGet, pathSegments: []string{".."}}, nil); err == nil {
		t.Fatal("expected invalid path segment error")
	}
	if _, err := cBig.do(ctx, requestOptions{method: http.MethodPost, body: func() {}}, nil); err == nil {
		t.Fatal("expected JSON encode error")
	}
	if _, err := cBig.do(ctx, requestOptions{method: "BAD\nMETHOD"}, nil); err == nil {
		t.Fatal("expected invalid method error")
	}

	// 9. doMultipart edge cases: invalid path segment, custom headers, auth error, out==nil.
	if _, err := cBig.doMultipart(ctx, multipartOptions{
		pathSegments: []string{".."},
		files:        []multipartFilePart{{fieldName: "f", filename: "a.txt", reader: strings.NewReader("x")}},
	}, nil); err == nil {
		t.Fatal("expected multipart invalid path segment error")
	}
	cMPAuthFail, _ := NewClient(
		WithBaseURL("http://127.0.0.1:1"),
		WithHeader("X-Custom", "1"),
		WithAuth(AuthenticatorFunc(func(_ context.Context, _ *http.Request) error {
			return errors.New("auth boom")
		})),
	)
	if _, err := cMPAuthFail.doMultipart(ctx, multipartOptions{
		pathSegments: []string{"api", "v2", "task", "1", "attachment"},
		files:        []multipartFilePart{{fieldName: "f", filename: "a.txt", reader: strings.NewReader("x")}},
	}, nil); err == nil {
		t.Fatal("expected multipart auth error")
	}
	cMPNoOut, _ := NewClient(
		WithBaseURL("http://127.0.0.1:1"),
		WithHeader("X-Custom", "1"),
		WithHTTPClient(&http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			_, _ = io.Copy(io.Discard, r.Body)
			return &http.Response{
				StatusCode: http.StatusNoContent,
				Header:     make(http.Header),
				Body:       io.NopCloser(strings.NewReader("")),
			}, nil
		})}),
	)
	if resp, err := cMPNoOut.doMultipart(ctx, multipartOptions{
		pathSegments: []string{"api", "v2", "task", "1", "attachment"},
		files:        []multipartFilePart{{fieldName: "f", filename: "a.txt", reader: strings.NewReader("x")}},
	}, nil); err != nil || resp.StatusCode != http.StatusNoContent {
		t.Fatalf("multipart out==nil: resp=%+v err=%v", resp, err)
	}

	// 10. writeMultipartPayload write errors (closed writer).
	mw := multipart.NewWriter(errWriter{err: errors.New("write failed")})
	if err := writeMultipartPayload(mw, map[string]string{"a": "b"}, nil, func() {}); err == nil {
		t.Fatal("expected WriteField error")
	}
	if err := writeMultipartPayload(mw, nil, []multipartFilePart{{fieldName: "f", filename: "a.txt", reader: strings.NewReader("hi")}}, func() {}); err == nil {
		t.Fatal("expected CreatePart error")
	}
	// Part write error after CreatePart succeeds.
	mw2 := multipart.NewWriter(&limitWriter{limit: 200, err: errors.New("short write")})
	if err := writeMultipartPayload(mw2, nil, []multipartFilePart{{fieldName: "f", filename: "a.txt", reader: strings.NewReader(strings.Repeat("a", 500))}}, func() {}); err == nil {
		t.Fatal("expected part.Write error")
	}
	// APIError.Is default branch for unrelated error.
	if (&APIError{StatusCode: 400}).Is(errors.New("unrelated")) {
		t.Fatal("APIError.Is should return false for unrelated error")
	}

	// 11. Helpers: sameOrigin host mismatch, buildRequestURL with basePath, decodeJSON trailing malformed, parseErrorItems caps.
	u1, _ := url.Parse("https://a.example.com")
	u2, _ := url.Parse("https://b.example.com")
	if sameOrigin(u1, u2) {
		t.Fatal("different hosts must not be sameOrigin")
	}
	uPref, _ := url.Parse("https://api.clickup.com/prefix")
	if built, err := buildRequestURL(uPref, []string{"v2"}, nil); err != nil || built.Path != "/prefix/v2" {
		t.Fatalf("basePath join failed: %v %v", built, err)
	}
	var dst map[string]any
	if err := decodeJSON(strings.NewReader(`{} invalid`), &dst); err == nil {
		t.Fatal("expected trailing malformed JSON error")
	}
	if parseErrorItemsArray([]byte(`[]`)) != nil || parseErrorItemsMap([]byte(`{}`)) != nil {
		t.Fatal("empty error items should return nil")
	}
	// Exceed maxErrorItems cap in array and map.
	arrElems := make([]string, maxErrorItems+5)
	for i := range arrElems {
		arrElems[i] = `"e"`
	}
	if items := parseErrorItemsArray([]byte("[" + strings.Join(arrElems, ",") + "]")); len(items) != maxErrorItems {
		t.Fatalf("array cap = %d, want %d", len(items), maxErrorItems)
	}
	var mapParts []string
	for i := range maxErrorItems + 5 {
		mapParts = append(mapParts, `"`+strconv.Itoa(i)+`":"err"`)
	}
	if items := parseErrorItemsMap([]byte("{" + strings.Join(mapParts, ",") + "}")); len(items) != maxErrorItems {
		t.Fatalf("map key cap = %d, want %d", len(items), maxErrorItems)
	}
	if items := parseErrorItemsMap([]byte(`{"a":[` + strings.Join(arrElems, ",") + `]}`)); len(items) != maxErrorItems {
		t.Fatalf("map list cap = %d, want %d", len(items), maxErrorItems)
	}

	// 12. Direct UnmarshalJSON malformed-byte branches & CustomTaskIDOptions with TeamID when false.
	var em EpochMillis
	if err := em.UnmarshalJSON([]byte(`"\`)); err == nil {
		t.Fatal("expected EpochMillis malformed string error")
	}
	var sid StringID
	if err := sid.UnmarshalJSON([]byte(`"\`)); err == nil {
		t.Fatal("expected StringID malformed string error")
	}
	if err := sid.UnmarshalJSON([]byte(`-`)); err == nil {
		t.Fatal("expected StringID malformed number error")
	}
	var fi FlexInt
	if err := fi.UnmarshalJSON([]byte(`"\`)); err == nil {
		t.Fatal("expected FlexInt malformed string error")
	}
	q := url.Values{}
	if err := (CustomTaskIDOptions{CustomTaskIDs: false, TeamID: "ws1"}).applyQuery(q); err != nil || q.Get("team_id") != "ws1" {
		t.Fatalf("CustomTaskIDOptions false with TeamID failed: %v %v", q, err)
	}

	var st Status
	if err := st.UnmarshalJSON([]byte(`"\`)); err == nil {
		t.Fatal("expected Status malformed string error")
	}
	var pr Priority
	if err := pr.UnmarshalJSON([]byte(`"\`)); err == nil {
		t.Fatal("expected Priority malformed string error")
	}
	var usr User
	if err := usr.UnmarshalJSON([]byte(`"\`)); err == nil {
		t.Fatal("expected User malformed string error")
	}

	// 13. collectStructSecrets depth cap & invalid reflect.Value.
	var outSecrets []string
	collectStructSecrets(reflect.Value{}, &outSecrets, 0)
	collectStructSecrets(reflect.ValueOf("x"), &outSecrets, 9)

	// 14. ParseWebhook error branch when VerifyWebhook fails, and marshalWithExtra error branch.
	if _, err := ParseWebhook([]byte(`{}`), http.Header{}, NewSecret("sec_123456")); !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("ParseWebhook missing sig: %v", err)
	}
	if _, err := marshalWithExtra(func() {}, nil); err == nil {
		t.Fatal("expected marshalWithExtra error for unmarshalable value")
	}
}

// TestNonParallelGlobals covers defaultTransport fallback and maxAttachmentBytes
// size cap without racing other parallel tests.
func TestNonParallelGlobals(t *testing.T) {
	// 1. defaultTransport when http.DefaultTransport is not *http.Transport.
	origRT := http.DefaultTransport
	http.DefaultTransport = roundTripFunc(func(_ *http.Request) (*http.Response, error) {
		return nil, errors.New("unused")
	})
	t.Cleanup(func() { http.DefaultTransport = origRT })
	if tr := defaultTransport(); tr == nil {
		t.Fatal("defaultTransport fallback returned nil")
	}

	// 2. maxAttachmentBytes limit enforcement in writeMultipartPayload.
	origMax := maxAttachmentBytes
	maxAttachmentBytes = 4
	t.Cleanup(func() { maxAttachmentBytes = origMax })
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	err := writeMultipartPayload(mw, nil, []multipartFilePart{{
		fieldName: "attachment",
		filename:  "big.bin",
		reader:    strings.NewReader("12345"),
	}}, func() {})
	if err == nil || !strings.Contains(err.Error(), "exceeds maximum size") {
		t.Fatalf("expected maxAttachmentBytes error, got %v", err)
	}
}

// roundTripFunc adapts a function to http.RoundTripper.
type roundTripFunc func(*http.Request) (*http.Response, error)

// RoundTrip invokes f(r).
func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

// errWriter always returns err on Write.
type errWriter struct {
	// err is returned by Write.
	err error
}

// Write returns e.err.
func (e errWriter) Write(_ []byte) (int, error) {
	return 0, e.err
}

// limitWriter succeeds up to limit bytes and then returns err.
type limitWriter struct {
	// limit is the remaining writable byte budget.
	limit int
	// err is returned once limit is exhausted.
	err error
}

// Write decrements limit and returns err when exhausted.
func (w *limitWriter) Write(p []byte) (int, error) {
	if len(p) > w.limit {
		return 0, w.err
	}
	w.limit -= len(p)
	return len(p), nil
}
