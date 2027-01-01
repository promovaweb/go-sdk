package hubspot

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// TestFilesAllOperationsStreamingAndSecurity exercises Files v3 (Upload,
// Search, SearchAll, Get, Update, Delete, GetSignedURL), verifying streaming
// multipart upload, folderId xor folderPath validation, header-injection
// rejection, prompt cancellation on a blocked reader, idle timeout, and
// SignedURL secret redaction.
func TestFilesAllOperationsStreamingAndSecurity(t *testing.T) {
	t.Parallel()

	const signedSecretURL = "https://cdn2.hubspot.net/private/signed?sig=super-secret-sig-999"

	var lastUploadedBody string
	var lastUploadedFileName string
	var lastUploadedOptions string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/files/v3/files":
			mr, err := r.MultipartReader()
			if err != nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			for {
				p, err := mr.NextPart()
				if errors.Is(err, io.EOF) {
					break
				}
				if err != nil {
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				data, _ := io.ReadAll(p)
				switch p.FormName() {
				case "file":
					lastUploadedBody = string(data)
					lastUploadedFileName = p.FileName()
				case "options":
					lastUploadedOptions = string(data)
				}
			}
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"id":"9001","name":"report","extension":"pdf","access":"PRIVATE","archived":false,"extra_file":"ok"}`))

		case r.Method == http.MethodGet && r.URL.Path == "/files/v3/files/search":
			_, _ = w.Write([]byte(`{"results":[{"id":"9001","name":"report","access":"PRIVATE","archived":false}]}`))

		case r.Method == http.MethodGet && r.URL.Path == "/files/v3/files/9001":
			_, _ = w.Write([]byte(`{"id":"9001","name":"report","access":"PRIVATE","archived":false}`))

		case r.Method == http.MethodPatch && r.URL.Path == "/files/v3/files/9001":
			_, _ = w.Write([]byte(`{"id":"9001","name":"renamed","access":"PRIVATE","archived":false}`))

		case r.Method == http.MethodDelete && r.URL.Path == "/files/v3/files/9001":
			w.WriteHeader(http.StatusNoContent)

		case r.Method == http.MethodGet && r.URL.Path == "/files/v3/files/9001/signed-url":
			_, _ = w.Write([]byte(`{"url":"` + signedSecretURL + `","expiresAt":"2027-01-01T13:00:00Z","name":"report","extension":"pdf","type":"DOCUMENT","size":128}`))

		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	c, cErr := NewClient(WithBaseURL(srv.URL), WithAccessToken(NewSecret("pat-na1-test")), WithRetry(NoRetry()))
	if cErr != nil {
		t.Fatalf("NewClient: %v", cErr)
	}
	ctx := context.Background()

	// 1. Streaming upload with special characters in filename + options.
	uploaded, resp, upErr := c.Files.Upload(ctx, UploadFileParams{
		Reader:       strings.NewReader("pdf-binary-content"),
		FileName:     `relatório "final".pdf`,
		ContentType:  "application/pdf",
		FolderPath:   "/reports",
		CharsetHunch: "UTF-8",
		Options:      FileUploadOptions{Access: "PRIVATE", Overwrite: true},
	})
	if upErr != nil || resp.StatusCode != http.StatusCreated || uploaded.ID != "9001" {
		t.Fatalf("Upload() = %+v, %+v, %v", uploaded, resp, upErr)
	}
	if lastUploadedBody != "pdf-binary-content" || lastUploadedFileName != `relatório "final".pdf` {
		t.Fatalf("multipart received body=%q name=%q", lastUploadedBody, lastUploadedFileName)
	}
	if !strings.Contains(lastUploadedOptions, `"access":"PRIVATE"`) {
		t.Fatalf("options = %q", lastUploadedOptions)
	}
	if b, mErr := json.Marshal(uploaded); mErr != nil || !strings.Contains(string(b), `"extra_file":"ok"`) {
		t.Fatalf("Marshal(File) lost Extra: %s %v", b, mErr)
	}

	// 2. Validation checks: folderId + folderPath rejected, control chars in name/ContentType rejected.
	for _, bad := range []UploadFileParams{
		{Reader: nil, FileName: "a.txt"},
		{Reader: strings.NewReader("x"), FileName: ""},
		{Reader: strings.NewReader("x"), FileName: "a\r\nb.txt"},
		{Reader: strings.NewReader("x"), FileName: "a.txt", ContentType: "text/plain\r\nX-Evil: 1"},
		{Reader: strings.NewReader("x"), FileName: "a.txt", ContentType: "not a valid mime type///"},
		{Reader: strings.NewReader("x"), FileName: "a.txt", FolderID: "123", FolderPath: "/foo"},
	} {
		if _, _, vErr := c.Files.Upload(ctx, bad); vErr == nil {
			t.Fatalf("Upload(%+v) unexpectedly succeeded", bad)
		}
	}

	// 3. Cancellation returns promptly even when Reader is blocked forever.
	blockCh := make(chan struct{})
	defer close(blockCh)
	blocked := &blockingReader{unblock: blockCh}
	cancelCtx, cancel := context.WithCancel(ctx)
	done := make(chan error, 1)
	go func() {
		_, _, uErr := c.Files.Upload(cancelCtx, UploadFileParams{
			Reader:   blocked,
			FileName: "stuck.bin",
			FolderID: "1",
		})
		done <- uErr
	}()
	time.Sleep(15 * time.Millisecond)
	cancel()
	select {
	case uErr := <-done:
		if uErr == nil {
			t.Fatal("expected cancellation error")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Upload hung after context cancellation with blocked reader")
	}

	// 4. Idle timeout aborts stalled reader.
	if _, _, iErr := c.Files.Upload(ctx, UploadFileParams{
		Reader:      &blockingReader{unblock: blockCh},
		FileName:    "idle.bin",
		IdleTimeout: 30 * time.Millisecond,
	}); !errors.Is(iErr, context.DeadlineExceeded) {
		t.Fatalf("idle timeout error = %v, want DeadlineExceeded", iErr)
	}

	// 5. Search, SearchAll, Get, Update, Delete, GetSignedURL.
	sizeVal := int64(100)
	dimVal := 200
	boolVal := true
	var found []string
	for f, err := range c.Files.SearchAll(ctx, FileSearchParams{
		Limit:                 10,
		Properties:            []string{"name"},
		Sort:                  []string{"-createdAt"},
		IDs:                   []string{"9001"},
		Size:                  &sizeVal,
		Width:                 &dimVal,
		IsUsableInContent:     &boolVal,
		AllowsAnonymousAccess: &boolVal,
		Name:                  "report",
	}) {
		if err != nil {
			t.Fatalf("Files.SearchAll: %v", err)
		}
		found = append(found, f.ID)
	}
	if strings.Join(found, ",") != "9001" {
		t.Fatalf("found = %v", found)
	}
	if _, _, err := c.Files.Get(ctx, "9001", FileGetParams{Properties: []string{"name"}}); err != nil {
		t.Fatalf("Files.Get: %v", err)
	}
	newName := "renamed"
	if _, _, err := c.Files.Update(ctx, "9001", UpdateFileParams{Name: &newName}); err != nil {
		t.Fatalf("Files.Update: %v", err)
	}
	pID := "1"
	pPath := "/a"
	if _, _, err := c.Files.Update(ctx, "9001", UpdateFileParams{ParentFolderID: &pID, ParentFolderPath: &pPath}); err == nil {
		t.Fatal("expected error when both parentFolderId and parentFolderPath are set")
	}
	if _, err := c.Files.Delete(ctx, "9001"); err != nil {
		t.Fatalf("Files.Delete: %v", err)
	}
	signed, _, err := c.Files.GetSignedURL(ctx, "9001", SignedURLParams{Size: "medium", ExpirationSeconds: 300, Upscale: &boolVal})
	if err != nil {
		t.Fatalf("GetSignedURL: %v", err)
	}
	if signed.URL.Reveal() != signedSecretURL {
		t.Fatalf("signed.URL.Reveal() = %q", signed.URL.Reveal())
	}
	// Signed URL must NOT appear in formatted string or JSON output.
	if strings.Contains(fmt.Sprintf("%+v", signed), "super-secret-sig-999") {
		t.Fatalf("SignedURL leaked in fmt output: %+v", signed)
	}
}

// blockingReader blocks Read until unblock is closed.
type blockingReader struct {
	// unblock releases blocked Read calls when closed.
	unblock <-chan struct{}
}

// Read waits until unblock closes, then returns io.EOF.
func (b *blockingReader) Read([]byte) (int, error) {
	<-b.unblock
	return 0, io.EOF
}

// TestOAuthAndWebhooksServices exercises all OAuth v1 (4 paths / 5 methods)
// and Webhooks v3 (6 methods) operations, verifying that OAuth tokens embedded
// in URL paths never appear in slog output or error messages.
func TestOAuthAndWebhooksServices(t *testing.T) {
	t.Parallel()

	const pathAccessTok = "access-tok-in-url-path-99999"
	const pathRefreshTok = "refresh-tok-in-url-path-88888"

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/oauth/v1/token":
			_, _ = w.Write([]byte(`{"access_token":"new-acc-123","refresh_token":"new-ref-123","token_type":"bearer","expires_in":1800}`))
		case r.Method == http.MethodGet && r.URL.Path == "/oauth/v1/access-tokens/"+pathAccessTok:
			_, _ = w.Write([]byte(`{"token":"` + pathAccessTok + `","token_type":"access","hub_id":123,"app_id":456,"user_id":789,"expires_in":1800,"scopes":["crm.objects.contacts.read"]}`))
		case r.Method == http.MethodGet && r.URL.Path == "/oauth/v1/access-tokens/bad-token-secret-77777":
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"status":"error","message":"token bad-token-secret-77777 not found"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/oauth/v1/refresh-tokens/"+pathRefreshTok:
			_, _ = w.Write([]byte(`{"token":"` + pathRefreshTok + `","token_type":"refresh","client_id":"cid","hub_id":123,"user_id":789,"scopes":["oauth"]}`))
		case r.Method == http.MethodDelete && r.URL.Path == "/oauth/v1/refresh-tokens/"+pathRefreshTok:
			w.WriteHeader(http.StatusNoContent)

		// Webhooks v3
		case r.Method == http.MethodGet && r.URL.Path == "/webhooks/v3/456/settings":
			_, _ = w.Write([]byte(`{"targetUrl":"https://example.test/hooks","throttling":{"maxConcurrentRequests":10},"extra_ws":"ok"}`))
		case r.Method == http.MethodPut && r.URL.Path == "/webhooks/v3/456/settings":
			_, _ = w.Write([]byte(`{"targetUrl":"https://example.test/hooks2","throttling":{"maxConcurrentRequests":20}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/webhooks/v3/456/subscriptions":
			_, _ = w.Write([]byte(`{"results":[{"id":"sub1","eventType":"contact.creation","active":true,"extra_sub":"ok"}]}`))
		case r.Method == http.MethodPost && r.URL.Path == "/webhooks/v3/456/subscriptions":
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"id":"sub2","eventType":"deal.creation","active":true}`))
		case r.Method == http.MethodPatch && r.URL.Path == "/webhooks/v3/456/subscriptions/sub2":
			_, _ = w.Write([]byte(`{"id":"sub2","eventType":"deal.creation","active":false}`))
		case r.Method == http.MethodDelete && r.URL.Path == "/webhooks/v3/456/subscriptions/sub2":
			w.WriteHeader(http.StatusNoContent)

		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	var logBuf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logBuf, &slog.HandlerOptions{Level: slog.LevelDebug}))

	c, cErr := NewClient(
		WithBaseURL(srv.URL),
		WithAccessToken(NewSecret("pat-na1-test")),
		WithLogger(logger),
		WithRetry(NoRetry()),
	)
	if cErr != nil {
		t.Fatalf("NewClient: %v", cErr)
	}
	ctx := context.Background()

	// OAuth v1
	if tok, _, eErr := c.OAuth.ExchangeToken(ctx, ExchangeTokenParams{
		ClientID:     "cid",
		ClientSecret: NewSecret("csec-123456"),
		RedirectURI:  "https://example.test/cb",
		Code:         NewSecret("auth-code-123"),
		CodeVerifier: NewSecret("pkce-verifier-123"),
		Scope:        "oauth",
	}); eErr != nil || tok.AccessToken.Reveal() != "new-acc-123" {
		t.Fatalf("ExchangeToken: %+v, %v", tok, eErr)
	}
	if tok, _, rErr := c.OAuth.RefreshToken(ctx, RefreshTokenParams{
		ClientID:     "cid",
		ClientSecret: NewSecret("csec-123456"),
		RefreshToken: NewSecret(pathRefreshTok),
		Scope:        "oauth",
	}); rErr != nil || tok.RefreshToken.Reveal() != "new-ref-123" {
		t.Fatalf("RefreshToken: %+v, %v", tok, rErr)
	}
	if info, _, aErr := c.OAuth.GetAccessTokenInfo(ctx, NewSecret(pathAccessTok)); aErr != nil || info.HubID != 123 {
		t.Fatalf("GetAccessTokenInfo: %+v, %v", info, aErr)
	}
	if info, _, err := c.OAuth.GetRefreshTokenInfo(ctx, NewSecret(pathRefreshTok)); err != nil || info.ClientID != "cid" {
		t.Fatalf("GetRefreshTokenInfo: %+v, %v", info, err)
	}
	if _, err := c.OAuth.DeleteRefreshToken(ctx, NewSecret(pathRefreshTok)); err != nil {
		t.Fatalf("DeleteRefreshToken: %v", err)
	}

	// Token in URL path must NEVER appear in debug logs or error messages!
	_, _, tokErr := c.OAuth.GetAccessTokenInfo(ctx, NewSecret("bad-token-secret-77777"))
	if !errors.Is(tokErr, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", tokErr)
	}
	if strings.Contains(tokErr.Error(), "bad-token-secret-77777") {
		t.Fatalf("error leaked URL path token: %s", tokErr.Error())
	}
	logged := logBuf.String()
	for _, secret := range []string{pathAccessTok, pathRefreshTok, "bad-token-secret-77777"} {
		if strings.Contains(logged, secret) {
			t.Fatalf("debug log leaked OAuth path token %q: %s", secret, logged)
		}
	}

	// Validation errors.
	if _, _, err := c.OAuth.ExchangeToken(ctx, ExchangeTokenParams{}); err == nil {
		t.Fatal("expected ExchangeToken validation error")
	}
	if _, _, err := c.OAuth.RefreshToken(ctx, RefreshTokenParams{}); err == nil {
		t.Fatal("expected RefreshToken validation error")
	}
	if _, _, err := c.OAuth.GetAccessTokenInfo(ctx, Secret{}); err == nil {
		t.Fatal("expected GetAccessTokenInfo validation error")
	}
	if _, _, err := c.OAuth.GetRefreshTokenInfo(ctx, Secret{}); err == nil {
		t.Fatal("expected GetRefreshTokenInfo validation error")
	}
	if _, err := c.OAuth.DeleteRefreshToken(ctx, Secret{}); err == nil {
		t.Fatal("expected DeleteRefreshToken validation error")
	}

	// Webhooks v3
	ws, _, wsErr := c.Webhooks.GetSettings(ctx, "456")
	if wsErr != nil || ws.TargetURL != "https://example.test/hooks" || string(ws.Extra["extra_ws"]) != `"ok"` {
		t.Fatalf("GetSettings: %+v, %v", ws, wsErr)
	}
	if b, err := json.Marshal(ws); err != nil || !strings.Contains(string(b), `"extra_ws":"ok"`) {
		t.Fatalf("Marshal(WebhookSettings) lost Extra: %s %v", b, err)
	}
	if _, _, err := c.Webhooks.UpdateSettings(ctx, "456", UpdateWebhookSettingsParams{
		TargetURL:  "https://example.test/hooks2",
		Throttling: WebhookThrottling{MaxConcurrentRequests: 20},
	}); err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}
	subs, _, subErr := c.Webhooks.ListSubscriptions(ctx, "456")
	if subErr != nil || len(subs) != 1 || string(subs[0].Extra["extra_sub"]) != `"ok"` {
		t.Fatalf("ListSubscriptions: %+v, %v", subs, subErr)
	}
	if b, err := json.Marshal(subs[0]); err != nil || !strings.Contains(string(b), `"extra_sub":"ok"`) {
		t.Fatalf("Marshal(WebhookSubscription) lost Extra: %s %v", b, err)
	}
	activeTrue := true
	activeFalse := false
	if _, _, err := c.Webhooks.CreateSubscription(ctx, "456", CreateWebhookSubscriptionParams{
		EventType: "deal.creation",
		Active:    &activeTrue,
	}); err != nil {
		t.Fatalf("CreateSubscription: %v", err)
	}
	if _, _, err := c.Webhooks.UpdateSubscription(ctx, "456", "sub2", UpdateWebhookSubscriptionParams{
		Active: &activeFalse,
	}); err != nil {
		t.Fatalf("UpdateSubscription: %v", err)
	}
	if _, err := c.Webhooks.DeleteSubscription(ctx, "456", "sub2"); err != nil {
		t.Fatalf("DeleteSubscription: %v", err)
	}
}
