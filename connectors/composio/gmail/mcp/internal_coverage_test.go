package gmailmcp

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/connectors/composio"
	gmail "github.com/promovaweb/go-sdk/connectors/composio/gmail"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/accounts"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
)

// TestInternalAccountsAndOptionsCoverage covers URL validation, client
// construction edge cases, and module options.
func TestInternalAccountsAndOptionsCoverage(t *testing.T) {
	t.Parallel()

	for _, badURL := range []string{
		"://bad",
		"https://user:pass@backend.composio.dev",
		"ftp://backend.composio.dev",
		"https://custom.example.com",
	} {
		if err := validateComposioBaseURL(badURL, false); err == nil {
			t.Fatalf("expected error for %q", badURL)
		}
	}
	if err := validateComposioBaseURL("https://custom.example.com", true); err != nil {
		t.Fatalf("custom https should succeed with allowCustom=true: %v", err)
	}
	if err := validateComposioBaseURL("", false); err != nil {
		t.Fatalf("empty URL should succeed: %v", err)
	}

	// Custom HTTPClient passed through to composio.NewClient.
	reg := NewAccountRegistry(WithCustomHosts(), nil)
	if err := reg.Register("s1", Account{
		Alias:              "a1",
		Label:              "L1",
		APIKey:             composio.NewSecret("ak"),
		UserID:             "u1",
		ConnectedAccountID: "ca1",
		HTTPClient:         &http.Client{Timeout: 5 * time.Second},
	}); err != nil {
		t.Fatalf("Register with HTTPClient: %v", err)
	}

	// Constructor error branches in buildBoundClientWith.
	entry := accounts.Entry[accountConfig]{
		Alias:       "a1",
		Environment: defaultAccountEnvironment,
		Config: accountConfig{
			APIKey:             composio.NewSecret("ak"),
			UserID:             "u1",
			ConnectedAccountID: "ca1",
		},
	}
	if _, err := buildBoundClientWith(entry, func(...composio.Option) (*composio.Client, error) {
		return nil, errors.New("composio init fail")
	}, gmail.NewClient); err == nil {
		t.Fatal("expected composio init error")
	}
	if _, err := buildBoundClientWith(entry, composio.NewClient, func(*composio.Client, ...gmail.Option) (*gmail.Client, error) {
		return nil, errors.New("gmail init fail")
	}); err == nil {
		t.Fatal("expected gmail init error")
	}

	// Default Module with nil option and WithClock(nil) exercises default clock.
	mod := Module(reg, nil, WithClock(nil))
	if mod.Name != "gmail" || len(mod.Tools) == 0 {
		t.Fatalf("unexpected module: %+v", mod)
	}
}

// TestInternalSecurityAndParsersCoverage covers error mapping, HTML/plain
// sanitizers, email parsing, MIME payload walking, and JSON helpers.
func TestInternalSecurityAndParsersCoverage(t *testing.T) {
	t.Parallel()

	// Timezone fallback.
	fallback := loadSaoPauloLocation(func(string) (*time.Location, error) {
		return nil, errors.New("no tzdata")
	})
	if fallback.String() != "America/Sao_Paulo" {
		t.Fatalf("unexpected fallback loc: %s", fallback)
	}

	// HTML & plain text sanitizers.
	if out, n, f, w := sanitizeEmailHTML(""); out != "" || n != 0 || f != nil || w != nil {
		t.Fatalf("expected empty result for empty HTML")
	}
	if out, n, _, _ := sanitizeEmailHTML("<p>Ola\u200B</p>"); out != "Ola" || n != 1 {
		t.Fatalf("expected invisible rune removal in HTML: %q, %d", out, n)
	}
	if out, n, w := sanitizePlainText(""); out != "" || n != 0 || w != nil {
		t.Fatalf("expected empty result for empty plain text")
	}
	unclosed, n, _ := stripHiddenHTMLElements(`<div style="display:none">never closed`)
	if n != 1 || unclosed != "" {
		t.Fatalf("unexpected unclosed strip: %q, %d", unclosed, n)
	}
	// CSS hiding & link rewriting edge branches.
	if !isHiddenElementAttrs(`style=';bad;opacity:0'`) {
		t.Fatal("expected single-quoted opacity:0 to be hidden")
	}
	if !isHiddenCSSStyle("text-indent:-9999px") || isHiddenCSSStyle("text-indent:10px;color:black") {
		t.Fatal("unexpected text-indent/normal CSS classification")
	}
	if normalizeCSSColor("black") != "#000000" || normalizeCSSColor("transparent") != "transparent" || normalizeCSSColor("rgba(1,2,3,0)") != "transparent" {
		t.Fatal("unexpected normalizeCSSColor results")
	}
	rewritten, _ := rewriteLinksAndFlagDisguised(
		`<a>nohref</a> <a href='https://a.example'>https://a.example</a> <a href=https://u:p@b.example:8443/x>clique</a> <a href="">vazio</a> <a href="mailto:a@b.com">email</a>`,
	)
	if !strings.Contains(rewritten, "https://a.example") || !strings.Contains(rewritten, "nohref") {
		t.Fatalf("unexpected rewritten links: %q", rewritten)
	}
	cleanBidi, bidiN := stripInvisibleRunes("abc\u202Edef")
	if bidiN != 1 || cleanBidi != "abcdef" {
		t.Fatalf("unexpected bidi strip: %q, %d", cleanBidi, bidiN)
	}
	if redactEmailAddresses("") != "" {
		t.Fatal("expected empty redact")
	}
	longErr := strings.Repeat("a", 400) + " user@example.com"
	if got := redactEmailAddresses(longErr); !strings.HasSuffix(got, "...") || strings.Contains(got, "user@example.com") {
		t.Fatalf("unexpected redacted long error: %q", got)
	}

	// mapReadError branches.
	if mapReadError(nil) != nil {
		t.Fatal("expected nil")
	}
	te := sdkmcp.NewToolError("custom", "msg", "hint")
	if !errors.Is(mapReadError(te), te) {
		t.Fatal("expected ToolError passthrough")
	}
	for _, err := range []error{
		&gmail.ProviderError{Status: http.StatusNotFound, Message: "nf"},
		&gmail.ProviderError{Status: http.StatusForbidden, Message: "fb"},
		&gmail.ProviderError{Status: http.StatusTooManyRequests, Message: "rl"},
		&gmail.ProviderError{Status: http.StatusBadGateway, Message: "bg"},
		&gmail.ProviderError{Status: http.StatusBadRequest, Code: "BAD", Message: "bad user@example.com"},
		&composio.ToolExecutionError{ToolSlug: "GMAIL_GET_PROFILE", Message: "fail user@example.com"},
		&composio.APIError{StatusCode: http.StatusUnauthorized, Message: "unauth"},
		&composio.APIError{StatusCode: http.StatusForbidden, Message: "forbid"},
		&composio.APIError{StatusCode: http.StatusNotFound, Message: "nf"},
		&composio.APIError{StatusCode: http.StatusTooManyRequests, Message: "rl"},
		&composio.APIError{StatusCode: http.StatusInternalServerError, Message: "ise"},
		&composio.APIError{StatusCode: http.StatusBadRequest, Code: "BAD", Message: "bad"},
		errors.New("network down"),
	} {
		if mapped := mapReadError(err); mapped == nil {
			t.Fatalf("expected non-nil mapped error for %v", err)
		}
	}

	// mapWriteError branches.
	if mapWriteError(nil, "gmail_search_messages") != nil {
		t.Fatal("expected nil")
	}
	if !errors.Is(mapWriteError(te, "gmail_search_messages"), te) {
		t.Fatal("expected ToolError passthrough")
	}
	for _, err := range []error{
		gmail.ErrSendResultUncertain,
		gmail.ErrDraftResultUncertain,
		composio.ErrWriteResponseUnreadable,
		&gmail.ProviderError{Status: http.StatusInternalServerError, Message: "ise"},
		&gmail.ProviderError{Status: http.StatusBadRequest, Code: "BAD", Message: "bad user@example.com"},
		&composio.ToolExecutionError{ToolSlug: "GMAIL_SEND_EMAIL", Message: "fail user@example.com"},
		&composio.APIError{StatusCode: http.StatusInternalServerError, Message: "ise"},
		&composio.APIError{StatusCode: http.StatusBadRequest, Code: "BAD", Message: "bad"},
		errors.New("dial tcp timeout"),
	} {
		if mapped := mapWriteError(err, "gmail_search_messages"); mapped == nil {
			t.Fatalf("expected non-nil mapped write error for %v", err)
		}
	}

	// Email & batch helpers.
	if normalizeEmailAddr("") != "" || normalizeEmailAddr("not-an-email") != "" || normalizeEmailAddr("plain@example.com") != "plain@example.com" || normalizeEmailAddr("a..b@example.com") != "a..b@example.com" {
		t.Fatal("unexpected normalizeEmailAddr results")
	}
	if parseAttachmentList(json.RawMessage(`not-json`)) != nil {
		t.Fatal("expected nil for invalid attachment list JSON")
	}
	if summaries := formatSearchMessageSummaries([]gmail.MessageSummary{{ID: "m1"}}); len(summaries) != 1 {
		t.Fatal("expected 1 formatted summary with nil LabelIDs")
	}
	if extractEmailAddresses("") != nil {
		t.Fatal("expected nil for empty header")
	}
	if got := extractEmailAddresses("invalid <>, a@example.com, a@example.com, b@example.com"); len(got) != 2 {
		t.Fatalf("expected 2 fallback addresses, got %v", got)
	}
	if _, err := validateRecipientList("to", []string{"bad\naddr@example.com"}); err == nil {
		t.Fatal("expected newline error")
	}
	if _, err := validateRecipientList("to", []string{"   "}); err == nil {
		t.Fatal("expected blank error")
	}
	if _, err := validateRecipientList("to", []string{"invalid"}); err == nil {
		t.Fatal("expected invalid email error")
	}
	if _, err := validateBatchMessageIDs(nil); err == nil {
		t.Fatal("expected empty batch error")
	}
	if _, err := validateBatchMessageIDs([]string{"  "}); err == nil {
		t.Fatal("expected blank ID error")
	}
	if findExternalRecipients([]string{"a@example.com"}, nil) != nil {
		t.Fatal("expected nil when existing is empty")
	}
	if got := findExternalRecipients([]string{"invalid", "ext@example.com", "ext@example.com"}, map[string]struct{}{"in@example.com": {}}); len(got) != 1 {
		t.Fatalf("expected 1 external, got %v", got)
	}

	// MIME payload parsing, quoted JSON, attachments dedupe, base64 fallback, int64 string.
	plainB64 := base64.RawURLEncoding.EncodeToString([]byte("Ola texto"))
	htmlB64 := base64.StdEncoding.EncodeToString([]byte("<p>Ola HTML</p>"))
	mimePayload := json.RawMessage(`{
		"id": "m_mime",
		"threadId": "t_mime",
		"snippet": "snip\u200B",
		"payload": {
			"mimeType": "multipart/mixed",
			"headers": [
				{"name": "Subject", "value": "Assunto MIME"},
				{"name": "From", "value": "a@example.com"},
				{"name": "To", "value": "b@example.com"},
				{"name": "Cc", "value": "c@example.com"},
				{"name": "Bcc", "value": "d@example.com"},
				{"name": "Date", "value": "2027-01-01"}
			],
			"parts": [
				{"mimeType": "text/plain", "body": {"data": "` + plainB64 + `"}},
				{"mimeType": "text/html", "body": {"data": "` + htmlB64 + `"}},
				{"mimeType": "application/pdf", "filename": "doc.pdf", "body": {"attachmentId": "att1", "size": "42"}},
				"not-an-object"
			]
		},
		"attachments": [
			{"attachmentId": "att1", "filename": "doc.pdf", "mimeType": "application/pdf", "size": 42},
			"bad"
		]
	}`)
	parsed, ok := parseMessageObject(mimePayload)
	if !ok || parsed.Subject != "Assunto MIME" || len(parsed.Attachments) != 1 || parsed.Attachments[0].SizeBytes != 42 {
		t.Fatalf("unexpected MIME parse: %+v", parsed)
	}
	// HTML inside rawPlain branch.
	htmlInPlain, ok := parseMessageObject(json.RawMessage(`{"id":"m2","body":"<div>Hello</div>","payload":{"headers":"invalid"}}`))
	if !ok || !htmlInPlain.IsHTML || htmlInPlain.BodyText != "Hello" {
		t.Fatalf("expected HTML detection in rawPlain: %+v", htmlInPlain)
	}
	// Quoted JSON object and invalid JSON.
	if decodeJSONObject(json.RawMessage(`"{\"id\":\"quoted\"}"`)) == nil {
		t.Fatal("expected quoted JSON decode")
	}
	if decodeJSONObject(json.RawMessage(`null`)) != nil || decodeJSONObject(json.RawMessage(`not-json`)) != nil {
		t.Fatal("expected nil for null/invalid JSON")
	}
	if _, ok := parseMessageObject(json.RawMessage(`null`)); ok {
		t.Fatal("expected false for null message")
	}
	if decodeBase64Flexible("!!!not-base64!!!") != "!!!not-base64!!!" {
		t.Fatal("expected raw fallback for invalid base64")
	}
	if firstJSONInt64(map[string]json.RawMessage{"a": json.RawMessage(`"notint"`)}, "a") != 0 {
		t.Fatal("expected 0 for non-int string")
	}
	if formatMessageDetailOutput(parsed)["bcc"] == nil {
		t.Fatal("expected bcc in formatted detail output")
	}

	// mustSchema panic branch.
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected mustSchema to panic on unmarshalable value")
		}
	}()
	mustSchema(map[string]any{"bad": make(chan int)})
}

// TestInternalToolsErrorBranches exercises every argument validation, account
// resolution, and upstream error branch across all 32 tools so coverage reaches 100%.
func TestInternalToolsErrorBranches(t *testing.T) {
	t.Parallel()

	// Fake server that returns configurable errors or malformed JSON.
	mode := "fail_exec"
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/api/v3.1/connected_accounts") {
			if mode == "fail_ca" {
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"error":{"message":"ca down"}}`))
				return
			}
			_, _ = w.Write([]byte(`{"items":[{"id":"ca1","user_id":"u1","status":"ACTIVE","toolkit":{"slug":"gmail"}}]}`))
			return
		}
		if mode == "bad_data" {
			_, _ = w.Write([]byte(`{"successful":true,"data":"not-an-object"}`))
			return
		}
		if mode == "infinite_thread" {
			_, _ = w.Write([]byte(`{"successful":true,"data":{"messages":[{"id":"m1","subject":"S","sender":"a@example.com"}],"nextPageToken":"more"}}`))
			return
		}
		if mode == "empty_thread" {
			_, _ = w.Write([]byte(`{"successful":true,"data":{"messages":[]}}`))
			return
		}
		if mode == "mismatched_msg_thread" {
			_, _ = w.Write([]byte(`{"successful":true,"data":{"messages":[{"id":"m1","threadId":"thr_wrong"}]}}`))
			return
		}
		if mode == "bad_list_items" {
			_, _ = w.Write([]byte(`{"successful":true,"data":{"threads":["bad"],"drafts":["bad"],"labels":["bad"]}}`))
			return
		}
		if mode == "ok_reply_self_sender" {
			if strings.HasSuffix(r.URL.Path, "GMAIL_GET_PROFILE") {
				_, _ = w.Write([]byte(`{"successful":true,"data":{"emailAddress":"alice@example.com"}}`))
				return
			}
			if strings.HasSuffix(r.URL.Path, "GMAIL_FETCH_MESSAGE_BY_THREAD_ID") {
				_, _ = w.Write([]byte(`{"successful":true,"data":{"messages":[{"id":"m1","subject":"S1","sender":"alice@example.com","to":"bob@example.com","cc":"alice@example.com, bob@example.com"},{"id":"m2","sender":"alice@example.com","to":"bob@example.com"}]}}`))
				return
			}
			if strings.HasSuffix(r.URL.Path, "GMAIL_FETCH_MESSAGE_BY_MESSAGE_ID") {
				_, _ = w.Write([]byte(`{"successful":true,"data":{"subject":"NoID"}}`))
				return
			}
			if strings.HasSuffix(r.URL.Path, "GMAIL_FETCH_EMAILS") {
				_, _ = w.Write([]byte(`{"successful":true,"data":{"messages":[]}}`))
				return
			}
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"error":{"message":"reply send failed"}}`))
			return
		}
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":{"message":"forced failure"}}`))
	}))
	defer ts.Close()

	reg := NewAccountRegistry(WithCustomHosts())
	if err := reg.Register("local", Account{
		Alias:              "a1",
		Label:              "L1",
		APIKey:             composio.NewSecret("ak"),
		UserID:             "u1",
		ConnectedAccountID: "ca1",
		BaseURL:            ts.URL,
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}

	mod := Module(reg, WithClock(fixedTestClock), WithSendEmail(), WithPermanentDelete())
	byName := make(map[string]sdkmcp.Tool, len(mod.Tools))
	for _, tl := range mod.Tools {
		byName[tl.Name] = tl
	}

	ctx := context.Background()
	call := func(args map[string]any) sdkmcp.ToolCall {
		return sdkmcp.ToolCall{
			Identity:  auth.Identity{Subject: "local"},
			Arguments: args,
		}
	}

	// 1. Account resolution errors (invalid account type + unknown account + failed CA list).
	if _, err := resolveAccount(reg, call(map[string]any{"account": 123})); err == nil {
		t.Fatal("expected invalid account type error")
	}
	if _, err := resolveBoundedLimit(call(map[string]any{"limit": "bad"})); err == nil {
		t.Fatal("expected invalid limit type error")
	}
	if _, err := resolveBoundedLimit(call(map[string]any{"limit": 0})); err == nil {
		t.Fatal("expected out-of-range limit error")
	}
	mode = "fail_ca"
	for _, tl := range mod.Tools {
		if tl.Name == "list_accounts" {
			continue
		}
		if tl.Preview != nil {
			if _, err := tl.Preview(ctx, call(map[string]any{})); err == nil {
				t.Fatalf("%s preview should fail when CA check fails", tl.Name)
			}
		}
		if _, err := tl.Handler(ctx, call(map[string]any{})); err == nil {
			t.Fatalf("%s handler should fail when CA check fails", tl.Name)
		}
	}

	// 2. Bad argument types & upstream failures across every tool.
	mode = "fail_exec"
	badCases := []struct {
		tool string
		args []map[string]any
	}{
		{"get_profile", []map[string]any{{}}},
		{"get_today_unread", []map[string]any{{"limit": 999}, {"page_token": 123}, {}}},
		{"search_messages", []map[string]any{
			{"limit": 999}, {"from": 1}, {"to": 1}, {"subject": 1}, {"query": 1},
			{"start_date": "bad"}, {"end_date": "bad"}, {"unread_only": "bad"},
			{"has_attachment": "bad"}, {"label_ids": "bad"}, {"include_spam_trash": "bad"},
			{"page_token": 1}, {"to": "bob@example.com"},
		}},
		{"get_message", []map[string]any{{}, {"message_id": "m1"}}},
		{"get_thread", []map[string]any{{}, {"thread_id": "t1"}}},
		{"list_threads", []map[string]any{{"limit": 999}, {"query": 1}, {"page_token": 1}, {}}},
		{"list_drafts", []map[string]any{{"limit": 999}, {"page_token": 1}, {}}},
		{"get_draft", []map[string]any{{}, {"draft_id": "d1"}}},
		{"list_labels", []map[string]any{{}}},
		{"download_attachment", []map[string]any{
			{}, {"message_id": "m1"}, {"message_id": "m1", "attachment_id": "a1"},
			{"message_id": "m1", "attachment_id": "a1", "file_name": "f.txt"},
		}},
		{"create_draft", []map[string]any{
			{"to": "bad"}, {"to": []any{"bad"}}, {"cc": "bad"}, {"cc": []any{"bad"}},
			{"bcc": "bad"}, {"bcc": []any{"bad"}}, {"subject": 1}, {"subject": "a\nb"},
			{"body": 1}, {}, {"subject": "S", "is_html": "bad"}, {"subject": "S", "thread_id": 1},
			{"subject": "S", "thread_id": "t\n1"}, {"subject": "S", "include_signature": "bad"},
			{"to": []any{"a@example.com"}, "subject": "S", "body": "B"},
		}},
		{"update_draft", []map[string]any{
			{}, {"draft_id": "d1"}, {"draft_id": "d1", "to": []any{"a@example.com"}, "subject": "S"},
		}},
		{"trash_message", []map[string]any{{}, {"message_id": "m1"}}},
		{"untrash_message", []map[string]any{{}, {"message_id": "m1"}}},
		{"trash_thread", []map[string]any{{}, {"thread_id": "t1"}}},
		{"untrash_thread", []map[string]any{{}, {"thread_id": "t1"}}},
		{"archive_messages", []map[string]any{{"message_ids": "bad"}, {"message_ids": []any{}}, {"message_ids": []any{"m1"}}}},
		{"batch_trash_messages", []map[string]any{{"message_ids": "bad"}, {"message_ids": []any{}}, {"message_ids": []any{"m1"}}}},
		{"modify_message_labels", []map[string]any{
			{}, {"message_id": "m1", "add_label_ids": "bad"}, {"message_id": "m1", "remove_label_ids": "bad"},
			{"message_id": "m1"}, {"message_id": "m1", "add_label_ids": []any{"L1"}},
		}},
		{"modify_thread_labels", []map[string]any{
			{}, {"thread_id": "t1"}, {"thread_id": "t1", "add_label_ids": []any{"L1"}},
		}},
		{"create_label", []map[string]any{
			{}, {"name": "N", "label_list_visibility": 1}, {"name": "N", "message_list_visibility": 1},
			{"name": "N", "background_color": 1}, {"name": "N", "text_color": 1}, {"name": "N"},
		}},
		{"update_label", []map[string]any{
			{}, {"label_id": "L1", "name": 1}, {"label_id": "L1", "label_list_visibility": 1},
			{"label_id": "L1", "message_list_visibility": 1}, {"label_id": "L1"}, {"label_id": "L1", "name": "N"},
		}},
		{"send_email", []map[string]any{
			{"to": "bad"}, {"to": []any{"bad"}}, {"cc": "bad"}, {"cc": []any{"bad"}},
			{"bcc": "bad"}, {"bcc": []any{"bad"}}, {}, {"to": []any{"a@example.com"}, "from": 1},
			{"to": []any{"a@example.com"}, "from": "invalid"}, {"to": []any{"a@example.com"}, "subject": 1},
			{"to": []any{"a@example.com"}, "subject": "a\nb"}, {"to": []any{"a@example.com"}, "body": 1},
			{"to": []any{"a@example.com"}}, {"to": []any{"a@example.com"}, "subject": "S", "is_html": "bad"},
			{"to": []any{"a@example.com"}, "subject": "S", "include_signature": "bad"},
			{"to": []any{"a@example.com"}, "subject": "S", "body": "B"},
		}},
		{"reply_to_thread", []map[string]any{
			{}, {"thread_id": "t\n1", "body": "B"}, {"thread_id": "t1"},
			{"thread_id": "t1", "body": "B", "to": "bad"}, {"thread_id": "t1", "body": "B", "to": []any{"bad"}},
			{"thread_id": "t1", "body": "B", "cc": "bad"}, {"thread_id": "t1", "body": "B", "cc": []any{"bad"}},
			{"thread_id": "t1", "body": "B", "bcc": "bad"}, {"thread_id": "t1", "body": "B", "bcc": []any{"bad"}},
			{"thread_id": "t1", "body": "B", "reply_all": "bad"}, {"thread_id": "t1", "body": "B", "is_html": "bad"},
			{"thread_id": "t1", "body": "B", "include_signature": "bad"},
			{"thread_id": "t1", "body": "B"},
		}},
		{"forward_message", []map[string]any{
			{}, {"message_id": "m1", "recipients": "bad"}, {"message_id": "m1", "recipients": []any{"bad"}},
			{"message_id": "m1", "recipients": []any{}}, {"message_id": "m1", "recipients": []any{"a@example.com"}, "cc": "bad"},
			{"message_id": "m1", "recipients": []any{"a@example.com"}, "cc": []any{"bad"}},
			{"message_id": "m1", "recipients": []any{"a@example.com"}, "bcc": "bad"},
			{"message_id": "m1", "recipients": []any{"a@example.com"}, "bcc": []any{"bad"}},
			{"message_id": "m1", "recipients": []any{"a@example.com"}, "additional_text": 1},
			{"message_id": "m1", "recipients": []any{"a@example.com"}, "include_signature": "bad"},
			{"message_id": "m1", "recipients": []any{"a@example.com"}},
		}},
		{"send_draft", []map[string]any{{}, {"draft_id": "d1"}}},
		{"delete_message", []map[string]any{{}, {"message_id": "m1"}}},
		{"delete_thread", []map[string]any{{}, {"thread_id": "t1"}}},
		{"batch_delete_messages", []map[string]any{{"message_ids": "bad"}, {"message_ids": []any{}}, {"message_ids": []any{"m1"}}}},
		{"delete_draft", []map[string]any{{}, {"draft_id": "d1"}}},
		{"delete_label", []map[string]any{{}, {"label_id": "L1"}}},
	}

	for _, bc := range badCases {
		tl := byName[bc.tool]
		for _, a := range bc.args {
			if tl.Preview != nil {
				_, _ = tl.Preview(ctx, call(a))
			}
			_, _ = tl.Handler(ctx, call(a))
		}
	}

	// 3. Malformed payload & special thread/list branches.
	mode = "bad_data"
	_, _ = byName["get_message"].Handler(ctx, call(map[string]any{"message_id": "m1"}))
	_, _ = byName["get_thread"].Handler(ctx, call(map[string]any{"thread_id": "t1"}))
	_, _ = byName["get_draft"].Handler(ctx, call(map[string]any{"draft_id": "d1"}))
	_, _ = byName["send_draft"].Preview(ctx, call(map[string]any{"draft_id": "d1"}))

	mode = "infinite_thread"
	res, err := byName["get_thread"].Handler(ctx, call(map[string]any{"thread_id": "t1"}))
	if err != nil || res.(map[string]any)["complete"] != false {
		t.Fatalf("expected complete=false on maxThreadPages cap, got %v, %v", res, err)
	}

	mode = "empty_thread"
	if _, err := byName["reply_to_thread"].Preview(ctx, call(map[string]any{"thread_id": "t1", "body": "hi"})); err == nil {
		t.Fatal("expected error for empty thread in reply_to_thread")
	}
	mode = "mismatched_msg_thread"
	if _, err := byName["get_thread"].Handler(ctx, call(map[string]any{"thread_id": "t1"})); err == nil {
		t.Fatal("expected error for mismatched inner message threadId")
	}

	mode = "bad_list_items"
	_, _ = byName["list_threads"].Handler(ctx, call(map[string]any{}))
	_, _ = byName["list_drafts"].Handler(ctx, call(map[string]any{}))
	_, _ = byName["list_labels"].Handler(ctx, call(map[string]any{}))

	mode = "ok_reply_self_sender"
	// ResolveAccount error inside resolveAccountAndVerify.
	if _, err := resolveAccountAndVerify(ctx, reg, call(map[string]any{"account": "missing"})); err == nil {
		t.Fatal("expected error for unknown account")
	}
	// Default clock inside Module(reg) without WithClock.
	defaultMod := Module(reg)
	for _, tl := range defaultMod.Tools {
		if tl.Name == "get_today_unread" {
			if _, err := tl.Handler(ctx, call(map[string]any{})); err != nil {
				t.Fatalf("get_today_unread with default clock failed: %v", err)
			}
		}
	}
	// fetchMessageSummaryForPreview rejects response when API omits message ID.
	if _, err := byName["get_message"].Handler(ctx, call(map[string]any{"message_id": "m_fallback"})); err == nil {
		t.Fatal("expected error when get_message response omits ID")
	}
	// reply_to_thread self-sender fallback, reply_all with CC duplicate in To, and handler error.
	if _, err := byName["reply_to_thread"].Preview(ctx, call(map[string]any{"thread_id": "t1", "body": "hi"})); err != nil {
		t.Fatalf("reply_to_thread self-sender fallback failed: %v", err)
	}
	if _, err := byName["reply_to_thread"].Preview(ctx, call(map[string]any{"thread_id": "t1", "body": "hi", "reply_all": true})); err != nil {
		t.Fatalf("reply_to_thread reply_all cc-in-to failed: %v", err)
	}
	if _, err := byName["reply_to_thread"].Handler(ctx, call(map[string]any{"thread_id": "t1", "body": "hi"})); err == nil {
		t.Fatal("expected reply_to_thread handler upstream error")
	}
}

// fixedTestClock returns a fixed UTC time for internal coverage tests.
func fixedTestClock() time.Time {
	return time.Date(2027, 1, 1, 15, 0, 0, 0, time.UTC)
}
