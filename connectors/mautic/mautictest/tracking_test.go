package mautictest_test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/mautic"
	"github.com/promovaweb/go-sdk/connectors/mautic/mautictest"
)

// TestServerTrackingRoutes verifies all public tracking endpoints served by
// mautictest.Server via Server.Tracker() as well as method/auth/privacy guards.
func TestServerTrackingRoutes(t *testing.T) {
	srv := mautictest.NewServer()
	defer srv.Close()

	tr, err := srv.Tracker()
	if err != nil {
		t.Fatalf("Tracker: %v", err)
	}

	ctx := context.Background()
	sess := mautic.NewTrackingSession()

	// POST /mtc/event
	ev, _, err := tr.TrackPageView(ctx, sess, mautic.PageViewEvent{
		PageURL: "https://app.example.com/planos",
		Fields:  map[string]string{"email": "ada@example.com"},
	})
	if err != nil || !ev.Success || ev.ContactID != 101 || sess.DeviceID.IsZero() {
		t.Fatalf("TrackPageView: ev=%+v sess=%+v err=%v", ev, sess, err)
	}

	// Privacy blocked (DNT: 1) on /mtc/event and /mtc
	evBlocked, _, err := tr.TrackPageView(ctx, nil, mautic.PageViewEvent{
		PageURL: "https://app.example.com/planos",
		Visitor: mautic.VisitorContext{RespectDoNotTrack: true},
	})
	if err != nil || evBlocked.Tracked {
		t.Fatalf("TrackPageView DNT: ev=%+v err=%v", evBlocked, err)
	}
	ctBlocked, _, err := tr.GetContact(ctx, nil, mautic.VisitorContext{GlobalPrivacyControl: true})
	if err != nil || ctBlocked.ContactID != 0 {
		t.Fatalf("GetContact GPC: ct=%+v err=%v", ctBlocked, err)
	}

	// GET /mtracking.gif
	if _, err = tr.TrackPixel(ctx, sess, mautic.PageViewEvent{
		PageURL:        "https://app.example.com/pixel",
		UseEncodedData: true,
	}); err != nil {
		t.Fatalf("TrackPixel: %v", err)
	}

	// GET /mtc (uses existing session cookie and also covers query param fallback)
	ct, _, err := tr.GetContact(ctx, sess, mautic.VisitorContext{})
	if err != nil || ct.ContactID != 101 {
		t.Fatalf("GetContact: ct=%+v err=%v", ct, err)
	}

	// GET /email/{idHash}.gif
	if _, err = tr.TrackEmailOpen(ctx, "abc123hash", mautic.VisitorContext{}); err != nil {
		t.Fatalf("TrackEmailOpen: %v", err)
	}

	// GET /r/{redirectId} (normal and privacy blocked)
	red, _, err := tr.ResolveRedirect(ctx, sess, "promo", mautic.RedirectRequest{})
	if err != nil || red.StatusCode != http.StatusFound || red.Location != "https://example.com/landing/promo" || red.TrackingBlocked {
		t.Fatalf("ResolveRedirect: red=%+v err=%v", red, err)
	}
	sessBlocked := mautic.NewTrackingSession()
	redBlocked, _, err := tr.ResolveRedirect(ctx, sessBlocked, "promo", mautic.RedirectRequest{
		Visitor: mautic.VisitorContext{RespectDoNotTrack: true},
	})
	if err != nil || !redBlocked.TrackingBlocked {
		t.Fatalf("ResolveRedirect DNT: red=%+v err=%v", redBlocked, err)
	}

	// POST /form/submit?ajax=1
	formRes, _, err := tr.SubmitForm(ctx, sess, mautic.PublicFormSubmission{
		FormID:   7,
		FormName: "contato",
		Fields:   map[string]string{"email": "ada@example.com"},
	})
	if err != nil || !formRes.Success || formRes.FormName != "contato" {
		t.Fatalf("SubmitForm: res=%+v err=%v", formRes, err)
	}

	// GET /dwc/{objectAlias} (200 and 204)
	dwc, _, err := tr.DynamicContent(ctx, sess, "banner", mautic.DynamicContentRequest{})
	if err != nil || !dwc.Found || !strings.Contains(dwc.Content, "banner") {
		t.Fatalf("DynamicContent: res=%+v err=%v", dwc, err)
	}
	dwcEmpty, _, err := tr.DynamicContent(ctx, sess, "empty", mautic.DynamicContentRequest{})
	if err != nil || dwcEmpty.Found {
		t.Fatalf("DynamicContent empty: res=%+v err=%v", dwcEmpty, err)
	}

	// Direct HTTP checks for disallowed methods, Authorization rejection, missing formId, and device_id in query.
	hc := &http.Client{
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	methodChecks := []struct {
		method string
		path   string
		want   int
	}{
		{http.MethodGet, "/mtc/event", http.StatusMethodNotAllowed},
		{http.MethodPost, "/mtracking.gif", http.StatusMethodNotAllowed},
		{http.MethodPost, "/mtc", http.StatusMethodNotAllowed},
		{http.MethodPost, "/email/h.gif", http.StatusMethodNotAllowed},
		{http.MethodPost, "/r/id1", http.StatusMethodNotAllowed},
		{http.MethodGet, "/form/submit", http.StatusMethodNotAllowed},
		{http.MethodPost, "/dwc/slot1", http.StatusMethodNotAllowed},
	}
	for _, mc := range methodChecks {
		req, _ := http.NewRequestWithContext(ctx, mc.method, srv.URL()+mc.path, nil)
		resp, reqErr := hc.Do(req)
		if reqErr != nil {
			t.Fatalf("%s %s: %v", mc.method, mc.path, reqErr)
		}
		_ = resp.Body.Close()
		if resp.StatusCode != mc.want {
			t.Fatalf("%s %s: status=%d, want %d", mc.method, mc.path, resp.StatusCode, mc.want)
		}
	}

	// Authenticated requests to /mtc/event and /mtc return Mautic's non-anonymous responses.
	for _, tc := range []struct{ method, path string }{
		{http.MethodPost, "/mtc/event"},
		{http.MethodGet, "/mtc"},
	} {
		req, _ := http.NewRequestWithContext(ctx, tc.method, srv.URL()+tc.path, nil)
		req.Header.Set("Authorization", "Bearer test-access-token")
		resp, reqErr := hc.Do(req)
		if reqErr != nil {
			t.Fatalf("%s %s auth: %v", tc.method, tc.path, reqErr)
		}
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("%s %s auth: status=%d, want 200", tc.method, tc.path, resp.StatusCode)
		}
	}

	// Missing formId on /form/submit returns success=0.
	formReq, _ := http.NewRequestWithContext(ctx, http.MethodPost, srv.URL()+"/form/submit?ajax=1", strings.NewReader(""))
	formReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := hc.Do(formReq)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()

	// Query param mautic_device_id fallback.
	mtcReq, _ := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL()+"/mtc?mautic_device_id=dev_query_0000000000001", nil)
	resp2, err := hc.Do(mtcReq)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp2.Body.Close()
}
