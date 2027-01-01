package mautictest_test

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/mautic"
	"github.com/promovaweb/go-sdk/connectors/mautic/mautictest"
)

// TestServerStrictChecks verifies auth, query credential rejection, method
// enforcement, JSON validation, FailNext, OAuth2 token grants, and webhooks.
func TestServerStrictChecks(t *testing.T) {
	srv := mautictest.NewServer()
	defer srv.Close()

	// Reject credentials in query string.
	resp, err := srv.Client()
	if err != nil {
		t.Fatalf("Client: %v", err)
	}
	_ = resp

	rawReq, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, srv.URL()+"/api/users/self?access_token=bad", nil)
	httpResp, err := http.DefaultClient.Do(rawReq)
	if err != nil {
		t.Fatalf("query token request: %v", err)
	}
	_ = httpResp.Body.Close()
	if httpResp.StatusCode != http.StatusBadRequest {
		t.Fatalf("query token status = %d, want 400", httpResp.StatusCode)
	}

	// Reject missing / malformed auth.
	unauthReq, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, srv.URL()+"/api/users/self", nil)
	httpResp, _ = http.DefaultClient.Do(unauthReq)
	_ = httpResp.Body.Close()
	if httpResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("unauth status = %d, want 401", httpResp.StatusCode)
	}

	badBasicReq, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, srv.URL()+"/api/users/self", nil)
	badBasicReq.Header.Set("Authorization", "Basic !!!not-base64!!!")
	httpResp, _ = http.DefaultClient.Do(badBasicReq)
	_ = httpResp.Body.Close()
	if httpResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("bad basic status = %d, want 401", httpResp.StatusCode)
	}

	// Bearer token accepted.
	bearerClient, err := mautic.NewClient(
		mautic.WithBaseURL(srv.URL()),
		mautic.WithAuth(mautic.BearerAuth(mautic.NewSecret("test-access-token"))),
	)
	if err != nil {
		t.Fatalf("bearer client: %v", err)
	}
	u, meta, err := bearerClient.Users.Self(context.Background())
	if err != nil || u.Username != "admin" || meta.ServerVersion != "7.3.0" {
		t.Fatalf("Users.Self = (%+v, %+v, %v)", u, meta, err)
	}

	// FailNext injects error once.
	srv.FailNext(http.StatusServiceUnavailable)
	client, _ := srv.Client(mautic.WithRetry(mautic.NoRetry()))
	_, _, err = client.Users.Self(context.Background())
	if !errors.Is(err, mautic.ErrServer) {
		t.Fatalf("FailNext err = %v, want ErrServer", err)
	}

	// Unknown route returns 404.
	req404, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, srv.URL()+"/api/does-not-exist", nil)
	req404.Header.Set("Authorization", "Bearer test-access-token")
	httpResp, _ = http.DefaultClient.Do(req404)
	_ = httpResp.Body.Close()
	if httpResp.StatusCode != http.StatusNotFound {
		t.Fatalf("404 status = %d, want 404", httpResp.StatusCode)
	}

	// Non-numeric ID on standard entity returns 404.
	reqBadID, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, srv.URL()+"/api/contacts/not-an-id", nil)
	reqBadID.Header.Set("Authorization", "Bearer test-access-token")
	httpResp, _ = http.DefaultClient.Do(reqBadID)
	_ = httpResp.Body.Close()
	if httpResp.StatusCode != http.StatusNotFound {
		t.Fatalf("bad id status = %d, want 404", httpResp.StatusCode)
	}

	// Unknown custom subroute on contacts/files/forms/campaigns/standard.
	for _, tc := range []struct {
		method string
		path   string
		body   string
	}{
		{http.MethodGet, "/api/contacts/1/unknown", ""},
		{http.MethodPost, "/api/contacts/new", "{bad json"},
		{http.MethodPost, "/api/contacts/batch/new", "{not array"},
		{http.MethodPut, "/api/contacts/batch/edit", "{not array"},
		{http.MethodDelete, "/api/contacts/batch/delete", ""},
		{http.MethodPut, "/api/contacts/1/edit", "{bad"},
		{http.MethodPost, "/api/contacts/1/utm/add", "{bad"},
		{http.MethodPost, "/api/segments/1/contacts/add", "{bad"},
		{http.MethodPost, "/api/companies/batch/addcontacts", "{bad"},
		{http.MethodPost, "/api/users/1/permissioncheck", "{bad"},
		{http.MethodPut, "/api/campaigns/events/1/contact/1/edit", "{bad"},
		{http.MethodDelete, "/api/forms/1/fields/delete", ""},
		{http.MethodDelete, "/api/forms/1/actions/delete", ""},
		{http.MethodDelete, "/api/points/triggers/1/events/delete", ""},
		{http.MethodPost, "/api/campaigns/import", "not-multipart"},
		{http.MethodPost, "/api/themes/new", "not-multipart"},
		{http.MethodPost, "/api/files/images/new", "not-multipart"},
		{http.MethodGet, "/api/files/invalid-dir", ""},
		{http.MethodPut, "/api/files/images/new", ""},
		{http.MethodGet, "/api/contacts/1/edit", ""},
		{http.MethodGet, "/oauth/v2/token", ""},
	} {
		req, _ := http.NewRequestWithContext(context.Background(), tc.method, srv.URL()+tc.path, strings.NewReader(tc.body))
		req.Header.Set("Authorization", "Bearer test-access-token")
		r, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("%s %s: %v", tc.method, tc.path, err)
		}
		_ = r.Body.Close()
		if r.StatusCode < 400 {
			t.Fatalf("%s %s status = %d, want >= 400", tc.method, tc.path, r.StatusCode)
		}
	}

	// Malformed multipart on /api/files/images/new.
	badMP, _ := http.NewRequestWithContext(context.Background(), http.MethodPost, srv.URL()+"/api/files/images/new", bytes.NewBufferString("--boundary\r\nmalformed"))
	badMP.Header.Set("Authorization", "Bearer test-access-token")
	badMP.Header.Set("Content-Type", "multipart/form-data; boundary=boundary")
	r, _ := http.DefaultClient.Do(badMP)
	_ = r.Body.Close()
	if r.StatusCode != http.StatusBadRequest {
		t.Fatalf("malformed multipart status = %d, want 400", r.StatusCode)
	}

	// OAuth token endpoint: client_credentials, authorization_code, unsupported grant, malformed form.
	for _, tc := range []struct {
		body string
		want int
	}{
		{url.Values{"grant_type": {"client_credentials"}}.Encode(), http.StatusOK},
		{url.Values{"grant_type": {"authorization_code"}}.Encode(), http.StatusOK},
		{url.Values{"grant_type": {"invalid"}}.Encode(), http.StatusBadRequest},
		{"%zz", http.StatusBadRequest},
	} {
		req, _ := http.NewRequestWithContext(context.Background(), http.MethodPost, srv.URL()+"/oauth/v2/token", strings.NewReader(tc.body))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("oauth %q: %v", tc.body, err)
		}
		_ = resp.Body.Close()
		if resp.StatusCode != tc.want {
			t.Fatalf("oauth %q status = %d, want %d", tc.body, resp.StatusCode, tc.want)
		}
	}

	if len(srv.Requests()) == 0 {
		t.Fatal("expected recorded requests")
	}

	// Webhook signing helper.
	payload := []byte(`{"mautic.lead_post_save_new":[{"contact":{"id":1}}],"timestamp":"2027-01-01T12:00:00+00:00"}`)
	sec := mautic.NewSecret("whsec-123")
	hdr := mautictest.WebhookHeaders(payload, sec, srv.URL())
	if err := mautic.VerifyWebhook(payload, hdr, sec); err != nil {
		t.Fatalf("VerifyWebhook: %v", err)
	}
}
