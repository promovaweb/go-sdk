package brevo_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	brevo "github.com/promovaweb/go-sdk/connectors/brevo"
)

// TestSendTransactionalEmailIdempotencyAndRetry proves that POST /smtp/email:
//   - NEVER retries without IdempotencyKey (even on HTTP 503);
//   - rejects invalid IdempotencyKey values before sending any request;
//   - when IdempotencyKey is set, injects headers["idempotencyKey"] in JSON
//     (not in HTTP headers), does not mutate caller headers, and retries
//     transient 503/429 failures with the exact same key;
//   - returns only what the server returns for messageVersions batches.
func TestSendTransactionalEmailIdempotencyAndRetry(t *testing.T) {
	t.Parallel()

	// 1. Without IdempotencyKey: never retries on 503.
	var noKeyAttempts atomic.Int32
	srvNoKey := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		noKeyAttempts.Add(1)
		if r.Header.Get("Idempotency-Key") != "" {
			t.Errorf("unexpected HTTP Idempotency-Key header: %q", r.Header.Get("Idempotency-Key"))
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte(`{"code":"unavailable","message":"try later"}`))
	}))
	defer srvNoKey.Close()

	cNoKey, err := brevo.NewClient(
		brevo.WithBaseURL(srvNoKey.URL+"/v3"),
		brevo.WithAPIKey(brevo.NewSecret("xkeysib-test-no-retry")),
		brevo.WithRetry(brevo.RetryPolicy{MaxAttempts: 3, MinDelay: 0, MaxDelay: 0}),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	_, _, err = cNoKey.TransactionalEmails.Send(t.Context(), brevo.SendEmailParams{
		Subject:     "Order confirmation #1042",
		HTMLContent: "<p>Your order is confirmed.</p>",
		Sender:      &brevo.EmailSender{Name: "Store", Email: "orders@example.test"},
		To:          []brevo.EmailRecipient{{Name: "Ada", Email: "ada@example.test"}},
	})
	if !errors.Is(err, brevo.ErrServer) {
		t.Fatalf("expected ErrServer, got %v", err)
	}
	if got := noKeyAttempts.Load(); got != 1 {
		t.Fatalf("attempts without IdempotencyKey = %d, want 1", got)
	}

	// 2. Invalid IdempotencyKey is rejected before sending.
	for _, bad := range []string{"   ", "bad\r\nkey", strings.Repeat("a", 129)} {
		if _, _, sendErr := cNoKey.TransactionalEmails.Send(t.Context(), brevo.SendEmailParams{
			IdempotencyKey: bad,
		}); sendErr == nil {
			t.Fatalf("expected error for bad IdempotencyKey %q", bad)
		}
	}

	// 3. With IdempotencyKey: retries 503 with the same headers.idempotencyKey in JSON.
	var withKeyAttempts atomic.Int32
	var seenKeys []string
	srvKey := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := withKeyAttempts.Add(1)
		if r.Header.Get("Idempotency-Key") != "" {
			t.Errorf("idempotencyKey must go in JSON headers, not HTTP header")
		}
		var payload struct {
			Headers map[string]any `json:"headers"`
		}
		_ = json.NewDecoder(r.Body).Decode(&payload)
		k, _ := payload.Headers["idempotencyKey"].(string)
		seenKeys = append(seenKeys, k)

		w.Header().Set("Content-Type", "application/json")
		if n == 1 {
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"code":"unavailable","message":"retry me"}`))
			return
		}
		w.WriteHeader(http.StatusAccepted)
		_, _ = w.Write([]byte(`{"messageIds":["<m1@brevo.example>","<m2@brevo.example>"]}`))
	}))
	defer srvKey.Close()

	cKey, err := brevo.NewClient(
		brevo.WithBaseURL(srvKey.URL+"/v3"),
		brevo.WithAPIKey(brevo.NewSecret("xkeysib-test-with-retry")),
		brevo.WithRetry(brevo.RetryPolicy{MaxAttempts: 3, MinDelay: 0, MaxDelay: 0}),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	callerHeaders := map[string]any{"X-Mailin-custom": "order-1042"}
	res, resp, err := cKey.TransactionalEmails.Send(t.Context(), brevo.SendEmailParams{
		IdempotencyKey: "550e8400-e29b-41d4-a716-446655440000",
		Headers:        callerHeaders,
		Subject:        "Welcome",
		Sender:         &brevo.EmailSender{Name: "Store", Email: "orders@example.test"},
		MessageVersions: []brevo.SendEmailParamsMessageVersionItem{
			{To: []brevo.EmailRecipient{{Email: "a@example.test"}}},
			{To: []brevo.EmailRecipient{{Email: "b@example.test"}}},
		},
	})
	if err != nil {
		t.Fatalf("Send with IdempotencyKey: %v", err)
	}
	if resp.StatusCode != http.StatusAccepted {
		t.Fatalf("status = %d, want 202", resp.StatusCode)
	}
	if len(res.MessageIDs) != 2 || res.MessageIDs[0] != "<m1@brevo.example>" {
		t.Fatalf("unexpected MessageIDs: %+v", res.MessageIDs)
	}
	if withKeyAttempts.Load() != 2 {
		t.Fatalf("attempts = %d, want 2", withKeyAttempts.Load())
	}
	if len(seenKeys) != 2 || seenKeys[0] != "550e8400-e29b-41d4-a716-446655440000" || seenKeys[1] != seenKeys[0] {
		t.Fatalf("seen idempotency keys = %+v", seenKeys)
	}
	if _, mutated := callerHeaders["idempotencyKey"]; mutated {
		t.Fatal("Send mutated caller's Headers map")
	}
}

// TestProcessesWaitSynctest verifies Processes.Wait deterministically using
// testing/synctest across completed, failed, cancelled, error, and context
// cancellation scenarios.
func TestProcessesWaitSynctest(t *testing.T) {
	t.Parallel()

	t.Run("completed", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			var calls atomic.Int32
			transport := roundTripFuncTest(func(r *http.Request) (*http.Response, error) {
				n := calls.Add(1)
				status := "queued"
				if n == 2 {
					status = "processing"
				} else if n >= 3 {
					status = "completed"
				}
				body := fmt.Sprintf(`{"id":217,"name":"IMPORTUSER","status":%q,"export_url":"https://export.example.test/out.csv"}`, status)
				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     http.Header{"Content-Type": []string{"application/json"}},
					Body:       io.NopCloser(strings.NewReader(body)),
				}, nil
			})
			c, err := brevo.NewClient(
				brevo.WithHTTPClient(&http.Client{Transport: transport}),
				brevo.WithAPIKey(brevo.NewSecret("xkeysib-proc-test")),
				brevo.WithRetry(brevo.NoRetry()),
			)
			if err != nil {
				t.Fatalf("NewClient: %v", err)
			}
			proc, err := c.Processes.Wait(t.Context(), 217, nil, brevo.WithPollInterval(5*time.Second))
			if err != nil {
				t.Fatalf("Processes.Wait: %v", err)
			}
			if proc.Status != "completed" || proc.ID != 217 {
				t.Fatalf("unexpected process: %+v", proc)
			}
			if calls.Load() != 3 {
				t.Fatalf("poll calls = %d, want 3", calls.Load())
			}
		})
	})

	t.Run("failed_and_cancelled", func(t *testing.T) {
		for _, term := range []string{"failed", "cancelled"} {
			synctest.Test(t, func(t *testing.T) {
				transport := roundTripFuncTest(func(_ *http.Request) (*http.Response, error) {
					body := fmt.Sprintf(`{"id":99,"name":"LIST_EXPORT","status":%q}`, term)
					return &http.Response{
						StatusCode: http.StatusOK,
						Header:     http.Header{"Content-Type": []string{"application/json"}},
						Body:       io.NopCloser(strings.NewReader(body)),
					}, nil
				})
				c, _ := brevo.NewClient(
					brevo.WithHTTPClient(&http.Client{Transport: transport}),
					brevo.WithAPIKey(brevo.NewSecret("xkeysib-proc-fail")),
					brevo.WithRetry(brevo.NoRetry()),
				)
				_, err := c.Processes.Wait(t.Context(), 99, brevo.WithPollInterval(0))
				if !errors.Is(err, brevo.ErrProcessFailed) {
					t.Fatalf("status=%s: err = %v, want ErrProcessFailed", term, err)
				}
			})
		}
	})

	t.Run("context_canceled_and_http_error", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			var calls atomic.Int32
			transport := roundTripFuncTest(func(_ *http.Request) (*http.Response, error) {
				if calls.Add(1) == 1 {
					cancel()
				}
				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     http.Header{"Content-Type": []string{"application/json"}},
					Body:       io.NopCloser(strings.NewReader(`{"id":10,"name":"IMPORTUSER","status":"queued"}`)),
				}, nil
			})
			c, _ := brevo.NewClient(
				brevo.WithHTTPClient(&http.Client{Transport: transport}),
				brevo.WithAPIKey(brevo.NewSecret("xkeysib-proc-cancel")),
				brevo.WithRetry(brevo.NoRetry()),
			)
			if _, err := c.Processes.Wait(ctx, 10, brevo.WithPollInterval(10*time.Second)); !errors.Is(err, context.Canceled) {
				t.Fatalf("expected context.Canceled, got %v", err)
			}
			// Invalid processID returns error immediately.
			if _, err := c.Processes.Wait(t.Context(), 0); err == nil {
				t.Fatal("expected error for processID 0")
			}
		})
	})
}

// TestOffsetPaginationIterators verifies Processes.All and Contacts.All offset
// pagination iterators (multi-page, early stop, and error propagation).
func TestOffsetPaginationIterators(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		off := r.URL.Query().Get("offset")
		switch r.URL.Path {
		case "/v3/processes":
			switch off {
			case "0":
				_, _ = w.Write([]byte(`{"count":3,"processes":[{"id":1,"name":"IMPORTUSER","status":"completed"},{"id":2,"name":"LIST_EXPORT","status":"completed"}]}`))
			case "2":
				_, _ = w.Write([]byte(`{"count":3,"processes":[{"id":3,"name":"CONTACT_EXPORT","status":"completed"}]}`))
			default:
				_, _ = w.Write([]byte(`{"count":3,"processes":[]}`))
			}
		case "/v3/contacts":
			switch off {
			case "0":
				_, _ = w.Write([]byte(`{"count":2,"contacts":[{"id":10,"email":"a@example.test"},{"id":11,"email":"b@example.test"}]}`))
			default:
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"code":"internal","message":"boom"}`))
			}
		}
	}))
	defer srv.Close()

	c, _ := brevo.NewClient(
		brevo.WithBaseURL(srv.URL+"/v3"),
		brevo.WithAPIKey(brevo.NewSecret("xkeysib-iter-test")),
		brevo.WithRetry(brevo.NoRetry()),
	)

	var procIDs []int64
	for p, err := range c.Processes.All(t.Context(), 2) {
		if err != nil {
			t.Fatalf("Processes.All: %v", err)
		}
		procIDs = append(procIDs, p.ID)
	}
	if len(procIDs) != 3 {
		t.Fatalf("got %d processes, want 3", len(procIDs))
	}

	// Default limit (0 -> 50) + early break.
	for _, err := range c.Processes.All(t.Context(), 0) {
		if err != nil {
			t.Fatalf("Processes.All(0): %v", err)
		}
		break
	}

	// Contacts.All with options and error propagation.
	lim := int64(2)
	off := int64(0)
	var emails []string
	for ct, err := range c.Contacts.All(t.Context(), &brevo.ContactsListOptions{Limit: &lim, Offset: &off}) {
		if err != nil {
			t.Fatalf("Contacts.All: %v", err)
		}
		emails = append(emails, ct.Email)
	}
	if len(emails) != 2 {
		t.Fatalf("got %d contacts, want 2", len(emails))
	}

	// Error propagation on offset 5.
	badOff := int64(5)
	gotErr := false
	for _, err := range c.Contacts.All(t.Context(), &brevo.ContactsListOptions{Offset: &badOff}) {
		if err != nil {
			gotErr = true
		}
	}
	if !gotErr {
		t.Fatal("expected error from Contacts.All")
	}

	// Processes.All error path.
	srvErr := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srvErr.Close()
	cErr, _ := brevo.NewClient(brevo.WithBaseURL(srvErr.URL+"/v3"), brevo.WithRetry(brevo.NoRetry()))
	gotProcErr := false
	for _, err := range cErr.Processes.All(t.Context(), 10) {
		if err != nil {
			gotProcErr = true
		}
	}
	if !gotProcErr {
		t.Fatal("expected error from Processes.All")
	}

	// Empty page stops cleanly.
	srvEmpty := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"count":0,"processes":[]}`))
	}))
	defer srvEmpty.Close()
	cEmpty, _ := brevo.NewClient(brevo.WithBaseURL(srvEmpty.URL+"/v3"), brevo.WithRetry(brevo.NoRetry()))
	for _, iterErr := range cEmpty.Processes.All(t.Context(), 10) {
		if iterErr != nil {
			t.Fatalf("unexpected error: %v", iterErr)
		}
		t.Fatal("expected zero items")
	}

	// Short page (fewer items than limit with count=0) stops cleanly.
	srvShort := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"count":0,"processes":[{"id":1,"name":"IMPORTUSER","status":"completed"}]}`))
	}))
	defer srvShort.Close()
	cShort, _ := brevo.NewClient(brevo.WithBaseURL(srvShort.URL+"/v3"), brevo.WithRetry(brevo.NoRetry()))
	shortCount := 0
	for _, iterErr := range cShort.Processes.All(t.Context(), 10) {
		if iterErr != nil {
			t.Fatalf("unexpected error: %v", iterErr)
		}
		shortCount++
	}
	if shortCount != 1 {
		t.Fatalf("shortCount = %d, want 1", shortCount)
	}
}

// TestPIIRedactionAndWireSecretEncoding proves that:
//   - personal data (email, phone, name, subject, HTML content) echoed by the
//     server in an API error is scrubbed to [REDACTED];
//   - Secret fields in request bodies arrive at the server with their real
//     value on the wire while direct json.Marshal emits [REDACTED].
func TestPIIRedactionAndWireSecretEncoding(t *testing.T) {
	t.Parallel()

	const (
		piiEmail   = "maria.silva+vip@example.test"
		piiName    = "Maria Silva Oliveira"
		piiSubject = "Fatura sigilosa 998877"
		piiContent = "<p>Conteudo privado da mensagem</p>"
		feedPass   = "feed-super-secret-pass-99"
		feedToken  = "feed-bearer-secret-tok-88"
	)

	var receivedBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		receivedBody = string(b)
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/v3/feeds" {
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"id":"feed-1"}`))
			return
		}
		w.WriteHeader(http.StatusBadRequest)
		_, _ = fmt.Fprintf(w, `{"code":"invalid_parameter","message":"rejected email=%s name=%s subject=%s content=%s"}`,
			piiEmail, piiName, piiSubject, piiContent)
	}))
	defer srv.Close()

	c, _ := brevo.NewClient(
		brevo.WithBaseURL(srv.URL+"/v3"),
		brevo.WithAPIKey(brevo.NewSecret("xkeysib-pii-test")),
		brevo.WithRetry(brevo.NoRetry()),
	)

	// 1. PII echoed in error is redacted.
	_, _, err := c.TransactionalEmails.Send(t.Context(), brevo.SendEmailParams{
		Subject:     piiSubject,
		HTMLContent: piiContent,
		Sender:      &brevo.EmailSender{Name: piiName, Email: piiEmail},
		To:          []brevo.EmailRecipient{{Name: piiName, Email: piiEmail}},
	})
	if err == nil {
		t.Fatal("expected error")
	}
	var apiErr *brevo.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %T", err)
	}
	dump := apiErr.Error() + " " + string(apiErr.Body)
	for _, forbidden := range []string{piiEmail, piiName, piiSubject, piiContent} {
		if strings.Contains(dump, forbidden) {
			t.Fatalf("PII %q leaked in error: %s", forbidden, dump)
		}
	}

	// 2. Secret fields in request body marshal as [REDACTED] locally, but
	// arrive revealed on the wire to Brevo.
	feedReq := brevo.CreateFeedParams{
		Name:     "Catalog",
		URL:      "https://feeds.example.test/data.json",
		AuthType: "basic",
		Username: "feeduser",
		Password: brevo.NewSecret(feedPass),
		Token:    brevo.NewSecret(feedToken),
	}
	localJSON, err := json.Marshal(feedReq)
	if err != nil {
		t.Fatalf("local json.Marshal: %v", err)
	}
	if strings.Contains(string(localJSON), feedPass) || strings.Contains(string(localJSON), feedToken) {
		t.Fatalf("local json.Marshal leaked secret: %s", string(localJSON))
	}

	if _, _, err := c.ExternalFeeds.Create(t.Context(), feedReq); err != nil {
		t.Fatalf("ExternalFeeds.Create: %v", err)
	}
	if !strings.Contains(receivedBody, feedPass) || !strings.Contains(receivedBody, feedToken) {
		t.Fatalf("wire body did not receive revealed secrets: %s", receivedBody)
	}
}

// TestMultipartUploadSecurityAndStreamingDownload proves:
//   - header injection via CR/LF in ContentType or Filename is rejected;
//   - accents and quotes in filenames are encoded safely;
//   - canceling context with a stalled Body reader returns immediately;
//   - streaming download enforces DownloadOptions.MaxBytes and returns ErrResponseTooLarge.
func TestMultipartUploadSecurityAndStreamingDownload(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/v3/inbound/attachments/tok-big" {
			w.Header().Set("Content-Type", "application/octet-stream")
			_, _ = w.Write([]byte(strings.Repeat("A", 100)))
			return
		}
		if r.URL.Path == "/v3/inbound/attachments/tok-err" {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"code":"document_not_found","message":"missing"}`))
			return
		}
		_, _ = io.Copy(io.Discard, r.Body)
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id":"file-1"}`))
	}))
	defer srv.Close()

	c, _ := brevo.NewClient(
		brevo.WithBaseURL(srv.URL+"/v3"),
		brevo.WithAPIKey(brevo.NewSecret("xkeysib-upload-test")),
		brevo.WithRetry(brevo.NoRetry()),
	)

	// Header injection attempts are rejected before sending.
	for _, bad := range []brevo.UploadFile{
		{Filename: "ok.csv", Body: nil},
		{Filename: "", Body: strings.NewReader("x")},
		{Filename: "bad\r\nname.csv", Body: strings.NewReader("x")},
		{Filename: "ok.csv", ContentType: "text/csv\r\nX-Injected: 1", Body: strings.NewReader("x")},
		{Filename: "ok.csv", ContentType: "not a valid media type///", Body: strings.NewReader("x")},
	} {
		if _, _, err := c.Files.Upload(t.Context(), bad, "", 0, ""); err == nil {
			t.Fatalf("expected validation error for %+v", bad)
		}
	}

	// Accents, quotes, and default ContentType succeed.
	if _, _, err := c.Files.Upload(t.Context(), brevo.UploadFile{
		Filename: `relatório "2027".csv`,
		Body:     strings.NewReader("a,b\n1,2\n"),
	}, "comp-1", 5, "deal-1"); err != nil {
		t.Fatalf("Files.Upload with accents/quotes: %v", err)
	}

	// Stalled reader + canceled context returns promptly without hanging.
	pr, _ := io.Pipe() // never written to -> Read blocks forever
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() {
		_, _, err := c.Files.Upload(ctx, brevo.UploadFile{
			Filename: "stalled.bin",
			Body:     pr,
		}, "", 0, "")
		done <- err
	}()
	cancel()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("expected error after cancel")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("multipart upload hung after context cancellation")
	}

	// Streaming download limit enforcement & error paths.
	var buf bytes.Buffer
	if _, err := c.InboundParsing.DownloadAttachment(t.Context(), "tok-big", &buf, &brevo.DownloadOptions{MaxBytes: 10}); !errors.Is(err, brevo.ErrResponseTooLarge) {
		t.Fatalf("expected ErrResponseTooLarge, got %v", err)
	}
	if _, err := c.InboundParsing.DownloadAttachment(t.Context(), "tok-err", &buf, nil); !errors.Is(err, brevo.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
	if _, err := c.InboundParsing.DownloadAttachment(t.Context(), "tok-big", nil, nil); err == nil {
		t.Fatal("expected error for nil download writer")
	}
}

// TestValuesDecimalNullableAndContactIdentifiers covers Decimal, Nullable[T],
// ContactIdentifier constructors, X-RateLimit-* headers, and HTTP 402/422
// sentinel matching.
func TestValuesDecimalNullableAndContactIdentifiers(t *testing.T) {
	t.Parallel()

	// Decimal valid & invalid cases.
	d, err := brevo.ParseDecimal("199.95")
	if err != nil || d.String() != "199.95" || d.IsZero() {
		t.Fatalf("ParseDecimal(199.95) = (%q, %v)", d, err)
	}
	for _, valid := range []string{"0", "-12.50", "1e5", "2.5E-3"} {
		if _, parseErr := brevo.ParseDecimal(valid); parseErr != nil {
			t.Fatalf("ParseDecimal(%q) unexpected error: %v", valid, parseErr)
		}
	}
	for _, invalid := range []string{"", "-", "01", "1.", "1e", "1e+", "abc"} {
		if _, parseErr := brevo.ParseDecimal(invalid); parseErr == nil {
			t.Fatalf("ParseDecimal(%q) expected error", invalid)
		}
	}
	var dec brevo.Decimal
	if !dec.IsZero() {
		t.Fatal("zero Decimal should report IsZero")
	}
	b, err := json.Marshal(dec)
	if err != nil || string(b) != "null" {
		t.Fatalf("Marshal(zero Decimal) = (%s, %v)", string(b), err)
	}
	if _, mErr := json.Marshal(brevo.Decimal("not-num")); mErr == nil {
		t.Fatal("expected error marshaling invalid Decimal")
	}
	if err = json.Unmarshal([]byte(`null`), &dec); err != nil {
		t.Fatalf("Unmarshal(null): %v", err)
	}
	if err = json.Unmarshal([]byte(`""`), &dec); err != nil || !dec.IsZero() {
		t.Fatalf("Unmarshal empty string: (%q, %v)", dec, err)
	}
	if err = json.Unmarshal([]byte(`"42.50"`), &dec); err != nil || dec != "42.50" {
		t.Fatalf("Unmarshal quoted decimal: (%q, %v)", dec, err)
	}
	if err = json.Unmarshal([]byte(`99.99`), &dec); err != nil || dec != "99.99" {
		t.Fatalf("Unmarshal numeric decimal: (%q, %v)", dec, err)
	}
	if err = json.Unmarshal([]byte(`"bad"`), &dec); err == nil {
		t.Fatal("expected error for bad quoted decimal")
	}
	if err = json.Unmarshal([]byte(`true`), &dec); err == nil {
		t.Fatal("expected error for boolean decimal")
	}

	// Nullable[T] three states: unset, null, value.
	type patchReq struct {
		Name brevo.Nullable[string] `json:"name,omitzero"`
	}
	unsetBytes, _ := json.Marshal(patchReq{})
	if string(unsetBytes) != "{}" {
		t.Fatalf("unset Nullable marshaled as %s", string(unsetBytes))
	}
	nullBytes, _ := json.Marshal(patchReq{Name: brevo.Null[string]()})
	if string(nullBytes) != `{"name":null}` {
		t.Fatalf("null Nullable marshaled as %s", string(nullBytes))
	}
	valBytes, _ := json.Marshal(patchReq{Name: brevo.Some("Ada")})
	if string(valBytes) != `{"name":"Ada"}` {
		t.Fatalf("value Nullable marshaled as %s", string(valBytes))
	}
	var decoded patchReq
	if err = json.Unmarshal([]byte(`{"name":null}`), &decoded); err != nil || !decoded.Name.IsSet() || !decoded.Name.IsNull() {
		t.Fatalf("decoded null Nullable: %+v, err=%v", decoded, err)
	}
	if err = json.Unmarshal([]byte(`{"name":"Grace"}`), &decoded); err != nil {
		t.Fatalf("decoded value Nullable: %v", err)
	}
	if v, ok := decoded.Name.Get(); !ok || v != "Grace" {
		t.Fatalf("Get() = (%q, %v)", v, ok)
	}
	if err = json.Unmarshal([]byte(`{"name":123}`), &decoded); err == nil {
		t.Fatal("expected error decoding int into Nullable[string]")
	}

	// ContactIdentifier constructors.
	if brevo.ContactID(0).Value != "" || brevo.ContactID(42).Value != "42" {
		t.Fatal("ContactID mismatch")
	}
	if brevo.ContactExternalID("ext-1").Type != brevo.ContactIdentifierExtID ||
		brevo.ContactPhone("+5511999999999").Type != brevo.ContactIdentifierPhone ||
		brevo.ContactWhatsApp("+5511999999999").Type != brevo.ContactIdentifierWhatsApp ||
		brevo.ContactLandline("+551133334444").Type != brevo.ContactIdentifierLandline {
		t.Fatal("ContactIdentifier type mismatch")
	}

	// X-RateLimit-* headers and 402/422 sentinels.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-RateLimit-Limit", "100")
		w.Header().Set("X-RateLimit-Remaining", "95")
		w.Header().Set("X-RateLimit-Reset", "30")
		if r.URL.Path == "/v3/account" {
			w.WriteHeader(http.StatusPaymentRequired)
			_, _ = w.Write([]byte(`{"code":"not_enough_credits","message":"no credits"}`))
			return
		}
		w.WriteHeader(http.StatusUnprocessableEntity)
		_, _ = w.Write([]byte(`{"code":"invalid_parameter","message":"unprocessable"}`))
	}))
	defer srv.Close()

	c, _ := brevo.NewClient(
		brevo.WithBaseURL(srv.URL+"/v3"),
		brevo.WithAPIKey(brevo.NewSecret("xkeysib-rl-test")),
		brevo.WithRetry(brevo.NoRetry()),
	)
	_, resp, err := c.Account.Get(t.Context())
	if !errors.Is(err, brevo.ErrPaymentRequired) {
		t.Fatalf("expected ErrPaymentRequired, got %v", err)
	}
	if !resp.RateLimit.Present || resp.RateLimit.Limit != 100 || resp.RateLimit.Remaining != 95 || resp.RateLimit.Reset != 30*time.Second {
		t.Fatalf("X-RateLimit-* not parsed: %+v", resp.RateLimit)
	}
	_, _, err = c.Senders.List(t.Context(), nil)
	if !errors.Is(err, brevo.ErrUnprocessableEntity) {
		t.Fatalf("expected ErrUnprocessableEntity, got %v", err)
	}

	// Option validation for WithAPIKey, WithPartnerKey, WithHeader blocking api-key/partner-key.
	if _, err := brevo.NewClient(brevo.WithAPIKey(brevo.NewSecret(""))); err == nil {
		t.Fatal("expected error for empty WithAPIKey")
	}
	if _, err := brevo.NewClient(brevo.WithPartnerKey(brevo.NewSecret(""))); err == nil {
		t.Fatal("expected error for empty WithPartnerKey")
	}
	for _, blocked := range []string{"api-key", "partner-key"} {
		if _, err := brevo.NewClient(brevo.WithHeader(blocked, "val")); err == nil {
			t.Fatalf("expected WithHeader(%q) to fail", blocked)
		}
	}
}

// roundTripFuncTest adapts a function to http.RoundTripper for tests.
type roundTripFuncTest func(*http.Request) (*http.Response, error)

// RoundTrip invokes f(req).
func (f roundTripFuncTest) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

// TestOpenMapAndPIIRedactionAcrossOperations verifies that when the server
// echoes request bodies in error responses, personal data (fictitious name,
// phone, CPF, ExtID) inside open maps (Attributes, Params, ContactProperties,
// EventProperties, JSONBody) and dedicated fields is redacted in raw, JSON,
// URL, and Base64 forms across contact, batch, import, email with
// messageVersions, event, SMS, and WhatsApp operations while keeping the rest
// of the error message readable.
func TestOpenMapAndPIIRedactionAcrossOperations(t *testing.T) {
	t.Parallel()

	const (
		fakeName  = "Joao Carlos Pereira"
		fakePhone = "+5511987654321"
		fakeCPF   = "12345678901"
		fakeExtID = "ext-user-7788"
		fakeEmail = "joao.pereira@example.test"
	)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		// Echo raw body, URL-escaped, and Base64 forms alongside a readable message.
		echo := fmt.Sprintf("validation failed: raw=%s url=%s b64=%s",
			string(body),
			url.QueryEscape(fakePhone),
			base64.StdEncoding.EncodeToString([]byte(fakeCPF)),
		)
		respPayload, _ := json.Marshal(map[string]string{
			"code":    "invalid_parameter",
			"message": echo,
		})
		_, _ = w.Write(respPayload)
	}))
	defer srv.Close()

	c, err := brevo.NewClient(
		brevo.WithBaseURL(srv.URL+"/v3"),
		brevo.WithAPIKey(brevo.NewSecret("xkeysib-openmap-pii-test")),
		brevo.WithRetry(brevo.NoRetry()),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	ctx := t.Context()

	assertClean := func(label string, gotErr error, forbidden ...string) {
		t.Helper()
		if gotErr == nil {
			t.Fatalf("%s: expected error, got nil", label)
		}
		var apiErr *brevo.APIError
		if !errors.As(gotErr, &apiErr) {
			t.Fatalf("%s: expected *APIError, got %T", label, gotErr)
		}
		if !strings.Contains(apiErr.Message, "validation failed:") || apiErr.Code != "invalid_parameter" {
			t.Fatalf("%s: error message became unreadable: code=%q msg=%q", label, apiErr.Code, apiErr.Message)
		}
		dump := apiErr.Error() + " " + apiErr.Message + " " + string(apiErr.Body)
		for _, secret := range forbidden {
			for _, form := range []string{
				secret,
				url.QueryEscape(secret),
				base64.StdEncoding.EncodeToString([]byte(secret)),
			} {
				if strings.Contains(dump, form) {
					t.Fatalf("%s: leaked %q (form %q) in error: %s", label, secret, form, dump)
				}
			}
		}
	}

	// 1. Contact create with Attributes (nested JSON + numeric CPF) and ExtID.
	_, _, err = c.Contacts.Create(ctx, brevo.CreateContactParams{
		Email: fakeEmail,
		ExtID: fakeExtID,
		Attributes: map[string]json.RawMessage{
			"NOME":     json.RawMessage(fmt.Sprintf("%q", fakeName)),
			"TELEFONE": json.RawMessage(fmt.Sprintf("%q", fakePhone)),
			"CPF":      json.RawMessage(`12345678901`),
			"DETALHES": json.RawMessage(fmt.Sprintf(`{"documento":%q}`, fakeCPF)),
		},
	})
	assertClean("Contacts.Create", err, fakeName, fakePhone, fakeCPF, fakeExtID, fakeEmail)

	// 2. Contact batch update with Attributes.
	_, err = c.Contacts.UpdateBatch(ctx, brevo.BatchUpdateContactsParams{
		Contacts: []brevo.BatchUpdateContactsParamsContactItem{
			{
				Email: fakeEmail,
				ExtID: fakeExtID,
				Attributes: map[string]any{
					"NOME":     fakeName,
					"TELEFONE": fakePhone,
					"CPF":      fakeCPF,
				},
			},
		},
	})
	assertClean("Contacts.UpdateBatch", err, fakeName, fakePhone, fakeCPF, fakeExtID, fakeEmail)

	// 3. Contact import with JSONBody.
	_, _, err = c.Contacts.Import(ctx, brevo.ImportContactsParams{
		JSONBody: []brevo.ImportContactsParamsJSONBodyItem{
			{
				Email:      fakeEmail,
				Attributes: map[string]any{"NOME": fakeName, "SMS": fakePhone, "CPF": fakeCPF},
			},
		},
	})
	assertClean("Contacts.Import", err, fakeName, fakePhone, fakeCPF, fakeEmail)

	// 4. Transactional email with messageVersions and Params.
	_, _, err = c.TransactionalEmails.Send(ctx, brevo.SendEmailParams{
		Subject: "Aviso de cadastro",
		Sender:  &brevo.EmailSender{Name: "Equipe", Email: "noreply@example.test"},
		Params:  map[string]any{"cliente": fakeName, "cpf": fakeCPF},
		MessageVersions: []brevo.SendEmailParamsMessageVersionItem{
			{
				To:     []brevo.EmailRecipient{{Email: fakeEmail, Name: fakeName}},
				Params: map[string]any{"telefone": fakePhone, "documento": fakeCPF},
			},
		},
	})
	assertClean("TransactionalEmails.Send(messageVersions)", err, fakeName, fakePhone, fakeCPF, fakeEmail)

	// 5. Event tracking with ContactProperties and EventProperties.
	_, err = c.Events.Track(ctx, brevo.TrackEventParams{
		EventName:         "order_created",
		Identifiers:       brevo.TrackEventParamsIdentifiers{EmailID: fakeEmail, ExtID: fakeExtID},
		ContactProperties: map[string]json.RawMessage{"nome": json.RawMessage(fmt.Sprintf("%q", fakeName)), "telefone": json.RawMessage(fmt.Sprintf("%q", fakePhone))},
		EventProperties:   map[string]json.RawMessage{"cpf": json.RawMessage(fmt.Sprintf("%q", fakeCPF))},
	})
	assertClean("Events.Track", err, fakeName, fakePhone, fakeCPF, fakeExtID, fakeEmail)

	// 6. Transactional SMS with Params, Recipient, and Content.
	_, _, err = c.TransactionalSMS.Send(ctx, brevo.SendSMSParams{
		Sender:    "Loja",
		Recipient: fakePhone,
		Content:   json.RawMessage(fmt.Sprintf("%q", "Ola "+fakeName+" CPF "+fakeCPF)),
		Params:    map[string]any{"nome": fakeName, "cpf": fakeCPF},
	})
	assertClean("TransactionalSMS.Send", err, fakeName, fakePhone, fakeCPF)

	// 7. Transactional WhatsApp with ContactNumbers, Params, and Text.
	_, _, err = c.TransactionalWhatsApp.Send(ctx, brevo.SendWhatsAppParams{
		SenderNumber:   "+551130001000",
		ContactNumbers: []string{fakePhone},
		Text:           "Ola " + fakeName + " CPF " + fakeCPF,
		Params:         map[string]any{"nome": fakeName, "cpf": fakeCPF},
	})
	assertClean("TransactionalWhatsApp.Send", err, fakeName, fakePhone, fakeCPF)

	// 8. PreviewTemplate with open Params map.
	_, _, err = c.TransactionalEmails.PreviewTemplate(ctx, brevo.PreviewTemplateParams{
		Params: map[string]any{"nome": fakeName, "telefone": fakePhone, "cpf": fakeCPF},
	})
	assertClean("TransactionalEmails.PreviewTemplate", err, fakeName, fakePhone, fakeCPF)
}
