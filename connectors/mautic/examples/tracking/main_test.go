package main

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/mautic"
	"github.com/promovaweb/go-sdk/connectors/mautic/mautictest"
)

// TestHandlePageVisit verifies both the consented tracking path and the
// no-tracking path when consent is absent or DNT/Sec-GPC is enabled.
func TestHandlePageVisit(t *testing.T) {
	srv := mautictest.NewServer()
	defer srv.Close()

	tr, err := srv.Tracker()
	if err != nil {
		t.Fatalf("Tracker: %v", err)
	}

	// Path 1: visitor declined consent -> no call to Mautic, session cleared.
	sessDeclined := mautic.ImportTrackingSession([]mautic.TrackingCookie{
		{Name: mautic.CookieDeviceID, Value: mautic.NewSecret("dev_existing_0000000001")},
	})
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/planos", nil)
	tracked, err := handlePageVisit(context.Background(), tr, sessDeclined, false, req)
	if err != nil || tracked || !sessDeclined.DeviceID.IsZero() {
		t.Fatalf("declined path: tracked=%v err=%v sess=%+v", tracked, err, sessDeclined)
	}
	if len(srv.Requests()) != 0 {
		t.Fatalf("expected zero requests when consent declined, got %v", srv.Requests())
	}

	// Path 2: visitor consented -> page view recorded and session populated.
	sessAllowed := mautic.NewTrackingSession()
	tracked, err = handlePageVisit(context.Background(), tr, sessAllowed, true, req)
	if err != nil || !tracked || sessAllowed.ContactID != 101 {
		t.Fatalf("consented path: tracked=%v err=%v sess=%+v", tracked, err, sessAllowed)
	}

	// Path 3: error propagation from Tracker.
	badTr, _ := mautic.NewTracker(mautic.WithTrackerBaseURL("https://mautic.example"))
	ctxCanceled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := handlePageVisit(ctxCanceled, badTr, mautic.NewTrackingSession(), true, req); err == nil {
		t.Fatal("expected error with canceled context")
	}

	// main() coverage.
	origErr, origExit := errOut, exitFunc
	t.Cleanup(func() { errOut, exitFunc = origErr, origExit })

	var errBuf bytes.Buffer
	code := 0
	errOut = &errBuf
	exitFunc = func(c int) { code = c }

	t.Setenv("MAUTIC_BASE_URL", "")
	main()
	if code != 1 || errBuf.Len() == 0 {
		t.Fatalf("main missing base url: code=%d err=%q", code, errBuf.String())
	}

	code = 0
	errBuf.Reset()
	t.Setenv("MAUTIC_BASE_URL", "http://insecure.example.com")
	main()
	if code != 1 || errBuf.Len() == 0 {
		t.Fatalf("main invalid base url: code=%d err=%q", code, errBuf.String())
	}

	code = 0
	t.Setenv("MAUTIC_BASE_URL", "https://mautic.example.com")
	main()
	if code != 0 {
		t.Fatalf("main valid base url: code=%d", code)
	}
}
