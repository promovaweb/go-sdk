package discordmcp_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio"
	discord "github.com/promovaweb/go-sdk/connectors/composio/discord"
	discordmcp "github.com/promovaweb/go-sdk/connectors/composio/discord/mcp"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
)

// TestOperationCatalogExhaustiveAndContract verifies by reflection that every
// exported context-taking method on *discord.BotClient and *discord.UserClient
// is classified in OperationCatalog(), confirms destructive admin/moderation
// and webhook endpoints are excluded with objective reasons, and runs
// mcptest.AssertCatalogContract.
func TestOperationCatalogExhaustiveAndContract(t *testing.T) {
	t.Parallel()

	ctxType := reflect.TypeOf((*context.Context)(nil)).Elem()
	var discovered []string
	collect := func(prefix string, typ reflect.Type) {
		for m := range typ.NumMethod() {
			method := typ.Method(m)
			if !method.IsExported() {
				continue
			}
			if method.Type.NumIn() < 2 || !method.Type.In(1).Implements(ctxType) {
				continue
			}
			discovered = append(discovered, prefix+"."+method.Name)
		}
	}
	collect("BotClient", reflect.TypeOf((*discord.BotClient)(nil)))
	collect("UserClient", reflect.TypeOf((*discord.UserClient)(nil)))

	rawCat := discordmcp.OperationCatalog()
	excludedByMethod := make(map[string]string)
	entries := make([]mcptest.CatalogEntry, 0, len(rawCat))
	for _, e := range rawCat {
		if e.ExcludedReason != "" {
			excludedByMethod[e.Method] = e.ExcludedReason
			entries = append(entries, mcptest.CatalogEntry{
				Operation:      e.Method,
				ExcludedReason: e.ExcludedReason,
			})
			continue
		}
		entries = append(entries, mcptest.CatalogEntry{
			Operation: e.Method,
			Group:     e.Group,
			Tool:      e.Tool,
		})
	}

	for _, mustExclude := range []string{
		"BotClient.DeleteGuild",
		"BotClient.DeleteChannel",
		"BotClient.BanUserFromGuild",
		"BotClient.BulkBanUsersFromGuild",
		"BotClient.BulkDeleteMessages",
		"BotClient.CreateWebhook",
		"BotClient.DeleteGuildRole",
	} {
		if reason := excludedByMethod[mustExclude]; reason == "" {
			t.Fatalf("expected %s to be excluded with an objective reason", mustExclude)
		}
	}

	rec := &mcptest.RequestRecorder{}
	inner := newFakeDiscordServer()
	defer inner.Close()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec.Record(r.Method, r.URL.Path)
		inner.handle(w, r)
	}))
	defer ts.Close()

	reg := discordmcp.NewAccountRegistry(discordmcp.WithCustomHosts())
	if err := reg.Register("local", discordmcp.Account{
		Alias:              "comunidade",
		Label:              "Servidor Comunidade",
		APIKey:             composio.NewSecret("ak_local"),
		UserID:             "user_alice",
		ConnectedAccountID: "ca_alice_discord",
		BaseURL:            ts.URL,
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}

	srv, err := discordmcp.NewServer(
		reg,
		[]sdkmcp.Option{
			sdkmcp.AllowWrite(),
			sdkmcp.AllowDelete(),
			sdkmcp.WithAllGroups(),
			sdkmcp.WithGroups("messages_write", "permanent_delete"),
		},
		discordmcp.WithMessagesWrite(),
		discordmcp.WithPermanentDelete(),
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
		"BotClient.GetConnectedGuild":     {Arguments: map[string]any{}, Method: "POST", PathContains: "/api/v3.1/tools/execute/DISCORDBOT_GET_CONNECTED_GUILD"},
		"BotClient.GetGuild":              {Arguments: map[string]any{"guild_id": "1001"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/DISCORDBOT_GET_GUILD"},
		"BotClient.ListGuildChannels":     {Arguments: map[string]any{"guild_id": "1001"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/DISCORDBOT_LIST_GUILD_CHANNELS"},
		"BotClient.GetChannel":            {Arguments: map[string]any{"channel_id": "2001"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/DISCORDBOT_GET_CHANNEL"},
		"BotClient.ListMessages":          {Arguments: map[string]any{"channel_id": "2001"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/DISCORDBOT_LIST_MESSAGES"},
		"BotClient.GetMessage":            {Arguments: map[string]any{"channel_id": "2001", "message_id": "3001"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/DISCORDBOT_GET_MESSAGE"},
		"BotClient.GetActiveGuildThreads": {Arguments: map[string]any{"guild_id": "1001"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/DISCORDBOT_GET_ACTIVE_GUILD_THREADS"},
		"BotClient.ListGuildMembers":      {Arguments: map[string]any{"guild_id": "1001"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/DISCORDBOT_LIST_GUILD_MEMBERS"},
		"BotClient.ListGuildRoles":        {Arguments: map[string]any{"guild_id": "1001"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/DISCORDBOT_LIST_GUILD_ROLES"},
		"BotClient.CreateMessage": {
			Arguments:    map[string]any{"channel_id": "2001", "content": "Olá"},
			Method:       "POST",
			PathContains: "/api/v3.1/tools/execute/DISCORDBOT_CREATE_MESSAGE",
			Confirmed:    true,
		},
		"BotClient.UpdateMessage": {
			Arguments:    map[string]any{"channel_id": "2001", "message_id": "3001", "content": "Editado"},
			Method:       "POST",
			PathContains: "/api/v3.1/tools/execute/DISCORDBOT_UPDATE_MESSAGE",
			Confirmed:    true,
		},
		"BotClient.CreateThread": {
			Arguments:    map[string]any{"channel_id": "2001", "name": "Tópico"},
			Method:       "POST",
			PathContains: "/api/v3.1/tools/execute/DISCORDBOT_CREATE_THREAD",
			Confirmed:    true,
		},
		"BotClient.AddMyMessageReaction": {
			Arguments:    map[string]any{"channel_id": "2001", "message_id": "3001", "emoji": "✅"},
			Method:       "POST",
			PathContains: "/api/v3.1/tools/execute/DISCORDBOT_ADD_MY_MESSAGE_REACTION",
			Confirmed:    true,
		},
		"BotClient.DeleteMessage": {
			Arguments:    map[string]any{"channel_id": "2001", "message_id": "3001"},
			Method:       "POST",
			PathContains: "/api/v3.1/tools/execute/DISCORDBOT_DELETE_MESSAGE",
			Confirmed:    true,
		},
	}

	mcptest.AssertCatalogContract(ctx, t, h, mcptest.CatalogConfig{
		Discovered:       discovered,
		Catalog:          entries,
		Probes:           probes,
		ResetRequests:    rec.Reset,
		RecordedRequests: rec.Requests,
	})
}
