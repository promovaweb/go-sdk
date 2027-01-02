package linkedinmcp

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
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
	linkedin "github.com/promovaweb/go-sdk/connectors/composio/linkedin"
)

// TestInternalCoverageLinkedInMCP covers all remaining validation, security,
// JSON helper, error mapping, and tool handler edge branches for 100% coverage.
func TestInternalCoverageLinkedInMCP(t *testing.T) {
	t.Parallel()

	// accounts.go validation & constructor branches.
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
			ToolkitVersion:     "20261225_00",
		},
	}
	if _, err := buildBoundClientWith(validEntry, func(...composio.Option) (*composio.Client, error) {
		return nil, errors.New("composio fail")
	}, linkedin.NewClient); err == nil {
		t.Error("expected composio constructor error")
	}
	if _, err := buildBoundClientWith(validEntry, composio.NewClient, func(*composio.Client, ...linkedin.Option) (*linkedin.Client, error) {
		return nil, errors.New("li fail")
	}); err == nil {
		t.Error("expected linkedin constructor error")
	}

	// security.go helpers & mapReadError all branches.
	if maskSecrets("") != "" || sanitizeErrorText("") != "" {
		t.Error("empty string should return empty")
	}
	if got := sanitizeErrorText(strings.Repeat("x", maxErrorTextLen+10)); !strings.HasSuffix(got, "...") {
		t.Error("expected truncated error text")
	}
	if _, err := validateIdentifier("post_id", "  "); err == nil {
		t.Error("expected blank identifier error")
	}
	if _, err := validateIdentifier("post_id", "../bad"); err == nil {
		t.Error("expected traversal identifier error")
	}
	if _, err := validateIdentifier("post_id", "bad\x01id"); err == nil {
		t.Error("expected control char identifier error")
	}
	if _, err := resolveBoundedCount(sdkmcp.ToolCall{Arguments: map[string]any{"count": "bad"}}); err == nil {
		t.Error("expected non-int count error")
	}
	if _, err := resolveBoundedCount(sdkmcp.ToolCall{Arguments: map[string]any{"count": 99}}); err == nil {
		t.Error("expected out-of-range count error")
	}
	if _, err := resolveNonNegativeStart(sdkmcp.ToolCall{Arguments: map[string]any{"start": "bad"}}); err == nil {
		t.Error("expected non-int start error")
	}
	if _, err := resolveNonNegativeStart(sdkmcp.ToolCall{Arguments: map[string]any{"start": -1}}); err == nil {
		t.Error("expected negative start error")
	}
	if start, err := resolveNonNegativeStart(sdkmcp.ToolCall{Arguments: map[string]any{"start": 5}}); err != nil || start != 5 {
		t.Errorf("expected start=5, got %d err=%v", start, err)
	}

	reg := NewAccountRegistry(WithCustomHosts())
	badCall := sdkmcp.ToolCall{Identity: auth.Identity{Subject: "local"}, Arguments: map[string]any{"account": 123}}
	if _, err := resolveAccount(reg, badCall); err == nil {
		t.Error("expected non-string account error")
	}
	if _, err := resolveAccountAndVerify(context.Background(), reg, badCall); err == nil {
		t.Error("expected resolveAccountAndVerify error")
	}

	// verifyConnectedAccountOwnership error branch.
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
		t.Error("expected 401 connected accounts error")
	}

	if mapReadError(nil) != nil {
		t.Error("mapReadError(nil) must return nil")
	}
	existing := sdkmcp.NewToolError("custom", "m", "h")
	if !errors.Is(mapReadError(existing), existing) {
		t.Error("mapReadError must pass through *ToolError")
	}
	for _, errCase := range []error{
		&linkedin.ProviderError{Status: http.StatusNotFound, Message: "nf"},
		&linkedin.ProviderError{Status: http.StatusForbidden, Message: "fb"},
		&linkedin.ProviderError{Status: http.StatusTooManyRequests, Message: "rl"},
		&linkedin.ProviderError{Status: http.StatusBadGateway, Message: "bg"},
		&linkedin.ProviderError{Status: http.StatusBadRequest, Code: "100", Message: "bad"},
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

	// JSON, paging, and URN verification edge cases.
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
	if _, hasNext := extractLinkedInPaging([]map[string]json.RawMessage{
		{"paging": json.RawMessage(`null`)},
		{"paging": json.RawMessage(`{"links":[{"rel":"next"}]}`)},
	}); !hasNext {
		t.Error("expected hasNext=true from paging.links rel=next")
	}
	tot := int64(5)
	if computeOffsetListComplete(1, false, nil, 1, 20) ||
		computeOffsetListComplete(0, true, nil, 1, 20) ||
		computeOffsetListComplete(0, false, &tot, 2, 20) ||
		computeOffsetListComplete(0, false, nil, 2, 2) {
		t.Error("computeOffsetListComplete must be false on offset/hasNext/partial/full-without-total")
	}
	if err := verifyReturnedID("post", "123", "", "h"); err == nil {
		t.Error("verifyReturnedID empty must fail")
	}
	if err := verifyReturnedID("post", "123", "urn:li:ugcPost:123", "h"); err != nil {
		t.Errorf("verifyReturnedID bare->URN failed: %v", err)
	}
	if err := verifyReturnedID("post", "urn:li:ugcPost:123", "123", "h"); err != nil {
		t.Errorf("verifyReturnedID URN->bare failed: %v", err)
	}
	if u, _ := untrustedField("src", ""); u != nil {
		t.Error("untrustedField empty must be nil")
	}

	// Handler argument/upstream/unrecognized error branches across all 9 tools.
	var respBody string
	var statusCode int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/api/v3.1/connected_accounts") {
			_, _ = w.Write([]byte(`{"items":[{"id":"ca1","user_id":"u1","status":"ACTIVE","toolkit":{"slug":"linkedin"}}]}`))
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
		Alias:              "pessoal",
		APIKey:             composio.NewSecret("k"),
		UserID:             "u1",
		ConnectedAccountID: "ca1",
		BaseURL:            srv.URL,
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}
	if aliases, err := reg.ListAccounts(context.Background(), "local"); err != nil || len(aliases) != 1 {
		t.Fatalf("ListAccounts = (%v, %v)", aliases, err)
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
		{"get_profile", map[string]any{"account": 1}},
		{"get_company_info", map[string]any{"account": 1}},
		{"get_company_info", map[string]any{"role": 1}},
		{"get_company_info", map[string]any{"state": 1}},
		{"get_company_info", map[string]any{"count": "bad"}},
		{"get_company_info", map[string]any{"start": -1}},
		{"get_network_size", map[string]any{"account": 1}},
		{"get_network_size", map[string]any{"organization_id": 1}},
		{"get_network_size", map[string]any{"organization_id": "../bad"}},
		{"get_network_size", map[string]any{"organization_id": "99", "edge_type": 1}},
		{"get_org_page_stats", map[string]any{"account": 1}},
		{"get_org_page_stats", map[string]any{"organization": 1}},
		{"get_org_page_stats", map[string]any{"organization": "../bad"}},
		{"get_org_page_stats", map[string]any{"organization": "urn:li:organization:1", "time_granularity_type": 1}},
		{"get_org_page_stats", map[string]any{"organization": "urn:li:organization:1", "time_range_start": "bad"}},
		{"get_org_page_stats", map[string]any{"organization": "urn:li:organization:1", "time_range_end": "bad"}},
		{"get_share_stats", map[string]any{"account": 1}},
		{"get_share_stats", map[string]any{"organizational_entity": 1}},
		{"get_share_stats", map[string]any{"organizational_entity": "../bad"}},
		{"get_share_stats", map[string]any{"organizational_entity": "urn:li:organization:1", "time_intervals": 1}},
		{"get_post", map[string]any{"account": 1}},
		{"get_post", map[string]any{"post_id": 1}},
		{"get_post", map[string]any{"post_id": "../bad"}},
		{"list_reactions", map[string]any{"account": 1}},
		{"list_reactions", map[string]any{"entity": 1}},
		{"list_reactions", map[string]any{"entity": "../bad"}},
		{"list_reactions", map[string]any{"entity": "urn:li:ugcPost:1", "sort": 1}},
		{"list_reactions", map[string]any{"entity": "urn:li:ugcPost:1", "count": "bad"}},
		{"list_reactions", map[string]any{"entity": "urn:li:ugcPost:1", "start": -1}},
		{"get_person", map[string]any{"account": 1}},
		{"get_person", map[string]any{"person_id": 1}},
		{"get_person", map[string]any{"person_id": "../bad"}},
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
		{"get_profile", map[string]any{}},
		{"get_company_info", map[string]any{}},
		{"get_network_size", map[string]any{"organization_id": "99"}},
		{"get_org_page_stats", map[string]any{"organization": "urn:li:organization:99"}},
		{"get_share_stats", map[string]any{"organizational_entity": "urn:li:organization:99"}},
		{"get_post", map[string]any{"post_id": "urn:li:ugcPost:1"}},
		{"list_reactions", map[string]any{"entity": "urn:li:ugcPost:1"}},
		{"get_person", map[string]any{"person_id": "urn:li:person:1"}},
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

	// Empty member ID, swapped network_size org ID, and null items in arrays.
	respBody = `{"name":"NoID"}`
	if err := call("get_profile", map[string]any{}); err == nil {
		t.Error("get_profile without member ID should fail")
	}
	respBody = `{"organization":"urn:li:organization:other","firstDegreeSize":10}`
	if err := call("get_network_size", map[string]any{"organization_id": "99"}); err == nil {
		t.Error("get_network_size with mismatched org ID should fail")
	}
	respBody = `{"elements":[null]}`
	if err := call("get_company_info", map[string]any{}); err != nil {
		t.Errorf("get_company_info null item skip failed: %v", err)
	}
	if err := call("list_reactions", map[string]any{"entity": "urn:li:ugcPost:1"}); err != nil {
		t.Errorf("list_reactions null item skip failed: %v", err)
	}

	// Write/delete security helpers: validateTextCharLimit, validatePublicHTTPSURL,
	// mapWriteError, verifyWriteReturnedID, verifyDeleteConfirmed, findCommentInPost.
	if err := validateTextCharLimit("commentary", "  ", 3000); err == nil {
		t.Error("expected blank text error")
	}
	if _, err := validatePublicHTTPSURL("url", ""); err == nil {
		t.Error("expected empty URL error")
	}
	if _, err := validatePublicHTTPSURL("url", "http://insecure.example.com"); err == nil {
		t.Error("expected non-https URL error")
	}
	if mapWriteError(nil) != nil {
		t.Error("mapWriteError(nil) must return nil")
	}
	if !errors.Is(mapWriteError(existing), existing) {
		t.Error("mapWriteError must pass through *ToolError")
	}
	for _, wErr := range []error{
		composio.ErrWriteResponseUnreadable,
		&linkedin.ProviderError{Status: http.StatusInternalServerError, Message: "ise"},
		&linkedin.ProviderError{Status: http.StatusBadRequest, Code: "400", Message: "bad"},
		&composio.ToolExecutionError{Message: "exec fail"},
		&composio.APIError{StatusCode: http.StatusBadRequest, Code: "BAD", Message: "bad"},
		errors.New("timeout"),
	} {
		if mapWriteError(wErr) == nil {
			t.Errorf("mapWriteError(%T) returned nil", wErr)
		}
	}
	if _, err := verifyWriteReturnedID(json.RawMessage(`{}`), "", "id"); err == nil {
		t.Error("verifyWriteReturnedID empty expected error")
	}
	if _, err := verifyWriteReturnedID(json.RawMessage(`{"id":"urn:li:ugcPost:2"}`), "urn:li:ugcPost:1", "id"); err == nil {
		t.Error("verifyWriteReturnedID mismatch expected error")
	}
	if err := verifyDeleteConfirmed(json.RawMessage(`null`), "post", "p1"); err != nil {
		t.Errorf("verifyDeleteConfirmed with null data failed: %v", err)
	}
	if err := verifyDeleteConfirmed(json.RawMessage(`{"id":"wrong"}`), "post", "p1"); err == nil {
		t.Error("verifyDeleteConfirmed mismatch expected error")
	}
	if err := verifyDeleteConfirmed(json.RawMessage(`{"id":"p1"}`), "post", "p1"); err != nil {
		t.Errorf("verifyDeleteConfirmed matching ID failed: %v", err)
	}
	if err := verifyDeleteConfirmed(json.RawMessage(`{"deleted":false}`), "post", "p1"); err == nil {
		t.Error("verifyDeleteConfirmed deleted=false expected error")
	}
	if _, _, ok := findCommentInPost([]json.RawMessage{
		json.RawMessage(`null`),
		json.RawMessage(`{}`),
		json.RawMessage(`{"id":"other","text":"hi"}`),
		json.RawMessage(`{"id":"c1","message":{}}`),
	}, "c1"); ok {
		t.Error("findCommentInPost should return false when text is empty")
	}

	// Publish & delete tool argument, preview, and handler edge branches.
	mutTools := make(map[string]sdkmcp.Tool)
	for _, tl := range append(publishTools(reg), deleteTools(reg)...) {
		mutTools[tl.Name] = tl
	}
	callPrev := func(name string, args map[string]any) error {
		_, pErr := mutTools[name].Preview(context.Background(), sdkmcp.ToolCall{
			Identity:  auth.Identity{Subject: "local"},
			Arguments: args,
		})
		return pErr
	}
	callHand := func(name string, args map[string]any) error {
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
		{"create_post", map[string]any{"account": 1}},
		{"create_post", map[string]any{"author": 1}},
		{"create_post", map[string]any{"author": "../bad"}},
		{"create_post", map[string]any{"author": "urn:li:person:1", "commentary": 1}},
		{"create_post", map[string]any{"author": "urn:li:person:1", "commentary": ""}},
		{"create_post", map[string]any{"author": "urn:li:person:1", "commentary": "ok", "visibility": 1}},
		{"create_post", map[string]any{"author": "urn:li:person:1", "commentary": "ok", "visibility": "BOGUS"}},
		{"create_article_share", map[string]any{"account": 1}},
		{"create_article_share", map[string]any{"author": 1}},
		{"create_article_share", map[string]any{"author": "../bad"}},
		{"create_article_share", map[string]any{"author": "urn:li:person:1", "url": 1}},
		{"create_article_share", map[string]any{"author": "urn:li:person:1", "url": "http://bad"}},
		{"create_article_share", map[string]any{"author": "urn:li:person:1", "url": "https://a.com", "title": 1}},
		{"create_article_share", map[string]any{"author": "urn:li:person:1", "url": "https://a.com", "commentary": 1}},
		{"create_article_share", map[string]any{"author": "urn:li:person:1", "url": "https://a.com", "commentary": ""}},
		{"create_article_share", map[string]any{"author": "urn:li:person:1", "url": "https://a.com", "commentary": "ok", "visibility": 1}},
		{"create_article_share", map[string]any{"author": "urn:li:person:1", "url": "https://a.com", "commentary": "ok", "visibility": "BOGUS"}},
		{"create_comment", map[string]any{"account": 1}},
		{"create_comment", map[string]any{"actor": 1}},
		{"create_comment", map[string]any{"actor": "../bad"}},
		{"create_comment", map[string]any{"actor": "urn:li:person:1", "post_urn": 1}},
		{"create_comment", map[string]any{"actor": "urn:li:person:1", "post_urn": "../bad"}},
		{"create_comment", map[string]any{"actor": "urn:li:person:1", "post_urn": "urn:li:ugcPost:1", "message": 1}},
		{"create_comment", map[string]any{"actor": "urn:li:person:1", "post_urn": "urn:li:ugcPost:1", "message": ""}},
		{"create_comment", map[string]any{"actor": "urn:li:person:1", "post_urn": "urn:li:ugcPost:1", "message": "ok", "parent_comment": 1}},
		{"create_comment", map[string]any{"actor": "urn:li:person:1", "post_urn": "urn:li:ugcPost:1", "message": "ok", "parent_comment": "../bad"}},
		{"delete_post", map[string]any{"account": 1}},
		{"delete_post", map[string]any{"post_urn": 1}},
		{"delete_post", map[string]any{"post_urn": "../bad"}},
		{"delete_comment", map[string]any{"account": 1}},
		{"delete_comment", map[string]any{"entity_urn": 1}},
		{"delete_comment", map[string]any{"entity_urn": "../bad"}},
		{"delete_comment", map[string]any{"entity_urn": "urn:li:ugcPost:1", "comment_id": 1}},
		{"delete_comment", map[string]any{"entity_urn": "urn:li:ugcPost:1", "comment_id": "../bad"}},
		{"delete_comment", map[string]any{"entity_urn": "urn:li:ugcPost:1", "comment_id": "c1", "actor": 1}},
		{"delete_comment", map[string]any{"entity_urn": "urn:li:ugcPost:1", "comment_id": "c1", "actor": "../bad"}},
	}
	for _, tc := range mutBadArgs {
		if err := callPrev(tc.tool, tc.args); err == nil {
			t.Errorf("%s Preview(%v) expected error", tc.tool, tc.args)
		}
		if err := callHand(tc.tool, tc.args); err == nil {
			t.Errorf("%s Handler(%v) expected error", tc.tool, tc.args)
		}
	}

	// resolveAuthorForPreview and fetchPostForPreview edge cases.
	acc, rErr := reg.Resolve("local", "pessoal")
	if rErr != nil {
		t.Fatalf("Resolve: %v", rErr)
	}
	if _, err := resolveAuthorForPreview(context.Background(), acc, "urn:li:unknown:1"); err == nil {
		t.Error("resolveAuthorForPreview unknown URN prefix expected error")
	}
	statusCode = http.StatusInternalServerError
	if _, err := resolveAuthorForPreview(context.Background(), acc, "urn:li:organization:1"); err == nil {
		t.Error("resolveAuthorForPreview org 500 expected error")
	}
	if _, err := resolveAuthorForPreview(context.Background(), acc, "urn:li:person:1"); err == nil {
		t.Error("resolveAuthorForPreview person 500 expected error")
	}
	if _, err := fetchPostForPreview(context.Background(), acc, "urn:li:ugcPost:1"); err == nil {
		t.Error("fetchPostForPreview 500 expected error")
	}
	statusCode = 0
	respBody = `null`
	if _, err := resolveAuthorForPreview(context.Background(), acc, "urn:li:person:1"); err == nil {
		t.Error("resolveAuthorForPreview person null expected error")
	}
	if _, err := fetchPostForPreview(context.Background(), acc, "urn:li:ugcPost:1"); err == nil {
		t.Error("fetchPostForPreview null expected error")
	}
	respBody = `{"sub":"other","name":"Other"}`
	if _, err := resolveAuthorForPreview(context.Background(), acc, "urn:li:person:1"); err == nil {
		t.Error("resolveAuthorForPreview person mismatch expected error")
	}
	respBody = `{"sub":"1"}`
	if _, err := resolveAuthorForPreview(context.Background(), acc, "urn:li:person:1"); err == nil {
		t.Error("resolveAuthorForPreview person missing name expected error")
	}
	respBody = `{"elements":[null,{"organization":"urn:li:organization:1","state":"REQUESTED","role":"ADMINISTRATOR"},{"organization":"urn:li:organization:1","state":"APPROVED","role":"ADMINISTRATOR"}]}`
	if _, err := resolveAuthorForPreview(context.Background(), acc, "urn:li:organization:1"); err == nil {
		t.Error("resolveAuthorForPreview org missing name expected error")
	}
	respBody = `{"id":"urn:li:ugcPost:other"}`
	if _, err := fetchPostForPreview(context.Background(), acc, "urn:li:ugcPost:1"); err == nil {
		t.Error("fetchPostForPreview mismatch expected error")
	}

	// Handler upstream 500, empty write ID, and minimal-preview fallback branches.
	var mode string
	mutSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/api/v3.1/connected_accounts") {
			_, _ = w.Write([]byte(`{"items":[{"id":"ca2","user_id":"u2","status":"ACTIVE","toolkit":{"slug":"linkedin"}}]}`))
			return
		}
		slug := strings.TrimPrefix(r.URL.Path, "/api/v3.1/tools/execute/")
		switch slug {
		case "LINKEDIN_GET_MY_INFO":
			if mode == "fail_author" {
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"error":{"message":"fail"}}`))
				return
			}
			_, _ = w.Write([]byte(`{"log_id":"l","successful":true,"data":{"sub":"1","name":"Alice"}}`))
		case "LINKEDIN_GET_POST_CONTENT":
			if mode == "fail_post" {
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write([]byte(`{"error":{"message":"nf"}}`))
				return
			}
			if mode == "no_comment" {
				_, _ = w.Write([]byte(`{"log_id":"l","successful":true,"data":{"id":"urn:li:ugcPost:1"}}`))
				return
			}
			_, _ = w.Write([]byte(`{"log_id":"l","successful":true,"data":{"id":"urn:li:ugcPost:1","comments":[{"id":"c1","text":"hi"}]}}`))
		default:
			if mode == "fail_write" {
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"error":{"message":"fail"}}`))
				return
			}
			_, _ = w.Write([]byte(`{"log_id":"l","successful":true,"data":{}}`))
		}
	}))
	defer mutSrv.Close()

	reg2 := NewAccountRegistry(WithCustomHosts())
	if err := reg2.Register("local", Account{
		Alias:              "p2",
		APIKey:             composio.NewSecret("k"),
		UserID:             "u2",
		ConnectedAccountID: "ca2",
		BaseURL:            mutSrv.URL,
	}); err != nil {
		t.Fatalf("Register reg2: %v", err)
	}
	mt2 := make(map[string]sdkmcp.Tool)
	for _, tl := range append(publishTools(reg2), deleteTools(reg2)...) {
		mt2[tl.Name] = tl
	}

	// Empty post body fallbacks in create_comment & delete_post previews + delete_comment no-title/no-author.
	mode = "empty_write"
	if _, err := mt2["create_article_share"].Preview(context.Background(), sdkmcp.ToolCall{
		Identity:  auth.Identity{Subject: "local"},
		Arguments: map[string]any{"author": "urn:li:person:1", "url": "https://a.com", "commentary": "hi"},
	}); err != nil {
		t.Errorf("create_article_share without title failed: %v", err)
	}
	if _, err := mt2["create_comment"].Preview(context.Background(), sdkmcp.ToolCall{
		Identity:  auth.Identity{Subject: "local"},
		Arguments: map[string]any{"actor": "urn:li:person:1", "post_urn": "urn:li:ugcPost:1", "message": "hi"},
	}); err != nil {
		t.Errorf("create_comment empty post body failed: %v", err)
	}
	if _, err := mt2["delete_post"].Preview(context.Background(), sdkmcp.ToolCall{
		Identity:  auth.Identity{Subject: "local"},
		Arguments: map[string]any{"post_urn": "urn:li:ugcPost:1"},
	}); err != nil {
		t.Errorf("delete_post empty post body failed: %v", err)
	}

	// Handler empty ID -> uncertain_outcome across publish tools; delete tools
	// confirm empty data when Composio returns successful:true.
	for _, tc := range []struct {
		tool string
		args map[string]any
	}{
		{"create_post", map[string]any{"author": "urn:li:person:1", "commentary": "hi"}},
		{"create_article_share", map[string]any{"author": "urn:li:person:1", "url": "https://a.com", "commentary": "hi"}},
		{"create_comment", map[string]any{"actor": "urn:li:person:1", "post_urn": "urn:li:ugcPost:1", "message": "hi"}},
	} {
		if _, err := mt2[tc.tool].Handler(context.Background(), sdkmcp.ToolCall{
			Identity:  auth.Identity{Subject: "local"},
			Arguments: tc.args,
		}); err == nil {
			t.Errorf("%s Handler expected uncertain_outcome on empty payload", tc.tool)
		}
	}
	for _, tc := range []struct {
		tool string
		args map[string]any
	}{
		{"delete_post", map[string]any{"post_urn": "urn:li:ugcPost:1"}},
		{"delete_comment", map[string]any{"entity_urn": "urn:li:ugcPost:1", "comment_id": "c1", "actor": "urn:li:person:1"}},
	} {
		if _, err := mt2[tc.tool].Handler(context.Background(), sdkmcp.ToolCall{
			Identity:  auth.Identity{Subject: "local"},
			Arguments: tc.args,
		}); err != nil {
			t.Errorf("%s Handler expected empty data with successful:true to succeed, got %v", tc.tool, err)
		}
	}

	// Handler write 500 across all 5 tools.
	mode = "fail_write"
	for _, tc := range []struct {
		tool string
		args map[string]any
	}{
		{"create_article_share", map[string]any{"author": "urn:li:person:1", "url": "https://a.com", "commentary": "hi"}},
		{"create_comment", map[string]any{"actor": "urn:li:person:1", "post_urn": "urn:li:ugcPost:1", "message": "hi"}},
		{"delete_post", map[string]any{"post_urn": "urn:li:ugcPost:1"}},
		{"delete_comment", map[string]any{"entity_urn": "urn:li:ugcPost:1", "comment_id": "c1"}},
	} {
		if _, err := mt2[tc.tool].Handler(context.Background(), sdkmcp.ToolCall{
			Identity:  auth.Identity{Subject: "local"},
			Arguments: tc.args,
		}); err == nil {
			t.Errorf("%s Handler expected 500 error", tc.tool)
		}
	}

	// Author/post/comment lookup failures in Preview and Handler.
	mode = "fail_author"
	for _, tc := range []struct {
		tool string
		args map[string]any
	}{
		{"create_post", map[string]any{"author": "urn:li:person:1", "commentary": "hi"}},
		{"create_article_share", map[string]any{"author": "urn:li:person:1", "url": "https://a.com", "commentary": "hi"}},
		{"create_comment", map[string]any{"actor": "urn:li:person:1", "post_urn": "urn:li:ugcPost:1", "message": "hi"}},
		{"delete_comment", map[string]any{"entity_urn": "urn:li:ugcPost:1", "comment_id": "c1", "actor": "urn:li:person:1"}},
	} {
		if _, err := mt2[tc.tool].Preview(context.Background(), sdkmcp.ToolCall{Identity: auth.Identity{Subject: "local"}, Arguments: tc.args}); err == nil {
			t.Errorf("%s Preview expected fail_author error", tc.tool)
		}
		if _, err := mt2[tc.tool].Handler(context.Background(), sdkmcp.ToolCall{Identity: auth.Identity{Subject: "local"}, Arguments: tc.args}); err == nil {
			t.Errorf("%s Handler expected fail_author error", tc.tool)
		}
	}

	mode = "fail_post"
	for _, tc := range []struct {
		tool string
		args map[string]any
	}{
		{"create_comment", map[string]any{"actor": "urn:li:person:1", "post_urn": "urn:li:ugcPost:1", "message": "hi"}},
		{"delete_post", map[string]any{"post_urn": "urn:li:ugcPost:1"}},
		{"delete_comment", map[string]any{"entity_urn": "urn:li:ugcPost:1", "comment_id": "c1"}},
	} {
		if _, err := mt2[tc.tool].Preview(context.Background(), sdkmcp.ToolCall{Identity: auth.Identity{Subject: "local"}, Arguments: tc.args}); err == nil {
			t.Errorf("%s Preview expected fail_post error", tc.tool)
		}
	}
	if _, err := mt2["delete_comment"].Handler(context.Background(), sdkmcp.ToolCall{
		Identity:  auth.Identity{Subject: "local"},
		Arguments: map[string]any{"entity_urn": "urn:li:ugcPost:1", "comment_id": "c1"},
	}); err == nil {
		t.Error("delete_comment Handler expected fail_post error")
	}

	mode = "no_comment"
	if _, err := mt2["delete_comment"].Handler(context.Background(), sdkmcp.ToolCall{
		Identity:  auth.Identity{Subject: "local"},
		Arguments: map[string]any{"entity_urn": "urn:li:ugcPost:1", "comment_id": "c1"},
	}); err == nil {
		t.Error("delete_comment Handler expected missing comment error")
	}
}
