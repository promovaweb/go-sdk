package orkesiotest_test

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/connectors/orkesio"
	"github.com/promovaweb/go-sdk/connectors/orkesio/orkesiotest"
)

// TestServerStrictRejections verifies strict protocol rejections in orkesiotest.Server.
func TestServerStrictRejections(t *testing.T) {
	srv := orkesiotest.NewServer(t,
		orkesiotest.WithToken("tok-custom"),
		orkesiotest.WithInboxID("inb-custom"),
		orkesiotest.WithAdminToken("adm-custom"),
	)

	hc := &http.Client{}

	// 1. Authorization: Bearer must be rejected with 401.
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, srv.URL()+"/messages", nil)
	req.Header.Set("Authorization", "Bearer tok-custom")
	resp, err := hc.Do(req)
	if err != nil {
		t.Fatalf("do bearer: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("bearer status = %d, want 401", resp.StatusCode)
	}

	// 2. Query ?token= on non-SSE route must be rejected with 401.
	req, _ = http.NewRequestWithContext(context.Background(), http.MethodGet, srv.URL()+"/messages?token=tok-custom", nil)
	resp, err = hc.Do(req)
	if err != nil {
		t.Fatalf("do query token: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("query token status = %d, want 401", resp.StatusCode)
	}

	// 3. Missing inboxid returns 400.
	req, _ = http.NewRequestWithContext(context.Background(), http.MethodGet, srv.URL()+"/messages", nil)
	req.Header.Set("token", "tok-custom")
	resp, err = hc.Do(req)
	if err != nil {
		t.Fatalf("do missing inboxid: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("missing inboxid status = %d, want 400", resp.StatusCode)
	}

	// 4. Mixing admintoken with token on admin route returns 400.
	req, _ = http.NewRequestWithContext(context.Background(), http.MethodGet, srv.URL()+"/inbox/all", nil)
	req.Header.Set("admintoken", "adm-custom")
	req.Header.Set("token", "tok-custom")
	resp, err = hc.Do(req)
	if err != nil {
		t.Fatalf("do mixed admin: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("mixed admin status = %d, want 400", resp.StatusCode)
	}

	// 5. Public route with auth header returns 400.
	req, _ = http.NewRequestWithContext(context.Background(), http.MethodGet, srv.URL()+"/status", nil)
	req.Header.Set("token", "tok-custom")
	resp, err = hc.Do(req)
	if err != nil {
		t.Fatalf("do public with token: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("public with token status = %d, want 400", resp.StatusCode)
	}

	// 6. ID in path on PATCH /groups/{id} returns 400 id_in_body.
	req, _ = http.NewRequestWithContext(context.Background(), http.MethodPatch, srv.URL()+"/groups/123", strings.NewReader(`{"name":"x"}`))
	req.Header.Set("token", "tok-custom")
	req.Header.Set("inboxid", "inb-custom")
	resp, err = hc.Do(req)
	if err != nil {
		t.Fatalf("do id_in_body: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("id_in_body status = %d, want 400", resp.StatusCode)
	}

	// 7. Temporary media route rejects auth headers.
	req, _ = http.NewRequestWithContext(context.Background(), http.MethodGet, srv.URL()+"/media/temp", nil)
	req.Header.Set("token", "tok-custom")
	resp, err = hc.Do(req)
	if err != nil {
		t.Fatalf("do media auth: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("media with auth status = %d, want 400", resp.StatusCode)
	}

	// 8. one_change_per_request rejects 2 fields on PATCH /groups.
	req, _ = http.NewRequestWithContext(context.Background(), http.MethodPatch, srv.URL()+"/groups", strings.NewReader(`{"group_id":"g1","name":"A","description":"B"}`))
	req.Header.Set("token", "tok-custom")
	req.Header.Set("inboxid", "inb-custom")
	resp, err = hc.Do(req)
	if err != nil {
		t.Fatalf("do one_change: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("one_change status = %d, want 400", resp.StatusCode)
	}

	if len(srv.Requests()) < 8 {
		t.Fatalf("recorded requests = %d, want >= 8", len(srv.Requests()))
	}

	// Additional strict server checks: wrong admin token, wrong inbox token,
	// wrong inboxid, admintoken on inbox/token-only route, malformed JSON on
	// one_change_per_request, unknown route 404, and SSE frames option.
	checks := []struct {
		method string
		path   string
		hdr    map[string]string
		body   string
		want   int
	}{
		{http.MethodGet, "/inbox/all", map[string]string{"admintoken": "wrong"}, "", http.StatusUnauthorized},
		{http.MethodGet, "/access/me", map[string]string{"token": "tok-custom", "admintoken": "adm-custom"}, "", http.StatusBadRequest},
		{http.MethodGet, "/access/me", map[string]string{"token": "wrong"}, "", http.StatusUnauthorized},
		{http.MethodGet, "/messages", map[string]string{"token": "tok-custom", "inboxid": "inb-custom", "admintoken": "adm-custom"}, "", http.StatusBadRequest},
		{http.MethodGet, "/messages", map[string]string{"token": "wrong", "inboxid": "inb-custom"}, "", http.StatusUnauthorized},
		{http.MethodGet, "/messages", map[string]string{"token": "tok-custom", "inboxid": "wrong-inbox"}, "", http.StatusForbidden},
		{http.MethodPatch, "/newsletters", map[string]string{"token": "tok-custom", "inboxid": "inb-custom"}, `{bad`, http.StatusBadRequest},
		{http.MethodPatch, "/business-profiles/me", map[string]string{"token": "tok-custom", "inboxid": "inb-custom"}, `{}`, http.StatusBadRequest},
		{http.MethodGet, "/nonexistent/route", map[string]string{"token": "tok-custom", "inboxid": "inb-custom"}, "", http.StatusNotFound},
		{http.MethodGet, "/", nil, "", http.StatusNotFound},
	}
	for _, tc := range checks {
		r, _ := http.NewRequestWithContext(context.Background(), tc.method, srv.URL()+tc.path, strings.NewReader(tc.body))
		for k, v := range tc.hdr {
			r.Header.Set(k, v)
		}
		res, doErr := hc.Do(r)
		if doErr != nil {
			t.Fatalf("%s %s: %v", tc.method, tc.path, doErr)
		}
		_ = res.Body.Close()
		if res.StatusCode != tc.want {
			t.Fatalf("%s %s status = %d, want %d", tc.method, tc.path, res.StatusCode, tc.want)
		}
	}

	sseSrv := orkesiotest.NewServer(t, orkesiotest.WithSSEFrames(
		": connected\n\n",
		"id: evt_custom\ndata: {\"id\":\"evt_custom\",\"type\":\"inbox.status\",\"created_at\":\"2027-01-01T00:00:00Z\",\"inbox\":{\"id\":\"inb_test_001\"},\"data\":{\"status\":\"connected\"}}\n\n",
	))
	c, err := sseSrv.Client()
	if err != nil {
		t.Fatalf("sseSrv.Client: %v", err)
	}
	seen := 0
	for ev, err := range c.Events.Stream(context.Background(), orkesio.StreamOptions{}) {
		if errors.Is(err, orkesio.ErrStreamClosed) {
			break
		}
		if err != nil {
			t.Fatalf("Stream: %v", err)
		}
		if ev.Event.ID == "evt_custom" {
			seen++
		}
	}
	if seen != 1 {
		t.Fatalf("SSE seen = %d, want 1", seen)
	}
}

// TestSignWebhookAndMulti verifies single and multi-secret Standard Webhooks signing helpers.
func TestSignWebhookAndMulti(t *testing.T) {
	sec1 := orkesio.NewSecret("whsec_dGVzdHNlY3JldGtleTEyMzQ1Njc4OTAxMjM0NTY=")
	sec2 := orkesio.NewSecret("whsec_b3RoZXJzZWNyZXRrZXkxMjM0NTY3ODkwMTIzNDU=")
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	payload := []byte(`{"id":"evt_1","type":"message.received","created_at":"2027-01-01T12:00:00Z","inbox":{"id":"inb_1"},"data":{}}`)

	h1 := orkesiotest.SignWebhook(payload, "evt_1", now, sec1)
	if err := orkesio.VerifyWebhook(payload, h1, sec1, orkesio.WithWebhookClock(func() time.Time { return now })); err != nil {
		t.Fatalf("VerifyWebhook single: %v", err)
	}

	hMulti := orkesiotest.SignWebhookMulti(payload, "evt_1", now, sec1, sec2)
	if err := orkesio.VerifyWebhook(payload, hMulti, sec2, orkesio.WithWebhookClock(func() time.Time { return now })); err != nil {
		t.Fatalf("VerifyWebhook multi: %v", err)
	}

	// Non-base64 secret exercises the raw-byte key fallback in SignWebhook.
	rawSec := orkesio.NewSecret("not-base64!!!")
	hRaw := orkesiotest.SignWebhook(payload, "evt_raw", now, rawSec)
	if hRaw.Get("Webhook-Signature") == "" {
		t.Fatal("SignWebhook with raw secret produced empty signature")
	}
}

// TestServerAdditionalRoutes exercises additional stub routes and path helpers
// in orkesiotest.Server.
func TestServerAdditionalRoutes(t *testing.T) {
	srv := orkesiotest.NewServer(t)
	hc := &http.Client{}

	routes := []struct {
		method string
		path   string
		want   int
	}{
		{http.MethodGet, "/chats/count", http.StatusOK},
		{http.MethodGet, "/campaigns/stats", http.StatusOK},
		{http.MethodPatch, "/chats/1/2", http.StatusNotFound},
		{http.MethodPatch, "/unknown/123", http.StatusNotFound},
	}
	for _, tc := range routes {
		req, err := http.NewRequestWithContext(context.Background(), tc.method, srv.URL()+tc.path, nil)
		if err != nil {
			t.Fatalf("build %s %s: %v", tc.method, tc.path, err)
		}
		req.Header.Set("token", orkesiotest.DefaultToken)
		req.Header.Set("inboxid", orkesiotest.DefaultInboxID)
		resp, err := hc.Do(req)
		if err != nil {
			t.Fatalf("%s %s: %v", tc.method, tc.path, err)
		}
		_ = resp.Body.Close()
		if resp.StatusCode != tc.want {
			t.Fatalf("%s %s status = %d, want %d", tc.method, tc.path, resp.StatusCode, tc.want)
		}
	}
}
