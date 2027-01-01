package composiotest_test

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
	"github.com/promovaweb/go-sdk/connectors/composio/composiotest"
)

// TestServerBuiltInRoutes verifies tool execution, API key enforcement,
// rate-limit headers, request recording, custom overrides, and presigned upload
// header enforcement on [composiotest.Server].
func TestServerBuiltInRoutes(t *testing.T) {
	t.Parallel()

	apiKey := composio.NewSecret("ak_test_project_123456")
	orgKey := composio.NewSecret("ok_test_org_123456")
	userKey := composio.NewSecret("uk_test_user_123456")

	srv := composiotest.NewServer(t,
		nil,
		composiotest.WithAPIKey(apiKey),
		composiotest.WithOrgAPIKey(orgKey),
		composiotest.WithUserAPIKey(userKey),
		composiotest.WithRateLimit(2000, 1999, 60*time.Second),
	)

	srv.HandleTool("DEMO_ACTION", func(slug string, req composio.ToolExecuteRequest) composio.ToolExecuteResponse {
		return composio.ToolExecuteResponse{
			Successful: true,
			LogID:      "log_1",
			Data:       json.RawMessage(`{"slug":"` + slug + `","user":"` + req.UserID + `"}`),
		}
	})

	client := srv.Client()
	res, resp, err := client.Tools.Execute(t.Context(), "DEMO_ACTION", composio.ToolExecuteRequest{
		UserID: "u_1",
	})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if !res.Successful || res.LogID != "log_1" {
		t.Fatalf("Execute() = %+v, want successful log_1", res)
	}
	if resp.RateLimit.Limit != 2000 || resp.RateLimit.Remaining != 1999 {
		t.Fatalf("RateLimit = %+v, want 2000/1999", resp.RateLimit)
	}
	if len(srv.Requests()) != 1 {
		t.Fatalf("Requests() len = %d, want 1", len(srv.Requests()))
	}
	srv.ResetRequests()
	if len(srv.Requests()) != 0 {
		t.Fatalf("ResetRequests() left %d requests", len(srv.Requests()))
	}

	// Unregistered tool returns 404.
	_, _, err = client.Tools.Execute(t.Context(), "UNKNOWN_TOOL", composio.ToolExecuteRequest{})
	if !errors.Is(err, composio.ErrNotFound) {
		t.Fatalf("unknown tool error = %v, want ErrNotFound", err)
	}

	// Unknown route returns 404.
	_, _, err = client.Tools.Enum(t.Context())
	if !errors.Is(err, composio.ErrNotFound) {
		t.Fatalf("unknown route error = %v, want ErrNotFound", err)
	}

	// Wrong API key returns 401.
	badClient, err := composio.NewClient(
		composio.WithBaseURL(srv.URL()),
		composio.WithAPIKey(composio.NewSecret("ak_wrong_key_123456")),
		composio.WithRetry(composio.NoRetry()),
	)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	_, _, err = badClient.Tools.Execute(t.Context(), "DEMO_ACTION", composio.ToolExecuteRequest{})
	if !errors.Is(err, composio.ErrUnauthorized) {
		t.Fatalf("wrong key error = %v, want ErrUnauthorized", err)
	}

	// Invalid JSON on tool execute returns 400.
	httpReq, err := http.NewRequestWithContext(t.Context(), http.MethodPost, srv.URL()+"/api/v3.1/tools/execute/DEMO_ACTION", strings.NewReader("{bad"))
	if err != nil {
		t.Fatalf("NewRequest error = %v", err)
	}
	httpReq.Header.Set(composio.HeaderAPIKey, apiKey.Reveal())
	httpResp, err := http.DefaultClient.Do(httpReq)
	if err != nil {
		t.Fatalf("Do error = %v", err)
	}
	_ = httpResp.Body.Close()
	if httpResp.StatusCode != http.StatusBadRequest {
		t.Fatalf("invalid json status = %d, want 400", httpResp.StatusCode)
	}

	// Presigned upload succeeds without API key headers and records bytes.
	presigned := srv.PresignedURL("doc.pdf")
	upResp, err := client.Files.PutPresigned(t.Context(), presigned, bytes.NewReader([]byte("pdf-bytes")), &composio.PutPresignedOptions{
		ContentType: "application/pdf",
	})
	if err != nil || upResp.StatusCode != http.StatusOK {
		t.Fatalf("PutPresigned() = %+v, %v, want 200", upResp, err)
	}
	gotBytes, ok := srv.Uploaded("doc.pdf")
	if !ok || string(gotBytes) != "pdf-bytes" {
		t.Fatalf("Uploaded() = %q, %v, want pdf-bytes", gotBytes, ok)
	}

	// Presigned upload rejects any API key header if sent manually.
	badPut, err := http.NewRequestWithContext(t.Context(), http.MethodPut, presigned, strings.NewReader("x"))
	if err != nil {
		t.Fatalf("NewRequest error = %v", err)
	}
	badPut.Header.Set(composio.HeaderAPIKey, apiKey.Reveal())
	badPutResp, err := http.DefaultClient.Do(badPut)
	if err != nil {
		t.Fatalf("Do error = %v", err)
	}
	_ = badPutResp.Body.Close()
	if badPutResp.StatusCode != http.StatusBadRequest {
		t.Fatalf("presigned with key status = %d, want 400", badPutResp.StatusCode)
	}

	// Custom override via HandleFunc and WriteErrors.
	srv.HandleFunc("GET /api/v3.1/tools/enum", func(w http.ResponseWriter, _ *http.Request) {
		composiotest.WriteErrors(w, http.StatusUnprocessableEntity, composio.ErrorItem{
			Code:        "invalid_filter",
			Description: "bad query",
			Field:       "toolkit",
		})
	})
	_, _, err = client.Tools.Enum(t.Context())
	apiErr, ok := errors.AsType[*composio.APIError](err)
	if !ok || len(apiErr.Errors) != 1 || apiErr.Errors[0].Code != "invalid_filter" {
		t.Fatalf("HandleFunc error = %v, want invalid_filter ErrorItem", err)
	}
}

// TestSignWebhook verifies Standard Webhooks header generation with both raw
// and whsec_ base64 secrets.
func TestSignWebhook(t *testing.T) {
	t.Parallel()

	rawKey := []byte("0123456789abcdef0123456789abcdef")
	whsec := composio.NewSecret("whsec_" + base64.StdEncoding.EncodeToString(rawKey))
	payload := []byte(`{"id":"evt_1","type":"composio.trigger.message","data":{"ok":true}}`)
	now := time.Unix(1700000000, 0)

	hdr := composiotest.SignWebhook("msg_1", payload, whsec, now)
	if err := composio.VerifyWebhook(payload, hdr, whsec, composio.WithWebhookClock(func() time.Time { return now })); err != nil {
		t.Fatalf("VerifyWebhook(whsec) error = %v", err)
	}

	// Default msgID and zero timestamp.
	plain := composio.NewSecret("plain_webhook_secret_123")
	hdr2 := composiotest.SignWebhook("", payload, plain, time.Time{})
	if err := composio.VerifyWebhook(payload, hdr2, plain); err != nil {
		t.Fatalf("VerifyWebhook(plain) error = %v", err)
	}
	if hdr2.Get(composio.WebhookHeaderID) == "" {
		t.Fatal("expected default webhook-id header")
	}
	_ = url.Values{}
}

// fatalCaptureTB wraps [testing.TB] to capture Fatalf without aborting the test.
type fatalCaptureTB struct {
	// TB is the embedded real testing.TB.
	testing.TB
	// failed records whether Fatalf was called.
	failed bool
}

// Fatalf records the call instead of calling runtime.Goexit.
func (f *fatalCaptureTB) Fatalf(string, ...any) {
	f.failed = true
}

// TestServerClientInvalidOptionFatals covers the error branch of [Server.Client].
func TestServerClientInvalidOptionFatals(t *testing.T) {
	t.Parallel()

	ftb := &fatalCaptureTB{TB: t}
	srv := composiotest.NewServer(ftb)
	_ = srv.Client(composio.WithTimeout(0))
	if !ftb.failed {
		t.Fatal("expected Server.Client with invalid option to call Fatalf")
	}
}
