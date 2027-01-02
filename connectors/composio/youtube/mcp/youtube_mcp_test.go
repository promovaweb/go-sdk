package youtubemcp_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	youtubemcp "github.com/promovaweb/go-sdk/connectors/composio/youtube/mcp"
)

// toolResult wraps a *mcp.CallToolResult with its extracted text payload.
type toolResult struct {
	// isError reports whether the tool returned an error result.
	isError bool
	// text is the concatenated text content of the result.
	text string
}

// callTool invokes name on h and fails the test only on transport errors.
func callTool(t *testing.T, h *mcptest.Harness, name string, args map[string]any) toolResult {
	t.Helper()
	res, err := h.CallTool(context.Background(), name, args)
	if err != nil {
		t.Fatalf("CallTool(%s) transport error: %v", name, err)
	}
	var b strings.Builder
	for _, c := range res.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			b.WriteString(tc.Text)
		}
	}
	return toolResult{isError: res.IsError, text: b.String()}
}

// newTestHarness builds an mcptest.Harness wired to fakeSrv.
func newTestHarness(t *testing.T, fakeSrv *fakeYouTubeServer, mcpOpts []sdkmcp.Option) *mcptest.Harness {
	t.Helper()
	reg := youtubemcp.NewAccountRegistry(youtubemcp.WithCustomHosts())
	if err := reg.Register("local", youtubemcp.Account{
		Alias:              "canal",
		Label:              "Canal Principal",
		APIKey:             composio.NewSecret("ak_test_key"),
		UserID:             "user_alice",
		ConnectedAccountID: "ca_alice_yt",
		BaseURL:            fakeSrv.URL(),
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}
	srv, err := youtubemcp.NewServer(reg, mcpOpts)
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	h, err := mcptest.NewHarness(t.Context(), srv)
	if err != nil {
		t.Fatalf("NewHarness: %v", err)
	}
	t.Cleanup(func() { _ = h.Close() })
	return h
}

// TestAccountRegistryAndHostValidation verifies required fields, subject
// isolation, official host enforcement, and WithCustomHosts rules.
func TestAccountRegistryAndHostValidation(t *testing.T) {
	if _, err := youtubemcp.NewServer(nil, nil); err == nil {
		t.Fatal("NewServer(nil) = nil, want error")
	}

	reg := youtubemcp.NewAccountRegistry()
	baseAcc := youtubemcp.Account{
		Alias:              "canal",
		Label:              "Canal Principal",
		APIKey:             composio.NewSecret("ak_test"),
		UserID:             "user_alice",
		ConnectedAccountID: "ca_alice_yt",
	}

	// Missing APIKey, UserID, ConnectedAccountID must fail.
	noKey := baseAcc
	noKey.APIKey = composio.Secret{}
	if err := reg.Register("alice", noKey); err == nil {
		t.Fatal("Register without APIKey succeeded, want error")
	}
	noUser := baseAcc
	noUser.UserID = "   "
	if err := reg.Register("alice", noUser); err == nil {
		t.Fatal("Register without UserID succeeded, want error")
	}
	noCA := baseAcc
	noCA.ConnectedAccountID = ""
	if err := reg.Register("alice", noCA); err == nil {
		t.Fatal("Register without ConnectedAccountID succeeded, want error")
	}

	// Custom host without WithCustomHosts must fail.
	customHost := baseAcc
	customHost.BaseURL = "https://proxy.example.com"
	if err := reg.Register("alice", customHost); err == nil {
		t.Fatal("Register with custom host without WithCustomHosts succeeded, want error")
	}
	// Official host succeeds by default.
	officialHost := baseAcc
	officialHost.BaseURL = "https://backend.composio.dev"
	if err := reg.Register("alice", officialHost); err != nil {
		t.Fatalf("Register with official host: %v", err)
	}

	// Subject isolation: bob cannot see or resolve alice's account.
	if list := reg.List("bob"); len(list) != 0 {
		t.Fatalf("bob List = %v, want empty", list)
	}
	if _, err := reg.Resolve("bob", "canal"); err == nil {
		t.Fatal("bob resolved alice's account, want error")
	}
	accs, err := reg.ListAccounts(context.Background(), "alice")
	if err != nil || len(accs) != 1 || accs[0] != "canal" {
		t.Fatalf("ListAccounts(alice) = %v, %v; want [canal]", accs, err)
	}

	// WithCustomHosts allows loopback HTTP and custom HTTPS, rejects non-loopback HTTP and credentials in URL.
	customReg := youtubemcp.NewAccountRegistry(youtubemcp.WithCustomHosts())
	nonLoopbackHTTP := baseAcc
	nonLoopbackHTTP.BaseURL = "http://proxy.example.com"
	if err := customReg.Register("alice", nonLoopbackHTTP); err == nil {
		t.Fatal("Register plain http non-loopback succeeded, want error")
	}
	credsURL := baseAcc
	credsURL.BaseURL = "https://user:pass@backend.composio.dev"
	if err := customReg.Register("alice", credsURL); err == nil {
		t.Fatal("Register URL with credentials succeeded, want error")
	}
	badScheme := baseAcc
	badScheme.BaseURL = "ftp://backend.composio.dev"
	if err := customReg.Register("alice", badScheme); err == nil {
		t.Fatal("Register ftp scheme succeeded, want error")
	}
	loopbackHTTP := baseAcc
	loopbackHTTP.BaseURL = "http://127.0.0.1:8080"
	if err := customReg.Register("alice", loopbackHTTP); err != nil {
		t.Fatalf("Register loopback http with WithCustomHosts: %v", err)
	}
}

// TestConnectedAccountOwnershipVerification ensures server-side ownership and
// toolkit checks reject missing user_id, mismatched user_id, and non-YouTube toolkits.
func TestConnectedAccountOwnershipVerification(t *testing.T) {
	fakeSrv := newFakeYouTubeServer()
	defer fakeSrv.Close()

	h := newTestHarness(t, fakeSrv, nil)

	// Missing user_id -> rejected with not_found.
	fakeSrv.mu.Lock()
	fakeSrv.ownerUserID = ""
	fakeSrv.mu.Unlock()
	res := callTool(t, h, "youtube_list_channels", map[string]any{})
	if !res.isError || !strings.Contains(res.text, "not_found") {
		t.Fatalf("missing user_id: got isError=%v text=%s", res.isError, res.text)
	}

	// Mismatched user_id -> rejected with not_found.
	fakeSrv.mu.Lock()
	fakeSrv.ownerUserID = "user_bob"
	fakeSrv.mu.Unlock()
	res = callTool(t, h, "youtube_list_channels", map[string]any{})
	if !res.isError || !strings.Contains(res.text, "not_found") {
		t.Fatalf("mismatched user_id: got isError=%v text=%s", res.isError, res.text)
	}

	// Wrong toolkit -> rejected with forbidden.
	fakeSrv.mu.Lock()
	fakeSrv.ownerUserID = "user_alice"
	fakeSrv.toolkitSlug = "gmail"
	fakeSrv.mu.Unlock()
	res = callTool(t, h, "youtube_list_channels", map[string]any{})
	if !res.isError || !strings.Contains(res.text, "forbidden") {
		t.Fatalf("wrong toolkit: got isError=%v text=%s", res.isError, res.text)
	}

	// Valid ownership + youtube toolkit -> succeeds.
	fakeSrv.mu.Lock()
	fakeSrv.toolkitSlug = "youtube"
	fakeSrv.mu.Unlock()
	res = callTool(t, h, "youtube_list_channels", map[string]any{})
	if res.isError {
		t.Fatalf("valid ownership failed: %s", res.text)
	}
}

// TestDefaultReadOnlyToolsAndUntrustedContent exercises all 12 default
// read-only tools, Untrusted wrapping, stream-key redaction, empty lists as [],
// faithful complete flags, unknown totals omitted, ID mismatch rejection, and
// successful:false handling.
func TestDefaultReadOnlyToolsAndUntrustedContent(t *testing.T) {
	fakeSrv := newFakeYouTubeServer()
	defer fakeSrv.Close()

	h := newTestHarness(t, fakeSrv, nil)

	// 1. Default profile has 12 read-only tools (<= 14).
	tools, err := h.ListTools(context.Background())
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}
	if len(tools) != 12 {
		t.Fatalf("len(default tools) = %d, want 12", len(tools))
	}
	for _, tool := range tools {
		if tool.Annotations == nil || !tool.Annotations.ReadOnlyHint {
			t.Errorf("tool %s is not marked ReadOnlyHint=true", tool.Name)
		}
	}

	// 2. youtube_list_accounts (no secrets, complete: true).
	res := callTool(t, h, "youtube_list_accounts", map[string]any{})
	if res.isError || strings.Contains(res.text, "ak_test_key") || !strings.Contains(res.text, `"canal"`) {
		t.Fatalf("youtube_list_accounts: isError=%v text=%s", res.isError, res.text)
	}

	// 3. youtube_list_channels: Untrusted, RTMP redacted, nextPageToken -> complete: false.
	res = callTool(t, h, "youtube_list_channels", map[string]any{})
	if res.isError {
		t.Fatalf("youtube_list_channels: %s", res.text)
	}
	if strings.Contains(res.text, "my-live-key") || !strings.Contains(res.text, "[REDACTED_STREAM_URL]") {
		t.Fatalf("expected RTMP stream URL redacted, got: %s", res.text)
	}
	if !strings.Contains(res.text, `"complete":false`) {
		t.Fatalf("expected complete:false when nextPageToken is set, got: %s", res.text)
	}
	if !strings.Contains(res.text, `"untrusted_content":true`) {
		t.Fatalf("expected Untrusted wrapper in youtube_list_channels, got: %s", res.text)
	}

	// 4. youtube_get_channel_statistics: unknown subscriberCount/videoCount omitted (never 0).
	res = callTool(t, h, "youtube_get_channel_statistics", map[string]any{})
	if res.isError {
		t.Fatalf("youtube_get_channel_statistics: %s", res.text)
	}
	if strings.Contains(res.text, `"subscriber_count"`) || strings.Contains(res.text, `"video_count"`) {
		t.Fatalf("unknown totals must be omitted, not zero: %s", res.text)
	}
	if !strings.Contains(res.text, `"view_count":125000`) {
		t.Fatalf("expected view_count 125000, got: %s", res.text)
	}

	// 5. youtube_list_channel_videos: complete: true when nextPageToken is empty.
	res = callTool(t, h, "youtube_list_channel_videos", map[string]any{})
	if res.isError || !strings.Contains(res.text, `"complete":true`) || !strings.Contains(res.text, `"vid_001"`) {
		t.Fatalf("youtube_list_channel_videos: isError=%v text=%s", res.isError, res.text)
	}

	// 6. youtube_get_video_details: streamKey redacted, missing_ids present, valid ID match.
	res = callTool(t, h, "youtube_get_video_details", map[string]any{
		"video_ids": []string{"vid_001", "vid_missing"},
	})
	if res.isError {
		t.Fatalf("youtube_get_video_details: %s", res.text)
	}
	if strings.Contains(res.text, "supersecret123") || !strings.Contains(res.text, "[REDACTED_STREAM_KEY]") {
		t.Fatalf("expected streamKey redacted, got: %s", res.text)
	}
	if !strings.Contains(res.text, `"missing_ids":["vid_missing"]`) {
		t.Fatalf("expected missing_ids=[vid_missing], got: %s", res.text)
	}

	// 7. youtube_search.
	res = callTool(t, h, "youtube_search", map[string]any{"query": "golang", "type": "video"})
	if res.isError || !strings.Contains(res.text, `"complete":false`) || !strings.Contains(res.text, `"vid_001"`) {
		t.Fatalf("youtube_search: isError=%v text=%s", res.isError, res.text)
	}

	// 8. youtube_list_playlists (own + by ID).
	res = callTool(t, h, "youtube_list_playlists", map[string]any{})
	if res.isError || !strings.Contains(res.text, `"PL_001"`) {
		t.Fatalf("youtube_list_playlists: isError=%v text=%s", res.isError, res.text)
	}
	res = callTool(t, h, "youtube_list_playlists", map[string]any{"playlist_id": "PL_001"})
	if res.isError || !strings.Contains(res.text, `"PL_001"`) {
		t.Fatalf("youtube_list_playlists by ID: isError=%v text=%s", res.isError, res.text)
	}

	// 9. youtube_list_playlist_items.
	res = callTool(t, h, "youtube_list_playlist_items", map[string]any{"playlist_id": "PL_001"})
	if res.isError || !strings.Contains(res.text, `"PLI_001"`) {
		t.Fatalf("youtube_list_playlist_items: isError=%v text=%s", res.isError, res.text)
	}

	// 10. youtube_list_comments.
	res = callTool(t, h, "youtube_list_comments", map[string]any{"video_id": "vid_001"})
	if res.isError || !strings.Contains(res.text, `"comment_001"`) || !strings.Contains(res.text, `"untrusted_content":true`) {
		t.Fatalf("youtube_list_comments: isError=%v text=%s", res.isError, res.text)
	}

	// 11. youtube_list_comment_replies.
	res = callTool(t, h, "youtube_list_comment_replies", map[string]any{"parent_id": "comment_001"})
	if res.isError || !strings.Contains(res.text, `"reply_001"`) {
		t.Fatalf("youtube_list_comment_replies: isError=%v text=%s", res.isError, res.text)
	}

	// 12. youtube_query_analytics.
	res = callTool(t, h, "youtube_query_analytics", map[string]any{
		"start_date": "2026-12-20",
		"end_date":   "2026-12-21",
		"metrics":    "views",
		"dimensions": "day",
	})
	if res.isError || !strings.Contains(res.text, `"count":2`) || !strings.Contains(res.text, `"complete":true`) {
		t.Fatalf("youtube_query_analytics: isError=%v text=%s", res.isError, res.text)
	}

	// 13. youtube_list_caption_tracks.
	res = callTool(t, h, "youtube_list_caption_tracks", map[string]any{"video_id": "vid_001"})
	if res.isError || !strings.Contains(res.text, `"cap_pt_1"`) {
		t.Fatalf("youtube_list_caption_tracks: isError=%v text=%s", res.isError, res.text)
	}

	// 14. Empty lists serialize as [] (never null).
	fakeSrv.setOverride("YOUTUBE_LIST_USER_PLAYLISTS", map[string]any{})
	res = callTool(t, h, "youtube_list_playlists", map[string]any{})
	if res.isError {
		t.Fatalf("empty playlists error: %s", res.text)
	}
	var plOut map[string]json.RawMessage
	if err := json.Unmarshal([]byte(res.text), &plOut); err != nil {
		t.Fatalf("unmarshal empty playlists: %v", err)
	}
	if string(plOut["playlists"]) != "[]" {
		t.Fatalf("playlists = %s, want []", string(plOut["playlists"]))
	}
	fakeSrv.setOverride("YOUTUBE_LIST_USER_PLAYLISTS", nil)

	// 15. ID mismatch and empty ID rejection on read-by-ID tools.
	res = callTool(t, h, "youtube_get_video_details", map[string]any{"video_ids": []string{"vid_other"}})
	if !res.isError || !strings.Contains(res.text, "not_found") {
		t.Fatalf("swapped video ID: got isError=%v text=%s", res.isError, res.text)
	}
	fakeSrv.setOverride("YOUTUBE_GET_VIDEO_DETAILS_BATCH", map[string]any{
		"items": []any{map[string]any{"id": ""}},
	})
	res = callTool(t, h, "youtube_get_video_details", map[string]any{"video_ids": []string{"vid_001"}})
	if !res.isError || !strings.Contains(res.text, "not_found") {
		t.Fatalf("empty video ID: got isError=%v text=%s", res.isError, res.text)
	}
	fakeSrv.setOverride("YOUTUBE_GET_VIDEO_DETAILS_BATCH", nil)

	res = callTool(t, h, "youtube_list_playlists", map[string]any{"playlist_id": "PL_OTHER"})
	if !res.isError || !strings.Contains(res.text, "not_found") {
		t.Fatalf("swapped playlist ID: got isError=%v text=%s", res.isError, res.text)
	}
	res = callTool(t, h, "youtube_list_playlist_items", map[string]any{"playlist_id": "PL_OTHER"})
	if !res.isError || !strings.Contains(res.text, "not_found") {
		t.Fatalf("swapped playlist item playlistId: got isError=%v text=%s", res.isError, res.text)
	}
	res = callTool(t, h, "youtube_list_comments", map[string]any{"video_id": "vid_other"})
	if !res.isError || !strings.Contains(res.text, "not_found") {
		t.Fatalf("swapped comment videoId: got isError=%v text=%s", res.isError, res.text)
	}
	res = callTool(t, h, "youtube_list_comment_replies", map[string]any{"parent_id": "comment_other"})
	if !res.isError || !strings.Contains(res.text, "not_found") {
		t.Fatalf("swapped reply parentId: got isError=%v text=%s", res.isError, res.text)
	}
	res = callTool(t, h, "youtube_list_caption_tracks", map[string]any{"video_id": "vid_other"})
	if !res.isError || !strings.Contains(res.text, "not_found") {
		t.Fatalf("swapped caption videoId: got isError=%v text=%s", res.isError, res.text)
	}
	res = callTool(t, h, "youtube_get_channel_statistics", map[string]any{"channel_id": "UC_OTHER"})
	if !res.isError || !strings.Contains(res.text, "not_found") {
		t.Fatalf("swapped channel_id: got isError=%v text=%s", res.isError, res.text)
	}

	// 16. successful:false with HTTP 200 always returns an error and redacts stream URL.
	fakeSrv.setFailNext("YOUTUBE_SEARCH_YOU_TUBE", http.StatusOK, "")
	res = callTool(t, h, "youtube_search", map[string]any{"query": "golang"})
	if !res.isError || strings.Contains(res.text, "secret-key-999") {
		t.Fatalf("successful:false must error and redact stream URL: isError=%v text=%s", res.isError, res.text)
	}

	// 17. Invalid arguments rejected.
	res = callTool(t, h, "youtube_list_channels", map[string]any{"limit": 99})
	if !res.isError || !strings.Contains(res.text, "invalid_argument") {
		t.Fatalf("limit=99: got isError=%v text=%s", res.isError, res.text)
	}
	res = callTool(t, h, "youtube_list_comments", map[string]any{})
	if !res.isError || !strings.Contains(res.text, "invalid_argument") {
		t.Fatalf("list_comments without video_id/channel_id: got isError=%v text=%s", res.isError, res.text)
	}
	res = callTool(t, h, "youtube_query_analytics", map[string]any{
		"start_date": "2026-12-25",
		"end_date":   "2026-12-20",
		"metrics":    "views",
	})
	if !res.isError || !strings.Contains(res.text, "invalid_argument") {
		t.Fatalf("end_date < start_date: got isError=%v text=%s", res.isError, res.text)
	}
}
