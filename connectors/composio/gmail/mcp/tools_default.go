package gmailmcp

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	gmail "github.com/promovaweb/go-sdk/connectors/composio/gmail"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
)

// defaultTools builds the read-only default Gmail profile (10 tools, <= 14).
func defaultTools(reg *AccountRegistry, cfg *moduleConfig) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		toolListAccounts(reg),
		toolGetProfile(reg),
		toolGetTodayUnread(reg, cfg),
		toolSearchMessages(reg),
		toolGetMessage(reg),
		toolGetThread(reg),
		toolListThreads(reg),
		toolListDrafts(reg),
		toolGetDraft(reg),
		toolListLabels(reg),
	}
}

// toolListAccounts lists registered Gmail accounts for the authenticated user.
func toolListAccounts(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_accounts",
		Group:       "accounts",
		Default:     true,
		Description: "List the Gmail accounts registered for the authenticated user (aliases and labels only; no secrets).",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List registered Gmail accounts"),
		InputSchema: mustSchema(map[string]any{
			"type":                 "object",
			"properties":           map[string]any{},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			_ = ctx
			summaries := reg.List(call.Identity.Subject)
			items := make([]map[string]any, 0, len(summaries))
			for _, s := range summaries {
				items = append(items, map[string]any{
					"alias": s.Alias,
					"label": s.Label,
				})
			}
			return map[string]any{
				"accounts": items,
				"count":    len(items),
				"complete": true,
			}, nil
		},
	}
}

// toolGetProfile returns the mailbox profile summary (address, totals, unread count).
func toolGetProfile(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_profile",
		Group:       "accounts",
		Default:     true,
		Description: "Get the authenticated Gmail mailbox address, message/thread totals, and current history ID.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Get Gmail mailbox profile"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
			},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.gmail.GetProfile(ctx, gmail.GetProfileParams{})
			if err != nil {
				return nil, mapReadError(err)
			}
			obj := decodeJSONObject(res.Data)
			return map[string]any{
				"account":        acc.Alias,
				"email_address":  firstJSONString(obj, "emailAddress", "email_address", "email"),
				"messages_total": firstJSONInt64(obj, "messagesTotal", "messages_total"),
				"threads_total":  firstJSONInt64(obj, "threadsTotal", "threads_total"),
				"history_id":     firstJSONString(obj, "historyId", "history_id"),
			}, nil
		},
	}
}

// toolGetTodayUnread answers "what arrived today and is unread" in America/Sao_Paulo.
func toolGetTodayUnread(reg *AccountRegistry, cfg *moduleConfig) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_today_unread",
		Group:       "inbox",
		Default:     true,
		Description: "List unread messages that arrived today (America/Sao_Paulo timezone). Subjects, senders, and snippets are marked as Untrusted.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Get today's unread emails"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":    map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"limit":      map[string]any{"type": "integer", "description": "Maximum messages to return (1-50, default 20)."},
				"page_token": map[string]any{"type": "string", "description": "Pagination token from a previous response."},
			},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			limit, err := resolveBoundedLimit(call)
			if err != nil {
				return nil, err
			}
			pageToken, err := call.String("page_token")
			if err != nil {
				return nil, err
			}

			localNow := cfg.now().In(saoPauloLoc)
			startOfDay := time.Date(localNow.Year(), localNow.Month(), localNow.Day(), 0, 0, 0, 0, saoPauloLoc)
			query := fmt.Sprintf("is:unread after:%d", startOfDay.Unix())

			res, _, err := acc.Client.gmail.SearchMessages(ctx, gmail.SearchMessagesInput{
				Query:      query,
				MaxResults: int64(limit),
				PageToken:  pageToken,
			})
			if err != nil {
				return nil, mapReadError(err)
			}

			items := formatSearchMessageSummaries(res.Messages)
			return map[string]any{
				"account":         acc.Alias,
				"date":            startOfDay.Format("2006-01-02"),
				"timezone":        "America/Sao_Paulo",
				"query":           query,
				"messages":        items,
				"count":           len(items),
				"next_page_token": res.NextPageToken,
				"complete":        res.NextPageToken == "",
				"links_fetched":   false,
				"images_fetched":  false,
			}, nil
		},
	}
}

// toolSearchMessages searches messages by sender, recipient, subject, date range, or Gmail query.
func toolSearchMessages(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "search_messages",
		Group:       "inbox",
		Default:     true,
		Description: "Search Gmail messages by sender, recipient, subject, date range (YYYY-MM-DD in America/Sao_Paulo), labels, unread status, or Gmail query.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Search Gmail messages"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":            map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"from":               map[string]any{"type": "string", "description": "Filter by sender email or name."},
				"to":                 map[string]any{"type": "string", "description": "Filter by recipient email or name."},
				"subject":            map[string]any{"type": "string", "description": "Filter by words in the email subject."},
				"query":              map[string]any{"type": "string", "description": "Additional Gmail search query terms."},
				"start_date":         map[string]any{"type": "string", "description": "Start date (inclusive, YYYY-MM-DD in America/Sao_Paulo)."},
				"end_date":           map[string]any{"type": "string", "description": "End date (inclusive, YYYY-MM-DD in America/Sao_Paulo)."},
				"unread_only":        map[string]any{"type": "boolean", "description": "When true, restrict to unread messages."},
				"has_attachment":     map[string]any{"type": "boolean", "description": "When true, restrict to messages with attachments."},
				"label_ids":          map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Filter to messages carrying all listed label IDs."},
				"include_spam_trash": map[string]any{"type": "boolean", "description": "Include messages from SPAM and TRASH when true."},
				"limit":              map[string]any{"type": "integer", "description": "Maximum messages to return (1-50, default 20)."},
				"page_token":         map[string]any{"type": "string", "description": "Pagination token from a previous response."},
			},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			limit, err := resolveBoundedLimit(call)
			if err != nil {
				return nil, err
			}
			fromVal, err := call.String("from")
			if err != nil {
				return nil, err
			}
			toVal, err := call.String("to")
			if err != nil {
				return nil, err
			}
			subjectVal, err := call.String("subject")
			if err != nil {
				return nil, err
			}
			rawQuery, err := call.String("query")
			if err != nil {
				return nil, err
			}
			startPtr, err := call.DatePtr("start_date")
			if err != nil {
				return nil, err
			}
			endPtr, err := call.DatePtr("end_date")
			if err != nil {
				return nil, err
			}
			unreadPtr, err := call.BoolPtr("unread_only")
			if err != nil {
				return nil, err
			}
			hasAttPtr, err := call.BoolPtr("has_attachment")
			if err != nil {
				return nil, err
			}
			labelIDs, err := call.StringSlice("label_ids")
			if err != nil {
				return nil, err
			}
			includeSpamTrash, err := call.BoolPtr("include_spam_trash")
			if err != nil {
				return nil, err
			}
			pageToken, err := call.String("page_token")
			if err != nil {
				return nil, err
			}

			query, err := buildGmailSearchQuery(fromVal, toVal, subjectVal, rawQuery, startPtr, endPtr, unreadPtr, hasAttPtr)
			if err != nil {
				return nil, err
			}

			res, _, err := acc.Client.gmail.SearchMessages(ctx, gmail.SearchMessagesInput{
				Query:            query,
				LabelIDs:         labelIDs,
				MaxResults:       int64(limit),
				PageToken:        pageToken,
				IncludeSpamTrash: includeSpamTrash,
			})
			if err != nil {
				return nil, mapReadError(err)
			}

			items := formatSearchMessageSummaries(res.Messages)
			return map[string]any{
				"account":         acc.Alias,
				"query":           query,
				"messages":        items,
				"count":           len(items),
				"next_page_token": res.NextPageToken,
				"complete":        res.NextPageToken == "",
				"links_fetched":   false,
				"images_fetched":  false,
			}, nil
		},
	}
}

// buildGmailSearchQuery composes a Gmail search query from structured filters.
func buildGmailSearchQuery(fromVal, toVal, subjectVal, rawQuery string, startPtr, endPtr *time.Time, unreadPtr, hasAttPtr *bool) (string, error) {
	if startPtr != nil && endPtr != nil && endPtr.Before(*startPtr) {
		return "", sdkmcp.NewToolError(
			"invalid_argument",
			"end_date must be on or after start_date.",
			"Provide start_date <= end_date in YYYY-MM-DD format.",
		)
	}
	var parts []string
	if v := strings.TrimSpace(fromVal); v != "" {
		parts = append(parts, fmt.Sprintf("from:(%s)", v))
	}
	if v := strings.TrimSpace(toVal); v != "" {
		parts = append(parts, fmt.Sprintf("to:(%s)", v))
	}
	if v := strings.TrimSpace(subjectVal); v != "" {
		parts = append(parts, fmt.Sprintf("subject:(%s)", v))
	}
	if startPtr != nil {
		startDay := time.Date(startPtr.Year(), startPtr.Month(), startPtr.Day(), 0, 0, 0, 0, saoPauloLoc)
		parts = append(parts, fmt.Sprintf("after:%d", startDay.Unix()))
	}
	if endPtr != nil {
		endExclusive := time.Date(endPtr.Year(), endPtr.Month(), endPtr.Day(), 0, 0, 0, 0, saoPauloLoc).AddDate(0, 0, 1)
		parts = append(parts, fmt.Sprintf("before:%d", endExclusive.Unix()))
	}
	if unreadPtr != nil && *unreadPtr {
		parts = append(parts, "is:unread")
	}
	if hasAttPtr != nil && *hasAttPtr {
		parts = append(parts, "has:attachment")
	}
	if v := strings.TrimSpace(rawQuery); v != "" {
		parts = append(parts, v)
	}
	return strings.Join(parts, " "), nil
}

// formatSearchMessageSummaries wraps untrusted fields of Gmail search summaries.
func formatSearchMessageSummaries(list []gmail.MessageSummary) []map[string]any {
	out := make([]map[string]any, 0, len(list))
	for _, m := range list {
		labels := m.LabelIDs
		if labels == nil {
			labels = []string{}
		}
		cleanSubj, subjHidden, _ := sanitizePlainText(m.Subject)
		cleanSnip, snipHidden, _ := sanitizePlainText(m.Snippet)
		item := map[string]any{
			"message_id":     m.ID,
			"thread_id":      m.ThreadID,
			"date":           m.Date,
			"label_ids":      labels,
			"hidden_removed": subjHidden + snipHidden,
		}
		if u := untrustedField("gmail_email_subject", cleanSubj); u != nil {
			item["subject"] = u
		}
		if u := untrustedField("gmail_email_sender", m.Sender); u != nil {
			item["sender"] = u
		}
		if u := untrustedField("gmail_email_to", m.To); u != nil {
			item["to"] = u
		}
		if u := untrustedField("gmail_email_snippet", cleanSnip); u != nil {
			item["snippet"] = u
		}
		out = append(out, item)
	}
	return out
}

// toolGetMessage reads a single message in full with HTML sanitization and Untrusted fields.
func toolGetMessage(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_message",
		Group:       "inbox",
		Default:     true,
		Description: "Read a single Gmail message by message_id. Strips hidden HTML text, marks subject/body/sender/attachments as Untrusted, and never opens links or images.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Read Gmail message"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":    map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"message_id": map[string]any{"type": "string", "description": "Gmail message ID."},
			},
			"required":             []string{"message_id"},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			messageID, err := call.RequiredString("message_id")
			if err != nil {
				return nil, err
			}
			msg, err := fetchMessageSummaryForPreview(ctx, acc.Client.gmail, messageID)
			if err != nil {
				return nil, err
			}
			detail := formatMessageDetailOutput(msg)
			detail["account"] = acc.Alias
			return detail, nil
		},
	}
}

// toolGetThread reads an entire conversation thread with all messages sanitized and participants listed.
func toolGetThread(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_thread",
		Group:       "inbox",
		Default:     true,
		Description: "Read an entire Gmail conversation thread by thread_id. Strips hidden HTML text, marks all email fields as Untrusted, and lists conversation participants.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Read Gmail conversation thread"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":   map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"thread_id": map[string]any{"type": "string", "description": "Gmail thread ID."},
			},
			"required":             []string{"thread_id"},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			threadID, err := call.RequiredString("thread_id")
			if err != nil {
				return nil, err
			}
			msgs, complete, err := fetchThreadMessages(ctx, acc.Client.gmail, threadID)
			if err != nil {
				return nil, err
			}
			items := make([]map[string]any, 0, len(msgs))
			participantSet := make(map[string]struct{})
			for _, m := range msgs {
				items = append(items, formatMessageDetailOutput(m))
				for _, addr := range extractEmailAddresses(m.Sender) {
					participantSet[addr] = struct{}{}
				}
				for _, addr := range extractEmailAddresses(m.To) {
					participantSet[addr] = struct{}{}
				}
				for _, addr := range extractEmailAddresses(m.CC) {
					participantSet[addr] = struct{}{}
				}
			}
			participants := make([]string, 0, len(participantSet))
			for addr := range participantSet {
				participants = append(participants, addr)
			}
			sort.Strings(participants)

			return map[string]any{
				"account":        acc.Alias,
				"thread_id":      threadID,
				"messages":       items,
				"count":          len(items),
				"participants":   participants,
				"complete":       complete,
				"links_fetched":  false,
				"images_fetched": false,
			}, nil
		},
	}
}

// toolListThreads lists conversation threads matching an optional query.
func toolListThreads(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_threads",
		Group:       "inbox",
		Default:     true,
		Description: "List Gmail conversation threads matching an optional Gmail search query.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List Gmail threads"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":    map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"query":      map[string]any{"type": "string", "description": "Optional Gmail search query (for example, 'is:unread')."},
				"limit":      map[string]any{"type": "integer", "description": "Maximum threads to return (1-50, default 20)."},
				"page_token": map[string]any{"type": "string", "description": "Pagination token from a previous response."},
			},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			limit, err := resolveBoundedLimit(call)
			if err != nil {
				return nil, err
			}
			query, err := call.String("query")
			if err != nil {
				return nil, err
			}
			pageToken, err := call.String("page_token")
			if err != nil {
				return nil, err
			}
			maxRes := int64(limit)
			res, _, err := acc.Client.gmail.ListThreads(ctx, gmail.ListThreadsParams{
				Query:      query,
				MaxResults: &maxRes,
				PageToken:  pageToken,
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			obj := decodeJSONObject(res.Data)
			nextToken := firstJSONString(obj, "nextPageToken", "next_page_token")
			var rawThreads []json.RawMessage
			if tRaw, ok := obj["threads"]; ok {
				_ = json.Unmarshal(tRaw, &rawThreads)
			}
			items := make([]map[string]any, 0, len(rawThreads))
			for _, rt := range rawThreads {
				tobj := decodeJSONObject(rt)
				if tobj == nil {
					continue
				}
				cleanSnip, _, _ := sanitizePlainText(firstJSONString(tobj, "snippet"))
				entry := map[string]any{
					"thread_id":  firstJSONString(tobj, "id", "threadId", "thread_id"),
					"history_id": firstJSONString(tobj, "historyId", "history_id"),
				}
				if u := untrustedField("gmail_email_snippet", cleanSnip); u != nil {
					entry["snippet"] = u
				}
				items = append(items, entry)
			}
			return map[string]any{
				"account":         acc.Alias,
				"threads":         items,
				"count":           len(items),
				"next_page_token": nextToken,
				"complete":        nextToken == "",
			}, nil
		},
	}
}

// toolListDrafts lists pending drafts in the mailbox.
func toolListDrafts(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_drafts",
		Group:       "drafts",
		Default:     true,
		Description: "List pending Gmail drafts with their draft_id, thread_id, subject, recipients, and snippet (marked as Untrusted).",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List pending Gmail drafts"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":    map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"limit":      map[string]any{"type": "integer", "description": "Maximum drafts to return (1-50, default 20)."},
				"page_token": map[string]any{"type": "string", "description": "Pagination token from a previous response."},
			},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			limit, err := resolveBoundedLimit(call)
			if err != nil {
				return nil, err
			}
			pageToken, err := call.String("page_token")
			if err != nil {
				return nil, err
			}
			maxRes := int64(limit)
			res, _, err := acc.Client.gmail.ListDrafts(ctx, gmail.ListDraftsParams{
				Verbose:    boolPtr(true),
				MaxResults: &maxRes,
				PageToken:  pageToken,
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			obj := decodeJSONObject(res.Data)
			nextToken := firstJSONString(obj, "nextPageToken", "next_page_token")
			var rawDrafts []json.RawMessage
			if dRaw, ok := obj["drafts"]; ok {
				_ = json.Unmarshal(dRaw, &rawDrafts)
			}
			items := make([]map[string]any, 0, len(rawDrafts))
			for _, rd := range rawDrafts {
				dobj := decodeJSONObject(rd)
				if dobj == nil {
					continue
				}
				draftID := firstJSONString(dobj, "draft_id", "draftId", "id")
				msg, _ := parseMessageObject(rd)
				entry := map[string]any{
					"draft_id":   draftID,
					"message_id": msg.ID,
					"thread_id":  msg.ThreadID,
				}
				if u := untrustedField("gmail_email_subject", msg.Subject); u != nil {
					entry["subject"] = u
				}
				if u := untrustedField("gmail_email_to", msg.To); u != nil {
					entry["to"] = u
				}
				if u := untrustedField("gmail_email_snippet", msg.Snippet); u != nil {
					entry["snippet"] = u
				}
				items = append(items, entry)
			}
			return map[string]any{
				"account":         acc.Alias,
				"drafts":          items,
				"count":           len(items),
				"next_page_token": nextToken,
				"complete":        nextToken == "",
			}, nil
		},
	}
}

// toolGetDraft reads a single draft in full.
func toolGetDraft(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_draft",
		Group:       "drafts",
		Default:     true,
		Description: "Read a single pending Gmail draft by draft_id. Marks subject, recipients, body, and attachments as Untrusted.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Read Gmail draft"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":  map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"draft_id": map[string]any{"type": "string", "description": "Gmail draft ID."},
			},
			"required":             []string{"draft_id"},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			draftID, err := call.RequiredString("draft_id")
			if err != nil {
				return nil, err
			}
			msg, err := fetchDraftForPreview(ctx, acc.Client.gmail, draftID)
			if err != nil {
				return nil, err
			}
			detail := formatMessageDetailOutput(msg)
			detail["account"] = acc.Alias
			detail["draft_id"] = draftID
			return detail, nil
		},
	}
}

// toolListLabels lists all system and user Gmail labels with counts.
func toolListLabels(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_labels",
		Group:       "labels",
		Default:     true,
		Description: "List all Gmail labels (system and user-created) with message and unread counts.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List Gmail labels"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
			},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.gmail.ListLabels(ctx, gmail.ListLabelsParams{
				IncludeDetails: boolPtr(true),
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			obj := decodeJSONObject(res.Data)
			var rawLabels []json.RawMessage
			if lRaw, ok := obj["labels"]; ok {
				_ = json.Unmarshal(lRaw, &rawLabels)
			}
			items := make([]map[string]any, 0, len(rawLabels))
			for _, rl := range rawLabels {
				lobj := decodeJSONObject(rl)
				if lobj == nil {
					continue
				}
				labelType := firstJSONString(lobj, "type")
				labelName := firstJSONString(lobj, "name")
				entry := map[string]any{
					"label_id":        firstJSONString(lobj, "id"),
					"type":            labelType,
					"messages_total":  firstJSONInt64(lobj, "messagesTotal", "messages_total"),
					"messages_unread": firstJSONInt64(lobj, "messagesUnread", "messages_unread"),
					"threads_total":   firstJSONInt64(lobj, "threadsTotal", "threads_total"),
					"threads_unread":  firstJSONInt64(lobj, "threadsUnread", "threads_unread"),
				}
				if strings.EqualFold(labelType, "user") {
					entry["name"] = sdkmcp.Untrusted("gmail_label_name", labelName)
				} else {
					entry["name"] = labelName
				}
				items = append(items, entry)
			}
			return map[string]any{
				"account":  acc.Alias,
				"labels":   items,
				"count":    len(items),
				"complete": true,
			}, nil
		},
	}
}
