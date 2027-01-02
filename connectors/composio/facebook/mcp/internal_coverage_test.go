package facebookmcp

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/connectors/composio"
	facebook "github.com/promovaweb/go-sdk/connectors/composio/facebook"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/accounts"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
)

// TestInternalCoverageFacebookMCP covers all remaining validation, security,
// JSON helper, error mapping, and tool handler edge branches for 100% coverage.
func TestInternalCoverageFacebookMCP(t *testing.T) {
	t.Parallel()

	// accounts.go validation & constructor failure branches.
	for _, tc := range []struct {
		raw   string
		allow bool
	}{
		{"://bad", false},
		{"https://user:pass@backend.composio.dev", false},
		{"ftp://backend.composio.dev", false},
		{"http://backend.composio.dev", false},
		{"http://example.com", true},
	} {
		if err := validateComposioBaseURL(tc.raw, tc.allow); err == nil {
			t.Errorf("validateComposioBaseURL(%q, %v) expected error", tc.raw, tc.allow)
		}
	}
	if err := validateComposioBaseURL("", false); err != nil {
		t.Errorf("empty URL should succeed: %v", err)
	}
	if err := validateComposioBaseURL("http://127.0.0.1:8080", true); err != nil {
		t.Errorf("loopback http with allowCustom should succeed: %v", err)
	}
	if _, err := buildBoundClient(accounts.Entry[accountConfig]{}); err == nil {
		t.Error("expected missing APIKey error")
	}
	if _, err := buildBoundClient(accounts.Entry[accountConfig]{Config: accountConfig{APIKey: composio.NewSecret("k")}}); err == nil {
		t.Error("expected missing UserID error")
	}
	if _, err := buildBoundClient(accounts.Entry[accountConfig]{Config: accountConfig{APIKey: composio.NewSecret("k"), UserID: "u"}}); err == nil {
		t.Error("expected missing ConnectedAccountID error")
	}
	validEntry := accounts.Entry[accountConfig]{
		Config: accountConfig{
			APIKey:             composio.NewSecret("k"),
			UserID:             "u",
			ConnectedAccountID: "ca",
			HTTPClient:         &http.Client{},
			ToolkitVersion:     "20261228_00",
		},
	}
	if _, err := buildBoundClientWith(validEntry, func(...composio.Option) (*composio.Client, error) {
		return nil, errors.New("composio fail")
	}, facebook.NewClient); err == nil {
		t.Error("expected composio constructor error")
	}
	if _, err := buildBoundClientWith(validEntry, composio.NewClient, func(*composio.Client, ...facebook.Option) (*facebook.Client, error) {
		return nil, errors.New("fb fail")
	}); err == nil {
		t.Error("expected fb constructor error")
	}

	// security.go helpers & mapReadError all branches.
	if maskSecrets("") != "" || sanitizeErrorText("") != "" {
		t.Error("empty string should return empty")
	}
	if got := sanitizeErrorText(strings.Repeat("x", maxErrorTextLen+10)); !strings.HasSuffix(got, "...") {
		t.Error("expected truncated error text")
	}
	if _, err := validateIdentifier("page_id", "  "); err == nil {
		t.Error("expected error on blank identifier")
	}
	if _, err := validateIdentifier("page_id", "../bad"); err == nil {
		t.Error("expected error on traversal identifier")
	}
	if _, err := validateIdentifier("page_id", "bad\x01id"); err == nil {
		t.Error("expected error on control char identifier")
	}
	if lim, err := resolveBoundedLimit(sdkmcp.ToolCall{}, 10); err != nil || lim != 10 {
		t.Errorf("expected capped default limit 10, got %d err=%v", lim, err)
	}
	if _, err := resolveBoundedLimit(sdkmcp.ToolCall{Arguments: map[string]any{"limit": 99}}, 50); err == nil {
		t.Error("expected out-of-range limit error")
	}
	if _, err := resolveBoundedLimit(sdkmcp.ToolCall{Arguments: map[string]any{"limit": "bad"}}, 50); err == nil {
		t.Error("expected non-int limit error")
	}

	reg := NewAccountRegistry(WithCustomHosts())
	badCall := sdkmcp.ToolCall{Identity: auth.Identity{Subject: "local"}, Arguments: map[string]any{"account": 123}}
	if _, err := resolveAccount(reg, badCall); err == nil {
		t.Error("expected non-string account error")
	}
	if _, err := resolveAccountAndVerify(context.Background(), reg, badCall); err == nil {
		t.Error("expected resolveAccountAndVerify error")
	}

	// verifyConnectedAccountOwnership when ConnectedAccounts.List fails.
	errSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":{"message":"unauthorized"}}`))
	}))
	defer errSrv.Close()
	cCli, cErr := composio.NewClient(composio.WithAPIKey(composio.NewSecret("k")), composio.WithBaseURL(errSrv.URL))
	if cErr != nil {
		t.Fatalf("NewClient: %v", cErr)
	}
	if err := verifyConnectedAccountOwnership(context.Background(), boundClient{composio: cCli, userID: "u", connectedAccountID: "ca"}); err == nil {
		t.Error("expected error on 401 connected accounts")
	}

	if mapReadError(nil) != nil {
		t.Error("mapReadError(nil) must return nil")
	}
	existing := sdkmcp.NewToolError("custom", "m", "h")
	if !errors.Is(mapReadError(existing), existing) {
		t.Error("mapReadError must pass through *ToolError")
	}
	for _, errCase := range []error{
		&facebook.ProviderError{Status: http.StatusNotFound, Message: "nf"},
		&facebook.ProviderError{Status: http.StatusForbidden, Message: "fb"},
		&facebook.ProviderError{Status: http.StatusTooManyRequests, Message: "rl"},
		&facebook.ProviderError{Status: http.StatusBadGateway, Message: "bg"},
		&facebook.ProviderError{Status: http.StatusBadRequest, Code: "100", Message: "bad"},
		&composio.ToolExecutionError{Message: "exec failed"},
		&composio.APIError{StatusCode: http.StatusUnauthorized, Message: "unauth"},
		&composio.APIError{StatusCode: http.StatusForbidden, Message: "forb"},
		&composio.APIError{StatusCode: http.StatusNotFound, Message: "nf"},
		&composio.APIError{StatusCode: http.StatusTooManyRequests, Message: "rl"},
		&composio.APIError{StatusCode: http.StatusInternalServerError, Message: "ise"},
		&composio.APIError{StatusCode: http.StatusBadRequest, Code: "BAD", Message: "bad"},
		errors.New("network failure"),
	} {
		if mapReadError(errCase) == nil {
			t.Errorf("mapReadError(%T) returned nil", errCase)
		}
	}

	func() {
		defer func() {
			if recover() == nil {
				t.Error("expected panic from mustSchema")
			}
		}()
		mustSchema(map[string]any{"bad": make(chan int)})
	}()

	// JSON & paging helpers edge cases.
	if unwrapToolData(nil) != nil {
		t.Error("unwrapToolData(nil) must be nil")
	}
	if string(unwrapToolData(json.RawMessage(`"{\"a\":1}"`))) != `{"a":1}` {
		t.Error("unwrapToolData quoted object failed")
	}
	if decodeJSONObject(json.RawMessage(`null`)) != nil || decodeJSONObject(json.RawMessage(`[1]`)) != nil {
		t.Error("decodeJSONObject invalid inputs must return nil")
	}
	if responseObjects(json.RawMessage(`null`)) != nil {
		t.Error("responseObjects(null) must be nil")
	}
	if len(responseObjects(json.RawMessage(`{"data":{"id":"1"}}`))) != 2 {
		t.Error("expected 2 responseObjects")
	}
	if firstJSONInt64Ptr([]map[string]json.RawMessage{{"n": json.RawMessage(`null`)}, {"n": json.RawMessage(`"42"`)}}, "n") == nil {
		t.Error("expected string int64 parse")
	}
	if _, ok := firstJSONArray([]map[string]json.RawMessage{{"a": json.RawMessage(`{}`)}}, "a"); ok {
		t.Error("expected false for non-array")
	}
	_ = extractTotalCount([]map[string]json.RawMessage{{"summary": json.RawMessage(`{"total_count":7}`)}})
	if _, hasNext := extractPagingInfo([]map[string]json.RawMessage{{"paging": json.RawMessage(`null`)}, {"next_cursor": json.RawMessage(`"c1"`)}}); !hasNext {
		t.Error("expected hasNext=true from next_cursor")
	}
	hm := true
	tot := int64(5)
	if computeListComplete("after_1", false, nil, nil, 1, 20) ||
		computeListComplete("", false, &hm, nil, 1, 20) ||
		computeListComplete("", false, nil, &tot, 2, 20) ||
		computeListComplete("", false, nil, nil, 2, 2) {
		t.Error("computeListComplete must be false on cursor/hasMore/partial/full-page-without-total")
	}
	if a, _ := formatAuthorObject(json.RawMessage(`null`)); a != nil {
		t.Error("formatAuthorObject(null) must be nil")
	}
	if a, _ := formatAuthorObject(json.RawMessage(`{}`)); a != nil {
		t.Error("formatAuthorObject({}) must be nil")
	}
	if u, _ := untrustedField("src", ""); u != nil {
		t.Error("untrustedField empty must be nil")
	}

	// Handler argument/upstream/unrecognized error branches across all 12 tools.
	var respBody string
	var statusCode int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/api/v3.1/connected_accounts") {
			_, _ = w.Write([]byte(`{"items":[{"id":"ca1","user_id":"u1","status":"ACTIVE","toolkit":{"slug":"facebook"}}]}`))
			return
		}
		if statusCode != 0 {
			w.WriteHeader(statusCode)
			_, _ = w.Write([]byte(`{"error":{"message":"fail"}}`))
			return
		}
		_, _ = w.Write([]byte(`{"log_id":"l","successful":true,"data":` + respBody + `}`))
	}))
	defer srv.Close()

	if err := reg.Register("local", Account{
		Alias:              "pagina",
		APIKey:             composio.NewSecret("k"),
		UserID:             "u1",
		ConnectedAccountID: "ca1",
		BaseURL:            srv.URL,
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}
	toolsByName := make(map[string]sdkmcp.Tool)
	for _, tl := range defaultTools(reg) {
		toolsByName[tl.Name] = tl
	}
	call := func(name string, args map[string]any) error {
		_, hErr := toolsByName[name].Handler(context.Background(), sdkmcp.ToolCall{
			Identity:  auth.Identity{Subject: "local"},
			Arguments: args,
		})
		return hErr
	}

	badArgCases := []struct {
		tool string
		args map[string]any
	}{
		{"get_current_user", map[string]any{"account": 1}},
		{"get_current_user", map[string]any{"fields": 1}},
		{"list_pages", map[string]any{"account": 1}},
		{"list_pages", map[string]any{"limit": "bad"}},
		{"list_pages", map[string]any{"after": 1}},
		{"get_page_details", map[string]any{"account": 1}},
		{"get_page_details", map[string]any{"page_id": 1}},
		{"get_page_details", map[string]any{"page_id": "../bad"}},
		{"get_page_details", map[string]any{"page_id": "123", "fields": 1}},
		{"list_page_posts", map[string]any{"account": 1}},
		{"list_page_posts", map[string]any{"page_id": 1}},
		{"list_page_posts", map[string]any{"page_id": "../bad"}},
		{"list_page_posts", map[string]any{"page_id": "123", "since": 1}},
		{"list_page_posts", map[string]any{"page_id": "123", "until": 1}},
		{"list_page_posts", map[string]any{"page_id": "123", "fields": 1}},
		{"list_page_posts", map[string]any{"page_id": "123", "limit": "bad"}},
		{"get_post", map[string]any{"account": 1}},
		{"get_post", map[string]any{"post_id": 1}},
		{"get_post", map[string]any{"post_id": "../bad"}},
		{"get_post", map[string]any{"post_id": "p1", "page_id": 1}},
		{"get_post", map[string]any{"post_id": "p1", "page_id": "../bad"}},
		{"get_post", map[string]any{"post_id": "p1", "fields": 1}},
		{"list_scheduled_posts", map[string]any{"account": 1}},
		{"list_scheduled_posts", map[string]any{"page_id": 1}},
		{"list_scheduled_posts", map[string]any{"page_id": "../bad"}},
		{"list_scheduled_posts", map[string]any{"page_id": "123", "fields": 1}},
		{"list_scheduled_posts", map[string]any{"page_id": "123", "limit": "bad"}},
		{"list_comments", map[string]any{"account": 1}},
		{"list_comments", map[string]any{"object_id": 1}},
		{"list_comments", map[string]any{"object_id": "../bad"}},
		{"list_comments", map[string]any{"object_id": "p1", "page_id": 1}},
		{"list_comments", map[string]any{"object_id": "p1", "page_id": "../bad"}},
		{"list_comments", map[string]any{"object_id": "p1", "order": 1}},
		{"list_comments", map[string]any{"object_id": "p1", "filter": 1}},
		{"list_comments", map[string]any{"object_id": "p1", "fields": 1}},
		{"list_comments", map[string]any{"object_id": "p1", "limit": "bad"}},
		{"list_comments", map[string]any{"object_id": "p1", "after": 1}},
		{"get_page_insights", map[string]any{"account": 1}},
		{"get_page_insights", map[string]any{"page_id": 1}},
		{"get_page_insights", map[string]any{"page_id": "../bad"}},
		{"get_page_insights", map[string]any{"page_id": "123", "metrics": 1}},
		{"get_page_insights", map[string]any{"page_id": "123", "period": 1}},
		{"get_page_insights", map[string]any{"page_id": "123", "since": 1}},
		{"get_page_insights", map[string]any{"page_id": "123", "until": 1}},
		{"get_post_insights", map[string]any{"account": 1}},
		{"get_post_insights", map[string]any{"post_id": 1}},
		{"get_post_insights", map[string]any{"post_id": "../bad"}},
		{"get_post_insights", map[string]any{"post_id": "p1", "page_id": 1}},
		{"get_post_insights", map[string]any{"post_id": "p1", "page_id": "../bad"}},
		{"get_post_insights", map[string]any{"post_id": "p1", "metrics": 1}},
		{"get_post_insights", map[string]any{"post_id": "p1", "period": 1}},
		{"list_conversations", map[string]any{"account": 1}},
		{"list_conversations", map[string]any{"page_id": 1}},
		{"list_conversations", map[string]any{"page_id": "../bad"}},
		{"list_conversations", map[string]any{"page_id": "123", "fields": 1}},
		{"list_conversations", map[string]any{"page_id": "123", "limit": "bad"}},
		{"list_conversations", map[string]any{"page_id": "123", "after": 1}},
		{"get_conversation_messages", map[string]any{"account": 1}},
		{"get_conversation_messages", map[string]any{"page_id": 1}},
		{"get_conversation_messages", map[string]any{"page_id": "../bad"}},
		{"get_conversation_messages", map[string]any{"page_id": "123", "conversation_id": 1}},
		{"get_conversation_messages", map[string]any{"page_id": "123", "conversation_id": "../bad"}},
		{"get_conversation_messages", map[string]any{"page_id": "123", "conversation_id": "t_1", "fields": 1}},
		{"get_conversation_messages", map[string]any{"page_id": "123", "conversation_id": "t_1", "limit": "bad"}},
		{"get_conversation_messages", map[string]any{"page_id": "123", "conversation_id": "t_1", "after": 1}},
	}
	for _, tc := range badArgCases {
		if err := call(tc.tool, tc.args); err == nil {
			t.Errorf("%s(%v) expected error", tc.tool, tc.args)
		}
	}

	remoteCalls := []struct {
		tool string
		args map[string]any
	}{
		{"get_current_user", map[string]any{}},
		{"list_pages", map[string]any{}},
		{"get_page_details", map[string]any{"page_id": "123"}},
		{"list_page_posts", map[string]any{"page_id": "123"}},
		{"get_post", map[string]any{"post_id": "p1"}},
		{"list_scheduled_posts", map[string]any{"page_id": "123"}},
		{"list_comments", map[string]any{"object_id": "p1"}},
		{"get_page_insights", map[string]any{"page_id": "123"}},
		{"get_post_insights", map[string]any{"post_id": "p1"}},
		{"list_conversations", map[string]any{"page_id": "123"}},
		{"get_conversation_messages", map[string]any{"page_id": "123", "conversation_id": "t_1"}},
	}

	statusCode = http.StatusInternalServerError
	for _, tc := range remoteCalls {
		if err := call(tc.tool, tc.args); err == nil {
			t.Errorf("%s expected upstream 500 error", tc.tool)
		}
	}

	statusCode = 0
	respBody = `null`
	for _, tc := range remoteCalls {
		if err := call(tc.tool, tc.args); err == nil {
			t.Errorf("%s expected unrecognized payload error", tc.tool)
		}
	}

	// Empty user ID, nested post object, null items in arrays, and total fields.
	respBody = `{"name":"NoID"}`
	if err := call("get_current_user", map[string]any{}); err == nil {
		t.Error("get_current_user without id should fail")
	}
	respBody = `{"id":"p1","data":{"message":"nested"}}`
	if err := call("get_post", map[string]any{"post_id": "p1"}); err != nil {
		t.Errorf("get_post top-level id fallback failed: %v", err)
	}
	respBody = `{"data":[null],"total_count":1}`
	for _, tc := range []struct {
		tool string
		args map[string]any
	}{
		{"list_page_posts", map[string]any{"page_id": "123"}},
		{"list_scheduled_posts", map[string]any{"page_id": "123"}},
		{"list_comments", map[string]any{"object_id": "p1"}},
		{"get_page_insights", map[string]any{"page_id": "123"}},
		{"get_post_insights", map[string]any{"post_id": "p1"}},
		{"list_conversations", map[string]any{"page_id": "123"}},
		{"get_conversation_messages", map[string]any{"page_id": "123", "conversation_id": "t_1"}},
	} {
		if err := call(tc.tool, tc.args); err != nil {
			t.Errorf("%s null item skip failed: %v", tc.tool, err)
		}
	}
	respBody = `{"data":[{"id":"123","name":"P"}],"total_count":2}`
	if err := call("list_pages", map[string]any{}); err != nil {
		t.Errorf("list_pages with total_count failed: %v", err)
	}

	// Module default clock invocation (without WithClock).
	defaultMod := Module(reg)
	if defaultMod.Name != "facebook" {
		t.Errorf("unexpected module name: %s", defaultMod.Name)
	}
	for _, tl := range defaultMod.Tools {
		if tl.Name == "reschedule_post" {
			_, _ = tl.Preview(context.Background(), sdkmcp.ToolCall{
				Identity:  auth.Identity{Subject: "local"},
				Arguments: map[string]any{"page_id": "123", "post_id": "p1", "scheduled_publish_time": "2020-01-01T00:00:00Z"},
			})
		}
	}

	// mapWriteError, formatAccountDisplay, validateScheduleTime, validatePublicHTTPSURL branches.
	if mapWriteError(nil, "facebook_get_post") != nil {
		t.Error("mapWriteError(nil) must return nil")
	}
	if !errors.Is(mapWriteError(existing, "facebook_get_post"), existing) {
		t.Error("mapWriteError must pass through *ToolError")
	}
	for _, wErr := range []error{
		facebook.ErrPublishResultUncertain,
		facebook.ErrCommentResultUncertain,
		facebook.ErrMessageResultUncertain,
		composio.ErrWriteResponseUnreadable,
		&facebook.ProviderError{Status: http.StatusInternalServerError, Message: "ise"},
		&facebook.ProviderError{Status: http.StatusBadRequest, Code: "100", Message: "bad"},
		&composio.ToolExecutionError{Message: "exec fail"},
		&composio.APIError{StatusCode: http.StatusBadRequest, Code: "BAD", Message: "bad"},
		errors.New("dial tcp timeout"),
	} {
		if mapWriteError(wErr, "facebook_get_post") == nil {
			t.Errorf("mapWriteError(%T) returned nil", wErr)
		}
	}
	if got := formatAccountDisplay(resolvedAccount{Alias: "a"}); got != `"a"` {
		t.Errorf("formatAccountDisplay without label = %q", got)
	}
	if _, _, err := validateScheduleTime("", time.Now().UTC()); err == nil {
		t.Error("expected empty schedule time error")
	}
	if _, err := validatePublicHTTPSURL("url", ""); err == nil {
		t.Error("expected empty URL error")
	}

	// Preview & Handler edge branches for all 10 write/publish/messenger/delete tools.
	nowFn := func() time.Time { return time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC) }
	cfg := &moduleConfig{now: nowFn}
	mutTools := make(map[string]sdkmcp.Tool)
	for _, tl := range append(append(append(writeTools(reg, cfg), publishTools(reg, cfg)...), messengerTools(reg)...), deleteTools(reg)...) {
		mutTools[tl.Name] = tl
	}
	callPreview := func(name string, args map[string]any) error {
		_, pErr := mutTools[name].Preview(context.Background(), sdkmcp.ToolCall{
			Identity:  auth.Identity{Subject: "local"},
			Arguments: args,
		})
		return pErr
	}
	callHandler := func(name string, args map[string]any) error {
		_, hErr := mutTools[name].Handler(context.Background(), sdkmcp.ToolCall{
			Identity:  auth.Identity{Subject: "local"},
			Arguments: args,
		})
		return hErr
	}

	mutBadArgs := []struct {
		tool string
		args map[string]any
	}{
		{"update_post", map[string]any{"account": 1}},
		{"update_post", map[string]any{"page_id": 1}},
		{"update_post", map[string]any{"page_id": "../bad"}},
		{"update_post", map[string]any{"page_id": "123", "post_id": 1}},
		{"update_post", map[string]any{"page_id": "123", "post_id": "../bad"}},
		{"update_post", map[string]any{"page_id": "123", "post_id": "p1", "message": 1}},
		{"update_post", map[string]any{"page_id": "123", "post_id": "p1", "message": ""}},
		{"reschedule_post", map[string]any{"account": 1}},
		{"reschedule_post", map[string]any{"page_id": 1}},
		{"reschedule_post", map[string]any{"page_id": "../bad"}},
		{"reschedule_post", map[string]any{"page_id": "123", "post_id": 1}},
		{"reschedule_post", map[string]any{"page_id": "123", "post_id": "../bad"}},
		{"reschedule_post", map[string]any{"page_id": "123", "post_id": "p1", "scheduled_publish_time": 1}},
		{"create_comment", map[string]any{"account": 1}},
		{"create_comment", map[string]any{"page_id": 1}},
		{"create_comment", map[string]any{"page_id": "../bad"}},
		{"create_comment", map[string]any{"page_id": "123", "object_id": 1}},
		{"create_comment", map[string]any{"page_id": "123", "object_id": "../bad"}},
		{"create_comment", map[string]any{"page_id": "123", "object_id": "p1", "message": 1}},
		{"create_comment", map[string]any{"page_id": "123", "object_id": "p1", "message": ""}},
		{"update_comment", map[string]any{"account": 1}},
		{"update_comment", map[string]any{"page_id": 1}},
		{"update_comment", map[string]any{"page_id": "../bad"}},
		{"update_comment", map[string]any{"page_id": "123", "comment_id": 1}},
		{"update_comment", map[string]any{"page_id": "123", "comment_id": "../bad"}},
		{"update_comment", map[string]any{"page_id": "123", "comment_id": "c1", "message": 1}},
		{"update_comment", map[string]any{"page_id": "123", "comment_id": "c1", "message": ""}},
		{"update_comment", map[string]any{"page_id": "123", "comment_id": "c1", "message": "ok", "is_hidden": "bad"}},
		{"publish_post", map[string]any{"account": 1}},
		{"publish_post", map[string]any{"page_id": 1}},
		{"publish_post", map[string]any{"page_id": "../bad"}},
		{"publish_post", map[string]any{"page_id": "123", "message": 1}},
		{"publish_post", map[string]any{"page_id": "123", "message": ""}},
		{"publish_post", map[string]any{"page_id": "123", "message": "ok", "link": 1}},
		{"publish_photo_post", map[string]any{"account": 1}},
		{"publish_photo_post", map[string]any{"page_id": 1}},
		{"publish_photo_post", map[string]any{"page_id": "../bad"}},
		{"publish_photo_post", map[string]any{"page_id": "123", "url": 1}},
		{"publish_photo_post", map[string]any{"page_id": "123", "url": "https://cdn.example.com/a.jpg", "caption": 1}},
		{"publish_scheduled_post", map[string]any{"account": 1}},
		{"publish_scheduled_post", map[string]any{"page_id": "../bad"}},
		{"publish_scheduled_post", map[string]any{"page_id": "123", "message": "ok", "scheduled_publish_time": 1}},
		{"publish_scheduled_post", map[string]any{"page_id": "123", "message": "ok", "scheduled_publish_time": "bad"}},
		{"send_message", map[string]any{"account": 1}},
		{"send_message", map[string]any{"page_id": 1}},
		{"send_message", map[string]any{"page_id": "../bad"}},
		{"send_message", map[string]any{"page_id": "123", "recipient_id": 1}},
		{"send_message", map[string]any{"page_id": "123", "recipient_id": "../bad"}},
		{"send_message", map[string]any{"page_id": "123", "recipient_id": "u1", "message_text": 1}},
		{"send_message", map[string]any{"page_id": "123", "recipient_id": "u1", "message_text": ""}},
		{"send_message", map[string]any{"page_id": "123", "recipient_id": "u1", "message_text": "hi", "messaging_type": 1}},
		{"send_message", map[string]any{"page_id": "123", "recipient_id": "u1", "message_text": "hi", "tag": 1}},
		{"delete_post", map[string]any{"account": 1}},
		{"delete_post", map[string]any{"page_id": 1}},
		{"delete_post", map[string]any{"page_id": "../bad"}},
		{"delete_post", map[string]any{"page_id": "123", "post_id": 1}},
		{"delete_post", map[string]any{"page_id": "123", "post_id": "../bad"}},
		{"delete_comment", map[string]any{"account": 1}},
		{"delete_comment", map[string]any{"page_id": 1}},
		{"delete_comment", map[string]any{"page_id": "123", "comment_id": "../bad"}},
	}
	for _, tc := range mutBadArgs {
		if err := callPreview(tc.tool, tc.args); err == nil {
			t.Errorf("%s Preview(%v) expected error", tc.tool, tc.args)
		}
		if err := callHandler(tc.tool, tc.args); err == nil {
			t.Errorf("%s Handler(%v) expected error", tc.tool, tc.args)
		}
	}

	mutValidCalls := []struct {
		tool string
		args map[string]any
	}{
		{"update_post", map[string]any{"page_id": "123", "post_id": "p1", "message": "ok"}},
		{"reschedule_post", map[string]any{"page_id": "123", "post_id": "p1", "scheduled_publish_time": "2027-01-05T15:00:00Z"}},
		{"create_comment", map[string]any{"page_id": "123", "object_id": "p1", "message": "ok"}},
		{"update_comment", map[string]any{"page_id": "123", "comment_id": "c1", "message": "ok"}},
		{"publish_post", map[string]any{"page_id": "123", "message": "ok"}},
		{"publish_photo_post", map[string]any{"page_id": "123", "url": "https://cdn.example.com/a.jpg"}},
		{"publish_scheduled_post", map[string]any{"page_id": "123", "message": "ok", "scheduled_publish_time": "2027-01-05T15:00:00Z"}},
		{"send_message", map[string]any{"page_id": "123", "recipient_id": "u1", "message_text": "hi"}},
		{"delete_post", map[string]any{"page_id": "123", "post_id": "p1"}},
		{"delete_comment", map[string]any{"page_id": "123", "comment_id": "c1"}},
	}

	// Upstream 500 on both Preview (fetchPageNameForPreview fails) and Handler (mapWriteError).
	statusCode = http.StatusInternalServerError
	for _, tc := range mutValidCalls {
		if err := callPreview(tc.tool, tc.args); err == nil {
			t.Errorf("%s Preview expected 500 error", tc.tool)
		}
		if err := callHandler(tc.tool, tc.args); err == nil {
			t.Errorf("%s Handler expected 500 error", tc.tool)
		}
	}

	// Empty / missing returned ID on Handler -> uncertain_outcome across all 10 mutation tools.
	statusCode = 0
	respBody = `{}`
	for _, tc := range mutValidCalls {
		if err := callHandler(tc.tool, tc.args); err == nil {
			t.Errorf("%s Handler expected uncertain_outcome on empty payload", tc.tool)
		}
	}

	// Preview helper edge cases: fetchPageNameForPreview, fetchPostForPreview, fetchCommentForPreview, resolveRecipientNameBestEffort.
	fbAcc, rErr := reg.Resolve("local", "pagina")
	if rErr != nil {
		t.Fatalf("Resolve: %v", rErr)
	}
	fbCli := fbAcc.Client.fb

	respBody = `null`
	if _, err := fetchPageNameForPreview(context.Background(), fbCli, "123"); err == nil {
		t.Error("fetchPageNameForPreview null should fail")
	}
	if _, err := fetchPostForPreview(context.Background(), fbCli, "p1", "123"); err == nil {
		t.Error("fetchPostForPreview null should fail")
	}
	if _, err := fetchCommentForPreview(context.Background(), fbCli, "c1", "123"); err == nil {
		t.Error("fetchCommentForPreview null should fail")
	}
	respBody = `{"id":"wrong","name":"Other"}`
	if _, err := fetchPageNameForPreview(context.Background(), fbCli, "123"); err == nil {
		t.Error("fetchPageNameForPreview wrong ID should fail")
	}
	if _, err := fetchPostForPreview(context.Background(), fbCli, "p1", "123"); err == nil {
		t.Error("fetchPostForPreview wrong ID should fail")
	}
	if _, err := fetchCommentForPreview(context.Background(), fbCli, "c1", "123"); err == nil {
		t.Error("fetchCommentForPreview wrong ID should fail")
	}
	respBody = `{"id":"123"}`
	if _, err := fetchPageNameForPreview(context.Background(), fbCli, "123"); err == nil {
		t.Error("fetchPageNameForPreview missing name should fail")
	}
	statusCode = http.StatusInternalServerError
	if _, err := fetchPostForPreview(context.Background(), fbCli, "p1", "123"); err == nil {
		t.Error("fetchPostForPreview 500 should fail")
	}
	if _, err := fetchCommentForPreview(context.Background(), fbCli, "c1", "123"); err == nil {
		t.Error("fetchCommentForPreview 500 should fail")
	}
	if _, err := resolveRecipientName(context.Background(), fbCli, "123", "u1"); err == nil {
		t.Error("resolveRecipientName 500 should fail")
	}
	statusCode = 0
	respBody = `{"data":[null,{"id":"c1"},{"participants":{"data":[null,{"id":"u1","name":"Alice"}]}}]}`
	if name, err := resolveRecipientName(context.Background(), fbCli, "123", "u1"); err != nil || name != "Alice" {
		t.Errorf("resolveRecipientName expected Alice, got (%q, %v)", name, err)
	}

	// Empty-field fallback branches in previews (empty message, unknown author, no caption, no scheduled time, no comment/reply count).
	// Use a dedicated mux that returns valid page name for GET_PAGE_DETAILS and minimal objects for GET_POST / GET_COMMENT.
	minMode := "empty"
	minSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/api/v3.1/connected_accounts") {
			_, _ = w.Write([]byte(`{"items":[{"id":"ca2","user_id":"u2","status":"ACTIVE","toolkit":{"slug":"facebook"}}]}`))
			return
		}
		slug := strings.TrimPrefix(r.URL.Path, "/api/v3.1/tools/execute/")
		if slug == "FACEBOOK_GET_PAGE_DETAILS" {
			_, _ = w.Write([]byte(`{"log_id":"l","successful":true,"data":{"id":"123","name":"Min Page"}}`))
			return
		}
		if minMode == "fail_target" {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error":{"message":"not found"}}`))
			return
		}
		switch slug {
		case "FACEBOOK_GET_POST":
			_, _ = w.Write([]byte(`{"log_id":"l","successful":true,"data":{"id":"p1"}}`))
		case "FACEBOOK_GET_COMMENT":
			_, _ = w.Write([]byte(`{"log_id":"l","successful":true,"data":{"id":"c1"}}`))
		default:
			_, _ = w.Write([]byte(`{"log_id":"l","successful":true,"data":{"data":[]}}`))
		}
	}))
	defer minSrv.Close()

	minReg := NewAccountRegistry(WithCustomHosts())
	if err := minReg.Register("local", Account{
		Alias:              "min",
		APIKey:             composio.NewSecret("k"),
		UserID:             "u2",
		ConnectedAccountID: "ca2",
		BaseURL:            minSrv.URL,
	}); err != nil {
		t.Fatalf("Register min: %v", err)
	}
	minTools := make(map[string]sdkmcp.Tool)
	for _, tl := range append(append(writeTools(minReg, cfg), publishTools(minReg, cfg)...), deleteTools(minReg)...) {
		minTools[tl.Name] = tl
	}
	for _, tc := range []struct {
		tool string
		args map[string]any
	}{
		{"update_post", map[string]any{"page_id": "123", "post_id": "p1", "message": "new"}},
		{"update_comment", map[string]any{"page_id": "123", "comment_id": "c1", "message": "new"}},
		{"publish_photo_post", map[string]any{"page_id": "123", "url": "https://cdn.example.com/a.jpg"}},
		{"delete_post", map[string]any{"page_id": "123", "post_id": "p1"}},
		{"delete_comment", map[string]any{"page_id": "123", "comment_id": "c1"}},
	} {
		if _, err := minTools[tc.tool].Preview(context.Background(), sdkmcp.ToolCall{
			Identity:  auth.Identity{Subject: "local"},
			Arguments: tc.args,
		}); err != nil {
			t.Errorf("min %s Preview failed: %v", tc.tool, err)
		}
	}
	if _, err := minTools["reschedule_post"].Preview(context.Background(), sdkmcp.ToolCall{
		Identity:  auth.Identity{Subject: "local"},
		Arguments: map[string]any{"page_id": "123", "post_id": "p1", "scheduled_publish_time": "2027-01-05T15:00:00Z"},
	}); err == nil {
		t.Error("min reschedule_post Preview on unknown-state post expected error")
	}
	minMode = "fail_target"
	for _, tc := range []struct {
		tool string
		args map[string]any
	}{
		{"update_post", map[string]any{"page_id": "123", "post_id": "p1", "message": "new"}},
		{"reschedule_post", map[string]any{"page_id": "123", "post_id": "p1", "scheduled_publish_time": "2027-01-05T15:00:00Z"}},
		{"update_comment", map[string]any{"page_id": "123", "comment_id": "c1", "message": "new"}},
		{"delete_post", map[string]any{"page_id": "123", "post_id": "p1"}},
		{"delete_comment", map[string]any{"page_id": "123", "comment_id": "c1"}},
	} {
		if _, err := minTools[tc.tool].Preview(context.Background(), sdkmcp.ToolCall{
			Identity:  auth.Identity{Subject: "local"},
			Arguments: tc.args,
		}); err == nil {
			t.Errorf("min fail_target %s Preview expected error", tc.tool)
		}
	}
}

// TestR11RemainingBranchesCoverage exercises the remaining helper and handler
// error branches introduced by R11 to guarantee 100% statement coverage.
func TestR11RemainingBranchesCoverage(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	if isNumericID("") {
		t.Fatal("isNumericID empty should be false")
	}
	if got := formatContentForPreview("Text", true, "photo"); got != "Text [attachment: photo]" {
		t.Fatalf("formatContentForPreview = %q", got)
	}
	attObjs := responseObjects(json.RawMessage(`{"attachments":{"data":[{}]},"attachment":{}}`))
	if got := extractAttachmentSummary(attObjs); got != "attachment" {
		t.Fatalf("extractAttachmentSummary fallback = %q", got)
	}

	mode := "ok"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/api/v3.1/connected_accounts") {
			_, _ = w.Write([]byte(`{"items":[{"id":"ca_r11","user_id":"u_r11","status":"ACTIVE","toolkit":{"slug":"facebook"}}]}`))
			return
		}
		slug := strings.TrimPrefix(r.URL.Path, "/api/v3.1/tools/execute/")
		switch slug {
		case "FACEBOOK_GET_POST":
			switch mode {
			case "wrong_author":
				_, _ = w.Write([]byte(`{"log_id":"l","successful":true,"data":{"id":"12345_1","message":"Hi","from":{"id":"99999","name":"Other"}}}`))
			case "post_no_author":
				_, _ = w.Write([]byte(`{"log_id":"l","successful":true,"data":{"id":"12345_1","message":"Hi","is_published":false,"scheduled_publish_time":1800000000}}`))
			case "comment_fallback", "comment_forbidden":
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write([]byte(`{"error":{"message":"not found"}}`))
			default:
				_, _ = w.Write([]byte(`{"log_id":"l","successful":true,"data":{"id":"12345_1","message":"Same","is_published":false,"scheduled_publish_time":1800000000,"from":{"id":"12345","name":"Page"}}}`))
			}
		case "FACEBOOK_GET_COMMENT":
			switch mode {
			case "comment_forbidden":
				_, _ = w.Write([]byte(`{"log_id":"l","successful":true,"data":{"id":"c_1","message":"Hi","object":{"id":"99999_1"}}}`))
			case "comment_fallback":
				_, _ = w.Write([]byte(`{"log_id":"l","successful":true,"data":{"id":"c_1","message":"Hi","object":{"id":"12345_1"}}}`))
			default:
				_, _ = w.Write([]byte(`{"log_id":"l","successful":true,"data":{"id":"c_1","message":"Same","is_hidden":false,"object":{"id":"12345_1"},"from":{"id":"12345","name":"Page"}}}`))
			}
		default:
			if mode == "write_500" {
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"error":{"message":"boom"}}`))
				return
			}
			_, _ = w.Write([]byte(`{"log_id":"l","successful":true,"data":{}}`))
		}
	}))
	defer srv.Close()

	reg := NewAccountRegistry(WithCustomHosts())
	if err := reg.Register("local", Account{
		Alias:              "r11",
		APIKey:             composio.NewSecret("k"),
		UserID:             "u_r11",
		ConnectedAccountID: "ca_r11",
		BaseURL:            srv.URL,
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}
	acc, err := reg.Resolve("local", "r11")
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}

	mode = "wrong_author"
	if _, err := fetchPostForPreview(ctx, acc.Client.fb, "12345_1", "12345"); err == nil {
		t.Fatal("expected forbidden for post owned by different authorID")
	}
	mode = "post_no_author"
	if _, author, _, err := fetchCommentTargetForPreview(ctx, acc.Client.fb, "12345_1", "12345"); err != nil || author != "(unknown)" {
		t.Fatalf("post unknown author = (%q, %v)", author, err)
	}
	mode = "comment_fallback"
	if _, author, _, err := fetchCommentTargetForPreview(ctx, acc.Client.fb, "c_1", "12345"); err != nil || author != "(unknown)" {
		t.Fatalf("comment unknown author = (%q, %v)", author, err)
	}
	mode = "comment_forbidden"
	if _, _, _, err := fetchCommentTargetForPreview(ctx, acc.Client.fb, "c_1", "12345"); err == nil {
		t.Fatal("expected forbidden for comment belonging to another page")
	}

	cfg := &moduleConfig{now: func() time.Time { return time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC) }}
	tools := make(map[string]sdkmcp.Tool)
	for _, tl := range append(writeTools(reg, cfg), deleteTools(reg)...) {
		tools[tl.Name] = tl
	}
	call := func(name string, args map[string]any) error {
		_, callErr := tools[name].Handler(ctx, sdkmcp.ToolCall{
			Identity:  auth.Identity{Subject: "local"},
			Arguments: args,
		})
		return callErr
	}

	mode = "ok"
	if err := call("update_post", map[string]any{"page_id": "12345", "post_id": "12345_1", "message": "Same"}); err == nil {
		t.Fatal("update_post Handler no-op expected error")
	}
	if err := call("reschedule_post", map[string]any{"page_id": "12345", "post_id": "12345_1", "scheduled_publish_time": "1800000000"}); err == nil {
		t.Fatal("reschedule_post Handler no-op expected error")
	}
	if err := call("update_comment", map[string]any{"page_id": "12345", "comment_id": "c_1", "message": "Same"}); err == nil {
		t.Fatal("update_comment Handler no-op expected error")
	}

	for _, tc := range []struct {
		name string
		args map[string]any
	}{
		{"reschedule_post", map[string]any{"page_id": "12345", "post_id": "12345_1", "scheduled_publish_time": "2027-01-10T18:00:00Z"}},
		{"update_comment", map[string]any{"page_id": "12345", "comment_id": "c_1", "message": "Changed"}},
		{"delete_comment", map[string]any{"page_id": "12345", "comment_id": "c_1"}},
	} {
		if err := call(tc.name, tc.args); err == nil {
			t.Errorf("%s Handler empty response expected uncertain_outcome", tc.name)
		}
	}

	mode = "write_500"
	for _, tc := range []struct {
		name string
		args map[string]any
	}{
		{"reschedule_post", map[string]any{"page_id": "12345", "post_id": "12345_1", "scheduled_publish_time": "2027-01-10T18:00:00Z"}},
		{"create_comment", map[string]any{"page_id": "12345", "object_id": "12345_1", "message": "Hi"}},
		{"update_comment", map[string]any{"page_id": "12345", "comment_id": "c_1", "message": "Changed"}},
		{"delete_post", map[string]any{"page_id": "12345", "post_id": "12345_1"}},
		{"delete_comment", map[string]any{"page_id": "12345", "comment_id": "c_1"}},
	} {
		if err := call(tc.name, tc.args); err == nil {
			t.Errorf("%s Handler 500 expected error", tc.name)
		}
	}
}
