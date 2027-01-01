package slack

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/connectors/composio/composiotest"
)

// boolPtr returns a pointer to v.
func boolPtr(v bool) *bool { return &v }

// decodeExecuteArgs reads the arguments object from a fake Composio execute request.
func decodeExecuteArgs(t *testing.T, r *http.Request) map[string]any {
	t.Helper()
	body, err := io.ReadAll(r.Body)
	if err != nil {
		t.Fatalf("read request body: %v", err)
	}
	var env struct {
		Arguments map[string]any `json:"arguments"`
	}
	if err := json.Unmarshal(body, &env); err != nil {
		t.Fatalf("unmarshal execute envelope: %v", err)
	}
	return env.Arguments
}

// writeToolOK writes a successful fake Composio tool execution response.
func writeToolOK(w http.ResponseWriter, logID string, dataJSON string) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = fmt.Fprintf(w, `{"successful":true,"log_id":%q,"data":%s}`, logID, dataJSON)
}

// writeToolErr writes a failed fake Composio tool execution response.
func writeToolErr(w http.ResponseWriter, logID, errMsg, dataJSON string) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = fmt.Fprintf(w, `{"successful":false,"error":%q,"log_id":%q,"data":%s}`, errMsg, logID, dataJSON)
}

// TestBroadcastMentionGuard verifies broadcast and user-group mention detection.
func TestBroadcastMentionGuard(t *testing.T) {
	blocked := []string{
		"Aviso <!channel> importante",
		"Oi <!HERE>",
		"Todos <!everyone|everyone> vejam",
		"Time <!subteam^S123456> revisar",
		"Time <!SUBTEAM^S999|@engenharia> revisar",
	}
	for _, txt := range blocked {
		if !containsBroadcastMention(txt) {
			t.Errorf("expected broadcast mention detected in %q", txt)
		}
	}

	allowed := []string{
		"Olá <@U123456> no canal <#C123456>",
		"Texto literal @channel @here @everyone não notifica via markdown_text",
		"Normal markdown **bold**",
	}
	for _, txt := range allowed {
		if containsBroadcastMention(txt) {
			t.Errorf("did not expect broadcast mention in %q", txt)
		}
	}
}

// TestCompareSlackTS verifies chronological comparison of Slack timestamps without float64.
func TestCompareSlackTS(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"1700000000.000001", "1700000000.000002", -1},
		{"1700000000.000002", "1700000000.000001", 1},
		{"1700000000.1", "1700000000.100000", 0},
		{"999999999.000001", "1000000000.000001", -1},
		{"1000000000.000001", "999999999.000001", 1},
		{"invalid", "1700000000.000001", strings.Compare("invalid", "1700000000.000001")},
		{"", "1700000000.000001", -1},
		{"12a.1", "12b.1", -1},
	}
	for _, tc := range cases {
		if got := compareSlackTS(tc.a, tc.b); got != tc.want {
			t.Errorf("compareSlackTS(%q, %q) = %d, want %d", tc.a, tc.b, got, tc.want)
		}
	}
	if allDigits("") {
		t.Fatal("allDigits(\"\") should be false")
	}
}

// TestWriteMessageAndReplyThread verifies WriteMessage and ReplyThread behavior.
func TestWriteMessageAndReplyThread(t *testing.T) {
	srv := composiotest.NewServer(t)

	var sentArgs map[string]any
	srv.HandleFunc("POST /api/v3.1/tools/execute/"+SlugOpenDM, func(w http.ResponseWriter, r *http.Request) {
		args := decodeExecuteArgs(t, r)
		if args["users"] != "U1,U2" {
			t.Errorf("OpenDM users = %v, want U1,U2", args["users"])
		}
		writeToolOK(w, "log_dm", `{"ok":true,"channel":{"id":"D999"}}`)
	})
	srv.HandleFunc("POST /api/v3.1/tools/execute/"+SlugSendMessage, func(w http.ResponseWriter, r *http.Request) {
		sentArgs = decodeExecuteArgs(t, r)
		writeToolOK(w, "log_send", `{"ok":true,"channel":"C123","ts":"1700000000.000100","message":{"ts":"1700000000.000100","thread_ts":"1700000000.000001"}}`)
	})

	c := newTestClient(t, srv)

	// Validation errors before calling API.
	if _, err := c.WriteMessage(context.Background(), WriteMessageRequest{Channel: "C1", Markdown: "   "}); err == nil {
		t.Fatal("expected error for blank markdown")
	}
	if _, err := c.WriteMessage(context.Background(), WriteMessageRequest{Channel: "C1", Markdown: "oi <!subteam^S1>"}); !errors.Is(err, ErrBroadcastMentionNotAllowed) {
		t.Fatalf("expected ErrBroadcastMentionNotAllowed, got %v", err)
	}
	if _, err := c.WriteMessage(context.Background(), WriteMessageRequest{Markdown: "oi"}); err == nil {
		t.Fatal("expected error when neither channel nor user_ids is set")
	}
	if _, err := c.WriteMessage(context.Background(), WriteMessageRequest{Channel: "C1", UserIDs: []string{"U1"}, Markdown: "oi"}); err == nil {
		t.Fatal("expected error when both channel and user_ids are set")
	}
	if _, err := c.WriteMessage(context.Background(), WriteMessageRequest{UserIDs: []string{"U1", " "}, Markdown: "oi"}); err == nil {
		t.Fatal("expected error for empty user_id in slice")
	}
	if _, err := c.WriteMessage(context.Background(), WriteMessageRequest{UserIDs: []string{"U1", "U2", "U3", "U4", "U5", "U6", "U7", "U8", "U9"}, Markdown: "oi"}); err == nil {
		t.Fatal("expected error for >8 user_ids")
	}

	// Success on channel: preserves leading/trailing whitespace and sends explicit unfurl_media=false.
	rawMarkdown := "  **deploy** concluído com @channel literal  \n"
	res, err := c.WriteMessage(context.Background(), WriteMessageRequest{
		Channel:     " C123 ",
		Markdown:    rawMarkdown,
		UnfurlLinks: boolPtr(true),
		UnfurlMedia: boolPtr(false),
	})
	if err != nil {
		t.Fatalf("WriteMessage channel: %v", err)
	}
	if sentArgs["markdown_text"] != rawMarkdown {
		t.Fatalf("markdown_text trimmed unexpectedly: %q", sentArgs["markdown_text"])
	}
	if sentArgs["unfurl_media"] != false || sentArgs["unfurl_links"] != true {
		t.Fatalf("unexpected unfurl flags: %v", sentArgs)
	}
	if res.Channel != "C123" || res.TS != "1700000000.000100" || res.LogID != "log_send" {
		t.Fatalf("unexpected WriteMessage result: %+v", res)
	}
	if s := fmt.Sprintf("%v %#v", res, res); strings.Contains(s, "deploy") {
		t.Fatalf("String/GoString leaked message content: %s", s)
	}

	// Success via UserIDs (opens DM first) + AllowBroadcastMentions=true.
	resDM, err := c.WriteMessage(context.Background(), WriteMessageRequest{
		UserIDs:                []string{" U1 ", " U2 "},
		Markdown:               "Atenção <!here>",
		AllowBroadcastMentions: true,
	})
	if err != nil {
		t.Fatalf("WriteMessage UserIDs: %v", err)
	}
	if len(resDM.LogIDs) != 2 || len(resDM.Raws) != 2 {
		t.Fatalf("expected 2 LogIDs and 2 Raws, got %v / %d", resDM.LogIDs, len(resDM.Raws))
	}

	// ReplyThread validations and success.
	if _, rErr := c.ReplyThread(context.Background(), ReplyThreadRequest{Channel: "C1", ThreadTS: "1700.1", Markdown: "  "}); rErr == nil {
		t.Fatal("expected error for blank reply markdown")
	}
	if _, rErr := c.ReplyThread(context.Background(), ReplyThreadRequest{Channel: "C1", ThreadTS: "1700.1", Markdown: "<!channel>"}); !errors.Is(rErr, ErrBroadcastMentionNotAllowed) {
		t.Fatalf("expected ErrBroadcastMentionNotAllowed, got %v", rErr)
	}
	if _, rErr := c.ReplyThread(context.Background(), ReplyThreadRequest{Channel: "C1", ThreadTS: "bad", Markdown: "ok"}); rErr == nil {
		t.Fatal("expected error for invalid thread_ts")
	}
	if _, rErr := c.ReplyThread(context.Background(), ReplyThreadRequest{Channel: "C1", ThreadTS: "12a.45", Markdown: "ok"}); rErr == nil {
		t.Fatal("expected error for non-digit thread_ts")
	}
	if _, rErr := c.ReplyThread(context.Background(), ReplyThreadRequest{ThreadTS: "1700000000.000001", Markdown: "ok"}); rErr == nil {
		t.Fatal("expected error for missing destination")
	}

	rep, err := c.ReplyThread(context.Background(), ReplyThreadRequest{
		UserIDs:            []string{"U1", "U2"},
		ThreadTS:           "1700000000.000001",
		Markdown:           "resposta",
		BroadcastToChannel: true,
	})
	if err != nil {
		t.Fatalf("ReplyThread: %v", err)
	}
	if rep.ThreadTS != "1700000000.000001" || sentArgs["reply_broadcast"] != true {
		t.Fatalf("unexpected ReplyThread result/args: %+v / %v", rep, sentArgs)
	}

	// ReplyThread on direct channel.
	if _, err := c.ReplyThread(context.Background(), ReplyThreadRequest{
		Channel:  "C123",
		ThreadTS: "1700000000.000001",
		Markdown: "resposta direta",
	}); err != nil {
		t.Fatalf("ReplyThread channel: %v", err)
	}
}

// TestPostAndReplyOpenDMPartialAndUncertain verifies DM channel preservation on failures.
func TestPostAndReplyOpenDMPartialAndUncertain(t *testing.T) {
	srv := composiotest.NewServer(t)

	dmResp := `{"ok":true,"channel":"D_OPENED"}`
	sendFail := true
	sendResp := `{"ok":true}`
	srv.HandleFunc("POST /api/v3.1/tools/execute/"+SlugOpenDM, func(w http.ResponseWriter, r *http.Request) {
		if dmResp == "ERR" {
			writeToolErr(w, "log_dm_err", "users_not_found", `{"ok":false,"error":"users_not_found"}`)
			return
		}
		writeToolOK(w, "log_dm_ok", dmResp)
	})
	srv.HandleFunc("POST /api/v3.1/tools/execute/"+SlugSendMessage, func(w http.ResponseWriter, r *http.Request) {
		if sendFail {
			writeToolErr(w, "log_send_err", "not_in_channel", `{"ok":false,"error":"not_in_channel"}`)
			return
		}
		writeToolOK(w, "log_send_ok", sendResp)
	})

	c := newTestClient(t, srv)

	// Adjustment 2: OpenDM succeeds, SendMessage fails -> result preserves opened Channel, LogIDs, Raws.
	res, err := c.WriteMessage(context.Background(), WriteMessageRequest{
		UserIDs:  []string{"U1"},
		Markdown: "oi",
	})
	if !errors.Is(err, ErrProviderAPI) {
		t.Fatalf("expected ErrProviderAPI, got %v", err)
	}
	if res.Channel != "D_OPENED" || len(res.LogIDs) != 2 || len(res.Raws) != 2 {
		t.Fatalf("expected opened channel D_OPENED preserved on failure, got %+v", res)
	}

	// Same for ReplyThread.
	rep, err := c.ReplyThread(context.Background(), ReplyThreadRequest{
		UserIDs:  []string{"U1"},
		ThreadTS: "1700000000.000001",
		Markdown: "oi",
	})
	if !errors.Is(err, ErrProviderAPI) || rep.Channel != "D_OPENED" {
		t.Fatalf("expected opened channel preserved on ReplyThread failure, got err=%v rep=%+v", err, rep)
	}

	// SendMessage returns without ts -> ErrMessageResultUncertain, Channel preserved.
	sendFail = false
	resUnc, err := c.WriteMessage(context.Background(), WriteMessageRequest{
		UserIDs:  []string{"U1"},
		Markdown: "oi",
	})
	if !errors.Is(err, ErrMessageResultUncertain) || resUnc.Channel != "D_OPENED" {
		t.Fatalf("expected ErrMessageResultUncertain with D_OPENED, got err=%v res=%+v", err, resUnc)
	}

	// SendMessage returns non-object -> ErrMessageResultUncertain.
	sendResp = `"not-an-object"`
	if _, nonObjErr := c.WriteMessage(context.Background(), WriteMessageRequest{Channel: "C1", Markdown: "oi"}); !errors.Is(nonObjErr, ErrMessageResultUncertain) {
		t.Fatalf("expected ErrMessageResultUncertain for non-object, got %v", nonObjErr)
	}

	// SendMessage returns ts only inside message + root thread_ts fallback.
	sendResp = `{"ok":true,"thread_ts":"1700.1","message":{"ts":"1700.2"}}`
	resNested, err := c.WriteMessage(context.Background(), WriteMessageRequest{Channel: "C1", Markdown: "oi"})
	if err != nil || resNested.TS != "1700.2" || resNested.ThreadTS != "1700.1" {
		t.Fatalf("unexpected nested response: err=%v res=%+v", err, resNested)
	}

	// OpenDM returns non-object / missing channel / API error.
	dmResp = `[]`
	if _, err := c.WriteMessage(context.Background(), WriteMessageRequest{UserIDs: []string{"U1"}, Markdown: "oi"}); !errors.Is(err, ErrUnrecognizedResponse) {
		t.Fatalf("expected ErrUnrecognizedResponse for open_dm array, got %v", err)
	}
	dmResp = `{"ok":true}`
	if _, err := c.ReplyThread(context.Background(), ReplyThreadRequest{UserIDs: []string{"U1"}, ThreadTS: "1700.1", Markdown: "oi"}); !errors.Is(err, ErrUnrecognizedResponse) {
		t.Fatalf("expected ErrUnrecognizedResponse for open_dm missing channel, got %v", err)
	}
	dmResp = "ERR"
	if _, err := c.WriteMessage(context.Background(), WriteMessageRequest{UserIDs: []string{"U1"}, Markdown: "oi"}); !errors.Is(err, ErrProviderAPI) {
		t.Fatalf("expected ErrProviderAPI for open_dm failure, got %v", err)
	}
}

// TestSchedulePost verifies SchedulePost validation, 120-day limit, and DM partial results.
func TestSchedulePost(t *testing.T) {
	srv := composiotest.NewServer(t)

	dmOK := true
	schedMode := "ok"
	var schedArgs map[string]any
	srv.HandleFunc("POST /api/v3.1/tools/execute/"+SlugOpenDM, func(w http.ResponseWriter, r *http.Request) {
		if !dmOK {
			writeToolErr(w, "log_dm_e", "users_not_found", `{"ok":false,"error":"users_not_found"}`)
			return
		}
		writeToolOK(w, "log_dm", `{"ok":true,"channel":{"id":"D_SCHED"}}`)
	})
	srv.HandleFunc("POST /api/v3.1/tools/execute/"+SlugScheduleMessage, func(w http.ResponseWriter, r *http.Request) {
		schedArgs = decodeExecuteArgs(t, r)
		switch schedMode {
		case "ok":
			writeToolOK(w, "log_sched", `{"ok":true,"channel":"C123","scheduled_message_id":"Q123","post_at":1798790400}`)
		case "err":
			writeToolErr(w, "log_sched_err", "time_in_past", `{"ok":false,"error":"time_in_past"}`)
		case "nonobj":
			writeToolOK(w, "log_sched_nonobj", `[]`)
		case "noid":
			writeToolOK(w, "log_sched_noid", `{"ok":true,"channel":"C123"}`)
		}
	})

	fixedNow := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	c := newTestClient(t, srv)
	c.now = func() time.Time { return fixedNow }

	// Validations.
	if _, err := c.SchedulePost(context.Background(), SchedulePostRequest{Channel: "C1", PostAt: fixedNow.Add(time.Hour), Markdown: "  "}); err == nil {
		t.Fatal("expected error for empty markdown")
	}
	if _, err := c.SchedulePost(context.Background(), SchedulePostRequest{Channel: "C1", PostAt: fixedNow.Add(time.Hour), Markdown: "<!everyone>"}); !errors.Is(err, ErrBroadcastMentionNotAllowed) {
		t.Fatalf("expected ErrBroadcastMentionNotAllowed, got %v", err)
	}
	if _, err := c.SchedulePost(context.Background(), SchedulePostRequest{Channel: "C1", Markdown: "oi"}); err == nil {
		t.Fatal("expected error for zero PostAt")
	}
	if _, err := c.SchedulePost(context.Background(), SchedulePostRequest{Channel: "C1", PostAt: fixedNow, Markdown: "oi"}); err == nil {
		t.Fatal("expected error for non-future PostAt")
	}
	if _, err := c.SchedulePost(context.Background(), SchedulePostRequest{Channel: "C1", PostAt: fixedNow.Add(maxScheduleHorizon + time.Second), Markdown: "oi"}); err == nil {
		t.Fatal("expected error for PostAt > 120 days")
	}
	if _, err := c.SchedulePost(context.Background(), SchedulePostRequest{Channel: "C1", PostAt: fixedNow.Add(time.Hour), ThreadTS: "bad", Markdown: "oi"}); err == nil {
		t.Fatal("expected error for invalid thread_ts")
	}
	if _, err := c.SchedulePost(context.Background(), SchedulePostRequest{Channel: "C1", PostAt: fixedNow.Add(time.Hour), BroadcastToChannel: true, Markdown: "oi"}); err == nil {
		t.Fatal("expected error for BroadcastToChannel without ThreadTS")
	}
	if _, err := c.SchedulePost(context.Background(), SchedulePostRequest{PostAt: fixedNow.Add(time.Hour), Markdown: "oi"}); err == nil {
		t.Fatal("expected error for missing destination")
	}

	// Success on channel with thread_ts and broadcast.
	target := fixedNow.Add(2 * time.Hour)
	res, err := c.SchedulePost(context.Background(), SchedulePostRequest{
		Channel:            "C123",
		PostAt:             target,
		Markdown:           "  lembrete semanal  ",
		ThreadTS:           "1700000000.000001",
		BroadcastToChannel: true,
		UnfurlLinks:        boolPtr(false),
		UnfurlMedia:        boolPtr(false),
	})
	if err != nil {
		t.Fatalf("SchedulePost channel: %v", err)
	}
	if res.ScheduledMessageID != "Q123" || schedArgs["markdown_text"] != "  lembrete semanal  " || schedArgs["reply_broadcast"] != true {
		t.Fatalf("unexpected SchedulePost result/args: %+v / %v", res, schedArgs)
	}
	if s := fmt.Sprintf("%v %#v", res, res); strings.Contains(s, "lembrete") {
		t.Fatalf("String/GoString leaked content: %s", s)
	}

	// Adjustment 2: OpenDM succeeds, ScheduleMessage fails -> Channel D_SCHED preserved.
	schedMode = "err"
	resFail, err := c.SchedulePost(context.Background(), SchedulePostRequest{
		UserIDs:  []string{"U1"},
		PostAt:   target,
		Markdown: "oi",
	})
	if !errors.Is(err, ErrProviderAPI) || resFail.Channel != "D_SCHED" || len(resFail.LogIDs) != 2 {
		t.Fatalf("expected D_SCHED preserved on failure, got err=%v res=%+v", err, resFail)
	}

	// Uncertain responses.
	schedMode = "nonobj"
	if _, err := c.SchedulePost(context.Background(), SchedulePostRequest{Channel: "C1", PostAt: target, Markdown: "oi"}); !errors.Is(err, ErrMessageResultUncertain) {
		t.Fatalf("expected ErrMessageResultUncertain for non-object, got %v", err)
	}
	schedMode = "noid"
	if _, err := c.SchedulePost(context.Background(), SchedulePostRequest{Channel: "C1", PostAt: target, Markdown: "oi"}); !errors.Is(err, ErrMessageResultUncertain) {
		t.Fatalf("expected ErrMessageResultUncertain for missing id, got %v", err)
	}

	// OpenDM error.
	dmOK = false
	if _, err := c.SchedulePost(context.Background(), SchedulePostRequest{UserIDs: []string{"U1"}, PostAt: target, Markdown: "oi"}); !errors.Is(err, ErrProviderAPI) {
		t.Fatalf("expected ErrProviderAPI on OpenDM error, got %v", err)
	}
}

// TestReadThread verifies ReadThread pagination, sorting, truncation, and error handling.
func TestReadThread(t *testing.T) {
	srv := composiotest.NewServer(t)

	mode := "two_pages"
	srv.HandleFunc("POST /api/v3.1/tools/execute/"+SlugFetchThreadReplies, func(w http.ResponseWriter, r *http.Request) {
		args := decodeExecuteArgs(t, r)
		cursor, _ := args["cursor"].(string)
		switch mode {
		case "two_pages":
			if cursor == "" {
				writeToolOK(w, "log_p1", `{"ok":true,"has_more":true,"messages":[{"ts":"1700000000.000200","user":"U2","text":"segunda"},{"ts":"1700000000.000001","user":"U1","text":"raiz","reply_count":2}],"response_metadata":{"next_cursor":"cur_2"}}`)
			} else {
				// Repeats root message (deduplicated) + adds 3rd message.
				writeToolOK(w, "log_p2", `{"ok":true,"has_more":false,"messages":[{"ts":"1700000000.000001","user":"U1","text":"raiz","reply_count":2},{"ts":"1700000000.000100","user":"U3","text":"primeira resposta"}]}`)
			}
		case "repeat_cursor":
			writeToolOK(w, "log_rep", `{"ok":true,"messages":[{"ts":"1700000000.000001","text":"raiz"}],"response_metadata":{"next_cursor":"same"}}`)
		case "has_more_no_cursor":
			writeToolOK(w, "log_hm", `{"ok":true,"has_more":true,"messages":[{"ts":"1700000000.000001","text":"raiz"}]}`)
		case "fail_page2":
			if cursor == "" {
				writeToolOK(w, "log_fp1", `{"ok":true,"messages":[{"ts":"1700000000.000001","text":"raiz"}],"next_cursor":"c2"}`)
			} else {
				writeToolErr(w, "log_fp2", "channel_not_found", `{"ok":false,"error":"channel_not_found"}`)
			}
		case "nonobj":
			writeToolOK(w, "log_no", `[]`)
		case "no_messages":
			writeToolOK(w, "log_nm", `{"ok":true}`)
		case "null_messages":
			writeToolOK(w, "log_null", `{"ok":true,"messages":null}`)
		case "bad_messages":
			writeToolOK(w, "log_bm", `{"ok":true,"messages":"oops"}`)
		case "bad_item":
			writeToolOK(w, "log_bi", `{"ok":true,"messages":[123]}`)
		}
	})

	c := newTestClient(t, srv)

	// Validations.
	if _, err := c.ReadThread(context.Background(), ReadThreadRequest{ThreadTS: "1700.1"}); err == nil {
		t.Fatal("expected error for empty channel")
	}
	if _, err := c.ReadThread(context.Background(), ReadThreadRequest{Channel: "C1", ThreadTS: "bad"}); err == nil {
		t.Fatal("expected error for invalid thread_ts")
	}
	if _, err := c.ReadThread(context.Background(), ReadThreadRequest{Channel: "C1", ThreadTS: "1700.1", PageSize: -1}); err == nil {
		t.Fatal("expected error for negative page_size")
	}
	if _, err := c.ReadThread(context.Background(), ReadThreadRequest{Channel: "C1", ThreadTS: "1700.1", MaxPages: -1}); err == nil {
		t.Fatal("expected error for negative max_pages")
	}
	if _, err := c.ReadThread(context.Background(), ReadThreadRequest{Channel: "C1", ThreadTS: "1700.1", MaxMessages: -1}); err == nil {
		t.Fatal("expected error for negative max_messages")
	}
	if _, err := c.ReadThread(context.Background(), ReadThreadRequest{Channel: "C1", ThreadTS: "1700.1", Inclusive: boolPtr(true)}); err == nil {
		t.Fatal("expected error for inclusive without oldest/latest")
	}

	// Full 2-page read sorted chronologically.
	res, err := c.ReadThread(context.Background(), ReadThreadRequest{
		Channel:            "C1",
		ThreadTS:           "1700000000.000001",
		PageSize:           10,
		Oldest:             "1700000000.000000",
		Inclusive:          boolPtr(true),
		IncludeAllMetadata: true,
	})
	if err != nil {
		t.Fatalf("ReadThread two_pages: %v", err)
	}
	if res.PagesRead != 2 || len(res.Messages) != 3 || res.Parent == nil || res.ExpectedReplyCount == nil || *res.ExpectedReplyCount != 2 {
		t.Fatalf("unexpected thread result: %+v", res)
	}
	if res.Messages[0].TS != "1700000000.000001" || res.Messages[1].TS != "1700000000.000100" || res.Messages[2].TS != "1700000000.000200" {
		t.Fatalf("messages not chronologically sorted: %v", res.Messages)
	}
	if s := fmt.Sprintf("%v %#v %v %#v", res, res, res.Messages[0], res.Messages[0]); strings.Contains(s, "raiz") || strings.Contains(s, "primeira") {
		t.Fatalf("String/GoString leaked message text: %s", s)
	}

	// Mid-page cut by MaxMessages: Truncated=true and NextCursor="" (no misleading cursor).
	resCut, err := c.ReadThread(context.Background(), ReadThreadRequest{
		Channel:     "C1",
		ThreadTS:    "1700000000.000001",
		MaxMessages: 1,
	})
	if err != nil || !resCut.Truncated || resCut.NextCursor != "" || len(resCut.Messages) != 1 {
		t.Fatalf("mid-page cut failed: err=%v res=%+v", err, resCut)
	}

	// Exact page boundary by MaxMessages: Truncated=true and NextCursor="cur_2".
	resExact, err := c.ReadThread(context.Background(), ReadThreadRequest{
		Channel:     "C1",
		ThreadTS:    "1700000000.000001",
		MaxMessages: 2,
	})
	if err != nil || !resExact.Truncated || resExact.NextCursor != "cur_2" {
		t.Fatalf("exact boundary cut failed: err=%v res=%+v", err, resExact)
	}

	// MaxPages=1 stops with Truncated=true and NextCursor="cur_2".
	resMaxP, err := c.ReadThread(context.Background(), ReadThreadRequest{
		Channel:  "C1",
		ThreadTS: "1700000000.000001",
		MaxPages: 1,
	})
	if err != nil || !resMaxP.Truncated || resMaxP.NextCursor != "cur_2" {
		t.Fatalf("MaxPages=1 failed: err=%v res=%+v", err, resMaxP)
	}

	// Repeated cursor returns partial + ErrRepeatedCursor.
	mode = "repeat_cursor"
	resRep, err := c.ReadThread(context.Background(), ReadThreadRequest{Channel: "C1", ThreadTS: "1700000000.000001"})
	if !errors.Is(err, ErrRepeatedCursor) || len(resRep.Messages) != 1 {
		t.Fatalf("expected ErrRepeatedCursor with partial, got err=%v res=%+v", err, resRep)
	}

	// has_more without cursor marks Truncated=true.
	mode = "has_more_no_cursor"
	resHM, err := c.ReadThread(context.Background(), ReadThreadRequest{Channel: "C1", ThreadTS: "1700000000.000001"})
	if err != nil || !resHM.Truncated {
		t.Fatalf("expected Truncated=true for has_more without cursor, got err=%v res=%+v", err, resHM)
	}

	// Page 2 error returns partial + LogIDs + Raws.
	mode = "fail_page2"
	resFP, err := c.ReadThread(context.Background(), ReadThreadRequest{Channel: "C1", ThreadTS: "1700000000.000001"})
	if !errors.Is(err, ErrProviderAPI) || len(resFP.Messages) != 1 || len(resFP.LogIDs) != 2 {
		t.Fatalf("expected partial on page 2 failure, got err=%v res=%+v", err, resFP)
	}

	// Null messages array is recognized empty.
	mode = "null_messages"
	resNull, err := c.ReadThread(context.Background(), ReadThreadRequest{Channel: "C1", ThreadTS: "1700000000.000001"})
	if err != nil || len(resNull.Messages) != 0 {
		t.Fatalf("expected empty result for null messages, got err=%v res=%+v", err, resNull)
	}

	// Unrecognized response shapes.
	for _, badMode := range []string{"nonobj", "no_messages", "bad_messages", "bad_item"} {
		mode = badMode
		if _, err := c.ReadThread(context.Background(), ReadThreadRequest{Channel: "C1", ThreadTS: "1700000000.000001"}); !errors.Is(err, ErrUnrecognizedResponse) {
			t.Errorf("mode %s: expected ErrUnrecognizedResponse, got %v", badMode, err)
		}
	}
}

// TestFindMessages verifies FindMessages pagination, validation, and error handling.
func TestFindMessages(t *testing.T) {
	srv := composiotest.NewServer(t)

	mode := "two_pages"
	var firstQuery string
	srv.HandleFunc("POST /api/v3.1/tools/execute/"+SlugSearchMessages, func(w http.ResponseWriter, r *http.Request) {
		args := decodeExecuteArgs(t, r)
		cursor, _ := args["cursor"].(string)
		if firstQuery == "" {
			firstQuery, _ = args["query"].(string)
		}
		switch mode {
		case "two_pages":
			if cursor == "*" || cursor == "" {
				writeToolOK(w, "log_s1", `{"ok":true,"messages":{"total":"2","matches":[{"channel":{"id":"C1","name":"geral"},"ts":"1700.1","user":"U1","username":"ana","text":"decisão A","permalink":"https://slack.example/p1"}],"response_metadata":{"next_cursor":"c2"}}}`)
			} else {
				writeToolOK(w, "log_s2", `{"ok":true,"messages":{"total":2,"matches":[{"channel":"C2","ts":"1700.2","user":"U2","text":"decisão B","permalink":"https://slack.example/p2"}]}}`)
			}
		case "empty_total_only":
			writeToolOK(w, "log_e", `{"ok":true,"messages":{"total":0}}`)
		case "null_matches":
			writeToolOK(w, "log_nm", `{"ok":true,"messages":{"matches":null}}`)
		case "repeat_cursor":
			writeToolOK(w, "log_rc", `{"ok":true,"messages":{"matches":[]},"next_cursor":"loop"}`)
		case "fail_page2":
			if cursor == "*" {
				writeToolOK(w, "log_f1", `{"ok":true,"messages":{"matches":[{"ts":"1700.1","text":"ok"}]},"next_cursor":"c2"}`)
			} else {
				writeToolErr(w, "log_f2", "ratelimited", `{"ok":false,"error":"ratelimited"}`)
			}
		case "nonobj":
			writeToolOK(w, "log_no", `[]`)
		case "missing_matches":
			writeToolOK(w, "log_mm", `{"ok":true}`)
		case "bad_matches":
			writeToolOK(w, "log_bm", `{"ok":true,"messages":{"matches":"oops"}}`)
		case "bad_item":
			writeToolOK(w, "log_bi", `{"ok":true,"messages":{"matches":[42]}}`)
		}
	})

	c := newTestClient(t, srv)

	// Validations.
	if _, err := c.FindMessages(context.Background(), FindMessagesRequest{Query: "  "}); err == nil {
		t.Fatal("expected error for empty query")
	}
	if _, err := c.FindMessages(context.Background(), FindMessagesRequest{Query: "q", Sort: "bad"}); err == nil {
		t.Fatal("expected error for invalid sort")
	}
	if _, err := c.FindMessages(context.Background(), FindMessagesRequest{Query: "q", SortDir: "bad"}); err == nil {
		t.Fatal("expected error for invalid sort_dir")
	}
	if _, err := c.FindMessages(context.Background(), FindMessagesRequest{Query: "q", Count: -1}); err == nil {
		t.Fatal("expected error for negative count")
	}
	if _, err := c.FindMessages(context.Background(), FindMessagesRequest{Query: "q", Count: 101}); err == nil {
		t.Fatal("expected error for count > 100")
	}
	if _, err := c.FindMessages(context.Background(), FindMessagesRequest{Query: "q", MaxPages: -1}); err == nil {
		t.Fatal("expected error for negative max_pages")
	}

	// 2-page search preserves exact query without TrimSpace.
	res, err := c.FindMessages(context.Background(), FindMessagesRequest{
		Query:     "  \"decisão\" in:#geral  ",
		Sort:      "timestamp",
		SortDir:   "desc",
		Count:     50,
		MaxPages:  2,
		Highlight: boolPtr(true),
		TeamID:    "T1",
	})
	if err != nil {
		t.Fatalf("FindMessages two_pages: %v", err)
	}
	if firstQuery != "  \"decisão\" in:#geral  " {
		t.Fatalf("query trimmed unexpectedly: %q", firstQuery)
	}
	if res.PagesRead != 2 || len(res.Matches) != 2 || res.Total == nil || *res.Total != 2 {
		t.Fatalf("unexpected search result: %+v", res)
	}
	if s := fmt.Sprintf("%v %#v %v %#v", res, res, res.Matches[0], res.Matches[0]); strings.Contains(s, "decisão") || strings.Contains(s, "ana") {
		t.Fatalf("String/GoString leaked match content: %s", s)
	}

	// MaxPages=1 truncates with NextCursor.
	resT, err := c.FindMessages(context.Background(), FindMessagesRequest{Query: "q", MaxPages: 1})
	if err != nil || !resT.Truncated || resT.NextCursor != "c2" {
		t.Fatalf("expected Truncated with c2, got err=%v res=%+v", err, resT)
	}

	// Recognized empty responses.
	mode = "empty_total_only"
	resE, err := c.FindMessages(context.Background(), FindMessagesRequest{Query: "q"})
	if err != nil || resE.Total == nil || *resE.Total != 0 {
		t.Fatalf("expected empty recognized result, got err=%v res=%+v", err, resE)
	}
	mode = "null_matches"
	if _, nullErr := c.FindMessages(context.Background(), FindMessagesRequest{Query: "q"}); nullErr != nil {
		t.Fatalf("expected nil error for null matches, got %v", nullErr)
	}

	// Repeated cursor.
	mode = "repeat_cursor"
	if _, repErr := c.FindMessages(context.Background(), FindMessagesRequest{Query: "q", MaxPages: 5}); !errors.Is(repErr, ErrRepeatedCursor) {
		t.Fatalf("expected ErrRepeatedCursor, got %v", repErr)
	}

	// Fail on page 2 preserves page 1.
	mode = "fail_page2"
	resFP, err := c.FindMessages(context.Background(), FindMessagesRequest{Query: "q", MaxPages: 2})
	if !errors.Is(err, ErrProviderAPI) || len(resFP.Matches) != 1 || len(resFP.LogIDs) != 2 {
		t.Fatalf("expected partial on page 2 failure, got err=%v res=%+v", err, resFP)
	}

	// Unrecognized shapes.
	for _, badMode := range []string{"nonobj", "missing_matches", "bad_matches", "bad_item"} {
		mode = badMode
		if _, err := c.FindMessages(context.Background(), FindMessagesRequest{Query: "q"}); !errors.Is(err, ErrUnrecognizedResponse) {
			t.Errorf("mode %s: expected ErrUnrecognizedResponse, got %v", badMode, err)
		}
	}
}

// TestInternalHelpersEdgeCases covers edge cases in internal JSON and UTF-8 helpers.
func TestInternalHelpersEdgeCases(t *testing.T) {
	if got := parseJSONScalar(json.RawMessage(`"err_code"`)); got != "err_code" {
		t.Fatalf("parseJSONScalar string = %q", got)
	}
	if got := truncateUTF8("short", 20); got != "short" {
		t.Fatalf("truncateUTF8 short = %q", got)
	}
	if got := truncateUTF8("áé", 3); got != "á" {
		t.Fatalf("truncateUTF8 mid-rune = %q", got)
	}
	nested := unwrapNestedObject(json.RawMessage(`{"data":{"channel":"C9"}}`), "data")
	if nested == nil || firstString(nested, "channel") != "C9" {
		t.Fatalf("unwrapNestedObject nested failed: %v", nested)
	}
	if parseObject(json.RawMessage(`{invalid`)) != nil {
		t.Fatal("parseObject should return nil for malformed JSON object")
	}
	if _, ok := parseOptionalInt64(json.RawMessage(`"not-a-number"`)); ok {
		t.Fatal("parseOptionalInt64 should reject non-numeric string")
	}
}
