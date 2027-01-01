package slackmcp_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// textOutput concatenates all text content blocks from a CallToolResult.
func textOutput(res *mcp.CallToolResult) string {
	if res == nil {
		return ""
	}
	var b strings.Builder
	for _, c := range res.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			b.WriteString(tc.Text)
		}
	}
	return b.String()
}

// fakeSlackServer simulates the Composio Platform API v3.1 connected-accounts
// endpoint and Slack toolkit execution routes in memory without network calls.
type fakeSlackServer struct {
	// mu guards all mutable state in the fake server.
	mu sync.Mutex
	// srv is the backing httptest.Server.
	srv *httptest.Server
	// channels stores simulated Slack channel objects by channel ID.
	channels map[string]map[string]any
	// messages stores simulated messages indexed by channel ID and timestamp.
	messages map[string]map[string]map[string]any
	// users stores simulated Slack user objects by user ID.
	users map[string]map[string]any
	// connectedUserID is the user_id returned for connected account ownership checks.
	connectedUserID string
	// connectedToolkit is the toolkit slug returned for connected account ownership checks.
	connectedToolkit string
	// connectedID is the connected account ID returned by connected_accounts.
	connectedID string
	// sentCount counts executed SLACK_SEND_MESSAGE calls.
	sentCount int
	// deletedCount counts executed SLACK_DELETES_A_MESSAGE_FROM_A_CHAT calls.
	deletedCount int
	// invitedCount counts executed SLACK_INVITE_USERS_TO_A_SLACK_CHANNEL calls.
	invitedCount int
	// updatedCount counts executed SLACK_UPDATES_A_SLACK_MESSAGE calls.
	updatedCount int
	// reactedCount counts executed reaction add/remove calls.
	reactedCount int
	// failAction holds per-slug custom HTTP failure handlers.
	failAction map[string]func(w http.ResponseWriter)
	// overrideChannel overrides the channel payload returned for a specific channel ID.
	overrideChannel map[string]map[string]any
	// overrideUser overrides the user payload returned for a specific user ID.
	overrideUser map[string]map[string]any
	// threadReplies holds thread-only replies keyed by channelID -> threadTS -> list of messages.
	threadReplies map[string]map[string][]map[string]any
	// channelMembers holds member user IDs keyed by channelID for SLACK_RETRIEVE_CONVERSATION_MEMBERS_LIST.
	channelMembers map[string][]string
	// inviteResponseOverride overrides the data object returned by SLACK_INVITE_USERS_TO_A_SLACK_CHANNEL.
	inviteResponseOverride any
	// writeResponseOverride overrides the data object returned by delete/update/reaction slugs.
	writeResponseOverride map[string]any
}

// newFakeSlackServer constructs and starts a new in-memory fakeSlackServer.
func newFakeSlackServer() *fakeSlackServer {
	f := &fakeSlackServer{
		connectedUserID:  "user_alice",
		connectedToolkit: "slack",
		connectedID:      "ca_alice_slack",
		channels: map[string]map[string]any{
			"C01GENERAL": {
				"id":            "C01GENERAL",
				"name":          "geral",
				"is_private":    false,
				"is_archived":   false,
				"is_shared":     false,
				"is_ext_shared": false,
				"is_org_shared": false,
				"num_members":   42,
				"topic":         map[string]any{"value": "Avisos da equipe"},
				"purpose":       map[string]any{"value": "Canal geral"},
			},
			"C02PRIVATE": {
				"id":            "C02PRIVATE",
				"name":          "engenharia",
				"is_private":    true,
				"is_archived":   false,
				"is_shared":     false,
				"is_ext_shared": false,
				"is_org_shared": false,
				"num_members":   8,
				"topic":         map[string]any{"value": "Deploy e operacao"},
				"purpose":       map[string]any{"value": "Time de engenharia"},
			},
			"C03NOCOUNT": {
				"id":          "C03NOCOUNT",
				"name":        "sem-contagem",
				"is_private":  false,
				"is_archived": false,
			},
			"C04SHARED": {
				"id":              "C04SHARED",
				"name":            "parceiro-externo",
				"is_private":      false,
				"is_archived":     false,
				"is_shared":       true,
				"is_ext_shared":   true,
				"shared_team_ids": []string{"T01ACME", "T99PARTNER"},
				"num_members":     14,
			},
			"D01BOB": {
				"id":            "D01BOB",
				"is_im":         true,
				"is_shared":     false,
				"user":          "U02BOB",
				"num_members":   2,
				"is_archived":   false,
				"is_ext_shared": false,
			},
			"G01GROUP": {
				"id":            "G01GROUP",
				"name":          "mpdm-alice--bob-1",
				"is_mpim":       true,
				"is_private":    true,
				"is_shared":     false,
				"is_ext_shared": false,
				"num_members":   2,
			},
		},
		writeResponseOverride: make(map[string]any),
		channelMembers: map[string][]string{
			"G01GROUP":   {"U01ALICE", "U02BOB"},
			"C01GENERAL": {"U01ALICE"},
		},
		threadReplies: map[string]map[string][]map[string]any{
			"C01GENERAL": {
				"1700000000.000100": {
					{
						"ts":          "1700000000.000100",
						"user":        "U01ALICE",
						"text":        "Deploy da versao 0.2.0 agendado para 18h.",
						"thread_ts":   "1700000000.000100",
						"reply_count": 2,
					},
					{
						"ts":        "1700000000.000200",
						"user":      "U02BOB",
						"text":      "Confirmado, testes passaram.",
						"thread_ts": "1700000000.000100",
					},
					{
						"ts":        "1700000000.000999",
						"user":      "U02BOB",
						"text":      "Resposta exclusiva dentro do fio.",
						"thread_ts": "1700000000.000100",
					},
				},
			},
		},
		messages: map[string]map[string]map[string]any{
			"C01GENERAL": {
				"1700000000.000100": {
					"ts":          "1700000000.000100",
					"user":        "U01ALICE",
					"username":    "alice",
					"text":        "Deploy da versao 0.2.0 agendado para 18h.",
					"thread_ts":   "1700000000.000100",
					"reply_count": 1,
				},
				"1700000000.000200": {
					"ts":        "1700000000.000200",
					"user":      "U02BOB",
					"username":  "bob",
					"text":      "Confirmado, testes passaram.",
					"thread_ts": "1700000000.000100",
				},
			},
		},
		users: map[string]map[string]any{
			"U01ALICE": {
				"id":        "U01ALICE",
				"name":      "alice",
				"real_name": "Alice Silva",
				"is_bot":    false,
				"deleted":   false,
				"profile":   map[string]any{"display_name": "alice", "real_name": "Alice Silva"},
			},
			"U02BOB": {
				"id":        "U02BOB",
				"name":      "bob",
				"real_name": "Bob Costa",
				"is_bot":    false,
				"deleted":   false,
				"profile":   map[string]any{"display_name": "bob", "real_name": "Bob Costa"},
			},
			"U03GUEST": {
				"id":            "U03GUEST",
				"name":          "externo",
				"real_name":     "Carlos Externo",
				"is_restricted": true,
				"is_bot":        false,
				"deleted":       false,
			},
			"U04BOT": {
				"id":        "U04BOT",
				"name":      "deploybot",
				"real_name": "Deploy Bot",
				"is_bot":    true,
				"deleted":   false,
			},
			"U05DELETED": {
				"id":        "U05DELETED",
				"name":      "antigo",
				"real_name": "Ex Membro",
				"is_bot":    false,
				"deleted":   true,
			},
		},
		failAction:      make(map[string]func(w http.ResponseWriter)),
		overrideChannel: make(map[string]map[string]any),
		overrideUser:    make(map[string]map[string]any),
	}
	f.srv = httptest.NewServer(http.HandlerFunc(f.handle))
	return f
}

// URL returns the base URL of the fake server.
func (f *fakeSlackServer) URL() string {
	return f.srv.URL
}

// Close shuts down the fake server.
func (f *fakeSlackServer) Close() {
	f.srv.Close()
}

// writeJSON writes a JSON response with the given HTTP status.
func (f *fakeSlackServer) writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

// writeToolSuccess writes a successful Composio tool execution envelope.
func (f *fakeSlackServer) writeToolSuccess(w http.ResponseWriter, data any) {
	f.writeJSON(w, http.StatusOK, map[string]any{
		"successful": true,
		"log_id":     "log_slack_test_1",
		"data":       data,
	})
}

// handle routes incoming fake Composio and Slack HTTP requests.
func (f *fakeSlackServer) handle(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()

	path := r.URL.Path
	if path == "/api/v3.1/connected_accounts" {
		if fn, ok := f.failAction["CONNECTED_ACCOUNTS"]; ok {
			fn(w)
			return
		}
		f.writeJSON(w, http.StatusOK, map[string]any{
			"items": []map[string]any{
				{
					"id":      f.connectedID,
					"user_id": f.connectedUserID,
					"toolkit": map[string]any{"slug": f.connectedToolkit},
					"status":  "ACTIVE",
				},
			},
		})
		return
	}

	const prefix = "/api/v3.1/tools/execute/"
	if !strings.HasPrefix(path, prefix) {
		f.writeJSON(w, http.StatusNotFound, map[string]any{"message": "unknown path"})
		return
	}
	slug := strings.TrimPrefix(path, prefix)
	if fn, ok := f.failAction[slug]; ok {
		fn(w)
		return
	}

	var req struct {
		Arguments map[string]any `json:"arguments"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	args := req.Arguments

	switch slug {
	case "SLACK_WHO_AM_I":
		f.writeToolSuccess(w, map[string]any{
			"ok":      true,
			"user_id": "U01ALICE",
			"user":    "alice",
			"team_id": "T01TEAM",
			"team":    "Equipe Acme",
			"url":     "https://acme.slack.com/",
		})
	case "SLACK_LIST_ALL_CHANNELS":
		var list []map[string]any
		for _, id := range []string{"C01GENERAL", "C02PRIVATE", "C03NOCOUNT"} {
			if ch, ok := f.channels[id]; ok {
				list = append(list, ch)
			}
		}
		f.writeToolSuccess(w, map[string]any{
			"ok":                true,
			"channels":          list,
			"response_metadata": map[string]any{"next_cursor": ""},
		})
	case "SLACK_RETRIEVE_CONVERSATION_INFORMATION":
		chID, _ := args["channel"].(string)
		if ov, ok := f.overrideChannel[chID]; ok {
			f.writeToolSuccess(w, map[string]any{"ok": true, "channel": ov})
			return
		}
		ch, ok := f.channels[chID]
		if !ok {
			f.writeJSON(w, http.StatusOK, map[string]any{
				"successful": false,
				"error":      "channel_not_found",
				"data":       map[string]any{"ok": false, "error": "channel_not_found"},
			})
			return
		}
		f.writeToolSuccess(w, map[string]any{"ok": true, "channel": ch})
	case "SLACK_LIST_UNREAD_CHANNEL_MESSAGES":
		chID, _ := args["channel"].(string)
		var list []map[string]any
		for _, m := range f.messages[chID] {
			list = append(list, m)
		}
		f.writeToolSuccess(w, map[string]any{
			"ok":       true,
			"messages": list,
			"has_more": false,
		})
	case "SLACK_GET_UNREAD_MESSAGES_FROM_USER":
		f.writeToolSuccess(w, map[string]any{
			"ok":       true,
			"channel":  "D01ALICE",
			"messages": []map[string]any{{"ts": "1700000000.000500", "user": "U01ALICE", "text": "Pode revisar o PR?"}},
			"has_more": false,
		})
	case "SLACK_SEARCH_MESSAGES":
		f.writeToolSuccess(w, map[string]any{
			"ok": true,
			"messages": map[string]any{
				"total": 1,
				"pagination": map[string]any{
					"page":       1,
					"page_count": 1,
				},
				"matches": []map[string]any{
					{
						"ts":        "1700000000.000100",
						"user":      "U01ALICE",
						"username":  "alice",
						"text":      "Deploy da versao 0.2.0 agendado para 18h.",
						"channel":   map[string]any{"id": "C01GENERAL", "name": "geral"},
						"permalink": "https://acme.slack.com/archives/C01GENERAL/p1700000000000100",
					},
				},
			},
		})
	case "SLACK_FETCH_CONVERSATION_HISTORY":
		chID, _ := args["channel"].(string)
		var list []map[string]any
		for _, m := range f.messages[chID] {
			list = append(list, m)
		}
		list = filterMessagesByTimeRange(list, args)
		f.writeToolSuccess(w, map[string]any{
			"ok":                true,
			"messages":          list,
			"has_more":          false,
			"response_metadata": map[string]any{"next_cursor": ""},
		})
	case "SLACK_FETCH_MESSAGE_THREAD_FROM_A_CONVERSATION":
		chID, _ := args["channel"].(string)
		thTS, _ := args["ts"].(string)
		var list []map[string]any
		if byThread, ok := f.threadReplies[chID]; ok && byThread[thTS] != nil {
			list = byThread[thTS]
		} else {
			for _, m := range f.messages[chID] {
				list = append(list, m)
			}
		}
		list = filterMessagesByTimeRange(list, args)
		f.writeToolSuccess(w, map[string]any{
			"ok":       true,
			"messages": list,
			"has_more": false,
		})
	case "SLACK_RETRIEVE_CONVERSATION_MEMBERS_LIST":
		chID, _ := args["channel"].(string)
		members := f.channelMembers[chID]
		if members == nil {
			members = []string{}
		}
		f.writeToolSuccess(w, map[string]any{
			"ok":      true,
			"members": members,
		})
	case "SLACK_LIST_ALL_USERS":
		var list []map[string]any
		for _, id := range []string{"U01ALICE", "U02BOB"} {
			if u, ok := f.users[id]; ok {
				list = append(list, u)
			}
		}
		f.writeToolSuccess(w, map[string]any{
			"ok":                true,
			"members":           list,
			"response_metadata": map[string]any{"next_cursor": ""},
		})
	case "SLACK_RETRIEVE_DETAILED_USER_INFORMATION":
		uid, _ := args["user"].(string)
		if ov, ok := f.overrideUser[uid]; ok {
			f.writeToolSuccess(w, map[string]any{"ok": true, "user": ov})
			return
		}
		u, ok := f.users[uid]
		if !ok {
			f.writeJSON(w, http.StatusOK, map[string]any{
				"successful": false,
				"error":      "user_not_found",
				"data":       map[string]any{"ok": false, "error": "user_not_found"},
			})
			return
		}
		f.writeToolSuccess(w, map[string]any{"ok": true, "user": u})
	case "SLACK_ADD_REACTION_TO_AN_ITEM", "SLACK_REMOVE_REACTION_FROM_ITEM":
		f.reactedCount++
		if ov, ok := f.writeResponseOverride[slug]; ok {
			f.writeToolSuccess(w, ov)
			return
		}
		f.writeToolSuccess(w, map[string]any{"ok": true})
	case "SLACK_UPDATES_A_SLACK_MESSAGE":
		f.updatedCount++
		if ov, ok := f.writeResponseOverride[slug]; ok {
			f.writeToolSuccess(w, ov)
			return
		}
		chID, _ := args["channel"].(string)
		ts, _ := args["ts"].(string)
		f.writeToolSuccess(w, map[string]any{"ok": true, "channel": chID, "ts": ts})
	case "SLACK_SEND_MESSAGE":
		f.sentCount++
		chID, _ := args["channel"].(string)
		threadTS, _ := args["thread_ts"].(string)
		f.writeToolSuccess(w, map[string]any{
			"ok":        true,
			"channel":   chID,
			"ts":        "1700000000.000999",
			"thread_ts": threadTS,
		})
	case "SLACK_DELETES_A_MESSAGE_FROM_A_CHAT":
		f.deletedCount++
		if ov, ok := f.writeResponseOverride[slug]; ok {
			f.writeToolSuccess(w, ov)
			return
		}
		chID, _ := args["channel"].(string)
		ts, _ := args["ts"].(string)
		f.writeToolSuccess(w, map[string]any{"ok": true, "channel": chID, "ts": ts})
	case "SLACK_INVITE_USERS_TO_A_SLACK_CHANNEL":
		f.invitedCount++
		if f.inviteResponseOverride != nil {
			f.writeToolSuccess(w, f.inviteResponseOverride)
			return
		}
		chID, _ := args["channel"].(string)
		f.writeToolSuccess(w, map[string]any{"ok": true, "channel": f.channels[chID]})
	default:
		f.writeJSON(w, http.StatusNotFound, map[string]any{"message": "unhandled slug: " + slug})
	}
}

// filterMessagesByTimeRange mirrors Slack's oldest/latest/inclusive filtering
// for conversations.history and conversations.replies: messages matching the
// oldest or latest boundary timestamp are excluded unless inclusive is true.
func filterMessagesByTimeRange(msgs []map[string]any, args map[string]any) []map[string]any {
	oldest, _ := args["oldest"].(string)
	latest, _ := args["latest"].(string)
	oldest = strings.TrimSpace(oldest)
	latest = strings.TrimSpace(latest)
	if oldest == "" && latest == "" {
		return msgs
	}
	inclusive, _ := args["inclusive"].(bool)
	out := make([]map[string]any, 0, len(msgs))
	for _, m := range msgs {
		ts, _ := m["ts"].(string)
		ts = strings.TrimSpace(ts)
		if oldest != "" {
			cmp := compareSlackTS(ts, oldest)
			if cmp < 0 || (!inclusive && cmp == 0) {
				continue
			}
		}
		if latest != "" {
			cmp := compareSlackTS(ts, latest)
			if cmp > 0 || (!inclusive && cmp == 0) {
				continue
			}
		}
		out = append(out, m)
	}
	return out
}

// compareSlackTS compares two Slack timestamps numerically when both parse as
// floats, falling back to lexicographic order.
func compareSlackTS(a, b string) int {
	fa, errA := strconv.ParseFloat(a, 64)
	fb, errB := strconv.ParseFloat(b, 64)
	if errA == nil && errB == nil {
		if fa < fb {
			return -1
		}
		if fa > fb {
			return 1
		}
		return 0
	}
	return strings.Compare(a, b)
}
