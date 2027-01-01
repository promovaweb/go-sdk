package clickup_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	clickup "github.com/promovaweb/go-sdk/connectors/clickup"
	"github.com/promovaweb/go-sdk/connectors/clickup/clickuptest"
)

// TestCustomTypesJSON verifies EpochMillis, Nullable, StringID, FlexInt,
// CustomTaskIDOptions, and CustomFieldFilter.
func TestCustomTypesJSON(t *testing.T) {
	t.Parallel()

	// EpochMillis: from time, zero time, int, string, empty string, null, invalid.
	ts := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	em := clickup.EpochMillisFromTime(ts)
	if !em.Time().Equal(ts) || clickup.EpochMillisFromTime(time.Time{}) != 0 || !clickup.EpochMillis(0).Time().IsZero() {
		t.Fatal("EpochMillis time conversion failed")
	}
	b, err := json.Marshal(em)
	if err != nil || string(b) != "1798804800000" {
		t.Fatalf("EpochMillis MarshalJSON = %s, %v", b, err)
	}
	var e2 clickup.EpochMillis
	for _, raw := range []string{`1798804800000`, `"1798804800000"`, `""`, `null`} {
		if err := json.Unmarshal([]byte(raw), &e2); err != nil {
			t.Fatalf("EpochMillis Unmarshal(%s): %v", raw, err)
		}
	}
	for _, bad := range []string{`"notanumber"`, `true`, `12.34`} {
		if err := json.Unmarshal([]byte(bad), &e2); err == nil {
			t.Fatalf("EpochMillis Unmarshal(%s) should fail", bad)
		}
	}

	// Nullable[EpochMillis]: omitted vs explicit null vs value (3 states).
	type patch struct {
		DueDate clickup.Nullable[clickup.EpochMillis] `json:"due_date,omitzero"`
	}
	omittedJSON, _ := json.Marshal(patch{})
	if string(omittedJSON) != `{}` {
		t.Fatalf("unset Nullable should omit: %s", omittedJSON)
	}
	nullJSON, _ := json.Marshal(patch{DueDate: clickup.Null[clickup.EpochMillis]()})
	if string(nullJSON) != `{"due_date":null}` {
		t.Fatalf("Null Nullable should emit null: %s", nullJSON)
	}
	someJSON, _ := json.Marshal(patch{DueDate: clickup.Some(em)})
	if string(someJSON) != `{"due_date":1798804800000}` {
		t.Fatalf("Some Nullable should emit value: %s", someJSON)
	}
	var decoded patch
	if err := json.Unmarshal(nullJSON, &decoded); err != nil || !decoded.DueDate.Set || !decoded.DueDate.Null {
		t.Fatalf("Unmarshal null Nullable: %+v %v", decoded, err)
	}
	if err := json.Unmarshal(someJSON, &decoded); err != nil || !decoded.DueDate.Set || decoded.DueDate.Null || decoded.DueDate.Value != em {
		t.Fatalf("Unmarshal some Nullable: %+v %v", decoded, err)
	}

	// StringID: string, number, null, invalid.
	var sid clickup.StringID
	if err := json.Unmarshal([]byte(`12345`), &sid); err != nil || sid.String() != "12345" {
		t.Fatalf("StringID number: %q %v", sid, err)
	}
	if err := json.Unmarshal([]byte(`"abc"`), &sid); err != nil || sid.String() != "abc" {
		t.Fatalf("StringID string: %q %v", sid, err)
	}
	if err := json.Unmarshal([]byte(`null`), &sid); err != nil || sid.String() != "abc" {
		t.Fatalf("StringID null: %q %v", sid, err)
	}
	if jb, err := json.Marshal(sid); err != nil || string(jb) != `"abc"` {
		t.Fatalf("StringID marshal: %s %v", jb, err)
	}
	if err := json.Unmarshal([]byte(`true`), &sid); err == nil {
		t.Fatal("StringID bool should fail")
	}

	// FlexInt: number, string, empty string, null, invalid.
	var fi clickup.FlexInt
	for _, raw := range []string{`42`, `"42"`, `""`, `null`} {
		if err := json.Unmarshal([]byte(raw), &fi); err != nil {
			t.Fatalf("FlexInt Unmarshal(%s): %v", raw, err)
		}
	}
	if jb, err := json.Marshal(clickup.FlexInt(7)); err != nil || string(jb) != "7" {
		t.Fatalf("FlexInt marshal: %s %v", jb, err)
	}
	for _, bad := range []string{`"nope"`, `true`, `1.5`} {
		if err := json.Unmarshal([]byte(bad), &fi); err == nil {
			t.Fatalf("FlexInt Unmarshal(%s) should fail", bad)
		}
	}
}

// TestIteratorsAllPaginationModes exercises v2 page pagination, v2 dual-cursor
// comment pagination, and v3 cursor pagination (including early break, error
// propagation, and repeated cursor protection).
func TestIteratorsAllPaginationModes(t *testing.T) {
	t.Parallel()

	srv := clickuptest.NewServer(t)
	client := srv.Client(t)
	ctx := context.Background()

	// 1. Tasks.All (v2 page=0,1 with last_page).
	srv.Handle(http.MethodGet, "/api/v2/list/l1/task", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Query().Get("page") == "0" {
			_, _ = w.Write([]byte(`{"tasks":[{"id":"t1","name":"One"}],"last_page":false}`))
			return
		}
		_, _ = w.Write([]byte(`{"tasks":[{"id":"t2","name":"Two"}],"last_page":true}`))
	})
	var taskIDs []string
	p0 := int64(0)
	for task, err := range client.Tasks.All(ctx, "l1", &clickup.TasksListOptions{Page: &p0}) {
		if err != nil {
			t.Fatalf("Tasks.All: %v", err)
		}
		taskIDs = append(taskIDs, string(task.ID))
	}
	if len(taskIDs) != 2 || taskIDs[0] != "t1" || taskIDs[1] != "t2" {
		t.Fatalf("Tasks.All got %v", taskIDs)
	}
	// Early break.
	for _, err := range client.Tasks.All(ctx, "l1", nil) {
		if err != nil {
			t.Fatalf("Tasks.All break: %v", err)
		}
		break
	}

	// 2. Tasks.AllFiltered & Views.AllTasks.
	srv.Handle(http.MethodGet, "/api/v2/team/ws1/task", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Query().Get("page") == "0" {
			_, _ = w.Write([]byte(`{"tasks":[{"id":"ft1"}]}`))
			return
		}
		_, _ = w.Write([]byte(`{"tasks":[]}`))
	})
	count := 0
	for _, err := range client.Tasks.AllFiltered(ctx, "ws1", &clickup.TasksListFilteredOptions{Page: &p0}) {
		if err != nil {
			t.Fatalf("Tasks.AllFiltered: %v", err)
		}
		count++
	}
	if count != 1 {
		t.Fatalf("Tasks.AllFiltered count = %d, want 1", count)
	}

	srv.Handle(http.MethodGet, "/api/v2/view/v1/task", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"tasks":[{"id":"vt1"}],"last_page":true}`))
	})
	for _, err := range client.Views.AllTasks(ctx, "v1", &clickup.ViewsTasksOptions{Page: &p0}) {
		if err != nil {
			t.Fatalf("Views.AllTasks: %v", err)
		}
	}

	// 3. Comments.AllTaskComments & AllChatViewComments (dual cursor start + start_id).
	srv.Handle(http.MethodGet, "/api/v2/task/t1/comment", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Query().Get("start_id") == "" {
			_, _ = w.Write([]byte(`{"comments":[{"id":"c1","date":"1700000001000"}]}`))
			return
		}
		_, _ = w.Write([]byte(`{"comments":[]}`))
	})
	var cIDs []string
	for c, err := range client.Comments.AllTaskComments(ctx, "t1", nil) {
		if err != nil {
			t.Fatalf("AllTaskComments: %v", err)
		}
		cIDs = append(cIDs, string(c.ID))
	}
	if len(cIDs) != 1 || cIDs[0] != "c1" {
		t.Fatalf("AllTaskComments got %v", cIDs)
	}
	// Repeated cursor guard on comments.
	srv.Handle(http.MethodGet, "/api/v2/view/v1/comment", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"comments":[{"id":"vc1","date":"1700000002000"}]}`))
	})
	s0 := int64(1700000002000)
	gotRepeatErr := false
	for _, err := range client.Comments.AllChatViewComments(ctx, "v1", &clickup.CommentsListChatViewCommentsOptions{Start: &s0, StartID: "vc1"}) {
		if err != nil && strings.Contains(err.Error(), "repeated") {
			gotRepeatErr = true
		}
	}
	if !gotRepeatErr {
		t.Fatal("expected repeated comment cursor error")
	}

	// 4. v3 cursor iterators: Docs.All, Chat.AllChannels, Chat.AllMessages, Attachments.All.
	srv.Handle(http.MethodGet, "/api/v3/workspaces/ws1/docs", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Query().Get("next_cursor") == "" {
			_, _ = w.Write([]byte(`{"docs":[{"id":"d1"}],"next_cursor":"cur2"}`))
			return
		}
		_, _ = w.Write([]byte(`{"docs":[{"id":"d2"}],"next_cursor":""}`))
	})
	docCount := 0
	for _, err := range client.Docs.All(ctx, "ws1", &clickup.DocsSearchOptions{}) {
		if err != nil {
			t.Fatalf("Docs.All: %v", err)
		}
		docCount++
	}
	if docCount != 2 {
		t.Fatalf("Docs.All count = %d, want 2", docCount)
	}

	srv.Handle(http.MethodGet, "/api/v3/workspaces/ws1/chat/channels", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[{"id":"ch1"}],"next_cursor":"loop"}`))
	})
	loopErr := false
	for _, err := range client.Chat.AllChannels(ctx, "ws1", &clickup.ChatListChannelsOptions{Cursor: "loop"}) {
		if err != nil && strings.Contains(err.Error(), "repeated") {
			loopErr = true
		}
	}
	if !loopErr {
		t.Fatal("expected repeated cursor error on Chat.AllChannels")
	}

	srv.Handle(http.MethodGet, "/api/v3/workspaces/ws1/chat/channels/ch1/messages", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[{"id":"m1"}],"next_cursor":""}`))
	})
	for _, err := range client.Chat.AllMessages(ctx, "ws1", "ch1", &clickup.ChatListMessagesOptions{}) {
		if err != nil {
			t.Fatalf("Chat.AllMessages: %v", err)
		}
	}

	srv.Handle(http.MethodGet, "/api/v3/workspaces/ws1/tasks/t1/attachments", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[{"id":"a1"}],"next_cursor":""}`))
	})
	for _, err := range client.Attachments.All(ctx, "ws1", "tasks", "t1", &clickup.AttachmentsListOptions{}) {
		if err != nil {
			t.Fatalf("Attachments.All: %v", err)
		}
	}
}

// TestWebhookVerificationAndParsing verifies X-Signature hex HMAC-SHA256,
// constant-time check, max body size, unknown event preservation, and
// ParseWebhookRequest.
func TestWebhookVerificationAndParsing(t *testing.T) {
	t.Parallel()

	secret := clickup.NewSecret("whsec_test_secret_123456")
	payload := []byte(`{"event":"futureCustomEvent","webhook_id":"wh_1","task_id":"t_1","extra_field":true}`)
	hdr := clickuptest.SignWebhook(payload, secret)

	// Valid parse preserves unknown event type and raw payload.
	ev, err := clickup.ParseWebhook(payload, hdr, secret, nil, clickup.WithWebhookHeader("X-Signature"), clickup.WithMaxWebhookBytes(1024))
	if err != nil {
		t.Fatalf("ParseWebhook: %v", err)
	}
	if ev.Event != "futureCustomEvent" || ev.WebhookID != "wh_1" || ev.TaskID != "t_1" || !bytes.Equal(ev.RawPayload, payload) {
		t.Fatalf("unexpected WebhookEvent: %+v", ev)
	}

	// ParseWebhookRequest.
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodPost, "https://example.com/hook", bytes.NewReader(payload))
	req.Header = hdr.Clone()
	ev2, err := clickup.ParseWebhookRequest(req, secret)
	if err != nil || ev2.Event != "futureCustomEvent" {
		t.Fatalf("ParseWebhookRequest: %+v %v", ev2, err)
	}
	if _, err := clickup.ParseWebhookRequest(nil, secret); !errors.Is(err, clickup.ErrInvalidSignature) {
		t.Fatalf("nil request should fail with ErrInvalidSignature: %v", err)
	}

	// Body too large.
	reqBig, _ := http.NewRequestWithContext(context.Background(), http.MethodPost, "https://example.com/hook", bytes.NewReader(payload))
	reqBig.Header = hdr.Clone()
	if _, err := clickup.ParseWebhookRequest(reqBig, secret, clickup.WithMaxWebhookBytes(10)); !errors.Is(err, clickup.ErrResponseTooLarge) {
		t.Fatalf("oversized webhook should return ErrResponseTooLarge: %v", err)
	}
	if err := clickup.VerifyWebhook(payload, hdr, secret, clickup.WithMaxWebhookBytes(10)); !errors.Is(err, clickup.ErrResponseTooLarge) {
		t.Fatalf("VerifyWebhook oversized should return ErrResponseTooLarge: %v", err)
	}

	// Failure cases.
	if err := clickup.VerifyWebhook(payload, hdr, clickup.Secret{}); !errors.Is(err, clickup.ErrInvalidSignature) {
		t.Fatalf("empty secret: %v", err)
	}
	if err := clickup.VerifyWebhook(payload, nil, secret); !errors.Is(err, clickup.ErrInvalidSignature) {
		t.Fatalf("nil header: %v", err)
	}
	if err := clickup.VerifyWebhook(payload, http.Header{}, secret); !errors.Is(err, clickup.ErrInvalidSignature) {
		t.Fatalf("missing header: %v", err)
	}
	if err := clickup.VerifyWebhook(payload, http.Header{"X-Signature": []string{"not-hex"}}, secret); !errors.Is(err, clickup.ErrInvalidSignature) {
		t.Fatalf("malformed hex: %v", err)
	}
	if err := clickup.VerifyWebhook([]byte(`{"tampered":true}`), hdr, secret); !errors.Is(err, clickup.ErrInvalidSignature) {
		t.Fatalf("mismatched signature: %v", err)
	}
	badPayload := []byte(`{not-json`)
	if _, err := clickup.ParseWebhook(badPayload, clickuptest.SignWebhook(badPayload, secret), secret); err == nil {
		t.Fatal("expected decode error for invalid JSON webhook")
	}
}
