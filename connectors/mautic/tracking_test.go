package mautic

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// TestTrackerOptionsAndConstructor covers NewTracker options, defaults,
// HTTPS enforcement, and header/credential restrictions.
func TestTrackerOptionsAndConstructor(t *testing.T) {
	if _, err := NewTracker(); !errors.Is(err, ErrMissingBaseURL) {
		t.Fatalf("missing base URL: got %v, want ErrMissingBaseURL", err)
	}
	if _, err := NewTracker(WithTrackerBaseURL("http://mautic.example.com")); err == nil {
		t.Fatal("expected error for insecure http non-loopback base URL")
	}
	tr, err := NewTracker(
		nil,
		WithTrackerBaseURL("http://mautic.example.com/sub/api/"),
		WithTrackerAllowInsecureHTTP(),
		WithTrackerHTTPClient(&http.Client{}),
		WithTrackerTimeout(5*time.Second),
		WithTrackerUserAgent("custom-tracker/1.0"),
		WithTrackerOrigin("https://app.example.com"),
		WithTrackerHeader("X-App", "portal"),
		WithTrackerMaxResponseBytes(4096),
		WithTrackerLogger(slog.New(slog.NewTextHandler(io.Discard, nil))),
	)
	if err != nil {
		t.Fatalf("valid NewTracker failed: %v", err)
	}
	if tr.baseURL.String() != "http://mautic.example.com/sub" {
		t.Fatalf("normalized baseURL = %q, want http://mautic.example.com/sub", tr.baseURL.String())
	}

	// Default transport path (without WithTrackerHTTPClient).
	if _, err := NewTracker(WithTrackerBaseURL("https://mautic.example.com")); err != nil {
		t.Fatalf("default NewTracker failed: %v", err)
	}

	// Invalid option cases.
	badOpts := []TrackerOption{
		WithTrackerHTTPClient(nil),
		WithTrackerTimeout(0),
		WithTrackerUserAgent(" "),
		WithTrackerUserAgent("bad\r\nua"),
		WithTrackerOrigin(""),
		WithTrackerOrigin("ftp://example.com"),
		WithTrackerOrigin("https://example.com/path"),
		WithTrackerOrigin("://bad"),
		WithTrackerHeader("Bad Header", "v"),
		WithTrackerHeader("X-Test", "bad\nval"),
		WithTrackerHeader("Authorization", "Bearer tok"),
		WithTrackerHeader("Proxy-Authorization", "Basic abc"),
		WithTrackerHeader("Cookie", "a=b"),
		WithTrackerHeader("Host", "evil.test"),
		WithTrackerHeader("Content-Length", "10"),
		WithTrackerMaxResponseBytes(0),
		WithTrackerLogger(nil),
	}
	for i, opt := range badOpts {
		if _, err := NewTracker(WithTrackerBaseURL("https://mautic.example.com"), opt); err == nil {
			t.Fatalf("bad option #%d succeeded unexpectedly", i)
		}
	}
}

// TestTrackingSessionImportExportAndCookies verifies cookie import/export,
// Secret redaction, HTTP cookie filtering, Clone, Clear, and Set-Cookie expiry.
func TestTrackingSessionImportExportAndCookies(t *testing.T) {
	// Nil session safety.
	var nilSess *TrackingSession
	if nilSess.ExportCookies() != nil || nilSess.ExportHTTPCookies() != nil || nilSess.Clone() != nil || nilSess.cookieHeader() != "" || nilSess.secretsForRedaction() != nil {
		t.Fatal("nil session methods should return nil/empty")
	}
	nilSess.Clear()
	nilSess.applyResponseCookies(nil, time.Now())
	nilSess.updateFromIdentity(1, NewSecret("abc"))

	// Empty session.
	s := NewTrackingSession()
	if s.ExportHTTPCookies() != nil {
		t.Fatal("empty session should export nil HTTP cookies")
	}

	// ImportTrackingSession ignores invalid names/values and preserves valid ones.
	imported := ImportTrackingSession([]TrackingCookie{
		{Name: "", Value: NewSecret("x")},
		{Name: "bad name", Value: NewSecret("x")},
		{Name: CookieDeviceID, Value: NewSecret("dev_1234567890123456789")},
		{Name: CookieContactID, Value: NewSecret("42")},
		{Name: CookieRefererID, Value: NewSecret("ref_999999")},
		{Name: CookieBlockedTracking, Value: NewSecret("1")},
		{Name: CookieLegacySessionID, Value: NewSecret("legacy_sess_1")},
		{Name: CookieLegacySessionID, Value: NewSecret("legacy_sess_2")},
	})
	if imported.ContactID != 42 || imported.DeviceID.Reveal() != "dev_1234567890123456789" || imported.RefererID.Reveal() != "ref_999999" || !imported.Blocked {
		t.Fatalf("unexpected imported session: %+v", imported)
	}
	// Formatting must never expose raw cookie values.
	formatted := fmt.Sprintf("%+v", imported)
	if strings.Contains(formatted, "dev_1234567890123456789") || strings.Contains(formatted, "ref_999999") || strings.Contains(formatted, "legacy_sess_2") {
		t.Fatalf("session formatting leaked secret cookie: %s", formatted)
	}

	// ExportHTTPCookies sets expected attributes.
	httpCookies := imported.ExportHTTPCookies()
	if len(httpCookies) != 5 {
		t.Fatalf("ExportHTTPCookies len = %d, want 5", len(httpCookies))
	}
	var gotDevMaxAge, gotBlockedMaxAge int
	for _, hc := range httpCookies {
		if hc.Name == CookieDeviceID {
			gotDevMaxAge = hc.MaxAge
		}
		if hc.Name == CookieBlockedTracking {
			gotBlockedMaxAge = hc.MaxAge
		}
	}
	if gotDevMaxAge != 31536000 || gotBlockedMaxAge != 15 {
		t.Fatalf("unexpected MaxAge: dev=%d blocked=%d", gotDevMaxAge, gotBlockedMaxAge)
	}

	// Clone produces an independent copy.
	cloned := imported.Clone()
	cloned.ExtraCookies[0].Value = NewSecret("changed")
	if imported.ExtraCookies[0].Value.Reveal() != "legacy_sess_2" {
		t.Fatal("Clone shared ExtraCookies slice")
	}

	// ImportTrackingSessionFromHTTP imports ONLY known Mautic cookies and ignores app auth cookies.
	fromHTTP := ImportTrackingSessionFromHTTP([]*http.Cookie{
		nil,
		{Name: "app_session", Value: "super-secret-app-cookie"},
		{Name: CookieDeviceID, Value: "dev_from_http_000000001"},
		{Name: CookieContactID, Value: "77"},
		{Name: CookieRefererID, Value: "bad\nval"},
	})
	if fromHTTP.ContactID != 77 || fromHTTP.DeviceID.Reveal() != "dev_from_http_000000001" || len(fromHTTP.ExtraCookies) != 0 {
		t.Fatalf("ImportTrackingSessionFromHTTP leaked or missed cookies: %+v", fromHTTP)
	}

	// applyResponseCookies handles expiration and deletion across all cookie types.
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	imported.applyResponseCookies([]*http.Cookie{
		{Name: CookieDeviceID, Value: "", MaxAge: -1},
		{Name: CookieContactID, Value: "42", Expires: now.Add(-time.Minute)},
		{Name: CookieRefererID, Value: "", MaxAge: -1},
		{Name: CookieBlockedTracking, Value: "", MaxAge: -1},
		{Name: CookieLegacySessionID, Value: "", MaxAge: -1},
	}, now)
	if len(imported.ExportCookies()) != 0 {
		t.Fatalf("expected all cookies cleared, got %v", imported.ExportCookies())
	}

	// Clear resets everything.
	fromHTTP.Clear()
	if fromHTTP.ContactID != 0 || !fromHTTP.DeviceID.IsZero() {
		t.Fatalf("Clear did not reset session: %+v", fromHTTP)
	}
}

// TestTrackerNoAuthNoRetryNoRedirect verifies that Tracker never sends
// Authorization, never retries even on 503/GET, and blocks unexpected redirects.
func TestTrackerNoAuthNoRetryNoRedirect(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Header.Get("Authorization") != "" {
			t.Errorf("Tracker unexpectedly sent Authorization header")
		}
		switch r.URL.Path {
		case "/mtc/event":
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = io.WriteString(w, `{"errors":[{"code":503,"message":"unavailable"}]}`)
		case "/mtc":
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = io.WriteString(w, `{"errors":[{"code":503,"message":"unavailable"}]}`)
		case "/mtracking.gif":
			w.Header().Set("Location", "https://evil.example/steal")
			w.WriteHeader(http.StatusFound)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	tr, err := NewTracker(WithTrackerBaseURL(srv.URL))
	if err != nil {
		t.Fatal(err)
	}

	// POST /mtc/event on 503 must NOT retry.
	_, _, err = tr.TrackPageView(context.Background(), nil, PageViewEvent{PageURL: "https://site.example/a"})
	if !errors.Is(err, ErrServer) || calls.Load() != 1 {
		t.Fatalf("TrackPageView 503: err=%v calls=%d, want ErrServer and 1 call", err, calls.Load())
	}

	// GET /mtc on 503 must NOT retry either.
	calls.Store(0)
	_, _, err = tr.GetContact(context.Background(), nil, VisitorContext{})
	if !errors.Is(err, ErrServer) || calls.Load() != 1 {
		t.Fatalf("GetContact 503: err=%v calls=%d, want ErrServer and 1 call", err, calls.Load())
	}

	// Unexpected 302 on /mtracking.gif is blocked and never followed.
	calls.Store(0)
	_, err = tr.TrackPixel(context.Background(), nil, PageViewEvent{PageURL: "https://site.example/a"})
	if !errors.Is(err, ErrTrackingRedirectBlocked) || calls.Load() != 1 {
		t.Fatalf("TrackPixel 302: err=%v calls=%d, want ErrTrackingRedirectBlocked and 1 call", err, calls.Load())
	}
}

// TestTrackerAllPublicRoutes tests TrackPageView, Identify, TrackPixel (flat
// and encoded "d"), GetContact, TrackEmailOpen, ResolveRedirect, SubmitForm,
// and DynamicContent (200 and 204).
func TestTrackerAllPublicRoutes(t *testing.T) {
	var logBuf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logBuf, &slog.HandlerOptions{Level: slog.LevelDebug}))

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" {
			t.Errorf("Authorization sent to %s", r.URL.Path)
		}
		switch r.URL.Path {
		case "/mtc/event":
			if err := r.ParseForm(); err != nil {
				t.Errorf("ParseForm: %v", err)
			}
			if r.Header.Get("X-Requested-With") != "XMLHttpRequest" {
				t.Errorf("missing X-Requested-With on /mtc/event")
			}
			if r.PostFormValue("page_title") == "Pricing" {
				if r.Header.Get("X-Forwarded-For") != "203.0.113.10" {
					t.Errorf("X-Forwarded-For = %q, want 203.0.113.10", r.Header.Get("X-Forwarded-For"))
				}
				if r.Header.Get("User-Agent") != "VisitorBrowser/1.0" {
					t.Errorf("User-Agent = %q, want VisitorBrowser/1.0", r.Header.Get("User-Agent"))
				}
				if r.Header.Get("Origin") != "https://portal.example" {
					t.Errorf("Origin = %q, want https://portal.example", r.Header.Get("Origin"))
				}
				if r.Header.Get("Referer") != "https://portal.example/start" {
					t.Errorf("Referer = %q", r.Header.Get("Referer"))
				}
			}
			http.SetCookie(w, &http.Cookie{Name: CookieDeviceID, Value: "dev_server_000000000001", Path: "/"})
			http.SetCookie(w, &http.Cookie{Name: CookieContactID, Value: "88", Path: "/"})
			http.SetCookie(w, &http.Cookie{Name: CookieRefererID, Value: "ref_777777", Path: "/"})
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"success":1,"id":88,"sid":"dev_server_000000000001","device_id":"dev_server_000000000001","events":{}}`)
		case "/mtracking.gif":
			if d := r.URL.Query().Get("d"); d != "" {
				raw, err := base64.StdEncoding.DecodeString(d)
				if err != nil || !strings.HasPrefix(string(raw), "a:") || !strings.Contains(string(raw), "page_url") {
					t.Errorf("invalid encoded d payload: %q (err=%v)", string(raw), err)
				}
			}
			w.Header().Set("Content-Type", "image/gif")
			_, _ = w.Write([]byte("GIF89a"))
		case "/mtc":
			if r.Header.Get("DNT") == "1" {
				_, _ = io.WriteString(w, `[]`)
				return
			}
			if r.Header.Get("Sec-GPC") == "1" {
				_, _ = io.WriteString(w, `{"id":null,"sid":null,"device_id":null}`)
				return
			}
			_, _ = io.WriteString(w, `{"id":88,"sid":"dev_server_000000000001","device_id":"dev_server_000000000001"}`)
		case "/email/hash123.gif":
			w.Header().Set("Content-Type", "image/gif")
			_, _ = w.Write([]byte("GIF89a"))
		case "/r/abc123":
			if r.URL.Query().Get("ct") != "tok" || r.URL.Query().Get("utm_source") != "news" {
				t.Errorf("unexpected redirect query: %s", r.URL.RawQuery)
			}
			http.SetCookie(w, &http.Cookie{Name: CookieBlockedTracking, Value: "1", Path: "/", MaxAge: 15})
			w.Header().Set("Location", "https://dest.example/offer")
			w.WriteHeader(http.StatusFound)
		case "/r/not302":
			w.WriteHeader(http.StatusOK)
		case "/form/submit":
			if r.URL.Query().Get("ajax") != "1" {
				t.Errorf("expected ajax=1 on /form/submit")
			}
			_ = r.ParseForm()
			if r.PostFormValue("mauticform[formId]") != "5" || r.PostFormValue("mauticform[email]") != "ada@example.com" {
				t.Errorf("unexpected form body: %v", r.PostForm)
			}
			_, _ = io.WriteString(w, `{"success":1,"formName":"newsletter","successMessage":"OK","results":{"email":"ada@example.com"}}`)
		case "/dwc/hero":
			_, _ = io.WriteString(w, `{"content":"<b>Hi</b>","id":88,"sid":"dev_server_000000000001","device_id":"dev_server_000000000001"}`)
		case "/dwc/empty":
			w.WriteHeader(http.StatusNoContent)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	tr, err := NewTracker(
		WithTrackerBaseURL(srv.URL),
		WithTrackerOrigin("https://default.example"),
		WithTrackerHeader("X-Custom", "1"),
		WithTrackerLogger(logger),
	)
	if err != nil {
		t.Fatal(err)
	}

	sess := NewTrackingSession()
	counter := 0
	tzOffset := 180
	dnt := false

	// 1. TrackPageView with all typed fields.
	evRes, _, err := tr.TrackPageView(context.Background(), sess, PageViewEvent{
		PageURL:         "https://portal.example/pricing?utm_source=blog",
		PageTitle:       "Pricing",
		PageLanguage:    "pt-BR",
		PreferredLocale: "pt_BR",
		PageReferrer:    "google.com",
		Counter:         &counter,
		TimezoneOffset:  &tzOffset,
		Timezone:        "America/Sao_Paulo",
		Resolution:      "1920x1080",
		Platform:        "Linux",
		DoNotTrack:      &dnt,
		Tags:            []string{"lead", "-cold"},
		Clickthrough:    "ct-val",
		Fields:          map[string]string{"email": "ada@example.com"},
		Visitor: VisitorContext{
			IP:        "203.0.113.10",
			UserAgent: "VisitorBrowser/1.0",
			Origin:    "https://portal.example",
			Referer:   "https://portal.example/start",
		},
	})
	if err != nil || !evRes.Success || !evRes.Tracked || evRes.ContactID != 88 || sess.ContactID != 88 || sess.DeviceID.Reveal() != "dev_server_000000000001" {
		t.Fatalf("TrackPageView: res=%+v sess=%+v err=%v", evRes, sess, err)
	}

	// 2. Identify convenience method.
	idRes, _, err := tr.Identify(context.Background(), sess, IdentifyRequest{
		PageURL:   "https://portal.example/signup",
		Email:     "ada@example.com",
		FirstName: "Ada",
		LastName:  "Lovelace",
		Fields:    map[string]string{"company": "Analytical"},
	})
	if err != nil || !idRes.Success {
		t.Fatalf("Identify: res=%+v err=%v", idRes, err)
	}

	// 3. TrackPixel flat and encoded "d".
	if _, err = tr.TrackPixel(context.Background(), sess, PageViewEvent{
		PageURL: "https://portal.example/p1",
	}); err != nil {
		t.Fatalf("TrackPixel flat: %v", err)
	}
	if _, err = tr.TrackPixel(context.Background(), sess, PageViewEvent{
		PageURL:        "https://portal.example/p2",
		UseEncodedData: true,
	}); err != nil {
		t.Fatalf("TrackPixel encoded d: %v", err)
	}

	// 4. GetContact (normal, DNT -> [], Sec-GPC -> null).
	ct, _, err := tr.GetContact(context.Background(), sess, VisitorContext{})
	if err != nil || ct.ContactID != 88 || ct.DeviceID.Reveal() != "dev_server_000000000001" {
		t.Fatalf("GetContact: ct=%+v err=%v", ct, err)
	}
	ctEmpty, _, err := tr.GetContact(context.Background(), nil, VisitorContext{RespectDoNotTrack: true})
	if err != nil || ctEmpty.ContactID != 0 {
		t.Fatalf("GetContact DNT: ct=%+v err=%v", ctEmpty, err)
	}
	ctGPC, _, err := tr.GetContact(context.Background(), nil, VisitorContext{GlobalPrivacyControl: true})
	if err != nil || ctGPC.ContactID != 0 {
		t.Fatalf("GetContact GPC: ct=%+v err=%v", ctGPC, err)
	}

	// 5. TrackEmailOpen.
	if _, err = tr.TrackEmailOpen(context.Background(), "hash123", VisitorContext{}); err != nil {
		t.Fatalf("TrackEmailOpen: %v", err)
	}

	// 6. ResolveRedirect (302 expected, non-3xx errors).
	redRes, _, err := tr.ResolveRedirect(context.Background(), sess, "abc123", RedirectRequest{
		Clickthrough: "tok",
		Query:        map[string]string{"utm_source": "news", "ref_code": "longvalue123"},
	})
	if err != nil || redRes.StatusCode != http.StatusFound || redRes.Location != "https://dest.example/offer" || !redRes.TrackingBlocked {
		t.Fatalf("ResolveRedirect: res=%+v err=%v", redRes, err)
	}
	if _, _, err = tr.ResolveRedirect(context.Background(), nil, "not302", RedirectRequest{}); err == nil {
		t.Fatal("ResolveRedirect on 200 should fail")
	}

	// 7. SubmitForm.
	formRes, _, err := tr.SubmitForm(context.Background(), sess, PublicFormSubmission{
		FormID:      5,
		FormName:    "newsletter",
		ReturnURL:   "https://portal.example/thanks",
		Fields:      map[string]string{"email": "ada@example.com"},
		MultiFields: map[string][]string{"interests": {"golang", "automation"}},
	})
	if gotEmail, ok := formRes.Results["email"].String(); err != nil || !formRes.Success || formRes.FormName != "newsletter" || !ok || gotEmail != "ada@example.com" {
		t.Fatalf("SubmitForm: res=%+v err=%v", formRes, err)
	}

	// 8. DynamicContent (200 and 204).
	dwcRes, _, err := tr.DynamicContent(context.Background(), sess, "hero", DynamicContentRequest{
		PageURL: "https://portal.example/home",
		Fields:  map[string]string{"segment": "enterprise"},
	})
	if err != nil || !dwcRes.Found || dwcRes.Content != "<b>Hi</b>" {
		t.Fatalf("DynamicContent 200: res=%+v err=%v", dwcRes, err)
	}
	dwcEmpty, _, err := tr.DynamicContent(context.Background(), sess, "empty", DynamicContentRequest{})
	if err != nil || dwcEmpty.Found {
		t.Fatalf("DynamicContent 204: res=%+v err=%v", dwcEmpty, err)
	}

	// Debug logs MUST NOT contain visitor IP, email, or cookie values.
	logs := logBuf.String()
	for _, secret := range []string{"203.0.113.10", "ada@example.com", "dev_server_000000000001", "ref_777777"} {
		if strings.Contains(logs, secret) {
			t.Fatalf("tracker debug log leaked %q: %s", secret, logs)
		}
	}
}

// TestTrackerValidationAndPrivacyRedaction verifies strict input validation,
// privacy redaction on echoed server/transport errors, and AcceptedWriteError
// on invalid 2xx JSON or oversized bodies.
func TestTrackerValidationAndPrivacyRedaction(t *testing.T) {
	// Server that echoes IP, email, and cookie in 400 errors, and returns bad JSON on 200.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/mtc/event":
			if r.Header.Get("X-Mode") == "badjson" {
				w.WriteHeader(http.StatusOK)
				_, _ = io.WriteString(w, `{invalid`)
				return
			}
			if r.Header.Get("X-Mode") == "toobig" {
				w.WriteHeader(http.StatusOK)
				_, _ = io.WriteString(w, strings.Repeat("x", 200))
				return
			}
			w.WriteHeader(http.StatusBadRequest)
			_, _ = fmt.Fprintf(w, `{"errors":[{"code":400,"message":"bad %s %s %s"}]}`,
				r.Header.Get("X-Forwarded-For"), r.Header.Get("Cookie"), r.FormValue("email"))
		case "/mtc", "/form/submit", "/dwc/bad":
			w.WriteHeader(http.StatusOK)
			_, _ = io.WriteString(w, `{invalid`)
		default:
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	defer srv.Close()

	tr, err := NewTracker(WithTrackerBaseURL(srv.URL), WithTrackerMaxResponseBytes(64))
	if err != nil {
		t.Fatal(err)
	}

	sess := ImportTrackingSession([]TrackingCookie{
		{Name: CookieDeviceID, Value: NewSecret("cookie_secret_device_99")},
	})

	// Echoed IP, email, and cookie must be redacted in APIError.
	_, _, err = tr.TrackPageView(context.Background(), sess, PageViewEvent{
		PageURL: "https://site.example/page",
		Fields:  map[string]string{"email": "private.user@example.com"},
		Visitor: VisitorContext{IP: "198.51.100.77"},
	})
	errStr := fmt.Sprintf("%v %+v", err, err)
	for _, sensitive := range []string{"198.51.100.77", "private.user@example.com", "cookie_secret_device_99"} {
		if strings.Contains(errStr, sensitive) {
			t.Fatalf("error leaked %q: %s", sensitive, errStr)
		}
	}

	// AcceptedWriteError on invalid JSON across JSON-decoding methods.
	trBad, _ := NewTracker(WithTrackerBaseURL(srv.URL), WithTrackerHeader("X-Mode", "badjson"))
	if _, _, err = trBad.TrackPageView(context.Background(), nil, PageViewEvent{PageURL: "https://site.example/p"}); !errors.Is(err, ErrAcceptedWriteResponse) {
		t.Fatalf("TrackPageView bad json: %v", err)
	}
	if _, _, err = trBad.GetContact(context.Background(), nil, VisitorContext{}); !errors.Is(err, ErrAcceptedWriteResponse) {
		t.Fatalf("GetContact bad json: %v", err)
	}
	if _, _, err = trBad.SubmitForm(context.Background(), nil, PublicFormSubmission{FormID: 1}); !errors.Is(err, ErrAcceptedWriteResponse) {
		t.Fatalf("SubmitForm bad json: %v", err)
	}
	if _, _, err = trBad.DynamicContent(context.Background(), nil, "bad", DynamicContentRequest{}); !errors.Is(err, ErrAcceptedWriteResponse) {
		t.Fatalf("DynamicContent bad json: %v", err)
	}

	// Oversized 200 body returns AcceptedWriteError wrapping ErrResponseTooLarge.
	trBig, _ := NewTracker(WithTrackerBaseURL(srv.URL), WithTrackerMaxResponseBytes(32), WithTrackerHeader("X-Mode", "toobig"))
	if _, _, err = trBig.TrackPageView(context.Background(), nil, PageViewEvent{PageURL: "https://site.example/p"}); !errors.Is(err, ErrAcceptedWriteResponse) || !errors.Is(err, ErrResponseTooLarge) {
		t.Fatalf("oversized body: %v", err)
	}

	// Validation errors must never echo IP or URL secrets.
	if _, _, err = tr.TrackPageView(context.Background(), nil, PageViewEvent{PageURL: "https://site.example/p", Visitor: VisitorContext{IP: "not-an-ip-secret"}}); err == nil || strings.Contains(err.Error(), "not-an-ip-secret") {
		t.Fatalf("invalid IP error leaked or nil: %v", err)
	}
	if _, _, err = tr.TrackPageView(context.Background(), nil, PageViewEvent{PageURL: ""}); err == nil {
		t.Fatal("empty PageURL should fail")
	}
	if _, _, err = tr.TrackPageView(context.Background(), nil, PageViewEvent{PageURL: "https://site.example/\nbad"}); err == nil {
		t.Fatal("control char in PageURL should fail")
	}
	if _, _, err = tr.TrackPageView(context.Background(), nil, PageViewEvent{PageURL: "://bad"}); err == nil {
		t.Fatal("malformed PageURL should fail")
	}
	if _, _, err = tr.TrackPageView(context.Background(), nil, PageViewEvent{PageURL: "javascript:alert(1)"}); err == nil {
		t.Fatal("non-http PageURL should fail")
	}
	if _, _, err = tr.TrackPageView(context.Background(), nil, PageViewEvent{PageURL: "https://user:pass@site.example/p"}); err == nil {
		t.Fatal("userinfo in PageURL should fail")
	}
	if _, _, err = tr.TrackPageView(context.Background(), nil, PageViewEvent{PageURL: "https://site.example/p", PageTitle: "bad\nline"}); err == nil {
		t.Fatal("control char in PageTitle should fail")
	}
	if _, _, err = tr.TrackPageView(context.Background(), nil, PageViewEvent{PageURL: "https://site.example/p", Tags: []string{"bad\rtag"}}); err == nil {
		t.Fatal("control char in Tags should fail")
	}
	if _, _, err = tr.TrackPageView(context.Background(), nil, PageViewEvent{PageURL: "https://site.example/p", Fields: map[string]string{"bad key": "v"}}); err == nil {
		t.Fatal("invalid field alias should fail")
	}
	if _, _, err = tr.TrackPageView(context.Background(), nil, PageViewEvent{PageURL: "https://site.example/p", Fields: map[string]string{"": "v"}}); err == nil {
		t.Fatal("empty field alias should fail")
	}
	if _, _, err = tr.TrackPageView(context.Background(), nil, PageViewEvent{PageURL: "https://site.example/p", Fields: map[string]string{"email": "a\nb"}}); err == nil {
		t.Fatal("control char in field value should fail")
	}
	if _, _, err = tr.TrackPageView(context.Background(), nil, PageViewEvent{PageURL: "https://site.example/p", Visitor: VisitorContext{UserAgent: "bad\nua"}}); err == nil {
		t.Fatal("invalid Visitor.UserAgent should fail")
	}
	if _, _, err = tr.TrackPageView(context.Background(), nil, PageViewEvent{PageURL: "https://site.example/p", Visitor: VisitorContext{Origin: "ftp://bad"}}); err == nil {
		t.Fatal("invalid Visitor.Origin should fail")
	}
	if _, _, err = tr.TrackPageView(context.Background(), nil, PageViewEvent{PageURL: "https://site.example/p", Visitor: VisitorContext{Referer: "ftp://bad"}}); err == nil {
		t.Fatal("invalid Visitor.Referer should fail")
	}
	if _, _, err = tr.Identify(context.Background(), nil, IdentifyRequest{PageURL: "https://site.example/p"}); err == nil {
		t.Fatal("Identify with no fields/tags should fail")
	}
	if _, err = tr.TrackPixel(context.Background(), nil, PageViewEvent{PageURL: ""}); err == nil {
		t.Fatal("TrackPixel empty URL should fail")
	}
	if _, err = tr.TrackEmailOpen(context.Background(), "..", VisitorContext{}); err == nil {
		t.Fatal("TrackEmailOpen invalid hash should fail")
	}
	if _, err = tr.TrackEmailOpen(context.Background(), "bad", VisitorContext{IP: "bad"}); err == nil {
		t.Fatal("TrackEmailOpen invalid visitor should fail")
	}
	if _, _, err = tr.ResolveRedirect(context.Background(), nil, "..", RedirectRequest{}); err == nil {
		t.Fatal("ResolveRedirect invalid id should fail")
	}
	if _, _, err = tr.ResolveRedirect(context.Background(), nil, "ok", RedirectRequest{Clickthrough: "a\nb"}); err == nil {
		t.Fatal("ResolveRedirect invalid ct should fail")
	}
	if _, _, err = tr.ResolveRedirect(context.Background(), nil, "ok", RedirectRequest{Query: map[string]string{"bad key": "1"}}); err == nil {
		t.Fatal("ResolveRedirect invalid query key should fail")
	}
	if _, _, err = tr.ResolveRedirect(context.Background(), nil, "ok", RedirectRequest{Query: map[string]string{"k": "a\nb"}}); err == nil {
		t.Fatal("ResolveRedirect invalid query val should fail")
	}
	if _, _, err = tr.ResolveRedirect(context.Background(), nil, "ok", RedirectRequest{Visitor: VisitorContext{IP: "bad"}}); err == nil {
		t.Fatal("ResolveRedirect invalid visitor should fail")
	}
	if _, _, err = tr.SubmitForm(context.Background(), nil, PublicFormSubmission{FormID: 0}); err == nil {
		t.Fatal("SubmitForm FormID=0 should fail")
	}
	if _, _, err = tr.SubmitForm(context.Background(), nil, PublicFormSubmission{FormID: 1, FormName: "bad name"}); err == nil {
		t.Fatal("SubmitForm invalid FormName should fail")
	}
	if _, _, err = tr.SubmitForm(context.Background(), nil, PublicFormSubmission{FormID: 1, ReturnURL: "ftp://bad"}); err == nil {
		t.Fatal("SubmitForm invalid ReturnURL should fail")
	}
	if _, _, err = tr.SubmitForm(context.Background(), nil, PublicFormSubmission{FormID: 1, Fields: map[string]string{"bad key": "v"}}); err == nil {
		t.Fatal("SubmitForm invalid Field key should fail")
	}
	if _, _, err = tr.SubmitForm(context.Background(), nil, PublicFormSubmission{FormID: 1, Fields: map[string]string{"k": "a\nb"}}); err == nil {
		t.Fatal("SubmitForm invalid Field val should fail")
	}
	if _, _, err = tr.SubmitForm(context.Background(), nil, PublicFormSubmission{FormID: 1, MultiFields: map[string][]string{"bad key": {"v"}}}); err == nil {
		t.Fatal("SubmitForm invalid MultiFields key should fail")
	}
	if _, _, err = tr.SubmitForm(context.Background(), nil, PublicFormSubmission{FormID: 1, MultiFields: map[string][]string{"k": {"a\nb"}}}); err == nil {
		t.Fatal("SubmitForm invalid MultiFields val should fail")
	}
	if _, _, err = tr.SubmitForm(context.Background(), nil, PublicFormSubmission{FormID: 1, Visitor: VisitorContext{IP: "bad"}}); err == nil {
		t.Fatal("SubmitForm invalid Visitor should fail")
	}
	if _, _, err = tr.DynamicContent(context.Background(), nil, "..", DynamicContentRequest{}); err == nil {
		t.Fatal("DynamicContent invalid alias should fail")
	}
	if _, _, err = tr.DynamicContent(context.Background(), nil, "ok", DynamicContentRequest{PageURL: "ftp://bad"}); err == nil {
		t.Fatal("DynamicContent invalid PageURL should fail")
	}
	if _, _, err = tr.DynamicContent(context.Background(), nil, "ok", DynamicContentRequest{Fields: map[string]string{"bad key": "v"}}); err == nil {
		t.Fatal("DynamicContent invalid Field key should fail")
	}
	if _, _, err = tr.DynamicContent(context.Background(), nil, "ok", DynamicContentRequest{Fields: map[string]string{"k": "a\nb"}}); err == nil {
		t.Fatal("DynamicContent invalid Field val should fail")
	}
	if _, _, err = tr.DynamicContent(context.Background(), nil, "ok", DynamicContentRequest{Visitor: VisitorContext{IP: "bad"}}); err == nil {
		t.Fatal("DynamicContent invalid visitor should fail")
	}
	if encoded, encErr := EncodeTrackingData(map[string]string{"page_url": "https://site.example/p"}); encErr != nil || encoded == "" {
		t.Fatalf("EncodeTrackingData valid failed: %q %v", encoded, encErr)
	}
	if _, err = EncodeTrackingData(map[string]string{"bad key": "v"}); err == nil {
		t.Fatal("EncodeTrackingData invalid key should fail")
	}
	if _, err = EncodeTrackingData(map[string]string{"k": "a\nb"}); err == nil {
		t.Fatal("EncodeTrackingData invalid val should fail")
	}

	// Transport error redaction (strips query string and scrubs sensitive values).
	trTransport, _ := NewTracker(
		WithTrackerBaseURL("https://mautic.example"),
		WithTrackerHTTPClient(&http.Client{
			Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
				return nil, errors.New("dial failed for private.user@example.com and 198.51.100.77")
			}),
		}),
	)
	_, err = trTransport.TrackPixel(context.Background(), sess, PageViewEvent{
		PageURL: "https://site.example/p",
		Fields:  map[string]string{"email": "private.user@example.com"},
		Visitor: VisitorContext{IP: "198.51.100.77"},
	})
	if err == nil || strings.Contains(err.Error(), "private.user@example.com") || strings.Contains(err.Error(), "198.51.100.77") || strings.Contains(err.Error(), "page_url=") {
		t.Fatalf("transport error leaked sensitive data: %v", err)
	}
	// Non-url.Error passthrough and short secret skip.
	if sanitizeTrackingTransportError(errors.New("plain"), []string{"abc"}) == nil {
		t.Fatal("expected non-nil error")
	}
	if got := scrubSensitiveString("short ab", []string{"ab"}); got != "short ab" {
		t.Fatalf("short secret corrupted string: %q", got)
	}

	// Injected newRequest failure.
	tr.newRequest = func(_ context.Context, _, _ string, _ io.Reader) (*http.Request, error) {
		return nil, errors.New("injected")
	}
	if _, _, err = tr.GetContact(context.Background(), nil, VisitorContext{}); err == nil {
		t.Fatal("expected injected newRequest error")
	}
}

// TestTrackingTypesSecretReflection ensures every exported tracking type uses
// Secret for session/device/cookie identifiers.
func TestTrackingTypesSecretReflection(t *testing.T) {
	types := []reflect.Type{
		reflect.TypeFor[TrackingCookie](),
		reflect.TypeFor[TrackingSession](),
		reflect.TypeFor[TrackEventResult](),
		reflect.TypeFor[TrackedContact](),
		reflect.TypeFor[DynamicContentResult](),
	}
	secretType := reflect.TypeFor[Secret]()
	for _, typ := range types {
		for i := 0; i < typ.NumField(); i++ {
			f := typ.Field(i)
			lower := strings.ToLower(f.Name)
			if strings.Contains(lower, "deviceid") || strings.Contains(lower, "sessionid") || strings.Contains(lower, "refererid") || (typ.Name() == "TrackingCookie" && f.Name == "Value") {
				if f.Type != secretType {
					t.Errorf("%s.%s must be Secret, got %s", typ.Name(), f.Name, f.Type)
				}
			}
		}
	}
}

// TestTrackerPersonalDataRedaction verifies that personal data fields sent in
// Identify, TrackPageView.Fields, SubmitForm (Fields and MultiFields), and
// DynamicContent.Fields are redacted from APIError in raw, URL-escaped, and
// Base64 forms when length >= 3, while page title, page URL (outside personal
// data), and values shorter than 3 bytes remain intact.
func TestTrackerPersonalDataRedaction(t *testing.T) {
	const (
		fictName  = "Ana"
		fictPhone = "+55 11 99988-7766"
		fictCPF   = "123.456.789-00"
		shortUF   = "SP"
		pageTitle = "Cadastro de planos"
		pageBase  = "https://site.example/cadastro"
	)

	echoAll := func(raw string) string {
		return fmt.Sprintf("raw=%s b64_name=%s b64_phone=%s b64_cpf=%s",
			raw,
			base64.StdEncoding.EncodeToString([]byte(fictName)),
			base64.StdEncoding.EncodeToString([]byte(fictPhone)),
			base64.StdEncoding.EncodeToString([]byte(fictCPF)),
		)
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		bodyBytes, _ := io.ReadAll(r.Body)
		w.WriteHeader(http.StatusBadRequest)
		_, _ = fmt.Fprintf(w, `{"errors":[{"code":400,"message":"%s %s"}]}`,
			echoAll(string(bodyBytes)),
			echoAll(r.URL.RawQuery),
		)
	}))
	defer srv.Close()

	tr, err := NewTracker(WithTrackerBaseURL(srv.URL))
	if err != nil {
		t.Fatal(err)
	}

	assertRedacted := func(label string, callErr error, expectTitle, expectURL bool) {
		t.Helper()
		if callErr == nil {
			t.Fatalf("%s: expected error", label)
		}
		var apiErr *APIError
		if !errors.As(callErr, &apiErr) {
			t.Fatalf("%s: expected *APIError, got %T", label, callErr)
		}
		combined := fmt.Sprintf("%v %s %s", apiErr, apiErr.Message, string(apiErr.Body))
		forbidden := []string{
			fictName,
			fictPhone,
			fictCPF,
			base64.StdEncoding.EncodeToString([]byte(fictName)),
			base64.StdEncoding.EncodeToString([]byte(fictPhone)),
			base64.StdEncoding.EncodeToString([]byte(fictCPF)),
			"%2B55+11+99988-7766",
		}
		for _, bad := range forbidden {
			if strings.Contains(combined, bad) {
				t.Fatalf("%s: leaked personal data %q in %s", label, bad, combined)
			}
		}
		if !strings.Contains(combined, shortUF) {
			t.Fatalf("%s: value shorter than 3 bytes (%q) should not be redacted: %s", label, shortUF, combined)
		}
		if expectTitle && !strings.Contains(combined, "Cadastro") {
			t.Fatalf("%s: page title should not be redacted: %s", label, combined)
		}
		if expectURL && !strings.Contains(combined, "site.example") {
			t.Fatalf("%s: page URL host should not be redacted: %s", label, combined)
		}
	}

	// 1. Identify (with personal data also embedded inside PageURL query).
	_, _, err = tr.Identify(context.Background(), nil, IdentifyRequest{
		PageURL:   pageBase + "?nome=" + fictName,
		PageTitle: pageTitle,
		FirstName: fictName,
		Fields: map[string]string{
			"phone": fictPhone,
			"cpf":   fictCPF,
			"uf":    shortUF,
		},
	})
	assertRedacted("Identify", err, true, true)

	// 2. TrackPageView.Fields.
	_, _, err = tr.TrackPageView(context.Background(), nil, PageViewEvent{
		PageURL:   pageBase,
		PageTitle: pageTitle,
		Fields: map[string]string{
			"firstname": fictName,
			"phone":     fictPhone,
			"cpf":       fictCPF,
			"uf":        shortUF,
		},
	})
	assertRedacted("TrackPageView", err, true, true)

	// 3. SubmitForm (scalar Fields and MultiFields).
	_, _, err = tr.SubmitForm(context.Background(), nil, PublicFormSubmission{
		FormID: 10,
		Fields: map[string]string{
			"firstname": fictName,
			"cpf":       fictCPF,
			"uf":        shortUF,
		},
		MultiFields: map[string][]string{
			"telefones": {fictPhone},
		},
	})
	assertRedacted("SubmitForm", err, false, false)

	// 4. DynamicContent.Fields.
	_, _, err = tr.DynamicContent(context.Background(), nil, "hero", DynamicContentRequest{
		PageURL: pageBase,
		Fields: map[string]string{
			"firstname": fictName,
			"phone":     fictPhone,
			"cpf":       fictCPF,
			"uf":        shortUF,
		},
	})
	assertRedacted("DynamicContent", err, false, true)
}
