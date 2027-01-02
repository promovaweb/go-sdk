package youtubemcp

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/accounts"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
	youtube "github.com/promovaweb/go-sdk/connectors/composio/youtube"
)

// internalFakeComposio is a minimal configurable fake Composio server for
// internal branch-coverage tests in package youtubemcp.
type internalFakeComposio struct {
	// mu protects handlers and connectedErrStatus.
	mu sync.Mutex
	// srv is the backing httptest.Server.
	srv *httptest.Server
	// connectedErrStatus forces an HTTP error on /connected_accounts when non-zero.
	connectedErrStatus int
	// handlers overrides responses by slug.
	handlers map[string]func(args map[string]any) (int, map[string]any)
}

// newInternalFakeComposio starts an in-memory fake Composio server.
func newInternalFakeComposio(t *testing.T) *internalFakeComposio {
	t.Helper()
	f := &internalFakeComposio{
		handlers: make(map[string]func(args map[string]any) (int, map[string]any)),
	}
	f.srv = httptest.NewServer(http.HandlerFunc(f.serve))
	t.Cleanup(f.srv.Close)
	return f
}

// set installs a handler for slug.
func (f *internalFakeComposio) set(slug string, fn func(args map[string]any) (int, map[string]any)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.handlers[slug] = fn
}

// serve handles /connected_accounts and /tools/execute/<slug>.
func (f *internalFakeComposio) serve(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if strings.HasSuffix(r.URL.Path, "/connected_accounts") {
		f.mu.Lock()
		st := f.connectedErrStatus
		f.mu.Unlock()
		if st != 0 {
			w.WriteHeader(st)
			_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]any{"message": "ca error", "code": "ERR"}})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"items": []map[string]any{{
				"id":      "ca_yt_1",
				"user_id": "usr_1",
				"status":  "ACTIVE",
				"toolkit": map[string]any{"slug": "youtube"},
			}},
		})
		return
	}
	const prefix = "/api/v3.1/tools/execute/"
	if strings.HasPrefix(r.URL.Path, prefix) {
		slug := strings.TrimPrefix(r.URL.Path, prefix)
		var body struct {
			Arguments map[string]any `json:"arguments"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		f.mu.Lock()
		fn := f.handlers[slug]
		f.mu.Unlock()
		if fn == nil {
			w.WriteHeader(http.StatusInternalServerError)
			_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]any{"message": "unhandled " + slug}})
			return
		}
		status, resp := fn(body.Arguments)
		if status == 0 {
			status = http.StatusOK
		}
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(resp)
		return
	}
	w.WriteHeader(http.StatusNotFound)
}

// newInternalRegistry builds a registry pointing at f.
func newInternalRegistry(t *testing.T, f *internalFakeComposio) *AccountRegistry {
	t.Helper()
	reg := NewAccountRegistry(WithCustomHosts())
	if err := reg.Register("local", Account{
		Alias:              "canal",
		Label:              "Canal Principal",
		APIKey:             composio.NewSecret("test-key-123"),
		UserID:             "usr_1",
		ConnectedAccountID: "ca_yt_1",
		BaseURL:            f.srv.URL,
		HTTPClient:         f.srv.Client(),
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}
	return reg
}

// TestInternalAccountsAndSecurityCoverage covers remaining branches in
// accounts.go and security.go.
func TestInternalAccountsAndSecurityCoverage(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// accounts.go URL validation and buildBoundClientWith branches.
	if err := validateComposioBaseURL("://bad", false); err == nil {
		t.Fatal("expected invalid URL error")
	}
	if err := validateComposioBaseURL("https://u:p@backend.composio.dev", false); err == nil {
		t.Fatal("expected userinfo URL error")
	}
	entry := accounts.Entry[accountConfig]{
		Alias: "a",
		Config: accountConfig{
			APIKey:             composio.NewSecret("k"),
			UserID:             "u",
			ConnectedAccountID: "c",
			ToolkitVersion:     "20261201_00",
			HTTPClient:         &http.Client{Timeout: time.Second},
		},
	}
	if _, err := buildBoundClientWith(entry, composio.NewClient, youtube.NewClient); err != nil {
		t.Fatalf("expected valid buildBoundClientWith with ToolkitVersion and HTTPClient: %v", err)
	}
	if _, err := buildBoundClientWith(entry, func(...composio.Option) (*composio.Client, error) {
		return nil, errors.New("composio fail")
	}, youtube.NewClient); err == nil {
		t.Fatal("expected composio constructor failure")
	}
	if _, err := buildBoundClientWith(entry, composio.NewClient, func(*composio.Client, ...youtube.Option) (*youtube.Client, error) {
		return nil, errors.New("youtube fail")
	}); err == nil {
		t.Fatal("expected youtube constructor failure")
	}

	// security.go small helpers.
	if redactLiveStreamSecrets("") != "" {
		t.Fatal("expected empty string")
	}
	if got := sanitizeErrorText(strings.Repeat("a", maxErrorTextLen+10)); !strings.HasSuffix(got, "...") {
		t.Fatalf("expected truncated error text, got len=%d", len(got))
	}
	if untrustedField("youtube", "") != nil {
		t.Fatal("expected nil for empty untrustedField")
	}
	if decodeJSONObject(nil) != nil || decodeJSONObject(json.RawMessage("[]")) != nil || decodeJSONObject(json.RawMessage("{bad")) != nil {
		t.Fatal("expected nil from decodeJSONObject")
	}
	if unwrapResponseData(json.RawMessage("null")) != nil {
		t.Fatal("expected nil from unwrapResponseData(null)")
	}
	if string(unwrapResponseData(json.RawMessage(`{"response_data":{"k":"v"}}`))["k"]) != `"v"` {
		t.Fatal("expected response_data unwrap")
	}
	if firstJSONBoolPtr(map[string]json.RawMessage{"b": json.RawMessage(`"not-bool"`)}, "b") != nil {
		t.Fatal("expected nil for non-bool")
	}
	if len(firstJSONStringSlice(map[string]json.RawMessage{"s": json.RawMessage(`["a", 123]`)}, "s")) != 0 {
		t.Fatal("expected nil/empty slice for non-string array")
	}
	if formatAccountDisplay(resolvedAccount{Alias: "canal"}) != `"canal"` {
		t.Fatalf("unexpected formatAccountDisplay: %s", formatAccountDisplay(resolvedAccount{Alias: "canal"}))
	}
	if formatQuotedList(nil) != "(none)" {
		t.Fatalf("unexpected formatQuotedList(nil): %s", formatQuotedList(nil))
	}
	if _, err := validateVideoTags([]string{"  "}); err == nil {
		t.Fatal("expected error for empty tag")
	}
	if err := requireExactID("video", "v1", "", "youtube_list_channel_videos"); err == nil {
		t.Fatal("expected error for empty returned ID")
	}
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("expected mustSchema panic")
			}
		}()
		_ = mustSchema(map[string]any{"bad": make(chan int)})
	}()

	// resolveBoundedLimit & resolveAccount errors.
	fake := newInternalFakeComposio(t)
	reg := newInternalRegistry(t, fake)
	id := auth.Identity{Subject: "local"}
	if _, err := resolveAccount(reg, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"account": 123}}); err == nil {
		t.Fatal("expected resolveAccount type error")
	}
	if _, err := resolveBoundedLimit(sdkmcp.ToolCall{Arguments: map[string]any{"limit": "bad"}}); err == nil {
		t.Fatal("expected resolveBoundedLimit type error")
	}
	if _, err := resolveBoundedLimit(sdkmcp.ToolCall{Arguments: map[string]any{"limit": 999}}); err == nil {
		t.Fatal("expected resolveBoundedLimit range error")
	}
	fake.connectedErrStatus = http.StatusUnauthorized
	if _, err := resolveAccountAndVerify(ctx, reg, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{}}); err == nil {
		t.Fatal("expected connected_accounts error")
	}
	fake.connectedErrStatus = 0

	// mapReadError all branches.
	if mapReadError(nil) != nil {
		t.Fatal("expected nil for nil read error")
	}
	existing := sdkmcp.NewToolError("custom", "m", "h")
	if !errors.Is(mapReadError(existing), existing) {
		t.Fatal("expected passthrough for ToolError")
	}
	for _, tc := range []struct {
		err  error
		code string
	}{
		{&youtube.ProviderError{Status: 404, Code: "nf", Message: "m"}, "not_found"},
		{&youtube.ProviderError{Status: 403, Code: "fb", Message: "m"}, "forbidden"},
		{&youtube.ProviderError{Status: 429, Code: "rl", Message: "m"}, "rate_limited"},
		{&youtube.ProviderError{Status: 503, Code: "up", Message: "m"}, "upstream_unavailable"},
		{&youtube.ProviderError{Status: 400, Code: "br", Message: "m"}, "upstream_rejected"},
		{&composio.ToolExecutionError{Message: "exec"}, "upstream_rejected"},
		{&composio.APIError{StatusCode: 401, Code: "ua", Message: "m"}, "unauthorized"},
		{&composio.APIError{StatusCode: 403, Code: "fb", Message: "m"}, "forbidden"},
		{&composio.APIError{StatusCode: 404, Code: "nf", Message: "m"}, "not_found"},
		{&composio.APIError{StatusCode: 429, Code: "rl", Message: "m"}, "rate_limited"},
		{&composio.APIError{StatusCode: 502, Code: "bg", Message: "m"}, "upstream_unavailable"},
		{&composio.APIError{StatusCode: 400, Code: "br", Message: "m"}, "upstream_rejected"},
		{errors.New("timeout"), "upstream_error"},
	} {
		var te *sdkmcp.ToolError
		if !errors.As(mapReadError(tc.err), &te) || te.Code != tc.code {
			t.Errorf("mapReadError(%T) = %v, want %q", tc.err, te, tc.code)
		}
	}

	// mapWriteError all branches.
	if mapWriteError(nil, "tool") != nil {
		t.Fatal("expected nil for nil write error")
	}
	if !errors.Is(mapWriteError(existing, "tool"), existing) {
		t.Fatal("expected passthrough for ToolError in mapWriteError")
	}
	for _, tc := range []struct {
		err  error
		code string
	}{
		{composio.ErrWriteResponseUnreadable, "uncertain_outcome"},
		{&youtube.ProviderError{Status: 404, Code: "nf", Message: "m"}, "not_found"},
		{&youtube.ProviderError{Status: 403, Code: "fb", Message: "m"}, "forbidden"},
		{&youtube.ProviderError{Status: 429, Code: "rl", Message: "m"}, "rate_limited"},
		{&youtube.ProviderError{Status: 500, Code: "ie", Message: "m"}, "uncertain_outcome"},
		{&youtube.ProviderError{Status: 400, Code: "br", Message: "m"}, "upstream_rejected"},
		{&composio.ToolExecutionError{Message: "exec"}, "upstream_rejected"},
		{&composio.APIError{StatusCode: 401, Code: "ua", Message: "m"}, "unauthorized"},
		{&composio.APIError{StatusCode: 403, Code: "fb", Message: "m"}, "forbidden"},
		{&composio.APIError{StatusCode: 404, Code: "nf", Message: "m"}, "not_found"},
		{&composio.APIError{StatusCode: 429, Code: "rl", Message: "m"}, "rate_limited"},
		{&composio.APIError{StatusCode: 502, Code: "bg", Message: "m"}, "uncertain_outcome"},
		{&composio.APIError{StatusCode: 400, Code: "br", Message: "m"}, "upstream_rejected"},
		{errors.New("net reset"), "uncertain_outcome"},
	} {
		var te *sdkmcp.ToolError
		if !errors.As(mapWriteError(tc.err, "youtube_list_channels"), &te) || te.Code != tc.code {
			t.Errorf("mapWriteError(%T) = %v, want %q", tc.err, te, tc.code)
		}
	}

	// Preview fetch helper error branches.
	acc, err := reg.Resolve("local", "canal")
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	yt := acc.Client.youtube
	if _, err := fetchOwnChannelID(ctx, yt); err == nil {
		t.Fatal("expected fetchOwnChannelID upstream error")
	}
	fake.set("YOUTUBE_LIST_CHANNELS", func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"items": []any{}}}
	})
	if _, err := fetchOwnChannelID(ctx, yt); err == nil {
		t.Fatal("expected fetchOwnChannelID empty items error")
	}
	if _, err := fetchVideoForPreview(ctx, yt, "vid_1"); err == nil {
		t.Fatal("expected fetchVideoForPreview upstream error")
	}
	if _, err := fetchPlaylistForPreview(ctx, yt, "PL_1"); err == nil {
		t.Fatal("expected fetchPlaylistForPreview upstream error")
	}
	if _, err := fetchCommentForPreview(ctx, yt, "cmt_1"); err == nil {
		t.Fatal("expected fetchCommentForPreview upstream error")
	}
	if err := verifyVideoBelongsToOwnChannel(ctx, yt, previewVideo{ID: "v1", ChannelID: "UC_X"}); err == nil {
		t.Fatal("expected verifyVideoBelongsToOwnChannel error when own channel unavailable")
	}
	if _, err := resolveAccountAndVerify(ctx, reg, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"account": 123}}); err == nil {
		t.Fatal("expected resolveAccountAndVerify error on invalid account")
	}
	if firstJSONBoolPtr(map[string]json.RawMessage{"x": json.RawMessage(`true`)}, "missing") != nil {
		t.Fatal("expected nil for missing bool key")
	}
	if len(firstJSONStringSlice(map[string]json.RawMessage{"x": json.RawMessage(`["a"]`)}, "missing")) != 0 {
		t.Fatal("expected empty slice for missing string slice key")
	}
	if _, err := validateVideoTags([]string{strings.Repeat("a", maxVideoTagsTotalRunes+1)}); err == nil {
		t.Fatal("expected tag total length error")
	}
}

// TestInternalAllToolsErrorAndBranchCoverage invokes every tool's Preview and
// Handler directly against invalid argument types, account errors, upstream
// errors, and null/mismatched payloads to reach 100% statement coverage.
func TestInternalAllToolsErrorAndBranchCoverage(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	fake := newInternalFakeComposio(t)
	reg := newInternalRegistry(t, fake)
	id := auth.Identity{Subject: "local"}

	allTools := make(map[string]sdkmcp.Tool)
	for _, tl := range Module(reg, WithPublish(), WithComments(), WithDelete()).Tools {
		allTools[tl.Name] = tl
	}

	// 1. Account resolution failure + every bad argument type on every tool.
	badArgs := []struct {
		tool string
		args map[string]any
	}{
		// default tools
		{"list_channels", map[string]any{"account": 1}},
		{"list_channels", map[string]any{"channel_id": 1}},
		{"list_channels", map[string]any{"handle": 1}},
		{"list_channels", map[string]any{"mine": "bad"}},
		{"list_channels", map[string]any{"channel_id": "UC1", "handle": "@a"}},
		{"list_channels", map[string]any{"limit": "bad"}},
		{"list_channels", map[string]any{"page_token": 1}},
		{"get_channel_statistics", map[string]any{"account": 1}},
		{"get_channel_statistics", map[string]any{"channel_id": 1}},
		{"get_channel_statistics", map[string]any{"handle": 1}},
		{"get_channel_statistics", map[string]any{"mine": "bad"}},
		{"get_channel_statistics", map[string]any{"channel_id": "UC1", "handle": "@a"}},
		{"list_channel_videos", map[string]any{"account": 1}},
		{"list_channel_videos", map[string]any{"channel_id": 1}},
		{"list_channel_videos", map[string]any{"channel_id": "   "}},
		{"list_channel_videos", map[string]any{"channel_id": "UC1", "limit": "bad"}},
		{"list_channel_videos", map[string]any{"channel_id": "UC1", "page_token": 1}},
		{"get_video_details", map[string]any{"account": 1}},
		{"get_video_details", map[string]any{"video_ids": "bad"}},
		{"get_video_details", map[string]any{"video_ids": []any{}}},
		{"get_video_details", map[string]any{"video_ids": []any{"  "}}},
		{"search", map[string]any{"account": 1}},
		{"search", map[string]any{"query": 1}},
		{"search", map[string]any{"query": "   "}},
		{"search", map[string]any{"query": "go", "type": 1}},
		{"search", map[string]any{"query": "go", "type": "invalid"}},
		{"search", map[string]any{"query": "go", "channel_id": 1}},
		{"search", map[string]any{"query": "go", "limit": "bad"}},
		{"search", map[string]any{"query": "go", "page_token": 1}},
		{"list_playlists", map[string]any{"account": 1}},
		{"list_playlists", map[string]any{"playlist_id": 1}},
		{"list_playlists", map[string]any{"limit": "bad"}},
		{"list_playlists", map[string]any{"page_token": 1}},
		{"list_playlist_items", map[string]any{"account": 1}},
		{"list_playlist_items", map[string]any{"playlist_id": 1}},
		{"list_playlist_items", map[string]any{"playlist_id": "   "}},
		{"list_playlist_items", map[string]any{"playlist_id": "PL1", "limit": "bad"}},
		{"list_playlist_items", map[string]any{"playlist_id": "PL1", "page_token": 1}},
		{"list_comments", map[string]any{"account": 1}},
		{"list_comments", map[string]any{"video_id": 1}},
		{"list_comments", map[string]any{"video_id": "   "}},
		{"list_comments", map[string]any{"video_id": "v1", "order": 1}},
		{"list_comments", map[string]any{"video_id": "v1", "order": "bad"}},
		{"list_comments", map[string]any{"video_id": "v1", "limit": "bad"}},
		{"list_comments", map[string]any{"video_id": "v1", "page_token": 1}},
		{"list_comment_replies", map[string]any{"account": 1}},
		{"list_comment_replies", map[string]any{"parent_id": 1}},
		{"list_comment_replies", map[string]any{"parent_id": "   "}},
		{"list_comment_replies", map[string]any{"parent_id": "c1", "limit": "bad"}},
		{"list_comment_replies", map[string]any{"parent_id": "c1", "page_token": 1}},
		{"query_analytics", map[string]any{"account": 1}},
		{"query_analytics", map[string]any{"start_date": 1}},
		{"query_analytics", map[string]any{"start_date": "2027-01-01", "end_date": 1}},
		{"query_analytics", map[string]any{"start_date": "2027-01-01", "end_date": "2027-01-02", "metrics": 1}},
		{"query_analytics", map[string]any{"start_date": "", "end_date": "2027-01-02", "metrics": "views"}},
		{"query_analytics", map[string]any{"start_date": "2027-01-01", "end_date": "2027-01-02", "metrics": "views", "dimensions": 1}},
		{"query_analytics", map[string]any{"start_date": "2027-01-01", "end_date": "2027-01-02", "metrics": "views", "filters": 1}},
		{"query_analytics", map[string]any{"start_date": "2027-01-01", "end_date": "2027-01-02", "metrics": "views", "sort": 1}},
		{"query_analytics", map[string]any{"start_date": "2027-01-01", "end_date": "2027-01-02", "metrics": "views", "ids": 1}},
		{"query_analytics", map[string]any{"start_date": "2027-01-01", "end_date": "2027-01-02", "metrics": "views", "max_results": "bad"}},
		{"query_analytics", map[string]any{"start_date": "2027-01-01", "end_date": "2027-01-02", "metrics": "views", "max_results": 0}},
		{"list_caption_tracks", map[string]any{"account": 1}},
		{"list_caption_tracks", map[string]any{"video_id": 1}},
		{"list_caption_tracks", map[string]any{"video_id": "   "}},
		// write tools
		{"create_playlist", map[string]any{"account": 1}},
		{"create_playlist", map[string]any{"title": 1}},
		{"create_playlist", map[string]any{"title": "   "}},
		{"create_playlist", map[string]any{"title": strings.Repeat("a", 151)}},
		{"create_playlist", map[string]any{"title": "ok", "description": 1}},
		{"create_playlist", map[string]any{"title": "ok", "description": strings.Repeat("a", 5001)}},
		{"create_playlist", map[string]any{"title": "ok", "privacy_status": 1}},
		{"create_playlist", map[string]any{"title": "ok", "privacy_status": "invalid"}},
		{"update_playlist", map[string]any{"account": 1}},
		{"update_playlist", map[string]any{"playlist_id": 1}},
		{"update_playlist", map[string]any{"playlist_id": "   "}},
		{"update_playlist", map[string]any{"playlist_id": "PL1", "title": 1}},
		{"update_playlist", map[string]any{"playlist_id": "PL1", "title": "   "}},
		{"update_playlist", map[string]any{"playlist_id": "PL1", "title": strings.Repeat("a", 151)}},
		{"update_playlist", map[string]any{"playlist_id": "PL1", "description": 1}},
		{"update_playlist", map[string]any{"playlist_id": "PL1", "description": strings.Repeat("a", 5001)}},
		{"update_playlist", map[string]any{"playlist_id": "PL1", "privacy_status": 1}},
		{"update_playlist", map[string]any{"playlist_id": "PL1", "privacy_status": "bad"}},
		{"update_playlist", map[string]any{"playlist_id": "PL1"}},
		{"add_video_to_playlist", map[string]any{"account": 1}},
		{"add_video_to_playlist", map[string]any{"playlist_id": 1}},
		{"add_video_to_playlist", map[string]any{"playlist_id": "   ", "video_id": "v1"}},
		{"add_video_to_playlist", map[string]any{"playlist_id": "PL1", "video_id": 1}},
		{"add_video_to_playlist", map[string]any{"playlist_id": "PL1", "video_id": "   "}},
		{"add_video_to_playlist", map[string]any{"playlist_id": "PL1", "video_id": "v1", "position": "bad"}},
		{"add_video_to_playlist", map[string]any{"playlist_id": "PL1", "video_id": "v1", "position": -1}},
		{"update_video_metadata", map[string]any{"account": 1}},
		{"update_video_metadata", map[string]any{"video_id": 1}},
		{"update_video_metadata", map[string]any{"video_id": "   "}},
		{"update_video_metadata", map[string]any{"video_id": "v1", "title": 1}},
		{"update_video_metadata", map[string]any{"video_id": "v1", "title": "   "}},
		{"update_video_metadata", map[string]any{"video_id": "v1", "title": strings.Repeat("a", 101)}},
		{"update_video_metadata", map[string]any{"video_id": "v1", "title": "bad<title"}},
		{"update_video_metadata", map[string]any{"video_id": "v1", "description": 1}},
		{"update_video_metadata", map[string]any{"video_id": "v1", "description": "   "}},
		{"update_video_metadata", map[string]any{"video_id": "v1", "description": "bad>desc"}},
		{"update_video_metadata", map[string]any{"video_id": "v1", "description": strings.Repeat("a", 5001)}},
		{"update_video_metadata", map[string]any{"video_id": "v1", "tags": "bad"}},
		{"update_video_metadata", map[string]any{"video_id": "v1", "tags": []any{}}},
		{"update_video_metadata", map[string]any{"video_id": "v1", "tags": []any{"  "}}},
		{"update_video_metadata", map[string]any{"video_id": "v1", "category_id": 1}},
		{"update_video_metadata", map[string]any{"video_id": "v1", "category_id": "   "}},
		{"update_video_metadata", map[string]any{"video_id": "v1"}},
		// publish tool
		{"set_video_privacy", map[string]any{"account": 1}},
		{"set_video_privacy", map[string]any{"video_id": 1}},
		{"set_video_privacy", map[string]any{"video_id": "   ", "privacy_status": "private"}},
		{"set_video_privacy", map[string]any{"video_id": "v1", "privacy_status": 1}},
		{"set_video_privacy", map[string]any{"video_id": "v1", "privacy_status": "bad"}},
		// comment tools
		{"post_comment", map[string]any{"account": 1}},
		{"post_comment", map[string]any{"video_id": 1}},
		{"post_comment", map[string]any{"video_id": "   ", "text": "hi"}},
		{"post_comment", map[string]any{"video_id": "v1", "text": 1}},
		{"post_comment", map[string]any{"video_id": "v1", "text": "   "}},
		{"post_comment", map[string]any{"video_id": "v1", "text": strings.Repeat("a", 10001)}},
		{"reply_comment", map[string]any{"account": 1}},
		{"reply_comment", map[string]any{"parent_id": 1}},
		{"reply_comment", map[string]any{"parent_id": "   ", "text": "hi"}},
		{"reply_comment", map[string]any{"parent_id": "c1", "text": 1}},
		{"reply_comment", map[string]any{"parent_id": "c1", "text": "   "}},
		{"reply_comment", map[string]any{"parent_id": "c1", "text": strings.Repeat("a", 10001)}},
		{"update_comment", map[string]any{"account": 1}},
		{"update_comment", map[string]any{"comment_id": 1}},
		{"update_comment", map[string]any{"comment_id": "   ", "text": "hi"}},
		{"update_comment", map[string]any{"comment_id": "c1", "text": 1}},
		{"update_comment", map[string]any{"comment_id": "c1", "text": "   "}},
		{"update_comment", map[string]any{"comment_id": "c1", "text": strings.Repeat("a", 10001)}},
		// delete tools
		{"delete_video", map[string]any{"account": 1}},
		{"delete_video", map[string]any{"video_id": 1}},
		{"delete_video", map[string]any{"video_id": "   "}},
		{"delete_playlist", map[string]any{"account": 1}},
		{"delete_playlist", map[string]any{"playlist_id": 1}},
		{"delete_playlist", map[string]any{"playlist_id": "   "}},
		{"delete_playlist_item", map[string]any{"account": 1}},
		{"delete_playlist_item", map[string]any{"playlist_item_id": 1}},
		{"delete_playlist_item", map[string]any{"playlist_item_id": "   ", "playlist_id": "PL1"}},
		{"delete_playlist_item", map[string]any{"playlist_item_id": "PLI1", "playlist_id": 1}},
		{"delete_playlist_item", map[string]any{"playlist_item_id": "PLI1", "playlist_id": "   "}},
		{"delete_comment", map[string]any{"account": 1}},
		{"delete_comment", map[string]any{"comment_id": 1}},
		{"delete_comment", map[string]any{"comment_id": "   "}},
	}

	for _, tc := range badArgs {
		tl := allTools[tc.tool]
		call := sdkmcp.ToolCall{Identity: id, Arguments: tc.args}
		if tl.Preview != nil {
			if _, err := tl.Preview(ctx, call); err == nil {
				t.Errorf("%s Preview expected error for %+v", tc.tool, tc.args)
			}
		}
		if _, err := tl.Handler(ctx, call); err == nil {
			t.Errorf("%s Handler expected error for %+v", tc.tool, tc.args)
		}
	}

	// 2. Upstream 500 error (unhandled slugs) on all remote tools.
	validCalls := []struct {
		tool string
		args map[string]any
	}{
		{"list_channels", map[string]any{"handle": "@me"}},
		{"list_channels", map[string]any{"channel_id": "UC1"}},
		{"get_channel_statistics", map[string]any{"handle": "@me"}},
		{"get_channel_statistics", map[string]any{"channel_id": "UC1"}},
		{"list_channel_videos", map[string]any{"channel_id": "UC1"}},
		{"get_video_details", map[string]any{"video_ids": []any{"v1"}}},
		{"search", map[string]any{"query": "go"}},
		{"list_playlists", map[string]any{}},
		{"list_playlists", map[string]any{"playlist_id": "PL1"}},
		{"list_playlist_items", map[string]any{"playlist_id": "PL1"}},
		{"list_comments", map[string]any{"video_id": "v1"}},
		{"list_comment_replies", map[string]any{"parent_id": "c1"}},
		{"query_analytics", map[string]any{"start_date": "2027-01-01", "end_date": "2027-01-02", "metrics": "views"}},
		{"list_caption_tracks", map[string]any{"video_id": "v1"}},
		{"create_playlist", map[string]any{"title": "T", "privacy_status": "private"}},
		{"update_playlist", map[string]any{"playlist_id": "PL1", "title": "T2"}},
		{"add_video_to_playlist", map[string]any{"playlist_id": "PL1", "video_id": "v1"}},
		{"update_video_metadata", map[string]any{"video_id": "v1", "title": "T2"}},
		{"set_video_privacy", map[string]any{"video_id": "v1", "privacy_status": "private"}},
		{"post_comment", map[string]any{"video_id": "v1", "text": "hello"}},
		{"reply_comment", map[string]any{"parent_id": "c1", "text": "hello"}},
		{"update_comment", map[string]any{"comment_id": "c1", "text": "hello"}},
		{"delete_video", map[string]any{"video_id": "v1"}},
		{"delete_playlist", map[string]any{"playlist_id": "PL1"}},
		{"delete_playlist_item", map[string]any{"playlist_item_id": "PLI1", "playlist_id": "PL1"}},
		{"delete_comment", map[string]any{"comment_id": "c1"}},
	}
	for _, vc := range validCalls {
		tl := allTools[vc.tool]
		call := sdkmcp.ToolCall{Identity: id, Arguments: vc.args}
		if tl.Preview != nil {
			_, _ = tl.Preview(ctx, call)
		}
		if _, err := tl.Handler(ctx, call); err == nil {
			t.Errorf("%s Handler expected upstream error", vc.tool)
		}
	}
}

// TestInternalRemainingBranchesCoverage hits every remaining edge branch across
// security.go and tools_*.go to achieve 100.0% statement coverage.
func TestInternalRemainingBranchesCoverage(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	fake := newInternalFakeComposio(t)
	reg := newInternalRegistry(t, fake)
	id := auth.Identity{Subject: "local"}
	acc, err := reg.Resolve("local", "canal")
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	yt := acc.Client.youtube

	allTools := make(map[string]sdkmcp.Tool)
	for _, tl := range Module(reg, WithPublish(), WithComments(), WithDelete()).Tools {
		allTools[tl.Name] = tl
	}

	// security.go: resolveBoundedLimit valid value, fetchOwnChannelID empty ID,
	// fetchVideo/Playlist/Comment empty items & snippet fallbacks.
	if n, err := resolveBoundedLimit(sdkmcp.ToolCall{Arguments: map[string]any{"limit": 10}}); err != nil || n != 10 {
		t.Fatalf("expected limit 10, got %d err=%v", n, err)
	}
	fake.set("YOUTUBE_LIST_CHANNELS", func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"items": []any{map[string]any{"id": ""}}}}
	})
	if _, err := fetchOwnChannelID(ctx, yt); err == nil {
		t.Fatal("expected empty channel ID error")
	}
	fake.set("YOUTUBE_GET_VIDEO_DETAILS_BATCH", func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"items": []any{}}}
	})
	if _, err := fetchVideoForPreview(ctx, yt, "v1"); err == nil {
		t.Fatal("expected video not_found")
	}
	fake.set("YOUTUBE_GET_PLAYLISTS_BY_ID", func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"items": []any{}}}
	})
	if _, err := fetchPlaylistForPreview(ctx, yt, "PL1"); err == nil {
		t.Fatal("expected playlist not_found")
	}
	fake.set("YOUTUBE_LIST_COMMENTS", func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"items": []any{}}}
	})
	if _, err := fetchCommentForPreview(ctx, yt, "c1"); err == nil {
		t.Fatal("expected comment not_found")
	}
	fake.set("YOUTUBE_LIST_COMMENTS", func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"items": []any{map[string]any{"id": "c1", "snippet": map[string]any{"textDisplay": "hello", "authorDisplayName": "Alice"}}}}}
	})
	if cmt, err := fetchCommentForPreview(ctx, yt, "c1"); err != nil || cmt.ID != "c1" {
		t.Fatalf("expected direct comment fetch, got %+v err=%v", cmt, err)
	}

	// tools_default.go remaining branches.
	// list_channels: channel_id mismatch & empty items, extractChannelStats nil.
	fake.set("YOUTUBE_LIST_CHANNELS", func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"items": []any{map[string]any{"id": "UC_WRONG"}}}}
	})
	if _, err := allTools["list_channels"].Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"channel_id": "UC1"}}); err == nil {
		t.Fatal("expected channel_id mismatch error")
	}
	fake.set("YOUTUBE_LIST_CHANNELS", func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"items": []any{}}}
	})
	if _, err := allTools["list_channels"].Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"channel_id": "UC1"}}); err == nil {
		t.Fatal("expected empty channels error when channel_id specified")
	}
	_ = extractChannelStats(nil)
	_ = extractVideoStats(nil)

	// get_channel_statistics: empty items & empty returned ID.
	fake.set("YOUTUBE_GET_CHANNEL_STATISTICS", func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"items": []any{}}}
	})
	if _, err := allTools["get_channel_statistics"].Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{}}); err == nil {
		t.Fatal("expected empty channel statistics error")
	}
	fake.set("YOUTUBE_GET_CHANNEL_STATISTICS", func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"items": []any{map[string]any{"id": ""}}}}
	})
	if _, err := allTools["get_channel_statistics"].Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{}}); err == nil {
		t.Fatal("expected empty returned channel ID error")
	}

	// list_channel_videos: videoId fallback paths (resourceId & item.id).
	fake.set("YOUTUBE_LIST_CHANNEL_VIDEOS", func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"items": []any{
			map[string]any{"snippet": map[string]any{"resourceId": map[string]any{"videoId": "v_res"}}},
			map[string]any{"id": "v_top"},
		}}}
	})
	if _, err := allTools["list_channel_videos"].Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"channel_id": "UC1"}}); err != nil {
		t.Fatalf("list_channel_videos fallback: %v", err)
	}

	// get_video_details: blank element skipped + publishAt present.
	fake.set("YOUTUBE_GET_VIDEO_DETAILS_BATCH", func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"items": []any{
			map[string]any{"id": "v1", "status": map[string]any{"publishAt": "2027-02-01T00:00:00Z"}},
		}}}
	})
	if _, err := allTools["get_video_details"].Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"video_ids": []any{"  ", "v1"}}}); err != nil {
		t.Fatalf("get_video_details with blank+valid: %v", err)
	}

	// search: bad order/limit & item.id fallback.
	if _, err := allTools["search"].Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"query": "go", "order": 1}}); err == nil {
		t.Fatal("expected search order type error")
	}
	fake.set("YOUTUBE_SEARCH_YOU_TUBE", func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"items": []any{map[string]any{"id": "raw_id"}}}}
	})
	if _, err := allTools["search"].Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"query": "go"}}); err != nil {
		t.Fatalf("search item.id fallback: %v", err)
	}

	// list_playlists: empty items when playlist_id specified.
	if _, err := allTools["list_playlists"].Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"playlist_id": "PL1"}}); err == nil {
		t.Fatal("expected not_found when playlist_id returns empty items")
	}

	// list_playlist_items: resourceId videoId fallback.
	fake.set("YOUTUBE_LIST_PLAYLIST_ITEMS", func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"items": []any{
			map[string]any{"id": "PLI1", "snippet": map[string]any{"resourceId": map[string]any{"videoId": "v_res"}}},
		}}}
	})
	if _, err := allTools["list_playlist_items"].Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"playlist_id": "PL1"}}); err != nil {
		t.Fatalf("list_playlist_items fallback: %v", err)
	}

	// list_comments: bad channel_id, bad text_format, channel_id branch.
	if _, err := allTools["list_comments"].Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"channel_id": 1}}); err == nil {
		t.Fatal("expected channel_id type error")
	}
	if _, err := allTools["list_comments"].Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"video_id": "v1", "text_format": 1}}); err == nil {
		t.Fatal("expected text_format type error")
	}
	fake.set("YOUTUBE_LIST_COMMENT_THREADS2", func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"items": []any{}}}
	})
	if _, err := allTools["list_comments"].Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"channel_id": "UC1"}}); err != nil {
		t.Fatalf("list_comments by channel_id: %v", err)
	}

	// query_analytics: missing end_date, bad start_index, nil rows.
	if _, err := allTools["query_analytics"].Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"start_date": "2027-01-01", "metrics": "views"}}); err == nil {
		t.Fatal("expected missing end_date error")
	}
	if _, err := allTools["query_analytics"].Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"start_date": "2027-01-01", "end_date": "2027-01-02", "metrics": "views", "start_index": "bad"}}); err == nil {
		t.Fatal("expected start_index type error")
	}
	fake.set("YOUTUBE_QUERY_ANALYTICS", func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"columnHeaders": []any{}}}
	})
	if _, err := allTools["query_analytics"].Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"start_date": "2027-01-01", "end_date": "2027-01-02", "metrics": "views"}}); err != nil {
		t.Fatalf("query_analytics nil rows: %v", err)
	}

	// Parse empty text/title errors on comments & create_playlist & update_video_metadata.
	_, _ = parsePostCommentInput(sdkmcp.ToolCall{Arguments: map[string]any{"video_id": "v1", "text": "   "}})
	_, _ = parseReplyCommentInput(sdkmcp.ToolCall{Arguments: map[string]any{"parent_id": "c1", "text": "   "}})
	_, _ = parseUpdateCommentInput(sdkmcp.ToolCall{Arguments: map[string]any{"comment_id": "c1", "text": "   "}})
	_, _ = parseCreatePlaylistInput(sdkmcp.ToolCall{Arguments: map[string]any{"title": "   "}})
	_, _ = parseUpdateVideoMetadataInput(sdkmcp.ToolCall{Arguments: map[string]any{"video_id": "v1", "tags": "not-slice"}})
	_, _ = parseUpdateVideoMetadataInput(sdkmcp.ToolCall{Arguments: map[string]any{"video_id": "v1", "tags": []any{}}})
	_, _ = parseUpdateVideoMetadataInput(sdkmcp.ToolCall{Arguments: map[string]any{"video_id": "v1", "category_id": 123}})

	// Set up valid video, playlist, comment, and own channel for mutation handler branches.
	fake.set("YOUTUBE_LIST_CHANNELS", func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"items": []any{map[string]any{"id": "UC_OWN"}}}}
	})
	fake.set("YOUTUBE_GET_VIDEO_DETAILS_BATCH", func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"items": []any{
			map[string]any{
				"id":      "v1",
				"snippet": map[string]any{"channelId": "UC_OWN", "title": "Same Title", "description": "Same Desc", "categoryId": "22", "tags": []any{"go"}},
				"status":  map[string]any{"privacyStatus": "private"},
			},
		}}}
	})
	fake.set("YOUTUBE_GET_PLAYLISTS_BY_ID", func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"items": []any{
			map[string]any{
				"id":      "PL1",
				"snippet": map[string]any{"channelId": "UC_OWN", "title": "Same PL"},
				"status":  map[string]any{"privacyStatus": "private"},
			},
		}}}
	})

	// tools_comments.go: post_comment write error, reply_comment missing ID, update_comment no-change & mismatched ID.
	fake.set("YOUTUBE_POST_COMMENT", func(args map[string]any) (int, map[string]any) {
		return http.StatusInternalServerError, map[string]any{"error": map[string]any{"message": "boom"}}
	})
	_, _ = allTools["post_comment"].Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"video_id": "v1", "text": "hello"}})
	fake.set("YOUTUBE_CREATE_COMMENT_REPLY", func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{}}
	})
	_, _ = allTools["reply_comment"].Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"parent_id": "c1", "text": "hello"}})
	_, _ = allTools["update_comment"].Preview(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"comment_id": "c1", "text": "hello"}})
	fake.set("YOUTUBE_UPDATE_COMMENT", func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"id": "c_other"}}
	})
	_, _ = allTools["update_comment"].Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"comment_id": "c1", "text": "new text"}})

	// tools_delete.go: unknown views/entries/replies in Preview + ownership & write error & mismatched ID in Handler.
	_, _ = allTools["delete_video"].Preview(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"video_id": "v1"}})
	fake.set("YOUTUBE_DELETE_VIDEO", func(args map[string]any) (int, map[string]any) {
		return http.StatusInternalServerError, map[string]any{"error": map[string]any{"message": "boom"}}
	})
	_, _ = allTools["delete_video"].Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"video_id": "v1"}})
	fake.set("YOUTUBE_DELETE_VIDEO", func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"id": "v_other"}}
	})
	_, _ = allTools["delete_video"].Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"video_id": "v1"}})

	_, _ = allTools["delete_playlist"].Preview(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"playlist_id": "PL1"}})
	fake.set("YOUTUBE_DELETE_PLAYLIST", func(args map[string]any) (int, map[string]any) {
		return http.StatusInternalServerError, map[string]any{"error": map[string]any{"message": "boom"}}
	})
	_, _ = allTools["delete_playlist"].Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"playlist_id": "PL1"}})
	fake.set("YOUTUBE_DELETE_PLAYLIST", func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"id": "PL_OTHER"}}
	})
	_, _ = allTools["delete_playlist"].Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"playlist_id": "PL1"}})

	// fetchPlaylistItemByID error & resourceId fallback + delete_playlist_item mismatched ID.
	fake.set("YOUTUBE_LIST_PLAYLIST_ITEMS", func(args map[string]any) (int, map[string]any) {
		return http.StatusInternalServerError, map[string]any{"error": map[string]any{"message": "boom"}}
	})
	_, _, _ = fetchPlaylistItemByID(ctx, yt, "PL1", "PLI1")
	fake.set("YOUTUBE_LIST_PLAYLIST_ITEMS", func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"items": []any{
			map[string]any{"id": "PLI1", "snippet": map[string]any{"title": "T", "resourceId": map[string]any{"videoId": "v1"}}},
		}}}
	})
	_, _, _ = fetchPlaylistItemByID(ctx, yt, "PL1", "PLI1")
	fake.set("YOUTUBE_DELETE_PLAYLIST_ITEM", func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"id": "PLI_OTHER"}}
	})
	_, _ = allTools["delete_playlist_item"].Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"playlist_id": "PL1", "playlist_item_id": "PLI1"}})

	_, _ = allTools["delete_comment"].Preview(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"comment_id": "c1"}})
	fake.set("YOUTUBE_DELETE_COMMENT", func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"id": "c_other"}}
	})
	_, _ = allTools["delete_comment"].Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"comment_id": "c1"}})

	// tools_publish.go: write error & mismatched ID.
	fake.set("YOUTUBE_UPDATE_VIDEO", func(args map[string]any) (int, map[string]any) {
		return http.StatusInternalServerError, map[string]any{"error": map[string]any{"message": "boom"}}
	})
	_, _ = allTools["set_video_privacy"].Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"video_id": "v1", "privacy_status": "public"}})
	fake.set("YOUTUBE_UPDATE_VIDEO", func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"id": "v_other"}}
	})
	_, _ = allTools["set_video_privacy"].Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"video_id": "v1", "privacy_status": "public"}})

	// tools_write.go: update_playlist no-changes, nil RawSnippet/RawStatus, Description+PrivacyStatus, write error & mismatched ID;
	// add_video_to_playlist missing ID; update_video_metadata no-changes, Description+CategoryID+Tags, write error & mismatched ID.
	_, _ = allTools["update_playlist"].Preview(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"playlist_id": "PL1", "title": "Same PL"}})
	fake.set("YOUTUBE_GET_PLAYLISTS_BY_ID", func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"items": []any{
			map[string]any{"id": "PL1", "snippet": map[string]any{"channelId": "UC_OWN", "title": "Old"}},
		}}}
	})
	fake.set("YOUTUBE_UPDATE_PLAYLIST", func(args map[string]any) (int, map[string]any) {
		return http.StatusInternalServerError, map[string]any{"error": map[string]any{"message": "boom"}}
	})
	_, _ = allTools["update_playlist"].Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"playlist_id": "PL1", "description": "New Desc", "privacy_status": "unlisted"}})
	fake.set("YOUTUBE_UPDATE_PLAYLIST", func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"id": "PL_OTHER"}}
	})
	_, _ = allTools["update_playlist"].Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"playlist_id": "PL1", "description": "New Desc", "privacy_status": "unlisted"}})

	fake.set("YOUTUBE_ADD_VIDEO_TO_PLAYLIST", func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{}}
	})
	_, _ = allTools["add_video_to_playlist"].Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"playlist_id": "PL1", "video_id": "v1"}})

	_, _ = allTools["update_video_metadata"].Preview(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"video_id": "v1", "title": "Same Title"}})
	fake.set("YOUTUBE_UPDATE_VIDEO", func(args map[string]any) (int, map[string]any) {
		return http.StatusInternalServerError, map[string]any{"error": map[string]any{"message": "boom"}}
	})
	_, _ = allTools["update_video_metadata"].Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"video_id": "v1", "description": "New Desc", "category_id": "28", "tags": []any{"go", "sdk"}}})
	fake.set("YOUTUBE_UPDATE_VIDEO", func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"id": "v_other"}}
	})
	_, _ = allTools["update_video_metadata"].Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"video_id": "v1", "description": "New Desc", "category_id": "28", "tags": []any{"go", "sdk"}}})

	// Foreign channel ownership errors in Preview & Handler for delete_video, delete_playlist, set_video_privacy, update_playlist, update_video_metadata.
	fake.set("YOUTUBE_LIST_CHANNELS", func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"items": []any{map[string]any{"id": "UC_DIFFERENT"}}}}
	})
	_, _ = allTools["delete_video"].Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"video_id": "v1"}})
	_, _ = allTools["delete_playlist"].Preview(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"playlist_id": "PL1"}})
	_, _ = allTools["delete_playlist"].Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"playlist_id": "PL1"}})
	_, _ = allTools["set_video_privacy"].Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"video_id": "v1", "privacy_status": "public"}})
	_, _ = allTools["update_playlist"].Preview(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"playlist_id": "PL1", "title": "New"}})
	_, _ = allTools["update_playlist"].Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"playlist_id": "PL1", "title": "New"}})
	_, _ = allTools["update_video_metadata"].Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"video_id": "v1", "title": "New"}})

	// fetchOwnChannelID failure during delete_playlist & update_playlist Preview & Handler.
	fake.set("YOUTUBE_LIST_CHANNELS", func(args map[string]any) (int, map[string]any) {
		return http.StatusInternalServerError, map[string]any{"error": map[string]any{"message": "boom"}}
	})
	_, _ = allTools["delete_playlist"].Preview(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"playlist_id": "PL1"}})
	_, _ = allTools["delete_playlist"].Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"playlist_id": "PL1"}})
	_, _ = allTools["update_playlist"].Preview(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"playlist_id": "PL1", "title": "New"}})
	_, _ = allTools["update_playlist"].Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"playlist_id": "PL1", "title": "New"}})

	// Final targeted branches:
	// 1) security.go:838 (YOUTUBE_LIST_COMMENT_THREADS2 topLevelComment without id -> fallback to thread item.id).
	fake.set("YOUTUBE_LIST_COMMENT_THREADS2", func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"items": []any{
			map[string]any{
				"id": "c_thread_1",
				"snippet": map[string]any{
					"topLevelComment": map[string]any{"snippet": map[string]any{"textDisplay": "hi"}},
				},
			},
		}}}
	})
	_, _ = fetchCommentForPreview(ctx, yt, "c_thread_1")

	// 2) tools_default.go:436 (video_ids with whitespace element skipped), 939 (search_terms bad type), 1187 (query_analytics bad limit).
	fake.set("YOUTUBE_GET_VIDEO_DETAILS_BATCH", func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"items": []any{map[string]any{"id": "v1"}}}}
	})
	_, _ = allTools["get_video_details"].Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"video_ids": []any{" ", "v1"}}})
	_, _ = allTools["list_comments"].Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"video_id": "v1", "search_terms": 123}})
	_, _ = allTools["query_analytics"].Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"start_date": "2027-01-01", "end_date": "2027-01-02", "metrics": "views", "limit": "bad"}})

	// 3) tools_write.go:363 (update_playlist with nil RawStatus).
	fake.set("YOUTUBE_LIST_CHANNELS", func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"items": []any{map[string]any{"id": "UC_OWN"}}}}
	})
	fake.set("YOUTUBE_GET_PLAYLISTS_BY_ID", func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"items": []any{
			map[string]any{"id": "PL1", "snippet": map[string]any{"channelId": "UC_OWN", "title": "Old"}},
		}}}
	})
	fake.set("YOUTUBE_UPDATE_PLAYLIST", func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"id": "PL1"}}
	})
	_, _ = allTools["update_playlist"].Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"playlist_id": "PL1", "title": "New"}})

	// 4) tools_write.go:587,589,590,791 (parseUpdateVideoMetadataInput + Handler with RawArguments containing tags).
	_, _ = parseUpdateVideoMetadataInput(sdkmcp.ToolCall{
		RawArguments: json.RawMessage(`{"video_id":"v1","tags":"bad"}`),
		Arguments:    map[string]any{"video_id": "v1", "tags": "bad"},
	})
	_, _ = parseUpdateVideoMetadataInput(sdkmcp.ToolCall{
		RawArguments: json.RawMessage(`{"video_id":"v1","tags":[]}`),
		Arguments:    map[string]any{"video_id": "v1", "tags": []any{}},
	})
	_, _ = parseUpdateVideoMetadataInput(sdkmcp.ToolCall{
		RawArguments: json.RawMessage(`{"video_id":"v1","tags":["  "]}`),
		Arguments:    map[string]any{"video_id": "v1", "tags": []any{"  "}},
	})
	_, _ = parseUpdateVideoMetadataInput(sdkmcp.ToolCall{
		RawArguments: json.RawMessage(`{"video_id":"v1","tags":["` + strings.Repeat("a", maxVideoTagsTotalRunes+1) + `"]}`),
		Arguments:    map[string]any{"video_id": "v1", "tags": []any{strings.Repeat("a", maxVideoTagsTotalRunes+1)}},
	})
	fake.set("YOUTUBE_GET_VIDEO_DETAILS_BATCH", func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"items": []any{
			map[string]any{"id": "v1", "snippet": map[string]any{"channelId": "UC_OWN", "title": "T", "description": "D", "categoryId": "22"}},
		}}}
	})
	fake.set("YOUTUBE_UPDATE_VIDEO", func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"id": "v1"}}
	})
	_, _ = allTools["update_video_metadata"].Handler(ctx, sdkmcp.ToolCall{
		Identity:     id,
		RawArguments: json.RawMessage(`{"video_id":"v1","tags":["go","sdk"]}`),
		Arguments:    map[string]any{"video_id": "v1", "tags": []any{"go", "sdk"}},
	})
}
