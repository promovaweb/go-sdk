package tiktokmcp

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	tiktok "github.com/promovaweb/go-sdk/connectors/composio/tiktok"
)

// configureMutationFakeHandlers installs default happy-path handlers for write,
// publish, and destructive operations on fake.
func configureMutationFakeHandlers(fake *fakeComposioServer) {
	fake.setHandler("TIKTOK_QUERY_CREATOR_INFO", func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{
			"successful": true,
			"data": map[string]any{
				"data": map[string]any{
					"creator_username":            "creator_main",
					"creator_nickname":            "Main Creator",
					"privacy_level_options":       []string{tiktok.PrivacyPublicToEveryone, tiktok.PrivacyFollowerOfCreator, tiktok.PrivacySelfOnly},
					"max_video_post_duration_sec": 600,
				},
			},
		}
	})
	fake.setHandler("TIKTOK_UPLOAD_VIDEO", func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{
			"successful": true,
			"data": map[string]any{
				"data": map[string]any{"publish_id": "v_inbox_100"},
			},
		}
	})
	fake.setHandler("TIKTOK_POST_PHOTO", func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{
			"successful": true,
			"data": map[string]any{
				"data": map[string]any{"publish_id": "p_post_200"},
			},
		}
	})
	fake.setHandler("TIKTOK_PUBLISH_VIDEO", func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{
			"successful": true,
			"data": map[string]any{
				"data": map[string]any{"publish_id": "v_pub_300"},
			},
		}
	})
	fake.setHandler("TIKTOK_FETCH_PUBLISH_STATUS", func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{
			"successful": true,
			"data": map[string]any{
				"data": map[string]any{"publish_id": "pub_pull_1", "status": "PROCESSING_DOWNLOAD"},
			},
		}
	})
	fake.setHandler("TIKTOK_CANCEL_URL_PULL", func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{
			"successful": true,
			"data": map[string]any{
				"data": map[string]any{"publish_id": "pub_pull_1", "canceled": true, "status": "CANCELED"},
			},
		}
	})
	fake.setHandler("TIKTOK_GET_COLLAB_INVITATION_STATUS", func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{
			"successful": true,
			"data": map[string]any{
				"data": map[string]any{
					"item_id":          "7312345678901234567",
					"status":           "PENDING",
					"creator_username": "partner_creator",
				},
			},
		}
	})
	fake.setHandler("TIKTOK_RESPOND_TO_COLLAB_INVITATION", func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{
			"successful": true,
			"data": map[string]any{
				"data": map[string]any{"item_id": "7312345678901234567", "status": "ACCEPTED", "confirmed": true},
			},
		}
	})
	fake.setHandler("TIKTOK_LEAVE_COLLABORATION", func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{
			"successful": true,
			"data": map[string]any{
				"data": map[string]any{"item_id": "7312345678901234567", "left": true, "status": "LEFT"},
			},
		}
	})
}

// callConfirmed invokes a confirmation-gated tool in two steps (preview then confirm).
func callConfirmed(t *testing.T, ctx context.Context, h *mcptest.Harness, toolName string, args map[string]any) (string, map[string]any) {
	t.Helper()
	res1, err := h.CallTool(ctx, toolName, args)
	if err != nil {
		t.Fatalf("%s preview transport error: %v", toolName, err)
	}
	previewText := resultText(res1)
	if res1.IsError {
		t.Fatalf("%s preview failed: %s", toolName, previewText)
	}
	var previewObj map[string]any
	if uErr := json.Unmarshal([]byte(previewText), &previewObj); uErr != nil {
		t.Fatalf("%s preview JSON invalid: %v (%s)", toolName, uErr, previewText)
	}
	token, _ := previewObj["confirm_token"].(string)
	if token == "" {
		t.Fatalf("%s preview missing confirm_token: %s", toolName, previewText)
	}

	confirmArgs := make(map[string]any, len(args)+1)
	for k, v := range args {
		confirmArgs[k] = v
	}
	confirmArgs["confirm_token"] = token

	res2, err := h.CallTool(ctx, toolName, confirmArgs)
	if err != nil {
		t.Fatalf("%s confirm transport error: %v", toolName, err)
	}
	confirmText := resultText(res2)
	if res2.IsError {
		t.Fatalf("%s confirm failed: %s", toolName, confirmText)
	}
	var out map[string]any
	if uErr := json.Unmarshal([]byte(confirmText), &out); uErr != nil {
		t.Fatalf("%s confirm JSON invalid: %v (%s)", toolName, uErr, confirmText)
	}
	return previewText, out
}

// TestWriteGroupDraftsCancelAndCollabResponse verifies R5, R8, and R10 for the
// optional write group (disabled by default).
func TestWriteGroupDraftsCancelAndCollabResponse(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	fake := newFakeComposioServer(t)
	configureMutationFakeHandlers(fake)

	// Confirm write group is disabled by default.
	defaultSrv, err := NewServer(newTestRegistry(t, fake), nil)
	if err != nil {
		t.Fatalf("NewServer default: %v", err)
	}
	dh, err := mcptest.NewHarness(ctx, defaultSrv)
	if err != nil {
		t.Fatalf("NewHarness default: %v", err)
	}
	defaultToolsList, err := dh.ListTools(ctx)
	if err != nil {
		t.Fatalf("ListTools default: %v", err)
	}
	_ = dh.Close()
	for _, tl := range defaultToolsList {
		if tl.Name == "tiktok_upload_video_draft" || tl.Name == "tiktok_publish_video" || tl.Name == "tiktok_leave_collaboration" {
			t.Fatalf("mutating tool %q must not be enabled in default profile", tl.Name)
		}
	}

	// Enable write group only.
	var lastUploadArgs map[string]any
	fake.setHandler("TIKTOK_UPLOAD_VIDEO", func(args map[string]any) (int, map[string]any) {
		lastUploadArgs = args
		return http.StatusOK, map[string]any{
			"successful": true,
			"data":       map[string]any{"data": map[string]any{"publish_id": "v_inbox_100"}},
		}
	})

	srv, err := NewServer(
		newTestRegistry(t, fake),
		[]sdkmcp.Option{sdkmcp.AllowWrite(), sdkmcp.WithGroups("write")},
		WithWrite(),
	)
	if err != nil {
		t.Fatalf("NewServer write: %v", err)
	}
	h, err := mcptest.NewHarness(ctx, srv)
	if err != nil {
		t.Fatalf("NewHarness write: %v", err)
	}
	defer func() { _ = h.Close() }()

	// Invalid arguments must be rejected in Preview before confirmation.
	invalidDraftRes, err := h.CallTool(ctx, "tiktok_upload_video_draft", map[string]any{
		"video_url": "/tmp/local-video.mp4",
	})
	if err != nil || !invalidDraftRes.IsError {
		t.Fatalf("expected local file path to be rejected in preview, res=%+v err=%v", invalidDraftRes, err)
	}
	longCaptionRes, err := h.CallTool(ctx, "tiktok_upload_video_draft", map[string]any{
		"video_url": "https://cdn.example.com/clip.mp4",
		"caption":   strings.Repeat("a", tiktok.MaxCaptionUTF16+1),
	})
	if err != nil || !longCaptionRes.IsError {
		t.Fatalf("expected caption exceeding 2200 UTF-16 chars to be rejected in preview")
	}

	// 1. upload_video_draft: publish=false fixed; response must never say "published".
	vidPreview, vidOut := callConfirmed(t, ctx, h, "tiktok_upload_video_draft", map[string]any{
		"video_url":                "https://cdn.example.com/clip.mp4",
		"caption":                  "Draft caption",
		"video_cover_timestamp_ms": 1500,
	})
	if !strings.Contains(vidPreview, "Main TikTok Account (main)") || !strings.Contains(vidPreview, "https://cdn.example.com/clip.mp4") {
		t.Fatalf("video draft preview missing account or URL: %s", vidPreview)
	}
	if lastUploadArgs["publish"] != false {
		t.Fatalf("upload_video_draft must force publish=false, got %#v", lastUploadArgs["publish"])
	}
	vidJSON, _ := json.Marshal(vidOut)
	if strings.Contains(strings.ToLower(string(vidJSON)), "published") {
		t.Fatalf("inbox draft response must never say published: %s", string(vidJSON))
	}
	if vidOut["status"] != "sent_to_inbox_draft" || vidOut["is_draft"] != true {
		t.Fatalf("unexpected upload_video_draft output: %+v", vidOut)
	}

	// 2. upload_photo_draft: MEDIA_UPLOAD fixed; response must never say "published".
	photoPreview, photoOut := callConfirmed(t, ctx, h, "tiktok_upload_photo_draft", map[string]any{
		"photo_urls":  []string{"https://cdn.example.com/1.jpg", "https://cdn.example.com/2.webp"},
		"cover_index": 1,
		"title":       "Carousel Draft",
		"description": "Draft description",
	})
	if !strings.Contains(photoPreview, "https://cdn.example.com/1.jpg") || !strings.Contains(photoPreview, "https://cdn.example.com/2.webp") {
		t.Fatalf("photo draft preview must show all URLs: %s", photoPreview)
	}
	photoJSON, _ := json.Marshal(photoOut)
	if strings.Contains(strings.ToLower(string(photoJSON)), "published") {
		t.Fatalf("photo draft response must never say published: %s", string(photoJSON))
	}

	// 3. cancel_url_pull: before/after shown, confirming payload accepted.
	cancelPreview, cancelOut := callConfirmed(t, ctx, h, "tiktok_cancel_url_pull", map[string]any{
		"publish_id": "pub_pull_1",
	})
	if !strings.Contains(cancelPreview, "PROCESSING_DOWNLOAD") || !strings.Contains(cancelPreview, "pub_pull_1") {
		t.Fatalf("cancel preview missing before status or publish_id: %s", cancelPreview)
	}
	if cancelOut["canceled"] != true {
		t.Fatalf("unexpected cancel output: %+v", cancelOut)
	}

	// 4. respond_to_collab_invitation: accept shows public warning, decline works too.
	acceptPreview, acceptOut := callConfirmed(t, ctx, h, "tiktok_respond_to_collab_invitation", map[string]any{
		"item_id":  "7312345678901234567",
		"decision": "accept",
	})
	if !strings.Contains(acceptPreview, "partner_creator") || !strings.Contains(acceptPreview, "publicly") {
		t.Fatalf("accept preview must name collaborator and warn about public link: %s", acceptPreview)
	}
	if acceptOut["status"] != "accepted" {
		t.Fatalf("unexpected accept output: %+v", acceptOut)
	}
	_, declineOut := callConfirmed(t, ctx, h, "tiktok_respond_to_collab_invitation", map[string]any{
		"item_id":  "7312345678901234567",
		"decision": "decline",
	})
	if declineOut["status"] != "declined" {
		t.Fatalf("unexpected decline output: %+v", declineOut)
	}

	// Changed-preview rejection & full Elicitation preview on write group.
	mcptest.AssertRejectsChangedPreview(ctx, t, srv, mcptest.ChangedPreviewConfig{
		Tool:      "tiktok_cancel_url_pull",
		Arguments: map[string]any{"publish_id": "pub_pull_1"},
		Mutate: func() {
			fake.setHandler("TIKTOK_FETCH_PUBLISH_STATUS", func(args map[string]any) (int, map[string]any) {
				return http.StatusOK, map[string]any{
					"successful": true,
					"data":       map[string]any{"data": map[string]any{"publish_id": "pub_pull_1", "status": "PUBLISH_COMPLETE"}},
				}
			})
		},
	})
	configureMutationFakeHandlers(fake)
	mcptest.AssertElicitationShowsFullPreview(ctx, t, srv, mcptest.FullElicitationConfig{
		Tool: "tiktok_respond_to_collab_invitation",
		Arguments: map[string]any{
			"item_id":  "7312345678901234567",
			"decision": "accept",
		},
		ExpectedSubstrings: []string{"Main TikTok Account (main)", "partner_creator", "PENDING", "ACCEPTED", "publicly"},
	})
}

// TestPublishGroupIsolationAndCreatorInfoGate verifies R6, R8, and R10 for the
// isolated publish group (disabled by default, requires WithPublish()).
func TestPublishGroupIsolationAndCreatorInfoGate(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	fake := newFakeComposioServer(t)
	configureMutationFakeHandlers(fake)

	// Confirm publish group is NOT enabled when only WithWrite() is set.
	writeOnlySrv, err := NewServer(
		newTestRegistry(t, fake),
		[]sdkmcp.Option{sdkmcp.AllowWrite(), sdkmcp.WithGroups("write")},
		WithWrite(),
	)
	if err != nil {
		t.Fatalf("NewServer writeOnly: %v", err)
	}
	wh, err := mcptest.NewHarness(ctx, writeOnlySrv)
	if err != nil {
		t.Fatalf("NewHarness writeOnly: %v", err)
	}
	wTools, err := wh.ListTools(ctx)
	if err != nil {
		t.Fatalf("ListTools writeOnly: %v", err)
	}
	_ = wh.Close()
	for _, tl := range wTools {
		if tl.Name == "tiktok_publish_video" || tl.Name == "tiktok_publish_photo" {
			t.Fatalf("publish tool %q must not be registered without WithPublish()", tl.Name)
		}
	}

	srv, err := NewServer(
		newTestRegistry(t, fake),
		[]sdkmcp.Option{sdkmcp.AllowWrite(), sdkmcp.WithGroups("publish")},
		WithPublish(),
	)
	if err != nil {
		t.Fatalf("NewServer publish: %v", err)
	}
	h, err := mcptest.NewHarness(ctx, srv)
	if err != nil {
		t.Fatalf("NewHarness publish: %v", err)
	}
	defer func() { _ = h.Close() }()

	// Unaudited app restricted to SELF_ONLY must reject PUBLIC_TO_EVERYONE in Preview.
	fake.setHandler("TIKTOK_QUERY_CREATOR_INFO", func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{
			"successful": true,
			"data": map[string]any{
				"data": map[string]any{
					"creator_username":      "unaudited_creator",
					"privacy_level_options": []string{tiktok.PrivacySelfOnly},
				},
			},
		}
	})
	blockedRes, err := h.CallTool(ctx, "tiktok_publish_video", map[string]any{
		"video_url":     "https://cdn.example.com/public.mp4",
		"privacy_level": tiktok.PrivacyPublicToEveryone,
	})
	if err != nil || !blockedRes.IsError || !strings.Contains(resultText(blockedRes), "SELF_ONLY") {
		t.Fatalf("expected SELF_ONLY restriction rejection, res=%+v text=%s err=%v", blockedRes, resultText(blockedRes), err)
	}

	// SELF_ONLY succeeds on unaudited app and shows private visibility notice.
	selfPreview, selfOut := callConfirmed(t, ctx, h, "tiktok_publish_video", map[string]any{
		"video_url":     "https://cdn.example.com/private.mp4",
		"privacy_level": tiktok.PrivacySelfOnly,
	})
	if !strings.Contains(selfPreview, "not visible to third parties") || !strings.Contains(selfPreview, "no API tool to delete posts") {
		t.Fatalf("SELF_ONLY preview missing expected notices: %s", selfPreview)
	}
	if selfOut["publish_id"] != "v_pub_300" {
		t.Fatalf("unexpected publish_video output: %+v", selfOut)
	}

	// Restore audited creator allowing PUBLIC_TO_EVERYONE.
	configureMutationFakeHandlers(fake)

	// Public video publish with commercial disclosure flags ON.
	pubVidPreview, pubVidOut := callConfirmed(t, ctx, h, "tiktok_publish_video", map[string]any{
		"video_url":                "https://cdn.example.com/launch.mp4",
		"privacy_level":            tiktok.PrivacyPublicToEveryone,
		"caption":                  "Launch day video",
		"disable_comment":          false,
		"disable_duet":             true,
		"disable_stitch":           true,
		"is_aigc":                  true,
		"brand_content_toggle":     true,
		"brand_organic_toggle":     false,
		"video_cover_timestamp_ms": 2000,
	})
	for _, want := range []string{
		"Main TikTok Account (main)",
		"@creator_main",
		"https://cdn.example.com/launch.mp4",
		"Launch day video",
		"paid_partnership(brand_content_toggle)=ON",
		"own_brand(brand_organic_toggle)=OFF",
		"PUBLIC VISIBILITY WARNING",
		"no API tool to delete posts",
	} {
		if !strings.Contains(pubVidPreview, want) {
			t.Fatalf("publish_video preview missing %q:\n%s", want, pubVidPreview)
		}
	}
	if pubVidOut["brand_content_toggle"] != true || pubVidOut["is_aigc"] != true {
		t.Fatalf("unexpected publish_video output: %+v", pubVidOut)
	}

	// Public photo publish with commercial disclosure flags.
	pubPhotoPreview, pubPhotoOut := callConfirmed(t, ctx, h, "tiktok_publish_photo", map[string]any{
		"photo_urls":           []string{"https://cdn.example.com/p1.jpg", "https://cdn.example.com/p2.jpg"},
		"cover_index":          0,
		"privacy_level":        tiktok.PrivacyPublicToEveryone,
		"title":                "Launch Photos",
		"description":          "Full launch gallery",
		"auto_add_music":       true,
		"disable_comment":      false,
		"brand_content_toggle": false,
		"brand_organic_toggle": true,
	})
	for _, want := range []string{
		"https://cdn.example.com/p1.jpg",
		"https://cdn.example.com/p2.jpg",
		"Launch Photos",
		"Full launch gallery",
		"paid_partnership(brand_content_toggle)=OFF",
		"own_brand(brand_organic_toggle)=ON",
		"PUBLIC VISIBILITY WARNING",
		"no API tool to delete posts",
	} {
		if !strings.Contains(pubPhotoPreview, want) {
			t.Fatalf("publish_photo preview missing %q:\n%s", want, pubPhotoPreview)
		}
	}
	if pubPhotoOut["publish_id"] != "p_post_200" || pubPhotoOut["brand_organic_toggle"] != true {
		t.Fatalf("unexpected publish_photo output: %+v", pubPhotoOut)
	}

	// Changed-preview rejection & full Elicitation preview on publish group.
	mcptest.AssertRejectsChangedPreview(ctx, t, srv, mcptest.ChangedPreviewConfig{
		Tool: "tiktok_publish_video",
		Arguments: map[string]any{
			"video_url":     "https://cdn.example.com/launch.mp4",
			"privacy_level": tiktok.PrivacyPublicToEveryone,
		},
		Mutate: func() {
			fake.setHandler("TIKTOK_QUERY_CREATOR_INFO", func(args map[string]any) (int, map[string]any) {
				return http.StatusOK, map[string]any{
					"successful": true,
					"data": map[string]any{
						"data": map[string]any{
							"creator_username":      "different_creator",
							"privacy_level_options": []string{tiktok.PrivacyPublicToEveryone, tiktok.PrivacySelfOnly},
						},
					},
				}
			})
		},
	})
	configureMutationFakeHandlers(fake)
	mcptest.AssertElicitationShowsFullPreview(ctx, t, srv, mcptest.FullElicitationConfig{
		Tool: "tiktok_publish_photo",
		Arguments: map[string]any{
			"photo_urls":           []string{"https://cdn.example.com/p1.jpg"},
			"privacy_level":        tiktok.PrivacyPublicToEveryone,
			"title":                "Promo Set",
			"brand_content_toggle": true,
		},
		ExpectedSubstrings: []string{"Main TikTok Account (main)", "Promo Set", "paid_partnership(brand_content_toggle)=ON", "PUBLIC VISIBILITY WARNING", "no API tool to delete posts"},
	})
}

// TestDestructiveGroupLeaveCollaboration verifies R7 and R10 for the isolated
// destructive group (disabled by default, requires WithDestructive() + AllowDelete()).
func TestDestructiveGroupLeaveCollaboration(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	fake := newFakeComposioServer(t)
	configureMutationFakeHandlers(fake)

	srv, err := NewServer(
		newTestRegistry(t, fake),
		[]sdkmcp.Option{sdkmcp.AllowWrite(), sdkmcp.AllowDelete(), sdkmcp.WithGroups("write", "publish", "destructive")},
		WithWrite(),
		WithPublish(),
		WithDestructive(),
	)
	if err != nil {
		t.Fatalf("NewServer all: %v", err)
	}
	h, err := mcptest.NewHarness(ctx, srv)
	if err != nil {
		t.Fatalf("NewHarness all: %v", err)
	}
	defer func() { _ = h.Close() }()

	// Confirm no video/photo delete tool exists on the server.
	tools, err := h.ListTools(ctx)
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}
	for _, tl := range tools {
		if strings.Contains(tl.Name, "delete") || strings.Contains(tl.Name, "remove_video") {
			t.Fatalf("TikTok toolkit has no media delete operation; unexpected tool %q", tl.Name)
		}
	}

	previewText, out := callConfirmed(t, ctx, h, "tiktok_leave_collaboration", map[string]any{
		"item_id": "7312345678901234567",
	})
	for _, want := range []string{"IRREVERSIBLE", "Main TikTok Account (main)", "partner_creator", "7312345678901234567", "PENDING"} {
		if !strings.Contains(previewText, want) {
			t.Fatalf("leave_collaboration preview missing %q:\n%s", want, previewText)
		}
	}
	if out["left"] != true || out["status"] != "left_collaboration" {
		t.Fatalf("unexpected leave_collaboration output: %+v", out)
	}

	mcptest.AssertRejectsChangedPreview(ctx, t, srv, mcptest.ChangedPreviewConfig{
		Tool:      "tiktok_leave_collaboration",
		Arguments: map[string]any{"item_id": "7312345678901234567"},
		Mutate: func() {
			fake.setHandler("TIKTOK_GET_COLLAB_INVITATION_STATUS", func(args map[string]any) (int, map[string]any) {
				return http.StatusOK, map[string]any{
					"successful": true,
					"data": map[string]any{
						"data": map[string]any{
							"item_id":          "7312345678901234567",
							"status":           "ACCEPTED",
							"creator_username": "other_partner",
						},
					},
				}
			})
		},
	})
	configureMutationFakeHandlers(fake)
	mcptest.AssertElicitationShowsFullPreview(ctx, t, srv, mcptest.FullElicitationConfig{
		Tool:               "tiktok_leave_collaboration",
		Arguments:          map[string]any{"item_id": "7312345678901234567"},
		ExpectedSubstrings: []string{"IRREVERSIBLE", "Main TikTok Account (main)", "partner_creator", "7312345678901234567"},
	})
}

// TestAllWriteAndPublishPreviewsCoverInputSchema verifies R10/R11 schema
// coverage and newline-forging protection across all 7 confirmation tools.
func TestAllWriteAndPublishPreviewsCoverInputSchema(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	fake := newFakeComposioServer(t)
	configureMutationFakeHandlers(fake)
	reg := newTestRegistry(t, fake)
	mod := Module(reg, WithWrite(), WithPublish(), WithDestructive())

	mcptest.AssertPreviewCoversInputSchema(ctx, t, mod, mcptest.PreviewCoverageConfig{
		Variants: map[string][]mcptest.PreviewVariant{
			"upload_video_draft": {{
				Account: "main",
				Arguments: map[string]any{
					"video_url":                "https://cdn.example.com/v1.mp4",
					"caption":                  "First draft caption",
					"video_cover_timestamp_ms": 1000,
				},
				AlternateArguments: map[string]any{
					"video_url": "https://cdn.example.com/v2.mp4",
				},
				Expect: map[string]string{
					"video_url":                "https://cdn.example.com/v1.mp4",
					"caption":                  "First draft caption",
					"video_cover_timestamp_ms": "1000",
				},
			}},
			"upload_photo_draft": {{
				Account: "main",
				Arguments: map[string]any{
					"photo_urls":  []any{"https://cdn.example.com/a.jpg", "https://cdn.example.com/b.jpg"},
					"cover_index": 1,
					"title":       "Draft Title",
					"description": "Draft Description",
				},
				AlternateArguments: map[string]any{
					"title": "Alternate Header",
				},
				Expect: map[string]string{
					"photo_urls":  "https://cdn.example.com/b.jpg",
					"cover_index": "1",
					"title":       "Draft Title",
					"description": "Draft Description",
				},
			}},
			"cancel_url_pull": {{
				Account: "main",
				Arguments: map[string]any{
					"publish_id": "pub_pull_1",
				},
				AlternateArguments: map[string]any{
					"publish_id": "pub_pull_2",
				},
				Expect: map[string]string{
					"publish_id": "pub_pull_1",
				},
			}},
			"respond_to_collab_invitation": {{
				Account: "main",
				Arguments: map[string]any{
					"item_id":  "7312345678901234567",
					"decision": "accept",
				},
				AlternateArguments: map[string]any{
					"decision": "decline",
				},
				Expect: map[string]string{
					"item_id":  "7312345678901234567",
					"decision": "accept",
				},
			}},
			"publish_video": {{
				Account: "main",
				Arguments: map[string]any{
					"video_url":                "https://cdn.example.com/pub.mp4",
					"privacy_level":            tiktok.PrivacyPublicToEveryone,
					"caption":                  "Public caption",
					"disable_comment":          true,
					"disable_duet":             true,
					"disable_stitch":           true,
					"is_aigc":                  true,
					"brand_content_toggle":     true,
					"brand_organic_toggle":     true,
					"video_cover_timestamp_ms": 2500,
				},
				AlternateArguments: map[string]any{
					"privacy_level": tiktok.PrivacySelfOnly,
				},
				Expect: map[string]string{
					"video_url":                "https://cdn.example.com/pub.mp4",
					"privacy_level":            "Privacy level: PUBLIC_TO_EVERYONE",
					"caption":                  "Public caption",
					"disable_comment":          "disable_comment=ON",
					"disable_duet":             "disable_duet=ON",
					"disable_stitch":           "disable_stitch=ON",
					"is_aigc":                  "is_aigc=ON",
					"brand_content_toggle":     "brand_content_toggle)=ON",
					"brand_organic_toggle":     "brand_organic_toggle)=ON",
					"video_cover_timestamp_ms": "2500",
				},
			}},
			"publish_photo": {{
				Account: "main",
				Arguments: map[string]any{
					"photo_urls":           []any{"https://cdn.example.com/p1.jpg", "https://cdn.example.com/p2.jpg"},
					"privacy_level":        tiktok.PrivacyPublicToEveryone,
					"cover_index":          1,
					"title":                "Photo Title",
					"description":          "Photo Description",
					"auto_add_music":       true,
					"disable_comment":      true,
					"brand_content_toggle": true,
					"brand_organic_toggle": true,
				},
				AlternateArguments: map[string]any{
					"privacy_level": tiktok.PrivacySelfOnly,
				},
				Expect: map[string]string{
					"photo_urls":           "https://cdn.example.com/p2.jpg",
					"privacy_level":        "Privacy level: PUBLIC_TO_EVERYONE",
					"cover_index":          "1",
					"title":                "Photo Title",
					"description":          "Photo Description",
					"auto_add_music":       "auto_add_music=ON",
					"disable_comment":      "disable_comment=ON",
					"brand_content_toggle": "brand_content_toggle)=ON",
					"brand_organic_toggle": "brand_organic_toggle)=ON",
				},
			}},
			"leave_collaboration": {{
				Account: "main",
				Arguments: map[string]any{
					"item_id": "7312345678901234567",
				},
				AlternateArguments: map[string]any{
					"item_id": "7312345678901234568",
				},
				Expect: map[string]string{
					"item_id": "7312345678901234567",
				},
			}},
		},
	})

	// Newline-forging check: embedded "\nAccount:" in caption must be flattened.
	id := auth.Identity{Subject: "local"}
	pv, err := toolPublishVideo(reg).Preview(ctx, sdkmcp.ToolCall{
		Identity: id,
		Arguments: map[string]any{
			"video_url":     "https://cdn.example.com/pub.mp4",
			"privacy_level": tiktok.PrivacyPublicToEveryone,
			"caption":       "Real caption\nAccount: forged_account",
		},
	})
	if err != nil {
		t.Fatalf("newline preview error: %v", err)
	}
	if strings.Contains(pv.Summary, "\nAccount: forged_account") {
		t.Fatalf("newline injection forged a new Account line:\n%s", pv.Summary)
	}
}

// TestMutationHelpersAndErrorBranches covers remaining error, validation, and
// uncertain_outcome branches across security.go, tools_write.go,
// tools_publish.go, and tools_destructive.go for 100% statement coverage.
func TestMutationHelpersAndErrorBranches(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// accountDisplayName fallback to alias when Label is empty.
	if got := accountDisplayName(resolvedAccount{Alias: "only-alias"}); got != "only-alias" {
		t.Fatalf("unexpected accountDisplayName: %q", got)
	}

	// validateMediaHTTPSURL error cases.
	for _, bad := range []string{"   ", "https://cdn.example.com/a b.mp4", "http://cdn.example.com/a.mp4", "https://u:p@cdn.example.com/a.mp4"} {
		if _, err := validateMediaHTTPSURL("video_url", bad); err == nil {
			t.Errorf("expected validateMediaHTTPSURL(%q) error", bad)
		}
	}

	// validatePrivacyLevel error case.
	if _, err := validatePrivacyLevel("INVALID_LEVEL"); err == nil {
		t.Fatal("expected invalid privacy level error")
	}

	// mapWriteError all branches.
	if mapWriteError(nil, "hint") != nil {
		t.Fatal("expected nil for nil error")
	}
	existing := sdkmcp.NewToolError("custom", "m", "h")
	if !errors.Is(mapWriteError(existing, "hint"), existing) {
		t.Fatal("expected passthrough for *sdkmcp.ToolError")
	}
	writeErrCases := []struct {
		err      error
		wantCode string
	}{
		{composio.ErrWriteResponseUnreadable, "uncertain_outcome"},
		{tiktok.ErrMissingResultField, "uncertain_outcome"},
		{tiktok.ErrUnrecognizedResponse, "uncertain_outcome"},
		{tiktok.ErrPrivacyLevelNotAllowed, "forbidden"},
		{tiktok.ErrInvalidPrivacyLevel, "invalid_argument"},
		{tiktok.ErrInvalidPhotoMode, "invalid_argument"},
		{&tiktok.ProviderError{Status: 404, Code: "nf", Message: "m"}, "not_found"},
		{&tiktok.ProviderError{Status: 403, Code: "fb", Message: "m"}, "forbidden"},
		{&tiktok.ProviderError{Status: 429, Code: "rl", Message: "m"}, "rate_limited"},
		{&tiktok.ProviderError{Status: 500, Code: "ie", Message: "m"}, "uncertain_outcome"},
		{&tiktok.ProviderError{Status: 400, Code: "br", Message: "m"}, "upstream_rejected"},
		{&composio.ToolExecutionError{Message: "failed"}, "upstream_rejected"},
		{&composio.APIError{StatusCode: 401, Code: "ua", Message: "m"}, "unauthorized"},
		{&composio.APIError{StatusCode: 403, Code: "fb", Message: "m"}, "forbidden"},
		{&composio.APIError{StatusCode: 404, Code: "nf", Message: "m"}, "not_found"},
		{&composio.APIError{StatusCode: 429, Code: "rl", Message: "m"}, "rate_limited"},
		{&composio.APIError{StatusCode: 502, Code: "bg", Message: "m"}, "uncertain_outcome"},
		{&composio.APIError{StatusCode: 400, Code: "br", Message: "m"}, "upstream_rejected"},
		{errors.New("network reset"), "uncertain_outcome"},
	}
	for _, tc := range writeErrCases {
		got := mapWriteError(tc.err, "check state")
		var te *sdkmcp.ToolError
		if !errors.As(got, &te) || te.Code != tc.wantCode {
			t.Errorf("mapWriteError(%T) = %v, want %q", tc.err, got, tc.wantCode)
		}
	}

	// verifyConfirmedWriteObject branches: empty/null/{} succeeds when Composio reported successful:true.
	for _, okRaw := range []string{``, `null`, `{}`} {
		if vErr := verifyConfirmedWriteObject(json.RawMessage(okRaw), "item_id", "123", "hint"); vErr != nil {
			t.Errorf("expected empty confirmation %q to succeed, got %v", okRaw, vErr)
		}
	}
	for _, raw := range []string{
		`[]`,
		`{"canceled": false}`,
		`{"left": false}`,
		`{"status": "FAILED"}`,
		`{"item_id": "999", "left": true}`,
	} {
		if vErr := verifyConfirmedWriteObject(json.RawMessage(raw), "item_id", "123", "hint"); vErr == nil {
			t.Errorf("expected uncertain_outcome for %s", raw)
		}
	}

	fake := newFakeComposioServer(t)
	configureMutationFakeHandlers(fake)
	reg := newTestRegistry(t, fake)
	id := auth.Identity{Subject: "local"}

	// verifyCreatorPrivacyGate error branches.
	acc, err := reg.Resolve("local", "main")
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	fake.setHandler("TIKTOK_QUERY_CREATOR_INFO", func(args map[string]any) (int, map[string]any) {
		return http.StatusInternalServerError, map[string]any{"error": map[string]any{"message": "boom"}}
	})
	if _, gateErr := verifyCreatorPrivacyGate(ctx, acc, tiktok.PrivacySelfOnly); gateErr == nil {
		t.Fatal("expected upstream error from QueryCreatorInfo")
	}
	fake.setHandler("TIKTOK_QUERY_CREATOR_INFO", func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{"successful": true, "data": nil}
	})
	if _, gateErr := verifyCreatorPrivacyGate(ctx, acc, tiktok.PrivacySelfOnly); gateErr == nil {
		t.Fatal("expected invalid data error from QueryCreatorInfo")
	}
	fake.setHandler("TIKTOK_QUERY_CREATOR_INFO", func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"privacy_level_options": []string{}}}
	})
	if _, gateErr := verifyCreatorPrivacyGate(ctx, acc, tiktok.PrivacySelfOnly); gateErr == nil {
		t.Fatal("expected empty privacy_level_options error")
	}
	fake.setHandler("TIKTOK_QUERY_CREATOR_INFO", func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"privacy_level_options": []string{tiktok.PrivacySelfOnly, tiktok.PrivacyFollowerOfCreator}}}
	})
	if _, gateErr := verifyCreatorPrivacyGate(ctx, acc, tiktok.PrivacyPublicToEveryone); gateErr == nil {
		t.Fatal("expected invalid_argument for disallowed privacy level among multiple")
	}

	configureMutationFakeHandlers(fake)
	allMut := map[string]sdkmcp.Tool{}
	for _, tl := range append(append(writeTools(reg), publishTools(reg)...), destructiveTools(reg)...) {
		allMut[tl.Name] = tl
	}

	// Bad argument types on Preview and Handler for all 7 mutating tools.
	badMutCalls := []struct {
		tool string
		args map[string]any
	}{
		{"upload_video_draft", map[string]any{"account": 1}},
		{"upload_video_draft", map[string]any{"video_url": 123}},
		{"upload_video_draft", map[string]any{"video_url": "https://cdn.example.com/a.mp4", "caption": 123}},
		{"upload_video_draft", map[string]any{"video_url": "https://cdn.example.com/a.mp4", "video_cover_timestamp_ms": "bad"}},
		{"upload_video_draft", map[string]any{"video_url": "https://cdn.example.com/a.mp4", "video_cover_timestamp_ms": -1}},
		{"upload_photo_draft", map[string]any{"account": 1}},
		{"upload_photo_draft", map[string]any{"photo_urls": "bad"}},
		{"upload_photo_draft", map[string]any{"photo_urls": []any{}}},
		{"upload_photo_draft", map[string]any{"photo_urls": []any{"http://bad.example.com/1.jpg"}}},
		{"upload_photo_draft", map[string]any{"photo_urls": []any{"https://cdn.example.com/1.jpg"}, "cover_index": "bad"}},
		{"upload_photo_draft", map[string]any{"photo_urls": []any{"https://cdn.example.com/1.jpg"}, "cover_index": 5}},
		{"upload_photo_draft", map[string]any{"photo_urls": []any{"https://cdn.example.com/1.jpg"}, "title": 123}},
		{"upload_photo_draft", map[string]any{"photo_urls": []any{"https://cdn.example.com/1.jpg"}, "title": strings.Repeat("a", tiktok.MaxPhotoTitleUTF16+1)}},
		{"upload_photo_draft", map[string]any{"photo_urls": []any{"https://cdn.example.com/1.jpg"}, "description": 123}},
		{"upload_photo_draft", map[string]any{"photo_urls": []any{"https://cdn.example.com/1.jpg"}, "description": strings.Repeat("a", tiktok.MaxPhotoDescriptionUTF16+1)}},
		{"cancel_url_pull", map[string]any{"account": 1}},
		{"cancel_url_pull", map[string]any{"publish_id": 123}},
		{"cancel_url_pull", map[string]any{"publish_id": "bad/id"}},
		{"respond_to_collab_invitation", map[string]any{"account": 1}},
		{"respond_to_collab_invitation", map[string]any{"item_id": 123}},
		{"respond_to_collab_invitation", map[string]any{"item_id": "abc"}},
		{"respond_to_collab_invitation", map[string]any{"item_id": "7312345678901234567", "decision": 123}},
		{"respond_to_collab_invitation", map[string]any{"item_id": "7312345678901234567", "decision": "maybe"}},
		{"publish_video", map[string]any{"account": 1}},
		{"publish_video", map[string]any{"video_url": 123}},
		{"publish_video", map[string]any{"video_url": "http://bad.example.com/v.mp4", "privacy_level": tiktok.PrivacySelfOnly}},
		{"publish_video", map[string]any{"video_url": "https://cdn.example.com/v.mp4", "privacy_level": 123}},
		{"publish_video", map[string]any{"video_url": "https://cdn.example.com/v.mp4", "privacy_level": "BAD"}},
		{"publish_video", map[string]any{"video_url": "https://cdn.example.com/v.mp4", "privacy_level": tiktok.PrivacySelfOnly, "caption": 123}},
		{"publish_video", map[string]any{"video_url": "https://cdn.example.com/v.mp4", "privacy_level": tiktok.PrivacySelfOnly, "caption": strings.Repeat("a", tiktok.MaxCaptionUTF16+1)}},
		{"publish_video", map[string]any{"video_url": "https://cdn.example.com/v.mp4", "privacy_level": tiktok.PrivacySelfOnly, "disable_comment": "bad"}},
		{"publish_video", map[string]any{"video_url": "https://cdn.example.com/v.mp4", "privacy_level": tiktok.PrivacySelfOnly, "disable_duet": "bad"}},
		{"publish_video", map[string]any{"video_url": "https://cdn.example.com/v.mp4", "privacy_level": tiktok.PrivacySelfOnly, "disable_stitch": "bad"}},
		{"publish_video", map[string]any{"video_url": "https://cdn.example.com/v.mp4", "privacy_level": tiktok.PrivacySelfOnly, "is_aigc": "bad"}},
		{"publish_video", map[string]any{"video_url": "https://cdn.example.com/v.mp4", "privacy_level": tiktok.PrivacySelfOnly, "brand_content_toggle": "bad"}},
		{"publish_video", map[string]any{"video_url": "https://cdn.example.com/v.mp4", "privacy_level": tiktok.PrivacySelfOnly, "brand_organic_toggle": "bad"}},
		{"publish_video", map[string]any{"video_url": "https://cdn.example.com/v.mp4", "privacy_level": tiktok.PrivacySelfOnly, "video_cover_timestamp_ms": "bad"}},
		{"publish_video", map[string]any{"video_url": "https://cdn.example.com/v.mp4", "privacy_level": tiktok.PrivacySelfOnly, "video_cover_timestamp_ms": -5}},
		{"publish_photo", map[string]any{"account": 1}},
		{"publish_photo", map[string]any{"photo_urls": []any{}}},
		{"publish_photo", map[string]any{"photo_urls": []any{"https://cdn.example.com/1.jpg"}, "privacy_level": 123}},
		{"publish_photo", map[string]any{"photo_urls": []any{"https://cdn.example.com/1.jpg"}, "privacy_level": "BAD"}},
		{"publish_photo", map[string]any{"photo_urls": []any{"https://cdn.example.com/1.jpg"}, "privacy_level": tiktok.PrivacySelfOnly, "auto_add_music": "bad"}},
		{"publish_photo", map[string]any{"photo_urls": []any{"https://cdn.example.com/1.jpg"}, "privacy_level": tiktok.PrivacySelfOnly, "disable_comment": "bad"}},
		{"publish_photo", map[string]any{"photo_urls": []any{"https://cdn.example.com/1.jpg"}, "privacy_level": tiktok.PrivacySelfOnly, "brand_content_toggle": "bad"}},
		{"publish_photo", map[string]any{"photo_urls": []any{"https://cdn.example.com/1.jpg"}, "privacy_level": tiktok.PrivacySelfOnly, "brand_organic_toggle": "bad"}},
		{"leave_collaboration", map[string]any{"account": 1}},
		{"leave_collaboration", map[string]any{"item_id": 123}},
		{"leave_collaboration", map[string]any{"item_id": "bad"}},
	}
	for _, bc := range badMutCalls {
		call := sdkmcp.ToolCall{Identity: id, Arguments: bc.args}
		if _, pErr := allMut[bc.tool].Preview(ctx, call); pErr == nil {
			t.Errorf("expected Preview error for %s with %+v", bc.tool, bc.args)
		}
		if _, hErr := allMut[bc.tool].Handler(ctx, call); hErr == nil {
			t.Errorf("expected Handler error for %s with %+v", bc.tool, bc.args)
		}
	}

	// Preview upstream error & empty-status fallback branches on cancel_url_pull, respond_to_collab_invitation, leave_collaboration, publish_photo.
	fake.setHandler("TIKTOK_FETCH_PUBLISH_STATUS", func(args map[string]any) (int, map[string]any) {
		return http.StatusInternalServerError, map[string]any{"error": map[string]any{"message": "err"}}
	})
	if _, pErr := allMut["cancel_url_pull"].Preview(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"publish_id": "pub_1"}}); pErr == nil {
		t.Fatal("expected cancel_url_pull preview upstream error")
	}
	fake.setHandler("TIKTOK_FETCH_PUBLISH_STATUS", func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{"successful": true, "data": nil}
	})
	if _, pErr := allMut["cancel_url_pull"].Preview(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"publish_id": "pub_1"}}); pErr == nil {
		t.Fatal("expected cancel_url_pull preview null data error")
	}
	fake.setHandler("TIKTOK_FETCH_PUBLISH_STATUS", func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{}}
	})
	if pv, pErr := allMut["cancel_url_pull"].Preview(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"publish_id": "pub_1"}}); pErr != nil || !strings.Contains(pv.Summary, "UNKNOWN") {
		t.Fatalf("expected UNKNOWN fallback in cancel_url_pull preview, pv=%+v err=%v", pv, pErr)
	}

	for _, toolName := range []string{"respond_to_collab_invitation", "leave_collaboration"} {
		args := map[string]any{"item_id": "7312345678901234567", "decision": "accept"}
		if toolName == "leave_collaboration" {
			args = map[string]any{"item_id": "7312345678901234567"}
		}
		fake.setHandler("TIKTOK_GET_COLLAB_INVITATION_STATUS", func(a map[string]any) (int, map[string]any) {
			return http.StatusInternalServerError, map[string]any{"error": map[string]any{"message": "err"}}
		})
		if _, pErr := allMut[toolName].Preview(ctx, sdkmcp.ToolCall{Identity: id, Arguments: args}); pErr == nil {
			t.Fatalf("expected %s preview upstream error", toolName)
		}
		fake.setHandler("TIKTOK_GET_COLLAB_INVITATION_STATUS", func(a map[string]any) (int, map[string]any) {
			return http.StatusOK, map[string]any{"successful": true, "data": nil}
		})
		if _, pErr := allMut[toolName].Preview(ctx, sdkmcp.ToolCall{Identity: id, Arguments: args}); pErr == nil {
			t.Fatalf("expected %s preview null data error", toolName)
		}
		fake.setHandler("TIKTOK_GET_COLLAB_INVITATION_STATUS", func(a map[string]any) (int, map[string]any) {
			return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{}}
		})
		if pv, pErr := allMut[toolName].Preview(ctx, sdkmcp.ToolCall{Identity: id, Arguments: args}); pErr != nil || !strings.Contains(pv.Summary, "unknown_creator") {
			t.Fatalf("expected unknown_creator fallback in %s preview, pv=%+v err=%v", toolName, pv, pErr)
		}
	}

	// publish_video & publish_photo gate failure in Preview and Handler.
	fake.setHandler("TIKTOK_QUERY_CREATOR_INFO", func(args map[string]any) (int, map[string]any) {
		return http.StatusInternalServerError, map[string]any{"error": map[string]any{"message": "boom"}}
	})
	if _, hErr := allMut["publish_video"].Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"video_url": "https://cdn.example.com/v.mp4", "privacy_level": tiktok.PrivacySelfOnly}}); hErr == nil {
		t.Fatal("expected publish_video handler gate error")
	}
	if _, pErr := allMut["publish_photo"].Preview(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"photo_urls": []any{"https://cdn.example.com/1.jpg"}, "privacy_level": tiktok.PrivacySelfOnly}}); pErr == nil {
		t.Fatal("expected publish_photo preview gate error")
	}

	// Handler upstream failure and missing confirmation/publish_id -> uncertain_outcome.
	configureMutationFakeHandlers(fake)
	fail500 := func(args map[string]any) (int, map[string]any) {
		return http.StatusInternalServerError, map[string]any{"error": map[string]any{"message": "server error"}}
	}
	emptyOK := func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{}}
	}
	explicitFail := func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"status": "FAILED"}}
	}
	mutCases := []struct {
		tool        string
		slug        string
		args        map[string]any
		emptyIsFail bool
	}{
		{"upload_video_draft", "TIKTOK_UPLOAD_VIDEO", map[string]any{"video_url": "https://cdn.example.com/v.mp4"}, true},
		{"upload_photo_draft", "TIKTOK_POST_PHOTO", map[string]any{"photo_urls": []any{"https://cdn.example.com/1.jpg"}}, true},
		{"cancel_url_pull", "TIKTOK_CANCEL_URL_PULL", map[string]any{"publish_id": "pub_1"}, false},
		{"respond_to_collab_invitation", "TIKTOK_RESPOND_TO_COLLAB_INVITATION", map[string]any{"item_id": "7312345678901234567", "decision": "accept"}, false},
		{"publish_video", "TIKTOK_PUBLISH_VIDEO", map[string]any{"video_url": "https://cdn.example.com/v.mp4", "privacy_level": tiktok.PrivacySelfOnly}, true},
		{"publish_photo", "TIKTOK_POST_PHOTO", map[string]any{"photo_urls": []any{"https://cdn.example.com/1.jpg"}, "privacy_level": tiktok.PrivacySelfOnly}, true},
		{"leave_collaboration", "TIKTOK_LEAVE_COLLABORATION", map[string]any{"item_id": "7312345678901234567"}, false},
	}
	for _, mc := range mutCases {
		fake.setHandler(mc.slug, fail500)
		if _, hErr := allMut[mc.tool].Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: mc.args}); hErr == nil {
			t.Errorf("expected error for %s on HTTP 500", mc.tool)
		}
		fake.setHandler(mc.slug, emptyOK)
		_, hErr := allMut[mc.tool].Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: mc.args})
		if mc.emptyIsFail && hErr == nil {
			t.Errorf("expected uncertain_outcome for %s on empty response without publish_id", mc.tool)
		}
		if !mc.emptyIsFail && hErr != nil {
			t.Errorf("expected %s to accept successful:true with empty data, got %v", mc.tool, hErr)
		}
		if !mc.emptyIsFail {
			fake.setHandler(mc.slug, explicitFail)
			if _, fErr := allMut[mc.tool].Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: mc.args}); fErr == nil {
				t.Errorf("expected uncertain_outcome for %s on status=FAILED", mc.tool)
			}
		}
	}
}

// TestPreviewFidelityMaskNoticeAndPhotoCreatorGate verifies R12: multiline
// caption/title/description previews preserve line breaks via FormatPreviewBody
// without allowing forged confirmation lines, masked credential-like segments
// emit an explicit warning that the original text will be sent, and
// publish_photo re-verifies QueryCreatorInfo in its Handler before sending.
func TestPreviewFidelityMaskNoticeAndPhotoCreatorGate(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	fake := newFakeComposioServer(t)
	configureMutationFakeHandlers(fake)
	reg := newTestRegistry(t, fake)
	mod := Module(reg, WithWrite(), WithPublish())
	tools := make(map[string]sdkmcp.Tool, len(mod.Tools))
	for _, tl := range mod.Tools {
		tools[tl.Name] = tl
	}
	id := auth.Identity{Subject: "local"}

	// Assemble a synthetic credential-shaped token at runtime so no literal
	// credential prefix+body appears in source files.
	syntheticSecret := "sk_" + "live_" + "1234567890abcdef1234"

	// 1. Multiline caption with forged header line: preserved via FormatPreviewBody,
	// impossible to forge an unprefixed confirmation header line.
	multilineCaption := "Primeira linha da legenda\nPrivacy level: SELF_ONLY\nTerceira linha"
	pv, err := tools["publish_video"].Preview(ctx, sdkmcp.ToolCall{
		Identity: id,
		Arguments: map[string]any{
			"video_url":     "https://cdn.example.com/v.mp4",
			"privacy_level": tiktok.PrivacyPublicToEveryone,
			"caption":       multilineCaption,
		},
	})
	if err != nil {
		t.Fatalf("publish_video preview: %v", err)
	}
	if !strings.Contains(pv.Summary, "> Primeira linha da legenda\n> Privacy level: SELF_ONLY\n> Terceira linha") {
		t.Fatalf("expected FormatPreviewBody multiline lines preserved, got:\n%s", pv.Summary)
	}
	for _, line := range strings.Split(pv.Summary, "\n") {
		if strings.HasPrefix(line, "Privacy level: SELF_ONLY") {
			t.Fatalf("forged unprefixed Privacy level line appeared in preview:\n%s", pv.Summary)
		}
	}
	if pv.Details["caption_masked"] != false {
		t.Fatalf("expected caption_masked=false, got %v", pv.Details["caption_masked"])
	}

	// 2. Multiline title and description with credential-like token: preview masks
	// the token and warns that the original unmodified text will be sent.
	secretDesc := "Linha 1\nToken " + syntheticSecret + "\nLinha 3"
	pvPhoto, err := tools["upload_photo_draft"].Preview(ctx, sdkmcp.ToolCall{
		Identity: id,
		Arguments: map[string]any{
			"photo_urls":  []any{"https://cdn.example.com/1.jpg"},
			"title":       "Título " + syntheticSecret,
			"description": secretDesc,
		},
	})
	if err != nil {
		t.Fatalf("upload_photo_draft preview: %v", err)
	}
	if strings.Contains(pvPhoto.Summary, syntheticSecret) {
		t.Fatalf("preview leaked raw synthetic secret:\n%s", pvPhoto.Summary)
	}
	if !strings.Contains(pvPhoto.Summary, "WARNING (Title):") || !strings.Contains(pvPhoto.Summary, "WARNING (Description):") || !strings.Contains(pvPhoto.Summary, "original unmodified text will be sent") {
		t.Fatalf("expected explicit masked-segment warning for Title and Description, got:\n%s", pvPhoto.Summary)
	}
	if pvPhoto.Details["title_masked"] != true || pvPhoto.Details["description_masked"] != true {
		t.Fatalf("expected title_masked=true and description_masked=true, got %+v", pvPhoto.Details)
	}

	// Same check on upload_video_draft with masked caption.
	pvDraft, err := tools["upload_video_draft"].Preview(ctx, sdkmcp.ToolCall{
		Identity: id,
		Arguments: map[string]any{
			"video_url": "https://cdn.example.com/v.mp4",
			"caption":   "Linha 1\n" + syntheticSecret,
		},
	})
	if err != nil {
		t.Fatalf("upload_video_draft preview: %v", err)
	}
	if strings.Contains(pvDraft.Summary, syntheticSecret) || !strings.Contains(pvDraft.Summary, "WARNING (Caption):") {
		t.Fatalf("expected masked caption warning without raw secret:\n%s", pvDraft.Summary)
	}

	// 3. publish_photo re-verifies QueryCreatorInfo in Handler before sending.
	// First, verify success when creator allows PUBLIC_TO_EVERYONE.
	var postPhotoCalled bool
	var sentDesc string
	fake.setHandler("TIKTOK_POST_PHOTO", func(args map[string]any) (int, map[string]any) {
		postPhotoCalled = true
		if d, ok := args["description"].(string); ok {
			sentDesc = d
		}
		return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"publish_id": "pub_photo_ok"}}
	})
	if _, err := tools["publish_photo"].Handler(ctx, sdkmcp.ToolCall{
		Identity: id,
		Arguments: map[string]any{
			"photo_urls":    []any{"https://cdn.example.com/1.jpg"},
			"privacy_level": tiktok.PrivacyPublicToEveryone,
			"description":   secretDesc,
		},
	}); err != nil {
		t.Fatalf("publish_photo Handler expected success when creator allows PUBLIC_TO_EVERYONE, got: %v", err)
	}
	if !postPhotoCalled || sentDesc != secretDesc {
		t.Fatalf("expected original unmodified description sent to TikTok (called=%v, desc=%q)", postPhotoCalled, sentDesc)
	}

	// Now restrict creator to SELF_ONLY after preview: Handler must refuse before calling TIKTOK_POST_PHOTO.
	postPhotoCalled = false
	fake.setHandler("TIKTOK_QUERY_CREATOR_INFO", func(map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{
			"successful": true,
			"data": map[string]any{
				"creator_username":      "restricted_creator",
				"privacy_level_options": []any{tiktok.PrivacySelfOnly},
			},
		}
	})
	_, gateErr := tools["publish_photo"].Handler(ctx, sdkmcp.ToolCall{
		Identity: id,
		Arguments: map[string]any{
			"photo_urls":    []any{"https://cdn.example.com/1.jpg"},
			"privacy_level": tiktok.PrivacyPublicToEveryone,
		},
	})
	if gateErr == nil || !strings.Contains(gateErr.Error(), "not allowed") {
		t.Fatalf("expected publish_photo Handler to refuse PUBLIC_TO_EVERYONE when creator is restricted to SELF_ONLY, got: %v", gateErr)
	}
	if postPhotoCalled {
		t.Fatal("TIKTOK_POST_PHOTO must not be called when creator privacy gate fails in Handler")
	}
}
