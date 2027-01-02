package youtubemcp_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	youtube "github.com/promovaweb/go-sdk/connectors/composio/youtube"
	youtubemcp "github.com/promovaweb/go-sdk/connectors/composio/youtube/mcp"
)

// TestOperationCatalogExhaustiveAndContract verifies R9 and R10: every
// exported method on *youtube.Client is classified in OperationCatalog with
// objective exclusion reasons and passes mcptest.AssertCatalogContract.
func TestOperationCatalogExhaustiveAndContract(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	clientType := reflect.TypeOf((*youtube.Client)(nil))
	var discovered []string
	exported := make(map[string]bool, clientType.NumMethod())
	for i := range clientType.NumMethod() {
		name := "Client." + clientType.Method(i).Name
		discovered = append(discovered, name)
		exported[name] = true
	}

	rawCat := youtubemcp.OperationCatalog()
	seen := make(map[string]bool, len(rawCat))
	entries := make([]mcptest.CatalogEntry, 0, len(rawCat))
	for _, e := range rawCat {
		if !exported[e.SDKMethod] {
			t.Errorf("catalog references unknown method %q", e.SDKMethod)
		}
		if e.Status == youtubemcp.StatusExcluded {
			seen[e.SDKMethod] = true
			if strings.TrimSpace(e.Reason) == "" {
				t.Errorf("excluded method %q missing Reason", e.SDKMethod)
			}
			entries = append(entries, mcptest.CatalogEntry{
				Operation:      e.SDKMethod,
				ExcludedReason: e.Reason,
			})
			continue
		}
		// Deduplicate Client.UpdateVideo (exposed by both update_video_metadata and set_video_privacy).
		if seen[e.SDKMethod] {
			continue
		}
		seen[e.SDKMethod] = true
		entries = append(entries, mcptest.CatalogEntry{
			Operation: e.SDKMethod,
			Group:     e.Group,
			Tool:      e.ToolName,
		})
	}
	for method := range exported {
		if !seen[method] {
			t.Errorf("exported *youtube.Client method %q missing from OperationCatalog()", method)
		}
	}

	rec := &mcptest.RequestRecorder{}
	inner := newFakeYouTubeServer()
	defer inner.Close()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec.Record(r.Method, r.URL.Path)
		inner.handle(w, r)
	}))
	defer ts.Close()

	reg := youtubemcp.NewAccountRegistry(youtubemcp.WithCustomHosts())
	if err := reg.Register("local", youtubemcp.Account{
		Alias:              "canal",
		Label:              "Canal Principal",
		APIKey:             composio.NewSecret("ak_local_test"),
		UserID:             "user_alice",
		ConnectedAccountID: "ca_alice_yt",
		BaseURL:            ts.URL,
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}

	srv, err := youtubemcp.NewServer(
		reg,
		[]sdkmcp.Option{
			sdkmcp.AllowWrite(),
			sdkmcp.AllowDelete(),
			sdkmcp.WithAllGroups(),
			sdkmcp.WithGroups(youtubemcp.GroupWrite, youtubemcp.GroupPublish, youtubemcp.GroupComments, youtubemcp.GroupDelete),
		},
		youtubemcp.WithPublish(),
		youtubemcp.WithComments(),
		youtubemcp.WithDelete(),
	)
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	h, err := mcptest.NewHarness(ctx, srv)
	if err != nil {
		t.Fatalf("NewHarness: %v", err)
	}
	defer func() { _ = h.Close() }()

	probes := map[string]mcptest.RouteProbe{
		"Client.ListChannels":         {Arguments: map[string]any{}, Method: "POST", PathContains: "/api/v3.1/tools/execute/YOUTUBE_LIST_CHANNELS"},
		"Client.GetChannelStatistics": {Arguments: map[string]any{}, Method: "POST", PathContains: "/api/v3.1/tools/execute/YOUTUBE_GET_CHANNEL_STATISTICS"},
		"Client.ListChannelVideos":    {Arguments: map[string]any{"channel_id": "UC1234567890123456789012"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/YOUTUBE_LIST_CHANNEL_VIDEOS"},
		"Client.GetVideoDetailsBatch": {Arguments: map[string]any{"video_ids": []string{"vid_001"}}, Method: "POST", PathContains: "/api/v3.1/tools/execute/YOUTUBE_GET_VIDEO_DETAILS_BATCH"},
		"Client.Search":               {Arguments: map[string]any{"query": "golang"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/YOUTUBE_SEARCH_YOU_TUBE"},
		"Client.ListUserPlaylists":    {Arguments: map[string]any{}, Method: "POST", PathContains: "/api/v3.1/tools/execute/YOUTUBE_LIST_USER_PLAYLISTS"},
		"Client.GetPlaylistsByID":     {Arguments: map[string]any{"playlist_id": "PL_001"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/YOUTUBE_GET_PLAYLISTS_BY_ID"},
		"Client.ListPlaylistItems":    {Arguments: map[string]any{"playlist_id": "PL_001"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/YOUTUBE_LIST_PLAYLIST_ITEMS"},
		"Client.ListCommentThreads":   {Arguments: map[string]any{"video_id": "vid_001"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/YOUTUBE_LIST_COMMENT_THREADS2"},
		"Client.ListCommentReplies":   {Arguments: map[string]any{"parent_id": "comment_001"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/YOUTUBE_LIST_COMMENTS"},
		"Client.QueryAnalytics":       {Arguments: map[string]any{"start_date": "2027-01-01", "end_date": "2027-01-10", "metrics": "views"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/YOUTUBE_QUERY_ANALYTICS"},
		"Client.ListCaptionTracks":    {Arguments: map[string]any{"video_id": "vid_001"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/YOUTUBE_LIST_CAPTION_TRACK"},
		"Client.CreatePlaylist":       {Arguments: map[string]any{"title": "New Course", "privacy_status": "private"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/YOUTUBE_CREATE_PLAYLIST", Confirmed: true},
		"Client.UpdatePlaylist":       {Arguments: map[string]any{"playlist_id": "PL_001", "title": "Updated Playlist"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/YOUTUBE_UPDATE_PLAYLIST", Confirmed: true},
		"Client.AddVideoToPlaylist":   {Arguments: map[string]any{"playlist_id": "PL_001", "video_id": "vid_001"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/YOUTUBE_ADD_VIDEO_TO_PLAYLIST", Confirmed: true},
		"Client.UpdateVideo":          {Arguments: map[string]any{"video_id": "vid_001", "title": "Updated Title"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/YOUTUBE_UPDATE_VIDEO", Confirmed: true},
		"Client.CreateComment":        {Arguments: map[string]any{"video_id": "vid_001", "text": "Great video!"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/YOUTUBE_POST_COMMENT", Confirmed: true},
		"Client.CreateCommentReply":   {Arguments: map[string]any{"parent_id": "comment_001", "text": "Thanks!"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/YOUTUBE_CREATE_COMMENT_REPLY", Confirmed: true},
		"Client.UpdateComment":        {Arguments: map[string]any{"comment_id": "comment_001", "text": "Edited comment"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/YOUTUBE_UPDATE_COMMENT", Confirmed: true},
		"Client.DeleteVideo":          {Arguments: map[string]any{"video_id": "vid_001"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/YOUTUBE_DELETE_VIDEO", Confirmed: true},
		"Client.DeletePlaylist":       {Arguments: map[string]any{"playlist_id": "PL_001"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/YOUTUBE_DELETE_PLAYLIST", Confirmed: true},
		"Client.DeletePlaylistItem":   {Arguments: map[string]any{"playlist_item_id": "PLI_001", "playlist_id": "PL_001"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/YOUTUBE_DELETE_PLAYLIST_ITEM", Confirmed: true},
		"Client.DeleteComment":        {Arguments: map[string]any{"comment_id": "comment_001"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/YOUTUBE_DELETE_COMMENT", Confirmed: true},
	}

	mcptest.AssertCatalogContract(ctx, t, h, mcptest.CatalogConfig{
		Discovered:       discovered,
		Catalog:          entries,
		Probes:           probes,
		ResetRequests:    rec.Reset,
		RecordedRequests: rec.Requests,
	})
}
