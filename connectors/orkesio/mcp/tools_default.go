package orkesiomcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/connectors/orkesio"
)

// hourlyLimiter enforces a rolling 1-hour quota per (subject, account) key,
// counting individual units (such as phone numbers checked) rather than calls.
type hourlyLimiter struct {
	// mu guards stamps.
	mu sync.Mutex
	// limit is the maximum number of units allowed per rolling hour.
	limit int
	// now returns the current UTC time.
	now func() time.Time
	// stamps tracks unit timestamps per key.
	stamps map[string][]time.Time
}

// newHourlyLimiter creates an hourlyLimiter with the given per-hour unit cap.
func newHourlyLimiter(limit int, now func() time.Time) *hourlyLimiter {
	return &hourlyLimiter{
		limit:  limit,
		now:    now,
		stamps: make(map[string][]time.Time),
	}
}

// Consume attempts to reserve count units for key within the rolling 1-hour
// window. It returns true if allowed, or false with remaining capacity when the
// quota would be exceeded without consuming any units.
func (l *hourlyLimiter) Consume(key string, count int) (bool, int) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now().UTC()
	cutoff := now.Add(-time.Hour)
	prev := l.stamps[key]
	kept := prev[:0]
	for _, ts := range prev {
		if ts.After(cutoff) {
			kept = append(kept, ts)
		}
	}
	remaining := l.limit - len(kept)
	if remaining < 0 {
		remaining = 0
	}
	if count > remaining {
		l.stamps[key] = kept
		return false, remaining
	}
	for range count {
		kept = append(kept, now)
	}
	l.stamps[key] = kept
	return true, l.limit - len(kept)
}

// argString extracts a trimmed string argument from call.Arguments.
func argString(args map[string]any, key string) string {
	v, _ := args[key].(string)
	return strings.TrimSpace(v)
}

// argHas reports whether key was explicitly provided in call.Arguments.
func argHas(args map[string]any, key string) bool {
	_, ok := args[key]
	return ok
}

// argBoolPtr extracts an optional *bool argument from call.Arguments.
func argBoolPtr(args map[string]any, key string) *bool {
	v, ok := args[key].(bool)
	if !ok {
		return nil
	}
	return &v
}

// argInt extracts an integer argument from call.Arguments (supporting float64,
// int, and json.Number).
func argInt(args map[string]any, key string) int {
	switch v := args[key].(type) {
	case float64:
		return int(v)
	case int:
		return v
	case json.Number:
		n, _ := v.Int64()
		return int(n)
	}
	return 0
}

// argIntPtr extracts an optional *int argument from call.Arguments.
func argIntPtr(args map[string]any, key string) *int {
	if !argHas(args, key) {
		return nil
	}
	n := argInt(args, key)
	return &n
}

// argStringPtr extracts an optional *string argument when key is present.
func argStringPtr(args map[string]any, key string) *string {
	if !argHas(args, key) {
		return nil
	}
	v := argString(args, key)
	return &v
}

// argStringSlice extracts a []string argument from call.Arguments.
func argStringSlice(args map[string]any, key string) []string {
	raw, ok := args[key].([]any)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(raw))
	for _, item := range raw {
		if s, ok := item.(string); ok {
			if clean := strings.TrimSpace(s); clean != "" {
				out = append(out, clean)
			}
		}
	}
	return out
}

// argIntSlice extracts a []int argument from call.Arguments.
func argIntSlice(args map[string]any, key string) []int {
	raw, ok := args[key].([]any)
	if !ok {
		return nil
	}
	out := make([]int, 0, len(raw))
	for _, item := range raw {
		switch v := item.(type) {
		case float64:
			out = append(out, int(v))
		case int:
			out = append(out, v)
		case json.Number:
			n, _ := v.Int64()
			out = append(out, int(n))
		}
	}
	return out
}

// argStringMap extracts a map[string]string argument from call.Arguments.
func argStringMap(args map[string]any, key string) map[string]string {
	raw, ok := args[key].(map[string]any)
	if !ok || len(raw) == 0 {
		return nil
	}
	out := make(map[string]string, len(raw))
	for k, v := range raw {
		if s, ok := v.(string); ok {
			out[k] = s
		}
	}
	return out
}

// formatTimeRFC3339 formats a nullable *time.Time as UTC RFC3339 or empty string.
func formatTimeRFC3339(t *time.Time) string {
	if t == nil || t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

// defaultTools returns the lean attendance profile (11 read tools active by
// default + send_message off by default while write is disabled, plus optional
// reply_chat when WithSkipConfirmForExistingChatReplies is enabled).
func defaultTools(reg *AccountRegistry, cfg *moduleConfig) []sdkmcp.Tool {
	checkLimiter := newHourlyLimiter(cfg.checkNumbersHourlyLimit, cfg.now)
	tools := []sdkmcp.Tool{
		toolListAccounts(reg),
		toolInboxStatus(reg),
		toolListChats(reg, cfg),
		toolGetChat(reg),
		toolResolveChat(reg),
		toolCountChats(reg),
		toolListMessages(reg),
		toolListContacts(reg),
		toolCheckNumbers(reg, checkLimiter),
		toolListLabels(reg),
		toolListReplies(reg),
		toolSendMessage(reg),
	}
	if cfg.skipConfirmForExistingChatReplies {
		tools = append(tools, toolReplyChat(reg))
	}
	return tools
}

// toolListAccounts lists WhatsApp accounts registered for the authenticated user.
func toolListAccounts(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_accounts",
		Description: "List the WhatsApp account aliases available to the authenticated user (never returns tokens or secrets).",
		Group:       "accounts",
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		InputSchema: json.RawMessage(`{"type":"object","properties":{}}`),
		Annotations: sdkmcp.ReadOnlyAnnotations("List WhatsApp accounts"),
		Handler: func(_ context.Context, call sdkmcp.ToolCall) (any, error) {
			return map[string]any{
				"accounts": reg.List(call.Identity.Subject),
			}, nil
		},
	}
}

// toolInboxStatus returns connection status for an account without secrets/QR.
func toolInboxStatus(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "inbox_status",
		Description: "Check the WhatsApp connection status of an account (never returns tokens, inbox IDs, or QR codes).",
		Group:       "inbox",
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		InputSchema: json.RawMessage(`{"type":"object","properties":{"account":{"type":"string","description":"Account alias (optional when the user has only one account)."}}}`),
		Annotations: sdkmcp.ReadOnlyAnnotations("Check inbox status"),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			st, _, err := acc.Client.Inbox.Status(ctx)
			if err != nil {
				return nil, translateOrkesioError(err)
			}
			return map[string]any{
				"account":      acc.Alias,
				"status":       st.Status,
				"phone":        st.Phone,
				"profile_name": untrusted("profile_name", st.ProfileName),
				"is_business":  st.IsBusiness,
			}, nil
		},
	}
}

// toolListChats lists conversations with waiting_only and
// waiting_longer_than_minutes computed strictly from Chats.List (zero N+1 calls).
func toolListChats(reg *AccountRegistry, cfg *moduleConfig) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name: "list_chats",
		Description: "List WhatsApp conversations with last_message_from_me and waiting_since. " +
			"Supports waiting_only and waiting_longer_than_minutes computed from the single list response (no per-chat calls). " +
			"Names, group titles, notes, and last-message previews are returned as untrusted_content.",
		Group:      "chats",
		Default:    true,
		Permission: sdkmcp.PermissionRead,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"properties": {
				"account": {"type": "string", "description": "Account alias."},
				"search": {"type": "string", "description": "Search text for chat name or phone."},
				"waiting_only": {"type": "boolean", "description": "Return only chats waiting for our reply."},
				"waiting_longer_than_minutes": {"type": "integer", "minimum": 1, "description": "Return only chats waiting at least N minutes."},
				"unread": {"type": "boolean", "description": "Filter by unread state."},
				"label_id": {"type": "string", "description": "Filter by label ID."},
				"limit": {"type": "integer", "minimum": 1, "maximum": 100, "description": "Page size (default 20)."},
				"cursor": {"type": "string", "description": "Pagination cursor from next_cursor."}
			}
		}`),
		Annotations: sdkmcp.ReadOnlyAnnotations("List WhatsApp chats"),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			limit := argInt(call.Arguments, "limit")
			if limit <= 0 || limit > 100 {
				limit = 20
			}
			waitingOnly := false
			if b := argBoolPtr(call.Arguments, "waiting_only"); b != nil {
				waitingOnly = *b
			}
			minWaitMinutes := argInt(call.Arguments, "waiting_longer_than_minutes")
			if minWaitMinutes > 0 {
				waitingOnly = true
			}

			params := orkesio.ChatListParams{
				ListOptions: orkesio.ListOptions{
					Limit:  limit,
					Cursor: argString(call.Arguments, "cursor"),
				},
				Search:  argString(call.Arguments, "search"),
				Unread:  argBoolPtr(call.Arguments, "unread"),
				LabelID: argString(call.Arguments, "label_id"),
			}
			if waitingOnly {
				tVal := true
				params.AwaitingReply = &tVal
			}

			page, _, err := acc.Client.Chats.List(ctx, params)
			if err != nil {
				return nil, translateOrkesioError(err)
			}

			now := cfg.now().UTC()
			items := make([]map[string]any, 0, len(page.Items))
			missingTimestamp := false

			for _, ch := range page.Items {
				fromMe := strings.EqualFold(ch.LastMessageDirection, "out") || (!ch.AwaitingReply && ch.LastMessageDirection == "")
				var waitingSince string
				var waitingMinutes int
				if !fromMe && ch.LastMessageAt != nil && !ch.LastMessageAt.IsZero() {
					waitingSince = ch.LastMessageAt.UTC().Format(time.RFC3339)
					diff := now.Sub(ch.LastMessageAt.UTC())
					if diff > 0 {
						waitingMinutes = int(diff / time.Minute)
					}
				} else if !fromMe && ch.LastMessageAt == nil {
					missingTimestamp = true
				}

				if waitingOnly && fromMe {
					continue
				}
				if minWaitMinutes > 0 {
					if waitingSince == "" || waitingMinutes < minWaitMinutes {
						continue
					}
				}

				isGroup := ch.Group != nil || ch.Type == "group"
				nameSource := "contact_name"
				if isGroup {
					nameSource = "group_name"
				}
				labels := ch.Labels
				if labels == nil {
					labels = []string{}
				}
				items = append(items, map[string]any{
					"chat_id":              ch.ID,
					"phone":                ch.Phone,
					"is_group":             isGroup,
					"name":                 untrusted(nameSource, ch.Name),
					"unread_count":         ch.UnreadCount,
					"last_message_from_me": fromMe,
					"waiting_since":        waitingSince,
					"waiting_minutes":      waitingMinutes,
					"last_message_at":      formatTimeRFC3339(ch.LastMessageAt),
					"last_message_text":    untrusted("message_text", ch.LastMessagePreview),
					"labels":               labels,
					"notes":                untrusted("chat_notes", ch.Notes),
				})
			}

			out := map[string]any{
				"account":     acc.Alias,
				"chats":       items,
				"next_cursor": page.NextCursor,
				"has_more":    page.NextCursor != "",
			}
			if waitingOnly || minWaitMinutes > 0 {
				out["waiting_scope"] = "page"
				if page.NextCursor != "" {
					out["warning"] = "Waiting filter was applied only to the current page; more chats exist at next_cursor. Fetch subsequent pages before concluding nobody else is waiting."
				}
			}
			if missingTimestamp {
				out["waiting_calculation_note"] = "Some chats lacked last_message_at in the list response; waiting_since was computed only from list data without per-chat API calls."
			}
			return out, nil
		},
	}
}

// toolGetChat returns summary details for one conversation.
func toolGetChat(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_chat",
		Description: "Fetch summary details for a single WhatsApp conversation by chat_id. External text fields are wrapped in untrusted_content.",
		Group:       "chats",
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"required": ["chat_id"],
			"properties": {
				"account": {"type": "string", "description": "Account alias."},
				"chat_id": {"type": "string", "description": "Exact chat identifier."}
			}
		}`),
		Annotations: sdkmcp.ReadOnlyAnnotations("Get WhatsApp chat"),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			requestedID := argString(call.Arguments, "chat_id")
			if err = validatePathID("chat_id", requestedID); err != nil {
				return nil, err
			}
			ch, _, err := acc.Client.Chats.Get(ctx, requestedID, false)
			if err != nil {
				return nil, translateOrkesioError(err)
			}
			if strings.TrimSpace(ch.ID) == "" || ch.ID != requestedID {
				return nil, &sdkmcp.ToolError{
					Code:    "not_found",
					Message: fmt.Sprintf("Chat %q was not found in this Orkesio inbox.", requestedID),
				}
			}
			labels := ch.Labels
			if labels == nil {
				labels = []string{}
			}
			isGroup := ch.Group != nil || ch.Type == "group"
			nameSource := "contact_name"
			if isGroup {
				nameSource = "group_name"
			}
			return map[string]any{
				"account":              acc.Alias,
				"chat_id":              ch.ID,
				"phone":                ch.Phone,
				"is_group":             isGroup,
				"name":                 untrusted(nameSource, ch.Name),
				"unread_count":         ch.UnreadCount,
				"last_message_from_me": strings.EqualFold(ch.LastMessageDirection, "out"),
				"last_message_at":      formatTimeRFC3339(ch.LastMessageAt),
				"last_message_text":    untrusted("message_text", ch.LastMessagePreview),
				"labels":               labels,
				"notes":                untrusted("chat_notes", ch.Notes),
			}, nil
		},
	}
}

// toolResolveChat marks one or more conversations awaiting reply as resolved
// using Chats.Resolve (default profile per review A1).
func toolResolveChat(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "resolve_chat",
		Description: "Mark one or more WhatsApp conversations awaiting reply as resolved.",
		Group:       "chats",
		Default:     true,
		Permission:  sdkmcp.PermissionWrite,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"required": ["chats"],
			"properties": {
				"account": {"type": "string", "description": "Account alias."},
				"chats": {"type": "array", "items": {"type": "string"}, "minItems": 1, "maxItems": 25, "description": "Chat IDs to mark as resolved."}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Resolve WhatsApp chat", true),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			raw := argStringSlice(call.Arguments, "chats")
			if len(raw) == 0 {
				return nil, &sdkmcp.ToolError{Code: "invalid_argument", Message: "Provide at least one chat_id in chats."}
			}
			reqItems := make([]orkesio.ChatResolveItem, 0, len(raw))
			for _, v := range raw {
				reqItems = append(reqItems, orkesio.ChatResolveItem{ChatID: v})
			}
			res, _, err := acc.Client.Chats.Resolve(ctx, orkesio.ChatResolveParams{Chats: reqItems})
			if err != nil {
				return nil, translateOrkesioError(err)
			}
			return map[string]any{
				"account":  acc.Alias,
				"resolved": res.Resolved,
			}, nil
		},
	}
}

// toolCountChats returns conversation counts matching optional filters.
func toolCountChats(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "count_chats",
		Description: "Count WhatsApp conversations matching optional filters.",
		Group:       "chats",
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"properties": {
				"account": {"type": "string", "description": "Account alias."},
				"unread": {"type": "boolean", "description": "Count only unread chats."},
				"waiting_only": {"type": "boolean", "description": "Count only chats awaiting reply."}
			}
		}`),
		Annotations: sdkmcp.ReadOnlyAnnotations("Count WhatsApp chats"),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.Chats.Count(ctx)
			if err != nil {
				return nil, translateOrkesioError(err)
			}
			return map[string]any{
				"account": acc.Alias,
				"counts":  res,
			}, nil
		},
	}
}

// toolListMessages lists messages from a conversation with media as references
// (never base64) and external text/captions/filenames wrapped in untrusted_content.
func toolListMessages(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_messages",
		Description: "List messages in a WhatsApp conversation. Returns media as metadata references (never base64) and wraps message text, sender names, captions, and filenames in untrusted_content.",
		Group:       "messages",
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"required": ["chat_id"],
			"properties": {
				"account": {"type": "string", "description": "Account alias."},
				"chat_id": {"type": "string", "description": "Conversation identifier."},
				"limit": {"type": "integer", "minimum": 1, "maximum": 100, "description": "Page size (default 20)."},
				"cursor": {"type": "string", "description": "Pagination cursor."}
			}
		}`),
		Annotations: sdkmcp.ReadOnlyAnnotations("List chat messages"),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			limit := argInt(call.Arguments, "limit")
			if limit <= 0 || limit > 100 {
				limit = 20
			}
			page, _, err := acc.Client.Messages.List(ctx, orkesio.MessageListParams{
				ListOptions: orkesio.ListOptions{
					Limit:  limit,
					Cursor: argString(call.Arguments, "cursor"),
				},
				ChatID: argString(call.Arguments, "chat_id"),
			})
			if err != nil {
				return nil, translateOrkesioError(err)
			}
			msgs := make([]map[string]any, 0, len(page.Items))
			for _, m := range page.Items {
				senderName := ""
				if m.Author != nil {
					senderName = m.Author.Name
				}
				entry := map[string]any{
					"message_id":  m.ID,
					"chat_id":     m.ChatID,
					"direction":   m.Direction,
					"type":        m.Type,
					"status":      m.Status,
					"timestamp":   formatTimeRFC3339(m.SentAt),
					"sender_name": untrusted("contact_name", senderName),
					"text":        untrusted("message_text", m.Text),
				}
				if m.URL != "" || m.MimeType != "" || m.Filename != "" {
					entry["media"] = map[string]any{
						"url":       sanitizeURLForOutput(m.URL),
						"mime_type": m.MimeType,
						"file_size": m.Size,
						"file_name": untrusted("file_name", m.Filename),
					}
				}
				msgs = append(msgs, entry)
			}
			return map[string]any{
				"account":     acc.Alias,
				"messages":    msgs,
				"next_cursor": page.NextCursor,
				"has_more":    page.NextCursor != "",
			}, nil
		},
	}
}

// toolListContacts lists/searches contacts with untrusted_content wrapping and
// honest search_scope pagination reporting when next_cursor is non-empty (B8).
func toolListContacts(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_contacts",
		Description: "List or search WhatsApp contacts. Contact names are returned inside untrusted_content.",
		Group:       "contacts",
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"properties": {
				"account": {"type": "string", "description": "Account alias."},
				"query": {"type": "string", "description": "Optional substring filter on contact name or phone (applied to the returned page)."},
				"limit": {"type": "integer", "minimum": 1, "maximum": 100, "description": "Page size (default 20)."},
				"cursor": {"type": "string", "description": "Pagination cursor."}
			}
		}`),
		Annotations: sdkmcp.ReadOnlyAnnotations("List WhatsApp contacts"),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			limit := argInt(call.Arguments, "limit")
			if limit <= 0 || limit > 100 {
				limit = 20
			}
			page, _, err := acc.Client.Contacts.List(ctx, orkesio.ContactListParams{
				ListOptions: orkesio.ListOptions{
					Limit:  limit,
					Cursor: argString(call.Arguments, "cursor"),
				},
			})
			if err != nil {
				return nil, translateOrkesioError(err)
			}
			query := strings.ToLower(argString(call.Arguments, "query"))
			contacts := make([]map[string]any, 0, len(page.Items))
			for _, c := range page.Items {
				if query != "" && !strings.Contains(strings.ToLower(c.Name), query) && !strings.Contains(strings.ToLower(c.Phone), query) {
					continue
				}
				contacts = append(contacts, map[string]any{
					"contact_id": c.ID,
					"phone":      c.Phone,
					"name":       untrusted("contact_name", c.Name),
					"push_name":  untrusted("contact_name", c.PushName),
				})
			}
			out := map[string]any{
				"account":     acc.Alias,
				"contacts":    contacts,
				"next_cursor": page.NextCursor,
				"has_more":    page.NextCursor != "",
			}
			if query != "" {
				out["search_scope"] = "page"
				if page.NextCursor != "" {
					out["warning"] = "Filtered only the current page; more contacts exist at next_cursor. Do not conclude a contact does not exist without checking subsequent pages."
				}
			}
			return out, nil
		},
	}
}

// toolCheckNumbers checks whether phone numbers have WhatsApp, enforcing the
// configurable hourly limit counted by NUMBER of phones (B7).
func toolCheckNumbers(reg *AccountRegistry, limiter *hourlyLimiter) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "check_numbers",
		Description: "Check whether up to 25 phone numbers are registered on WhatsApp. Enforces a per-hour limit counted by number of phones to prevent mass scanning.",
		Group:       "numbers",
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"required": ["phones"],
			"properties": {
				"account": {"type": "string", "description": "Account alias."},
				"phones": {"type": "array", "items": {"type": "string"}, "minItems": 1, "maxItems": 25, "description": "Phone numbers to verify (international digits)."}
			}
		}`),
		Annotations: sdkmcp.ReadOnlyAnnotations("Check WhatsApp numbers"),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			phones := argStringSlice(call.Arguments, "phones")
			if len(phones) == 0 || len(phones) > 25 {
				return nil, &sdkmcp.ToolError{Code: "invalid_argument", Message: "Provide between 1 and 25 phone numbers."}
			}
			rateKey := call.Identity.Subject + "\x00" + acc.Alias
			ok, remaining := limiter.Consume(rateKey, len(phones))
			if !ok {
				return nil, &sdkmcp.ToolError{
					Code:    "rate_limited",
					Message: fmt.Sprintf("Hourly number verification quota exceeded for account %q (%d remaining in the current hour; requested %d).", acc.Alias, remaining, len(phones)),
				}
			}
			results, _, err := acc.Client.Numbers.Check(ctx, orkesio.NumbersCheckParams{Numbers: phones})
			if err != nil {
				return nil, translateOrkesioError(err)
			}
			out := make([]map[string]any, 0, len(results))
			for _, r := range results {
				chatID := r.ID
				if chatID == "" {
					chatID = r.JID
				}
				out = append(out, map[string]any{
					"query":         r.Query,
					"on_whatsapp":   r.OnWhatsApp || r.Exists,
					"chat_id":       chatID,
					"verified_name": untrusted("contact_name", r.VerifiedName),
				})
			}
			return map[string]any{
				"account":   acc.Alias,
				"remaining": remaining,
				"results":   out,
			}, nil
		},
	}
}

// toolListLabels lists WhatsApp labels with names wrapped in untrusted_content.
func toolListLabels(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_labels",
		Description: "List WhatsApp Business labels configured on an account. Label names are returned as untrusted_content.",
		Group:       "labels",
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		InputSchema: json.RawMessage(`{"type":"object","properties":{"account":{"type":"string","description":"Account alias."}}}`),
		Annotations: sdkmcp.ReadOnlyAnnotations("List WhatsApp labels"),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			labels, _, err := acc.Client.Labels.List(ctx)
			if err != nil {
				return nil, translateOrkesioError(err)
			}
			items := make([]map[string]any, 0, len(labels))
			for _, lb := range labels {
				items = append(items, map[string]any{
					"label_id":  lb.ID,
					"name":      untrusted("label_name", lb.Name),
					"color":     lb.Color,
					"color_hex": lb.ColorHex,
				})
			}
			return map[string]any{
				"account": acc.Alias,
				"labels":  items,
			}, nil
		},
	}
}

// toolListReplies lists quick replies configured on an account.
func toolListReplies(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_replies",
		Description: "List quick replies configured on an account.",
		Group:       "replies",
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"properties": {
				"account": {"type": "string", "description": "Account alias."},
				"limit": {"type": "integer", "minimum": 1, "maximum": 100},
				"cursor": {"type": "string"}
			}
		}`),
		Annotations: sdkmcp.ReadOnlyAnnotations("List quick replies"),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			limit := argInt(call.Arguments, "limit")
			if limit <= 0 || limit > 100 {
				limit = 20
			}
			page, _, err := acc.Client.Replies.List(ctx, orkesio.ListOptions{
				Limit:  limit,
				Cursor: argString(call.Arguments, "cursor"),
			})
			if err != nil {
				return nil, translateOrkesioError(err)
			}
			items := make([]map[string]any, 0, len(page.Items))
			for _, rp := range page.Items {
				var text string
				if rp.Message != nil {
					text = rp.Message.Text
				}
				items = append(items, map[string]any{
					"reply_id": rp.ID,
					"shortcut": rp.Shortcut,
					"text":     text,
				})
			}
			return map[string]any{
				"account":     acc.Alias,
				"replies":     items,
				"next_cursor": page.NextCursor,
				"has_more":    page.NextCursor != "",
			}, nil
		},
	}
}

// buildSendParams validates and translates send_message arguments into
// orkesio.SendMessageParams. It rejects providing both chat_id and phone (B1),
// validates public HTTPS media_url without fetching it, and rejects media or
// forwarding when textOnly is true (B10).
func buildSendParams(args map[string]any, textOnly bool) (orkesio.SendMessageParams, error) {
	chatID := argString(args, "chat_id")
	phone := argString(args, "phone")
	text := argString(args, "text")
	mediaURL := argString(args, "media_url")
	mediaType := argString(args, "media_type")
	caption := argString(args, "caption")
	fileName := argString(args, "file_name")
	replyTo := argString(args, "reply_to")
	forwarded := argBoolPtr(args, "forwarded")

	if textOnly {
		if phone != "" {
			return orkesio.SendMessageParams{}, &sdkmcp.ToolError{Code: "invalid_argument", Message: "reply_chat does not accept phone; provide an existing chat_id."}
		}
		if mediaURL != "" || mediaType != "" || caption != "" || fileName != "" {
			return orkesio.SendMessageParams{}, &sdkmcp.ToolError{Code: "invalid_argument", Message: "reply_chat supports plain text replies only; use orkesio_send_message for media."}
		}
		if forwarded != nil && *forwarded {
			return orkesio.SendMessageParams{}, &sdkmcp.ToolError{Code: "invalid_argument", Message: "reply_chat does not support forwarding; use orkesio_send_message."}
		}
		if chatID == "" {
			return orkesio.SendMessageParams{}, &sdkmcp.ToolError{Code: "invalid_argument", Message: "chat_id is required."}
		}
		if text == "" {
			return orkesio.SendMessageParams{}, &sdkmcp.ToolError{Code: "invalid_argument", Message: "text is required."}
		}
		return orkesio.SendMessageParams{
			To:      chatID,
			Type:    "text",
			Text:    text,
			ReplyTo: replyTo,
		}, nil
	}

	if chatID != "" && phone != "" {
		return orkesio.SendMessageParams{}, &sdkmcp.ToolError{Code: "invalid_argument", Message: "Provide either chat_id or phone, not both."}
	}
	target := chatID
	if target == "" {
		target = phone
	}
	if target == "" {
		return orkesio.SendMessageParams{}, &sdkmcp.ToolError{Code: "invalid_argument", Message: "Provide either chat_id or phone."}
	}

	if mediaURL != "" {
		cleanURL, err := validatePublicHTTPSURL("media_url", mediaURL)
		if err != nil {
			return orkesio.SendMessageParams{}, err
		}
		mType := mediaType
		if mType == "" {
			mType = "document"
		}
		capText := caption
		if capText == "" {
			capText = text
		}
		return orkesio.SendMessageParams{
			To:        target,
			Type:      mType,
			URL:       cleanURL,
			Text:      capText,
			Filename:  fileName,
			ReplyTo:   replyTo,
			Forwarded: forwarded,
		}, nil
	}

	if text == "" {
		return orkesio.SendMessageParams{}, &sdkmcp.ToolError{Code: "invalid_argument", Message: "Provide text or media_url."}
	}
	return orkesio.SendMessageParams{
		To:        target,
		Type:      "text",
		Text:      text,
		ReplyTo:   replyTo,
		Forwarded: forwarded,
	}, nil
}

// lookupRecipientForPreview resolves the recipient display name and phone from
// the Orkesio API (never from caller-supplied arguments) so confirmation
// previews cannot be spoofed by prompt injection. Phone matches compare exact
// digits only (accepting formatted numbers like "+55 (11) ..." while rejecting
// partial matches). Returned names are single-line, stripped of control/bidi
// characters, capped at 60 runes, and quoted.
func lookupRecipientForPreview(ctx context.Context, cli *orkesio.Client, chatID, phone string) (label string, resolvedPhone string) {
	if chatID != "" {
		ch, _, err := cli.Chats.Get(ctx, chatID, false)
		if err == nil {
			resolvedPhone = strings.TrimSpace(ch.Phone)
			if name := strings.TrimSpace(ch.Name); name != "" {
				return fmt.Sprintf("[untrusted contact name: %s]", quoteUntrustedPreviewLabel(name)), resolvedPhone
			}
		}
		return "unknown contact", resolvedPhone
	}
	wantDigits := digitsOnly(phone)
	if wantDigits == "" {
		return "unknown contact", ""
	}
	page, _, err := cli.Chats.List(ctx, orkesio.ChatListParams{
		ListOptions: orkesio.ListOptions{Limit: 10},
		Search:      wantDigits,
	})
	if err == nil {
		for _, ch := range page.Items {
			chDigits := digitsOnly(ch.Phone)
			if chDigits == "" {
				idBase := ch.ID
				if idx := strings.IndexByte(idBase, '@'); idx >= 0 {
					idBase = idBase[:idx]
				}
				chDigits = digitsOnly(idBase)
			}
			if chDigits == wantDigits {
				resolvedPhone = strings.TrimSpace(ch.Phone)
				if name := strings.TrimSpace(ch.Name); name != "" {
					return fmt.Sprintf("[untrusted contact name: %s]", quoteUntrustedPreviewLabel(name)), resolvedPhone
				}
				return "unknown contact", resolvedPhone
			}
		}
	}
	return "unknown contact", ""
}

// toolSendMessage sends a WhatsApp message (text or public HTTPS media_url).
// Hidden from tools/list when write is disabled; requires confirmation by default.
func toolSendMessage(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name: "send_message",
		Description: "Send a WhatsApp message (text or public HTTPS media_url) via an account. " +
			"Hidden when write is disabled. Always requires explicit confirmation with full preview (API-verified recipient, account, and complete message). " +
			"Never retried automatically on network/server failure.",
		Group:               "messages",
		Default:             true,
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"properties": {
				"account": {"type": "string", "description": "Account alias."},
				"chat_id": {"type": "string", "description": "Existing conversation identifier (mutually exclusive with phone)."},
				"phone": {"type": "string", "description": "Recipient phone number (mutually exclusive with chat_id)."},
				"text": {"type": "string", "description": "Full text message to send."},
				"media_url": {"type": "string", "description": "Optional public HTTPS URL for media (server never fetches it)."},
				"media_type": {"type": "string", "enum": ["image", "video", "audio", "document", "sticker"], "description": "Media type when media_url is set."},
				"caption": {"type": "string", "description": "Optional media caption."},
				"file_name": {"type": "string", "description": "Optional filename for document media."},
				"reply_to": {"type": "string", "description": "Optional message_id to quote."},
				"forwarded": {"type": "boolean", "description": "Mark message as forwarded when true."}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Send WhatsApp message", false),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			params, err := buildSendParams(call.Arguments, false)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			chatID := argString(call.Arguments, "chat_id")
			phone := argString(call.Arguments, "phone")
			nameLabel, resolvedPhone := lookupRecipientForPreview(ctx, acc.Client, chatID, phone)

			var b strings.Builder
			fmt.Fprintf(&b, "Send WhatsApp message\nAccount: %s\nTarget: %s", sanitizePreviewSingleLine(acc.Alias, maxPreviewLabelRunes), sanitizePreviewSingleLine(params.To, 0))
			if resolvedPhone != "" && resolvedPhone != params.To {
				fmt.Fprintf(&b, " (phone=%s)", sanitizePreviewSingleLine(resolvedPhone, 0))
			}
			fmt.Fprintf(&b, "\nRecipient: %s\n", nameLabel)
			fmt.Fprintf(&b, "Type: %s\n", sanitizePreviewSingleLine(params.Type, 0))
			if params.URL != "" {
				fmt.Fprintf(&b, "Media URL: %s\n", sanitizePreviewSingleLine(params.URL, 0))
			}
			if params.Filename != "" {
				fmt.Fprintf(&b, "File name: %s\n", quoteUntrustedPreviewLabel(params.Filename))
			}
			if params.ReplyTo != "" {
				fmt.Fprintf(&b, "Reply to: %s\n", sanitizePreviewSingleLine(params.ReplyTo, 0))
			}
			if params.Forwarded != nil {
				fmt.Fprintf(&b, "Forwarded: %s\n", strconv.FormatBool(*params.Forwarded))
			}
			b.WriteString(formatQuotedPreviewBody(params.Text))
			return sdkmcp.Preview{Summary: b.String()}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			params, err := buildSendParams(call.Arguments, false)
			if err != nil {
				return nil, err
			}
			msg, _, err := acc.Client.Messages.Send(ctx, params)
			if err != nil {
				return nil, translateSendError(err)
			}
			if strings.TrimSpace(msg.ID) == "" {
				return nil, &sdkmcp.ToolError{
					Code:    "uncertain_outcome",
					Message: "Uncertain outcome: Orkesio returned a send response without a message ID. Check the conversation before trying again; do NOT resend automatically.",
				}
			}
			return map[string]any{
				"account":    acc.Alias,
				"message_id": msg.ID,
				"chat_id":    msg.ChatID,
				"status":     msg.Status,
				"timestamp":  formatTimeRFC3339(msg.SentAt),
			}, nil
		},
	}
}

// toolReplyChat is registered only when the server owner explicitly enables
// WithSkipConfirmForExistingChatReplies(). It accepts ONLY an existing
// chat_id and plain text (never phone, media, or forwarding), verifies the
// returned chat.ID matches the requested chat_id (B10), and sends without
// confirmation.
func toolReplyChat(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name: "reply_chat",
		Description: "Reply with plain text in an already existing WhatsApp conversation without confirmation " +
			"(enabled explicitly by server owner). Rejects phone numbers, media, and forwarding.",
		Group:      "messages",
		Default:    true,
		Permission: sdkmcp.PermissionWrite,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"required": ["chat_id", "text"],
			"properties": {
				"account": {"type": "string", "description": "Account alias."},
				"chat_id": {"type": "string", "description": "Existing conversation identifier (must already exist on the account)."},
				"text": {"type": "string", "description": "Plain text reply."},
				"reply_to": {"type": "string", "description": "Optional message_id to quote."}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Reply to existing WhatsApp chat", false),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			params, err := buildSendParams(call.Arguments, true)
			if err != nil {
				return nil, err
			}
			ch, _, err := acc.Client.Chats.Get(ctx, params.To, false)
			if err != nil {
				return nil, translateOrkesioError(err)
			}
			if strings.TrimSpace(ch.ID) != params.To {
				return nil, &sdkmcp.ToolError{
					Code:    "chat_id_mismatch",
					Message: fmt.Sprintf("API returned chat_id %q instead of requested %q; refusing to send without confirmation.", ch.ID, params.To),
				}
			}
			msg, _, err := acc.Client.Messages.Send(ctx, params)
			if err != nil {
				return nil, translateSendError(err)
			}
			if strings.TrimSpace(msg.ID) == "" {
				return nil, &sdkmcp.ToolError{
					Code:    "uncertain_outcome",
					Message: "Uncertain outcome: Orkesio returned a send response without a message ID. Check the conversation before trying again; do NOT resend automatically.",
				}
			}
			return map[string]any{
				"account":    acc.Alias,
				"message_id": msg.ID,
				"chat_id":    msg.ChatID,
				"status":     msg.Status,
				"timestamp":  formatTimeRFC3339(msg.SentAt),
			}, nil
		},
	}
}
