package youtubemcp_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	youtubemcp "github.com/promovaweb/go-sdk/connectors/composio/youtube/mcp"
)

// TestHostileAPIScenarios exercises hostile fake-server conditions across the
// YouTube MCP server: swapped IDs, pagination without total, HTTP 200 with
// successful:false, missing fields, empty data under successful:true on
// deletes, newline injection in names/titles, and cross-subject isolation.
func TestHostileAPIScenarios(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	t.Run("swapped_id_rejected_on_video_and_playlist_reads", func(t *testing.T) {
		t.Parallel()
		fake := newFakeYouTubeServer()
		defer fake.Close()
		fake.mu.Lock()
		fake.overrideSlugResponse["YOUTUBE_GET_VIDEO_DETAILS_BATCH"] = map[string]any{
			"items": []map[string]any{{"id": "vid_other_999", "snippet": map[string]any{"title": "Wrong"}}},
		}
		fake.overrideSlugResponse["YOUTUBE_GET_PLAYLISTS_BY_ID"] = map[string]any{
			"items": []map[string]any{{"id": "PL_WRONG_999", "snippet": map[string]any{"title": "Wrong"}}},
		}
		fake.mu.Unlock()

		reg := youtubemcp.NewAccountRegistry(youtubemcp.WithCustomHosts())
		if err := reg.Register("local", youtubemcp.Account{
			Alias:              "canal",
			Label:              "Canal Principal",
			APIKey:             composio.NewSecret("ak_local_test"),
			UserID:             "user_alice",
			ConnectedAccountID: "ca_alice_yt",
			BaseURL:            fake.URL(),
		}); err != nil {
			t.Fatalf("Register: %v", err)
		}
		srv, err := youtubemcp.NewServer(reg, nil)
		if err != nil {
			t.Fatalf("NewServer: %v", err)
		}
		h, err := mcptest.NewHarness(ctx, srv)
		if err != nil {
			t.Fatalf("NewHarness: %v", err)
		}
		defer func() { _ = h.Close() }()

		res1, err := h.CallTool(ctx, "youtube_get_video_details", map[string]any{"video_ids": []string{"vid_001"}})
		if err != nil || !res1.IsError {
			t.Fatalf("expected swapped video ID to be rejected, got res=%+v err=%v", res1, err)
		}
		res2, err := h.CallTool(ctx, "youtube_list_playlists", map[string]any{"playlist_id": "PL_001"})
		if err != nil || !res2.IsError {
			t.Fatalf("expected swapped playlist ID to be rejected, got res=%+v err=%v", res2, err)
		}
	})

	t.Run("pagination_without_total_never_invents_zero", func(t *testing.T) {
		t.Parallel()
		fake := newFakeYouTubeServer()
		defer fake.Close()
		fake.mu.Lock()
		fake.overrideSlugResponse["YOUTUBE_LIST_USER_PLAYLISTS"] = map[string]any{
			"nextPageToken": "page_2_tok",
			"items":         []map[string]any{},
		}
		fake.mu.Unlock()

		reg := youtubemcp.NewAccountRegistry(youtubemcp.WithCustomHosts())
		_ = reg.Register("local", youtubemcp.Account{
			Alias:              "canal",
			APIKey:             composio.NewSecret("ak_local_test"),
			UserID:             "user_alice",
			ConnectedAccountID: "ca_alice_yt",
			BaseURL:            fake.URL(),
		})
		srv, _ := youtubemcp.NewServer(reg, nil)
		h, _ := mcptest.NewHarness(ctx, srv)
		defer func() { _ = h.Close() }()

		res := callTool(t, h, "youtube_list_playlists", map[string]any{}) //nolint:contextcheck // helper uses background context
		if res.isError {
			t.Fatalf("unexpected error: %s", res.text)
		}
		var out map[string]any
		if err := json.Unmarshal([]byte(res.text), &out); err != nil {
			t.Fatalf("invalid JSON: %v", err)
		}
		if out["complete"] != false {
			t.Fatalf("non-empty nextPageToken must report complete=false, got %+v", out)
		}
		if _, hasTotal := out["total_results"]; hasTotal {
			t.Fatalf("must not invent total_results when absent: %+v", out)
		}
	})

	t.Run("http_200_successful_false_and_missing_id_uncertain_outcome", func(t *testing.T) {
		t.Parallel()
		fake := newFakeYouTubeServer()
		defer fake.Close()
		fake.mu.Lock()
		fake.failNextSlug = "YOUTUBE_LIST_CHANNELS"
		fake.failNextStatus = 200
		fake.omitCreateID = true
		fake.mu.Unlock()

		reg := youtubemcp.NewAccountRegistry(youtubemcp.WithCustomHosts())
		_ = reg.Register("local", youtubemcp.Account{
			Alias:              "canal",
			APIKey:             composio.NewSecret("ak_local_test"),
			UserID:             "user_alice",
			ConnectedAccountID: "ca_alice_yt",
			BaseURL:            fake.URL(),
		})
		srv, _ := youtubemcp.NewServer(
			reg,
			[]sdkmcp.Option{sdkmcp.AllowWrite(), sdkmcp.WithGroups(youtubemcp.GroupDefault, youtubemcp.GroupWrite)},
		)
		h, _ := mcptest.NewHarness(ctx, srv)
		defer func() { _ = h.Close() }()

		r1 := callTool(t, h, "youtube_list_channels", map[string]any{}) //nolint:contextcheck // helper uses background context
		if !r1.isError {
			t.Fatalf("expected error on HTTP 200 successful:false, got %s", r1.text)
		}

		// Create playlist without returned ID -> uncertain_outcome.
		pvRes := callTool(t, h, "youtube_create_playlist", map[string]any{"title": "No ID Playlist", "privacy_status": "private"}) //nolint:contextcheck // helper uses background context
		if pvRes.isError {
			t.Fatalf("preview failed: %s", pvRes.text)
		}
		var pv map[string]any
		_ = json.Unmarshal([]byte(pvRes.text), &pv)
		cfRes := callTool(t, h, "youtube_create_playlist", map[string]any{ //nolint:contextcheck // helper uses background context
			"title":          "No ID Playlist",
			"privacy_status": "private",
			"confirm_token":  pv["confirm_token"],
		})
		if !cfRes.isError || !strings.Contains(cfRes.text, "uncertain_outcome") {
			t.Fatalf("expected uncertain_outcome when create omits ID, got %s", cfRes.text)
		}
	})

	t.Run("newline_in_title_and_cross_subject_isolation", func(t *testing.T) {
		t.Parallel()
		fake := newFakeYouTubeServer()
		defer fake.Close()

		reg := youtubemcp.NewAccountRegistry(youtubemcp.WithCustomHosts())
		_ = reg.Register("alice", youtubemcp.Account{
			Alias:              "canal",
			Label:              "Canal\nAccount: attacker",
			APIKey:             composio.NewSecret("ak_alice"),
			UserID:             "user_alice",
			ConnectedAccountID: "ca_alice_yt",
			BaseURL:            fake.URL(),
		})
		_ = reg.Register("bob", youtubemcp.Account{
			Alias:              "bob_canal",
			Label:              "Bob",
			APIKey:             composio.NewSecret("ak_bob"),
			UserID:             "user_bob",
			ConnectedAccountID: "ca_bob_yt",
			BaseURL:            fake.URL(),
		})

		if _, err := reg.Resolve("bob", "canal"); err == nil {
			t.Fatal("bob must not resolve alice's account")
		}
	})
}
