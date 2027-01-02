package gmailmcp_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio"
	gmail "github.com/promovaweb/go-sdk/connectors/composio/gmail"
	gmailmcp "github.com/promovaweb/go-sdk/connectors/composio/gmail/mcp"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
)

// TestOperationCatalogExhaustiveAndContract verifies by reflection that every
// exported API and helper method on *gmail.Client appears in
// OperationCatalog(), confirms filters and auto-forwarding are excluded with
// objective reasons, and runs mcptest.AssertCatalogContract.
func TestOperationCatalogExhaustiveAndContract(t *testing.T) {
	t.Parallel()

	ctxType := reflect.TypeOf((*context.Context)(nil)).Elem()
	clientType := reflect.TypeOf((*gmail.Client)(nil))
	var discovered []string
	for m := range clientType.NumMethod() {
		method := clientType.Method(m)
		if !method.IsExported() {
			continue
		}
		// Exclude local non-API getters such as Version().
		if method.Type.NumIn() < 2 || !method.Type.In(1).Implements(ctxType) {
			continue
		}
		discovered = append(discovered, "Client."+method.Name)
	}
	if len(discovered) != 68 {
		t.Fatalf("expected 68 exported *gmail.Client API/helper methods, discovered %d", len(discovered))
	}

	rawCat := gmailmcp.OperationCatalog()
	excludedByMethod := make(map[string]string)
	entries := make([]mcptest.CatalogEntry, 0, len(rawCat))
	for _, e := range rawCat {
		if e.Status == gmailmcp.StatusExcluded {
			excludedByMethod[e.SDKMethod] = e.Reason
			entries = append(entries, mcptest.CatalogEntry{
				Operation:      e.SDKMethod,
				ExcludedReason: e.Reason,
			})
			continue
		}
		entries = append(entries, mcptest.CatalogEntry{
			Operation: e.SDKMethod,
			Group:     e.Group,
			Tool:      e.ToolName,
		})
	}

	for _, mustExclude := range []string{
		"Client.CreateFilter",
		"Client.DeleteFilter",
		"Client.GetFilter",
		"Client.ListFilters",
		"Client.GetAutoForwarding",
		"Client.ListForwardingAddresses",
	} {
		if reason := excludedByMethod[mustExclude]; reason == "" {
			t.Fatalf("expected %s to be excluded with an objective reason", mustExclude)
		}
	}

	rec := &mcptest.RequestRecorder{}
	inner := newFakeGmailServer()
	defer inner.Close()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec.Record(r.Method, r.URL.Path)
		inner.handle(w, r)
	}))
	defer ts.Close()

	reg := gmailmcp.NewAccountRegistry(gmailmcp.WithCustomHosts())
	if err := reg.Register("local", gmailmcp.Account{
		Alias:              "trabalho",
		Label:              "Gmail Trabalho",
		APIKey:             composio.NewSecret("ak_local_test"),
		UserID:             "user_alice",
		ConnectedAccountID: "ca_alice_gmail",
		BaseURL:            ts.URL,
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}

	srv, err := gmailmcp.NewServer(
		reg,
		[]sdkmcp.Option{
			sdkmcp.AllowWrite(),
			sdkmcp.AllowDelete(),
			sdkmcp.WithAllGroups(),
			sdkmcp.WithGroups("send", "permanent_delete"),
		},
		gmailmcp.WithClock(fixedClock),
		gmailmcp.WithSendEmail(),
		gmailmcp.WithPermanentDelete(),
	)
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}

	ctx := context.Background()
	h, err := mcptest.NewHarness(ctx, srv)
	if err != nil {
		t.Fatalf("NewHarness: %v", err)
	}
	defer func() { _ = h.Close() }()

	probes := map[string]mcptest.RouteProbe{
		"Client.GetProfile":          {Arguments: map[string]any{}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GMAIL_GET_PROFILE"},
		"Client.SearchMessages":      {Arguments: map[string]any{"query": "is:unread"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GMAIL_FETCH_EMAILS"},
		"Client.FetchEmails":         {Arguments: map[string]any{"query": "is:unread"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GMAIL_FETCH_EMAILS"},
		"Client.GetMessage":          {Arguments: map[string]any{"message_id": "msg_1"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GMAIL_FETCH_MESSAGE_BY_MESSAGE_ID"},
		"Client.GetThread":           {Arguments: map[string]any{"thread_id": "thr_1"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GMAIL_FETCH_MESSAGE_BY_THREAD_ID"},
		"Client.ListThreads":         {Arguments: map[string]any{}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GMAIL_LIST_THREADS"},
		"Client.ListDrafts":          {Arguments: map[string]any{}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GMAIL_LIST_DRAFTS"},
		"Client.GetDraft":            {Arguments: map[string]any{"draft_id": "dr_1"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GMAIL_GET_DRAFT"},
		"Client.ListLabels":          {Arguments: map[string]any{}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GMAIL_LIST_LABELS"},
		"Client.DownloadAttachment":  {Arguments: map[string]any{"message_id": "msg_1", "attachment_id": "att_small", "file_name": "notas.txt"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GMAIL_GET_ATTACHMENT"},
		"Client.GetAttachment":       {Arguments: map[string]any{"message_id": "msg_1", "attachment_id": "att_small", "file_name": "notas.txt"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GMAIL_GET_ATTACHMENT"},
		"Client.ComposeDraft":        {Arguments: map[string]any{"to": []any{"bob@example.com"}, "subject": "S", "body": "B"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GMAIL_CREATE_EMAIL_DRAFT", Confirmed: true},
		"Client.CreateDraft":         {Arguments: map[string]any{"to": []any{"bob@example.com"}, "subject": "S", "body": "B"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GMAIL_CREATE_EMAIL_DRAFT", Confirmed: true},
		"Client.UpdateDraft":         {Arguments: map[string]any{"draft_id": "dr_1", "subject": "S2", "body": "B2"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GMAIL_UPDATE_DRAFT", Confirmed: true},
		"Client.MoveToTrash":         {Arguments: map[string]any{"message_id": "msg_1"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GMAIL_MOVE_TO_TRASH", Confirmed: true},
		"Client.UntrashMessage":      {Arguments: map[string]any{"message_id": "msg_1"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GMAIL_UNTRASH_MESSAGE", Confirmed: true},
		"Client.MoveThreadToTrash":   {Arguments: map[string]any{"thread_id": "thr_1"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GMAIL_MOVE_THREAD_TO_TRASH", Confirmed: true},
		"Client.UntrashThread":       {Arguments: map[string]any{"thread_id": "thr_1"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GMAIL_UNTRASH_THREAD", Confirmed: true},
		"Client.BatchModifyMessages": {Arguments: map[string]any{"message_ids": []any{"msg_1"}}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GMAIL_BATCH_MODIFY_MESSAGES", Confirmed: true},
		"Client.ModifyMessageLabels": {Arguments: map[string]any{"message_id": "msg_1", "add_label_ids": []any{"Label_1"}}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GMAIL_ADD_LABEL_TO_EMAIL", Confirmed: true},
		"Client.ModifyThreadLabels":  {Arguments: map[string]any{"thread_id": "thr_1", "add_label_ids": []any{"Label_1"}}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GMAIL_MODIFY_THREAD_LABELS", Confirmed: true},
		"Client.CreateLabel":         {Arguments: map[string]any{"name": "VIP"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GMAIL_CREATE_LABEL", Confirmed: true},
		"Client.UpdateLabel":         {Arguments: map[string]any{"label_id": "Label_1", "name": "VIP2"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GMAIL_UPDATE_LABEL", Confirmed: true},
		"Client.GetLabel":            {Arguments: map[string]any{"label_id": "Label_1", "name": "VIP2"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GMAIL_GET_LABEL", Confirmed: true},
		"Client.SendMessage":         {Arguments: map[string]any{"to": []any{"bob@example.com"}, "subject": "S", "body": "B"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GMAIL_SEND_EMAIL", Confirmed: true},
		"Client.SendEmail":           {Arguments: map[string]any{"to": []any{"bob@example.com"}, "subject": "S", "body": "B"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GMAIL_SEND_EMAIL", Confirmed: true},
		"Client.ReplyThread":         {Arguments: map[string]any{"thread_id": "thr_1", "body": "R"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GMAIL_REPLY_TO_THREAD", Confirmed: true},
		"Client.ReplyToThread":       {Arguments: map[string]any{"thread_id": "thr_1", "body": "R"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GMAIL_REPLY_TO_THREAD", Confirmed: true},
		"Client.ForwardMessage":      {Arguments: map[string]any{"message_id": "msg_1", "recipients": []any{"bob@example.com"}}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GMAIL_FORWARD_MESSAGE", Confirmed: true},
		"Client.SendDraft":           {Arguments: map[string]any{"draft_id": "dr_1"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GMAIL_SEND_DRAFT", Confirmed: true},
		"Client.DeleteMessage":       {Arguments: map[string]any{"message_id": "msg_1"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GMAIL_DELETE_MESSAGE", Confirmed: true},
		"Client.DeleteThread":        {Arguments: map[string]any{"thread_id": "thr_1"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GMAIL_DELETE_THREAD", Confirmed: true},
		"Client.BatchDeleteMessages": {Arguments: map[string]any{"message_ids": []any{"msg_1"}}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GMAIL_BATCH_DELETE_MESSAGES", Confirmed: true},
		"Client.DeleteDraft":         {Arguments: map[string]any{"draft_id": "dr_1"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GMAIL_DELETE_DRAFT", Confirmed: true},
		"Client.DeleteLabel":         {Arguments: map[string]any{"label_id": "Label_1"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GMAIL_DELETE_LABEL", Confirmed: true},
	}

	mcptest.AssertCatalogContract(ctx, t, h, mcptest.CatalogConfig{
		Discovered:       discovered,
		Catalog:          entries,
		Probes:           probes,
		ResetRequests:    rec.Reset,
		RecordedRequests: rec.Requests,
	})
}
