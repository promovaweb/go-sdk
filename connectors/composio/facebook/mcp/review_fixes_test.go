package facebookmcp_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio"
	facebookmcp "github.com/promovaweb/go-sdk/connectors/composio/facebook/mcp"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
)

// TestReviewFixesTargetStateRealResponseAndMessenger verifies every R11 review
// requirement: create_comment target reading, real Graph API {"success":true}
// / false / empty responses, Page ownership checks in execution, reschedule_post
// state/no-op/weekday+UTC guards, update_post/update_comment state/no-op/third-
// party comment/before-after hidden guards, delete attachment/unreadable/external
// author previews, @[ID] mention warnings, and send_message limits/tags/24h/name.
func TestReviewFixesTargetStateRealResponseAndMessenger(t *testing.T) {
	t.Parallel()
	srv := newFakeFacebookServer()
	defer srv.Close()
	h := newFullHarness(t, srv)

	// 1. create_comment reads target post and shows author + text; also works on target comment.
	isErr, body, preview := confirmAndCall(t, h, "facebook_create_comment", map[string]any{
		"page_id":   "12345",
		"object_id": "12345_1",
		"message":   "Obrigado @[u_9]!",
	})
	if isErr {
		t.Fatalf("create_comment on post failed: %s", body)
	}
	for _, want := range []string{"12345_1", "Target author:", "Acme Page", "Target content", "Post body", "@mentions that will notify: @[u_9]"} {
		if !strings.Contains(preview, want) {
			t.Errorf("create_comment on post preview missing %q:\n%s", want, preview)
		}
	}

	// create_comment replying to a comment (GetPost fails 404 -> falls back to GetComment).
	srv.setFailNext("FACEBOOK_GET_POST", http.StatusNotFound, `{"error":{"message":"not a post"}}`)
	isErr, body = callTool(t, h, "facebook_create_comment", map[string]any{
		"page_id":   "12345",
		"object_id": "c_1",
		"message":   "Resposta ao comentario",
	})
	if isErr {
		t.Fatalf("create_comment on comment preview failed: %s", body)
	}
	for _, want := range []string{"c_1", "Target author:", "Bob Reader", "Original comment text"} {
		if !strings.Contains(body, want) {
			t.Errorf("create_comment on comment preview missing %q:\n%s", want, body)
		}
	}

	// create_comment refuses when target cannot be read (both GetPost and GetComment fail).
	srv.setCustomResponse("FACEBOOK_GET_POST", `{}`)
	srv.setCustomResponse("FACEBOOK_GET_COMMENT", `{}`)
	isErr, body = callTool(t, h, "facebook_create_comment", map[string]any{
		"page_id":   "12345",
		"object_id": "missing_obj",
		"message":   "Should fail",
	})
	srv.setCustomResponse("FACEBOOK_GET_POST", "")
	srv.setCustomResponse("FACEBOOK_GET_COMMENT", "")
	if !isErr || !strings.Contains(body, `"not_found"`) {
		t.Errorf("expected not_found when create_comment target unreadable, got isErr=%v body=%s", isErr, body)
	}

	// create_comment refuses when target belongs to another Page.
	isErr, body = callTool(t, h, "facebook_create_comment", map[string]any{
		"page_id":   "12345",
		"object_id": "99999_1",
		"message":   "Wrong page",
	})
	if !isErr || !strings.Contains(body, `"forbidden"`) {
		t.Errorf("expected forbidden for cross-page create_comment, got isErr=%v body=%s", isErr, body)
	}

	// 2. Real Graph API response handling: success=false -> upstream_rejected; {} -> uncertain_outcome; {"id":...} -> ok.
	srv.setCustomResponse("FACEBOOK_UPDATE_POST", `{"success":false}`)
	isErr, body, _ = confirmAndCall(t, h, "facebook_update_post", map[string]any{
		"page_id": "12345",
		"post_id": "12345_1",
		"message": "New text for false test",
	})
	if !isErr || !strings.Contains(body, `"upstream_rejected"`) {
		t.Errorf("expected upstream_rejected on success=false, got isErr=%v body=%s", isErr, body)
	}
	srv.setCustomResponse("FACEBOOK_UPDATE_POST", `{}`)
	isErr, body, _ = confirmAndCall(t, h, "facebook_update_post", map[string]any{
		"page_id": "12345",
		"post_id": "12345_1",
		"message": "New text for empty test",
	})
	if !isErr || !strings.Contains(body, `"uncertain_outcome"`) {
		t.Errorf("expected uncertain_outcome on empty response, got isErr=%v body=%s", isErr, body)
	}
	srv.setCustomResponse("FACEBOOK_UPDATE_POST", `{"id":"12345_1"}`)
	isErr, body, _ = confirmAndCall(t, h, "facebook_update_post", map[string]any{
		"page_id": "12345",
		"post_id": "12345_1",
		"message": "New text for id-only response",
	})
	if isErr {
		t.Errorf("expected id-only update_post response to succeed, got %s", body)
	}
	srv.setCustomResponse("FACEBOOK_UPDATE_POST", "")

	// 3. reschedule_post: rejects published post, unknown state, and identical scheduled time; shows weekday + UTC.
	isErr, body = callTool(t, h, "facebook_reschedule_post", map[string]any{
		"page_id":                "12345",
		"post_id":                "12345_1", // published post
		"scheduled_publish_time": "2027-01-10T18:00:00Z",
	})
	if !isErr || !strings.Contains(body, `"invalid_argument"`) {
		t.Errorf("expected invalid_argument rescheduling published post, got isErr=%v body=%s", isErr, body)
	}
	// Same scheduled timestamp (1800000000 = 2027-01-15T08:00:00Z).
	isErr, body = callTool(t, h, "facebook_reschedule_post", map[string]any{
		"page_id":                "12345",
		"post_id":                "12345_sched_1",
		"scheduled_publish_time": "1800000000",
	})
	if !isErr || !strings.Contains(body, `"invalid_argument"`) {
		t.Errorf("expected invalid_argument rescheduling to same timestamp, got isErr=%v body=%s", isErr, body)
	}
	// Valid reschedule shows weekday and UTC timezone in both before and after.
	isErr, body, preview = confirmAndCall(t, h, "facebook_reschedule_post", map[string]any{
		"page_id":                "12345",
		"post_id":                "12345_sched_1",
		"scheduled_publish_time": "2027-01-10T18:00:00Z",
	})
	if isErr {
		t.Fatalf("valid reschedule_post failed: %s", body)
	}
	for _, want := range []string{"(Fri, UTC)", "(Sun, UTC)"} {
		if !strings.Contains(preview, want) {
			t.Errorf("reschedule_post preview missing weekday/UTC %q:\n%s", want, preview)
		}
	}

	// 4. update_post: rejects identical text; shows real visibility (scheduled, hidden, unknown).
	srv.setCustomResponse("FACEBOOK_GET_POST", `{"id":"12345_1","message":"Same text","is_published":true,"from":{"id":"12345","name":"Acme Page"}}`)
	isErr, body = callTool(t, h, "facebook_update_post", map[string]any{
		"page_id": "12345",
		"post_id": "12345_1",
		"message": "Same text",
	})
	if !isErr || !strings.Contains(body, `"invalid_argument"`) {
		t.Errorf("expected invalid_argument for unchanged post text, got isErr=%v body=%s", isErr, body)
	}
	// Scheduled visibility
	srv.setCustomResponse("FACEBOOK_GET_POST", `{"id":"12345_sched_1","message":"Old","is_published":false,"scheduled_publish_time":1800000000,"from":{"id":"12345","name":"Acme Page"}}`)
	isErr, body = callTool(t, h, "facebook_update_post", map[string]any{
		"page_id": "12345",
		"post_id": "12345_sched_1",
		"message": "Updated scheduled text",
	})
	if isErr || !strings.Contains(body, "Visibility: scheduled for") {
		t.Errorf("expected scheduled visibility in update_post preview, got isErr=%v body=%s", isErr, body)
	}
	// Hidden/unpublished visibility (is_published=false, no schedule)
	srv.setCustomResponse("FACEBOOK_GET_POST", `{"id":"12345_draft","message":"Old","is_published":false,"from":{"id":"12345","name":"Acme Page"}}`)
	isErr, body = callTool(t, h, "facebook_update_post", map[string]any{
		"page_id": "12345",
		"post_id": "12345_draft",
		"message": "Updated draft text",
	})
	if isErr || !strings.Contains(body, "Visibility: hidden/unpublished") {
		t.Errorf("expected hidden/unpublished visibility, got isErr=%v body=%s", isErr, body)
	}
	// Hidden via is_hidden=true when is_published omitted
	srv.setCustomResponse("FACEBOOK_GET_POST", `{"id":"12345_hid","message":"Old","is_hidden":true,"from":{"id":"12345","name":"Acme Page"}}`)
	isErr, body = callTool(t, h, "facebook_update_post", map[string]any{
		"page_id": "12345",
		"post_id": "12345_hid",
		"message": "Updated hidden text",
	})
	if isErr || !strings.Contains(body, "Visibility: hidden (not publicly visible") {
		t.Errorf("expected hidden visibility, got isErr=%v body=%s", isErr, body)
	}
	srv.setCustomResponse("FACEBOOK_GET_POST", "")

	// 5. update_comment: rejects editing another user's text; allows hiding another user's comment showing before/after; rejects no-op.
	isErr, body = callTool(t, h, "facebook_update_comment", map[string]any{
		"page_id":    "12345",
		"comment_id": "c_1", // Bob Reader
		"message":    "Trying to rewrite Bob",
	})
	if !isErr || !strings.Contains(body, `"forbidden"`) {
		t.Errorf("expected forbidden editing another user's comment text, got isErr=%v body=%s", isErr, body)
	}
	// Hiding Bob's comment without changing message succeeds and shows before -> after hidden state.
	isErr, body, preview = confirmAndCall(t, h, "facebook_update_comment", map[string]any{
		"page_id":    "12345",
		"comment_id": "c_1",
		"is_hidden":  true,
	})
	if isErr {
		t.Fatalf("hiding another user's comment failed: %s", body)
	}
	for _, want := range []string{"Hidden: false", "will be HIDDEN"} {
		if !strings.Contains(preview, want) {
			t.Errorf("hide comment preview missing %q:\n%s", want, preview)
		}
	}
	// No-op hide (already false -> false) refused.
	isErr, body = callTool(t, h, "facebook_update_comment", map[string]any{
		"page_id":    "12345",
		"comment_id": "c_1",
		"is_hidden":  false,
	})
	if !isErr || !strings.Contains(body, `"invalid_argument"`) {
		t.Errorf("expected invalid_argument for no-op is_hidden, got isErr=%v body=%s", isErr, body)
	}
	// No-op text on Page's own comment refused.
	isErr, body = callTool(t, h, "facebook_update_comment", map[string]any{
		"page_id":    "12345",
		"comment_id": "c_page_1",
		"message":    "Original comment text",
	})
	if !isErr || !strings.Contains(body, `"invalid_argument"`) {
		t.Errorf("expected invalid_argument for unchanged Page comment text, got isErr=%v body=%s", isErr, body)
	}

	// 6. delete_post & delete_comment: attachment shown when no text, unreadable text distinct from empty, external comment author warning.
	srv.setCustomResponse("FACEBOOK_GET_POST", `{"id":"12345_photo","message":"","full_picture":"https://cdn.example.com/p.jpg","attachments":{"data":[{"media_type":"photo","type":"photo"}]},"from":{"id":"12345","name":"Acme Page"}}`)
	isErr, body = callTool(t, h, "facebook_delete_post", map[string]any{
		"page_id": "12345",
		"post_id": "12345_photo",
	})
	if isErr || !strings.Contains(body, "(no text; attachment: photo)") || strings.Contains(body, "(empty)") {
		t.Errorf("expected attachment indicator instead of (empty), got isErr=%v body=%s", isErr, body)
	}
	// Post with omitted message field -> (text unavailable from API), distinct from empty text.
	srv.setCustomResponse("FACEBOOK_GET_POST", `{"id":"12345_notext","from":{"id":"12345","name":"Acme Page"}}`)
	isErr, body = callTool(t, h, "facebook_delete_post", map[string]any{
		"page_id": "12345",
		"post_id": "12345_notext",
	})
	if isErr || !strings.Contains(body, "(text unavailable from API)") {
		t.Errorf("expected (text unavailable from API), got isErr=%v body=%s", isErr, body)
	}
	// Post with explicit empty message and no attachment -> (empty text).
	srv.setCustomResponse("FACEBOOK_GET_POST", `{"id":"12345_empty","message":"","from":{"id":"12345","name":"Acme Page"}}`)
	isErr, body = callTool(t, h, "facebook_delete_post", map[string]any{
		"page_id": "12345",
		"post_id": "12345_empty",
	})
	if isErr || !strings.Contains(body, "(empty text)") {
		t.Errorf("expected (empty text), got isErr=%v body=%s", isErr, body)
	}
	srv.setCustomResponse("FACEBOOK_GET_POST", "")

	// delete_comment on another user's comment with attachment highlights external author and attachment.
	srv.setCustomResponse("FACEBOOK_GET_COMMENT", `{"id":"c_att","message":"","attachment":{"media_type":"video"},"object":{"id":"12345_1"},"from":{"id":"u_9","name":"Bob Reader"}}`)
	isErr, body = callTool(t, h, "facebook_delete_comment", map[string]any{
		"page_id":    "12345",
		"comment_id": "c_att",
	})
	if isErr || !strings.Contains(body, "written by another user") || !strings.Contains(body, "(no text; attachment: video)") {
		t.Errorf("expected external author + attachment in delete_comment preview, got isErr=%v body=%s", isErr, body)
	}
	srv.setCustomResponse("FACEBOOK_GET_COMMENT", "")

	// 7. send_message: 2000-rune limit, tag only with MESSAGE_TAG, only HUMAN_AGENT, 24h window note.
	isErr, body = callTool(t, h, "facebook_send_message", map[string]any{
		"page_id":      "12345",
		"recipient_id": "u_77",
		"message_text": strings.Repeat("é", 2001),
	})
	if !isErr || !strings.Contains(body, "2000") {
		t.Errorf("expected 2000-char limit error, got isErr=%v body=%s", isErr, body)
	}
	// Exactly 2000 multibyte runes passes validation and shows 24-hour window explanation.
	isErr, body = callTool(t, h, "facebook_send_message", map[string]any{
		"page_id":      "12345",
		"recipient_id": "u_77",
		"message_text": strings.Repeat("é", 2000),
	})
	if isErr || !strings.Contains(body, "24-hour window") {
		t.Errorf("expected 2000 multibyte runes to pass with 24h window note, got isErr=%v body=%s", isErr, body)
	}
	// Tag without MESSAGE_TAG refused.
	isErr, body = callTool(t, h, "facebook_send_message", map[string]any{
		"page_id":        "12345",
		"recipient_id":   "u_77",
		"message_text":   "Hi",
		"messaging_type": "RESPONSE",
		"tag":            "HUMAN_AGENT",
	})
	if !isErr || !strings.Contains(body, `"invalid_argument"`) {
		t.Errorf("expected error for tag without MESSAGE_TAG, got isErr=%v body=%s", isErr, body)
	}
	// Retired legacy tag refused.
	isErr, body = callTool(t, h, "facebook_send_message", map[string]any{
		"page_id":        "12345",
		"recipient_id":   "u_77",
		"message_text":   "Hi",
		"messaging_type": "MESSAGE_TAG",
		"tag":            "ACCOUNT_UPDATE",
	})
	if !isErr || !strings.Contains(body, "HUMAN_AGENT") {
		t.Errorf("expected error for retired legacy tag, got isErr=%v body=%s", isErr, body)
	}
	// HUMAN_AGENT accepted with 7-day explanation.
	isErr, body = callTool(t, h, "facebook_send_message", map[string]any{
		"page_id":        "12345",
		"recipient_id":   "u_77",
		"message_text":   "Support follow-up",
		"messaging_type": "MESSAGE_TAG",
		"tag":            "HUMAN_AGENT",
	})
	if isErr || !strings.Contains(body, "7 days") {
		t.Errorf("expected HUMAN_AGENT 7-day note, got isErr=%v body=%s", isErr, body)
	}

	// 8. publish_scheduled_post shows weekday + UTC and mention warning.
	isErr, body = callTool(t, h, "facebook_publish_scheduled_post", map[string]any{
		"page_id":                "12345",
		"message":                "Evento com @[12345] e @[12345]",
		"scheduled_publish_time": "2027-01-10T18:00:00Z",
	})
	if isErr || !strings.Contains(body, "(Sun, UTC)") || !strings.Contains(body, "@mentions that will notify: @[12345]") {
		t.Errorf("expected weekday/UTC + deduplicated mention warning, got isErr=%v body=%s", isErr, body)
	}

	// 9. Verify Handler re-checks ownership directly (bypassing Preview via module tool Handler).
	reg := facebookmcp.NewAccountRegistry(facebookmcp.WithCustomHosts())
	if err := reg.Register("local", facebookmcp.Account{
		Alias:              "pagina",
		APIKey:             composio.NewSecret("test-key"),
		UserID:             "user_alice",
		ConnectedAccountID: "ca_alice_fb",
		BaseURL:            srv.URL(),
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}
	mod := facebookmcp.Module(reg, facebookmcp.WithCustomHosts(), facebookmcp.WithClock(fixedClock), facebookmcp.WithDelete())
	byName := make(map[string]sdkmcp.Tool, len(mod.Tools))
	for _, tl := range mod.Tools {
		byName[tl.Name] = tl
	}
	for _, tc := range []struct {
		name string
		args map[string]any
	}{
		{"update_post", map[string]any{"page_id": "12345", "post_id": "99999_1", "message": "x"}},
		{"reschedule_post", map[string]any{"page_id": "12345", "post_id": "99999_sched_1", "scheduled_publish_time": "2027-01-10T18:00:00Z"}},
		{"create_comment", map[string]any{"page_id": "12345", "object_id": "99999_1", "message": "x"}},
		{"delete_post", map[string]any{"page_id": "12345", "post_id": "99999_1"}},
	} {
		rawArgs, _ := json.Marshal(tc.args)
		var decoded map[string]any
		_ = json.Unmarshal(rawArgs, &decoded)
		if _, err := byName[tc.name].Handler(context.Background(), sdkmcp.ToolCall{
			Account:   "pagina",
			Arguments: decoded,
		}); err == nil {
			t.Errorf("%s Handler expected error on cross-page target", tc.name)
		}
	}
}
