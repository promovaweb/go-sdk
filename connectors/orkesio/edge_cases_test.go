package orkesio

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"testing/iotest"
	"time"
)

// errWriter is an io.Writer that always fails with err.
type errWriter struct {
	// err is returned by Write.
	err error
}

// Write always fails with w.err.
func (w errWriter) Write([]byte) (int, error) {
	return 0, w.err
}

// TestCoverageBoostEdgeCases covers reachable error and boundary branches
// across events, media, payments, pagination, request, errors, and retry helpers.
func TestCoverageBoostEdgeCases(t *testing.T) {
	t.Parallel()

	// EventDecodeError with empty EventID and Unwrap.
	inner := errors.New("syntax")
	ed := &EventDecodeError{Err: inner}
	if ed.Error() != ErrInvalidEvent.Error() || !errors.Is(ed, inner) || !errors.Is(ed, ErrInvalidEvent) {
		t.Fatalf("EventDecodeError = %v", ed)
	}

	// clampDuration (low, mid, high) and sseReconnectWait.
	if clampDuration(time.Millisecond, 10*time.Millisecond, time.Second) != 10*time.Millisecond {
		t.Fatal("clampDuration lower bound failed")
	}
	if clampDuration(50*time.Millisecond, 10*time.Millisecond, time.Second) != 50*time.Millisecond {
		t.Fatal("clampDuration in-range failed")
	}
	if clampDuration(5*time.Second, 10*time.Millisecond, time.Second) != time.Second {
		t.Fatal("clampDuration upper bound failed")
	}
	pol := RetryPolicy{MaxAttempts: 2, MinDelay: 10 * time.Millisecond, MaxDelay: time.Second}
	if sseReconnectWait(pol, 25*time.Millisecond, 1) != 25*time.Millisecond {
		t.Fatal("sseReconnectWait server hint failed")
	}

	// readSSELine exceeding bufio buffer (64 KiB) both within and over maxBytes.
	bigLine := strings.Repeat("x", 70<<10) + "\n"
	gotLine, err := readSSELine(bufio.NewReaderSize(strings.NewReader(bigLine), 1024), 80<<10)
	if err != nil || len(gotLine) != 70<<10 {
		t.Fatalf("readSSELine big ok = (%d, %v)", len(gotLine), err)
	}
	if _, lineErr := readSSELine(bufio.NewReaderSize(strings.NewReader(bigLine), 1024), 2048); !errors.Is(lineErr, ErrEventTooLarge) {
		t.Fatalf("readSSELine big over = %v, want ErrEventTooLarge", lineErr)
	}

	// readSSEStream with underlying reader error and oversized data skipping.
	var flag bool
	_, _, _, readErr := readSSEStream(iotest.ErrReader(errors.New("boom")), newEventDedup(4), 64, &flag, func(StreamEvent, error) bool { return true })
	if readErr == nil || !strings.Contains(readErr.Error(), "boom") {
		t.Fatalf("readSSEStream err = %v", readErr)
	}
	var sawOversize bool
	_, _, _, _ = readSSEStream(strings.NewReader("data: "+strings.Repeat("a", 70)+"\ndata: extra\n\n"), newEventDedup(4), 64, &flag, func(_ StreamEvent, e error) bool {
		if errors.Is(e, ErrEventTooLarge) {
			sawOversize = true
		}
		return true
	})
	if !sawOversize {
		t.Fatal("expected ErrEventTooLarge for oversized multi-line event")
	}

	// checkMediaRedirect maxRedirects and userinfo rejection.
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, "https://user:pass@cdn.example.com/a", nil)
	if redirErr := checkMediaRedirect(req, []*http.Request{req}); !errors.Is(redirErr, errRedirectBlocked) {
		t.Fatalf("media userinfo redirect = %v", redirErr)
	}
	many := make([]*http.Request, maxRedirects+1)
	if redirErr := checkMediaRedirect(req, many); !errors.Is(redirErr, errRedirectBlocked) {
		t.Fatalf("media maxRedirects = %v", redirErr)
	}

	// DownloadMediaTo writer error.
	mediaSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, "abc")
	}))
	defer mediaSrv.Close()
	cMedia, _ := NewClient(WithBaseURL(mediaSrv.URL))
	if _, _, wErr := cMedia.DownloadMediaTo(context.Background(), mediaSrv.URL+"/m", errWriter{err: errors.New("disk full")}, 1024); wErr == nil {
		t.Fatal("DownloadMediaTo writer error succeeded")
	}

	// SendPayment nil validate and invalid local error in Messages.Send.
	var nilPay *SendPayment
	if valErr := nilPay.validate(); valErr != nil {
		t.Fatalf("nil SendPayment.validate() = %v", valErr)
	}
	c, _ := NewClient(WithBaseURL("https://example.orkesio.dev"), WithToken(NewSecret("tok")), WithInboxID("inb"))
	if _, _, sendErr := c.Messages.Send(context.Background(), SendMessageParams{
		To:          "5511999990001",
		Type:        "payment",
		SendPayment: &SendPayment{},
	}); sendErr == nil {
		t.Fatal("Messages.Send with invalid SendPayment succeeded")
	}
	if valErr := (&SendPayment{Amount: new(DecimalAmount("007"))}).validate(); valErr == nil {
		t.Fatal("SendPayment invalid DecimalAmount succeeded")
	}

	// DecimalAmount("").IsZero()
	if !DecimalAmount("").IsZero() {
		t.Fatal("empty DecimalAmount should be zero")
	}

	// errors.go helpers: cloneSafeHeaders, stripURLSensitive, truncateUTF8, Error, Is.
	if cloneSafeHeaders(nil) != nil {
		t.Fatal("cloneSafeHeaders(nil) != nil")
	}
	if stripURLSensitive("://bad?secret=1#f") != "://bad" {
		t.Fatalf("stripURLSensitive fallback = %q", stripURLSensitive("://bad?secret=1#f"))
	}
	if truncateUTF8("abcdef", 0) != "" || truncateUTF8("abcdef", 2) != ".." {
		t.Fatal("truncateUTF8 edge cases failed")
	}
	singleErr := &APIError{StatusCode: 400, Errors: []ErrorItem{{Field: "to", Description: "required"}}}
	if !strings.Contains(singleErr.Error(), "to: required") {
		t.Fatalf("single error item format = %q", singleErr.Error())
	}
	hugeReqID := &APIError{StatusCode: 500, Message: strings.Repeat("m", 600), RequestID: strings.Repeat("r", 200)}
	if len(hugeReqID.Error()) > maxErrorStringBytes {
		t.Fatalf("huge APIError.Error() exceeded cap: %d", len(hugeReqID.Error()))
	}
	if (&APIError{StatusCode: 400}).Is(ErrBadRequest) != true ||
		(&APIError{StatusCode: 403}).Is(ErrForbidden) != true ||
		(&APIError{StatusCode: 404}).Is(ErrNotFound) != true ||
		(&APIError{StatusCode: 409}).Is(ErrConflict) != true ||
		(&APIError{StatusCode: 500}).Is(ErrServer) != true ||
		(&APIError{StatusCode: 418}).Is(ErrNotFound) != false {
		t.Fatal("APIError.Is sentinel mismatch")
	}

	// sanitizeURLError with non-url error and url.Error.
	plain := errors.New("plain")
	if !errors.Is(sanitizeURLError(plain), plain) {
		t.Fatal("sanitizeURLError altered plain error")
	}
	uErr := &url.Error{Op: "Get", URL: "https://u:p@example.orkesio.dev/x?token=sec#h", Err: io.EOF}
	if s := sanitizeURLError(uErr).Error(); strings.Contains(s, "sec") || strings.Contains(s, "u:p") {
		t.Fatalf("sanitizeURLError leaked sensitive URL: %s", s)
	}

	// ParseWebhook error propagation when VerifyWebhook fails.
	if _, whErr := ParseWebhook([]byte(`{}`), nil, Secret{}); !errors.Is(whErr, ErrInvalidSignature) {
		t.Fatalf("ParseWebhook invalid = %v", whErr)
	}

	// paginate with initial cursor and fetch error.
	wantFetchErr := errors.New("fetch failed")
	for _, pErr := range paginate(context.Background(), ListOptions{Cursor: "c0"}, func(context.Context, ListOptions) (Page[string], error) {
		return Page[string]{}, wantFetchErr
	}) {
		if !errors.Is(pErr, wantFetchErr) {
			t.Fatalf("paginate fetch err = %v", pErr)
		}
	}

	// retry.go edge cases.
	if isRetryableError(context.Background(), errors.New("permanent")) {
		t.Fatal("plain error should not be retryable")
	}
	if _, ok := parseRetryAfter("not-a-date", time.Now()); ok {
		t.Fatal("invalid Retry-After should fail")
	}
	if d, ok := parseRetryAfter("99999999999999999", time.Now()); !ok || d <= 0 {
		t.Fatalf("overflow Retry-After = (%v, %v)", d, ok)
	}
	if (RetryPolicy{MaxAttempts: 5, MinDelay: time.Hour, MaxDelay: time.Minute}).backoffDelay(4) > time.Minute {
		t.Fatal("backoffDelay exceeded MaxDelay")
	}
	if (RetryPolicy{MaxAttempts: 10, MinDelay: 1 << 60, MaxDelay: 1 << 61}).backoffDelay(4) > 1<<61 {
		t.Fatal("backoffDelay overflow guard failed")
	}
}

// TestCoverageBoostRequestAndSSEBranches covers retry on network errors,
// Retry-After exceeding MaxDelay, deadline-shortened retries, SSE network
// reconnect, and JSON error payload parser edge cases.
func TestCoverageBoostRequestAndSSEBranches(t *testing.T) {
	t.Parallel()

	// 1. Client.do retries on transient io.ErrUnexpectedEOF and succeeds.
	var attempts atomic.Int32
	hc := &http.Client{
		Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
			if attempts.Add(1) == 1 {
				return nil, io.ErrUnexpectedEOF
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     make(http.Header),
				Body:       io.NopCloser(strings.NewReader(`{"info":"ok","status":{"server_status":"running"}}`)),
			}, nil
		}),
	}
	c, _ := NewClient(
		WithBaseURL("https://example.orkesio.dev"),
		WithHTTPClient(hc),
		WithRetry(RetryPolicy{MaxAttempts: 3, MinDelay: time.Millisecond, MaxDelay: 5 * time.Millisecond}),
	)
	if _, err := c.do(context.Background(), requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"status"},
		headers:      http.Header{"X-Call": {"1"}},
		auth:         authNone,
	}, &ServerStatus{}); err != nil || attempts.Load() != 2 {
		t.Fatalf("network retry = (err=%v, attempts=%d)", err, attempts.Load())
	}

	// 2. Retry-After > MaxDelay stops immediately without retrying.
	hc2 := &http.Client{
		Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
			h := make(http.Header)
			h.Set("Retry-After", "60")
			return &http.Response{
				StatusCode: http.StatusTooManyRequests,
				Header:     h,
				Body:       io.NopCloser(strings.NewReader(`{"error":"rate_limited"}`)),
			}, nil
		}),
	}
	c2, _ := NewClient(
		WithBaseURL("https://example.orkesio.dev"),
		WithHTTPClient(hc2),
		WithRetry(RetryPolicy{MaxAttempts: 3, MinDelay: time.Millisecond, MaxDelay: 5 * time.Millisecond}),
	)
	if _, _, err := c2.Server.Status(context.Background()); !errors.Is(err, ErrRateLimited) {
		t.Fatalf("Retry-After > MaxDelay = %v", err)
	}

	// 3. SSE network error reconnects and delivers event on second attempt.
	var sseCalls atomic.Int32
	hcSSE := &http.Client{
		Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
			if sseCalls.Add(1) == 1 {
				return nil, io.ErrUnexpectedEOF
			}
			h := make(http.Header)
			h.Set("Content-Type", "text/event-stream")
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     h,
				Body:       io.NopCloser(strings.NewReader("id: e1\ndata: {\"id\":\"e1\",\"type\":\"inbox.status\"}\n\n")),
			}, nil
		}),
	}
	cSSE, _ := NewClient(
		WithBaseURL("https://example.orkesio.dev"),
		WithToken(NewSecret("tok")),
		WithInboxID("inb"),
		WithHTTPClient(hcSSE),
	)
	var gotSSE bool
	for ev, err := range cSSE.Events.Stream(context.Background(), StreamOptions{
		Reconnect:         true,
		MinReconnectDelay: 5 * time.Millisecond,
		MaxReconnectDelay: time.Millisecond, // tests MaxDelay < MinDelay clamp
	}) {
		if err != nil {
			t.Fatalf("SSE network reconnect err = %v", err)
		}
		if ev.Event.ID == "e1" {
			gotSSE = true
			break
		}
	}
	if !gotSSE {
		t.Fatal("expected SSE event after network reconnect")
	}

	// 4. buildRequestURL with empty pathSegments and readLimitedBody / decodeJSON errors.
	base, _ := url.Parse("https://example.orkesio.dev")
	if u, err := buildRequestURL(base, nil, nil); err != nil || u.Path != "/" {
		t.Fatalf("buildRequestURL empty = (%v, %v)", u, err)
	}
	if _, err := readLimitedBody(iotest.ErrReader(errors.New("read fail")), 64); err == nil {
		t.Fatal("readLimitedBody err reader succeeded")
	}
	var dst map[string]any
	if err := decodeJSON(strings.NewReader(`{} {bad`), &dst); err == nil {
		t.Fatal("decodeJSON trailing bad json succeeded")
	}

	// 5. parseNestedErrorField, parseErrorItemsArray, parseErrorItemsMap, parseJSONString edge cases.
	ae := &APIError{}
	parseNestedErrorField(json.RawMessage(`123`), ae)
	parseNestedErrorField(json.RawMessage(`{bad`), ae)
	if parseErrorItemsArray([]byte(`[]`)) != nil {
		t.Fatal("empty array should return nil")
	}
	if parseErrorItemsArray([]byte(`[123, {bad}, {}]`)) != nil {
		t.Fatal("invalid array items should return nil")
	}
	if parseErrorItemsMap([]byte(`{}`)) != nil {
		t.Fatal("empty map should return nil")
	}
	if parseErrorItemsMap([]byte(`{"a": 123, "b": [123]}`)) != nil {
		t.Fatal("non-string map values should return nil")
	}
	if parseJSONString(json.RawMessage(`"unterminated`)) != "" {
		t.Fatal("malformed JSON string should return empty")
	}
}

// TestRemainingEdgeCases covers remaining defensive and boundary branches in
// errors, money, retry, request, media, and events.
func TestRemainingEdgeCases(t *testing.T) {
	// 1. errors.go: budget <= 0, APIError.Is default false, stripURLSensitive invalid without ?/#.
	hugeErr := &APIError{
		StatusCode: http.StatusInternalServerError,
		RequestID:  strings.Repeat("r", maxErrorStringBytes),
		Message:    "msg",
	}
	if len(hugeErr.Error()) > maxErrorStringBytes {
		t.Fatalf("huge APIError exceeded maxErrorStringBytes: %d", len(hugeErr.Error()))
	}
	if errors.Is(&APIError{StatusCode: http.StatusInternalServerError}, errors.New("unrelated")) {
		t.Fatal("APIError.Is matched unrelated error")
	}
	if got := stripURLSensitive("://bad-url"); got != "://bad-url" {
		t.Fatalf("stripURLSensitive invalid = %q", got)
	}

	// 2. money.go: int64 overflow on digits-only ParseMillies.
	if _, err := ParseMillies("99999999999999999999999999999"); err == nil {
		t.Fatal("ParseMillies overflow succeeded, want error")
	}

	// 3. retry.go: overflow guard + delay <= 0 (MaxDelay == 0), and MaxDelay clamp (attempt == 1, MinDelay > MaxDelay).
	pOver := RetryPolicy{MinDelay: time.Hour, MaxDelay: 0}
	if d := pOver.backoffDelay(100); d != 0 {
		t.Fatalf("backoffDelay overflow with MaxDelay=0 = %v, want 0", d)
	}
	pClamp := RetryPolicy{MinDelay: 2 * time.Second, MaxDelay: time.Second}
	if d := pClamp.backoffDelay(1); d < 0 || d > time.Second {
		t.Fatalf("backoffDelay clamp = %v", d)
	}

	// 4. request.go: defaultTransport fallback, checkSameOriginRedirect empty via, sameOrigin different host,
	// buildRequestURL encoded slash, decodeJSON trailing valid JSON, applyErrorDetail description,
	// parseErrorItemsArray non-object/empty/nil, parseErrorItemsMap maxErrorItems outer & inner.
	origTransport := http.DefaultTransport
	http.DefaultTransport = roundTripFunc(func(*http.Request) (*http.Response, error) { return nil, errors.New("stub") })
	cloned := defaultTransport()
	http.DefaultTransport = origTransport
	if cloned == nil {
		t.Fatal("defaultTransport fallback returned nil")
	}

	reqCheck, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, "https://a.example.com", nil)
	if err := checkSameOriginRedirect(reqCheck, nil); err != nil {
		t.Fatalf("checkSameOriginRedirect empty via = %v, want nil", err)
	}
	uA, _ := url.Parse("https://a.example.com")
	uB, _ := url.Parse("https://b.example.com")
	if sameOrigin(uA, uB) {
		t.Fatal("sameOrigin matched different hosts")
	}
	uSlash, err := buildRequestURL(uA, []string{"chats", "a/b"}, nil)
	if err != nil || uSlash.RawPath == "" {
		t.Fatalf("buildRequestURL slash = (%v, %v), want non-empty RawPath", uSlash, err)
	}
	var obj map[string]any
	if decErr := decodeJSON(strings.NewReader(`{"a":1}{"b":2}`), &obj); decErr == nil {
		t.Fatal("decodeJSON trailing valid JSON succeeded, want error")
	}
	aeDesc := parseAPIError(http.StatusBadRequest, http.Header{}, []byte(`{"error":{"code":"c","description":"from description"}}`), "req_1", time.Now())
	if aeDesc.Message != "from description" {
		t.Fatalf("applyErrorDetail description = %q", aeDesc.Message)
	}
	if parseErrorItemsArray([]byte(`[123, {}]`)) != nil {
		t.Fatal("parseErrorItemsArray non-object/empty should return nil")
	}
	manyKeys := make(map[string]string, maxErrorItems+2)
	for i := range maxErrorItems + 2 {
		manyKeys["f"+strconv.Itoa(i)] = "bad"
	}
	manyKeysJSON, _ := json.Marshal(manyKeys)
	if got := parseErrorItemsMap(manyKeysJSON); len(got) != maxErrorItems {
		t.Fatalf("parseErrorItemsMap outer cap = %d, want %d", len(got), maxErrorItems)
	}
	manyEntries := make([]string, maxErrorItems+2)
	for i := range manyEntries {
		manyEntries[i] = "e" + strconv.Itoa(i)
	}
	manyEntriesJSON, _ := json.Marshal(map[string][]string{"field": manyEntries})
	if got := parseErrorItemsMap(manyEntriesJSON); len(got) != maxErrorItems {
		t.Fatalf("parseErrorItemsMap inner cap = %d, want %d", len(got), maxErrorItems)
	}

	// 5. request.go: do/doAttempt edge paths (maxAttempts<1, non-retryable 404, non-retryable authError,
	// exhausted transport error, waitRetry cancel, invalid HTTP method).
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/status":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"info":"ok","status":{"server_status":"running"}}`))
		case "/notfound":
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error":"not_found","message":"missing"}`))
		case "/unavailable":
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"error":"down","message":"try later"}`))
		}
	}))
	defer srv.Close()

	cZeroRetry, err := NewClient(WithBaseURL(srv.URL))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	cZeroRetry.retry.MaxAttempts = 0
	if _, _, err := cZeroRetry.Server.Status(context.Background()); err != nil {
		t.Fatalf("MaxAttempts=0 Status: %v", err)
	}
	cRetry, _ := NewClient(
		WithBaseURL(srv.URL),
		WithRetry(RetryPolicy{MaxAttempts: 3, MinDelay: time.Millisecond, MaxDelay: 5 * time.Millisecond}),
	)
	if _, err := cRetry.do(context.Background(), requestOptions{method: http.MethodGet, pathSegments: []string{"notfound"}, auth: authNone}, nil); !errors.Is(err, ErrNotFound) {
		t.Fatalf("non-retryable 404 = %v, want ErrNotFound", err)
	}
	// Missing auth inside doAttempt returns non-retryable authError.
	if _, _, err := cRetry.Inbox.Status(context.Background()); !errors.Is(err, ErrMissingToken) {
		t.Fatalf("missing auth in do = %v, want ErrMissingToken", err)
	}
	// Invalid HTTP method triggers http.NewRequestWithContext error.
	if _, err := cRetry.do(context.Background(), requestOptions{method: "BAD METHOD", pathSegments: []string{"status"}, auth: authNone}, nil); err == nil {
		t.Fatal("invalid HTTP method succeeded, want error")
	}
	// Exhausted transport error on retryable GET returns callErr.
	cFailNet, _ := NewClient(
		WithBaseURL("https://example.orkesio.dev"),
		WithRetry(RetryPolicy{MaxAttempts: 2, MinDelay: time.Millisecond, MaxDelay: 2 * time.Millisecond}),
		WithHTTPClient(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
			return nil, errors.New("net boom")
		})}),
	)
	if _, _, err := cFailNet.Server.Status(context.Background()); err == nil || !strings.Contains(err.Error(), "net boom") {
		t.Fatalf("exhausted transport err = %v, want net boom", err)
	}
	// Retryable transport error whose wait exceeds caller deadline returns callErr immediately.
	cDeadlineNet, _ := NewClient(
		WithBaseURL("https://example.orkesio.dev"),
		WithRetry(RetryPolicy{MaxAttempts: 3, MinDelay: time.Second, MaxDelay: time.Second}),
		WithHTTPClient(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
			return nil, io.ErrUnexpectedEOF
		})}),
	)
	cDeadlineNet.now = func() time.Time { return time.Now().Add(time.Hour) }
	dlCtx, dlCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer dlCancel()
	if _, _, err := cDeadlineNet.Server.Status(dlCtx); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("deadline transport err = %v, want ErrUnexpectedEOF", err)
	}
	// waitRetry canceled while waiting after 503.
	cLongWait, _ := NewClient(
		WithBaseURL(srv.URL),
		WithRetry(RetryPolicy{MaxAttempts: 3, MinDelay: 5 * time.Second, MaxDelay: 5 * time.Second}),
	)
	cancelCtx, cancelWait := context.WithCancel(context.Background())
	time.AfterFunc(15*time.Millisecond, cancelWait)
	if _, err := cLongWait.do(cancelCtx, requestOptions{method: http.MethodGet, pathSegments: []string{"unavailable"}, auth: authNone}, nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled waitRetry err = %v, want Canceled", err)
	}

	// 6. media.go: canceling caller ctx while body is stalled triggers stopCancel callback.
	mediaSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/octet-stream")
		_, _ = fmt.Fprint(w, "chunk")
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}))
	defer mediaSrv.Close()
	cMedia, _ := NewClient(WithBaseURL(mediaSrv.URL), WithTimeout(2*time.Second))
	mCtx, mCancel := context.WithCancel(context.Background())
	time.AfterFunc(15*time.Millisecond, mCancel)
	var mBuf bytes.Buffer
	if _, _, err := cMedia.DownloadMediaTo(mCtx, mediaSrv.URL, &mBuf, 1024); err == nil {
		t.Fatal("DownloadMediaTo with canceled ctx succeeded, want error")
	}
}

// TestEventsStreamEdgeBranches covers remaining defensive and lifecycle branches
// in Events.Stream and readSSEStream.
func TestEventsStreamEdgeBranches(t *testing.T) {
	t.Parallel()

	// 1. Already-canceled ctx exits at top of loop.
	cCanceled, _ := NewClient(WithBaseURL("https://example.orkesio.dev"), WithToken(NewSecret("t")), WithInboxID("i"))
	ctxCanceled, cancel := context.WithCancel(context.Background())
	cancel()
	for _, err := range cCanceled.Events.Stream(ctxCanceled, StreamOptions{}) {
		t.Fatalf("already-canceled Stream yielded %v", err)
	}

	// 3. Invalid URL control char triggers http.NewRequestWithContext error.
	cBadURL := &Client{
		baseURL:    &url.URL{Scheme: "http", Host: "bad\x7fhost"},
		token:      NewSecret("t"),
		inboxID:    "i",
		httpClient: &http.Client{},
		timeout:    time.Second,
	}
	cBadURL.Events = &EventsService{client: cBadURL}
	var gotErr error
	for _, err := range cBadURL.Events.Stream(context.Background(), StreamOptions{}) {
		gotErr = err
	}
	if gotErr == nil {
		t.Fatal("invalid control char URL Stream succeeded, want error")
	}

	// 4. Do error when caller ctx is canceled mid-connect.
	blockSrv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	}))
	defer blockSrv.Close()
	cBlock, _ := NewClient(WithBaseURL(blockSrv.URL), WithToken(NewSecret("t")), WithInboxID("i"), WithTimeout(2*time.Second))
	ctxMid, cancelMid := context.WithCancel(context.Background())
	time.AfterFunc(15*time.Millisecond, cancelMid)
	for _, err := range cBlock.Events.Stream(ctxMid, StreamOptions{}) {
		t.Fatalf("mid-connect canceled Stream yielded %v", err)
	}

	// 5. Transport error after connectedOnce sets pendingReconnectFlag, and waitRetry cancel exits cleanly.
	var callNum atomic.Int32
	cReconnErr, _ := NewClient(
		WithBaseURL("https://example.orkesio.dev"),
		WithToken(NewSecret("t")),
		WithInboxID("i"),
		WithHTTPClient(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
			switch callNum.Add(1) {
			case 1:
				// Multi-line data: event covers dataBuf.WriteByte('\n') too.
				body := "id: m1\ndata: {\"id\":\"m1\",\ndata: \"type\":\"inbox.status\"}\n\n"
				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     http.Header{"Content-Type": {"text/event-stream"}},
					Body:       io.NopCloser(strings.NewReader(body)),
				}, nil
			default:
				return nil, errors.New("temporary net down")
			}
		})}),
	)
	ctxNet, cancelNet := context.WithCancel(context.Background())
	defer cancelNet()
	var sawMultiLine bool
	for ev, err := range cReconnErr.Events.Stream(ctxNet, StreamOptions{
		Reconnect:         true,
		MinReconnectDelay: 5 * time.Millisecond,
		MaxReconnectDelay: 5 * time.Second,
	}) {
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if ev.Event.ID == "m1" {
			sawMultiLine = true
			// Cancel during reconnect wait after the 2nd attempt fails.
			time.AfterFunc(30*time.Millisecond, cancelNet)
		}
	}
	if !sawMultiLine {
		t.Fatal("did not receive multi-line SSE event m1")
	}

	// 6. Retryable 429 with Retry-After <= MaxReconnectDelay, canceled during waitRetry.
	c429, _ := NewClient(
		WithBaseURL("https://example.orkesio.dev"),
		WithToken(NewSecret("t")),
		WithInboxID("i"),
		WithHTTPClient(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusTooManyRequests,
				Header:     http.Header{"Retry-After": {"1"}},
				Body:       io.NopCloser(strings.NewReader(`{"error":"rate_limited"}`)),
			}, nil
		})}),
	)
	ctx429, cancel429 := context.WithCancel(context.Background())
	time.AfterFunc(15*time.Millisecond, cancel429)
	for _, err := range c429.Events.Stream(ctx429, StreamOptions{
		Reconnect:         true,
		MinReconnectDelay: time.Millisecond,
		MaxReconnectDelay: 2 * time.Second,
	}) {
		t.Fatalf("429 canceled during waitRetry yielded %v", err)
	}

	// 7. Non-EOF body read error with Reconnect=false yields readErr.
	cReadErr, _ := NewClient(
		WithBaseURL("https://example.orkesio.dev"),
		WithToken(NewSecret("t")),
		WithInboxID("i"),
		WithHTTPClient(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": {"text/event-stream"}},
				Body:       io.NopCloser(iotest.ErrReader(errors.New("stream read boom"))),
			}, nil
		})}),
	)
	gotErr = nil
	for _, err := range cReadErr.Events.Stream(context.Background(), StreamOptions{}) {
		gotErr = err
	}
	if gotErr == nil || !strings.Contains(gotErr.Error(), "stream read boom") {
		t.Fatalf("readErr = %v, want stream read boom", gotErr)
	}

	// 8. Clean close with Reconnect=true canceled during reconnect waitRetry.
	cEOFWait, _ := NewClient(
		WithBaseURL("https://example.orkesio.dev"),
		WithToken(NewSecret("t")),
		WithInboxID("i"),
		WithHTTPClient(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": {"text/event-stream"}},
				Body:       io.NopCloser(strings.NewReader("")),
			}, nil
		})}),
	)
	ctxEOF, cancelEOF := context.WithCancel(context.Background())
	time.AfterFunc(15*time.Millisecond, cancelEOF)
	for _, err := range cEOFWait.Events.Stream(ctxEOF, StreamOptions{
		Reconnect:         true,
		MinReconnectDelay: 5 * time.Second,
		MaxReconnectDelay: 5 * time.Second,
	}) {
		t.Fatalf("EOF reconnect canceled during waitRetry yielded %v", err)
	}
}
