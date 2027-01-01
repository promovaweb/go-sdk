package discordmcp_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
)

// fakeDiscordServer simulates the Composio API v3.1 endpoints used by the
// Discord Bot MCP module without making any real network calls.
type fakeDiscordServer struct {
	// srv is the underlying httptest server.
	srv *httptest.Server

	// mu guards all mutable test state.
	mu sync.Mutex
	// connectedAccounts holds the mock connected accounts returned by /connected_accounts.
	connectedAccounts []map[string]any
	// slugErrors maps a Composio tool slug to an HTTP error status code.
	slugErrors map[string]int
	// slugUnsuccessful maps a Composio tool slug to a successful:false error message.
	slugUnsuccessful map[string]string
	// mismatchID forces get_guild, get_channel, and get_message to return a wrong ID.
	mismatchID bool
	// emptyGuildID forces get_connected_guild to return an empty ID.
	emptyGuildID bool
	// messages holds the mock messages returned by DISCORDBOT_LIST_MESSAGES.
	messages []map[string]any
	// members holds the mock members returned by DISCORDBOT_LIST_GUILD_MEMBERS.
	members []map[string]any
	// messageContentOverride overrides the content returned by DISCORDBOT_GET_MESSAGE.
	messageContentOverride string
	// channelNameOverride overrides the name returned by DISCORDBOT_GET_CHANNEL.
	channelNameOverride string
	// channelTypeOverride overrides the numeric type returned by DISCORDBOT_GET_CHANNEL.
	channelTypeOverride int
	// messageAuthorOverride overrides the author map returned by DISCORDBOT_GET_MESSAGE.
	messageAuthorOverride map[string]any
	// emptyMessageContent forces DISCORDBOT_GET_MESSAGE to return empty content (missing Message Content Intent).
	emptyMessageContent bool
	// messageAttachmentsOverride overrides attachments returned by DISCORDBOT_GET_MESSAGE.
	messageAttachmentsOverride []map[string]any
	// messageEmbedsOverride overrides embeds returned by DISCORDBOT_GET_MESSAGE.
	messageEmbedsOverride []map[string]any
	// messageThreadOverride attaches a thread object to DISCORDBOT_GET_MESSAGE.
	messageThreadOverride map[string]any
	// emptyActionResp forces delete_message and add_reaction to return no confirmation payload/log_id.
	emptyActionResp bool
	// lastCreateArgs captures the arguments sent to DISCORDBOT_CREATE_MESSAGE.
	lastCreateArgs map[string]any
	// lastUpdateArgs captures the arguments sent to DISCORDBOT_UPDATE_MESSAGE.
	lastUpdateArgs map[string]any
	// executedSlugs records every tool slug executed against the fake server.
	executedSlugs []string
}

// countCalls returns the number of times slug was executed.
func (f *fakeDiscordServer) countCalls(slug string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	n := 0
	for _, s := range f.executedSlugs {
		if s == slug {
			n++
		}
	}
	return n
}

// newFakeDiscordServer creates and starts a deterministic fake Composio server.
func newFakeDiscordServer() *fakeDiscordServer {
	f := &fakeDiscordServer{
		slugErrors:       make(map[string]int),
		slugUnsuccessful: make(map[string]string),
		connectedAccounts: []map[string]any{
			{
				"id":      "ca_alice_discord",
				"user_id": "user_alice",
				"status":  "ACTIVE",
				"toolkit": map[string]any{"slug": "discordbot"},
			},
			{
				"id":      "ca_bob_discord",
				"user_id": "user_bob",
				"status":  "ACTIVE",
				"toolkit": map[string]any{"slug": "discordbot"},
			},
		},
		messages: []map[string]any{
			{
				"id":         "3001",
				"channel_id": "2001",
				"content":    "Olá equipe, segue token sk_live_secret1234567890",
				"timestamp":  "2027-01-04T12:00:00Z",
				"pinned":     true,
				"author":     map[string]any{"id": "4001", "username": "alice", "global_name": "Alice Silva", "bot": false},
				"attachments": []map[string]any{
					{"id": "5001", "filename": "relatorio.pdf", "content_type": "application/pdf", "size": 2048},
				},
			},
			{
				"id":         "3002",
				"channel_id": "2001",
				"content":    "Segunda mensagem",
				"timestamp":  "2027-01-04T12:05:00Z",
				"author":     map[string]any{"id": "4002", "username": "bob", "global_name": "Bob", "bot": false},
			},
		},
		members: []map[string]any{
			{
				"user":      map[string]any{"id": "4001", "username": "alice", "global_name": "Alice", "bot": false},
				"nick":      "Alice Admin",
				"roles":     []string{"6001"},
				"joined_at": "2026-01-01T00:00:00Z",
			},
			{
				"user":      map[string]any{"id": "4002", "username": "bob", "global_name": "Bob", "bot": false},
				"nick":      "",
				"joined_at": "2026-02-01T00:00:00Z",
			},
		},
	}
	f.srv = httptest.NewServer(http.HandlerFunc(f.handle))
	return f
}

// URL returns the base URL of the fake server.
func (f *fakeDiscordServer) URL() string {
	return f.srv.URL
}

// Close shuts down the fake HTTP server.
func (f *fakeDiscordServer) Close() {
	f.srv.Close()
}

// handle serves mock Composio v3.1 connected_accounts and Discord Bot tool execute requests.
func (f *fakeDiscordServer) handle(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()

	w.Header().Set("Content-Type", "application/json")

	if r.URL.Path == "/api/v3.1/connected_accounts" {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"items": f.connectedAccounts,
		})
		return
	}

	const prefix = "/api/v3.1/tools/execute/"
	if !strings.HasPrefix(r.URL.Path, prefix) {
		w.WriteHeader(http.StatusNotFound)
		_ = json.NewEncoder(w).Encode(map[string]any{"message": "not found"})
		return
	}
	slug := strings.TrimPrefix(r.URL.Path, prefix)
	f.executedSlugs = append(f.executedSlugs, slug)

	var reqBody struct {
		Arguments map[string]any `json:"arguments"`
	}
	_ = json.NewDecoder(r.Body).Decode(&reqBody)
	if reqBody.Arguments == nil {
		reqBody.Arguments = map[string]any{}
	}

	if code, ok := f.slugErrors[slug]; ok && code > 0 {
		w.WriteHeader(code)
		_ = json.NewEncoder(w).Encode(map[string]any{"message": "upstream failure"})
		return
	}
	if msg, ok := f.slugUnsuccessful[slug]; ok && msg != "" {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"successful": false,
			"error":      msg,
			"data":       map[string]any{},
		})
		return
	}

	switch slug {
	case "DISCORDBOT_GET_CONNECTED_GUILD":
		gid := "1001"
		if f.emptyGuildID {
			gid = ""
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"successful": true,
			"data": map[string]any{
				"guild_id":    gid,
				"name":        "Comunidade Promovaweb",
				"description": "Servidor oficial da comunidade",
				"owner_id":    "4001",
			},
		})
	case "DISCORDBOT_GET_GUILD":
		gid, _ := reqBody.Arguments["guild_id"].(string)
		if f.mismatchID {
			gid = "9999"
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"successful": true,
			"data": map[string]any{
				"id":                         gid,
				"name":                       "Comunidade Promovaweb",
				"description":                "Servidor principal",
				"owner_id":                   "4001",
				"approximate_member_count":   120,
				"approximate_presence_count": 35,
			},
		})
	case "DISCORDBOT_LIST_GUILD_CHANNELS":
		_ = json.NewEncoder(w).Encode(map[string]any{
			"successful": true,
			"data": []map[string]any{
				{"id": "2001", "guild_id": "1001", "name": "geral", "topic": "Conversas gerais", "type": 0, "position": 1},
				{"id": "2002", "guild_id": "1001", "name": "anuncios", "topic": "Novidades", "type": 5, "position": 0},
			},
		})
	case "DISCORDBOT_GET_CHANNEL":
		cid, _ := reqBody.Arguments["channel_id"].(string)
		if f.mismatchID {
			cid = "9999"
		}
		name := "geral"
		if f.channelNameOverride != "" {
			name = f.channelNameOverride
		}
		chType := f.channelTypeOverride
		_ = json.NewEncoder(w).Encode(map[string]any{
			"successful": true,
			"data": map[string]any{
				"id":       cid,
				"guild_id": "1001",
				"name":     name,
				"topic":    "Conversas gerais",
				"type":     chType,
			},
		})
	case "DISCORDBOT_GET_MY_APPLICATION":
		_ = json.NewEncoder(w).Encode(map[string]any{
			"successful": true,
			"data": map[string]any{
				"id": "9001",
				"bot": map[string]any{
					"id":       "9001",
					"username": "promovaweb_bot",
					"bot":      true,
				},
			},
		})
	case "DISCORDBOT_GET_USER":
		uid, _ := reqBody.Arguments["user_id"].(string)
		switch uid {
		case "4001":
			_ = json.NewEncoder(w).Encode(map[string]any{"successful": true, "data": map[string]any{"id": "4001", "username": "alice", "global_name": "Alice Silva"}})
		case "4002":
			_ = json.NewEncoder(w).Encode(map[string]any{"successful": true, "data": map[string]any{"id": "4002", "username": "bob"}})
		default:
			w.WriteHeader(http.StatusNotFound)
			_ = json.NewEncoder(w).Encode(map[string]any{"message": "user not found"})
		}
	case "DISCORDBOT_LIST_MESSAGES":
		limit := len(f.messages)
		if rawLim, ok := reqBody.Arguments["limit"].(float64); ok && int(rawLim) < limit {
			limit = int(rawLim)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"successful": true,
			"data":       f.messages[:limit],
		})
	case "DISCORDBOT_GET_MESSAGE":
		mid, _ := reqBody.Arguments["message_id"].(string)
		cid, _ := reqBody.Arguments["channel_id"].(string)
		if f.mismatchID {
			mid = "9999"
		}
		content := "Conteúdo da mensagem com segredo Bearer eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxIn0.sig"
		if f.messageContentOverride != "" {
			content = f.messageContentOverride
		}
		if f.emptyMessageContent {
			content = ""
		}
		author := map[string]any{"id": "9001", "username": "promovaweb_bot", "global_name": "Promovaweb Bot", "bot": true}
		if f.messageAuthorOverride != nil {
			author = f.messageAuthorOverride
		}
		msgData := map[string]any{
			"id":         mid,
			"channel_id": cid,
			"content":    content,
			"timestamp":  "2027-01-04T12:00:00Z",
			"author":     author,
		}
		if len(f.messageAttachmentsOverride) > 0 {
			msgData["attachments"] = f.messageAttachmentsOverride
		}
		if len(f.messageEmbedsOverride) > 0 {
			msgData["embeds"] = f.messageEmbedsOverride
		}
		if f.messageThreadOverride != nil {
			msgData["thread"] = f.messageThreadOverride
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"successful": true,
			"data":       msgData,
		})
	case "DISCORDBOT_GET_ACTIVE_GUILD_THREADS":
		_ = json.NewEncoder(w).Encode(map[string]any{
			"successful": true,
			"data": map[string]any{
				"threads": []map[string]any{
					{"id": "2501", "guild_id": "1001", "parent_id": "2001", "name": "duvida-go", "type": 11},
				},
			},
		})
	case "DISCORDBOT_LIST_GUILD_MEMBERS":
		limit := len(f.members)
		if rawLim, ok := reqBody.Arguments["limit"].(float64); ok && int(rawLim) < limit {
			limit = int(rawLim)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"successful": true,
			"data":       f.members[:limit],
		})
	case "DISCORDBOT_LIST_GUILD_ROLES":
		_ = json.NewEncoder(w).Encode(map[string]any{
			"successful": true,
			"data": []map[string]any{
				{"id": "6001", "name": "Moderadores", "position": 2, "permissions": "8", "mentionable": true},
			},
		})
	case "DISCORDBOT_CREATE_MESSAGE":
		f.lastCreateArgs = reqBody.Arguments
		_ = json.NewEncoder(w).Encode(map[string]any{
			"successful": true,
			"log_id":     "log_create_msg",
			"data": map[string]any{
				"id":         "3999",
				"channel_id": reqBody.Arguments["channel_id"],
				"content":    reqBody.Arguments["content"],
				"timestamp":  "2027-01-04T13:00:00Z",
				"author":     map[string]any{"id": "9001", "username": "promovaweb_bot", "bot": true},
			},
		})
	case "DISCORDBOT_UPDATE_MESSAGE":
		f.lastUpdateArgs = reqBody.Arguments
		_ = json.NewEncoder(w).Encode(map[string]any{
			"successful": true,
			"log_id":     "log_update_msg",
			"data": map[string]any{
				"id":         reqBody.Arguments["message_id"],
				"channel_id": reqBody.Arguments["channel_id"],
				"content":    reqBody.Arguments["content"],
				"timestamp":  "2027-01-04T12:00:00Z",
				"author":     map[string]any{"id": "9001", "username": "promovaweb_bot", "bot": true},
			},
		})
	case "DISCORDBOT_CREATE_THREAD":
		_ = json.NewEncoder(w).Encode(map[string]any{
			"successful": true,
			"log_id":     "log_create_thread",
			"data": map[string]any{
				"id":        "2999",
				"guild_id":  "1001",
				"parent_id": reqBody.Arguments["channel_id"],
				"name":      reqBody.Arguments["name"],
				"type":      11,
			},
		})
	case "DISCORDBOT_ADD_MY_MESSAGE_REACTION":
		if f.emptyActionResp {
			_ = json.NewEncoder(w).Encode(map[string]any{"successful": true, "data": map[string]any{}})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"successful": true,
			"log_id":     "log_react",
			"data":       map[string]any{"ok": true},
		})
	case "DISCORDBOT_DELETE_MESSAGE":
		if f.emptyActionResp {
			_ = json.NewEncoder(w).Encode(map[string]any{"successful": true, "data": map[string]any{}})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"successful": true,
			"log_id":     "log_delete",
			"data":       map[string]any{"deleted": true},
		})
	default:
		w.WriteHeader(http.StatusNotFound)
		_ = json.NewEncoder(w).Encode(map[string]any{"message": "unknown slug " + slug})
	}
}
