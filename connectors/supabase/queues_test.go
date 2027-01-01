package supabase_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	supabase "github.com/promovaweb/go-sdk/connectors/supabase"
)

// TestQueuesClientAllOperationsAndNoRetry verifies all 6 pgmq_public RPC
// functions, generic message decoding, Extra preservation, and that Send,
// SendBatch, Read, Pop, Archive, and Delete never retry automatically.
func TestQueuesClientAllOperationsAndNoRetry(t *testing.T) {
	t.Parallel()

	var attempts atomic.Int32
	var failMode atomic.Bool

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts.Add(1)
		if r.Header.Get("apikey") != "sb_secret_queue_key_12345" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"code":"401","message":"bad apikey"}`))
			return
		}
		if r.Header.Get("Authorization") != "" {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"message":"sb_secret must not be sent in Authorization"}`))
			return
		}
		if r.Header.Get("Content-Profile") != "pgmq_public" || r.Header.Get("Accept-Profile") != "pgmq_public" {
			w.WriteHeader(http.StatusNotAcceptable)
			_, _ = w.Write([]byte(`{"code":"PGRST106","message":"schema not exposed","details":"pgmq_public missing","hint":"enable Expose Queues via PostgREST"}`))
			return
		}
		if failMode.Load() {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"code":"PGRST503","message":"temporarily unavailable","details":"pool busy","hint":"try later"}`))
			return
		}

		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/rest/v1/rpc/send":
			_, _ = w.Write([]byte(`101`))
		case "/rest/v1/rpc/send_batch":
			_, _ = w.Write([]byte(`[102,103]`))
		case "/rest/v1/rpc/read":
			_, _ = w.Write([]byte(`[{"msg_id":101,"read_ct":2,"enqueued_at":"2027-01-01T10:00:00Z","vt":"2027-01-01T10:00:30Z","message":{"kind":"invoice","id":7},"extra_col":"kept"}]`))
		case "/rest/v1/rpc/pop":
			_, _ = w.Write([]byte(`[{"msg_id":102,"read_ct":1,"enqueued_at":"2027-01-01T10:00:00Z","vt":"2027-01-01T10:00:00Z","message":{"kind":"email","id":8}}]`))
		case "/rest/v1/rpc/archive":
			_, _ = w.Write([]byte(`true`))
		case "/rest/v1/rpc/delete":
			_, _ = w.Write([]byte(`true`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	q, err := supabase.NewQueuesClient(
		supabase.WithProjectURL(srv.URL),
		supabase.WithAPIKey(supabase.NewSecret("sb_secret_queue_key_12345")),
		supabase.WithRetry(supabase.RetryPolicy{MaxAttempts: 3, MinDelay: time.Millisecond, MaxDelay: 5 * time.Millisecond}),
	)
	if err != nil {
		t.Fatalf("NewQueuesClient: %v", err)
	}
	ctx := context.Background()

	type payload struct {
		Kind string `json:"kind"`
		ID   int    `json:"id"`
	}

	id, _, err := q.Send(ctx, "jobs", payload{Kind: "invoice", ID: 7}, 0)
	if err != nil || id != 101 {
		t.Fatalf("Send = %d, %v", id, err)
	}
	ids, _, err := q.SendBatch(ctx, "jobs", []any{payload{Kind: "a", ID: 1}, payload{Kind: "b", ID: 2}}, 5)
	if err != nil || len(ids) != 2 {
		t.Fatalf("SendBatch = %v, %v", ids, err)
	}
	rawMsgs, _, err := q.Read(ctx, "jobs", 30, 5)
	if err != nil || len(rawMsgs) != 1 || rawMsgs[0].ReadCt != 2 {
		t.Fatalf("Read = %+v, %v", rawMsgs, err)
	}
	typedMsgs, _, err := supabase.ReadQueueMessages[payload](ctx, q, "jobs", 30, 5)
	if err != nil || len(typedMsgs) != 1 || typedMsgs[0].Message.Kind != "invoice" || typedMsgs[0].Message.ID != 7 {
		t.Fatalf("ReadQueueMessages = %+v, %v", typedMsgs, err)
	}
	// Verify Extra round-trip on QueueMessage.
	reEncoded, err := json.Marshal(typedMsgs[0])
	if err != nil {
		t.Fatalf("Marshal QueueMessage: %v", err)
	}
	var roundTrip map[string]any
	if err = json.Unmarshal(reEncoded, &roundTrip); err != nil || roundTrip["extra_col"] != "kept" {
		t.Fatalf("QueueMessage Extra not preserved: %s", string(reEncoded))
	}

	popped, _, err := q.Pop(ctx, "jobs")
	if err != nil || popped == nil || popped.MsgID != 102 {
		t.Fatalf("Pop = %+v, %v", popped, err)
	}
	archived, _, err := q.Archive(ctx, "jobs", 101)
	if err != nil || !archived {
		t.Fatalf("Archive = %v, %v", archived, err)
	}
	deleted, _, err := q.Delete(ctx, "jobs", 102)
	if err != nil || !deleted {
		t.Fatalf("Delete = %v, %v", deleted, err)
	}

	// Prove none of the 6 operations ever retry on 503.
	failMode.Store(true)
	checkSingleAttempt := func(name string, fn func() error) {
		t.Helper()
		attempts.Store(0)
		err := fn()
		if !errors.Is(err, supabase.ErrServer) {
			t.Fatalf("%s error = %v, want ErrServer", name, err)
		}
		var apiErr *supabase.APIError
		if !errors.As(err, &apiErr) || apiErr.Details != "pool busy" || apiErr.Hint != "try later" {
			t.Fatalf("%s PostgREST error fields missing: %+v", name, apiErr)
		}
		if got := attempts.Load(); got != 1 {
			t.Fatalf("%s made %d attempts, want 1 (must never auto-retry)", name, got)
		}
	}
	checkSingleAttempt("Send", func() error { _, _, e := q.Send(ctx, "jobs", "x", 0); return e })
	checkSingleAttempt("SendBatch", func() error { _, _, e := q.SendBatch(ctx, "jobs", []any{"x"}, 0); return e })
	checkSingleAttempt("Read", func() error { _, _, e := q.Read(ctx, "jobs", 30, 1); return e })
	checkSingleAttempt("Pop", func() error { _, _, e := q.Pop(ctx, "jobs"); return e })
	checkSingleAttempt("Archive", func() error { _, _, e := q.Archive(ctx, "jobs", 1); return e })
	checkSingleAttempt("Delete", func() error { _, _, e := q.Delete(ctx, "jobs", 1); return e })

	// Validation branches.
	if _, _, err := supabase.SendQueueMessage(ctx, nil, "jobs", "x", 0); err == nil {
		t.Error("expected nil client error")
	}
	if _, _, err := supabase.SendQueueMessage(ctx, q, "", "x", 0); err == nil {
		t.Error("expected empty queue name error")
	}
	if _, _, err := supabase.SendQueueMessage(ctx, q, "jobs", "x", -1); err == nil {
		t.Error("expected negative sleep error")
	}
	if _, _, err := supabase.SendQueueBatch(ctx, nil, "jobs", []string{"x"}, 0); err == nil {
		t.Error("expected nil client error on batch")
	}
	if _, _, err := supabase.SendQueueBatch(ctx, q, "", []string{"x"}, 0); err == nil {
		t.Error("expected empty queue name error on batch")
	}
	if _, _, err := supabase.SendQueueBatch[string](ctx, q, "jobs", nil, 0); err == nil {
		t.Error("expected empty batch error")
	}
	if _, _, err := supabase.SendQueueBatch(ctx, q, "jobs", []string{"x"}, -1); err == nil {
		t.Error("expected negative sleep error on batch")
	}
	if _, _, err := supabase.ReadQueueMessages[string](ctx, nil, "jobs", 10, 1); err == nil {
		t.Error("expected nil client error on read")
	}
	if _, _, err := supabase.ReadQueueMessages[string](ctx, q, "", 10, 1); err == nil {
		t.Error("expected empty queue name error on read")
	}
	if _, _, err := supabase.ReadQueueMessages[string](ctx, q, "jobs", -1, 1); err == nil {
		t.Error("expected negative vt error on read")
	}
	if _, _, err := supabase.ReadQueueMessages[string](ctx, q, "jobs", 10, 0); err == nil {
		t.Error("expected qty < 1 error on read")
	}
	if _, _, err := supabase.PopQueueMessage[string](ctx, nil, "jobs"); err == nil {
		t.Error("expected nil client error on pop")
	}
	if _, _, err := supabase.PopQueueMessage[string](ctx, q, ""); err == nil {
		t.Error("expected empty queue name error on pop")
	}
	if _, _, err := q.Archive(ctx, "", 1); err == nil {
		t.Error("expected empty queue name error on archive")
	}
	if _, _, err := q.Archive(ctx, "jobs", 0); err == nil {
		t.Error("expected non-positive id error on archive")
	}
	if _, _, err := q.Delete(ctx, "", 1); err == nil {
		t.Error("expected empty queue name error on delete")
	}
	if _, _, err := q.Delete(ctx, "jobs", 0); err == nil {
		t.Error("expected non-positive id error on delete")
	}

	// QueueMessage invalid JSON UnmarshalJSON error branch.
	var badMsg supabase.QueueMessage[string]
	if err := json.Unmarshal([]byte(`"not-an-object"`), &badMsg); err == nil {
		t.Error("expected QueueMessage UnmarshalJSON error on non-object")
	}
}
