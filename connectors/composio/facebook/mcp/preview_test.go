package facebookmcp_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/connectors/composio"
	facebookmcp "github.com/promovaweb/go-sdk/connectors/composio/facebook/mcp"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
)

// fixedClock returns a deterministic UTC timestamp (2027-01-01T12:00:00Z) so
// Meta's 10-minute to 6-month scheduling window tests are deterministic.
func fixedClock() time.Time {
	return time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
}

// newFullServer builds an *sdkmcp.Server with write, publish, messenger, and
// delete groups enabled and full permissions for testing guarded mutations.
func newFullServer(t *testing.T, srv *fakeFacebookServer, mcpOpts ...sdkmcp.Option) *sdkmcp.Server {
	t.Helper()
	reg := facebookmcp.NewAccountRegistry(facebookmcp.WithCustomHosts())
	if err := reg.Register("local", facebookmcp.Account{
		Alias:              "pagina",
		Label:              "Pagina Principal",
		APIKey:             composio.NewSecret("test-composio-key-123456"),
		UserID:             "user_alice",
		ConnectedAccountID: "ca_alice_fb",
		BaseURL:            srv.URL(),
	}); err != nil {
		t.Fatalf("Register failed: %v", err)
	}
	baseOpts := []sdkmcp.Option{
		sdkmcp.WithPermissions(sdkmcp.Permissions{Read: true, Write: true, Delete: true}),
		sdkmcp.WithGroups(
			"accounts",
			"pages",
			"posts",
			"comments",
			"insights",
			"messenger_read",
			facebookmcp.GroupWrite,
			facebookmcp.GroupPublish,
			facebookmcp.GroupMessenger,
			facebookmcp.GroupDelete,
		),
	}
	baseOpts = append(baseOpts, mcpOpts...)
	s, err := facebookmcp.NewServer(
		reg,
		baseOpts,
		facebookmcp.WithCustomHosts(),
		facebookmcp.WithClock(fixedClock),
		facebookmcp.WithPublish(),
		facebookmcp.WithMessenger(),
		facebookmcp.WithDelete(),
	)
	if err != nil {
		t.Fatalf("NewServer failed: %v", err)
	}
	return s
}

// newFullHarness builds an mcptest.Harness with all mutation groups enabled.
func newFullHarness(t *testing.T, srv *fakeFacebookServer, mcpOpts ...sdkmcp.Option) *mcptest.Harness {
	t.Helper()
	s := newFullServer(t, srv, mcpOpts...)
	h, err := mcptest.NewHarness(context.Background(), s)
	if err != nil {
		t.Fatalf("NewHarness failed: %v", err)
	}
	t.Cleanup(func() { _ = h.Close() })
	return h
}

// confirmAndCall calls toolName once to obtain a confirm_token and then
// confirms execution with the same arguments.
func confirmAndCall(t *testing.T, h *mcptest.Harness, toolName string, args map[string]any) (bool, string, string) {
	t.Helper()
	isErr, first := callTool(t, h, toolName, args)
	if isErr {
		t.Fatalf("preview for %s returned error: %s", toolName, first)
	}
	var env struct {
		ConfirmToken string `json:"confirm_token"`
	}
	if err := json.Unmarshal([]byte(first), &env); err != nil || env.ConfirmToken == "" {
		t.Fatalf("expected confirm_token from %s, got: %s", toolName, first)
	}
	confirmed := make(map[string]any, len(args)+1)
	for k, v := range args {
		confirmed[k] = v
	}
	confirmed["confirm_token"] = env.ConfirmToken
	resErr, resBody := callTool(t, h, toolName, confirmed)
	return resErr, resBody, first
}

// TestAllWriteAndDeletePreviewsCoverInputSchema proves that every guarded tool
// in write, publish, messenger, and delete surfaces every InputSchema property
// in its confirmation preview with mutation-sensitive values.
func TestAllWriteAndDeletePreviewsCoverInputSchema(t *testing.T) {
	t.Parallel()
	srv := newFakeFacebookServer()
	defer srv.Close()

	reg := facebookmcp.NewAccountRegistry(facebookmcp.WithCustomHosts())
	if err := reg.Register("local", facebookmcp.Account{
		Alias:              "pagina",
		Label:              "Pagina Principal",
		APIKey:             composio.NewSecret("test-composio-key-123456"),
		UserID:             "user_alice",
		ConnectedAccountID: "ca_alice_fb",
		BaseURL:            srv.URL(),
	}); err != nil {
		t.Fatalf("Register failed: %v", err)
	}

	mod := facebookmcp.Module(
		reg,
		facebookmcp.WithCustomHosts(),
		facebookmcp.WithClock(fixedClock),
		facebookmcp.WithPublish(),
		facebookmcp.WithMessenger(),
		facebookmcp.WithDelete(),
	)

	mcptest.AssertPreviewCoversInputSchema(context.Background(), t, mod, mcptest.PreviewCoverageConfig{
		Variants: map[string][]mcptest.PreviewVariant{
			"update_post": {{
				Account: "pagina",
				Arguments: map[string]any{
					"page_id": "12345",
					"post_id": "12345_100",
					"message": "Updated post announcement",
				},
				AlternateArguments: map[string]any{"message": "Different post text"},
				Expect: map[string]string{
					"page_id": "12345",
					"post_id": "12345_100",
					"message": "Updated post announcement",
				},
			}},
			"reschedule_post": {{
				Account: "pagina",
				Arguments: map[string]any{
					"page_id":                "12345",
					"post_id":                "12345_sched_100",
					"scheduled_publish_time": "2027-01-05T15:00:00Z",
				},
				AlternateArguments: map[string]any{"scheduled_publish_time": "2027-01-06T15:00:00Z"},
				Expect: map[string]string{
					"page_id":                "12345",
					"post_id":                "12345_sched_100",
					"scheduled_publish_time": "2027-01-05T15:00:00Z",
				},
			}},
			"create_comment": {{
				Account: "pagina",
				Arguments: map[string]any{
					"page_id":   "12345",
					"object_id": "12345_100",
					"message":   "Thanks for reading!",
				},
				AlternateArguments: map[string]any{"message": "Another reply"},
				Expect: map[string]string{
					"page_id":   "12345",
					"object_id": "12345_100",
					"message":   "Thanks for reading!",
				},
			}},
			"update_comment": {{
				Account: "pagina",
				Arguments: map[string]any{
					"page_id":    "12345",
					"comment_id": "c_page_1",
					"message":    "Edited comment text",
					"is_hidden":  true,
				},
				AlternateArguments: map[string]any{"message": "Another edit", "is_hidden": false},
				Expect: map[string]string{
					"page_id":    "12345",
					"comment_id": "c_page_1",
					"message":    "Edited comment text",
					"is_hidden":  "Hidden: false -> true",
				},
			}},
			"publish_post": {{
				Account: "pagina",
				Arguments: map[string]any{
					"page_id": "12345",
					"message": "Public product launch",
					"link":    "https://promovaweb.com/launch",
				},
				AlternateArguments: map[string]any{"message": "Other launch"},
				Expect: map[string]string{
					"page_id": "12345",
					"message": "Public product launch",
					"link":    "https://promovaweb.com/launch",
				},
			}},
			"publish_photo_post": {{
				Account: "pagina",
				Arguments: map[string]any{
					"page_id": "12345",
					"url":     "https://cdn.example.com/banner.jpg",
					"caption": "Release banner",
				},
				AlternateArguments: map[string]any{"caption": "Other caption"},
				Expect: map[string]string{
					"page_id": "12345",
					"url":     "https://cdn.example.com/banner.jpg",
					"caption": "Release banner",
				},
			}},
			"publish_scheduled_post": {{
				Account: "pagina",
				Arguments: map[string]any{
					"page_id":                "12345",
					"message":                "Scheduled webinar reminder",
					"link":                   "https://promovaweb.com/webinar",
					"scheduled_publish_time": "2027-01-10T18:00:00Z",
				},
				AlternateArguments: map[string]any{"message": "Other reminder"},
				Expect: map[string]string{
					"page_id":                "12345",
					"message":                "Scheduled webinar reminder",
					"link":                   "https://promovaweb.com/webinar",
					"scheduled_publish_time": "2027-01-10T18:00:00Z",
				},
			}},
			"send_message": {{
				Account: "pagina",
				Arguments: map[string]any{
					"page_id":        "12345",
					"recipient_id":   "u_77",
					"message_text":   "Hello Carol, your order is ready.",
					"messaging_type": "MESSAGE_TAG",
					"tag":            "HUMAN_AGENT",
				},
				AlternateArguments: map[string]any{"message_text": "Different message"},
				Expect: map[string]string{
					"page_id":        "12345",
					"recipient_id":   "u_77",
					"message_text":   "Hello Carol, your order is ready.",
					"messaging_type": "MESSAGE_TAG",
					"tag":            "HUMAN_AGENT",
				},
			}},
			"delete_post": {{
				Account: "pagina",
				Arguments: map[string]any{
					"page_id": "12345",
					"post_id": "12345_100",
				},
				AlternateArguments: map[string]any{"post_id": "12345_200"},
				Expect: map[string]string{
					"page_id": "12345",
					"post_id": "12345_100",
				},
			}},
			"delete_comment": {{
				Account: "pagina",
				Arguments: map[string]any{
					"page_id":    "12345",
					"comment_id": "c_1",
				},
				AlternateArguments: map[string]any{"comment_id": "c_2"},
				Expect: map[string]string{
					"page_id":    "12345",
					"comment_id": "c_1",
				},
			}},
		},
	})
}

// TestWriteGroupConfirmationAndPreviews covers R5: write group requires
// AllowWrite + WithGroups, previews show Page name, before/after state,
// public-visibility warning, safe newline formatting, reject invalid arguments
// in preview, and pass AssertRejectsChangedPreview and
// AssertElicitationShowsFullPreview.
func TestWriteGroupConfirmationAndPreviews(t *testing.T) {
	t.Parallel()
	srv := newFakeFacebookServer()
	defer srv.Close()

	reg := facebookmcp.NewAccountRegistry(facebookmcp.WithCustomHosts())
	if err := reg.Register("local", facebookmcp.Account{
		Alias:              "pagina",
		Label:              "Pagina Principal",
		APIKey:             composio.NewSecret("test-composio-key-123456"),
		UserID:             "user_alice",
		ConnectedAccountID: "ca_alice_fb",
		BaseURL:            srv.URL(),
	}); err != nil {
		t.Fatalf("Register failed: %v", err)
	}

	s, err := facebookmcp.NewServer(
		reg,
		[]sdkmcp.Option{
			sdkmcp.AllowWrite(),
			sdkmcp.WithGroups("accounts", "pages", "posts", "comments", "insights", "messenger_read", facebookmcp.GroupWrite),
		},
		facebookmcp.WithCustomHosts(),
		facebookmcp.WithClock(fixedClock),
	)
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	h, err := mcptest.NewHarness(context.Background(), s)
	if err != nil {
		t.Fatalf("NewHarness: %v", err)
	}
	defer func() { _ = h.Close() }()

	// update_post: before/after, Page name, public warning, newline injection safely quoted via FormatPreviewBody.
	isErr, body, preview := confirmAndCall(t, h, "facebook_update_post", map[string]any{
		"page_id": "12345",
		"post_id": "12345_1",
		"message": "New line 1\nWARNING: Forged header",
	})
	if isErr {
		t.Fatalf("facebook_update_post failed: %s", body)
	}
	var parsedPreview struct {
		Preview struct {
			Summary string `json:"summary"`
		} `json:"preview"`
	}
	if err := json.Unmarshal([]byte(preview), &parsedPreview); err != nil {
		t.Fatalf("unmarshal update_post preview: %v", err)
	}
	for _, want := range []string{"Acme Page", "publicly visible", "Post body", "BEGIN Before", "BEGIN After", "> WARNING: Forged header"} {
		if !strings.Contains(parsedPreview.Preview.Summary, want) {
			t.Errorf("update_post preview missing %q: %s", want, parsedPreview.Preview.Summary)
		}
	}
	if !strings.Contains(body, `"status":"updated"`) {
		t.Errorf("unexpected update_post response: %s", body)
	}

	// reschedule_post: before/after timestamps, Page name, public warning.
	isErr, body, preview = confirmAndCall(t, h, "facebook_reschedule_post", map[string]any{
		"page_id":                "12345",
		"post_id":                "12345_sched_1",
		"scheduled_publish_time": "2027-01-15T14:30:00Z",
	})
	if isErr {
		t.Fatalf("facebook_reschedule_post failed: %s", body)
	}
	for _, want := range []string{"Acme Page", "publicly visible", "2027-01-15T14:30:00Z", "Before scheduled time:"} {
		if !strings.Contains(preview, want) {
			t.Errorf("reschedule_post preview missing %q: %s", want, preview)
		}
	}

	// create_comment: Page name, public warning, comment body.
	isErr, body, preview = confirmAndCall(t, h, "facebook_create_comment", map[string]any{
		"page_id":   "12345",
		"object_id": "12345_1",
		"message":   "Public reply text",
	})
	if isErr {
		t.Fatalf("facebook_create_comment failed: %s", body)
	}
	for _, want := range []string{"Acme Page", "publicly visible", "Public reply text"} {
		if !strings.Contains(preview, want) {
			t.Errorf("create_comment preview missing %q: %s", want, preview)
		}
	}
	if !strings.Contains(body, `"comment_id":"c_new_100"`) {
		t.Errorf("unexpected create_comment response: %s", body)
	}

	// update_comment: Page name, author, before/after, hidden flag, public warning.
	isErr, body, preview = confirmAndCall(t, h, "facebook_update_comment", map[string]any{
		"page_id":    "12345",
		"comment_id": "c_page_1",
		"message":    "Revised comment text",
		"is_hidden":  false,
	})
	if isErr {
		t.Fatalf("facebook_update_comment failed: %s", body)
	}
	for _, want := range []string{"Acme Page", "Original comment text", "Revised comment text", "Hidden: false", "publicly visible"} {
		if !strings.Contains(preview, want) {
			t.Errorf("update_comment preview missing %q: %s", want, preview)
		}
	}

	// Invalid arguments must be refused already in Preview (zero write calls).
	srv.resetSlugs()
	for _, tc := range []struct {
		tool string
		args map[string]any
	}{
		{"facebook_update_post", map[string]any{"page_id": "12345", "post_id": "12345_1", "message": "   "}},
		{"facebook_reschedule_post", map[string]any{"page_id": "12345", "post_id": "12345_sched_1", "scheduled_publish_time": "2027-01-01T12:05:00Z"}},
		{"facebook_reschedule_post", map[string]any{"page_id": "12345", "post_id": "12345_sched_1", "scheduled_publish_time": "2028-01-01T12:00:00Z"}},
		{"facebook_reschedule_post", map[string]any{"page_id": "12345", "post_id": "12345_sched_1", "scheduled_publish_time": "not-a-date"}},
		{"facebook_create_comment", map[string]any{"page_id": "../bad", "object_id": "12345_1", "message": "hi"}},
		{"facebook_update_comment", map[string]any{"page_id": "12345", "comment_id": "c_1", "message": ""}},
	} {
		if errFlag, out := callTool(t, h, tc.tool, tc.args); !errFlag {
			t.Errorf("%s(%v) should fail in preview, got: %s", tc.tool, tc.args, out)
		}
	}
	for _, slug := range srv.slugs() {
		if strings.Contains(slug, "UPDATE") || strings.Contains(slug, "RESCHEDULE") || strings.Contains(slug, "CREATE") {
			t.Errorf("invalid preview unexpectedly executed write slug %s", slug)
		}
	}

	// AssertRejectsChangedPreview & AssertElicitationShowsFullPreview in write group.
	srv.resetSlugs()
	mcptest.AssertRejectsChangedPreview(context.Background(), t, s, mcptest.ChangedPreviewConfig{
		Tool: "facebook_update_post",
		Arguments: map[string]any{
			"page_id": "12345",
			"post_id": "12345_1",
			"message": "After text",
		},
		Mutate: func() {
			srv.mu.Lock()
			srv.postMessageOverride = "Changed while waiting for confirmation"
			srv.mu.Unlock()
		},
		VerifyNotExecuted: func() {
			for _, sl := range srv.slugs() {
				if sl == "FACEBOOK_UPDATE_POST" {
					t.Error("FACEBOOK_UPDATE_POST must not execute after preview_changed")
				}
			}
		},
	})
	srv.mu.Lock()
	srv.postMessageOverride = ""
	srv.mu.Unlock()

	srv.resetSlugs()
	mcptest.AssertElicitationShowsFullPreview(context.Background(), t, newFullServer(t, srv), mcptest.FullElicitationConfig{
		Tool: "facebook_update_post",
		Arguments: map[string]any{
			"page_id": "12345",
			"post_id": "12345_1",
			"message": "Elicitation verified body",
		},
		ExpectedSubstrings: []string{"Acme Page", "publicly visible", "Post body", "Elicitation verified body"},
		VerifyNotExecuted: func() {
			for _, sl := range srv.slugs() {
				if sl == "FACEBOOK_UPDATE_POST" {
					t.Error("FACEBOOK_UPDATE_POST must not execute when elicitation is declined")
				}
			}
		},
	})
}

// TestIsolatedGroupsPublishMessengerAndDelete covers R6, R7, R8: isolated
// groups stay off by default even with WithAllGroups, require explicit opt-in,
// enforce full previews with warnings and lost-content details, pass
// AssertRejectsChangedPreview and AssertElicitationShowsFullPreview in every
// isolated group, reject successful:false, and map 5xx/missing-ID/mismatched-ID
// to non-retryable uncertain_outcome without retrying.
func TestIsolatedGroupsPublishMessengerAndDelete(t *testing.T) {
	t.Parallel()
	srv := newFakeFacebookServer()
	defer srv.Close()

	// 1) Even with AllowWrite + AllowDelete + WithAllGroups, isolated groups
	// stay absent unless WithPublish/WithMessenger/WithDelete are passed.
	regOnlyDefault := facebookmcp.NewAccountRegistry(facebookmcp.WithCustomHosts())
	if err := regOnlyDefault.Register("local", facebookmcp.Account{
		Alias:              "pagina",
		APIKey:             composio.NewSecret("test-composio-key-123456"),
		UserID:             "user_alice",
		ConnectedAccountID: "ca_alice_fb",
		BaseURL:            srv.URL(),
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}
	sNoIsolated, err := facebookmcp.NewServer(
		regOnlyDefault,
		[]sdkmcp.Option{
			sdkmcp.WithPermissions(sdkmcp.Permissions{Read: true, Write: true, Delete: true}),
			sdkmcp.WithAllGroups(),
		},
		facebookmcp.WithCustomHosts(),
	)
	if err != nil {
		t.Fatalf("NewServer without isolated opts: %v", err)
	}
	hNoIsolated, err := mcptest.NewHarness(context.Background(), sNoIsolated)
	if err != nil {
		t.Fatalf("NewHarness: %v", err)
	}
	defer func() { _ = hNoIsolated.Close() }()
	toolsNoIso, err := hNoIsolated.ListTools(context.Background())
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}
	for _, tl := range toolsNoIso {
		switch tl.Name {
		case "facebook_publish_post", "facebook_publish_photo_post", "facebook_publish_scheduled_post",
			"facebook_send_message", "facebook_delete_post", "facebook_delete_comment":
			t.Errorf("isolated tool %s must not be exposed without explicit opt-in", tl.Name)
		}
	}

	// 2) Full harness with all isolated groups enabled.
	h := newFullHarness(t, srv)

	// publish_post
	isErr, body, preview := confirmAndCall(t, h, "facebook_publish_post", map[string]any{
		"page_id": "12345",
		"message": "Launching v2 today!",
		"link":    "https://promovaweb.com/v2",
	})
	if isErr {
		t.Fatalf("facebook_publish_post failed: %s", body)
	}
	for _, want := range []string{"Acme Page", "PUBLICLY visible", "https://promovaweb.com/v2", "Launching v2 today!"} {
		if !strings.Contains(preview, want) {
			t.Errorf("publish_post preview missing %q: %s", want, preview)
		}
	}
	if !strings.Contains(body, `"post_id":"12345_pub_99"`) {
		t.Errorf("unexpected publish_post response: %s", body)
	}

	// publish_photo_post
	isErr, body, preview = confirmAndCall(t, h, "facebook_publish_photo_post", map[string]any{
		"page_id": "12345",
		"url":     "https://cdn.example.com/photo.png",
		"caption": "Team photo",
	})
	if isErr {
		t.Fatalf("facebook_publish_photo_post failed: %s", body)
	}
	for _, want := range []string{"Acme Page", "PUBLICLY visible", "https://cdn.example.com/photo.png", "Team photo"} {
		if !strings.Contains(preview, want) {
			t.Errorf("publish_photo_post preview missing %q: %s", want, preview)
		}
	}

	// publish_scheduled_post (Unix seconds input)
	schedUnix := fixedClock().Add(2 * time.Hour).Unix()
	isErr, body, preview = confirmAndCall(t, h, "facebook_publish_scheduled_post", map[string]any{
		"page_id":                "12345",
		"message":                "Scheduled launch",
		"scheduled_publish_time": "1798812000",
	})
	if isErr {
		t.Fatalf("facebook_publish_scheduled_post failed: %s", body)
	}
	_ = schedUnix
	for _, want := range []string{"Acme Page", "PUBLICLY visible", "Scheduled launch", "2027-01-01T14:00:00Z"} {
		if !strings.Contains(preview, want) {
			t.Errorf("publish_scheduled_post preview missing %q: %s", want, preview)
		}
	}

	// send_message with resolved recipient name ("Carol Customer")
	isErr, body, preview = confirmAndCall(t, h, "facebook_send_message", map[string]any{
		"page_id":      "12345",
		"recipient_id": "u_77",
		"message_text": "Hi Carol, thanks for reaching out!",
	})
	if isErr {
		t.Fatalf("facebook_send_message failed: %s", body)
	}
	for _, want := range []string{"Acme Page", "Carol Customer", "external person", "Hi Carol, thanks for reaching out!"} {
		if !strings.Contains(preview, want) {
			t.Errorf("send_message preview missing %q: %s", want, preview)
		}
	}
	if !strings.Contains(body, `"message_id":"m_sent_500"`) {
		t.Errorf("unexpected send_message response: %s", body)
	}

	// send_message with unresolved recipient name must be refused in preview.
	isErr, body = callTool(t, h, "facebook_send_message", map[string]any{
		"page_id":      "12345",
		"recipient_id": "u_unknown_999",
		"message_text": "Hello there",
	})
	if !isErr || !strings.Contains(body, `"not_found"`) {
		t.Errorf("expected not_found refusal for unresolved recipient, got isErr=%v body=%s", isErr, body)
	}

	// delete_post shows Page name, author, lost content, and comment count warning.
	isErr, body, preview = confirmAndCall(t, h, "facebook_delete_post", map[string]any{
		"page_id": "12345",
		"post_id": "12345_1",
	})
	if isErr {
		t.Fatalf("facebook_delete_post failed: %s", body)
	}
	for _, want := range []string{"PERMANENTLY DELETE", "Acme Page", "7 comment(s)", "cannot be undone", "Post body"} {
		if !strings.Contains(preview, want) {
			t.Errorf("delete_post preview missing %q: %s", want, preview)
		}
	}
	if !strings.Contains(body, `"status":"permanently_deleted"`) {
		t.Errorf("unexpected delete_post response: %s", body)
	}

	// delete_comment shows Page name, author, lost content, and reply count warning.
	isErr, body, preview = confirmAndCall(t, h, "facebook_delete_comment", map[string]any{
		"page_id":    "12345",
		"comment_id": "c_1",
	})
	if isErr {
		t.Fatalf("facebook_delete_comment failed: %s", body)
	}
	for _, want := range []string{"PERMANENTLY DELETE", "Acme Page", "Bob Reader", "3 reply/replies", "Original comment text"} {
		if !strings.Contains(preview, want) {
			t.Errorf("delete_comment preview missing %q: %s", want, preview)
		}
	}

	// Invalid arguments refused in Preview across isolated groups.
	for _, tc := range []struct {
		tool string
		args map[string]any
	}{
		{"facebook_publish_post", map[string]any{"page_id": "12345", "message": "ok", "link": "http://insecure.example.com"}},
		{"facebook_publish_photo_post", map[string]any{"page_id": "12345", "url": "ftp://cdn.example.com/a.jpg"}},
		{"facebook_send_message", map[string]any{"page_id": "12345", "recipient_id": "u_77", "message_text": "hi", "messaging_type": "BOGUS"}},
		{"facebook_send_message", map[string]any{"page_id": "12345", "recipient_id": "u_77", "message_text": "hi", "messaging_type": "MESSAGE_TAG"}},
	} {
		if errFlag, out := callTool(t, h, tc.tool, tc.args); !errFlag {
			t.Errorf("%s(%v) should fail in preview, got: %s", tc.tool, tc.args, out)
		}
	}

	// AssertRejectsChangedPreview in publish, messenger, and delete groups.
	srv.resetSlugs()
	mcptest.AssertRejectsChangedPreview(context.Background(), t, newFullServer(t, srv), mcptest.ChangedPreviewConfig{
		Tool: "facebook_publish_post",
		Arguments: map[string]any{
			"page_id": "12345",
			"message": "Check page rename",
		},
		Mutate: func() {
			srv.mu.Lock()
			srv.pageNameOverride = "Renamed Page"
			srv.mu.Unlock()
		},
		VerifyNotExecuted: func() {
			for _, sl := range srv.slugs() {
				if sl == "FACEBOOK_CREATE_POST" {
					t.Error("FACEBOOK_CREATE_POST must not execute after preview_changed")
				}
			}
		},
	})
	srv.mu.Lock()
	srv.pageNameOverride = ""
	srv.mu.Unlock()

	srv.resetSlugs()
	mcptest.AssertRejectsChangedPreview(context.Background(), t, newFullServer(t, srv), mcptest.ChangedPreviewConfig{
		Tool: "facebook_send_message",
		Arguments: map[string]any{
			"page_id":      "12345",
			"recipient_id": "u_77",
			"message_text": "Check messenger rename",
		},
		Mutate: func() {
			srv.mu.Lock()
			srv.pageNameOverride = "Other Page"
			srv.mu.Unlock()
		},
		VerifyNotExecuted: func() {
			for _, sl := range srv.slugs() {
				if sl == "FACEBOOK_SEND_MESSAGE" {
					t.Error("FACEBOOK_SEND_MESSAGE must not execute after preview_changed")
				}
			}
		},
	})
	srv.mu.Lock()
	srv.pageNameOverride = ""
	srv.mu.Unlock()

	srv.resetSlugs()
	mcptest.AssertRejectsChangedPreview(context.Background(), t, newFullServer(t, srv), mcptest.ChangedPreviewConfig{
		Tool: "facebook_delete_comment",
		Arguments: map[string]any{
			"page_id":    "12345",
			"comment_id": "c_1",
		},
		Mutate: func() {
			srv.mu.Lock()
			srv.commentMessageOverride = "Comment edited concurrently"
			srv.mu.Unlock()
		},
		VerifyNotExecuted: func() {
			for _, sl := range srv.slugs() {
				if sl == "FACEBOOK_DELETE_COMMENT" {
					t.Error("FACEBOOK_DELETE_COMMENT must not execute after preview_changed")
				}
			}
		},
	})
	srv.mu.Lock()
	srv.commentMessageOverride = ""
	srv.mu.Unlock()

	// AssertElicitationShowsFullPreview in publish, messenger, and delete groups.
	mcptest.AssertElicitationShowsFullPreview(context.Background(), t, newFullServer(t, srv), mcptest.FullElicitationConfig{
		Tool: "facebook_publish_post",
		Arguments: map[string]any{
			"page_id": "12345",
			"message": "Elicitation publish body",
		},
		ExpectedSubstrings: []string{"Acme Page", "PUBLICLY visible", "Elicitation publish body"},
	})

	mcptest.AssertElicitationShowsFullPreview(context.Background(), t, newFullServer(t, srv), mcptest.FullElicitationConfig{
		Tool: "facebook_send_message",
		Arguments: map[string]any{
			"page_id":      "12345",
			"recipient_id": "u_77",
			"message_text": "Elicitation messenger body",
		},
		ExpectedSubstrings: []string{"Acme Page", "Carol Customer", "external person", "Elicitation messenger body"},
	})

	mcptest.AssertElicitationShowsFullPreview(context.Background(), t, newFullServer(t, srv), mcptest.FullElicitationConfig{
		Tool: "facebook_delete_post",
		Arguments: map[string]any{
			"page_id": "12345",
			"post_id": "12345_1",
		},
		ExpectedSubstrings: []string{"PERMANENTLY DELETE", "Acme Page", "7 comment(s)", "Post body"},
	})

	// successful:false on HTTP 200 must return an error, never success.
	srv.setFailNext("FACEBOOK_CREATE_POST", http.StatusOK, `{"log_id":"l1","successful":false,"error":"Page permission denied"}`)
	isErr, body, _ = confirmAndCall(t, h, "facebook_publish_post", map[string]any{
		"page_id": "12345",
		"message": "Should fail on successful:false",
	})
	if !isErr || !strings.Contains(body, "upstream_rejected") {
		t.Errorf("expected upstream_rejected on successful:false, got isErr=%v body=%s", isErr, body)
	}

	// HTTP 500 on publish_post must return non-retryable uncertain_outcome and NEVER retry.
	srv.resetSlugs()
	srv.setFailNext("FACEBOOK_CREATE_POST", http.StatusInternalServerError, `{"error":{"message":"gateway timeout"}}`)
	isErr, body, _ = confirmAndCall(t, h, "facebook_publish_post", map[string]any{
		"page_id": "12345",
		"message": "Check uncertain_outcome no retry",
	})
	if !isErr || !strings.Contains(body, "uncertain_outcome") || strings.Contains(body, `"retryable":true`) {
		t.Errorf("expected non-retryable uncertain_outcome on HTTP 500, got isErr=%v body=%s", isErr, body)
	}
	pubCalls := 0
	for _, sl := range srv.slugs() {
		if sl == "FACEBOOK_CREATE_POST" {
			pubCalls++
		}
	}
	if pubCalls != 1 {
		t.Errorf("FACEBOOK_CREATE_POST must execute once without retry, got %d calls", pubCalls)
	}

	// Missing returned ID on send_message -> uncertain_outcome (never success).
	srv.setCustomResponse("FACEBOOK_SEND_MESSAGE", `{"recipient_id":"u_77"}`)
	isErr, body, _ = confirmAndCall(t, h, "facebook_send_message", map[string]any{
		"page_id":      "12345",
		"recipient_id": "u_77",
		"message_text": "No message_id returned",
	})
	srv.setCustomResponse("FACEBOOK_SEND_MESSAGE", "")
	if !isErr || !strings.Contains(body, "uncertain_outcome") {
		t.Errorf("expected uncertain_outcome when message_id is missing, got isErr=%v body=%s", isErr, body)
	}

	// Mismatched returned ID on delete_post -> uncertain_outcome.
	srv.setCustomResponse("FACEBOOK_DELETE_POST", `{"id":"wrong_post_id"}`)
	isErr, body, _ = confirmAndCall(t, h, "facebook_delete_post", map[string]any{
		"page_id": "12345",
		"post_id": "12345_1",
	})
	srv.setCustomResponse("FACEBOOK_DELETE_POST", "")
	if !isErr || !strings.Contains(body, "uncertain_outcome") {
		t.Errorf("expected uncertain_outcome when delete_post returns wrong ID, got isErr=%v body=%s", isErr, body)
	}
}
