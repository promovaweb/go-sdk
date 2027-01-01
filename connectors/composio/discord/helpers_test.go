package discord

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

// makeSnowflake builds a valid Discord snowflake for a given UTC time and
// sequence number without passing through float64.
func makeSnowflake(ts time.Time, seq uint64) string {
	ms := uint64(ts.UTC().UnixMilli() - discordEpochMillis)
	return strconv.FormatUint((ms<<22)|seq, 10)
}

// writeToolOK writes a successful Composio tool execution JSON response.
func writeToolOK(w http.ResponseWriter, logID string, data string) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = fmt.Fprintf(w, `{"successful":true,"data":%s,"log_id":%q}`, data, logID)
}

// writeToolErr writes a failed Composio tool execution JSON response.
func writeToolErr(w http.ResponseWriter, logID, msg, data string) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = fmt.Fprintf(w, `{"successful":false,"error":%q,"data":%s,"log_id":%q}`, msg, data, logID)
}

// TestSendMessageAndReplyMessage verifies message sending, safe mentions, and replies.
func TestSendMessageAndReplyMessage(t *testing.T) {
	t.Parallel()

	var lastArgs map[string]any
	bot, _ := newTestClients(t, func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Arguments map[string]any `json:"arguments"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		lastArgs = body.Arguments
		writeToolOK(w, "log_msg_1", `{"id":"1234567890123456789","channel_id":"111111111111111111","guild_id":"222222222222222222","timestamp":"2027-01-01T10:00:00Z"}`)
	})

	// Verbatim content preserved (leading/trailing spaces/newlines untouched) and safe allowed_mentions suppresses <@id>.
	rawContent := "  Olá <@999999999999999999>!\n  "
	color := 0x5865F2
	res, err := bot.SendMessage(context.Background(), SendMessageRequest{
		ChannelID:             " 111111111111111111 ",
		Content:               rawContent,
		Embeds:                []Embed{{Title: "Aviso", Description: "Detalhes", Color: &color, Footer: &EmbedFooter{Text: "Rodapé"}, Author: &EmbedAuthor{Name: "Bot"}, Fields: []EmbedField{{Name: "Campo", Value: "Valor"}}}},
		TTS:                   true,
		SuppressEmbeds:        true,
		SuppressNotifications: true,
	})
	if err != nil {
		t.Fatalf("SendMessage: %v", err)
	}
	if res.ID != "1234567890123456789" || res.LogID != "log_msg_1" {
		t.Fatalf("unexpected result: %+v", res)
	}
	if lastArgs["content"] != rawContent {
		t.Fatalf("content was modified: got %q, want %q", lastArgs["content"], rawContent)
	}
	am, _ := lastArgs["allowed_mentions"].(map[string]any)
	parseArr, _ := am["parse"].([]any)
	if len(parseArr) != 0 {
		t.Fatalf("expected empty allowed_mentions.parse by default, got %v", am)
	}
	if _, hasUsers := am["users"]; hasUsers {
		t.Fatalf("expected no allowed_mentions.users by default, got %v", am)
	}
	if strings.Contains(res.String(), "2027-01-01") || strings.Contains(res.GoString(), "2027-01-01") {
		t.Fatalf("MessageResult String/GoString should omit Raw: %s / %s", res.String(), res.GoString())
	}

	// Opt-in to notify only chosen users.
	_, err = bot.SendMessage(context.Background(), SendMessageRequest{
		ChannelID: "111111111111111111",
		Content:   "Oi <@333333333333333333> e <@444444444444444444>",
		Mentions:  MentionPolicy{UserIDs: []string{"333333333333333333"}},
	})
	if err != nil {
		t.Fatalf("SendMessage with UserIDs: %v", err)
	}
	am, _ = lastArgs["allowed_mentions"].(map[string]any)
	usersArr, _ := am["users"].([]any)
	if len(usersArr) != 1 || usersArr[0] != "333333333333333333" {
		t.Fatalf("expected allowed_mentions.users=[333333333333333333], got %v", am)
	}

	// Opt-in AllowUsers, AllowEveryone, AllowRoles (all vs RoleIDs).
	_, err = bot.SendMessage(context.Background(), SendMessageRequest{
		ChannelID: "111111111111111111",
		Content:   "@everyone <@&555555555555555555> <@333333333333333333>",
		Mentions:  MentionPolicy{AllowEveryone: true, AllowRoles: true, AllowUsers: true},
	})
	if err != nil {
		t.Fatalf("SendMessage with explicit mentions: %v", err)
	}
	_, err = bot.SendMessage(context.Background(), SendMessageRequest{
		ChannelID: "111111111111111111",
		Content:   "<@&555555555555555555>",
		Mentions:  MentionPolicy{AllowRoles: true, RoleIDs: []string{"555555555555555555"}},
	})
	if err != nil {
		t.Fatalf("SendMessage with RoleIDs: %v", err)
	}

	// ReplyMessage with FailIfNotExists=false and PingRepliedUser=true.
	failIfMissing := false
	rep, err := bot.ReplyMessage(context.Background(), ReplyMessageRequest{
		ChannelID:       "111111111111111111",
		MessageID:       "888888888888888888",
		Content:         "Resposta!",
		FailIfNotExists: &failIfMissing,
		PingRepliedUser: true,
		TTS:             true,
	})
	if err != nil || rep.ID == "" {
		t.Fatalf("ReplyMessage failed: %+v, %v", rep, err)
	}
	ref, _ := lastArgs["message_reference"].(map[string]any)
	if ref["fail_if_not_exists"] != false {
		t.Fatalf("expected explicit fail_if_not_exists=false, got %v", ref)
	}
	am, _ = lastArgs["allowed_mentions"].(map[string]any)
	if am["replied_user"] != true {
		t.Fatalf("expected replied_user=true, got %v", am)
	}
}

// TestSendMessageValidationAndUnicodeLimits checks mention guards, embed limits, and Unicode rune counting.
func TestSendMessageValidationAndUnicodeLimits(t *testing.T) {
	t.Parallel()

	bot, _ := newTestClients(t, func(w http.ResponseWriter, _ *http.Request) {
		writeToolOK(w, "log_ok", `{"id":"1234567890123456789","channel_id":"111111111111111111"}`)
	})
	ch := "111111111111111111"

	// Broadcast and role mentions blocked without opt-in.
	if _, err := bot.SendMessage(context.Background(), SendMessageRequest{ChannelID: ch, Content: "Olá @everyone"}); !errors.Is(err, ErrMentionNotAllowed) {
		t.Fatalf("expected ErrMentionNotAllowed for @everyone, got %v", err)
	}
	if _, err := bot.SendMessage(context.Background(), SendMessageRequest{ChannelID: ch, Content: "Olá @HERE"}); !errors.Is(err, ErrMentionNotAllowed) {
		t.Fatalf("expected ErrMentionNotAllowed for @HERE, got %v", err)
	}
	if _, err := bot.SendMessage(context.Background(), SendMessageRequest{ChannelID: ch, Content: "Oi <@&555555555555555555>"}); !errors.Is(err, ErrMentionNotAllowed) {
		t.Fatalf("expected ErrMentionNotAllowed for role mention, got %v", err)
	}
	if _, err := bot.SendMessage(context.Background(), SendMessageRequest{ChannelID: ch, Content: "ok", Mentions: MentionPolicy{RoleIDs: []string{"555555555555555555"}}}); !errors.Is(err, ErrMentionNotAllowed) {
		t.Fatalf("expected ErrMentionNotAllowed for RoleIDs without AllowRoles, got %v", err)
	}
	if _, err := bot.SendMessage(context.Background(), SendMessageRequest{ChannelID: ch, Content: "ok", Mentions: MentionPolicy{AllowUsers: true, UserIDs: []string{"333333333333333333"}}}); err == nil {
		t.Fatal("expected error for AllowUsers + UserIDs")
	}
	if _, err := bot.SendMessage(context.Background(), SendMessageRequest{ChannelID: ch, Content: "ok", Mentions: MentionPolicy{RepliedUser: true}}); err == nil {
		t.Fatal("expected error for RepliedUser in SendMessage")
	}
	if _, err := bot.SendMessage(context.Background(), SendMessageRequest{ChannelID: ch, Content: "ok", Mentions: MentionPolicy{AllowRoles: true, RoleIDs: []string{"bad"}}}); err == nil {
		t.Fatal("expected error for invalid role snowflake")
	}
	if _, err := bot.SendMessage(context.Background(), SendMessageRequest{ChannelID: ch, Content: "ok", Mentions: MentionPolicy{UserIDs: []string{"bad"}}}); err == nil {
		t.Fatal("expected error for invalid user snowflake")
	}
	tooManyIDs := make([]string, MaxAllowedMentionIDs+1)
	for i := range tooManyIDs {
		tooManyIDs[i] = "111111111111111111"
	}
	if _, err := bot.SendMessage(context.Background(), SendMessageRequest{ChannelID: ch, Content: "ok", Mentions: MentionPolicy{AllowRoles: true, RoleIDs: tooManyIDs}}); err == nil {
		t.Fatal("expected error for >100 RoleIDs")
	}
	if _, err := bot.SendMessage(context.Background(), SendMessageRequest{ChannelID: ch, Content: "ok", Mentions: MentionPolicy{UserIDs: tooManyIDs}}); err == nil {
		t.Fatal("expected error for >100 UserIDs")
	}

	// Discord Unicode code-point counting:
	// - Simple emoji 🔥 = 1 code point
	// - Flag 🇧🇷 = 2 code points (2 regional indicators)
	// - Compound ZWJ family emoji 👨‍👩‍👧‍👦 = 7 code points (4 people + 3 ZWJ)
	// - Combining accent e\u0301 = 2 code points
	zwjFamily := "👨‍👩‍👧‍👦"
	if utf8.RuneCountInString(zwjFamily) != 7 {
		t.Fatalf("expected 7 runes in ZWJ family emoji, got %d", utf8.RuneCountInString(zwjFamily))
	}
	exact2000 := strings.Repeat("🔥", 1989) + zwjFamily + "🇧🇷" + "e\u0301" // 1989 + 7 + 2 + 2 = 2000 code points
	if utf8.RuneCountInString(exact2000) != 2000 {
		t.Fatalf("setup error: got %d runes", utf8.RuneCountInString(exact2000))
	}
	if _, err := bot.SendMessage(context.Background(), SendMessageRequest{ChannelID: ch, Content: exact2000}); err != nil {
		t.Fatalf("expected 2000 code points (with compound ZWJ emoji) to succeed, got %v", err)
	}
	over2001 := exact2000 + "a"
	if _, err := bot.SendMessage(context.Background(), SendMessageRequest{ChannelID: ch, Content: over2001}); err == nil {
		t.Fatal("expected 2001 code points to fail")
	}

	// Basic missing/invalid inputs and ReplyMessage validation.
	if _, err := bot.SendMessage(context.Background(), SendMessageRequest{ChannelID: "bad", Content: "hi"}); err == nil {
		t.Fatal("expected invalid channel_id error")
	}
	if _, err := bot.SendMessage(context.Background(), SendMessageRequest{ChannelID: ch}); err == nil {
		t.Fatal("expected empty content+embeds error")
	}
	if _, err := bot.ReplyMessage(context.Background(), ReplyMessageRequest{ChannelID: "bad", MessageID: ch, Content: "hi"}); err == nil {
		t.Fatal("expected invalid channel_id in reply")
	}
	if _, err := bot.ReplyMessage(context.Background(), ReplyMessageRequest{ChannelID: ch, MessageID: "bad", Content: "hi"}); err == nil {
		t.Fatal("expected invalid message_id in reply")
	}
	if _, err := bot.ReplyMessage(context.Background(), ReplyMessageRequest{ChannelID: ch, MessageID: ch}); err == nil {
		t.Fatal("expected empty reply error")
	}
	if _, err := bot.ReplyMessage(context.Background(), ReplyMessageRequest{ChannelID: ch, MessageID: ch, Content: strings.Repeat("a", 2001)}); err == nil {
		t.Fatal("expected >2000 error in reply")
	}
	if _, err := bot.ReplyMessage(context.Background(), ReplyMessageRequest{ChannelID: ch, MessageID: ch, Content: "@everyone"}); !errors.Is(err, ErrMentionNotAllowed) {
		t.Fatalf("expected ErrMentionNotAllowed in reply, got %v", err)
	}

	// Embed limits validation.
	badColor := -1
	embedCases := [][]Embed{
		make([]Embed, MaxEmbeds+1),
		{{Color: &badColor}},
		{{Title: strings.Repeat("a", MaxEmbedTitleLength+1)}},
		{{Description: strings.Repeat("a", MaxEmbedDescriptionLength+1)}},
		{{Footer: &EmbedFooter{Text: strings.Repeat("a", MaxEmbedFooterTextLength+1)}}},
		{{Author: &EmbedAuthor{Name: strings.Repeat("a", MaxEmbedAuthorNameLength+1)}}},
		{{Fields: make([]EmbedField, MaxEmbedFields+1)}},
		{{Fields: []EmbedField{{Name: "", Value: "v"}}}},
		{{Fields: []EmbedField{{Name: strings.Repeat("a", MaxEmbedFieldNameLength+1), Value: "v"}}}},
		{{Fields: []EmbedField{{Name: "n", Value: strings.Repeat("a", MaxEmbedFieldValueLength+1)}}}},
		{
			{Description: strings.Repeat("a", 3001)},
			{Description: strings.Repeat("b", 3000)},
		},
	}
	for i, embs := range embedCases {
		if _, err := bot.SendMessage(context.Background(), SendMessageRequest{ChannelID: ch, Embeds: embs}); err == nil {
			t.Fatalf("embed validation case %d: expected error", i)
		}
	}

	// Snowflake edge cases: empty, non-digit, uint64 overflow.
	if _, err := validateSnowflake("id", ""); err == nil {
		t.Fatal("expected error for empty snowflake")
	}
	if _, err := parseSnowflakeUint64("1234567890123456a"); err == nil {
		t.Fatal("expected error for non-digit snowflake")
	}
	if _, err := parseSnowflakeUint64("99999999999999999999"); err == nil {
		t.Fatal("expected error for uint64 overflow snowflake")
	}
	if _, err := snowflakeTimestamp("short"); err == nil {
		t.Fatal("expected error for invalid snowflake timestamp")
	}
}

// TestSendMessageUncertainAndErrorResponses checks missing IDs and upstream errors.
func TestSendMessageUncertainAndErrorResponses(t *testing.T) {
	t.Parallel()

	t.Run("missing id returns ErrMessageResultUncertain", func(t *testing.T) {
		t.Parallel()
		bot, _ := newTestClients(t, func(w http.ResponseWriter, _ *http.Request) {
			writeToolOK(w, "log_no_id", `{"channel_id":"111111111111111111"}`)
		})
		res, err := bot.SendMessage(context.Background(), SendMessageRequest{ChannelID: "111111111111111111", Content: "hi"})
		if !errors.Is(err, ErrMessageResultUncertain) || res.LogID != "log_no_id" {
			t.Fatalf("got (%+v, %v), want ErrMessageResultUncertain", res, err)
		}
	})

	t.Run("unrecognized payload returns ErrUnrecognizedResponse", func(t *testing.T) {
		t.Parallel()
		bot, _ := newTestClients(t, func(w http.ResponseWriter, _ *http.Request) {
			writeToolOK(w, "log_bad", `[]`)
		})
		res, err := bot.SendMessage(context.Background(), SendMessageRequest{ChannelID: "111111111111111111", Content: "hi"})
		if !errors.Is(err, ErrUnrecognizedResponse) || res.LogID != "log_bad" {
			t.Fatalf("got (%+v, %v), want ErrUnrecognizedResponse", res, err)
		}
	})

	t.Run("provider error preserves LogID and Raw", func(t *testing.T) {
		t.Parallel()
		bot, _ := newTestClients(t, func(w http.ResponseWriter, _ *http.Request) {
			writeToolErr(w, "log_err", "Missing Permissions", `{"code":50013,"status":403}`)
		})
		res, err := bot.SendMessage(context.Background(), SendMessageRequest{ChannelID: "111111111111111111", Content: "hi"})
		if !errors.Is(err, ErrProviderAPI) || res.LogID != "log_err" || len(res.Raw) == 0 {
			t.Fatalf("got (%+v, %v), want ErrProviderAPI with LogID/Raw", res, err)
		}
	})

	t.Run("enveloped message payload decodes", func(t *testing.T) {
		t.Parallel()
		bot, _ := newTestClients(t, func(w http.ResponseWriter, _ *http.Request) {
			writeToolOK(w, "log_env", `{"message":{"id":"777777777777777777","channel_id":"111111111111111111"}}`)
		})
		res, err := bot.SendMessage(context.Background(), SendMessageRequest{ChannelID: "111111111111111111", Content: "hi"})
		if err != nil || res.ID != "777777777777777777" {
			t.Fatalf("got (%+v, %v)", res, err)
		}
	})
}

// TestOpenThread verifies channel and message thread creation and validation.
func TestOpenThread(t *testing.T) {
	t.Parallel()

	var lastSlug string
	bot, _ := newTestClients(t, func(w http.ResponseWriter, r *http.Request) {
		lastSlug = r.URL.Path[strings.LastIndex(r.URL.Path, "/")+1:]
		writeToolOK(w, "log_th", `{"thread":{"id":"999999999999999999","parent_id":"111111111111111111","name":"Dúvidas","type":11}}`)
	})
	ch := "111111111111111111"
	slow := int64(10)
	inv := false

	// From channel (private thread with initial message and tags).
	res, err := bot.OpenThread(context.Background(), CreateThreadRequest{
		ChannelID:          ch,
		Name:               "Dúvidas",
		Type:               12,
		AutoArchiveMinutes: 1440,
		SlowmodeSeconds:    &slow,
		Invitable:          &inv,
		AppliedTags:        []string{"222222222222222222"},
		InitialMessage:     &ThreadInitialMessage{Content: "Primeiro post", Embeds: []Embed{{Title: "T"}}},
	})
	if err != nil || lastSlug != SlugCreateThread || res.ID != "999999999999999999" {
		t.Fatalf("OpenThread channel: slug=%s res=%+v err=%v", lastSlug, res, err)
	}
	if strings.Contains(res.String(), "raw") || !strings.Contains(res.GoString(), redactedPlaceholder) {
		t.Fatalf("unexpected ThreadResult formatting: %s / %s", res.String(), res.GoString())
	}

	// From message.
	res, err = bot.OpenThread(context.Background(), CreateThreadRequest{
		ChannelID:          ch,
		MessageID:          "888888888888888888",
		Name:               "Discussão",
		AutoArchiveMinutes: 60,
		SlowmodeSeconds:    &slow,
	})
	if err != nil || lastSlug != SlugCreateThreadFromMessage || res.ID != "999999999999999999" {
		t.Fatalf("OpenThread message: slug=%s res=%+v err=%v", lastSlug, res, err)
	}

	// Validation errors.
	badSlow := int64(-1)
	badReqs := []CreateThreadRequest{
		{ChannelID: "bad", Name: "ok"},
		{ChannelID: ch, Name: "   "},
		{ChannelID: ch, Name: strings.Repeat("a", MaxThreadNameLength+1)},
		{ChannelID: ch, Name: "ok", AutoArchiveMinutes: 99},
		{ChannelID: ch, Name: "ok", SlowmodeSeconds: &badSlow},
		{ChannelID: ch, MessageID: "bad", Name: "ok"},
		{ChannelID: ch, MessageID: ch, Name: "ok", Type: 11},
		{ChannelID: ch, Name: "ok", Type: 99},
		{ChannelID: ch, Name: "ok", Type: 11, Invitable: &inv},
		{ChannelID: ch, Name: "ok", AppliedTags: []string{"bad"}},
		{ChannelID: ch, Name: "ok", InitialMessage: &ThreadInitialMessage{}},
		{ChannelID: ch, Name: "ok", InitialMessage: &ThreadInitialMessage{Content: strings.Repeat("a", 2001)}},
		{ChannelID: ch, Name: "ok", InitialMessage: &ThreadInitialMessage{Content: "@everyone"}},
	}
	for i, r := range badReqs {
		if _, err := bot.OpenThread(context.Background(), r); err == nil {
			t.Fatalf("OpenThread validation case %d: expected error", i)
		}
	}

	// Error / missing id / unrecognized response.
	botErr, _ := newTestClients(t, func(w http.ResponseWriter, _ *http.Request) {
		writeToolErr(w, "log_e", "forbidden", `{"status":403}`)
	})
	if _, err := botErr.OpenThread(context.Background(), CreateThreadRequest{ChannelID: ch, Name: "ok"}); !errors.Is(err, ErrProviderAPI) {
		t.Fatalf("expected ErrProviderAPI, got %v", err)
	}
	botNoID, _ := newTestClients(t, func(w http.ResponseWriter, _ *http.Request) {
		writeToolOK(w, "log_n", `{}`)
	})
	if _, err := botNoID.OpenThread(context.Background(), CreateThreadRequest{ChannelID: ch, Name: "ok"}); !errors.Is(err, ErrActionResultUncertain) {
		t.Fatalf("expected ErrActionResultUncertain, got %v", err)
	}
	botBad, _ := newTestClients(t, func(w http.ResponseWriter, _ *http.Request) {
		writeToolOK(w, "log_b", `[]`)
	})
	if _, err := botBad.OpenThread(context.Background(), CreateThreadRequest{ChannelID: ch, Name: "ok"}); !errors.Is(err, ErrUnrecognizedResponse) {
		t.Fatalf("expected ErrUnrecognizedResponse, got %v", err)
	}
}

// TestSendDirectMessage verifies 2-step DM creation and partial error reporting.
func TestSendDirectMessage(t *testing.T) {
	t.Parallel()

	step := 0
	bot, _ := newTestClients(t, func(w http.ResponseWriter, r *http.Request) {
		step++
		slug := r.URL.Path[strings.LastIndex(r.URL.Path, "/")+1:]
		if slug == SlugCreateDM {
			writeToolOK(w, "log_dm_1", `{"id":"555555555555555555"}`)
			return
		}
		writeToolOK(w, "log_dm_2", `{"id":"666666666666666666","channel_id":"555555555555555555","timestamp":"2027-01-01T10:00:00Z"}`)
	})

	res, err := bot.SendDirectMessage(context.Background(), DirectMessageRequest{
		RecipientID: "444444444444444444",
		Content:     "Olá via DM",
	})
	if err != nil || res.DMChannelID != "555555555555555555" || res.MessageID != "666666666666666666" || len(res.LogIDs) != 2 || len(res.Raws) != 2 {
		t.Fatalf("SendDirectMessage: res=%+v err=%v", res, err)
	}
	if !strings.Contains(res.String(), "555555555555555555") || !strings.Contains(res.GoString(), redactedPlaceholder) {
		t.Fatalf("unexpected DirectMessageResult formatting: %s / %s", res.String(), res.GoString())
	}

	// Step 2 failure preserves DMChannelID, LogIDs, and Raws.
	botFail2, _ := newTestClients(t, func(w http.ResponseWriter, r *http.Request) {
		slug := r.URL.Path[strings.LastIndex(r.URL.Path, "/")+1:]
		if slug == SlugCreateDM {
			writeToolOK(w, "log_1", `{"id":"555555555555555555"}`)
			return
		}
		writeToolErr(w, "log_2", "Cannot send messages to this user", `{"code":50007,"status":403}`)
	})
	partial, err := botFail2.SendDirectMessage(context.Background(), DirectMessageRequest{
		RecipientID: "444444444444444444",
		Content:     "hi",
	})
	if !errors.Is(err, ErrProviderAPI) || partial.DMChannelID != "555555555555555555" || len(partial.LogIDs) != 2 {
		t.Fatalf("expected partial DMChannelID + 2 LogIDs, got (%+v, %v)", partial, err)
	}

	// Step 1 error, missing DM id, bad DM payload, step 2 missing id & bad payload.
	cases := []struct {
		name    string
		handler http.HandlerFunc
		wantErr error
	}{
		{"dm err", func(w http.ResponseWriter, _ *http.Request) { writeToolErr(w, "l1", "forbidden", `{"status":403}`) }, ErrProviderAPI},
		{"dm bad", func(w http.ResponseWriter, _ *http.Request) { writeToolOK(w, "l1", `[]`) }, ErrUnrecognizedResponse},
		{"dm no id", func(w http.ResponseWriter, _ *http.Request) { writeToolOK(w, "l1", `{}`) }, ErrActionResultUncertain},
		{"msg bad", func(w http.ResponseWriter, r *http.Request) {
			if strings.HasSuffix(r.URL.Path, SlugCreateDM) {
				writeToolOK(w, "l1", `{"id":"555555555555555555"}`)
				return
			}
			writeToolOK(w, "l2", `[]`)
		}, ErrUnrecognizedResponse},
		{"msg no id", func(w http.ResponseWriter, r *http.Request) {
			if strings.HasSuffix(r.URL.Path, SlugCreateDM) {
				writeToolOK(w, "l1", `{"id":"555555555555555555"}`)
				return
			}
			writeToolOK(w, "l2", `{}`)
		}, ErrMessageResultUncertain},
	}
	for _, tc := range cases {
		c, _ := newTestClients(t, tc.handler)
		if _, err := c.SendDirectMessage(context.Background(), DirectMessageRequest{RecipientID: "444444444444444444", Content: "hi"}); !errors.Is(err, tc.wantErr) {
			t.Fatalf("%s: got %v, want %v", tc.name, err, tc.wantErr)
		}
	}

	// Input validation.
	for _, req := range []DirectMessageRequest{
		{RecipientID: "bad", Content: "hi"},
		{RecipientID: "444444444444444444"},
		{RecipientID: "444444444444444444", Content: "hi", Mentions: MentionPolicy{RepliedUser: true}},
		{RecipientID: "444444444444444444", Content: strings.Repeat("a", 2001)},
		{RecipientID: "444444444444444444", Content: "@everyone"},
	} {
		if _, err := bot.SendDirectMessage(context.Background(), req); err == nil {
			t.Fatalf("expected validation error for %+v", req)
		}
	}
}

// TestReadChannelHistory verifies pagination, cursor guards, and uint64 chronological sorting.
func TestReadChannelHistory(t *testing.T) {
	t.Parallel()

	// Multi-page backward pagination + ascending uint64 snowflake ordering (above 2^53 float64 limit!).
	id1 := "1300000000000000001"
	id2 := "1300000000000000002"
	id3 := "1300000000000000003"
	calls := 0
	bot, _ := newTestClients(t, func(w http.ResponseWriter, _ *http.Request) {
		calls++
		if calls == 1 {
			// Newest first from Discord; id2 has empty content (no MESSAGE_CONTENT intent).
			writeToolOK(w, "log_p1", fmt.Sprintf(`[{"id":%q,"content":"terceira","author":{"id":"100000000000000001","username":"alice"}},{"id":%q,"content":""}]`, id3, id2))
			return
		}
		writeToolOK(w, "log_p2", fmt.Sprintf(`[{"id":%q,"content":"primeira"}]`, id1))
	})

	res, err := bot.ReadChannelHistory(context.Background(), ChannelHistoryRequest{
		ChannelID: "111111111111111111",
		PageSize:  2,
		MaxPages:  5,
	})
	if err != nil {
		t.Fatalf("ReadChannelHistory: %v", err)
	}
	if len(res.Messages) != 3 || res.Messages[0].ID != id1 || res.Messages[1].ID != id2 || res.Messages[2].ID != id3 {
		t.Fatalf("expected chronological order [id1,id2,id3], got %+v", res.Messages)
	}
	if res.OldestID != id1 || res.NewestID != id3 || res.PagesRead != 2 || res.Truncated || len(res.LogIDs) != 2 {
		t.Fatalf("unexpected metadata: %+v", res)
	}
	if strings.Contains(res.String(), "terceira") || strings.Contains(res.GoString(), "terceira") {
		t.Fatalf("history String/GoString leaked message text: %s / %s", res.String(), res.GoString())
	}

	// After mode + MaxMessages mid-page truncation + exact MaxMessages truncation.
	botAfter, _ := newTestClients(t, func(w http.ResponseWriter, _ *http.Request) {
		writeToolOK(w, "log_a", fmt.Sprintf(`{"messages":[{"id":%q,"content":"a"},{"id":%q,"content":"b"},{"id":%q,"content":"c"}]}`, id1, id2, id3))
	})
	afterRes, err := botAfter.ReadChannelHistory(context.Background(), ChannelHistoryRequest{
		ChannelID:   "111111111111111111",
		After:       "1300000000000000000",
		PageSize:    3,
		MaxMessages: 2,
	})
	if err != nil || len(afterRes.Messages) != 2 || !afterRes.Truncated || afterRes.Messages[0].ID != id1 {
		t.Fatalf("after MaxMessages: %+v, %v", afterRes, err)
	}
	exactRes, err := botAfter.ReadChannelHistory(context.Background(), ChannelHistoryRequest{
		ChannelID:   "111111111111111111",
		Before:      "1300000000000000099",
		PageSize:    3,
		MaxMessages: 3,
	})
	if err != nil || len(exactRes.Messages) != 3 || !exactRes.Truncated {
		t.Fatalf("exact MaxMessages: %+v, %v", exactRes, err)
	}
	beforeCut, err := botAfter.ReadChannelHistory(context.Background(), ChannelHistoryRequest{
		ChannelID:   "111111111111111111",
		PageSize:    3,
		MaxMessages: 2,
	})
	if err != nil || len(beforeCut.Messages) != 2 || !beforeCut.Truncated || beforeCut.Messages[1].ID != id3 {
		t.Fatalf("before MaxMessages: %+v, %v", beforeCut, err)
	}

	// After mode multi-page pagination (advances cursor to maxStr).
	afterCalls := 0
	botAfter2, _ := newTestClients(t, func(w http.ResponseWriter, _ *http.Request) {
		afterCalls++
		if afterCalls == 1 {
			writeToolOK(w, "la1", fmt.Sprintf(`[{"id":%q},{"id":%q}]`, id2, id1))
			return
		}
		writeToolOK(w, "la2", fmt.Sprintf(`[{"id":%q}]`, id3))
	})
	if a2, aErr := botAfter2.ReadChannelHistory(context.Background(), ChannelHistoryRequest{
		ChannelID: "111111111111111111",
		After:     "1300000000000000000",
		PageSize:  2,
		MaxPages:  5,
	}); aErr != nil || len(a2.Messages) != 3 || a2.PagesRead != 2 {
		t.Fatalf("after multi-page: %+v, %v", a2, aErr)
	}

	// Around mode (1 page) + MaxPages truncation + Repeated cursor.
	aroundRes, err := botAfter.ReadChannelHistory(context.Background(), ChannelHistoryRequest{
		ChannelID: "111111111111111111",
		Around:    id2,
	})
	if err != nil || aroundRes.PagesRead != 1 {
		t.Fatalf("around mode: %+v, %v", aroundRes, err)
	}
	maxPageRes, err := botAfter.ReadChannelHistory(context.Background(), ChannelHistoryRequest{
		ChannelID: "111111111111111111",
		PageSize:  3,
		MaxPages:  1,
	})
	if err != nil || !maxPageRes.Truncated {
		t.Fatalf("MaxPages truncation: %+v, %v", maxPageRes, err)
	}
	// Repeated cursor (same IDs returned every page) + duplicate ID deduplication.
	dupCalls := 0
	repBot, _ := newTestClients(t, func(w http.ResponseWriter, _ *http.Request) {
		dupCalls++
		if dupCalls == 1 {
			writeToolOK(w, "log_rep1", fmt.Sprintf(`[{"id":%q},{"id":%q}]`, id3, id2))
			return
		}
		writeToolOK(w, "log_rep2", fmt.Sprintf(`[{"id":%q},{"id":%q}]`, id2, id2))
	})
	repRes, err := repBot.ReadChannelHistory(context.Background(), ChannelHistoryRequest{
		ChannelID: "111111111111111111",
		PageSize:  2,
		MaxPages:  5,
	})
	if !errors.Is(err, ErrRepeatedCursor) || len(repRes.Messages) != 2 {
		t.Fatalf("expected ErrRepeatedCursor with partial, got (%+v, %v)", repRes, err)
	}

	// Empty list recognized without error; error/bad payload/bad id.
	emptyBot, _ := newTestClients(t, func(w http.ResponseWriter, _ *http.Request) { writeToolOK(w, "l0", `[]`) })
	if eRes, err := emptyBot.ReadChannelHistory(context.Background(), ChannelHistoryRequest{ChannelID: "111111111111111111"}); err != nil || len(eRes.Messages) != 0 {
		t.Fatalf("empty history: %+v, %v", eRes, err)
	}
	errBot, _ := newTestClients(t, func(w http.ResponseWriter, _ *http.Request) { writeToolErr(w, "le", "forbidden", `{"status":403}`) })
	if _, err := errBot.ReadChannelHistory(context.Background(), ChannelHistoryRequest{ChannelID: "111111111111111111"}); !errors.Is(err, ErrProviderAPI) {
		t.Fatalf("expected ErrProviderAPI, got %v", err)
	}
	badShapeBot, _ := newTestClients(t, func(w http.ResponseWriter, _ *http.Request) { writeToolOK(w, "lb", `{"unexpected":true}`) })
	if _, err := badShapeBot.ReadChannelHistory(context.Background(), ChannelHistoryRequest{ChannelID: "111111111111111111"}); !errors.Is(err, ErrUnrecognizedResponse) {
		t.Fatalf("expected ErrUnrecognizedResponse, got %v", err)
	}
	badIDBot, _ := newTestClients(t, func(w http.ResponseWriter, _ *http.Request) { writeToolOK(w, "li", `[{"id":"not-a-snowflake"}]`) })
	if _, err := badIDBot.ReadChannelHistory(context.Background(), ChannelHistoryRequest{ChannelID: "111111111111111111"}); !errors.Is(err, ErrUnrecognizedResponse) {
		t.Fatalf("expected ErrUnrecognizedResponse for bad id, got %v", err)
	}

	// Input validation.
	for _, req := range []ChannelHistoryRequest{
		{ChannelID: "bad"},
		{ChannelID: "111111111111111111", Before: id1, After: id2},
		{ChannelID: "111111111111111111", Before: "bad"},
		{ChannelID: "111111111111111111", After: "bad"},
		{ChannelID: "111111111111111111", Around: "bad"},
		{ChannelID: "111111111111111111", PageSize: 101},
		{ChannelID: "111111111111111111", MaxPages: -1},
		{ChannelID: "111111111111111111", Around: id1, MaxPages: 2},
		{ChannelID: "111111111111111111", MaxMessages: -1},
	} {
		if _, err := bot.ReadChannelHistory(context.Background(), req); err == nil {
			t.Fatalf("expected validation error for %+v", req)
		}
	}
}

// TestGuildsAndChannels verifies UserClient.ListGuilds, BotClient.ConnectedGuild, and BotClient.ListChannels.
func TestGuildsAndChannels(t *testing.T) {
	t.Parallel()

	g1 := "111111111111111111"
	g2 := "222222222222222222"
	g3 := "333333333333333333"

	// UserClient.ListGuilds multi-page + Before + MaxGuilds + RepeatedCursor + errors.
	page := 0
	_, user := newTestClients(t, func(w http.ResponseWriter, _ *http.Request) {
		page++
		if page == 1 {
			writeToolOK(w, "lg1", fmt.Sprintf(`[{"id":%q,"name":"G1","owner":true},{"id":%q,"name":"G2"}]`, g1, g2))
			return
		}
		writeToolOK(w, "lg2", fmt.Sprintf(`[{"id":%q,"name":"G3"}]`, g3))
	})
	gRes, err := user.ListGuilds(context.Background(), ListGuildsRequest{PageSize: 2, WithCounts: true})
	if err != nil || len(gRes.Guilds) != 3 || gRes.PagesRead != 2 || gRes.Truncated {
		t.Fatalf("ListGuilds: %+v, %v", gRes, err)
	}
	if !strings.Contains(gRes.String(), "Guilds:3") || !strings.Contains(gRes.GoString(), redactedPlaceholder) {
		t.Fatalf("unexpected GuildListResult formatting: %s / %s", gRes.String(), gRes.GoString())
	}

	_, userRep := newTestClients(t, func(w http.ResponseWriter, _ *http.Request) {
		writeToolOK(w, "lr", fmt.Sprintf(`{"guilds":[{"id":%q,"name":"G1"},{"id":%q,"name":"G2"}]}`, g1, g2))
	})
	if _, rErr := userRep.ListGuilds(context.Background(), ListGuildsRequest{Before: g3, PageSize: 2, MaxPages: 4}); !errors.Is(rErr, ErrRepeatedCursor) {
		t.Fatalf("expected ErrRepeatedCursor, got %v", rErr)
	}
	if truncRes, tErr := userRep.ListGuilds(context.Background(), ListGuildsRequest{PageSize: 2, MaxGuilds: 1}); tErr != nil || len(truncRes.Guilds) != 1 || !truncRes.Truncated {
		t.Fatalf("MaxGuilds cut: %+v, %v", truncRes, tErr)
	}
	if exactRes, eErr := userRep.ListGuilds(context.Background(), ListGuildsRequest{PageSize: 2, MaxGuilds: 2}); eErr != nil || !exactRes.Truncated {
		t.Fatalf("MaxGuilds exact: %+v, %v", exactRes, eErr)
	}
	if maxPRes, mErr := userRep.ListGuilds(context.Background(), ListGuildsRequest{PageSize: 2, MaxPages: 1}); mErr != nil || !maxPRes.Truncated {
		t.Fatalf("MaxPages cut: %+v, %v", maxPRes, mErr)
	}
	_, userEmpty := newTestClients(t, func(w http.ResponseWriter, _ *http.Request) { writeToolOK(w, "le", `[]`) })
	if eRes, eErr := userEmpty.ListGuilds(context.Background(), ListGuildsRequest{}); eErr != nil || len(eRes.Guilds) != 0 {
		t.Fatalf("empty ListGuilds: %+v, %v", eRes, eErr)
	}
	_, userErr := newTestClients(t, func(w http.ResponseWriter, _ *http.Request) { writeToolErr(w, "lerr", "forbidden", `{"status":403}`) })
	if _, uErr := userErr.ListGuilds(context.Background(), ListGuildsRequest{}); !errors.Is(uErr, ErrProviderAPI) {
		t.Fatalf("expected ErrProviderAPI, got %v", uErr)
	}
	_, userBad := newTestClients(t, func(w http.ResponseWriter, _ *http.Request) { writeToolOK(w, "lb", `{"bad":1}`) })
	if _, bErr := userBad.ListGuilds(context.Background(), ListGuildsRequest{}); !errors.Is(bErr, ErrUnrecognizedResponse) {
		t.Fatalf("expected ErrUnrecognizedResponse, got %v", bErr)
	}
	_, userBadID := newTestClients(t, func(w http.ResponseWriter, _ *http.Request) { writeToolOK(w, "li", `[{"id":"bad"}]`) })
	if _, idErr := userBadID.ListGuilds(context.Background(), ListGuildsRequest{}); !errors.Is(idErr, ErrUnrecognizedResponse) {
		t.Fatalf("expected ErrUnrecognizedResponse for bad guild id, got %v", idErr)
	}
	for _, req := range []ListGuildsRequest{
		{Before: g1, After: g2},
		{Before: "bad"},
		{After: "bad"},
		{PageSize: 201},
		{MaxPages: -1},
		{MaxGuilds: -1},
	} {
		if _, vErr := user.ListGuilds(context.Background(), req); vErr == nil {
			t.Fatalf("expected validation error for %+v", req)
		}
	}

	// BotClient.ConnectedGuild + BotClient.ListChannels.
	bot, _ := newTestClients(t, func(w http.ResponseWriter, r *http.Request) {
		slug := r.URL.Path[strings.LastIndex(r.URL.Path, "/")+1:]
		switch slug {
		case SlugGetConnectedGuild:
			writeToolOK(w, "lc1", fmt.Sprintf(`{"guild_id":%q,"name":"Promovaweb"}`, g1))
		case SlugGetGuild:
			writeToolOK(w, "lc2", fmt.Sprintf(`{"guild":{"id":%q,"name":"Promovaweb","approximate_member_count":42}}`, g1))
		case SlugListGuildChannels:
			writeToolOK(w, "lc3", fmt.Sprintf(`[{"id":"444444444444444444","guild_id":%q,"name":"geral","type":0,"position":1}]`, g1))
		}
	})
	cg, err := bot.ConnectedGuild(context.Background(), ConnectedGuildRequest{WithCounts: true})
	if err != nil || cg.Guild.ID != g1 || cg.Guild.ApproximateMemberCount == nil || *cg.Guild.ApproximateMemberCount != 42 || len(cg.LogIDs) != 2 {
		t.Fatalf("ConnectedGuild: %+v, %v", cg, err)
	}
	if !strings.Contains(cg.String(), "Promovaweb") || !strings.Contains(cg.GoString(), redactedPlaceholder) {
		t.Fatalf("unexpected GuildResult formatting: %s / %s", cg.String(), cg.GoString())
	}

	chRes, err := bot.ListChannels(context.Background(), ListChannelsRequest{})
	if err != nil || chRes.GuildID != g1 || len(chRes.Channels) != 1 || len(chRes.LogIDs) != 2 {
		t.Fatalf("ListChannels auto-resolve: %+v, %v", chRes, err)
	}
	if !strings.Contains(chRes.String(), "Channels:1") || !strings.Contains(chRes.GoString(), redactedPlaceholder) {
		t.Fatalf("unexpected ChannelListResult formatting: %s / %s", chRes.String(), chRes.GoString())
	}
	chRes2, err := bot.ListChannels(context.Background(), ListChannelsRequest{GuildID: g1})
	if err != nil || len(chRes2.LogIDs) != 1 {
		t.Fatalf("ListChannels explicit: %+v, %v", chRes2, err)
	}
	if _, err := bot.ListChannels(context.Background(), ListChannelsRequest{GuildID: "bad"}); err == nil {
		t.Fatal("expected error for invalid GuildID")
	}

	// Error paths for ConnectedGuild and ListChannels.
	botErr1, _ := newTestClients(t, func(w http.ResponseWriter, _ *http.Request) { writeToolErr(w, "e1", "forbidden", `{"status":403}`) })
	if _, err := botErr1.ConnectedGuild(context.Background(), ConnectedGuildRequest{}); !errors.Is(err, ErrProviderAPI) {
		t.Fatalf("expected ErrProviderAPI, got %v", err)
	}
	if _, err := botErr1.ListChannels(context.Background(), ListChannelsRequest{}); !errors.Is(err, ErrProviderAPI) {
		t.Fatalf("expected ErrProviderAPI on ListChannels auto-resolve, got %v", err)
	}
	if _, err := botErr1.ListChannels(context.Background(), ListChannelsRequest{GuildID: g1}); !errors.Is(err, ErrProviderAPI) {
		t.Fatalf("expected ErrProviderAPI on ListChannels, got %v", err)
	}
	botBadG, _ := newTestClients(t, func(w http.ResponseWriter, _ *http.Request) { writeToolOK(w, "b1", `{}`) })
	if _, err := botBadG.ConnectedGuild(context.Background(), ConnectedGuildRequest{}); !errors.Is(err, ErrUnrecognizedResponse) {
		t.Fatalf("expected ErrUnrecognizedResponse, got %v", err)
	}
	botErr2, _ := newTestClients(t, func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, SlugGetConnectedGuild) {
			writeToolOK(w, "l1", fmt.Sprintf(`{"id":%q}`, g1))
			return
		}
		writeToolErr(w, "l2", "forbidden", `{"status":403}`)
	})
	if _, err := botErr2.ConnectedGuild(context.Background(), ConnectedGuildRequest{WithCounts: true}); !errors.Is(err, ErrProviderAPI) {
		t.Fatalf("expected ErrProviderAPI on GetGuild, got %v", err)
	}
	botBad2, _ := newTestClients(t, func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, SlugGetConnectedGuild) {
			writeToolOK(w, "l1", fmt.Sprintf(`{"id":%q}`, g1))
			return
		}
		writeToolOK(w, "l2", `{}`)
	})
	if _, err := botBad2.ConnectedGuild(context.Background(), ConnectedGuildRequest{WithCounts: true}); !errors.Is(err, ErrUnrecognizedResponse) {
		t.Fatalf("expected ErrUnrecognizedResponse on GetGuild, got %v", err)
	}
	botBadCh, _ := newTestClients(t, func(w http.ResponseWriter, _ *http.Request) { writeToolOK(w, "b2", `{"nope":1}`) })
	if _, err := botBadCh.ListChannels(context.Background(), ListChannelsRequest{GuildID: g1}); !errors.Is(err, ErrUnrecognizedResponse) {
		t.Fatalf("expected ErrUnrecognizedResponse on ListChannels, got %v", err)
	}
}

// TestSendWebhookAndSecretRedaction verifies official host validation and webhook secret redaction.
func TestSendWebhookAndSecretRedaction(t *testing.T) {
	t.Parallel()

	secretTok := "whsec_SuperSecretToken987654321"
	whURL := "https://canary.discord.com/api/v10/webhooks/123456789012345678/" + secretTok

	var lastArgs map[string]any
	bot, _ := newTestClients(t, func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Arguments map[string]any `json:"arguments"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		lastArgs = body.Arguments
		writeToolOK(w, "log_wh", fmt.Sprintf(`{"id":"999999999999999999","channel_id":"111111111111111111","token":%q}`, secretTok))
	})

	res, err := bot.SendWebhook(context.Background(), SendWebhookRequest{
		WebhookURL:  NewSecret(whURL),
		Content:     "Deploy concluído",
		Username:    "CI Bot",
		AvatarURL:   "https://cdn.discordapp.com/avatars/1/a.png",
		ThreadName:  "Release 1.0",
		AppliedTags: []string{"222222222222222222"},
		TTS:         true,
	})
	if err != nil || res.MessageID != "999999999999999999" {
		t.Fatalf("SendWebhook: %+v, %v", res, err)
	}
	if lastArgs["webhook_id"] != "123456789012345678" || lastArgs["webhook_token"] != secretTok {
		t.Fatalf("unexpected webhook args: %v", lastArgs)
	}
	// Token MUST NEVER appear in Raw, String, GoString, %v, %+v, %#v!
	if strings.Contains(string(res.Raw), secretTok) {
		t.Fatalf("WebhookMessageResult.Raw leaked token: %s", string(res.Raw))
	}
	for _, s := range []string{res.String(), res.GoString(), fmt.Sprintf("%v", res), fmt.Sprintf("%+v", res), fmt.Sprintf("%#v", res)} {
		if strings.Contains(s, secretTok) {
			t.Fatalf("WebhookMessageResult leaked token in formatted output: %q", s)
		}
	}

	// Direct token-returning management tool (CreateWebhook) keeps Data on success.
	botMgmt, _ := newTestClients(t, func(w http.ResponseWriter, _ *http.Request) {
		writeToolOK(w, "log_cw", fmt.Sprintf(`{"id":"123456789012345678","token":%q}`, secretTok))
	})
	cwRes, _, cwErr := botMgmt.CreateWebhook(context.Background(), CreateWebhookParams{ChannelID: "111111111111111111", Name: "Alerts"})
	if cwErr != nil || !strings.Contains(string(cwRes.Data), secretTok) {
		t.Fatalf("CreateWebhook should preserve token in Data on success: %v, %s", cwErr, string(cwRes.Data))
	}

	// Explicit Wait=false sends wait=false and succeeds even without message id.
	waitFalse := false
	botNoWait, _ := newTestClients(t, func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Arguments map[string]any `json:"arguments"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		lastArgs = body.Arguments
		writeToolOK(w, "log_nw", `{"id":"888888888888888888","channel_id":"111111111111111111"}`)
	})
	nwRes, err := botNoWait.SendWebhook(context.Background(), SendWebhookRequest{
		WebhookID:    "123456789012345678",
		WebhookToken: NewSecret(secretTok),
		Poll:         json.RawMessage(`{"question":{"text":"Ok?"}}`),
		ThreadID:     "333333333333333333",
		Wait:         &waitFalse,
	})
	if err != nil || lastArgs["wait"] != false || nwRes.MessageID != "888888888888888888" {
		t.Fatalf("Wait=false failed: res=%+v args=%v err=%v", nwRes, lastArgs, err)
	}

	// Official Discord hosts vs rejected untrusted hosts.
	for _, okURL := range []string{
		"https://discord.com/api/webhooks/123456789012345678/tok1",
		"https://discordapp.com/api/webhooks/123456789012345678/tok1",
		"https://ptb.discord.com/api/webhooks/123456789012345678/tok1",
		"https://canary.discordapp.com:443/api/v10/webhooks/123456789012345678/tok1",
	} {
		if _, _, pErr := parseOfficialWebhookURL(okURL); pErr != nil {
			t.Fatalf("expected official URL %q to be accepted, got %v", okURL, pErr)
		}
	}
	for _, badURL := range []string{
		"http://discord.com/api/webhooks/123456789012345678/tok1",
		"https://evil.example/api/webhooks/123456789012345678/tok1",
		"https://discord.com.evil.com/api/webhooks/123456789012345678/tok1",
		"https://user:pass@discord.com/api/webhooks/123456789012345678/tok1",
		"https://discord.com:8443/api/webhooks/123456789012345678/tok1",
		"https://discord.com/wrong/path/123456789012345678/tok1",
		"https://discord.com/api/webhooks/not-snowflake/tok1",
		"https://discord.com/api/webhooks/123456789012345678/%20%20",
	} {
		if _, _, pErr := parseOfficialWebhookURL(badURL); pErr == nil {
			t.Fatalf("expected untrusted/bad URL %q to be rejected", badURL)
		}
	}

	// Malformed upstream error echoing the secret token (plain, JSON-escaped, URL-encoded)
	// must redact it from Error(), Unwrap(), ProviderError.Data, LogID, and WebhookMessageResult.Raw!
	botLeakErr, _ := newTestClients(t, func(w http.ResponseWriter, _ *http.Request) {
		writeToolErr(w, "log_"+secretTok, "Invalid webhook token "+secretTok+" at "+whURL,
			fmt.Sprintf(`{"code":50027,"status":401,"url":"https:\/\/canary.discord.com\/api\/v10\/webhooks\/123456789012345678\/%s"}`, secretTok))
	})
	leakRes, err := botLeakErr.SendWebhook(context.Background(), SendWebhookRequest{
		WebhookURL: NewSecret(whURL),
		Content:    "hi",
	})
	if !errors.Is(err, ErrProviderAPI) {
		t.Fatalf("expected ErrProviderAPI, got %v", err)
	}
	var leakPE *ProviderError
	if !errors.As(err, &leakPE) {
		t.Fatalf("expected *ProviderError, got %T", err)
	}
	unwrapped := errors.Unwrap(err)
	allLeakSurfaces := fmt.Sprintf("%v | %+v | %#v | %s | %s | %+v | %s | %s",
		err, err, err, string(leakPE.Data), leakPE.LogID, unwrapped, string(leakRes.Raw), leakRes.LogID)
	if strings.Contains(allLeakSurfaces, secretTok) {
		t.Fatalf("webhook error/result leaked secret token: %s", allLeakSurfaces)
	}

	// Non-provider error with secret token also redacted while preserving errors.Is without exposing raw cause via Unwrap.
	cause := errors.New("raw failure with " + secretTok)
	red := scrubErrorSecrets(cause, secretTok)
	if !errors.Is(red, cause) || strings.Contains(red.Error(), secretTok) || errors.Unwrap(red) != nil {
		t.Fatalf("scrubErrorSecrets failed: err=%q unwrap=%v", red.Error(), errors.Unwrap(red))
	}
	if scrubErrorSecrets(errors.New("clean"), secretTok).Error() != "clean" {
		t.Fatal("clean error should pass through")
	}

	// Unrecognized / missing id webhook responses.
	botBadWH, _ := newTestClients(t, func(w http.ResponseWriter, _ *http.Request) { writeToolOK(w, "lb", `[]`) })
	if _, err := botBadWH.SendWebhook(context.Background(), SendWebhookRequest{WebhookURL: NewSecret(whURL), Content: "hi"}); !errors.Is(err, ErrUnrecognizedResponse) {
		t.Fatalf("expected ErrUnrecognizedResponse, got %v", err)
	}
	botNoIDWH, _ := newTestClients(t, func(w http.ResponseWriter, _ *http.Request) { writeToolOK(w, "ln", `{}`) })
	if _, err := botNoIDWH.SendWebhook(context.Background(), SendWebhookRequest{WebhookURL: NewSecret(whURL), Content: "hi"}); !errors.Is(err, ErrMessageResultUncertain) {
		t.Fatalf("expected ErrMessageResultUncertain, got %v", err)
	}

	// Validation failures.
	for _, req := range []SendWebhookRequest{
		{WebhookID: "123456789012345678", WebhookURL: NewSecret(whURL), Content: "hi"},
		{WebhookID: "bad", WebhookToken: NewSecret("t"), Content: "hi"},
		{WebhookID: "123456789012345678", Content: "hi"},
		{WebhookURL: NewSecret(whURL)},
		{WebhookURL: NewSecret(whURL), Content: "hi", Mentions: MentionPolicy{RepliedUser: true}},
		{WebhookURL: NewSecret(whURL), Content: strings.Repeat("a", 2001)},
		{WebhookURL: NewSecret(whURL), Content: "@everyone"},
		{WebhookURL: NewSecret(whURL), Content: "hi", Username: strings.Repeat("a", MaxWebhookUsernameLength+1)},
		{WebhookURL: NewSecret(whURL), Content: "hi", AvatarURL: "http://insecure.example/a.png"},
		{WebhookURL: NewSecret(whURL), Content: "hi", ThreadID: "111111111111111111", ThreadName: "t"},
		{WebhookURL: NewSecret(whURL), Content: "hi", ThreadID: "bad"},
		{WebhookURL: NewSecret(whURL), Content: "hi", ThreadName: strings.Repeat("a", MaxThreadNameLength+1)},
		{WebhookURL: NewSecret(whURL), Content: "hi", AppliedTags: []string{"111111111111111111"}},
		{WebhookURL: NewSecret(whURL), Content: "hi", ThreadName: "t", AppliedTags: []string{"bad"}},
	} {
		if _, err := bot.SendWebhook(context.Background(), req); err == nil {
			t.Fatalf("expected SendWebhook validation error for %+v", req)
		}
	}
}

// TestModerationAndDestructiveGuards verifies Confirm guards and 14-day bulk delete checks.
func TestModerationAndDestructiveGuards(t *testing.T) {
	t.Parallel()

	fixedNow := time.Date(2027, 1, 15, 12, 0, 0, 0, time.UTC)
	recentMsg1 := makeSnowflake(fixedNow.Add(-2*time.Hour), 1)
	recentMsg2 := makeSnowflake(fixedNow.Add(-1*time.Hour), 2)
	oldMsg := makeSnowflake(fixedNow.Add(-15*24*time.Hour), 3)

	var lastArgs map[string]any
	bot, _ := newTestClients(t, func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Arguments map[string]any `json:"arguments"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		lastArgs = body.Arguments
		if strings.HasSuffix(r.URL.Path, SlugBulkBanUsersFromGuild) {
			writeToolOK(w, "log_mod", `{"banned_users":["222222222222222222"],"failed_users":[]}`)
			return
		}
		writeToolOK(w, "log_mod", `{"ok":true}`)
	})
	bot.now = func() time.Time { return fixedNow }

	gid := "111111111111111111"
	uid := "222222222222222222"
	cid := "333333333333333333"
	delSecs := int64(3600)
	badSecs := int64(MaxDeleteMessageSeconds + 1)

	// BanMember
	if _, err := bot.BanMember(context.Background(), BanMemberRequest{GuildID: gid, UserID: uid}); !errors.Is(err, ErrConfirmationRequired) {
		t.Fatalf("expected ErrConfirmationRequired, got %v", err)
	}
	if _, err := bot.BanMember(context.Background(), BanMemberRequest{GuildID: "bad", UserID: uid, Confirm: true}); err == nil {
		t.Fatal("expected invalid guild_id")
	}
	if _, err := bot.BanMember(context.Background(), BanMemberRequest{GuildID: gid, UserID: "bad", Confirm: true}); err == nil {
		t.Fatal("expected invalid user_id")
	}
	if _, err := bot.BanMember(context.Background(), BanMemberRequest{GuildID: gid, UserID: uid, DeleteMessageSeconds: &badSecs, Confirm: true}); err == nil {
		t.Fatal("expected invalid DeleteMessageSeconds")
	}
	act, err := bot.BanMember(context.Background(), BanMemberRequest{GuildID: gid, UserID: uid, DeleteMessageSeconds: &delSecs, Confirm: true})
	if err != nil || act.LogID != "log_mod" {
		t.Fatalf("BanMember: %+v, %v", act, err)
	}
	if !strings.Contains(act.String(), "log_mod") || !strings.Contains(act.GoString(), redactedPlaceholder) {
		t.Fatalf("unexpected ActionResult formatting: %s / %s", act.String(), act.GoString())
	}

	// BulkBanMembers: deduplication, full success, partial failure (ErrBulkBanPartial), upstream error, unrecognized response.
	if _, bErr := bot.BulkBanMembers(context.Background(), BulkBanMembersRequest{GuildID: gid, UserIDs: []string{uid}}); !errors.Is(bErr, ErrConfirmationRequired) {
		t.Fatalf("expected ErrConfirmationRequired, got %v", bErr)
	}
	if _, bErr := bot.BulkBanMembers(context.Background(), BulkBanMembersRequest{GuildID: "bad", UserIDs: []string{uid}, Confirm: true}); bErr == nil {
		t.Fatal("expected invalid guild_id")
	}
	if _, bErr := bot.BulkBanMembers(context.Background(), BulkBanMembersRequest{GuildID: gid, UserIDs: nil, Confirm: true}); bErr == nil {
		t.Fatal("expected empty user_ids error")
	}
	if _, bErr := bot.BulkBanMembers(context.Background(), BulkBanMembersRequest{GuildID: gid, UserIDs: []string{"bad"}, Confirm: true}); bErr == nil {
		t.Fatal("expected invalid user_id")
	}
	if _, bErr := bot.BulkBanMembers(context.Background(), BulkBanMembersRequest{GuildID: gid, UserIDs: []string{uid}, DeleteMessageSeconds: &badSecs, Confirm: true}); bErr == nil {
		t.Fatal("expected invalid DeleteMessageSeconds")
	}
	bbRes, bErr := bot.BulkBanMembers(context.Background(), BulkBanMembersRequest{
		GuildID:              gid,
		UserIDs:              []string{uid, uid}, // duplicate removed before sending
		DeleteMessageSeconds: &delSecs,
		Confirm:              true,
	})
	if bErr != nil || len(bbRes.BannedUsers) != 1 || len(bbRes.FailedUsers) != 0 {
		t.Fatalf("BulkBanMembers: %+v, %v", bbRes, bErr)
	}
	if sentUsers, _ := lastArgs["user_ids"].([]any); len(sentUsers) != 1 {
		t.Fatalf("expected deduplicated user_ids len 1, got %v", sentUsers)
	}
	if !strings.Contains(bbRes.String(), "Banned:1") || !strings.Contains(bbRes.GoString(), redactedPlaceholder) {
		t.Fatalf("unexpected BulkBanResult formatting: %s / %s", bbRes.String(), bbRes.GoString())
	}

	// Partial bulk ban returns BOTH BannedUsers and FailedUsers alongside ErrBulkBanPartial.
	botPartialBan, _ := newTestClients(t, func(w http.ResponseWriter, _ *http.Request) {
		writeToolOK(w, "log_pb", `{"data":{"banned_users":["222222222222222222"],"failed_users":["444444444444444444"]}}`)
	})
	pbRes, pbErr := botPartialBan.BulkBanMembers(context.Background(), BulkBanMembersRequest{
		GuildID: gid,
		UserIDs: []string{uid, "444444444444444444"},
		Confirm: true,
	})
	if !errors.Is(pbErr, ErrBulkBanPartial) || len(pbRes.BannedUsers) != 1 || len(pbRes.FailedUsers) != 1 || pbRes.LogID != "log_pb" {
		t.Fatalf("expected ErrBulkBanPartial with both lists, got (%+v, %v)", pbRes, pbErr)
	}
	botBanErr, _ := newTestClients(t, func(w http.ResponseWriter, _ *http.Request) { writeToolErr(w, "le", "forbidden", `{"status":403}`) })
	if _, eErr := botBanErr.BulkBanMembers(context.Background(), BulkBanMembersRequest{GuildID: gid, UserIDs: []string{uid}, Confirm: true}); !errors.Is(eErr, ErrProviderAPI) {
		t.Fatalf("expected ErrProviderAPI, got %v", eErr)
	}
	botBanBad, _ := newTestClients(t, func(w http.ResponseWriter, _ *http.Request) { writeToolOK(w, "lb", `{"ok":true}`) })
	if _, uErr := botBanBad.BulkBanMembers(context.Background(), BulkBanMembersRequest{GuildID: gid, UserIDs: []string{uid}, Confirm: true}); !errors.Is(uErr, ErrUnrecognizedResponse) {
		t.Fatalf("expected ErrUnrecognizedResponse, got %v", uErr)
	}

	// KickMember
	if _, err := bot.KickMember(context.Background(), KickMemberRequest{GuildID: gid, UserID: uid}); !errors.Is(err, ErrConfirmationRequired) {
		t.Fatalf("expected ErrConfirmationRequired, got %v", err)
	}
	if _, err := bot.KickMember(context.Background(), KickMemberRequest{GuildID: "bad", UserID: uid, Confirm: true}); err == nil {
		t.Fatal("expected invalid guild_id")
	}
	if _, err := bot.KickMember(context.Background(), KickMemberRequest{GuildID: gid, UserID: "bad", Confirm: true}); err == nil {
		t.Fatal("expected invalid user_id")
	}
	if _, err := bot.KickMember(context.Background(), KickMemberRequest{GuildID: gid, UserID: uid, Confirm: true}); err != nil {
		t.Fatalf("KickMember: %v", err)
	}

	// PurgeMessages (2..100 unique messages < 14 days old)
	if _, pErr := bot.PurgeMessages(context.Background(), BulkDeleteMessagesRequest{ChannelID: cid, MessageIDs: []string{recentMsg1, recentMsg2}}); !errors.Is(pErr, ErrConfirmationRequired) {
		t.Fatalf("expected ErrConfirmationRequired, got %v", pErr)
	}
	if _, pErr := bot.PurgeMessages(context.Background(), BulkDeleteMessagesRequest{ChannelID: "bad", MessageIDs: []string{recentMsg1, recentMsg2}, Confirm: true}); pErr == nil {
		t.Fatal("expected invalid channel_id")
	}
	if _, pErr := bot.PurgeMessages(context.Background(), BulkDeleteMessagesRequest{ChannelID: cid, MessageIDs: []string{recentMsg1}, Confirm: true}); pErr == nil {
		t.Fatal("expected <2 messages error")
	}
	if _, pErr := bot.PurgeMessages(context.Background(), BulkDeleteMessagesRequest{ChannelID: cid, MessageIDs: []string{recentMsg1, recentMsg1}, Confirm: true}); pErr == nil {
		t.Fatal("expected <2 unique messages error when duplicates are passed")
	}
	if _, pErr := bot.PurgeMessages(context.Background(), BulkDeleteMessagesRequest{ChannelID: cid, MessageIDs: []string{recentMsg1, "bad"}, Confirm: true}); pErr == nil {
		t.Fatal("expected invalid message_id")
	}
	if _, pErr := bot.PurgeMessages(context.Background(), BulkDeleteMessagesRequest{ChannelID: cid, MessageIDs: []string{recentMsg1, oldMsg}, Confirm: true}); pErr == nil {
		t.Fatal("expected >14 days message error")
	}
	if _, pErr := bot.PurgeMessages(context.Background(), BulkDeleteMessagesRequest{ChannelID: cid, MessageIDs: []string{recentMsg1, recentMsg2, recentMsg1}, Confirm: true}); pErr != nil {
		t.Fatalf("PurgeMessages: %v", pErr)
	}
	if sentMsgs, _ := lastArgs["messages"].([]any); len(sentMsgs) != 2 {
		t.Fatalf("expected 2 deduplicated message IDs, got %v", sentMsgs)
	}

	// RemoveChannel
	if _, err := bot.RemoveChannel(context.Background(), DeleteChannelRequest{ChannelID: cid}); !errors.Is(err, ErrConfirmationRequired) {
		t.Fatalf("expected ErrConfirmationRequired, got %v", err)
	}
	if _, err := bot.RemoveChannel(context.Background(), DeleteChannelRequest{ChannelID: "bad", Confirm: true}); err == nil {
		t.Fatal("expected invalid channel_id")
	}
	if _, err := bot.RemoveChannel(context.Background(), DeleteChannelRequest{ChannelID: cid, Confirm: true}); err != nil {
		t.Fatalf("RemoveChannel: %v", err)
	}

	// RemoveGuild (requires Confirm + ConfirmGuildID == GuildID)
	if _, err := bot.RemoveGuild(context.Background(), DeleteGuildRequest{GuildID: gid, ConfirmGuildID: gid}); !errors.Is(err, ErrConfirmationRequired) {
		t.Fatalf("expected ErrConfirmationRequired, got %v", err)
	}
	if _, err := bot.RemoveGuild(context.Background(), DeleteGuildRequest{GuildID: "bad", ConfirmGuildID: gid, Confirm: true}); err == nil {
		t.Fatal("expected invalid guild_id")
	}
	if _, err := bot.RemoveGuild(context.Background(), DeleteGuildRequest{GuildID: gid, ConfirmGuildID: uid, Confirm: true}); !errors.Is(err, ErrConfirmationRequired) {
		t.Fatalf("expected ErrConfirmationRequired for ConfirmGuildID mismatch, got %v", err)
	}
	if _, err := bot.RemoveGuild(context.Background(), DeleteGuildRequest{GuildID: gid, ConfirmGuildID: gid, Confirm: true}); err != nil {
		t.Fatalf("RemoveGuild: %v", err)
	}
}

// TestPayloadParsersEdgeCases covers malformed and empty response payloads.
func TestPayloadParsersEdgeCases(t *testing.T) {
	t.Parallel()

	// Empty and invalid JSON payloads.
	if _, _, err := parseMessagePayload(nil); err == nil {
		t.Fatal("expected error for empty message payload")
	}
	if _, _, err := parseMessagePayload(json.RawMessage(`{"id":123}`)); err == nil {
		t.Fatal("expected unmarshal error for non-string id")
	}
	if _, _, err := parseChannelPayload(nil); err == nil {
		t.Fatal("expected error for empty channel payload")
	}
	if _, _, err := parseChannelPayload(json.RawMessage(`{"id":123}`)); err == nil {
		t.Fatal("expected unmarshal error for non-string channel id")
	}
	if _, _, err := parseGuildPayload(nil); err == nil {
		t.Fatal("expected error for empty guild payload")
	}
	if _, _, err := parseGuildPayload(json.RawMessage(`{"id":123}`)); err == nil {
		t.Fatal("expected unmarshal error for non-string guild id")
	}
	if _, _, err := parseGuildPayload(json.RawMessage(`[]`)); err == nil {
		t.Fatal("expected error for array guild payload")
	}

	// List parser edge cases.
	for _, raw := range []json.RawMessage{
		nil,
		json.RawMessage(`123`),
		json.RawMessage(`[bad`),
		json.RawMessage(`{bad`),
		json.RawMessage(`{"messages":"not-an-array"}`),
		json.RawMessage(`{"messages":[bad]}`),
		json.RawMessage(`[{"id":123}]`),
		json.RawMessage(`[{}]`),
	} {
		if _, err := parseMessageListPayload(raw); err == nil {
			t.Fatalf("parseMessageListPayload(%s): expected error", string(raw))
		}
	}
	for _, raw := range []json.RawMessage{
		json.RawMessage(`[{"id":123}]`),
		json.RawMessage(`[{}]`),
	} {
		if _, err := parseChannelListPayload(raw); err == nil {
			t.Fatalf("parseChannelListPayload(%s): expected error", string(raw))
		}
		if _, err := parseGuildListPayload(raw); err == nil {
			t.Fatalf("parseGuildListPayload(%s): expected error", string(raw))
		}
	}

	// parseBulkBanPayload edge cases.
	for _, raw := range []json.RawMessage{
		nil,
		json.RawMessage(`[]`),
		json.RawMessage(`{"data":"bad"}`),
		json.RawMessage(`{"banned_users":"not-array"}`),
	} {
		if _, _, err := parseBulkBanPayload(raw); err == nil {
			t.Fatalf("parseBulkBanPayload(%s): expected error", string(raw))
		}
	}
}
