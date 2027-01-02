package slackmcp_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	slack "github.com/promovaweb/go-sdk/connectors/composio/slack"
	slackmcp "github.com/promovaweb/go-sdk/connectors/composio/slack/mcp"
)

// TestOperationCatalogExhaustiveAndContract verifies by reflection that every
// exported API and helper method on *slack.Client appears in OperationCatalog()
// and passes mcptest.AssertCatalogContract.
func TestOperationCatalogExhaustiveAndContract(t *testing.T) {
	t.Parallel()

	ctxType := reflect.TypeOf((*context.Context)(nil)).Elem()
	clientType := reflect.TypeOf((*slack.Client)(nil))
	var discovered []string
	for m := range clientType.NumMethod() {
		method := clientType.Method(m)
		if !method.IsExported() {
			continue
		}
		if method.Type.NumIn() < 2 || !method.Type.In(1).Implements(ctxType) {
			continue
		}
		discovered = append(discovered, "Client."+method.Name)
	}
	if len(discovered) != 183 {
		t.Fatalf("expected 183 exported *slack.Client API/helper methods, discovered %d", len(discovered))
	}

	rawCat := slackmcp.OperationCatalog()
	entries := make([]mcptest.CatalogEntry, 0, len(rawCat))
	for _, e := range rawCat {
		if e.Status == slackmcp.StatusExcluded {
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

	rec := &mcptest.RequestRecorder{}
	inner := newFakeSlackServer()
	defer inner.Close()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec.Record(r.Method, r.URL.Path)
		inner.handle(w, r)
	}))
	defer ts.Close()

	reg := slackmcp.NewAccountRegistry(slackmcp.WithCustomHosts())
	if err := reg.Register("local", slackmcp.Account{
		Alias:              "work",
		Label:              "Work Slack",
		APIKey:             composio.NewSecret("ak_local_test"),
		UserID:             "user_alice",
		ConnectedAccountID: "ca_alice_slack",
		BaseURL:            ts.URL,
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}

	srv, err := slackmcp.NewServer(
		reg,
		[]sdkmcp.Option{
			sdkmcp.AllowWrite(),
			sdkmcp.AllowDelete(),
			sdkmcp.WithAllGroups(),
			sdkmcp.WithGroups("write", "send", "delete", "invite"),
		},
		slackmcp.WithSendMessage(),
		slackmcp.WithDeleteMessage(),
		slackmcp.WithInviteUsers(),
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
		"Client.WhoAmI":                    {Arguments: map[string]any{}, Method: "POST", PathContains: "/api/v3.1/tools/execute/SLACK_WHO_AM_I"},
		"Client.ListAllChannels":           {Arguments: map[string]any{}, Method: "POST", PathContains: "/api/v3.1/tools/execute/SLACK_LIST_ALL_CHANNELS"},
		"Client.GetConversationInfo":       {Arguments: map[string]any{"channel": "C01GENERAL"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/SLACK_RETRIEVE_CONVERSATION_INFORMATION"},
		"Client.ListUnreadChannelMessages": {Arguments: map[string]any{"channel": "C01GENERAL"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/SLACK_LIST_UNREAD_CHANNEL_MESSAGES"},
		"Client.GetUnreadMessagesFromUser": {Arguments: map[string]any{"user_id": "U01ALICE"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/SLACK_GET_UNREAD_MESSAGES_FROM_USER"},
		"Client.SearchMessages":            {Arguments: map[string]any{"query": "deploy"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/SLACK_SEARCH_MESSAGES"},
		"Client.FetchConversationHistory":  {Arguments: map[string]any{"channel": "C01GENERAL"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/SLACK_FETCH_CONVERSATION_HISTORY"},
		"Client.FetchThreadReplies":        {Arguments: map[string]any{"channel": "C01GENERAL", "ts": "1700000000.000100"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/SLACK_FETCH_MESSAGE_THREAD_FROM_A_CONVERSATION"},
		"Client.ListAllUsers":              {Arguments: map[string]any{}, Method: "POST", PathContains: "/api/v3.1/tools/execute/SLACK_LIST_ALL_USERS"},
		"Client.AddReaction":               {Arguments: map[string]any{"channel": "C01GENERAL", "timestamp": "1700000000.000100", "name": "thumbsup"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/SLACK_ADD_REACTION_TO_AN_ITEM", Confirmed: true},
		"Client.RemoveReaction":            {Arguments: map[string]any{"channel": "C01GENERAL", "timestamp": "1700000000.000100", "name": "thumbsup"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/SLACK_REMOVE_REACTION_FROM_ITEM", Confirmed: true},
		"Client.UpdateMessage":             {Arguments: map[string]any{"channel": "C01GENERAL", "ts": "1700000000.000100", "markdown_text": "Atualizado"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/SLACK_UPDATES_A_SLACK_MESSAGE", Confirmed: true},
		"Client.WriteMessage":              {Arguments: map[string]any{"channel": "C01GENERAL", "markdown": "Ola equipe"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/SLACK_SEND_MESSAGE", Confirmed: true},
		"Client.ReplyThread":               {Arguments: map[string]any{"channel": "C01GENERAL", "thread_ts": "1700000000.000100", "markdown": "Resposta na thread"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/SLACK_SEND_MESSAGE", Confirmed: true},
		"Client.DeleteMessage":             {Arguments: map[string]any{"channel": "C01GENERAL", "ts": "1700000000.000100"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/SLACK_DELETES_A_MESSAGE_FROM_A_CHAT", Confirmed: true},
		"Client.InviteUsersToChannel":      {Arguments: map[string]any{"channel": "C01GENERAL", "users": []any{"U01ALICE"}}, Method: "POST", PathContains: "/api/v3.1/tools/execute/SLACK_INVITE_USERS_TO_A_SLACK_CHANNEL", Confirmed: true},
		"Client.GetUserInfo":               {Arguments: map[string]any{"channel": "C01GENERAL", "users": []any{"U01ALICE"}}, Method: "POST", PathContains: "/api/v3.1/tools/execute/SLACK_RETRIEVE_DETAILED_USER_INFORMATION", Confirmed: true},
	}

	mcptest.AssertCatalogContract(ctx, t, h, mcptest.CatalogConfig{
		Discovered:       discovered,
		Catalog:          entries,
		Probes:           probes,
		ResetRequests:    rec.Reset,
		RecordedRequests: rec.Requests,
	})
}
