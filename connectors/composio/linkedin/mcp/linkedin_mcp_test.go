package linkedinmcp_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	linkedinmcp "github.com/promovaweb/go-sdk/connectors/composio/linkedin/mcp"
)

// callTool invokes toolName on h and returns whether the result is an error
// alongside the raw text content.
func callTool(t *testing.T, h *mcptest.Harness, toolName string, args map[string]any) (bool, string) {
	t.Helper()
	res, err := h.CallTool(context.Background(), toolName, args)
	if err != nil {
		t.Fatalf("CallTool(%s) transport error: %v", toolName, err)
	}
	var sb strings.Builder
	for _, block := range res.Content {
		if tc, ok := block.(*mcp.TextContent); ok {
			sb.WriteString(tc.Text)
		}
	}
	return res.IsError, sb.String()
}

// newReadOnlyHarness creates a default read-only LinkedIn MCP harness pointing
// at srv.
func newReadOnlyHarness(t *testing.T, srv *fakeLinkedInServer) *mcptest.Harness {
	t.Helper()
	reg := linkedinmcp.NewAccountRegistry(linkedinmcp.WithCustomHosts())
	if err := reg.Register("local", linkedinmcp.Account{
		Alias:              "pessoal",
		Label:              "LinkedIn Pessoal",
		APIKey:             composio.NewSecret("test-composio-key-123456"),
		UserID:             "user_alice",
		ConnectedAccountID: "ca_alice_li",
		BaseURL:            srv.URL(),
	}); err != nil {
		t.Fatalf("Register failed: %v", err)
	}
	s, err := linkedinmcp.NewServer(reg, nil, linkedinmcp.WithCustomHosts())
	if err != nil {
		t.Fatalf("NewServer failed: %v", err)
	}
	h, err := mcptest.NewHarness(context.Background(), s)
	if err != nil {
		t.Fatalf("NewHarness failed: %v", err)
	}
	t.Cleanup(func() { _ = h.Close() })
	return h
}

// TestAccountRegistryAndOwnership covers R1 and R2: account registration,
// mandatory fields, subject isolation, official host enforcement, ownership
// check (empty/wrong user_id), and toolkit linkedin check.
func TestAccountRegistryAndOwnership(t *testing.T) {
	t.Parallel()

	var nilReg *linkedinmcp.AccountRegistry
	if err := nilReg.Register("local", linkedinmcp.Account{}); err == nil {
		t.Error("expected error on nil AccountRegistry.Register")
	}
	if nilReg.List("local") != nil {
		t.Error("expected nil List on nil AccountRegistry")
	}
	if _, err := nilReg.Resolve("local", ""); err == nil {
		t.Error("expected error on nil AccountRegistry.Resolve")
	}
	if _, err := linkedinmcp.NewServer(nil, nil); err == nil {
		t.Error("expected error on NewServer(nil)")
	}

	strict := linkedinmcp.NewAccountRegistry()
	base := linkedinmcp.Account{
		Alias:              "pessoal",
		APIKey:             composio.NewSecret("test-key-123456"),
		UserID:             "user_alice",
		ConnectedAccountID: "ca_alice_li",
	}
	if err := strict.Register("alice", linkedinmcp.Account{Alias: "a", UserID: "u", ConnectedAccountID: "ca"}); err == nil {
		t.Error("expected error when APIKey is missing")
	}
	if err := strict.Register("alice", linkedinmcp.Account{Alias: "a", APIKey: base.APIKey, ConnectedAccountID: "ca"}); err == nil {
		t.Error("expected error when UserID is missing")
	}
	if err := strict.Register("alice", linkedinmcp.Account{Alias: "a", APIKey: base.APIKey, UserID: "u"}); err == nil {
		t.Error("expected error when ConnectedAccountID is missing")
	}
	badHost := base
	badHost.BaseURL = "https://evil.example.com"
	if err := strict.Register("alice", badHost); err == nil {
		t.Error("expected error for non-official host without WithCustomHosts")
	}
	if err := strict.Register("alice", base); err != nil {
		t.Fatalf("official host registration failed: %v", err)
	}
	if len(strict.List("bob")) != 0 {
		t.Error("bob must not see alice's accounts")
	}
	if _, err := strict.Resolve("bob", "pessoal"); err == nil {
		t.Error("bob must not resolve alice's account")
	}

	// Ownership verification: empty user_id, wrong user_id, and wrong toolkit.
	for _, tc := range []struct {
		name    string
		owner   string
		toolkit string
		wantErr string
	}{
		{"empty_user_id", "", "linkedin", sdkmcp.CodeNotFound},
		{"wrong_user_id", "user_eve", "linkedin", sdkmcp.CodeNotFound},
		{"wrong_toolkit", "user_alice", "gmail", sdkmcp.CodePermissionDenied},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			srv := newFakeLinkedInServer()
			defer srv.Close()
			srv.ownerUserID = tc.owner
			srv.toolkitSlug = tc.toolkit
			h := newReadOnlyHarness(t, srv)
			isErr, body := callTool(t, h, "linkedin_get_profile", map[string]any{})
			if !isErr || !strings.Contains(body, tc.wantErr) {
				t.Fatalf("expected %s error, got isErr=%v body=%s", tc.wantErr, isErr, body)
			}
		})
	}
}

// TestDefaultReadOnlyProfileAndAllTools covers R3 and R4: default profile
// exposes exactly 9 read-only tools, enforces URN/ID verification, returns []
// for empty lists, sets complete faithfully without inventing zero totals,
// treats successful:false as error, and masks/wraps external text as Untrusted.
func TestDefaultReadOnlyProfileAndAllTools(t *testing.T) {
	t.Parallel()
	srv := newFakeLinkedInServer()
	defer srv.Close()

	h := newReadOnlyHarness(t, srv)
	tools, err := h.ListTools(context.Background())
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}
	if len(tools) != 9 {
		t.Fatalf("expected 9 default read-only tools, got %d", len(tools))
	}
	mcptest.AssertAllToolsAnnotated(t, tools)
	for _, tl := range tools {
		if tl.Annotations == nil || !tl.Annotations.ReadOnlyHint {
			t.Errorf("default tool %s must be read-only", tl.Name)
		}
		schemaBytes, _ := json.Marshal(tl.InputSchema)
		if strings.Contains(string(schemaBytes), "user_id") || strings.Contains(string(schemaBytes), "connected_account_id") {
			t.Errorf("tool %s must never accept user_id or connected_account_id", tl.Name)
		}
	}

	// 1. list_accounts
	isErr, out := callTool(t, h, "linkedin_list_accounts", map[string]any{})
	if isErr || !strings.Contains(out, `"alias":"pessoal"`) || strings.Contains(out, "ca_alice_li") {
		t.Fatalf("unexpected list_accounts output: isErr=%v out=%s", isErr, out)
	}

	// 2. get_profile: Untrusted + invisible char stripped + secret masked.
	isErr, out = callTool(t, h, "linkedin_get_profile", map[string]any{})
	if isErr || !strings.Contains(out, `"untrusted_content":true`) || strings.Contains(out, "AQSecretToken") || !strings.Contains(out, `"hidden_removed":1`) {
		t.Fatalf("unexpected get_profile output: isErr=%v out=%s", isErr, out)
	}

	// 3. get_company_info: Untrusted + secret masked + full page without total -> complete:false + empty -> [].
	isErr, out = callTool(t, h, "linkedin_get_company_info", map[string]any{})
	if isErr || !strings.Contains(out, `"complete":true`) || strings.Contains(out, "sk-proj-") {
		t.Fatalf("unexpected get_company_info output: isErr=%v out=%s", isErr, out)
	}
	srv.setCustomResponse("LINKEDIN_GET_COMPANY_INFO", `{"elements":[{"organization":"urn:li:organization:1","name":"Org 1"},{"organization":"urn:li:organization:2","name":"Org 2"}]}`)
	isErr, out = callTool(t, h, "linkedin_get_company_info", map[string]any{"count": 2})
	srv.setCustomResponse("LINKEDIN_GET_COMPANY_INFO", "")
	if isErr || !strings.Contains(out, `"complete":false`) || strings.Contains(out, `"total":`) {
		t.Fatalf("full page without total must set complete:false and omit total: %s", out)
	}
	srv.setCustomResponse("LINKEDIN_GET_COMPANY_INFO", `{"elements":[]}`)
	isErr, out = callTool(t, h, "linkedin_get_company_info", map[string]any{})
	srv.setCustomResponse("LINKEDIN_GET_COMPANY_INFO", "")
	if isErr || !strings.Contains(out, `"items":[]`) {
		t.Fatalf("empty company info must return items:[]: %s", out)
	}

	// 4. get_network_size
	isErr, out = callTool(t, h, "linkedin_get_network_size", map[string]any{"organization_id": "99001"})
	if isErr || !strings.Contains(out, `"first_degree_size":4200`) {
		t.Fatalf("unexpected get_network_size output: isErr=%v out=%s", isErr, out)
	}

	// 5. get_org_page_stats
	isErr, out = callTool(t, h, "linkedin_get_org_page_stats", map[string]any{
		"organization":          "urn:li:organization:99001",
		"time_granularity_type": "DAY",
		"time_range_start":      1700000000000,
		"time_range_end":        1700100000000,
	})
	if isErr || !strings.Contains(out, `"count":1`) {
		t.Fatalf("unexpected get_org_page_stats output: isErr=%v out=%s", isErr, out)
	}

	// 6. get_share_stats
	isErr, out = callTool(t, h, "linkedin_get_share_stats", map[string]any{
		"organizational_entity": "urn:li:organization:99001",
	})
	if isErr || !strings.Contains(out, `"impressionCount":1250`) {
		t.Fatalf("unexpected get_share_stats output: isErr=%v out=%s", isErr, out)
	}

	// 7. get_post: Untrusted + secret masked + swapped URN rejected.
	isErr, out = callTool(t, h, "linkedin_get_post", map[string]any{"post_id": "urn:li:ugcPost:555"})
	if isErr || !strings.Contains(out, `"untrusted_content":true`) || strings.Contains(out, "sk-proj-") {
		t.Fatalf("unexpected get_post output: isErr=%v out=%s", isErr, out)
	}
	srv.setCustomResponse("LINKEDIN_GET_POST_CONTENT", `{"id":"urn:li:ugcPost:999","commentary":"Other"}`)
	isErr, out = callTool(t, h, "linkedin_get_post", map[string]any{"post_id": "urn:li:ugcPost:555"})
	srv.setCustomResponse("LINKEDIN_GET_POST_CONTENT", "")
	if !isErr || !strings.Contains(out, sdkmcp.CodeNotFound) {
		t.Fatalf("expected not_found on swapped post URN, got isErr=%v out=%s", isErr, out)
	}

	// 8. list_reactions
	isErr, out = callTool(t, h, "linkedin_list_reactions", map[string]any{"entity": "urn:li:ugcPost:555"})
	if isErr || !strings.Contains(out, `"reaction_type":"LIKE"`) || !strings.Contains(out, `"untrusted_content":true`) {
		t.Fatalf("unexpected list_reactions output: isErr=%v out=%s", isErr, out)
	}

	// 9. get_person: Untrusted + swapped ID rejected.
	isErr, out = callTool(t, h, "linkedin_get_person", map[string]any{"person_id": "urn:li:person:bob42"})
	if isErr || !strings.Contains(out, `"Bob Costa"`) || !strings.Contains(out, `"untrusted_content":true`) {
		t.Fatalf("unexpected get_person output: isErr=%v out=%s", isErr, out)
	}
	srv.setCustomResponse("LINKEDIN_GET_PERSON", `{"id":"urn:li:person:wrong","name":"Eve"}`)
	isErr, out = callTool(t, h, "linkedin_get_person", map[string]any{"person_id": "urn:li:person:bob42"})
	srv.setCustomResponse("LINKEDIN_GET_PERSON", "")
	if !isErr || !strings.Contains(out, sdkmcp.CodeNotFound) {
		t.Fatalf("expected not_found on swapped person URN, got isErr=%v out=%s", isErr, out)
	}

	// 10. successful:false on HTTP 200 -> error.
	srv.setFailNext("LINKEDIN_GET_POST_CONTENT", http.StatusOK, `{"log_id":"l1","successful":false,"error":"Token revoked"}`)
	isErr, out = callTool(t, h, "linkedin_get_post", map[string]any{"post_id": "urn:li:ugcPost:555"})
	if !isErr || !strings.Contains(out, sdkmcp.CodeUpstreamRejected) {
		t.Fatalf("expected upstream_rejected on successful:false, got isErr=%v out=%s", isErr, out)
	}

	// Sanity check JSON output of list_reactions empty list is [] not null.
	srv.setCustomResponse("LINKEDIN_LIST_REACTIONS", `{"elements":[]}`)
	isErr, out = callTool(t, h, "linkedin_list_reactions", map[string]any{"entity": "urn:li:ugcPost:555"})
	srv.setCustomResponse("LINKEDIN_LIST_REACTIONS", "")
	var rEnv struct {
		Items []any `json:"items"`
	}
	if isErr || json.Unmarshal([]byte(out), &rEnv) != nil || rEnv.Items == nil {
		t.Fatalf("expected non-nil empty items array, got isErr=%v out=%s", isErr, out)
	}
}
