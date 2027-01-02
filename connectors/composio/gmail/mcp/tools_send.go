package gmailmcp

import (
	"context"
	"fmt"
	"sort"
	"strings"

	gmail "github.com/promovaweb/go-sdk/connectors/composio/gmail"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
)

// sendTools builds the isolated "send" group (enabled only via WithSendEmail).
// Sending, replying, forwarding, and sending drafts can never be undone and
// are never retried automatically.
func sendTools(reg *AccountRegistry, cfg *moduleConfig) []sdkmcp.Tool {
	_ = cfg
	return []sdkmcp.Tool{
		toolSendEmail(reg),
		toolReplyToThread(reg),
		toolForwardMessage(reg),
		toolSendDraft(reg),
	}
}

// parsedSendArgs holds validated arguments for gmail_send_email.
type parsedSendArgs struct {
	// to holds all primary To recipients.
	to []string
	// cc holds all CC recipients.
	cc []string
	// bcc holds all BCC recipients.
	bcc []string
	// from is an optional verified send-as alias.
	from string
	// subject is the email subject line.
	subject string
	// body is the full email body.
	body string
	// isHTML indicates HTML body formatting.
	isHTML bool
	// includeSignature appends the Gmail signature when true.
	includeSignature bool
}

// parseSendArgs validates gmail_send_email parameters in both preview and handler.
func parseSendArgs(call sdkmcp.ToolCall) (parsedSendArgs, error) {
	rawTo, err := call.StringSlice("to")
	if err != nil {
		return parsedSendArgs{}, err
	}
	to, err := validateRecipientList("to", rawTo)
	if err != nil {
		return parsedSendArgs{}, err
	}
	rawCC, err := call.StringSlice("cc")
	if err != nil {
		return parsedSendArgs{}, err
	}
	cc, err := validateRecipientList("cc", rawCC)
	if err != nil {
		return parsedSendArgs{}, err
	}
	rawBCC, err := call.StringSlice("bcc")
	if err != nil {
		return parsedSendArgs{}, err
	}
	bcc, err := validateRecipientList("bcc", rawBCC)
	if err != nil {
		return parsedSendArgs{}, err
	}
	if len(to) == 0 && len(cc) == 0 && len(bcc) == 0 {
		return parsedSendArgs{}, sdkmcp.NewToolError("invalid_argument", "At least one recipient in to, cc, or bcc is required.", "Provide at least one valid email address.")
	}
	fromAddr, err := call.String("from")
	if err != nil {
		return parsedSendArgs{}, err
	}
	if strings.TrimSpace(fromAddr) != "" {
		if strings.ContainsAny(fromAddr, "\r\n") || normalizeEmailAddr(fromAddr) == "" {
			return parsedSendArgs{}, sdkmcp.NewToolError("invalid_argument", "Parameter \"from\" must be a valid email address.", "Provide a verified send-as email address or omit from.")
		}
	}
	subject, err := call.String("subject")
	if err != nil {
		return parsedSendArgs{}, err
	}
	if strings.ContainsAny(subject, "\r\n") {
		return parsedSendArgs{}, sdkmcp.NewToolError("invalid_argument", "Parameter \"subject\" must not contain line breaks.", "Provide a single-line subject.")
	}
	body, err := call.String("body")
	if err != nil {
		return parsedSendArgs{}, err
	}
	if strings.TrimSpace(subject) == "" && strings.TrimSpace(body) == "" {
		return parsedSendArgs{}, sdkmcp.NewToolError("invalid_argument", "Subject or body is required to send an email.", "Provide a subject or message body.")
	}
	isHTMLPtr, err := call.BoolPtr("is_html")
	if err != nil {
		return parsedSendArgs{}, err
	}
	sigPtr, err := call.BoolPtr("include_signature")
	if err != nil {
		return parsedSendArgs{}, err
	}
	return parsedSendArgs{
		to:               to,
		cc:               cc,
		bcc:              bcc,
		from:             strings.TrimSpace(fromAddr),
		subject:          subject,
		body:             body,
		isHTML:           isHTMLPtr != nil && *isHTMLPtr,
		includeSignature: sigPtr != nil && *sigPtr,
	}, nil
}

// toolSendEmail sends a new email after full human confirmation.
func toolSendEmail(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "send_email",
		Description:         "Send a new email from the registered Gmail account (isolated 'send' group; requires confirmation showing account, all recipients uncut, subject, full body, and attachments; never retried).",
		Group:               "send",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Send Gmail email", false),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":           map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"to":                map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Primary (To) recipient email addresses."},
				"cc":                map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Carbon copy (CC) recipient email addresses."},
				"bcc":               map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Blind carbon copy (BCC) recipient email addresses."},
				"from":              map[string]any{"type": "string", "description": "Optional verified send-as alias."},
				"subject":           map[string]any{"type": "string", "description": "Email subject line."},
				"body":              map[string]any{"type": "string", "description": "Full email body."},
				"is_html":           map[string]any{"type": "boolean", "description": "Set true when body is HTML."},
				"include_signature": map[string]any{"type": "boolean", "description": "Append the Gmail account signature when true."},
			},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			in, err := parseSendArgs(call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			lines := []string{
				fmt.Sprintf("Send email from account %s - cannot be undone", formatAccountDisplay(acc)),
				fmt.Sprintf("To (%d): %s", len(in.to), formatRecipientsFull(in.to)),
				fmt.Sprintf("CC (%d): %s", len(in.cc), formatRecipientsFull(in.cc)),
				fmt.Sprintf("BCC (%d): %s", len(in.bcc), formatRecipientsFull(in.bcc)),
				fmt.Sprintf("Subject: %s", sdkmcp.QuotePreviewLabel(in.subject)),
				"Attachments: (none)",
				fmt.Sprintf("Format HTML: %t", in.isHTML),
				fmt.Sprintf("Include signature: %t", in.includeSignature),
			}
			details := map[string]any{
				"account":           acc.Alias,
				"account_label":     acc.Label,
				"to":                in.to,
				"cc":                in.cc,
				"bcc":               in.bcc,
				"subject":           in.subject,
				"body":              in.body,
				"attachments":       []string{},
				"is_html":           in.isHTML,
				"include_signature": in.includeSignature,
			}
			if in.from != "" {
				lines = append(lines, fmt.Sprintf("From alias: %s", in.from))
				details["from"] = in.from
			}
			lines = append(lines, sdkmcp.FormatPreviewBody("Body", in.body))
			return sdkmcp.Preview{
				Summary: strings.Join(lines, "\n"),
				Details: details,
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			in, err := parseSendArgs(call)
			if err != nil {
				return nil, err
			}
			var primaryTo string
			var extraTo []string
			if len(in.to) > 0 {
				primaryTo = in.to[0]
				extraTo = in.to[1:]
			}
			res, _, err := acc.Client.gmail.SendMessage(ctx, gmail.SendMessageInput{
				To:               primaryTo,
				ExtraRecipients:  extraTo,
				CC:               in.cc,
				BCC:              in.bcc,
				From:             in.from,
				Subject:          in.subject,
				Body:             in.body,
				IsHTML:           boolPtr(in.isHTML),
				IncludeSignature: boolPtr(in.includeSignature),
			})
			if err != nil {
				return nil, mapWriteError(err, "gmail_search_messages")
			}
			return map[string]any{
				"account":    acc.Alias,
				"message_id": res.MessageID,
				"thread_id":  res.ThreadID,
				"status":     "sent",
			}, nil
		},
	}
}

// resolvedReplyPlan holds the fully computed recipients and thread context for
// gmail_reply_to_thread.
type resolvedReplyPlan struct {
	// threadID is the target conversation thread ID.
	threadID string
	// threadSubject is the existing conversation subject.
	threadSubject string
	// to holds all final primary To recipients.
	to []string
	// cc holds all final CC recipients.
	cc []string
	// bcc holds all final BCC recipients.
	bcc []string
	// externalRecipients lists any recipients outside the existing conversation.
	externalRecipients []string
	// replyAll reports whether reply-all expansion was enabled.
	replyAll bool
	// body is the full reply body.
	body string
	// isHTML indicates HTML body formatting.
	isHTML bool
	// includeSignature appends the Gmail signature when true.
	includeSignature bool
}

// buildReplyPlan fetches the thread and mailbox profile, expands reply_all
// recipients when requested, and flags any recipient outside the thread.
func buildReplyPlan(ctx context.Context, acc resolvedAccount, call sdkmcp.ToolCall) (resolvedReplyPlan, error) {
	threadID, err := call.RequiredString("thread_id")
	if err != nil {
		return resolvedReplyPlan{}, err
	}
	if strings.ContainsAny(threadID, "\r\n") {
		return resolvedReplyPlan{}, sdkmcp.NewToolError("invalid_argument", "Parameter \"thread_id\" must not contain line breaks.", "Pass a valid thread ID.")
	}
	body, err := call.RequiredString("body")
	if err != nil {
		return resolvedReplyPlan{}, err
	}
	rawTo, err := call.StringSlice("to")
	if err != nil {
		return resolvedReplyPlan{}, err
	}
	explicitTo, err := validateRecipientList("to", rawTo)
	if err != nil {
		return resolvedReplyPlan{}, err
	}
	rawCC, err := call.StringSlice("cc")
	if err != nil {
		return resolvedReplyPlan{}, err
	}
	explicitCC, err := validateRecipientList("cc", rawCC)
	if err != nil {
		return resolvedReplyPlan{}, err
	}
	rawBCC, err := call.StringSlice("bcc")
	if err != nil {
		return resolvedReplyPlan{}, err
	}
	explicitBCC, err := validateRecipientList("bcc", rawBCC)
	if err != nil {
		return resolvedReplyPlan{}, err
	}
	replyAllPtr, err := call.BoolPtr("reply_all")
	if err != nil {
		return resolvedReplyPlan{}, err
	}
	isHTMLPtr, err := call.BoolPtr("is_html")
	if err != nil {
		return resolvedReplyPlan{}, err
	}
	sigPtr, err := call.BoolPtr("include_signature")
	if err != nil {
		return resolvedReplyPlan{}, err
	}

	msgs, _, err := fetchThreadMessages(ctx, acc.Client.gmail, threadID)
	if err != nil {
		return resolvedReplyPlan{}, err
	}
	if len(msgs) == 0 {
		return resolvedReplyPlan{}, sdkmcp.NewToolError(
			"not_found",
			fmt.Sprintf("Thread %q contains no messages.", threadID),
			"Verify thread_id using gmail_get_thread.",
		)
	}

	var selfEmail string
	if profRes, _, profErr := acc.Client.gmail.GetProfile(ctx, gmail.GetProfileParams{}); profErr == nil {
		selfEmail = normalizeEmailAddr(firstJSONString(decodeJSONObject(profRes.Data), "emailAddress", "email_address", "email"))
	}

	existingParticipants := make(map[string]struct{})
	for _, m := range msgs {
		for _, hdr := range []string{m.Sender, m.To, m.CC} {
			for _, addr := range extractEmailAddresses(hdr) {
				existingParticipants[addr] = struct{}{}
			}
		}
	}

	latest := msgs[len(msgs)-1]
	replyAll := replyAllPtr != nil && *replyAllPtr

	finalTo := append([]string(nil), explicitTo...)
	finalCC := append([]string(nil), explicitCC...)
	finalBCC := append([]string(nil), explicitBCC...)

	if replyAll {
		toSet := make(map[string]struct{})
		for _, a := range finalTo {
			toSet[normalizeEmailAddr(a)] = struct{}{}
		}
		for _, addr := range extractEmailAddresses(latest.Sender) {
			if addr != selfEmail {
				if _, ok := toSet[addr]; !ok {
					toSet[addr] = struct{}{}
					finalTo = append(finalTo, addr)
				}
			}
		}
		for _, addr := range extractEmailAddresses(latest.To) {
			if addr != selfEmail {
				if _, ok := toSet[addr]; !ok {
					toSet[addr] = struct{}{}
					finalTo = append(finalTo, addr)
				}
			}
		}
		ccSet := make(map[string]struct{})
		for _, a := range finalCC {
			ccSet[normalizeEmailAddr(a)] = struct{}{}
		}
		for _, m := range msgs {
			for _, addr := range extractEmailAddresses(m.CC) {
				if addr == selfEmail {
					continue
				}
				if _, inTo := toSet[addr]; inTo {
					continue
				}
				if _, ok := ccSet[addr]; !ok {
					ccSet[addr] = struct{}{}
					finalCC = append(finalCC, addr)
				}
			}
		}
		sort.Strings(finalTo)
		sort.Strings(finalCC)
	} else if len(finalTo) == 0 && len(finalCC) == 0 && len(finalBCC) == 0 {
		for _, addr := range extractEmailAddresses(latest.Sender) {
			if addr != selfEmail {
				finalTo = append(finalTo, addr)
			}
		}
		if len(finalTo) == 0 {
			for _, addr := range extractEmailAddresses(latest.To) {
				if addr != selfEmail {
					finalTo = append(finalTo, addr)
				}
			}
		}
	}

	allProposed := make([]string, 0, len(finalTo)+len(finalCC)+len(finalBCC))
	allProposed = append(allProposed, finalTo...)
	allProposed = append(allProposed, finalCC...)
	allProposed = append(allProposed, finalBCC...)
	external := findExternalRecipients(allProposed, existingParticipants)

	subject := latest.Subject
	if subject == "" {
		subject = msgs[0].Subject
	}

	return resolvedReplyPlan{
		threadID:           threadID,
		threadSubject:      subject,
		to:                 finalTo,
		cc:                 finalCC,
		bcc:                finalBCC,
		externalRecipients: external,
		replyAll:           replyAll,
		body:               body,
		isHTML:             isHTMLPtr != nil && *isHTMLPtr,
		includeSignature:   sigPtr != nil && *sigPtr,
	}, nil
}

// toolReplyToThread replies to an existing thread (supporting reply_all and
// highlighting any recipient outside the original conversation).
func toolReplyToThread(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "reply_to_thread",
		Description:         "Reply to an existing Gmail thread (supports reply_all listing every person, highlights recipients outside the conversation, shows full body, and never retries).",
		Group:               "send",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Reply to Gmail thread", false),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":           map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"thread_id":         map[string]any{"type": "string", "description": "Gmail thread ID to reply to."},
				"reply_all":         map[string]any{"type": "boolean", "description": "When true, reply to all participants in the thread (every person is listed in confirmation)."},
				"to":                map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Optional explicit primary recipients."},
				"cc":                map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Optional CC recipients."},
				"bcc":               map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Optional BCC recipients."},
				"body":              map[string]any{"type": "string", "description": "Full reply message body."},
				"is_html":           map[string]any{"type": "boolean", "description": "Set true when body is HTML."},
				"include_signature": map[string]any{"type": "boolean", "description": "Append the Gmail account signature when true."},
			},
			"required":             []string{"thread_id", "body"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			plan, err := buildReplyPlan(ctx, acc, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			lines := []string{
				fmt.Sprintf("Reply to Gmail thread %s from account %s - cannot be undone", sdkmcp.QuotePreviewLabel(plan.threadID), formatAccountDisplay(acc)),
				fmt.Sprintf("Subject: %s", sdkmcp.QuotePreviewLabel("Re: "+plan.threadSubject)),
				fmt.Sprintf("Reply all: %t", plan.replyAll),
				fmt.Sprintf("To (%d): %s", len(plan.to), formatRecipientsFull(plan.to)),
				fmt.Sprintf("CC (%d): %s", len(plan.cc), formatRecipientsFull(plan.cc)),
				fmt.Sprintf("BCC (%d): %s", len(plan.bcc), formatRecipientsFull(plan.bcc)),
				"Attachments: (none)",
				fmt.Sprintf("Format HTML: %t", plan.isHTML),
				fmt.Sprintf("Include signature: %t", plan.includeSignature),
			}
			details := map[string]any{
				"account":           acc.Alias,
				"account_label":     acc.Label,
				"thread_id":         plan.threadID,
				"subject":           "Re: " + plan.threadSubject,
				"reply_all":         plan.replyAll,
				"to":                plan.to,
				"cc":                plan.cc,
				"bcc":               plan.bcc,
				"attachments":       []string{},
				"is_html":           plan.isHTML,
				"include_signature": plan.includeSignature,
				"body":              plan.body,
			}
			if len(plan.externalRecipients) > 0 {
				warn := fmt.Sprintf("WARNING: recipients outside this conversation: %s", formatRecipientsFull(plan.externalRecipients))
				lines = append(lines, warn)
				details["external_recipients_warning"] = warn
				details["external_recipients"] = plan.externalRecipients
			}
			lines = append(lines, sdkmcp.FormatPreviewBody("Body", plan.body))
			return sdkmcp.Preview{
				Summary: strings.Join(lines, "\n"),
				Details: details,
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			plan, err := buildReplyPlan(ctx, acc, call)
			if err != nil {
				return nil, err
			}
			var primaryTo string
			var extraTo []string
			if len(plan.to) > 0 {
				primaryTo = plan.to[0]
				extraTo = plan.to[1:]
			}
			res, _, err := acc.Client.gmail.ReplyThread(ctx, gmail.ReplyThreadInput{
				ThreadID:         plan.threadID,
				To:               primaryTo,
				ExtraRecipients:  extraTo,
				CC:               plan.cc,
				BCC:              plan.bcc,
				Body:             plan.body,
				IsHTML:           boolPtr(plan.isHTML),
				IncludeSignature: boolPtr(plan.includeSignature),
			})
			if err != nil {
				return nil, mapWriteError(err, "gmail_get_thread")
			}
			return map[string]any{
				"account":    acc.Alias,
				"message_id": res.MessageID,
				"thread_id":  res.ThreadID,
				"status":     "replied",
			}, nil
		},
	}
}

// toolForwardMessage forwards an existing message, listing all recipients,
// highlighting anyone outside the original conversation, and showing full body
// and attachments.
func toolForwardMessage(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "forward_message",
		Description:         "Forward an existing Gmail message (isolated 'send' group; lists all recipients uncut, highlights recipients outside the conversation, shows full content and attachments).",
		Group:               "send",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Forward Gmail message", false),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":           map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"message_id":        map[string]any{"type": "string", "description": "Gmail message ID to forward."},
				"recipients":        map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Primary (To) recipients to forward to."},
				"cc":                map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Optional CC recipients."},
				"bcc":               map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Optional BCC recipients."},
				"additional_text":   map[string]any{"type": "string", "description": "Optional text prepended before the forwarded message."},
				"include_signature": map[string]any{"type": "boolean", "description": "Append the Gmail account signature when true."},
			},
			"required":             []string{"message_id", "recipients"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			messageID, err := call.RequiredString("message_id")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			rawRecip, err := call.StringSlice("recipients")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			recipients, err := validateRecipientList("recipients", rawRecip)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			if len(recipients) == 0 {
				return sdkmcp.Preview{}, sdkmcp.NewToolError("invalid_argument", "Parameter \"recipients\" must contain at least one email address.", "Provide one or more recipient email addresses.")
			}
			rawCC, err := call.StringSlice("cc")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			cc, err := validateRecipientList("cc", rawCC)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			rawBCC, err := call.StringSlice("bcc")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			bcc, err := validateRecipientList("bcc", rawBCC)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			additionalText, err := call.String("additional_text")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			sigPtr, err := call.BoolPtr("include_signature")
			if err != nil {
				return sdkmcp.Preview{}, err
			}

			orig, err := fetchMessageSummaryForPreview(ctx, acc.Client.gmail, messageID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			existing := make(map[string]struct{})
			for _, hdr := range []string{orig.Sender, orig.To, orig.CC} {
				for _, addr := range extractEmailAddresses(hdr) {
					existing[addr] = struct{}{}
				}
			}
			allRecip := append(append(append([]string(nil), recipients...), cc...), bcc...)
			external := findExternalRecipients(allRecip, existing)

			attNames := make([]string, 0, len(orig.Attachments))
			for _, a := range orig.Attachments {
				attNames = append(attNames, fmt.Sprintf("%s (%s, %d bytes)", sdkmcp.QuotePreviewLabel(a.Filename), sdkmcp.QuotePreviewLabel(a.MIMEType), a.SizeBytes))
			}

			lines := []string{
				fmt.Sprintf("Forward Gmail message %s from account %s - cannot be undone", sdkmcp.QuotePreviewLabel(messageID), formatAccountDisplay(acc)),
				fmt.Sprintf("Original sender: %s", sdkmcp.QuotePreviewLabel(orig.Sender)),
				fmt.Sprintf("Subject: %s", sdkmcp.QuotePreviewLabel("Fwd: "+orig.Subject)),
				fmt.Sprintf("To (%d): %s", len(recipients), formatRecipientsFull(recipients)),
				fmt.Sprintf("CC (%d): %s", len(cc), formatRecipientsFull(cc)),
				fmt.Sprintf("BCC (%d): %s", len(bcc), formatRecipientsFull(bcc)),
				fmt.Sprintf("Attachments (%d): %s", len(attNames), formatRecipientsFull(attNames)),
				fmt.Sprintf("Include signature: %t", sigPtr != nil && *sigPtr),
			}
			details := map[string]any{
				"account":           acc.Alias,
				"account_label":     acc.Label,
				"message_id":        messageID,
				"original_sender":   orig.Sender,
				"subject":           "Fwd: " + orig.Subject,
				"recipients":        recipients,
				"cc":                cc,
				"bcc":               bcc,
				"attachments":       attNames,
				"additional_text":   additionalText,
				"include_signature": sigPtr != nil && *sigPtr,
				"forwarded_body":    orig.BodyText,
			}
			if len(external) > 0 {
				warn := fmt.Sprintf("WARNING: recipients outside original conversation: %s", formatRecipientsFull(external))
				lines = append(lines, warn)
				details["external_recipients_warning"] = warn
				details["external_recipients"] = external
			}
			if orig.HiddenRemoved > 0 {
				warn := fmt.Sprintf("WARNING: original HTML message contains %d hidden element(s) that will be forwarded verbatim.", orig.HiddenRemoved)
				lines = append(lines, warn)
				for i, frag := range orig.HiddenFragments {
					lines = append(lines, fmt.Sprintf("Hidden content %d (will be sent): %s", i+1, sdkmcp.QuotePreviewLabel(frag)))
				}
				details["hidden_content_warning"] = warn
				details["hidden_fragments"] = orig.HiddenFragments
			}
			if additionalText != "" {
				lines = append(lines, sdkmcp.FormatPreviewBody("Additional text", additionalText))
			}
			lines = append(lines, sdkmcp.FormatPreviewBody("Forwarded body", orig.BodyText))
			return sdkmcp.Preview{
				Summary: strings.Join(lines, "\n"),
				Details: details,
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			messageID, err := call.RequiredString("message_id")
			if err != nil {
				return nil, err
			}
			rawRecip, err := call.StringSlice("recipients")
			if err != nil {
				return nil, err
			}
			recipients, err := validateRecipientList("recipients", rawRecip)
			if err != nil {
				return nil, err
			}
			if len(recipients) == 0 {
				return nil, sdkmcp.NewToolError("invalid_argument", "Parameter \"recipients\" must contain at least one email address.", "Provide one or more recipient email addresses.")
			}
			rawCC, err := call.StringSlice("cc")
			if err != nil {
				return nil, err
			}
			cc, err := validateRecipientList("cc", rawCC)
			if err != nil {
				return nil, err
			}
			rawBCC, err := call.StringSlice("bcc")
			if err != nil {
				return nil, err
			}
			bcc, err := validateRecipientList("bcc", rawBCC)
			if err != nil {
				return nil, err
			}
			additionalText, err := call.String("additional_text")
			if err != nil {
				return nil, err
			}
			sigPtr, err := call.BoolPtr("include_signature")
			if err != nil {
				return nil, err
			}

			res, _, err := acc.Client.gmail.ForwardMessage(ctx, gmail.ForwardMessageParams{
				MessageID:        messageID,
				Recipients:       recipients,
				CC:               cc,
				BCC:              bcc,
				AdditionalText:   additionalText,
				IncludeSignature: sigPtr,
			})
			if err != nil {
				return nil, mapWriteError(err, "gmail_search_messages")
			}
			obj := decodeJSONObject(res.Data)
			return map[string]any{
				"account":    acc.Alias,
				"message_id": firstJSONString(obj, "id", "messageId", "message_id"),
				"thread_id":  firstJSONString(obj, "threadId", "thread_id"),
				"status":     "forwarded",
			}, nil
		},
	}
}

// toolSendDraft sends an existing draft after reading and displaying all
// recipients, subject, full body, and attachments in confirmation.
func toolSendDraft(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "send_draft",
		Description:         "Send an existing Gmail draft (isolated 'send' group; fetches and displays all recipients uncut, subject, full body, and attachments before sending).",
		Group:               "send",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Send Gmail draft", false),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":  map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"draft_id": map[string]any{"type": "string", "description": "Gmail draft ID to send."},
			},
			"required":             []string{"draft_id"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			draftID, err := call.RequiredString("draft_id")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			draft, err := fetchDraftForPreview(ctx, acc.Client.gmail, draftID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			toAddrs := extractEmailAddresses(draft.To)
			ccAddrs := extractEmailAddresses(draft.CC)
			bccAddrs := extractEmailAddresses(draft.BCC)
			if len(toAddrs) == 0 && len(ccAddrs) == 0 && len(bccAddrs) == 0 {
				return sdkmcp.Preview{}, sdkmcp.NewToolError("invalid_argument", fmt.Sprintf("Draft %q has no recipients.", draftID), "Update the draft with recipients before sending.")
			}

			attNames := make([]string, 0, len(draft.Attachments))
			for _, a := range draft.Attachments {
				attNames = append(attNames, fmt.Sprintf("%s (%s, %d bytes)", sdkmcp.QuotePreviewLabel(a.Filename), sdkmcp.QuotePreviewLabel(a.MIMEType), a.SizeBytes))
			}

			lines := []string{
				fmt.Sprintf("Send Gmail draft %s from account %s - cannot be undone", sdkmcp.QuotePreviewLabel(draftID), formatAccountDisplay(acc)),
				fmt.Sprintf("To (%d): %s", len(toAddrs), formatRecipientsFull(toAddrs)),
				fmt.Sprintf("CC (%d): %s", len(ccAddrs), formatRecipientsFull(ccAddrs)),
				fmt.Sprintf("BCC (%d): %s", len(bccAddrs), formatRecipientsFull(bccAddrs)),
				fmt.Sprintf("Subject: %s", sdkmcp.QuotePreviewLabel(draft.Subject)),
				fmt.Sprintf("Attachments (%d): %s", len(attNames), formatRecipientsFull(attNames)),
			}
			details := map[string]any{
				"account":       acc.Alias,
				"account_label": acc.Label,
				"draft_id":      draftID,
				"to":            toAddrs,
				"cc":            ccAddrs,
				"bcc":           bccAddrs,
				"subject":       draft.Subject,
				"attachments":   attNames,
				"body":          draft.BodyText,
			}

			if draft.ThreadID != "" {
				threadMsgs, _, tErr := fetchThreadMessages(ctx, acc.Client.gmail, draft.ThreadID)
				if tErr != nil || len(threadMsgs) == 0 {
					warn := fmt.Sprintf("WARNING: could not verify whether recipients belong to thread %s (thread could not be read); review every recipient carefully.", sdkmcp.QuotePreviewLabel(draft.ThreadID))
					lines = append(lines, warn)
					details["external_recipients_warning"] = warn
					details["thread_verification_failed"] = true
				} else {
					existing := make(map[string]struct{})
					for _, m := range threadMsgs {
						for _, hdr := range []string{m.Sender, m.To, m.CC} {
							for _, addr := range extractEmailAddresses(hdr) {
								existing[addr] = struct{}{}
							}
						}
					}
					allDraftRecip := append(append(append([]string(nil), toAddrs...), ccAddrs...), bccAddrs...)
					if external := findExternalRecipients(allDraftRecip, existing); len(external) > 0 {
						warn := fmt.Sprintf("WARNING: recipients outside this conversation: %s", formatRecipientsFull(external))
						lines = append(lines, warn)
						details["external_recipients_warning"] = warn
						details["external_recipients"] = external
					}
				}
			}

			if draft.HiddenRemoved > 0 {
				warn := fmt.Sprintf("WARNING: this HTML draft contains %d hidden element(s) that WILL BE SENT to recipients even though hidden visually.", draft.HiddenRemoved)
				lines = append(lines, warn)
				for i, frag := range draft.HiddenFragments {
					lines = append(lines, fmt.Sprintf("Hidden content %d (will be sent): %s", i+1, sdkmcp.QuotePreviewLabel(frag)))
				}
				details["hidden_content_warning"] = warn
				details["hidden_fragments"] = draft.HiddenFragments
			}

			lines = append(lines, sdkmcp.FormatPreviewBody("Body", draft.BodyText))
			return sdkmcp.Preview{
				Summary: strings.Join(lines, "\n"),
				Details: details,
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			draftID, err := call.RequiredString("draft_id")
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.gmail.SendDraft(ctx, gmail.SendDraftParams{DraftID: draftID})
			if err != nil {
				return nil, mapWriteError(err, "gmail_search_messages")
			}
			obj := decodeJSONObject(res.Data)
			return map[string]any{
				"account":    acc.Alias,
				"draft_id":   draftID,
				"message_id": firstJSONString(obj, "id", "messageId", "message_id"),
				"thread_id":  firstJSONString(obj, "threadId", "thread_id"),
				"status":     "sent",
			}, nil
		},
	}
}
