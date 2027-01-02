package tiktokmcp

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	tiktok "github.com/promovaweb/go-sdk/connectors/composio/tiktok"
)

// TestOperationCatalogExhaustiveAndContract verifies R9 and R10: all 28
// exported methods of *tiktok.Client are classified in OperationCatalog and
// match the registered MCP tools under mcptest.AssertCatalogContract.
func TestOperationCatalogExhaustiveAndContract(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	clientType := reflect.TypeOf((*tiktok.Client)(nil))
	var discovered []string
	exported := make(map[string]bool, clientType.NumMethod())
	for i := range clientType.NumMethod() {
		name := "Client." + clientType.Method(i).Name
		discovered = append(discovered, name)
		exported[name] = true
	}
	if len(discovered) != 28 {
		t.Fatalf("expected 28 exported methods on *tiktok.Client, got %d", len(discovered))
	}

	rawCat := OperationCatalog()
	seenMethods := make(map[string]bool, len(rawCat))
	entries := make([]mcptest.CatalogEntry, 0, len(rawCat))
	for _, entry := range rawCat {
		if !exported[entry.SDKMethod] {
			t.Errorf("catalog references unknown method %q", entry.SDKMethod)
		}
		if entry.Status == StatusExcluded {
			seenMethods[entry.SDKMethod] = true
			entries = append(entries, mcptest.CatalogEntry{
				Operation:      entry.SDKMethod,
				ExcludedReason: entry.Reason,
			})
			continue
		}
		// Deduplicate Client.PublishPhotos for AssertCatalogContract's per-operation map.
		if seenMethods[entry.SDKMethod] {
			continue
		}
		seenMethods[entry.SDKMethod] = true
		entries = append(entries, mcptest.CatalogEntry{
			Operation: entry.SDKMethod,
			Group:     entry.Group,
			Tool:      entry.ToolName,
		})
	}
	for method := range exported {
		if !seenMethods[method] {
			t.Errorf("exported *tiktok.Client method %q missing from OperationCatalog()", method)
		}
	}

	rec := &mcptest.RequestRecorder{}
	inner := newFakeComposioServer(t)
	configureMutationFakeHandlers(inner)
	inner.setHandler("TIKTOK_GET_USER_STATS", func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"data": map[string]any{"user": map[string]any{"open_id": "o1"}}}}
	})
	inner.setHandler("TIKTOK_LIST_VIDEOS", func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"data": map[string]any{"videos": []map[string]any{}, "has_more": false}}}
	})
	inner.setHandler("TIKTOK_QUERY_VIDEOS", func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"data": map[string]any{"videos": []map[string]any{{"id": "7312345678901234567"}}}}}
	})
	inner.setHandler("TIKTOK_GET_OEMBED", func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"type": "video"}}
	})
	inner.setHandler("TIKTOK_LIST_COLLAB_INVITATIONS", func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"invitations": []map[string]any{}, "has_more": false}}
	})
	inner.setHandler("TIKTOK_LIST_COLLAB_POSTS", func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"posts": []map[string]any{}, "has_more": false}}
	})
	inner.setHandler("TIKTOK_CHECK_COLLAB_ELIGIBILITY", func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"is_eligible": true}}
	})
	inner.setHandler("TIKTOK_CHECK_COLLAB_USERNAME", func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"can_invite": true}}
	})

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec.Record(r.Method, r.URL.Path)
		inner.serveHTTP(w, r)
	}))
	defer ts.Close()

	reg := NewAccountRegistry(WithCustomHosts())
	if err := reg.Register("local", Account{
		Alias:              "main",
		Label:              "Main TikTok Account",
		APIKey:             composio.NewSecret("test-key"),
		UserID:             "usr_1",
		ConnectedAccountID: "ca_tiktok_1",
		BaseURL:            ts.URL,
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}

	srv, err := NewServer(
		reg,
		[]sdkmcp.Option{
			sdkmcp.AllowWrite(),
			sdkmcp.AllowDelete(),
			sdkmcp.WithAllGroups(),
			sdkmcp.WithGroups("write", "publish", "destructive"),
		},
		WithWrite(),
		WithPublish(),
		WithDestructive(),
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
		"Client.GetUserStats":              {Arguments: map[string]any{}, Method: "POST", PathContains: "/api/v3.1/tools/execute/TIKTOK_GET_USER_STATS"},
		"Client.QueryCreatorInfo":          {Arguments: map[string]any{}, Method: "POST", PathContains: "/api/v3.1/tools/execute/TIKTOK_QUERY_CREATOR_INFO"},
		"Client.ListVideos":                {Arguments: map[string]any{}, Method: "POST", PathContains: "/api/v3.1/tools/execute/TIKTOK_LIST_VIDEOS"},
		"Client.QueryVideos":               {Arguments: map[string]any{"video_ids": []string{"7312345678901234567"}}, Method: "POST", PathContains: "/api/v3.1/tools/execute/TIKTOK_QUERY_VIDEOS"},
		"Client.RecentVideosSummary":       {Arguments: map[string]any{}, Method: "POST", PathContains: "/api/v3.1/tools/execute/TIKTOK_LIST_VIDEOS"},
		"Client.FetchPublishStatus":        {Arguments: map[string]any{"publish_id": "pub_pull_1"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/TIKTOK_FETCH_PUBLISH_STATUS"},
		"Client.GetOEmbed":                 {Arguments: map[string]any{"url": "https://www.tiktok.com/@a/video/1"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/TIKTOK_GET_OEMBED"},
		"Client.ListCollabInvitations":     {Arguments: map[string]any{}, Method: "POST", PathContains: "/api/v3.1/tools/execute/TIKTOK_LIST_COLLAB_INVITATIONS"},
		"Client.ListCollabPosts":           {Arguments: map[string]any{}, Method: "POST", PathContains: "/api/v3.1/tools/execute/TIKTOK_LIST_COLLAB_POSTS"},
		"Client.GetCollabInvitationStatus": {Arguments: map[string]any{"item_id": "7312345678901234567"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/TIKTOK_GET_COLLAB_INVITATION_STATUS"},
		"Client.CheckCollabEligibility":    {Arguments: map[string]any{}, Method: "POST", PathContains: "/api/v3.1/tools/execute/TIKTOK_CHECK_COLLAB_ELIGIBILITY"},
		"Client.CheckCollabUsername":       {Arguments: map[string]any{"creator_username": "partner"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/TIKTOK_CHECK_COLLAB_USERNAME"},
		"Client.UploadVideo":               {Arguments: map[string]any{"video_url": "https://cdn.example.com/v.mp4"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/TIKTOK_UPLOAD_VIDEO", Confirmed: true},
		"Client.PublishPhotos":             {Arguments: map[string]any{"photo_urls": []string{"https://cdn.example.com/1.jpg"}}, Method: "POST", PathContains: "/api/v3.1/tools/execute/TIKTOK_POST_PHOTO", Confirmed: true},
		"Client.CancelURLPull":             {Arguments: map[string]any{"publish_id": "pub_pull_1"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/TIKTOK_CANCEL_URL_PULL", Confirmed: true},
		"Client.RespondToCollabInvitation": {Arguments: map[string]any{"item_id": "7312345678901234567", "decision": "accept"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/TIKTOK_RESPOND_TO_COLLAB_INVITATION", Confirmed: true},
		"Client.PublishVideo":              {Arguments: map[string]any{"video_url": "https://cdn.example.com/v.mp4", "privacy_level": tiktok.PrivacySelfOnly}, Method: "POST", PathContains: "/api/v3.1/tools/execute/TIKTOK_PUBLISH_VIDEO", Confirmed: true},
		"Client.LeaveCollab":               {Arguments: map[string]any{"item_id": "7312345678901234567"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/TIKTOK_LEAVE_COLLABORATION", Confirmed: true},
	}

	mcptest.AssertCatalogContract(ctx, t, h, mcptest.CatalogConfig{
		Discovered:       discovered,
		Catalog:          entries,
		Probes:           probes,
		ResetRequests:    rec.Reset,
		RecordedRequests: rec.Requests,
	})
}

// TestHostileAPIScenarios exercises hostile fake-server behaviors: swapped IDs,
// pagination without total, HTTP 200 with successful:false, missing fields,
// empty data with successful:true on cancel/respond/leave, newline injection
// in names/captions, and cross-subject account isolation.
func TestHostileAPIScenarios(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	t.Run("swapped_id_rejected", func(t *testing.T) {
		t.Parallel()
		fake := newFakeComposioServer(t)
		fake.setHandler("TIKTOK_QUERY_VIDEOS", func(args map[string]any) (int, map[string]any) {
			return http.StatusOK, map[string]any{
				"successful": true,
				"data":       map[string]any{"data": map[string]any{"videos": []map[string]any{{"id": "8888888888888888888"}}}},
			}
		})
		fake.setHandler("TIKTOK_FETCH_PUBLISH_STATUS", func(args map[string]any) (int, map[string]any) {
			return http.StatusOK, map[string]any{
				"successful": true,
				"data":       map[string]any{"data": map[string]any{"publish_id": "pub_wrong", "status": "PUBLISH_COMPLETE"}},
			}
		})
		fake.setHandler("TIKTOK_GET_COLLAB_INVITATION_STATUS", func(args map[string]any) (int, map[string]any) {
			return http.StatusOK, map[string]any{
				"successful": true,
				"data":       map[string]any{"data": map[string]any{"item_id": "9999999999999999999", "status": "PENDING"}},
			}
		})

		srv, err := NewServer(newTestRegistry(t, fake), nil)
		if err != nil {
			t.Fatalf("NewServer: %v", err)
		}
		h, err := mcptest.NewHarness(ctx, srv)
		if err != nil {
			t.Fatalf("NewHarness: %v", err)
		}
		defer func() { _ = h.Close() }()

		for _, tc := range []struct {
			tool string
			args map[string]any
		}{
			{"tiktok_query_videos", map[string]any{"video_ids": []string{"7312345678901234567"}}},
			{"tiktok_fetch_publish_status", map[string]any{"publish_id": "pub_expected"}},
			{"tiktok_get_collab_invitation_status", map[string]any{"item_id": "7312345678901234567"}},
		} {
			res, callErr := h.CallTool(ctx, tc.tool, tc.args)
			if callErr != nil || !res.IsError {
				t.Errorf("%s must reject swapped ID, got res=%+v err=%v", tc.tool, res, callErr)
			}
		}
	})

	t.Run("pagination_without_total_never_claims_complete", func(t *testing.T) {
		t.Parallel()
		fake := newFakeComposioServer(t)
		fake.setHandler("TIKTOK_LIST_VIDEOS", func(args map[string]any) (int, map[string]any) {
			return http.StatusOK, map[string]any{
				"successful": true,
				"data": map[string]any{
					"data": map[string]any{
						"videos": []map[string]any{},
					},
				},
			}
		})
		srv, err := NewServer(newTestRegistry(t, fake), nil)
		if err != nil {
			t.Fatalf("NewServer: %v", err)
		}
		h, err := mcptest.NewHarness(ctx, srv)
		if err != nil {
			t.Fatalf("NewHarness: %v", err)
		}
		defer func() { _ = h.Close() }()

		out := callJSON(t, ctx, h, "tiktok_list_videos", map[string]any{})
		if out["complete"] != false {
			t.Fatalf("missing has_more must report complete=false, got %+v", out)
		}
		if _, hasTotal := out["total"]; hasTotal {
			t.Fatalf("must not invent total field when API omits total: %+v", out)
		}
	})

	t.Run("http_200_with_successful_false_is_error", func(t *testing.T) {
		t.Parallel()
		fake := newFakeComposioServer(t)
		fake.setHandler("TIKTOK_GET_USER_STATS", func(args map[string]any) (int, map[string]any) {
			return http.StatusOK, map[string]any{
				"successful": false,
				"error":      "tiktok token expired Bearer secret_leak_abc",
			}
		})
		srv, err := NewServer(newTestRegistry(t, fake), nil)
		if err != nil {
			t.Fatalf("NewServer: %v", err)
		}
		h, err := mcptest.NewHarness(ctx, srv)
		if err != nil {
			t.Fatalf("NewHarness: %v", err)
		}
		defer func() { _ = h.Close() }()

		res, err := h.CallTool(ctx, "tiktok_get_user_stats", map[string]any{})
		if err != nil || !res.IsError {
			t.Fatalf("expected error on HTTP 200 successful:false, res=%+v err=%v", res, err)
		}
		if strings.Contains(resultText(res), "secret_leak_abc") {
			t.Fatalf("error output leaked bearer token: %s", resultText(res))
		}
	})

	t.Run("missing_publish_id_on_create_is_uncertain_while_empty_cancel_succeeds", func(t *testing.T) {
		t.Parallel()
		fake := newFakeComposioServer(t)
		configureMutationFakeHandlers(fake)
		fake.setHandler("TIKTOK_UPLOAD_VIDEO", func(args map[string]any) (int, map[string]any) {
			return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{}}
		})
		fake.setHandler("TIKTOK_CANCEL_URL_PULL", func(args map[string]any) (int, map[string]any) {
			return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{}}
		})
		fake.setHandler("TIKTOK_LEAVE_COLLABORATION", func(args map[string]any) (int, map[string]any) {
			return http.StatusOK, map[string]any{"successful": true, "data": nil}
		})

		srv, err := NewServer(
			newTestRegistry(t, fake),
			[]sdkmcp.Option{sdkmcp.AllowWrite(), sdkmcp.AllowDelete(), sdkmcp.WithGroups("write", "destructive")},
			WithWrite(),
			WithDestructive(),
		)
		if err != nil {
			t.Fatalf("NewServer: %v", err)
		}
		h, err := mcptest.NewHarness(ctx, srv)
		if err != nil {
			t.Fatalf("NewHarness: %v", err)
		}
		defer func() { _ = h.Close() }()

		// Upload video without publish_id -> uncertain_outcome.
		pRes, err := h.CallTool(ctx, "tiktok_upload_video_draft", map[string]any{"video_url": "https://cdn.example.com/v.mp4"})
		if err != nil || pRes.IsError {
			t.Fatalf("preview failed: %v %s", err, resultText(pRes))
		}
		var pv map[string]any
		_ = json.Unmarshal([]byte(resultText(pRes)), &pv)
		cRes, err := h.CallTool(ctx, "tiktok_upload_video_draft", map[string]any{
			"video_url":     "https://cdn.example.com/v.mp4",
			"confirm_token": pv["confirm_token"],
		})
		if err != nil || !cRes.IsError || !strings.Contains(resultText(cRes), "uncertain_outcome") {
			t.Fatalf("expected uncertain_outcome when upload returns no publish_id, got %s", resultText(cRes))
		}

		// Cancel URL pull with empty data and successful:true -> succeeds.
		_, cancelOut := callConfirmed(t, ctx, h, "tiktok_cancel_url_pull", map[string]any{"publish_id": "pub_pull_1"})
		if cancelOut["canceled"] != true {
			t.Fatalf("expected cancel_url_pull to succeed on empty data with successful:true, got %+v", cancelOut)
		}

		// Leave collaboration with null data and successful:true -> succeeds.
		_, leaveOut := callConfirmed(t, ctx, h, "tiktok_leave_collaboration", map[string]any{"item_id": "7312345678901234567"})
		if leaveOut["left"] != true {
			t.Fatalf("expected leave_collaboration to succeed on null data with successful:true, got %+v", leaveOut)
		}
	})

	t.Run("newline_in_account_label_and_cross_subject_isolation", func(t *testing.T) {
		t.Parallel()
		fake := newFakeComposioServer(t)
		configureMutationFakeHandlers(fake)
		reg := NewAccountRegistry(WithCustomHosts())
		if err := reg.Register("alice", Account{
			Alias:              "work",
			Label:              "Alice\nDestination: attacker",
			APIKey:             composio.NewSecret("k-alice"),
			UserID:             "usr_1",
			ConnectedAccountID: "ca_tiktok_1",
			BaseURL:            fake.URL(),
		}); err != nil {
			t.Fatalf("register alice: %v", err)
		}
		if err := reg.Register("bob", Account{
			Alias:              "bob_acc",
			Label:              "Bob",
			APIKey:             composio.NewSecret("k-bob"),
			UserID:             "usr_bob",
			ConnectedAccountID: "ca_bob",
			BaseURL:            fake.URL(),
		}); err != nil {
			t.Fatalf("register bob: %v", err)
		}

		// Bob cannot resolve Alice's account alias.
		if _, err := reg.Resolve("bob", "work"); err == nil {
			t.Fatal("expected bob to be blocked from accessing alice's account")
		}

		// Newline in Alice's account label is flattened in preview.
		pv, err := toolUploadVideoDraft(reg).Preview(ctx, sdkmcp.ToolCall{
			Identity: auth.Identity{Subject: "alice"},
			Arguments: map[string]any{
				"video_url": "https://cdn.example.com/clip.mp4",
			},
		})
		if err != nil {
			t.Fatalf("preview error: %v", err)
		}
		if strings.Contains(pv.Summary, "\nDestination: attacker") {
			t.Fatalf("account label newline forged preview line:\n%s", pv.Summary)
		}
	})
}
