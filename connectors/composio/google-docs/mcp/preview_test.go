package docsmcp_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	docsmcp "github.com/promovaweb/go-sdk/connectors/composio/google-docs/mcp"
)

// newFullServer builds an *sdkmcp.Server with write, overwrite, and delete
// groups enabled and full permissions for testing guarded mutations.
func newFullServer(t *testing.T, srv *fakeDocsServer, mcpOpts ...sdkmcp.Option) *sdkmcp.Server {
	t.Helper()
	reg := docsmcp.NewAccountRegistry(docsmcp.WithCustomHosts())
	if err := reg.Register("local", docsmcp.Account{
		Alias:              "work",
		Label:              "Work Docs",
		APIKey:             composio.NewSecret("test-composio-key-123456"),
		UserID:             "user_alice",
		ConnectedAccountID: "ca_alice_docs",
		BaseURL:            srv.URL(),
	}); err != nil {
		t.Fatalf("Register failed: %v", err)
	}
	baseOpts := []sdkmcp.Option{
		sdkmcp.WithPermissions(sdkmcp.Permissions{Read: true, Write: true, Delete: true}),
		sdkmcp.WithGroups("accounts", "documents", "drive", "sheets", "write", "overwrite", "delete"),
	}
	baseOpts = append(baseOpts, mcpOpts...)
	s, err := docsmcp.NewServer(reg, baseOpts, docsmcp.WithCustomHosts(), docsmcp.WithOverwrite(), docsmcp.WithDelete())
	if err != nil {
		t.Fatalf("NewServer failed: %v", err)
	}
	return s
}

// newFullHarness builds a harness with write, overwrite, and delete groups
// enabled and full permissions for testing guarded mutations.
func newFullHarness(t *testing.T, srv *fakeDocsServer, mcpOpts ...sdkmcp.Option) *mcptest.Harness {
	t.Helper()
	s := newFullServer(t, srv, mcpOpts...)
	h, err := mcptest.NewHarness(context.Background(), s)
	if err != nil {
		t.Fatalf("NewHarness failed: %v", err)
	}
	t.Cleanup(func() { _ = h.Close() })
	return h
}

// confirmAndCall calls name once to obtain a confirm_token and then confirms it.
func confirmAndCall(t *testing.T, h *mcptest.Harness, name string, args map[string]any) (bool, string) {
	t.Helper()
	isErr, first := callTool(t, h, name, args)
	if isErr {
		t.Fatalf("preview for %s returned error: %s", name, first)
	}
	var env struct {
		ConfirmToken string `json:"confirm_token"`
	}
	if err := json.Unmarshal([]byte(first), &env); err != nil || env.ConfirmToken == "" {
		t.Fatalf("expected confirm_token from %s, got: %s", name, first)
	}
	confirmed := make(map[string]any, len(args)+1)
	for k, v := range args {
		confirmed[k] = v
	}
	confirmed["confirm_token"] = env.ConfirmToken
	return callTool(t, h, name, confirmed)
}

// TestAllWriteOverwriteDeletePreviewsCoverInputSchema proves that every
// guarded tool in write, overwrite, and delete surfaces every InputSchema
// property in its confirmation preview with mutation-sensitive values.
func TestAllWriteOverwriteDeletePreviewsCoverInputSchema(t *testing.T) {
	t.Parallel()
	srv := newFakeDocsServer()
	defer srv.Close()

	reg := docsmcp.NewAccountRegistry(docsmcp.WithCustomHosts())
	if err := reg.Register("local", docsmcp.Account{
		Alias:              "work",
		Label:              "Work Docs",
		APIKey:             composio.NewSecret("test-composio-key-123456"),
		UserID:             "user_alice",
		ConnectedAccountID: "ca_alice_docs",
		BaseURL:            srv.URL(),
	}); err != nil {
		t.Fatalf("Register failed: %v", err)
	}

	mod := docsmcp.Module(reg, docsmcp.WithCustomHosts(), docsmcp.WithOverwrite(), docsmcp.WithDelete())
	mcptest.AssertPreviewCoversInputSchema(context.Background(), t, mod, mcptest.PreviewCoverageConfig{
		Variants: map[string][]mcptest.PreviewVariant{
			"create_document": {{
				Account: "work",
				Arguments: map[string]any{
					"title":       "Launch Plan",
					"text":        "# Launch\nDetails",
					"is_markdown": true,
				},
				AlternateArguments: map[string]any{"title": "Other Plan"},
				Expect: map[string]string{
					"title":       "Launch Plan",
					"text":        "> # Launch\n> Details",
					"is_markdown": "Format: markdown",
				},
			}},
			"copy_document": {{
				Account: "work",
				Arguments: map[string]any{
					"document_id":           "doc_1",
					"title":                 "Copy of Launch Plan",
					"include_shared_drives": true,
				},
				AlternateArguments: map[string]any{"title": "Another Copy"},
				Expect: map[string]string{
					"document_id":           "doc_1",
					"title":                 "Copy of Launch Plan",
					"include_shared_drives": "Include shared drives: true",
				},
			}},
			"append_text": {{
				Account: "work",
				Arguments: map[string]any{
					"document_id": "doc_1",
					"text":        "Appended paragraph",
					"tab_id":      "t.0",
					"segment_id":  "kix.hdr1",
				},
				AlternateArguments: map[string]any{"text": "Different paragraph"},
				Expect: map[string]string{
					"document_id": "doc_1",
					"text":        "Appended paragraph",
					"tab_id":      "t.0",
					"segment_id":  "kix.hdr1",
				},
			}},
			"insert_text": {{
				Account: "work",
				Arguments: map[string]any{
					"document_id":     "doc_1",
					"text":            "Inserted note",
					"insertion_index": 5,
					"tab_id":          "t.0",
					"segment_id":      "kix.hdr1",
				},
				AlternateArguments: map[string]any{"insertion_index": 9},
				Expect: map[string]string{
					"document_id":     "doc_1",
					"text":            "Inserted note",
					"insertion_index": "Insertion index: 5",
					"tab_id":          "t.0",
					"segment_id":      "kix.hdr1",
				},
			}},
			"replace_all_text": {{
				Account: "work",
				Arguments: map[string]any{
					"document_id":     "doc_1",
					"find_text":       "world",
					"replace_text":    "NEW_WORD",
					"match_case":      true,
					"search_by_regex": true,
					"tab_ids":         []any{"t.0"},
				},
				AlternateArguments: map[string]any{"replace_text": "ALT_WORD", "find_text": "Hello"},
				Expect: map[string]string{
					"document_id":     "doc_1",
					"find_text":       "> world",
					"replace_text":    "NEW_WORD",
					"match_case":      "Match case: true",
					"search_by_regex": "Regex: true",
					"tab_ids":         "t.0",
				},
			}},
			"create_tab": {{
				Account: "work",
				Arguments: map[string]any{
					"document_id": "doc_1",
					"title":       "Budget Tab",
					"index":       1,
				},
				AlternateArguments: map[string]any{"title": "Roadmap Tab"},
				Expect: map[string]string{
					"document_id": "doc_1",
					"title":       "Budget Tab",
					"index":       "Tab index: 1",
				},
			}},
			"update_document_markdown": {{
				Account: "work",
				Arguments: map[string]any{
					"document_id":       "doc_1",
					"new_markdown_text": "# Replaced\nFull new body",
					"tab_id":            "t.0",
				},
				AlternateArguments: map[string]any{"new_markdown_text": "# Other body"},
				Expect: map[string]string{
					"document_id":       "doc_1",
					"new_markdown_text": "> # Replaced\n> Full new body",
					"tab_id":            "t.0",
				},
			}},
			"delete_content_range": {{
				Account: "work",
				Arguments: map[string]any{
					"document_id": "doc_1",
					"start_index": 2,
					"end_index":   10,
					"tab_id":      "t.0",
					"segment_id":  "kix.hdr1",
				},
				AlternateArguments: map[string]any{"end_index": 15},
				Expect: map[string]string{
					"document_id": "doc_1",
					"start_index": "start_index=2",
					"end_index":   "end_index=10",
					"tab_id":      "t.0",
					"segment_id":  "kix.hdr1",
				},
			}},
			"delete_tab": {{
				Account: "work",
				Arguments: map[string]any{
					"document_id": "doc_1",
					"tab_id":      "t.0",
				},
				Expect: map[string]string{
					"document_id": "doc_1",
					"tab_id":      "t.0",
				},
			}},
			"delete_header": {{
				Account: "work",
				Arguments: map[string]any{
					"document_id": "doc_1",
					"header_id":   "kix.hdr1",
					"tab_id":      "t.0",
				},
				Expect: map[string]string{
					"document_id": "doc_1",
					"header_id":   "kix.hdr1",
					"tab_id":      "t.0",
				},
			}},
			"delete_footer": {{
				Account: "work",
				Arguments: map[string]any{
					"document_id": "doc_1",
					"footer_id":   "kix.ftr1",
					"tab_id":      "t.0",
				},
				Expect: map[string]string{
					"document_id": "doc_1",
					"footer_id":   "kix.ftr1",
					"tab_id":      "t.0",
				},
			}},
		},
	})
}

// TestRejectsChangedPreviewAndElicitationAllGroups verifies both
// AssertRejectsChangedPreview and AssertElicitationShowsFullPreview across all
// three mutation groups: write, overwrite, and delete.
func TestRejectsChangedPreviewAndElicitationAllGroups(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name      string
		tool      string
		writeSlug string
		args      map[string]any
		mutate    func(*fakeDocsServer)
		mustShow  []string
	}{
		{
			name:      "write_replace_all_text",
			tool:      "gdocs_replace_all_text",
			writeSlug: "GOOGLEDOCS_REPLACE_ALL_TEXT",
			args: map[string]any{
				"document_id":  "doc_1",
				"find_text":    "Hello",
				"replace_text": "Hi",
			},
			mutate: func(s *fakeDocsServer) {
				s.mu.Lock()
				s.docTitleOverride = "Title Changed Mid-Flight"
				s.mu.Unlock()
			},
			mustShow: []string{"Project Plan", "Alice <alice@example.com>", "Hello", "Hi", "WARNING: This document is shared"},
		},
		{
			name:      "overwrite_update_document_markdown",
			tool:      "gdocs_update_document_markdown",
			writeSlug: "GOOGLEDOCS_UPDATE_DOCUMENT_MARKDOWN",
			args: map[string]any{
				"document_id":       "doc_1",
				"new_markdown_text": "# New Full Body",
			},
			mutate: func(s *fakeDocsServer) {
				s.mu.Lock()
				s.docBodyOverride = "Body edited by someone else before confirmation"
				s.mu.Unlock()
			},
			mustShow: []string{"Project Plan", "Alice <alice@example.com>", "Hello world", "# New Full Body", "WARNING: This document is shared"},
		},
		{
			name:      "delete_tab",
			tool:      "gdocs_delete_tab",
			writeSlug: "GOOGLEDOCS_DELETE_TAB",
			args: map[string]any{
				"document_id": "doc_1",
				"tab_id":      "t.0",
			},
			mutate: func(s *fakeDocsServer) {
				s.mu.Lock()
				s.docTitleOverride = "Renamed Before Delete"
				s.mu.Unlock()
			},
			mustShow: []string{"Project Plan", "Main Tab", "Nested Appendix", "Hello world", "Alice <alice@example.com>"},
		},
	}

	assertNotExecuted := func(t *testing.T, srv *fakeDocsServer, slug string) {
		t.Helper()
		for _, executed := range srv.slugs() {
			if executed == slug {
				t.Fatalf("expected %s NOT to execute", slug)
			}
		}
	}

	for _, tc := range cases {
		t.Run(tc.name+"_rejects_changed_preview", func(t *testing.T) {
			t.Parallel()
			srv := newFakeDocsServer()
			defer srv.Close()
			s := newFullServer(t, srv)
			mcptest.AssertRejectsChangedPreview(context.Background(), t, s, mcptest.ChangedPreviewConfig{
				Tool:              tc.tool,
				Arguments:         tc.args,
				Mutate:            func() { tc.mutate(srv) },
				VerifyNotExecuted: func() { assertNotExecuted(t, srv, tc.writeSlug) },
			})
		})

		t.Run(tc.name+"_elicitation_full_preview", func(t *testing.T) {
			t.Parallel()
			srv := newFakeDocsServer()
			defer srv.Close()
			s := newFullServer(t, srv)
			mcptest.AssertElicitationShowsFullPreview(context.Background(), t, s, mcptest.FullElicitationConfig{
				Tool:               tc.tool,
				Arguments:          tc.args,
				ExpectedSubstrings: tc.mustShow,
				VerifyNotExecuted:  func() { assertNotExecuted(t, srv, tc.writeSlug) },
			})
		})
	}
}

// TestIsolatedGroupsDisabledByDefault verifies that overwrite and delete tools
// are not registered unless WithOverwrite() and WithDelete() are passed.
func TestIsolatedGroupsDisabledByDefault(t *testing.T) {
	t.Parallel()
	srv := newFakeDocsServer()
	defer srv.Close()

	reg := docsmcp.NewAccountRegistry(docsmcp.WithCustomHosts())
	if err := reg.Register("local", docsmcp.Account{
		Alias:              "work",
		APIKey:             composio.NewSecret("k"),
		UserID:             "user_alice",
		ConnectedAccountID: "ca_alice_docs",
		BaseURL:            srv.URL(),
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}
	s, err := docsmcp.NewServer(reg, []sdkmcp.Option{
		sdkmcp.WithPermissions(sdkmcp.Permissions{Read: true, Write: true, Delete: true}),
		sdkmcp.WithAllGroups(),
	}, docsmcp.WithCustomHosts())
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	h, err := mcptest.NewHarness(context.Background(), s)
	if err != nil {
		t.Fatalf("NewHarness: %v", err)
	}
	t.Cleanup(func() { _ = h.Close() })

	tools, err := h.ListTools(context.Background())
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}
	for _, tl := range tools {
		if tl.Name == "gdocs_update_document_markdown" || strings.HasPrefix(tl.Name, "gdocs_delete_") {
			t.Fatalf("isolated tool %q must not be registered without opt-in option", tl.Name)
		}
	}
}

// TestWriteOverwriteDeleteExecutionAndSafety verifies full execution of every
// mutation tool, successful:false rejection, non-retryable uncertain_outcome on
// 5xx or missing/mismatched returned ID, and invalid argument rejection at preview.
func TestWriteOverwriteDeleteExecutionAndSafety(t *testing.T) {
	t.Parallel()
	srv := newFakeDocsServer()
	defer srv.Close()
	h := newFullHarness(t, srv)

	// Happy path executions across all 11 tools.
	happyCalls := []struct {
		tool string
		args map[string]any
	}{
		{"gdocs_create_document", map[string]any{"title": "Doc Plain", "text": "Hello"}},
		{"gdocs_create_document", map[string]any{"title": "Doc MD", "text": "# Hi", "is_markdown": true}},
		{"gdocs_copy_document", map[string]any{"document_id": "doc_1", "title": "Copy 1"}},
		{"gdocs_append_text", map[string]any{"document_id": "doc_1", "text": "More text"}},
		{"gdocs_insert_text", map[string]any{"document_id": "doc_1", "text": "At 1", "insertion_index": 1}},
		{"gdocs_replace_all_text", map[string]any{"document_id": "doc_1", "find_text": "a", "replace_text": "b"}},
		{"gdocs_create_tab", map[string]any{"document_id": "doc_1", "title": "Tab Two", "index": 1}},
		{"gdocs_update_document_markdown", map[string]any{"document_id": "doc_1", "new_markdown_text": "# New"}},
		{"gdocs_delete_content_range", map[string]any{"document_id": "doc_1", "start_index": 1, "end_index": 5, "tab_id": "t.0", "segment_id": "kix.hdr1"}},
		{"gdocs_delete_tab", map[string]any{"document_id": "doc_1", "tab_id": "t.0"}},
		{"gdocs_delete_header", map[string]any{"document_id": "doc_1", "header_id": "kix.hdr1"}},
		{"gdocs_delete_footer", map[string]any{"document_id": "doc_1", "footer_id": "kix.ftr1"}},
	}
	for _, tc := range happyCalls {
		isErr, text := confirmAndCall(t, h, tc.tool, tc.args)
		if isErr {
			t.Fatalf("%s failed unexpectedly: %s", tc.tool, text)
		}
	}

	// Invalid arguments rejected at preview (zero mutation calls).
	srv.resetSlugs()
	invalidPreviews := []struct {
		tool string
		args map[string]any
		want string
	}{
		{"gdocs_create_document", map[string]any{"title": "Line1\nLine2"}, "invalid_argument"},
		{"gdocs_insert_text", map[string]any{"document_id": "doc_1", "text": "x", "insertion_index": 0}, "invalid_argument"},
		{"gdocs_delete_content_range", map[string]any{"document_id": "doc_1", "start_index": 5, "end_index": 5}, "invalid_argument"},
		{"gdocs_delete_tab", map[string]any{"document_id": "doc_1", "tab_id": "t.nonexistent"}, "not_found"},
		{"gdocs_delete_header", map[string]any{"document_id": "doc_1", "header_id": "kix.missing"}, "not_found"},
		{"gdocs_delete_footer", map[string]any{"document_id": "doc_1", "footer_id": "kix.missing"}, "not_found"},
	}
	for _, tc := range invalidPreviews {
		errText := callError(t, h, tc.tool, tc.args)
		if !strings.Contains(errText, tc.want) {
			t.Errorf("%s expected %q, got: %s", tc.tool, tc.want, errText)
		}
	}

	// successful:false is an error.
	srv.setFailNext("GOOGLEDOCS_CREATE_DOCUMENT", 200, `{"log_id":"l1","successful":false,"error":"permission denied by policy"}`)
	isErr, errText := confirmAndCall(t, h, "gdocs_create_document", map[string]any{"title": "Will Fail"})
	if !isErr || !strings.Contains(errText, "upstream_rejected") {
		t.Fatalf("expected upstream_rejected on successful:false, got isErr=%v text=%s", isErr, errText)
	}

	// HTTP 500 on write -> uncertain_outcome, retryable=false, executed only once (no retry).
	srv.resetSlugs()
	srv.setFailNext("GOOGLEDOCS_CREATE_DOCUMENT", 500, `{"error":{"message":"internal"}}`)
	isErr, errText = confirmAndCall(t, h, "gdocs_create_document", map[string]any{"title": "Uncertain"})
	if !isErr || !strings.Contains(errText, "uncertain_outcome") || strings.Contains(errText, `"retryable":true`) {
		t.Fatalf("expected non-retryable uncertain_outcome on 500, got isErr=%v text=%s", isErr, errText)
	}
	createCalls := 0
	for _, s := range srv.slugs() {
		if s == "GOOGLEDOCS_CREATE_DOCUMENT" {
			createCalls++
		}
	}
	if createCalls != 1 {
		t.Fatalf("write must not retry automatically; expected 1 call, got %d", createCalls)
	}

	// Missing or mismatched returned ID on write -> uncertain_outcome.
	srv.setCustomResponse("GOOGLEDOCS_CREATE_DOCUMENT", `{}`)
	isErr, errText = confirmAndCall(t, h, "gdocs_create_document", map[string]any{"title": "No ID"})
	if !isErr || !strings.Contains(errText, "uncertain_outcome") {
		t.Fatalf("expected uncertain_outcome on empty created ID, got isErr=%v text=%s", isErr, errText)
	}
	srv.setCustomResponse("GOOGLEDOCS_CREATE_DOCUMENT", "")

	srv.setCustomResponse("GOOGLEDOCS_INSERT_TEXT_ACTION", `{"documentId":"doc_wrong"}`)
	isErr, errText = confirmAndCall(t, h, "gdocs_append_text", map[string]any{"document_id": "doc_1", "text": "x"})
	if !isErr || !strings.Contains(errText, "uncertain_outcome") {
		t.Fatalf("expected uncertain_outcome on mismatched write ID, got isErr=%v text=%s", isErr, errText)
	}
	srv.setCustomResponse("GOOGLEDOCS_INSERT_TEXT_ACTION", "")
}
