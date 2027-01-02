package instagrammcp

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/accounts"
	instagram "github.com/promovaweb/go-sdk/connectors/composio/instagram"
)

// TestAccountsOptionsAndSecurityHelpers documents TestAccountsOptionsAndSecurityHelpers in the Instagram MCP module.
func TestAccountsOptionsAndSecurityHelpers(t *testing.T) {
	ctx := context.Background()

	// validateComposioBaseURL branches.
	if err := validateComposioBaseURL("", false); err != nil {
		t.Fatalf("empty baseURL: %v", err)
	}
	if err := validateComposioBaseURL("https://backend.composio.dev", false); err != nil {
		t.Fatalf("official host: %v", err)
	}
	if err := validateComposioBaseURL("not-a-url", false); err == nil {
		t.Fatal("invalid url expected error")
	}
	if err := validateComposioBaseURL("https://evil.example.com", false); err == nil {
		t.Fatal("custom host without opt expected error")
	}
	if err := validateComposioBaseURL("http://evil.example.com", true); err == nil {
		t.Fatal("plain http non-loopback expected error")
	}
	if err := validateComposioBaseURL("http://127.0.0.1:9999", true); err != nil {
		t.Fatalf("loopback http with custom: %v", err)
	}
	if err := validateComposioBaseURL("https://custom.example.com", true); err != nil {
		t.Fatalf("https custom: %v", err)
	}

	// normalizeMediaHost branches.
	if h, err := normalizeMediaHost("https://CDN.Example.com/path"); err != nil || h != "cdn.example.com" {
		t.Fatalf("normalizeMediaHost url: %q %v", h, err)
	}
	for _, bad := range []string{"", "://bad", "bad host", "bad/path"} {
		if _, err := normalizeMediaHost(bad); err == nil {
			t.Errorf("normalizeMediaHost(%q) expected error", bad)
		}
	}

	// AccountRegistry + buildBoundClient error paths.
	reg := NewAccountRegistry(WithCustomHosts(), WithAllowedMediaHosts("cdn.example.com"))
	if err := reg.Register("local", Account{Alias: "a1"}); err == nil {
		t.Fatal("missing APIKey expected error")
	}
	if err := reg.Register("local", Account{Alias: "a1", APIKey: composio.NewSecret("k")}); err == nil {
		t.Fatal("missing UserID expected error")
	}
	if err := reg.Register("local", Account{Alias: "a1", APIKey: composio.NewSecret("k"), UserID: "u1"}); err == nil {
		t.Fatal("missing ConnectedAccountID expected error")
	}
	if err := reg.Register("local", Account{Alias: "a1", APIKey: composio.NewSecret("k"), UserID: "u1", ConnectedAccountID: "ca1", BaseURL: "http://evil.example.com"}); err == nil {
		t.Fatal("bad BaseURL expected error")
	}
	if err := reg.Register("local", Account{
		Alias:              "a1",
		APIKey:             composio.NewSecret("k"),
		UserID:             "u1",
		ConnectedAccountID: "ca1",
		ToolkitVersion:     "20261225_00",
	}); err != nil {
		t.Fatalf("valid Register: %v", err)
	}
	if list := reg.List("local"); len(list) != 1 {
		t.Fatalf("List: %#v", list)
	}
	if ids, err := reg.ListAccounts(ctx, "local"); err != nil || len(ids) != 1 {
		t.Fatalf("ListAccounts: %v %v", ids, err)
	}
	if err := reg.addAllowedMediaHosts([]string{""}); err == nil {
		t.Fatal("addAllowedMediaHosts empty expected error")
	}
	validEntry := accounts.Entry[accountConfig]{
		Alias: "a1",
		Config: accountConfig{
			APIKey:             composio.NewSecret("k"),
			UserID:             "u1",
			ConnectedAccountID: "ca1",
		},
	}
	if _, err := buildBoundClientWith(validEntry, func(...composio.Option) (*composio.Client, error) {
		return nil, errors.New("boom")
	}, instagram.NewClient); err == nil {
		t.Fatal("buildBoundClientWith composio error expected")
	}
	if _, err := buildBoundClientWith(validEntry, composio.NewClient, func(*composio.Client, ...instagram.Option) (*instagram.Client, error) {
		return nil, errors.New("boom")
	}); err == nil {
		t.Fatal("buildBoundClientWith instagram error expected")
	}

	// NewServer errors.
	if _, err := NewServer(nil, nil); err == nil {
		t.Fatal("NewServer nil reg expected error")
	}
	if _, err := NewServer(reg, nil, WithAllowedMediaHosts("bad host")); err == nil {
		t.Fatal("NewServer bad media host expected error")
	}

	// formatAccountDisplay with empty vs non-empty label & formatProfileLabel.
	acc, _ := reg.Resolve("local", "a1")
	if strings.Contains(formatAccountDisplay(acc), "(") {
		t.Fatalf("empty label should not have parens: %q", formatAccountDisplay(acc))
	}
	if got := formatProfileLabel(igProfileInfo{ID: "123"}); got != "IG 123" {
		t.Fatalf("formatProfileLabel no username: %q", got)
	}

	// list_accounts handler.
	listTool := findIGTool(t, defaultTools(reg), "list_accounts")
	if _, err := listTool.Handler(ctx, makeRawCall(t, map[string]any{})); err != nil {
		t.Fatalf("list_accounts: %v", err)
	}

	// mapReadError / mapWriteError / mapError all branches.
	if mapError(nil, false) != nil {
		t.Fatal("mapError nil")
	}
	te := sdkmcp.NewToolError("custom", "m", "h")
	if !errors.Is(mapReadError(te), te) {
		t.Fatal("mapError passthrough ToolError")
	}
	for _, errCase := range []error{
		instagram.ErrPublishResultUncertain,
		composio.ErrWriteResponseUnreadable,
		instagram.ErrMediaNotReady,
		&instagram.ProviderError{Status: 401},
		&instagram.ProviderError{Status: 403},
		&instagram.ProviderError{Status: 404},
		&instagram.ProviderError{Status: 429},
		&instagram.ProviderError{Status: 502},
		&instagram.ProviderError{Status: 400},
		&composio.APIError{StatusCode: 401},
		&composio.APIError{StatusCode: 403},
		&composio.APIError{StatusCode: 404},
		&composio.APIError{StatusCode: 429},
		&composio.APIError{StatusCode: 503},
		&composio.APIError{StatusCode: 400},
		&composio.ToolExecutionError{Message: "fail"},
		errors.New("network"),
	} {
		if mapReadError(errCase) == nil || mapWriteError(errCase) == nil {
			t.Errorf("mapError(%v) returned nil", errCase)
		}
	}

	// mustSchema panic branch.
	func() {
		defer func() {
			if recover() == nil {
				t.Error("mustSchema expected panic on chan")
			}
		}()
		mustSchema(make(chan int))
	}()

	// jsonStringField, jsonIntField, nextCursorAndComplete, normalizePageLimit, validateNumericID.
	m := map[string]json.RawMessage{
		"s": json.RawMessage(`"ok"`),
		"n": json.RawMessage(`42`),
		"b": json.RawMessage(`"notint"`),
	}
	if jsonStringField(m, "missing") != "" || jsonStringField(m, "n") != "42" {
		t.Fatal("jsonStringField")
	}
	if jsonIntField(m, "missing") != 0 || jsonIntField(m, "b") != 0 || jsonIntField(m, "n") != 42 {
		t.Fatal("jsonIntField")
	}
	if _, ok := nextCursorAndComplete(graphPageEnvelope{}); !ok {
		t.Fatal("empty paging should be complete")
	}
	var envMore graphPageEnvelope
	_ = json.Unmarshal([]byte(`{"paging":{"cursors":{"after":"c2"},"next":"https://graph.facebook.com/next"}}`), &envMore)
	if cur, ok := nextCursorAndComplete(envMore); ok || cur != "c2" {
		t.Fatalf("nextCursorAndComplete more: %q %v", cur, ok)
	}
	var envDone graphPageEnvelope
	_ = json.Unmarshal([]byte(`{"paging":{"cursors":{"after":"c2"}}}`), &envDone)
	if cur, ok := nextCursorAndComplete(envDone); !ok || cur != "" {
		t.Fatalf("nextCursorAndComplete done: %q %v", cur, ok)
	}
	if _, err := normalizePageLimit(-1); err == nil {
		t.Fatal("normalizePageLimit -1")
	}
	if n, err := normalizePageLimit(10); err != nil || n != 10 {
		t.Fatalf("normalizePageLimit 10: %d %v", n, err)
	}
	if _, err := validateNumericID("", "id"); err == nil {
		t.Fatal("validateNumericID empty")
	}
	if _, err := validateNumericID("abc", "id"); err == nil {
		t.Fatal("validateNumericID non-digit")
	}
}

// TestOwnershipAndAllToolErrorBranches documents TestOwnershipAndAllToolErrorBranches in the Instagram MCP module.
func TestOwnershipAndAllToolErrorBranches(t *testing.T) {
	ctx := context.Background()

	// Ownership verification failure modes.
	var ownMode string
	var execMode string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/api/v3.1/connected_accounts") {
			switch ownMode {
			case "http_err":
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"message":"err"}`))
			case "wrong_user":
				_, _ = w.Write([]byte(`{"items":[{"id":"other","user_id":"usr_1","toolkit":{"slug":"instagram"}},{"id":"ca_ig_1","user_id":"wrong","toolkit":{"slug":"instagram"}}]}`))
			case "wrong_toolkit":
				_, _ = w.Write([]byte(`{"items":[{"id":"ca_ig_1","user_id":"usr_1","toolkit":{"slug":"gmail"}}]}`))
			case "empty":
				_, _ = w.Write([]byte(`{"items":[]}`))
			default:
				_, _ = w.Write([]byte(`{"items":[{"id":"ca_ig_1","user_id":"usr_1","toolkit":{"slug":"instagram"}}]}`))
			}
			return
		}
		slug := strings.TrimPrefix(r.URL.Path, "/api/v3.1/tools/execute/")
		switch execMode {
		case "fail":
			_, _ = w.Write([]byte(`{"successful":false,"error":"boom"}`))
		case "bad_json":
			_, _ = w.Write([]byte(`{"successful":true,"log_id":"l1","data":"not-an-object"}`))
		case "mismatch":
			switch slug {
			case instagram.SlugGetUserInfo:
				_, _ = w.Write([]byte(`{"successful":true,"log_id":"l1","data":{"id":"999999"}}`))
			case instagram.SlugGetMedia, instagram.SlugGetComment:
				_, _ = w.Write([]byte(`{"successful":true,"log_id":"l1","data":{"id":"999999"}}`))
			default:
				_, _ = w.Write([]byte(`{"successful":true,"log_id":"l1","data":{}}`))
			}
		case "reply_no_id":
			if slug == instagram.SlugGetComment {
				_, _ = w.Write([]byte(`{"successful":true,"log_id":"l1","data":{"id":"179001","username":"u","text":"hi"}}`))
				return
			}
			_, _ = w.Write([]byte(`{"successful":true,"log_id":"l1","data":{}}`))
		case "comment_ok_profile_fail":
			if slug == instagram.SlugGetComment {
				_, _ = w.Write([]byte(`{"successful":true,"log_id":"l1","data":{"id":"179001","username":"u","text":"hi"}}`))
				return
			}
			_, _ = w.Write([]byte(`{"successful":false,"error":"profile failed"}`))
		case "empty_profile":
			_, _ = w.Write([]byte(`{"successful":true,"log_id":"l1","data":{}}`))
		case "write_fail":
			switch slug {
			case instagram.SlugGetUserInfo:
				_, _ = w.Write([]byte(`{"successful":true,"log_id":"l1","data":{"id":"178414001","username":"promovaweb"}}`))
			case instagram.SlugGetComment:
				_, _ = w.Write([]byte(`{"successful":true,"log_id":"l1","data":{"id":"179001","username":"u","text":"hi","hidden":true}}`))
			default:
				_, _ = w.Write([]byte(`{"successful":false,"error":"write failed"}`))
			}
		case "profile_ok_rest_fail":
			if slug == instagram.SlugGetUserInfo {
				_, _ = w.Write([]byte(`{"successful":true,"log_id":"l1","data":{"id":"178414001","username":"promovaweb"}}`))
				return
			}
			_, _ = w.Write([]byte(`{"successful":false,"error":"rest failed"}`))
		case "profile_ok_rest_bad_json":
			if slug == instagram.SlugGetUserInfo {
				_, _ = w.Write([]byte(`{"successful":true,"log_id":"l1","data":{"id":"178414001","username":"promovaweb"}}`))
				return
			}
			_, _ = w.Write([]byte(`{"successful":true,"log_id":"l1","data":"not-json"}`))
		default:
			_, _ = w.Write([]byte(`{"successful":true,"log_id":"l1","data":{"id":"178414001","username":"promovaweb"}}`))
		}
	}))
	defer ts.Close()

	reg := NewAccountRegistry(WithCustomHosts(), WithAllowedMediaHosts("cdn.example.com"))
	if err := reg.Register("local", Account{
		Alias:              "principal",
		APIKey:             composio.NewSecret("test-key"),
		UserID:             "usr_1",
		ConnectedAccountID: "ca_ig_1",
		BaseURL:            ts.URL,
		HTTPClient:         ts.Client(),
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}

	// Unregistered alias error in resolveVerifiedAccount.
	if _, err := resolveVerifiedAccount(ctx, reg, makeRawCall(t, map[string]any{"account": "missing"})); err == nil {
		t.Fatal("missing alias expected error")
	}

	for _, mode := range []string{"http_err", "wrong_user", "wrong_toolkit", "empty"} {
		ownMode = mode
		if _, err := resolveVerifiedAccount(ctx, reg, makeRawCall(t, map[string]any{})); err == nil {
			t.Errorf("ownership mode %q expected error", mode)
		}
	}
	ownMode = ""

	defTools := defaultTools(reg)
	optTools := optionalWriteTools(reg)
	pubTools := publishTools(reg)
	repTools := commentReplyTools(reg)
	delTools := permanentDeleteTools(reg)

	// Invalid args + upstream fail on default tools.
	execMode = "fail"
	for _, tc := range []struct {
		name string
		args map[string]any
	}{
		{"get_profile", map[string]any{"account": "missing"}},
		{"get_profile", map[string]any{"ig_user_id": "bad"}},
		{"get_profile", map[string]any{}},
		{"list_posts", map[string]any{"account": "missing"}},
		{"list_posts", map[string]any{"limit": 999}},
		{"list_posts", map[string]any{"ig_user_id": "bad"}},
		{"list_posts", map[string]any{}},
		{"list_posts", map[string]any{"ig_user_id": "178414001"}},
		{"get_post", map[string]any{"account": "missing", "media_id": "1"}},
		{"get_post", map[string]any{"media_id": "bad"}},
		{"get_post", map[string]any{"media_id": "1789001"}},
		{"get_post_insights", map[string]any{"account": "missing", "media_id": "1"}},
		{"get_post_insights", map[string]any{"media_id": "bad"}},
		{"get_post_insights", map[string]any{"media_id": "1789001"}},
		{"get_account_insights", map[string]any{"account": "missing"}},
		{"get_account_insights", map[string]any{"ig_user_id": "bad"}},
		{"get_account_insights", map[string]any{}},
		{"get_account_insights", map[string]any{"ig_user_id": "178414001", "period": "bad"}},
		{"get_account_insights", map[string]any{"ig_user_id": "178414001"}},
		{"list_comments", map[string]any{"account": "missing", "media_id": "1"}},
		{"list_comments", map[string]any{"media_id": "bad"}},
		{"list_comments", map[string]any{"media_id": "1789001", "limit": 999}},
		{"list_comments", map[string]any{"media_id": "1789001", "unanswered_only": true}},
		{"list_comments", map[string]any{"media_id": "1789001"}},
		{"list_comment_replies", map[string]any{"account": "missing", "comment_id": "1"}},
		{"list_comment_replies", map[string]any{"comment_id": "bad"}},
		{"list_comment_replies", map[string]any{"comment_id": "179001", "limit": 999}},
		{"list_comment_replies", map[string]any{"comment_id": "179001"}},
	} {
		if _, err := findIGTool(t, defTools, tc.name).Handler(ctx, makeRawCall(t, tc.args)); err == nil {
			t.Errorf("default %s(%v) expected error", tc.name, tc.args)
		}
	}

	// profile_ok_rest_fail & profile_ok_rest_bad_json for default tools.
	for _, mode := range []string{"profile_ok_rest_fail", "profile_ok_rest_bad_json"} {
		execMode = mode
		for _, tc := range []struct {
			name string
			args map[string]any
		}{
			{"get_profile", map[string]any{"include_publishing_limit": true}},
			{"list_posts", map[string]any{}},
			{"get_post_insights", map[string]any{"media_id": "1789001"}},
			{"get_account_insights", map[string]any{}},
			{"list_comments", map[string]any{"media_id": "1789001"}},
			{"list_comment_replies", map[string]any{"comment_id": "179001"}},
		} {
			if _, err := findIGTool(t, defTools, tc.name).Handler(ctx, makeRawCall(t, tc.args)); err == nil {
				t.Errorf("%s %s expected error", mode, tc.name)
			}
		}
	}

	// bad_json, mismatch, empty_profile on fetch helpers.
	acc, _ := reg.Resolve("local", "principal")
	for _, mode := range []string{"bad_json", "mismatch", "empty_profile"} {
		execMode = mode
		if _, err := fetchProfile(ctx, acc.Client.instagram, "178414001"); err == nil {
			t.Errorf("fetchProfile %s expected error", mode)
		}
		if _, err := fetchProfile(ctx, acc.Client.instagram, ""); mode == "empty_profile" && err == nil {
			t.Errorf("fetchProfile empty id expected error")
		}
		if _, err := fetchMediaStrict(ctx, acc.Client.instagram, "1789001"); err == nil {
			t.Errorf("fetchMediaStrict %s expected error", mode)
		}
		if _, err := fetchCommentStrict(ctx, acc.Client.instagram, "179001"); err == nil {
			t.Errorf("fetchCommentStrict %s expected error", mode)
		}
	}

	// Write & isolated tool preview + handler error branches.
	execMode = "write_fail"
	longStr := strings.Repeat("x", 2205)
	longAlt := strings.Repeat("a", 1005)
	validItems := []any{
		map[string]any{"image_url": "https://cdn.example.com/1.jpg"},
		map[string]any{"video_url": "https://cdn.example.com/2.mp4"},
	}

	allWrite := append(append(append(optTools, pubTools...), repTools...), delTools...)
	for _, tc := range []struct {
		name string
		args map[string]any
	}{
		{"set_comment_hidden", map[string]any{"account": "missing", "comment_id": "179001", "hide": false}},
		{"set_comment_hidden", map[string]any{"comment_id": "bad", "hide": false}},
		{"set_comment_hidden", map[string]any{"comment_id": "179001", "hide": false}},
		{"publish_photo", map[string]any{"account": "missing", "image_url": "https://cdn.example.com/a.jpg"}},
		{"publish_photo", map[string]any{"image_url": "https://evil.example.net/a.jpg"}},
		{"publish_photo", map[string]any{"image_url": "https://cdn.example.com/a.jpg", "caption": longStr}},
		{"publish_photo", map[string]any{"image_url": "https://cdn.example.com/a.jpg", "alt_text": longAlt}},
		{"publish_photo", map[string]any{"image_url": "https://cdn.example.com/a.jpg", "ig_user_id": "bad"}},
		{"publish_photo", map[string]any{"image_url": "https://cdn.example.com/a.jpg"}},
		{"publish_video", map[string]any{"account": "missing", "video_url": "https://cdn.example.com/v.mp4"}},
		{"publish_video", map[string]any{"video_url": "https://evil.example.net/v.mp4"}},
		{"publish_video", map[string]any{"video_url": "https://cdn.example.com/v.mp4", "cover_url": "https://evil.example.net/c.jpg"}},
		{"publish_video", map[string]any{"video_url": "https://cdn.example.com/v.mp4", "media_type": "INVALID"}},
		{"publish_video", map[string]any{"video_url": "https://cdn.example.com/v.mp4", "caption": longStr}},
		{"publish_video", map[string]any{"video_url": "https://cdn.example.com/v.mp4", "ig_user_id": "bad"}},
		{"publish_video", map[string]any{"video_url": "https://cdn.example.com/v.mp4", "media_type": "STORIES"}},
		{"publish_carousel", map[string]any{"account": "missing", "items": validItems}},
		{"publish_carousel", map[string]any{"items": "not-array"}},
		{"publish_carousel", map[string]any{"items": []any{map[string]any{"image_url": "https://cdn.example.com/1.jpg"}}}},
		{"publish_carousel", map[string]any{"items": []any{map[string]any{}, map[string]any{"image_url": "https://cdn.example.com/2.jpg"}}}},
		{"publish_carousel", map[string]any{"items": []any{map[string]any{"image_url": "https://cdn.example.com/1.jpg", "alt_text": longAlt}, map[string]any{"image_url": "https://cdn.example.com/2.jpg"}}}},
		{"publish_carousel", map[string]any{"items": []any{map[string]any{"image_url": "https://evil.example.net/1.jpg"}, map[string]any{"image_url": "https://cdn.example.com/2.jpg"}}}},
		{"publish_carousel", map[string]any{"items": []any{map[string]any{"video_url": "https://evil.example.net/1.mp4"}, map[string]any{"image_url": "https://cdn.example.com/2.jpg"}}}},
		{"publish_carousel", map[string]any{"items": validItems, "caption": longStr}},
		{"publish_carousel", map[string]any{"items": validItems, "ig_user_id": "bad"}},
		{"publish_carousel", map[string]any{"items": validItems}},
		{"reply_comment", map[string]any{"account": "missing", "comment_id": "179001", "message": "hi"}},
		{"reply_comment", map[string]any{"comment_id": "bad", "message": "hi"}},
		{"reply_comment", map[string]any{"comment_id": "179001", "message": "  "}},
		{"reply_comment", map[string]any{"comment_id": "179001", "message": longStr}},
		{"reply_comment", map[string]any{"comment_id": "179001", "message": "hi"}},
		{"delete_comment", map[string]any{"account": "missing", "comment_id": "179001"}},
		{"delete_comment", map[string]any{"comment_id": "bad"}},
		{"delete_comment", map[string]any{"comment_id": "179001"}},
	} {
		tl := findIGTool(t, allWrite, tc.name)
		_, _ = tl.Preview(ctx, makeRawCall(t, tc.args))
		if _, err := tl.Handler(ctx, makeRawCall(t, tc.args)); err == nil {
			t.Errorf("write %s(%v) handler expected error", tc.name, tc.args)
		}
	}

	// Comment fetch fail on reply_comment, set_comment_hidden, delete_comment preview+handler.
	execMode = "fail"
	for _, tc := range []struct {
		name string
		args map[string]any
	}{
		{"set_comment_hidden", map[string]any{"comment_id": "179001", "hide": true}},
		{"reply_comment", map[string]any{"comment_id": "179001", "message": "hi"}},
		{"delete_comment", map[string]any{"comment_id": "179001"}},
	} {
		tl := findIGTool(t, allWrite, tc.name)
		if _, err := tl.Preview(ctx, makeRawCall(t, tc.args)); err == nil {
			t.Errorf("fail preview %s expected error", tc.name)
		}
		if _, err := tl.Handler(ctx, makeRawCall(t, tc.args)); err == nil {
			t.Errorf("fail handler %s expected error", tc.name)
		}
	}
	// reply_comment preview when comment succeeds but profile fails.
	execMode = "comment_ok_profile_fail"
	if _, err := findIGTool(t, repTools, "reply_comment").Preview(ctx, makeRawCall(t, map[string]any{"comment_id": "179001", "message": "hi"})); err == nil {
		t.Fatal("reply_comment preview expected profile error")
	}

	// reply_comment without returned id -> uncertain_outcome.
	execMode = "reply_no_id"
	if _, err := findIGTool(t, repTools, "reply_comment").Handler(ctx, makeRawCall(t, map[string]any{"comment_id": "179001", "message": "hi"})); err == nil {
		t.Fatal("reply_comment missing id expected uncertain_outcome")
	}

	// parseCarouselItems json.Marshal failure (chan in Arguments).
	if _, err := parseCarouselItems(reg, makeRawCall(t, map[string]any{"items": make(chan int)})); err == nil {
		t.Fatal("parseCarouselItems chan expected error")
	}
}
