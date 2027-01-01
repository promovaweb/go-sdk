package tiktok

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
)

// newTestClient spins up a fake Composio server handled by h and returns a
// configured TikTok Client.
func newTestClient(t *testing.T, h http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)

	base, err := composio.NewClient(
		composio.WithAPIKey(composio.NewSecret("test-api-key")),
		composio.WithBaseURL(srv.URL),
	)
	if err != nil {
		t.Fatalf("new composio client: %v", err)
	}
	client, err := NewClient(base)
	if err != nil {
		t.Fatalf("new tiktok client: %v", err)
	}
	return client
}

// TestNewClientAndOptions verifies NewClient validation and option handling.
func TestNewClientAndOptions(t *testing.T) {
	t.Parallel()

	if _, err := NewClient(nil); err == nil {
		t.Fatal("expected error for nil base client")
	}

	base, err := composio.NewClient(composio.WithAPIKey(composio.NewSecret("k")))
	if err != nil {
		t.Fatalf("new base: %v", err)
	}

	if _, optErr := NewClient(base, nil); optErr == nil {
		t.Fatal("expected error for nil option")
	}
	if _, optErr := NewClient(base, WithVersion("  ")); optErr == nil {
		t.Fatal("expected error for empty version")
	}
	if _, optErr := NewClient(base, WithConnectedAccountID("  ")); optErr == nil {
		t.Fatal("expected error for empty connected account id")
	}
	if _, optErr := NewClient(base, WithUserID("  ")); optErr == nil {
		t.Fatal("expected error for empty user id")
	}

	c, err := NewClient(base,
		WithVersion(" 20261229_00 "),
		WithConnectedAccountID(" ca_123 "),
		WithUserID(" usr_456 "),
	)
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}
	if c.Version() != "20261229_00" {
		t.Fatalf("Version() = %q, want 20261229_00", c.Version())
	}
	if c.connectedAccountID != "ca_123" || c.userID != "usr_456" {
		t.Fatalf("unexpected defaults: ca=%q user=%q", c.connectedAccountID, c.userID)
	}
}

// TestNewClientFromEnv verifies environment loading and option precedence.
func TestNewClientFromEnv(t *testing.T) {
	t.Setenv("COMPOSIO_API_KEY", "")
	if _, err := NewClientFromEnv(); err == nil {
		t.Fatal("expected error when COMPOSIO_API_KEY is missing")
	}

	t.Setenv("COMPOSIO_API_KEY", "test-key")
	t.Setenv("COMPOSIO_TIKTOK_CONNECTED_ACCOUNT_ID", "ca_env")
	t.Setenv("COMPOSIO_TIKTOK_USER_ID", "user_env")
	t.Setenv("COMPOSIO_TIKTOK_VERSION", "20261230_00")

	c, err := NewClientFromEnv()
	if err != nil {
		t.Fatalf("NewClientFromEnv failed: %v", err)
	}
	if c.connectedAccountID != "ca_env" || c.userID != "user_env" || c.Version() != "20261230_00" {
		t.Fatalf("unexpected env config: ca=%q user=%q ver=%q", c.connectedAccountID, c.userID, c.Version())
	}

	c2, err := NewClientFromEnv(WithVersion("20261231_00"))
	if err != nil {
		t.Fatalf("NewClientFromEnv override failed: %v", err)
	}
	if c2.Version() != "20261231_00" {
		t.Fatalf("Version() = %q, want 20261231_00", c2.Version())
	}
}

// TestToolResultDecodeAndUnwrap verifies ToolResult.Decode and unwrapToolData.
func TestToolResultDecodeAndUnwrap(t *testing.T) {
	t.Parallel()

	var dst map[string]string
	if err := (ToolResult{}).Decode(&dst); err == nil {
		t.Fatal("expected error on empty ToolResult")
	}

	r1 := ToolResult{Data: json.RawMessage(`{"ok":"yes"}`)}
	if err := r1.Decode(&dst); err != nil || dst["ok"] != "yes" {
		t.Fatalf("Decode object failed: dst=%v err=%v", dst, err)
	}

	r2 := ToolResult{Data: json.RawMessage(`"{\"ok\":\"from-string\"}"`)}
	dst = nil
	if err := r2.Decode(&dst); err != nil || dst["ok"] != "from-string" {
		t.Fatalf("Decode quoted JSON failed: dst=%v err=%v", dst, err)
	}

	raw := unwrapToolData(json.RawMessage(`"plain-text"`))
	if string(raw) != `"plain-text"` {
		t.Fatalf("unwrapToolData plain string = %q", string(raw))
	}
}

// TestExecuteMarshalErrorAndDefaultSleep verifies marshal failures and sleep cancellation.
func TestExecuteMarshalErrorAndDefaultSleep(t *testing.T) {
	t.Parallel()

	c := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	if _, _, err := c.execute(context.Background(), SlugListVideos, math.NaN()); err == nil {
		t.Fatal("expected marshal error for NaN")
	}

	if err := defaultSleep(context.Background(), time.Millisecond); err != nil {
		t.Fatalf("defaultSleep failed: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := defaultSleep(ctx, time.Second); !errors.Is(err, context.Canceled) {
		t.Fatalf("defaultSleep canceled = %v, want context.Canceled", err)
	}
}

// TestAllGeneratedToolsAndValidations exercises required checks and happy paths for all 22 tools.
func TestAllGeneratedToolsAndValidations(t *testing.T) {
	t.Parallel()

	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"successful":true,"data":{"ok":true},"log_id":"log_tool"}`))
	})
	ctx := context.Background()

	// Validation errors for required parameters across all generated tools.
	if _, _, err := c.AddDataRequest(ctx, AddDataRequestParams{}); err == nil {
		t.Fatal("expected error for missing data_format")
	}
	if _, _, err := c.AddDataRequest(ctx, AddDataRequestParams{DataFormat: "json"}); err == nil {
		t.Fatal("expected error for nil category_selection_list")
	}
	if _, _, err := c.CancelDataRequest(ctx, CancelDataRequestParams{}); err == nil {
		t.Fatal("expected error for missing request_id")
	}
	if _, _, err := c.CancelURLPull(ctx, CancelURLPullParams{}); err == nil {
		t.Fatal("expected error for missing publish_id")
	}
	if _, _, err := c.CheckCollabUsername(ctx, CheckCollabUsernameParams{}); err == nil {
		t.Fatal("expected error for missing creator_username")
	}
	if _, _, err := c.CheckDataRequest(ctx, CheckDataRequestParams{}); err == nil {
		t.Fatal("expected error for missing fields")
	}
	if _, _, err := c.CheckDataRequest(ctx, CheckDataRequestParams{Fields: "status"}); err == nil {
		t.Fatal("expected error for missing request_id")
	}
	if _, _, err := c.DownloadUserData(ctx, DownloadUserDataParams{}); err == nil {
		t.Fatal("expected error for missing request_id")
	}
	if _, _, err := c.FetchPublishStatus(ctx, FetchPublishStatusParams{}); err == nil {
		t.Fatal("expected error for missing publish_id")
	}
	if _, _, err := c.GetCollabInvitationStatus(ctx, GetCollabInvitationStatusParams{}); err == nil {
		t.Fatal("expected error for missing item_id")
	}
	if _, _, err := c.GetOEmbed(ctx, GetOEmbedParams{}); err == nil {
		t.Fatal("expected error for missing url")
	}
	if _, _, err := c.LeaveCollaboration(ctx, LeaveCollaborationParams{}); err == nil {
		t.Fatal("expected error for missing item_id")
	}
	if _, _, err := c.PublishPhoto(ctx, PublishPhotoParams{}); err == nil {
		t.Fatal("expected error for nil photo_images")
	}
	if _, _, err := c.PublishVideo(ctx, PublishVideoParams{}); err == nil {
		t.Fatal("expected error for missing video_url")
	}
	if _, _, err := c.PublishVideo(ctx, PublishVideoParams{VideoURL: "https://example.com/v.mp4"}); err == nil {
		t.Fatal("expected error for missing privacy_level")
	}
	if _, _, err := c.QueryVideos(ctx, QueryVideosParams{}); err == nil {
		t.Fatal("expected error for nil video_ids")
	}
	if _, _, err := c.RespondToCollabInvitation(ctx, RespondToCollabInvitationParams{}); err == nil {
		t.Fatal("expected error for missing item_id")
	}
	if _, _, err := c.UploadVideo(ctx, UploadVideoParams{}); err == nil {
		t.Fatal("expected error for missing file_to_upload")
	}
	if _, _, err := c.UploadVideo(ctx, UploadVideoParams{FileToUpload: json.RawMessage(`null`)}); err == nil {
		t.Fatal("expected error for null file_to_upload")
	}
	if _, _, err := c.UploadVideos(ctx, UploadVideosParams{}); err == nil {
		t.Fatal("expected error for empty files_to_upload batch")
	}

	// Happy path calls for all 22 tools.
	calls := []func() (ToolResult, *composio.Response, error){
		func() (ToolResult, *composio.Response, error) {
			return c.AddDataRequest(ctx, AddDataRequestParams{DataFormat: "json", CategorySelectionList: []string{"all_data"}})
		},
		func() (ToolResult, *composio.Response, error) {
			return c.CancelDataRequest(ctx, CancelDataRequestParams{RequestID: "12345"})
		},
		func() (ToolResult, *composio.Response, error) {
			return c.CancelURLPull(ctx, CancelURLPullParams{PublishID: "pub_1"})
		},
		func() (ToolResult, *composio.Response, error) {
			return c.CheckCollabEligibility(ctx, CheckCollabEligibilityParams{})
		},
		func() (ToolResult, *composio.Response, error) {
			return c.CheckCollabUsername(ctx, CheckCollabUsernameParams{CreatorUsername: "creator"})
		},
		func() (ToolResult, *composio.Response, error) {
			return c.CheckDataRequest(ctx, CheckDataRequestParams{Fields: "status", RequestID: "12345"})
		},
		func() (ToolResult, *composio.Response, error) {
			return c.DownloadUserData(ctx, DownloadUserDataParams{RequestID: "12345"})
		},
		func() (ToolResult, *composio.Response, error) {
			return c.FetchPublishStatus(ctx, FetchPublishStatusParams{PublishID: "pub_1"})
		},
		func() (ToolResult, *composio.Response, error) {
			return c.GetCollabInvitationStatus(ctx, GetCollabInvitationStatusParams{ItemID: "7001"})
		},
		func() (ToolResult, *composio.Response, error) {
			return c.GetOEmbed(ctx, GetOEmbedParams{URL: "https://www.tiktok.com/@creator/video/7001"})
		},
		func() (ToolResult, *composio.Response, error) {
			return c.GetUserStats(ctx, GetUserStatsParams{Fields: []string{"follower_count"}})
		},
		func() (ToolResult, *composio.Response, error) {
			return c.LeaveCollaboration(ctx, LeaveCollaborationParams{ItemID: "7001"})
		},
		func() (ToolResult, *composio.Response, error) {
			return c.ListCollabInvitations(ctx, ListCollabInvitationsParams{})
		},
		func() (ToolResult, *composio.Response, error) {
			return c.ListCollabPosts(ctx, ListCollabPostsParams{})
		},
		func() (ToolResult, *composio.Response, error) {
			return c.ListVideos(ctx, ListVideosParams{})
		},
		func() (ToolResult, *composio.Response, error) {
			return c.PublishPhoto(ctx, PublishPhotoParams{PhotoImages: []string{"https://example.com/1.jpg"}, PhotoCoverIndex: 0})
		},
		func() (ToolResult, *composio.Response, error) {
			return c.PublishVideo(ctx, PublishVideoParams{VideoURL: "https://example.com/v.mp4", PrivacyLevel: PrivacySelfOnly})
		},
		func() (ToolResult, *composio.Response, error) {
			return c.QueryCreatorInfo(ctx, QueryCreatorInfoParams{})
		},
		func() (ToolResult, *composio.Response, error) {
			return c.QueryVideos(ctx, QueryVideosParams{VideoIDs: []string{"7001"}})
		},
		func() (ToolResult, *composio.Response, error) {
			return c.RespondToCollabInvitation(ctx, RespondToCollabInvitationParams{ItemID: "7001", InvitationDecision: 0})
		},
		func() (ToolResult, *composio.Response, error) {
			return c.UploadVideo(ctx, UploadVideoParams{FileToUpload: json.RawMessage(`{"s3key":"k"}`)})
		},
		func() (ToolResult, *composio.Response, error) {
			return c.UploadVideos(ctx, UploadVideosParams{FilesToUpload: []json.RawMessage{json.RawMessage(`{"s3key":"k"}`)}})
		},
	}

	for i, fn := range calls {
		res, resp, err := fn()
		if err != nil {
			t.Fatalf("call %d failed: %v", i, err)
		}
		if resp == nil || res.LogID != "log_tool" {
			t.Fatalf("call %d unexpected result: log=%q resp=%v", i, res.LogID, resp)
		}
	}
}

// TestClientConcurrency verifies safe concurrent execution on a shared Client.
func TestClientConcurrency(t *testing.T) {
	t.Parallel()

	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, SlugQueryCreatorInfo) {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"successful":true,"data":{"privacy_level_options":["SELF_ONLY"]},"log_id":"log_conc"}`))
	})

	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			res, _, err := c.QueryCreatorInfo(context.Background(), QueryCreatorInfoParams{})
			if err != nil || res.LogID != "log_conc" {
				t.Errorf("concurrent QueryCreatorInfo failed: res=%v err=%v", res, err)
			}
		}()
	}
	wg.Wait()
}
