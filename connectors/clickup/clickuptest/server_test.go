package clickuptest_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	clickup "github.com/promovaweb/go-sdk/connectors/clickup"
	"github.com/promovaweb/go-sdk/connectors/clickup/clickuptest"
)

// TestServerStrictContract verifies that clickuptest.Server enforces auth,
// documented routes, HTTP methods, JSON and multipart payloads, overrides, and
// request recording.
func TestServerStrictContract(t *testing.T) {
	t.Parallel()

	srv := clickuptest.NewServer(t)

	// 1. Personal token succeeds on v2 and v3.
	personalClient := srv.Client(t)
	if _, resp, err := personalClient.Workspaces.List(context.Background()); err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("Workspaces.List personal token: resp=%+v err=%v", resp, err)
	}
	if _, resp, err := personalClient.Docs.Search(context.Background(), "ws1", nil); err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("Docs.Search personal token: resp=%+v err=%v", resp, err)
	}

	// 2. OAuth Bearer token succeeds.
	oauthClient, err := clickup.NewClient(
		clickup.WithBaseURL(srv.URL()),
		clickup.WithOAuthToken(clickup.NewSecret(clickuptest.DefaultOAuthToken)),
		clickup.WithRetry(clickup.NoRetry()),
	)
	if err != nil {
		t.Fatalf("NewClient oauth: %v", err)
	}
	if _, _, callErr := oauthClient.Workspaces.List(context.Background()); callErr != nil {
		t.Fatalf("Workspaces.List oauth token: %v", callErr)
	}

	// 3. Missing or invalid auth fails with 401 on v2 and v3.
	unauthClient, err := clickup.NewClient(
		clickup.WithBaseURL(srv.URL()),
		clickup.WithRetry(clickup.NoRetry()),
	)
	if err != nil {
		t.Fatalf("NewClient unauth: %v", err)
	}
	if _, _, callErr := unauthClient.Workspaces.List(context.Background()); !errors.Is(callErr, clickup.ErrUnauthorized) {
		t.Fatalf("expected ErrUnauthorized on v2, got %v", callErr)
	}
	if _, _, callErr := unauthClient.Docs.Search(context.Background(), "ws1", nil); !errors.Is(callErr, clickup.ErrUnauthorized) {
		t.Fatalf("expected ErrUnauthorized on v3, got %v", callErr)
	}

	badAuthClient, err := clickup.NewClient(
		clickup.WithBaseURL(srv.URL()),
		clickup.WithPersonalToken(clickup.NewSecret("pk_wrong_token_999")),
		clickup.WithRetry(clickup.NoRetry()),
	)
	if err != nil {
		t.Fatalf("NewClient bad auth: %v", err)
	}
	if _, _, callErr := badAuthClient.Workspaces.List(context.Background()); !errors.Is(callErr, clickup.ErrUnauthorized) {
		t.Fatalf("expected ErrUnauthorized for wrong token, got %v", callErr)
	}

	// 4. Undocumented path returns 404; wrong method on documented path returns 405.
	hc := &http.Client{}
	req404, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, srv.URL()+"/api/v2/does_not_exist", nil)
	req404.Header.Set("Authorization", clickuptest.DefaultPersonalToken)
	resp404, err := hc.Do(req404)
	if err != nil {
		t.Fatalf("GET 404: %v", err)
	}
	_ = resp404.Body.Close()
	if resp404.StatusCode != http.StatusNotFound {
		t.Fatalf("got %d, want 404", resp404.StatusCode)
	}

	reqRoot, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, srv.URL()+"/", nil)
	respRoot, err := hc.Do(reqRoot)
	if err != nil {
		t.Fatalf("GET /: %v", err)
	}
	_ = respRoot.Body.Close()
	if respRoot.StatusCode != http.StatusNotFound {
		t.Fatalf("GET / got %d, want 404", respRoot.StatusCode)
	}

	req405, _ := http.NewRequestWithContext(context.Background(), http.MethodDelete, srv.URL()+"/api/v2/team", nil)
	req405.Header.Set("Authorization", clickuptest.DefaultPersonalToken)
	resp405, err := hc.Do(req405)
	if err != nil {
		t.Fatalf("DELETE /api/v2/team: %v", err)
	}
	_ = resp405.Body.Close()
	if resp405.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("got %d, want 405", resp405.StatusCode)
	}

	// 5. Invalid JSON Content-Type or malformed JSON body returns 400.
	reqBadCT, _ := http.NewRequestWithContext(context.Background(), http.MethodPost, srv.URL()+"/api/v2/team/1/space", strings.NewReader(`{"name":"a"}`))
	reqBadCT.Header.Set("Authorization", clickuptest.DefaultPersonalToken)
	reqBadCT.Header.Set("Content-Type", "text/plain")
	respBadCT, err := hc.Do(reqBadCT)
	if err != nil {
		t.Fatalf("POST bad CT: %v", err)
	}
	_ = respBadCT.Body.Close()
	if respBadCT.StatusCode != http.StatusBadRequest {
		t.Fatalf("bad CT got %d, want 400", respBadCT.StatusCode)
	}

	reqBadJSON, _ := http.NewRequestWithContext(context.Background(), http.MethodPost, srv.URL()+"/api/v2/team/1/space", strings.NewReader(`{not-json`))
	reqBadJSON.Header.Set("Authorization", clickuptest.DefaultPersonalToken)
	reqBadJSON.Header.Set("Content-Type", "application/json")
	respBadJSON, err := hc.Do(reqBadJSON)
	if err != nil {
		t.Fatalf("POST bad JSON: %v", err)
	}
	_ = respBadJSON.Body.Close()
	if respBadJSON.StatusCode != http.StatusBadRequest {
		t.Fatalf("bad JSON got %d, want 400", respBadJSON.StatusCode)
	}

	// 6. Multipart route rejects non-multipart Content-Type and malformed multipart body.
	reqBadMP, _ := http.NewRequestWithContext(context.Background(), http.MethodPost, srv.URL()+"/api/v2/task/t1/attachment", strings.NewReader(`{}`))
	reqBadMP.Header.Set("Authorization", clickuptest.DefaultPersonalToken)
	reqBadMP.Header.Set("Content-Type", "application/json")
	respBadMP, err := hc.Do(reqBadMP)
	if err != nil {
		t.Fatalf("POST bad MP CT: %v", err)
	}
	_ = respBadMP.Body.Close()
	if respBadMP.StatusCode != http.StatusBadRequest {
		t.Fatalf("bad MP CT got %d, want 400", respBadMP.StatusCode)
	}

	reqBadMPBody, _ := http.NewRequestWithContext(context.Background(), http.MethodPost, srv.URL()+"/api/v2/task/t1/attachment", strings.NewReader("garbage"))
	reqBadMPBody.Header.Set("Authorization", clickuptest.DefaultPersonalToken)
	reqBadMPBody.Header.Set("Content-Type", "multipart/form-data; boundary=missing")
	respBadMPBody, err := hc.Do(reqBadMPBody)
	if err != nil {
		t.Fatalf("POST bad MP body: %v", err)
	}
	_ = respBadMPBody.Body.Close()
	if respBadMPBody.StatusCode != http.StatusBadRequest {
		t.Fatalf("bad MP body got %d, want 400", respBadMPBody.StatusCode)
	}

	// 7. Custom Handle override and Requests() recording.
	srv.Handle(http.MethodGet, "/api/v2/user", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"user":{"id":42,"username":"alice"}}`)
	})
	u, _, err := personalClient.Auth.GetAuthorizedUser(context.Background())
	if err != nil || u.User.Username != "alice" {
		t.Fatalf("override GetAuthorizedUser: u=%+v err=%v", u, err)
	}
	if len(srv.Requests()) == 0 {
		t.Fatal("expected recorded requests")
	}

	// 8. SignWebhook produces a valid X-Signature verifiable by clickup.VerifyWebhook.
	secret := clickup.NewSecret("whsec_clickuptest_123456")
	payload := []byte(`{"event":"taskCreated","task_id":"abc"}`)
	hdr := clickuptest.SignWebhook(payload, secret)
	if err := clickup.VerifyWebhook(payload, hdr, secret); err != nil {
		t.Fatalf("VerifyWebhook(SignWebhook): %v", err)
	}
	if bytes.Equal(payload, nil) {
		t.Fatal("unreachable")
	}

	// 9. Server.Client calls tb.Fatalf on invalid options.
	ft := &fatalCatcher{TB: t}
	func() {
		defer func() { _ = recover() }()
		srv.Client(ft, clickup.WithTimeout(0))
	}()
	if !ft.failed {
		t.Fatal("expected Server.Client to call Fatalf on invalid option")
	}
}

// fatalCatcher intercepts testing.TB.Fatalf in unit tests via panic/recover.
type fatalCatcher struct {
	// TB is the embedded testing.TB implementation.
	testing.TB
	// failed records whether Fatalf was invoked.
	failed bool
}

// Fatalf marks failed and panics so the caller can recover without failing t.
func (f *fatalCatcher) Fatalf(_ string, _ ...any) {
	f.failed = true
	panic("fatalf intercepted")
}
