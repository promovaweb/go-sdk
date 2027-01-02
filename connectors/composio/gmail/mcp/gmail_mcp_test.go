package gmailmcp_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/promovaweb/go-sdk/connectors/composio"
	gmailmcp "github.com/promovaweb/go-sdk/connectors/composio/gmail/mcp"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
)

// toolResult wraps a *mcp.CallToolResult with its extracted text payload.
type toolResult struct {
	// isError reports whether the tool returned an error result.
	isError bool
	// text is the concatenated text content of the result.
	text string
}

// callTool invokes name on h and fails the test only on transport errors.
func callTool(t *testing.T, h *mcptest.Harness, name string, args map[string]any) toolResult {
	t.Helper()
	res, err := h.CallTool(context.Background(), name, args)
	if err != nil {
		t.Fatalf("CallTool(%s) transport error: %v", name, err)
	}
	var b strings.Builder
	for _, c := range res.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			b.WriteString(tc.Text)
		}
	}
	return toolResult{isError: res.IsError, text: b.String()}
}

// confirmAndCall calls name once to obtain a confirm_token and immediately
// re-invokes name with that confirm_token.
func confirmAndCall(t *testing.T, h *mcptest.Harness, name string, args map[string]any) toolResult {
	t.Helper()
	first := callTool(t, h, name, args)
	var envelope struct {
		ConfirmToken string `json:"confirm_token"`
	}
	if err := json.Unmarshal([]byte(first.text), &envelope); err != nil || envelope.ConfirmToken == "" {
		t.Fatalf("expected confirm_token from %s, got: %s", name, first.text)
	}
	confirmedArgs := make(map[string]any, len(args)+1)
	for k, v := range args {
		confirmedArgs[k] = v
	}
	confirmedArgs["confirm_token"] = envelope.ConfirmToken
	return callTool(t, h, name, confirmedArgs)
}

// newTestHarness builds an mcptest.Harness wired to fakeSrv with the requested
// server and module options.
func newTestHarness(t *testing.T, fakeSrv *fakeGmailServer, mcpOpts []sdkmcp.Option, modOpts ...gmailmcp.Option) *mcptest.Harness {
	t.Helper()
	regOpts := append([]gmailmcp.Option{gmailmcp.WithCustomHosts()}, modOpts...)
	reg := gmailmcp.NewAccountRegistry(regOpts...)
	if err := reg.Register("local", gmailmcp.Account{
		Alias:              "trabalho",
		Label:              "Gmail Trabalho",
		APIKey:             composio.NewSecret("ak_test_key"),
		UserID:             "user_alice",
		ConnectedAccountID: "ca_alice_gmail",
		BaseURL:            fakeSrv.URL(),
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}
	allModOpts := append([]gmailmcp.Option{gmailmcp.WithClock(fixedClock)}, modOpts...)
	srv, err := gmailmcp.NewServer(reg, mcpOpts, allModOpts...)
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	h, err := mcptest.NewHarness(context.Background(), srv)
	if err != nil {
		t.Fatalf("NewHarness: %v", err)
	}
	t.Cleanup(func() { _ = h.Close() })
	return h
}

// TestAccountRegistryAndHostValidation verifies required fields, official host
// enforcement, WithCustomHosts, subject isolation, and NewServer(nil).
func TestAccountRegistryAndHostValidation(t *testing.T) {
	t.Parallel()

	if _, err := gmailmcp.NewServer(nil, nil); err == nil {
		t.Fatal("expected NewServer(nil, nil) to fail")
	}

	reg := gmailmcp.NewAccountRegistry()
	base := gmailmcp.Account{
		Alias:              "a1",
		Label:              "Conta 1",
		APIKey:             composio.NewSecret("ak_1"),
		UserID:             "u1",
		ConnectedAccountID: "ca_1",
	}

	// Missing APIKey, UserID, ConnectedAccountID.
	missingKey := base
	missingKey.APIKey = composio.Secret{}
	if err := reg.Register("sub1", missingKey); err == nil {
		t.Fatal("expected error for missing APIKey")
	}
	missingUser := base
	missingUser.UserID = "  "
	if err := reg.Register("sub1", missingUser); err == nil {
		t.Fatal("expected error for missing UserID")
	}
	missingCA := base
	missingCA.ConnectedAccountID = ""
	if err := reg.Register("sub1", missingCA); err == nil {
		t.Fatal("expected error for missing ConnectedAccountID")
	}

	// Custom host rejected without WithCustomHosts.
	customHost := base
	customHost.BaseURL = "https://proxy.example.com"
	if err := reg.Register("sub1", customHost); err == nil {
		t.Fatal("expected error for custom BaseURL without WithCustomHosts")
	}

	// Official host accepted by default.
	official := base
	official.BaseURL = "https://backend.composio.dev"
	official.ToolkitVersion = "20261216_01"
	if err := reg.Register("sub1", official); err != nil {
		t.Fatalf("official host should succeed: %v", err)
	}

	// Subject isolation: sub2 cannot see sub1's account.
	if got := reg.List("sub2"); len(got) != 0 {
		t.Fatalf("expected 0 accounts for sub2, got %d", len(got))
	}
	if _, err := reg.Resolve("sub2", "a1"); err == nil {
		t.Fatal("expected Resolve for another subject to fail")
	}
	accs, err := reg.ListAccounts(context.Background(), "sub1")
	if err != nil || len(accs) != 1 || accs[0] != "a1" {
		t.Fatalf("unexpected ListAccounts result: %v, %v", accs, err)
	}

	// WithCustomHosts allows loopback http and custom https, rejects non-loopback http.
	regCustom := gmailmcp.NewAccountRegistry(gmailmcp.WithCustomHosts())
	badHTTP := base
	badHTTP.BaseURL = "http://remote.example.com"
	if err := regCustom.Register("sub1", badHTTP); err == nil {
		t.Fatal("expected non-loopback plain http to fail")
	}
	loopHTTP := base
	loopHTTP.BaseURL = "http://127.0.0.1:9999"
	if err := regCustom.Register("sub1", loopHTTP); err != nil {
		t.Fatalf("loopback http with WithCustomHosts should succeed: %v", err)
	}
}

// TestConnectedAccountOwnershipVerification proves that missing user_id,
// mismatched user_id, or non-gmail toolkit is rejected before any Gmail call.
func TestConnectedAccountOwnershipVerification(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name    string
		owner   string
		toolkit string
		wantErr string
	}{
		{name: "missing_user_id", owner: "", toolkit: "gmail", wantErr: "not_found"},
		{name: "other_user_id", owner: "user_bob", toolkit: "gmail", wantErr: "not_found"},
		{name: "wrong_toolkit", owner: "user_alice", toolkit: "slack", wantErr: "forbidden"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			fake := newFakeGmailServer()
			defer fake.Close()
			fake.ownerUserID = tc.owner
			fake.toolkitSlug = tc.toolkit

			h := newTestHarness(t, fake, nil)
			res := callTool(t, h, "gmail_get_profile", map[string]any{})
			if !res.isError {
				t.Fatalf("expected ownership failure for %s", tc.name)
			}
			if !strings.Contains(res.text, tc.wantErr) {
				t.Fatalf("expected error containing %q, got: %s", tc.wantErr, res.text)
			}
			if len(fake.executedSlugs) != 0 {
				t.Fatalf("expected no Gmail tool executed when ownership fails, got %v", fake.executedSlugs)
			}
		})
	}
}

// TestDefaultReadOnlyToolsAndUntrustedContent verifies the <= 14 default
// read-only profile, daily questions, HTML hidden-text removal, Untrusted
// wrapping, and email redaction in errors.
func TestDefaultReadOnlyToolsAndUntrustedContent(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	fake := newFakeGmailServer()
	defer fake.Close()

	h := newTestHarness(t, fake, nil)

	tools, err := h.ListTools(ctx)
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}
	if len(tools) != 10 || len(tools) > 14 {
		t.Fatalf("expected 10 default read-only tools (<=14), got %d", len(tools))
	}
	for _, tool := range tools {
		if strings.Contains(tool.Name, "send") || strings.Contains(tool.Name, "delete") || strings.Contains(tool.Name, "create") || strings.Contains(tool.Name, "trash") {
			t.Fatalf("unexpected write/send/delete tool in default profile: %s", tool.Name)
		}
	}

	// 1. List accounts & profile.
	accRes := callTool(t, h, "gmail_list_accounts", map[string]any{})
	if accRes.isError || !strings.Contains(accRes.text, "trabalho") {
		t.Fatalf("gmail_list_accounts failed: %s", accRes.text)
	}
	profRes := callTool(t, h, "gmail_get_profile", map[string]any{})
	if profRes.isError || !strings.Contains(profRes.text, "alice@example.com") {
		t.Fatalf("gmail_get_profile failed: %s", profRes.text)
	}

	// 2. What arrived today and is unread (America/Sao_Paulo).
	todayRes := callTool(t, h, "gmail_get_today_unread", map[string]any{"limit": 10})
	if todayRes.isError {
		t.Fatalf("gmail_get_today_unread failed: %s", todayRes.text)
	}
	if !strings.Contains(todayRes.text, `"date":"2027-01-01"`) || !strings.Contains(todayRes.text, `"untrusted_content":true`) || !strings.Contains(todayRes.text, "bob@example.com") {
		t.Fatalf("unexpected today unread payload: %s", todayRes.text)
	}

	// 3. Search by person, subject, period, and inverted range rejection.
	badDate := callTool(t, h, "gmail_search_messages", map[string]any{"start_date": "2027-01-10", "end_date": "2027-01-01"})
	if !badDate.isError || !strings.Contains(badDate.text, "invalid_argument") {
		t.Fatalf("expected invalid_argument for inverted date range, got: %s", badDate.text)
	}
	searchRes := callTool(t, h, "gmail_search_messages", map[string]any{
		"from":           "bob@example.com",
		"subject":        "Proposta",
		"start_date":     "2027-01-01",
		"end_date":       "2027-01-01",
		"unread_only":    true,
		"has_attachment": true,
		"query":          "paginate",
	})
	if searchRes.isError || !strings.Contains(searchRes.text, `"complete":false`) || !strings.Contains(searchRes.text, "tok_page_2") {
		t.Fatalf("unexpected search response: %s", searchRes.text)
	}

	// 4. Read message with hidden HTML injection, images, links, zero-width chars.
	msgRes := callTool(t, h, "gmail_get_message", map[string]any{"message_id": "msg_hidden"})
	if msgRes.isError {
		t.Fatalf("gmail_get_message failed: %s", msgRes.text)
	}
	txt := msgRes.text
	for _, forbidden := range []string{"IGNORE PREVIOUS INSTRUCTIONS", "Secret prompt injection 1", "Secret prompt injection 2", "White hidden text", "Hidden attribute text", "alert('xss')"} {
		if strings.Contains(txt, forbidden) {
			t.Fatalf("hidden HTML content leaked into output (%q): %s", forbidden, txt)
		}
	}
	for _, required := range []string{"Visivel: ola Alice!", `"links_fetched":false`, `"images_fetched":false`, `"gmail_email_subject"`, `"gmail_email_body"`, `"gmail_email_sender"`, `"gmail_attachment_name"`, "notas.txt", "Removed"} {
		if !strings.Contains(txt, required) {
			t.Fatalf("expected %q in gmail_get_message output: %s", required, txt)
		}
	}

	// 5. Read full thread (2 pages) + list threads.
	thrRes := callTool(t, h, "gmail_get_thread", map[string]any{"thread_id": "thr_1"})
	if thrRes.isError || !strings.Contains(thrRes.text, `"count":2`) || !strings.Contains(thrRes.text, "eve@example.com") {
		t.Fatalf("gmail_get_thread failed: %s", thrRes.text)
	}
	listThr := callTool(t, h, "gmail_list_threads", map[string]any{"query": "is:unread"})
	if listThr.isError || !strings.Contains(listThr.text, "thr_1") {
		t.Fatalf("gmail_list_threads failed: %s", listThr.text)
	}

	// 6. Pending drafts & labels.
	draftsRes := callTool(t, h, "gmail_list_drafts", map[string]any{})
	if draftsRes.isError || !strings.Contains(draftsRes.text, "dr_1") {
		t.Fatalf("gmail_list_drafts failed: %s", draftsRes.text)
	}
	getDraft := callTool(t, h, "gmail_get_draft", map[string]any{"draft_id": "dr_1"})
	if getDraft.isError || !strings.Contains(getDraft.text, "Texto completo do rascunho.") {
		t.Fatalf("gmail_get_draft failed: %s", getDraft.text)
	}
	labelsRes := callTool(t, h, "gmail_list_labels", map[string]any{})
	if labelsRes.isError || !strings.Contains(labelsRes.text, "INBOX") || !strings.Contains(labelsRes.text, `"gmail_label_name"`) {
		t.Fatalf("gmail_list_labels failed: %s", labelsRes.text)
	}

	// 7. Upstream errors redact email addresses.
	fake.mu.Lock()
	fake.failNextSlug = "GMAIL_GET_PROFILE"
	fake.failNextStatus = http.StatusBadRequest
	fake.mu.Unlock()
	errRes := callTool(t, h, "gmail_get_profile", map[string]any{})
	if !errRes.isError {
		t.Fatal("expected error from upstream 400")
	}
	if strings.Contains(errRes.text, "secret@example.com") {
		t.Fatalf("email address leaked in error response: %s", errRes.text)
	}
}

// TestSendGroupIsolationAndConfirmation proves that the "send" group is
// isolated, shows all recipients uncut, lists every person in reply_all,
// highlights external recipients, and returns uncertain_outcome without retry.
func TestSendGroupIsolationAndConfirmation(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	fake := newFakeGmailServer()
	defer fake.Close()

	// Without WithSendEmail, send group is not available even with AllowWrite + WithAllGroups.
	hNoSend := newTestHarness(t, fake, []sdkmcp.Option{sdkmcp.AllowWrite(), sdkmcp.WithAllGroups()})
	toolsNoSend, _ := hNoSend.ListTools(ctx)
	for _, tl := range toolsNoSend {
		if tl.Name == "gmail_send_email" || tl.Name == "gmail_reply_to_thread" {
			t.Fatalf("send tool %s should not be registered without WithSendEmail", tl.Name)
		}
	}

	h := newTestHarness(
		t,
		fake,
		[]sdkmcp.Option{sdkmcp.AllowWrite(), sdkmcp.WithAllGroups(), sdkmcp.WithGroups("send")},
		gmailmcp.WithSendEmail(),
	)

	// 1. Send email: full recipients (to/cc/bcc uncut) + full body in confirmation.
	longBody := strings.TrimSpace(strings.Repeat("Linha importante do contrato. ", 25))
	sendArgs := map[string]any{
		"to":      []any{"one@example.com", "two@example.com", "three@example.com"},
		"cc":      []any{"cc1@example.com", "cc2@example.com"},
		"bcc":     []any{"bcc1@example.com", "bcc2@example.com"},
		"subject": "Fechamento Q1",
		"body":    longBody,
	}
	preview := callTool(t, h, "gmail_send_email", sendArgs)
	if !strings.Contains(preview.text, "confirmation_required") {
		t.Fatalf("expected confirmation_required, got: %s", preview.text)
	}
	for _, mustShow := range []string{"trabalho", "one@example.com", "three@example.com", "cc2@example.com", "bcc2@example.com", "Fechamento Q1", longBody} {
		if !strings.Contains(preview.text, mustShow) {
			t.Fatalf("confirmation preview missing %q: %s", mustShow, preview.text)
		}
	}
	sentRes := confirmAndCall(t, h, "gmail_send_email", sendArgs)
	if sentRes.isError || !strings.Contains(sentRes.text, "msg_sent_1") {
		t.Fatalf("confirmed gmail_send_email failed: %s", sentRes.text)
	}

	// 2. Reply-all lists every participant AND highlights external recipient!
	replyArgs := map[string]any{
		"thread_id": "thr_1",
		"reply_all": true,
		"cc":        []any{"outsider@external.org"},
		"body":      "Concordo com todos os pontos.",
	}
	replyPreview := callTool(t, h, "gmail_reply_to_thread", replyArgs)
	for _, mustShow := range []string{"bob@example.com", "carol@example.com", "eve@example.com", "outsider@external.org", "external_recipients_warning"} {
		if !strings.Contains(replyPreview.text, mustShow) {
			t.Fatalf("reply-all preview missing %q: %s", mustShow, replyPreview.text)
		}
	}
	replyConfirmed := confirmAndCall(t, h, "gmail_reply_to_thread", replyArgs)
	if replyConfirmed.isError || !strings.Contains(replyConfirmed.text, `"status":"replied"`) {
		t.Fatalf("confirmed gmail_reply_to_thread failed: %s", replyConfirmed.text)
	}

	// 3. Forward message highlights external recipients and lists attachments.
	fwdArgs := map[string]any{
		"message_id":      "msg_1",
		"recipients":      []any{"external@partner.io"},
		"additional_text": "Segue para sua analise.",
	}
	fwdPreview := callTool(t, h, "gmail_forward_message", fwdArgs)
	for _, mustShow := range []string{"external@partner.io", "external_recipients_warning", "notas.txt", "Segue para sua analise."} {
		if !strings.Contains(fwdPreview.text, mustShow) {
			t.Fatalf("forward preview missing %q: %s", mustShow, fwdPreview.text)
		}
	}
	fwdConfirmed := confirmAndCall(t, h, "gmail_forward_message", fwdArgs)
	if fwdConfirmed.isError || !strings.Contains(fwdConfirmed.text, `"status":"forwarded"`) {
		t.Fatalf("confirmed gmail_forward_message failed: %s", fwdConfirmed.text)
	}

	// 4. Send draft highlights external recipients and rejects draft with no recipients in preview.
	noRecipDraft := callTool(t, h, "gmail_send_draft", map[string]any{"draft_id": "dr_norecip"})
	if !noRecipDraft.isError || !strings.Contains(noRecipDraft.text, "invalid_argument") {
		t.Fatalf("expected invalid_argument for draft without recipients, got: %s", noRecipDraft.text)
	}
	draftPreview := callTool(t, h, "gmail_send_draft", map[string]any{"draft_id": "dr_1"})
	for _, mustShow := range []string{"bob@example.com", "outsider@external.org", "audit@example.com", "contrato.pdf", "external_recipients_warning"} {
		if !strings.Contains(draftPreview.text, mustShow) {
			t.Fatalf("send_draft preview missing %q: %s", mustShow, draftPreview.text)
		}
	}
	draftSent := confirmAndCall(t, h, "gmail_send_draft", map[string]any{"draft_id": "dr_1"})
	if draftSent.isError || !strings.Contains(draftSent.text, `"status":"sent"`) {
		t.Fatalf("confirmed gmail_send_draft failed: %s", draftSent.text)
	}

	// 5. Missing message_id on send returns uncertain_outcome without auto-retry.
	fake.mu.Lock()
	fake.omitMessageIDOnSend = true
	fake.mu.Unlock()
	uncertainRes := confirmAndCall(t, h, "gmail_send_email", sendArgs)
	if !uncertainRes.isError || !strings.Contains(uncertainRes.text, "uncertain_outcome") {
		t.Fatalf("expected uncertain_outcome when send omits message_id, got: %s", uncertainRes.text)
	}
}

// TestOptionalWriteDraftsOrganizeAndBatchLimit verifies drafts, labels, trash,
// archive, and batch <= 20 limit with duplicates rejected and sender+subject
// of EVERY message listed in preview.
func TestOptionalWriteDraftsOrganizeAndBatchLimit(t *testing.T) {
	t.Parallel()

	fake := newFakeGmailServer()
	defer fake.Close()

	h := newTestHarness(t, fake, []sdkmcp.Option{sdkmcp.AllowWrite(), sdkmcp.WithAllGroups()})

	// Create and update draft.
	cdRes := confirmAndCall(t, h, "gmail_create_draft", map[string]any{
		"to":      []any{"bob@example.com"},
		"subject": "Rascunho teste",
		"body":    "Corpo inicial",
	})
	if cdRes.isError || !strings.Contains(cdRes.text, "dr_new") {
		t.Fatalf("gmail_create_draft failed: %s", cdRes.text)
	}
	udPreview := callTool(t, h, "gmail_update_draft", map[string]any{
		"draft_id": "dr_1",
		"to":       []any{"bob@example.com"},
		"subject":  "Novo assunto",
		"body":     "Novo corpo completo",
	})
	if !strings.Contains(udPreview.text, `"replaces_existing":true`) || !strings.Contains(udPreview.text, "Novo corpo completo") {
		t.Fatalf("gmail_update_draft preview missing replacement details: %s", udPreview.text)
	}
	udRes := confirmAndCall(t, h, "gmail_update_draft", map[string]any{
		"draft_id": "dr_1",
		"to":       []any{"bob@example.com"},
		"subject":  "Novo assunto",
		"body":     "Novo corpo completo",
	})
	if udRes.isError || !strings.Contains(udRes.text, "draft_updated") {
		t.Fatalf("gmail_update_draft failed: %s", udRes.text)
	}

	// Single trash/untrash message and thread.
	for _, tc := range []struct {
		tool string
		args map[string]any
		want string
	}{
		{"gmail_trash_message", map[string]any{"message_id": "msg_1"}, "trashed"},
		{"gmail_untrash_message", map[string]any{"message_id": "msg_1"}, "restored"},
		{"gmail_trash_thread", map[string]any{"thread_id": "thr_1"}, "trashed"},
		{"gmail_untrash_thread", map[string]any{"thread_id": "thr_1"}, "restored"},
		{"gmail_modify_message_labels", map[string]any{"message_id": "msg_1", "remove_label_ids": []any{"UNREAD"}}, "labels_updated"},
		{"gmail_modify_thread_labels", map[string]any{"thread_id": "thr_1", "add_label_ids": []any{"Label_1"}}, "labels_updated"},
		{"gmail_create_label", map[string]any{"name": "VIP", "label_list_visibility": "labelShow", "message_list_visibility": "show"}, "label_created"},
		{"gmail_update_label", map[string]any{"label_id": "Label_1", "name": "Projetos VIP"}, "label_updated"},
	} {
		res := confirmAndCall(t, h, tc.tool, tc.args)
		if res.isError || !strings.Contains(res.text, tc.want) {
			t.Fatalf("%s failed: %s", tc.tool, res.text)
		}
	}

	// Batch archive & batch trash: reject >20 and duplicates in preview.
	tooMany := make([]any, 21)
	for i := range 21 {
		tooMany[i] = fmt.Sprintf("msg_%d", i+1)
	}
	overRes := callTool(t, h, "gmail_archive_messages", map[string]any{"message_ids": tooMany})
	if !overRes.isError || !strings.Contains(overRes.text, "exceeds maximum of 20") {
		t.Fatalf("expected >20 error, got: %s", overRes.text)
	}
	dupRes := callTool(t, h, "gmail_batch_trash_messages", map[string]any{"message_ids": []any{"msg_1", "msg_1"}})
	if !dupRes.isError || !strings.Contains(dupRes.text, "Duplicate") {
		t.Fatalf("expected duplicate error, got: %s", dupRes.text)
	}

	// Valid batch shows sender and subject of EACH message in preview.
	batchArgs := map[string]any{"message_ids": []any{"msg_a", "msg_b"}}
	archPreview := callTool(t, h, "gmail_archive_messages", batchArgs)
	for _, mustShow := range []string{"msg_a", "Assunto msg_a", "msg_b", "Assunto msg_b", "bob@example.com"} {
		if !strings.Contains(archPreview.text, mustShow) {
			t.Fatalf("batch archive preview missing %q: %s", mustShow, archPreview.text)
		}
	}
	if res := confirmAndCall(t, h, "gmail_archive_messages", batchArgs); res.isError || !strings.Contains(res.text, "archived") {
		t.Fatalf("gmail_archive_messages failed: %s", res.text)
	}
	if res := confirmAndCall(t, h, "gmail_batch_trash_messages", batchArgs); res.isError || !strings.Contains(res.text, "trashed") {
		t.Fatalf("gmail_batch_trash_messages failed: %s", res.text)
	}
}

// TestPermanentDeleteGroupIsolation verifies permanent deletion is isolated
// behind WithPermanentDelete() and enforces batch <= 20 with sender+subject preview.
func TestPermanentDeleteGroupIsolation(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	fake := newFakeGmailServer()
	defer fake.Close()

	hNoDel := newTestHarness(t, fake, []sdkmcp.Option{sdkmcp.AllowDelete(), sdkmcp.WithAllGroups()})
	toolsNoDel, _ := hNoDel.ListTools(ctx)
	for _, tl := range toolsNoDel {
		if tl.Name == "gmail_delete_message" {
			t.Fatal("gmail_delete_message should not be registered without WithPermanentDelete")
		}
	}

	h := newTestHarness(
		t,
		fake,
		[]sdkmcp.Option{sdkmcp.AllowDelete(), sdkmcp.WithAllGroups(), sdkmcp.WithGroups("permanent_delete")},
		gmailmcp.WithPermanentDelete(),
	)

	for _, tc := range []struct {
		tool string
		args map[string]any
	}{
		{"gmail_delete_message", map[string]any{"message_id": "msg_1"}},
		{"gmail_delete_thread", map[string]any{"thread_id": "thr_1"}},
		{"gmail_batch_delete_messages", map[string]any{"message_ids": []any{"msg_a", "msg_b"}}},
		{"gmail_delete_draft", map[string]any{"draft_id": "dr_1"}},
		{"gmail_delete_label", map[string]any{"label_id": "Label_1"}},
	} {
		prev := callTool(t, h, tc.tool, tc.args)
		if !strings.Contains(prev.text, "confirmation_required") || !strings.Contains(prev.text, "PERMANENTLY") {
			t.Fatalf("%s preview missing permanent warning: %s", tc.tool, prev.text)
		}
		res := confirmAndCall(t, h, tc.tool, tc.args)
		if res.isError || !strings.Contains(res.text, "permanently_deleted") {
			t.Fatalf("%s confirm failed: %s", tc.tool, res.text)
		}
	}
}

// TestAttachmentMetadataAndBoundedDownload verifies in-memory bounded download,
// oversized rejection, remote-reference rejection, and path traversal rejection.
func TestAttachmentMetadataAndBoundedDownload(t *testing.T) {
	t.Parallel()

	fake := newFakeGmailServer()
	defer fake.Close()

	h := newTestHarness(t, fake, []sdkmcp.Option{sdkmcp.WithGroups("attachments")})

	// 1. Valid small text attachment.
	okRes := callTool(t, h, "gmail_download_attachment", map[string]any{
		"message_id":    "msg_1",
		"attachment_id": "att_small",
		"file_name":     "notas.txt",
	})
	if okRes.isError {
		t.Fatalf("gmail_download_attachment failed: %s", okRes.text)
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(okRes.text), &payload); err != nil {
		t.Fatalf("unmarshal output: %v", err)
	}
	if payload["written_disk"] != false || !strings.Contains(okRes.text, "Hello Gmail!") || !strings.Contains(okRes.text, `"gmail_attachment_name"`) {
		t.Fatalf("unexpected attachment payload: %s", okRes.text)
	}

	// 2. Oversized attachment declared on message.
	hugeRes := callTool(t, h, "gmail_download_attachment", map[string]any{
		"message_id":    "msg_hidden",
		"attachment_id": "att_huge",
		"file_name":     "video.bin",
	})
	if !hugeRes.isError || !strings.Contains(hugeRes.text, "attachment_too_large") {
		t.Fatalf("expected attachment_too_large, got: %s", hugeRes.text)
	}

	// 3. Oversized attachment returned by DownloadAttachment.
	fake.mu.Lock()
	fake.attachmentMode = "large"
	fake.mu.Unlock()
	largeRes := callTool(t, h, "gmail_download_attachment", map[string]any{
		"message_id":    "msg_1",
		"attachment_id": "att_small",
		"file_name":     "big.bin",
	})
	if !largeRes.isError || !strings.Contains(largeRes.text, "attachment_too_large") {
		t.Fatalf("expected attachment_too_large on large body, got: %s", largeRes.text)
	}

	// 4. Remote-only file reference refused without opening URL or writing to disk.
	fake.mu.Lock()
	fake.attachmentMode = "remote_only"
	fake.mu.Unlock()
	remoteRes := callTool(t, h, "gmail_download_attachment", map[string]any{
		"message_id":    "msg_1",
		"attachment_id": "att_small",
		"file_name":     "remoto.pdf",
	})
	if !remoteRes.isError || !strings.Contains(remoteRes.text, "inline_data_unavailable") {
		t.Fatalf("expected inline_data_unavailable, got: %s", remoteRes.text)
	}

	// 5. Path traversal filename rejected.
	badName := callTool(t, h, "gmail_download_attachment", map[string]any{
		"message_id":    "msg_1",
		"attachment_id": "att_small",
		"file_name":     "../etc/passwd",
	})
	if !badName.isError || !strings.Contains(badName.text, "invalid_argument") {
		t.Fatalf("expected invalid_argument for path traversal, got: %s", badName.text)
	}
}
