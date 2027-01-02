package linkedinmcp_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	linkedinmcp "github.com/promovaweb/go-sdk/connectors/composio/linkedin/mcp"
)

// newFullServer builds an *sdkmcp.Server with both isolated groups ("publish"
// and "permanent_delete") enabled and full permissions.
func newFullServer(t *testing.T, srv *fakeLinkedInServer, label string) *sdkmcp.Server {
	t.Helper()
	reg := linkedinmcp.NewAccountRegistry(linkedinmcp.WithCustomHosts())
	if err := reg.Register("local", linkedinmcp.Account{
		Alias:              "pessoal",
		Label:              label,
		APIKey:             composio.NewSecret("test-composio-key-123456"),
		UserID:             "user_alice",
		ConnectedAccountID: "ca_alice_li",
		BaseURL:            srv.URL(),
	}); err != nil {
		t.Fatalf("Register failed: %v", err)
	}
	s, err := linkedinmcp.NewServer(
		reg,
		[]sdkmcp.Option{
			sdkmcp.WithPermissions(sdkmcp.Permissions{Read: true, Write: true, Delete: true}),
			sdkmcp.WithGroups(
				"accounts",
				"organizations",
				"analytics",
				"posts",
				"people",
				linkedinmcp.GroupPublish,
				linkedinmcp.GroupPermanentDelete,
			),
		},
		linkedinmcp.WithCustomHosts(),
		linkedinmcp.WithPublish(),
		linkedinmcp.WithPermanentDelete(),
	)
	if err != nil {
		t.Fatalf("NewServer failed: %v", err)
	}
	return s
}

// newFullHarness builds an mcptest.Harness with publish and permanent_delete enabled.
func newFullHarness(t *testing.T, srv *fakeLinkedInServer) *mcptest.Harness {
	t.Helper()
	s := newFullServer(t, srv, "LinkedIn Pessoal")
	h, err := mcptest.NewHarness(context.Background(), s)
	if err != nil {
		t.Fatalf("NewHarness failed: %v", err)
	}
	t.Cleanup(func() { _ = h.Close() })
	return h
}

// confirmAndCall invokes toolName to obtain confirm_token and then confirms execution.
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

// TestIsolatedGroupsAndConfirmedPublish covers R5, R6, and R7:
// isolated groups off by default, AssertPreviewCoversInputSchema,
// AssertRejectsChangedPreview, AssertElicitationShowsFullPreview in both
// publish and permanent_delete, character limits, mentions, org role checks,
// real comment reading in delete_comment, delete confirmation, successful:false,
// and non-retryable uncertain_outcome.
func TestIsolatedGroupsAndConfirmedPublish(t *testing.T) {
	t.Parallel()
	srv := newFakeLinkedInServer()
	defer srv.Close()

	// 1) Isolated groups stay disabled even with WithAllGroups() unless WithPublish/WithPermanentDelete are passed.
	regOnlyDefault := linkedinmcp.NewAccountRegistry(linkedinmcp.WithCustomHosts())
	if err := regOnlyDefault.Register("local", linkedinmcp.Account{
		Alias:              "pessoal",
		APIKey:             composio.NewSecret("test-composio-key-123456"),
		UserID:             "user_alice",
		ConnectedAccountID: "ca_alice_li",
		BaseURL:            srv.URL(),
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}
	sNoIso, err := linkedinmcp.NewServer(
		regOnlyDefault,
		[]sdkmcp.Option{
			sdkmcp.WithPermissions(sdkmcp.Permissions{Read: true, Write: true, Delete: true}),
			sdkmcp.WithAllGroups(),
		},
		linkedinmcp.WithCustomHosts(),
	)
	if err != nil {
		t.Fatalf("NewServer without isolated opts: %v", err)
	}
	hNoIso, err := mcptest.NewHarness(context.Background(), sNoIso)
	if err != nil {
		t.Fatalf("NewHarness: %v", err)
	}
	defer func() { _ = hNoIso.Close() }()
	toolsNoIso, err := hNoIso.ListTools(context.Background())
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}
	for _, tl := range toolsNoIso {
		switch tl.Name {
		case "linkedin_create_post", "linkedin_create_article_share", "linkedin_create_comment",
			"linkedin_delete_post", "linkedin_delete_comment":
			t.Errorf("isolated tool %s must not be exposed without opt-in", tl.Name)
		}
	}

	// 2) AssertPreviewCoversInputSchema across all 5 guarded tools.
	regCov := linkedinmcp.NewAccountRegistry(linkedinmcp.WithCustomHosts())
	if err = regCov.Register("local", linkedinmcp.Account{
		Alias:              "pessoal",
		Label:              "LinkedIn Pessoal",
		APIKey:             composio.NewSecret("test-composio-key-123456"),
		UserID:             "user_alice",
		ConnectedAccountID: "ca_alice_li",
		BaseURL:            srv.URL(),
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}
	mod := linkedinmcp.Module(regCov, linkedinmcp.WithCustomHosts(), linkedinmcp.WithPublish(), linkedinmcp.WithPermanentDelete())
	mcptest.AssertPreviewCoversInputSchema(context.Background(), t, mod, mcptest.PreviewCoverageConfig{
		Variants: map[string][]mcptest.PreviewVariant{
			"create_post": {{
				Account: "pessoal",
				Arguments: map[string]any{
					"author":     "urn:li:organization:99001",
					"commentary": "Launching our Go SDK today!",
					"visibility": "CONNECTIONS",
				},
				AlternateArguments: map[string]any{"commentary": "Different launch text", "visibility": "PUBLIC"},
				Expect: map[string]string{
					"author":     "urn:li:organization:99001",
					"commentary": "Launching our Go SDK today!",
					"visibility": "Visibility: CONNECTIONS",
				},
			}},
			"create_article_share": {{
				Account: "pessoal",
				Arguments: map[string]any{
					"author":     "urn:li:person:abc123",
					"url":        "https://promovaweb.com/artigo",
					"title":      "Guia completo de Go",
					"commentary": "Leia o novo guia técnico.",
					"visibility": "CONNECTIONS",
				},
				AlternateArguments: map[string]any{"title": "Outro título", "visibility": "PUBLIC"},
				Expect: map[string]string{
					"author":     "urn:li:person:abc123",
					"url":        "https://promovaweb.com/artigo",
					"title":      "Guia completo de Go",
					"commentary": "Leia o novo guia técnico.",
					"visibility": "Visibility: CONNECTIONS",
				},
			}},
			"create_comment": {{
				Account: "pessoal",
				Arguments: map[string]any{
					"actor":          "urn:li:person:abc123",
					"post_urn":       "urn:li:ugcPost:555",
					"message":        "Excelente análise!",
					"parent_comment": "urn:li:comment:444",
				},
				AlternateArguments: map[string]any{"message": "Outro comentário"},
				Expect: map[string]string{
					"actor":          "urn:li:person:abc123",
					"post_urn":       "urn:li:ugcPost:555",
					"message":        "Excelente análise!",
					"parent_comment": "urn:li:comment:444",
				},
			}},
			"delete_post": {{
				Account: "pessoal",
				Arguments: map[string]any{
					"post_urn": "urn:li:ugcPost:555",
				},
				AlternateArguments: map[string]any{"post_urn": "urn:li:ugcPost:666"},
				Expect: map[string]string{
					"post_urn": "urn:li:ugcPost:555",
				},
			}},
			"delete_comment": {{
				Account: "pessoal",
				Arguments: map[string]any{
					"entity_urn": "urn:li:ugcPost:555",
					"comment_id": "cmt_1",
					"actor":      "urn:li:organization:99001",
				},
				AlternateArguments: map[string]any{"entity_urn": "urn:li:ugcPost:666"},
				Expect: map[string]string{
					"entity_urn": "urn:li:ugcPost:555",
					"comment_id": "cmt_1",
					"actor":      "urn:li:organization:99001",
				},
			}},
		},
	})

	// 3) Full harness happy paths + mentions + org role + real comment text in delete_comment.
	h := newFullHarness(t, srv)

	// create_post as organization with mentions
	isErr, body, prev := confirmAndCall(t, h, "linkedin_create_post", map[string]any{
		"author":     "urn:li:organization:99001",
		"commentary": "Obrigado @[Bob Costa](urn:li:person:bob42) e @parceiro pela colaboração!",
		"visibility": "PUBLIC",
	})
	if isErr || !strings.Contains(body, `"post_urn":"urn:li:ugcPost:777"`) {
		t.Fatalf("create_post failed: isErr=%v body=%s", isErr, body)
	}
	for _, want := range []string{"Acme Tech", "ADMINISTRATOR", "publicly visible", "Mentions (will be notified):", "Bob Costa", "@parceiro"} {
		if !strings.Contains(prev, want) {
			t.Errorf("create_post preview missing %q: %s", want, prev)
		}
	}

	// create_article_share
	isErr, body, prev = confirmAndCall(t, h, "linkedin_create_article_share", map[string]any{
		"author":     "urn:li:person:abc123",
		"url":        "https://promovaweb.com/go",
		"title":      "SDK em Go",
		"commentary": "Confira o artigo com @comunidade!",
	})
	if isErr || !strings.Contains(body, `"share_urn":"urn:li:share:888"`) {
		t.Fatalf("create_article_share failed: isErr=%v body=%s", isErr, body)
	}
	for _, want := range []string{"Alice Silva", "https://promovaweb.com/go", "publicly visible", "@comunidade"} {
		if !strings.Contains(prev, want) {
			t.Errorf("create_article_share preview missing %q: %s", want, prev)
		}
	}

	// create_comment
	isErr, body, prev = confirmAndCall(t, h, "linkedin_create_comment", map[string]any{
		"actor":    "urn:li:person:abc123",
		"post_urn": "urn:li:ugcPost:555",
		"message":  "Concordo com @[Alice Silva](urn:li:person:abc123)!",
	})
	if isErr || !strings.Contains(body, `"comment_id":"urn:li:comment:999"`) {
		t.Fatalf("create_comment failed: isErr=%v body=%s", isErr, body)
	}
	for _, want := range []string{"Alice Silva", "Launch update", "Mentions (will be notified):"} {
		if !strings.Contains(prev, want) {
			t.Errorf("create_comment preview missing %q: %s", want, prev)
		}
	}

	// delete_post
	isErr, body, prev = confirmAndCall(t, h, "linkedin_delete_post", map[string]any{"post_urn": "urn:li:ugcPost:555"})
	if isErr || !strings.Contains(body, `"status":"permanently_deleted"`) {
		t.Fatalf("delete_post failed: isErr=%v body=%s", isErr, body)
	}
	for _, want := range []string{"PERMANENTLY DELETE", "Launch update", "cannot be undone"} {
		if !strings.Contains(prev, want) {
			t.Errorf("delete_post preview missing %q: %s", want, prev)
		}
	}

	// delete_comment shows real comment text from LinkedIn API
	isErr, body, prev = confirmAndCall(t, h, "linkedin_delete_comment", map[string]any{
		"entity_urn": "urn:li:ugcPost:555",
		"comment_id": "cmt_1",
	})
	if isErr || !strings.Contains(body, `"status":"permanently_deleted"`) {
		t.Fatalf("delete_comment failed: isErr=%v body=%s", isErr, body)
	}
	for _, want := range []string{"PERMANENTLY DELETE", "Bob Costa", "Real comment from LinkedIn API"} {
		if !strings.Contains(prev, want) {
			t.Errorf("delete_comment preview missing %q: %s", want, prev)
		}
	}

	// 4) Character limits (runes, not bytes), org publishing role check, and delete_comment refusing unreadable comment.
	// 3000 accented characters ('á' = 2 bytes each -> 6000 bytes, 3000 runes) MUST pass!
	exact3000 := strings.Repeat("á", 3000)
	if errFlag, out := callTool(t, h, "linkedin_create_post", map[string]any{
		"author":     "urn:li:person:abc123",
		"commentary": exact3000,
	}); errFlag {
		t.Errorf("3000 accented characters should be allowed, got: %s", out)
	}
	// 3001 characters MUST be refused in Preview!
	if errFlag, out := callTool(t, h, "linkedin_create_post", map[string]any{
		"author":     "urn:li:person:abc123",
		"commentary": exact3000 + "x",
	}); !errFlag || !strings.Contains(out, sdkmcp.CodeInvalidArguments) {
		t.Errorf("3001 characters must be rejected in preview, got isErr=%v out=%s", errFlag, out)
	}
	// 1251 characters in comment MUST be refused in Preview!
	if errFlag, out := callTool(t, h, "linkedin_create_comment", map[string]any{
		"actor":    "urn:li:person:abc123",
		"post_urn": "urn:li:ugcPost:555",
		"message":  strings.Repeat("é", 1251),
	}); !errFlag || !strings.Contains(out, sdkmcp.CodeInvalidArguments) {
		t.Errorf("1251 characters comment must be rejected in preview, got isErr=%v out=%s", errFlag, out)
	}
	// Organization with ANALYST role (not publishing role) MUST be refused!
	if errFlag, out := callTool(t, h, "linkedin_create_post", map[string]any{
		"author":     "urn:li:organization:99002",
		"commentary": "Should fail for analyst role",
	}); !errFlag || !strings.Contains(out, sdkmcp.CodePermissionDenied) {
		t.Errorf("ANALYST org role must be rejected with permission_denied, got isErr=%v out=%s", errFlag, out)
	}
	// delete_comment when API cannot return the real comment MUST be refused!
	srv.mu.Lock()
	srv.omitComments = true
	srv.mu.Unlock()
	if errFlag, out := callTool(t, h, "linkedin_delete_comment", map[string]any{
		"entity_urn": "urn:li:ugcPost:555",
		"comment_id": "cmt_1",
	}); !errFlag || !strings.Contains(out, sdkmcp.CodeNotFound) {
		t.Errorf("delete_comment must refuse when API cannot read real comment, got isErr=%v out=%s", errFlag, out)
	}
	srv.mu.Lock()
	srv.omitComments = false
	srv.mu.Unlock()

	// Account without label omits "()".
	sNoLabel := newFullServer(t, srv, "")
	hNoLabel, err := mcptest.NewHarness(context.Background(), sNoLabel)
	if err != nil {
		t.Fatalf("NewHarness no label: %v", err)
	}
	defer func() { _ = hNoLabel.Close() }()
	isErr, noLabelPrev := callTool(t, hNoLabel, "linkedin_create_post", map[string]any{
		"author":     "urn:li:person:abc123",
		"commentary": "No label check",
	})
	if isErr || strings.Contains(noLabelPrev, `()`) {
		t.Errorf("account without label must omit (): isErr=%v prev=%s", isErr, noLabelPrev)
	}

	// 5) AssertRejectsChangedPreview & AssertElicitationShowsFullPreview in BOTH publish and permanent_delete.
	srv.resetSlugs()
	mcptest.AssertRejectsChangedPreview(context.Background(), t, newFullServer(t, srv, "LinkedIn Pessoal"), mcptest.ChangedPreviewConfig{
		Tool: "linkedin_create_post",
		Arguments: map[string]any{
			"author":     "urn:li:person:abc123",
			"commentary": "Changed preview check",
		},
		Mutate: func() {
			srv.mu.Lock()
			srv.profileNameOverride = "Alice Renamed"
			srv.mu.Unlock()
		},
		VerifyNotExecuted: func() {
			for _, sl := range srv.slugs() {
				if sl == "LINKEDIN_CREATE_LINKED_IN_POST" {
					t.Error("LINKEDIN_CREATE_LINKED_IN_POST must not execute after preview_changed")
				}
			}
		},
	})
	srv.mu.Lock()
	srv.profileNameOverride = ""
	srv.mu.Unlock()

	srv.resetSlugs()
	mcptest.AssertRejectsChangedPreview(context.Background(), t, newFullServer(t, srv, "LinkedIn Pessoal"), mcptest.ChangedPreviewConfig{
		Tool:      "linkedin_delete_post",
		Arguments: map[string]any{"post_urn": "urn:li:ugcPost:555"},
		Mutate: func() {
			srv.mu.Lock()
			srv.postCommentaryOverride = "Post edited concurrently"
			srv.mu.Unlock()
		},
		VerifyNotExecuted: func() {
			for _, sl := range srv.slugs() {
				if sl == "LINKEDIN_DELETE_POST" {
					t.Error("LINKEDIN_DELETE_POST must not execute after preview_changed")
				}
			}
		},
	})
	srv.mu.Lock()
	srv.postCommentaryOverride = ""
	srv.mu.Unlock()

	mcptest.AssertElicitationShowsFullPreview(context.Background(), t, newFullServer(t, srv, "LinkedIn Pessoal"), mcptest.FullElicitationConfig{
		Tool: "linkedin_create_post",
		Arguments: map[string]any{
			"author":     "urn:li:person:abc123",
			"commentary": "Full elicitation post body",
		},
		ExpectedSubstrings: []string{"Alice Silva", "publicly visible", "Full elicitation post body"},
	})

	mcptest.AssertElicitationShowsFullPreview(context.Background(), t, newFullServer(t, srv, "LinkedIn Pessoal"), mcptest.FullElicitationConfig{
		Tool: "linkedin_delete_comment",
		Arguments: map[string]any{
			"entity_urn": "urn:li:ugcPost:555",
			"comment_id": "cmt_1",
		},
		ExpectedSubstrings: []string{"PERMANENTLY DELETE", "Bob Costa", "Real comment from LinkedIn API"},
	})

	// 6) successful:false, HTTP 500 uncertain_outcome without retry, and unconfirmed delete -> uncertain_outcome.
	srv.setFailNext("LINKEDIN_CREATE_LINKED_IN_POST", http.StatusOK, `{"log_id":"l1","successful":false,"error":"Duplicate post"}`)
	isErr, body, _ = confirmAndCall(t, h, "linkedin_create_post", map[string]any{
		"author":     "urn:li:person:abc123",
		"commentary": "Check successful:false",
	})
	if !isErr || !strings.Contains(body, sdkmcp.CodeUpstreamRejected) {
		t.Errorf("expected upstream_rejected on successful:false, got isErr=%v body=%s", isErr, body)
	}

	srv.resetSlugs()
	srv.setFailNext("LINKEDIN_CREATE_LINKED_IN_POST", http.StatusInternalServerError, `{"error":{"message":"timeout"}}`)
	isErr, body, _ = confirmAndCall(t, h, "linkedin_create_post", map[string]any{
		"author":     "urn:li:person:abc123",
		"commentary": "Check 500 uncertain_outcome",
	})
	if !isErr || !strings.Contains(body, sdkmcp.CodeUncertainOutcome) || strings.Contains(body, `"retryable":true`) {
		t.Errorf("expected non-retryable uncertain_outcome on 500, got isErr=%v body=%s", isErr, body)
	}
	pubCalls := 0
	for _, sl := range srv.slugs() {
		if sl == "LINKEDIN_CREATE_LINKED_IN_POST" {
			pubCalls++
		}
	}
	if pubCalls != 1 {
		t.Errorf("LINKEDIN_CREATE_LINKED_IN_POST must execute once without retry, got %d", pubCalls)
	}

	// Empty data {} with Composio successful:true is valid confirmation for delete.
	srv.setCustomResponse("LINKEDIN_DELETE_POST", `{}`)
	isErr, body, _ = confirmAndCall(t, h, "linkedin_delete_post", map[string]any{"post_urn": "urn:li:ugcPost:555"})
	srv.setCustomResponse("LINKEDIN_DELETE_POST", "")
	if isErr || !strings.Contains(body, "permanently_deleted") {
		t.Errorf("expected empty data with successful:true to confirm delete_post, got isErr=%v body=%s", isErr, body)
	}

	// Explicit deleted:false -> uncertain_outcome.
	srv.setCustomResponse("LINKEDIN_DELETE_COMMENT", `{"deleted":false}`)
	isErr, body, _ = confirmAndCall(t, h, "linkedin_delete_comment", map[string]any{"entity_urn": "urn:li:ugcPost:555", "comment_id": "cmt_1"})
	srv.setCustomResponse("LINKEDIN_DELETE_COMMENT", "")
	if !isErr || !strings.Contains(body, sdkmcp.CodeUncertainOutcome) {
		t.Errorf("expected uncertain_outcome on deleted:false response, got isErr=%v body=%s", isErr, body)
	}
}

// TestCreatePostLittleTextWarningAndVisibility verifies R10:
//   - create_post warns about unescaped LinkedIn little text reserved
//     characters without altering the text sent to the API and without
//     claiming whether Composio escapes them;
//   - escaped text and plain text produce no little text warning;
//   - create_article_share and create_comment do not apply the little text rule;
//   - visibility warnings match PUBLIC, CONNECTIONS, and LOGGED_IN.
func TestCreatePostLittleTextWarningAndVisibility(t *testing.T) {
	t.Parallel()
	srv := newFakeLinkedInServer()
	defer srv.Close()
	h := newFullHarness(t, srv)

	// 1) create_post with all 15 unescaped reserved characters + trailing backslash:
	// preview warns with each character and sends the exact unaltered text on confirmation.
	rawText := `Teste | { } @ [ ] ( ) < > # \a * _ ~ fim\`
	isErr, body, prev := confirmAndCall(t, h, "linkedin_create_post", map[string]any{
		"author":     "urn:li:person:abc123",
		"commentary": rawText,
		"visibility": "PUBLIC",
	})
	if isErr || !strings.Contains(body, `"post_urn":"urn:li:ugcPost:777"`) {
		t.Fatalf("create_post with reserved chars failed: isErr=%v body=%s", isErr, body)
	}
	var prevEnv struct {
		Preview struct {
			Summary string `json:"summary"`
		} `json:"preview"`
	}
	if err := json.Unmarshal([]byte(prev), &prevEnv); err != nil {
		t.Fatalf("unmarshal preview JSON: %v", err)
	}
	summary := prevEnv.Preview.Summary
	if !strings.Contains(summary, "little text reserved characters (| { } @ [ ] ( ) < > # \\ * _ ~)") {
		t.Fatalf("expected little text warning with all 15 reserved characters, got:\n%s", summary)
	}
	if !strings.Contains(summary, "LinkedIn may treat them as formatting") || !strings.Contains(summary, "sent as written") {
		t.Errorf("little text warning missing formatting/unchanged notice:\n%s", summary)
	}
	if strings.Contains(strings.ToLower(summary), "composio escapes") || strings.Contains(strings.ToLower(summary), "composio does not escape") {
		t.Errorf("little text warning must not claim whether Composio escapes:\n%s", summary)
	}
	if sentArgs := srv.lastArguments("LINKEDIN_CREATE_LINKED_IN_POST"); sentArgs["commentary"] != rawText {
		t.Errorf("MCP server altered commentary: got %q, want %q", sentArgs["commentary"], rawText)
	}

	// 2) Already-escaped text produces no little text warning.
	escapedText := `Preço \(R$ 100\) \* 2 \| \#promo \@equipe \[ok\] \{sim\} \<tag\> \_sub\_ \~til\~ C:\\go`
	isErr, escapedPrev := callTool(t, h, "linkedin_create_post", map[string]any{
		"author":     "urn:li:person:abc123",
		"commentary": escapedText,
		"visibility": "PUBLIC",
	})
	if isErr {
		t.Fatalf("create_post escaped preview failed: %s", escapedPrev)
	}
	if strings.Contains(escapedPrev, "little text reserved characters") {
		t.Errorf("escaped text must not trigger little text warning: %s", escapedPrev)
	}

	// 3) Visibility warnings follow PUBLIC, CONNECTIONS, and LOGGED_IN.
	visCases := []struct {
		visibility string
		want       string
		forbid     string
	}{
		{
			visibility: "PUBLIC",
			want:       "publicly visible to external people on LinkedIn (visibility: PUBLIC)",
			forbid:     "LinkedIn connections",
		},
		{
			visibility: "CONNECTIONS",
			want:       "visible to your LinkedIn connections (visibility: CONNECTIONS)",
			forbid:     "publicly visible",
		},
		{
			visibility: "LOGGED_IN",
			want:       "visible to all signed-in LinkedIn members (visibility: LOGGED_IN)",
			forbid:     "publicly visible",
		},
	}
	for _, tc := range visCases {
		visErr, visPrev := callTool(t, h, "linkedin_create_post", map[string]any{
			"author":     "urn:li:person:abc123",
			"commentary": "Atualizacao simples sem caracteres reservados.",
			"visibility": tc.visibility,
		})
		if visErr {
			t.Fatalf("create_post visibility=%s preview failed: %s", tc.visibility, visPrev)
		}
		if !strings.Contains(visPrev, tc.want) {
			t.Errorf("visibility=%s preview missing %q: %s", tc.visibility, tc.want, visPrev)
		}
		if strings.Contains(visPrev, tc.forbid) {
			t.Errorf("visibility=%s preview must not contain %q: %s", tc.visibility, tc.forbid, visPrev)
		}
		if strings.Contains(visPrev, "little text reserved characters") {
			t.Errorf("plain text must not trigger little text warning: %s", visPrev)
		}
	}

	// Failure case: invalid visibility is rejected in preview.
	if errFlag, out := callTool(t, h, "linkedin_create_post", map[string]any{
		"author":     "urn:li:person:abc123",
		"commentary": "Teste visibilidade invalida",
		"visibility": "FRIENDS_ONLY",
	}); !errFlag || !strings.Contains(out, sdkmcp.CodeInvalidArguments) {
		t.Errorf("invalid visibility must fail with invalid_arguments, got isErr=%v out=%s", errFlag, out)
	}

	// 4) create_article_share: visibility warning follows CONNECTIONS vs PUBLIC, and NO little text warning.
	isErr, artPrev := callTool(t, h, "linkedin_create_article_share", map[string]any{
		"author":     "urn:li:person:abc123",
		"url":        "https://promovaweb.com/go",
		"commentary": "Artigo com *asteriscos* e [colchetes] e #hashtag",
		"visibility": "CONNECTIONS",
	})
	if isErr {
		t.Fatalf("create_article_share CONNECTIONS preview failed: %s", artPrev)
	}
	if !strings.Contains(artPrev, "visible to your LinkedIn connections (visibility: CONNECTIONS)") {
		t.Errorf("create_article_share CONNECTIONS preview missing connections warning: %s", artPrev)
	}
	if strings.Contains(artPrev, "publicly visible") {
		t.Errorf("create_article_share CONNECTIONS preview must not say publicly visible: %s", artPrev)
	}
	if strings.Contains(artPrev, "little text reserved characters") {
		t.Errorf("create_article_share must not apply little text warning: %s", artPrev)
	}

	// 5) create_comment: NO little text warning even with reserved characters.
	isErr, cmtPrev := callTool(t, h, "linkedin_create_comment", map[string]any{
		"actor":    "urn:li:person:abc123",
		"post_urn": "urn:li:ugcPost:555",
		"message":  "Comentario com *asteriscos* (parenteses) [colchetes] #tag",
	})
	if isErr {
		t.Fatalf("create_comment preview failed: %s", cmtPrev)
	}
	if strings.Contains(cmtPrev, "little text reserved characters") {
		t.Errorf("create_comment must not apply little text warning: %s", cmtPrev)
	}
}
