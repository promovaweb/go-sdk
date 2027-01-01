package todoist

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

// TestSyncBatchUUIDRetryAndTempIDResolution verifies:
// - 100-command limit checked before HTTP call
// - command UUID generated once and reused on transient retry
// - temp_id_mapping resolved via ResolveTempID
// - partial sync_status failure never turns into overall success
func TestSyncBatchUUIDRetryAndTempIDResolution(t *testing.T) {
	t.Parallel()

	var attempts atomic.Int32
	var seenUUIDs []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v1/sync" {
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
		}
		if err := r.ParseForm(); err != nil {
			t.Errorf("ParseForm: %v", err)
		}
		var cmds []SyncCommand
		if raw := r.FormValue("commands"); raw != "" {
			if err := json.Unmarshal([]byte(raw), &cmds); err != nil {
				t.Errorf("unmarshal commands: %v", err)
			}
			if len(cmds) > 0 {
				seenUUIDs = append(seenUUIDs, cmds[0].UUID)
			}
		}
		n := attempts.Add(1)
		if n == 1 {
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"error":"temporary"}`))
			return
		}
		status := map[string]any{}
		tempMap := map[string]string{}
		for _, c := range cmds {
			status[c.UUID] = "ok"
			if c.TempID != "" {
				tempMap[c.TempID] = "real_" + c.Type
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"sync_token":      "tok_next",
			"full_sync":       true,
			"sync_status":     status,
			"temp_id_mapping": tempMap,
			"filters": []map[string]any{
				{"id": "f1", "name": "Today", "query": "today", "color": "red", "description": "", "item_order": 1, "is_favorite": false, "is_frozen": false, "is_deleted": false},
			},
		})
	}))
	defer srv.Close()

	client, err := NewClient(
		WithBaseURL(srv.URL),
		WithToken(NewSecret("tok_sync_123456")),
		WithRetry(RetryPolicy{MaxAttempts: 3, MinDelay: 0, MaxDelay: 0}),
	)
	if err != nil {
		t.Fatal(err)
	}

	projCmd, err := SyncProjectAdd(map[string]any{"name": "Launch"})
	if err != nil {
		t.Fatal(err)
	}
	// Leave second command UUID empty to verify auto-generation + reuse on retry.
	itemCmd := SyncCommand{Type: "item_add", TempID: "tmp_item", Args: map[string]any{"content": "Ship", "project_id": projCmd.TempID}}

	res, _, err := client.Sync.Do(context.Background(), SyncRequest{
		SyncToken:     "*",
		ResourceTypes: []string{"filters"},
		Commands:      []SyncCommand{projCmd, itemCmd},
	})
	if err != nil {
		t.Fatalf("Sync.Do() error = %v", err)
	}
	if attempts.Load() != 2 {
		t.Fatalf("expected 2 attempts (1 retry), got %d", attempts.Load())
	}
	if len(seenUUIDs) != 2 || seenUUIDs[0] != seenUUIDs[1] || seenUUIDs[0] == "" {
		t.Fatalf("UUID not reused across retry: %v", seenUUIDs)
	}
	if realID, ok := res.ResolveTempID(projCmd.TempID); !ok || realID != "real_project_add" {
		t.Fatalf("ResolveTempID() = (%q, %v)", realID, ok)
	}
	if _, ok := res.ResolveTempID(""); ok {
		t.Fatal("expected ResolveTempID(\"\") to return false")
	}
	if len(res.Filters) != 1 || res.Filters[0].Name != "Today" {
		t.Fatalf("Filters = %+v", res.Filters)
	}

	// 101 commands rejected client-side before any HTTP call.
	tooMany := make([]SyncCommand, MaxSyncCommands+1)
	if _, _, err := client.Sync.Do(context.Background(), SyncRequest{Commands: tooMany}); err == nil {
		t.Fatal("expected error for >100 commands")
	}
	// Empty command type rejected.
	if _, _, err := client.Sync.Do(context.Background(), SyncRequest{Commands: []SyncCommand{{Type: ""}}}); err == nil {
		t.Fatal("expected error for empty command type")
	}
}

// TestSyncPartialFailureNeverSucceeds proves that HTTP 200 with any failed
// command in sync_status returns both SyncResponse and *SyncError matching
// ErrSyncPartialFailure.
func TestSyncPartialFailureNeverSucceeds(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"sync_token": "tok_2",
			"full_sync": false,
			"sync_status": {
				"u1": "ok",
				"u2": {"error": "Item not found", "error_code": 22, "error_tag": "ITEM_NOT_FOUND", "http_code": 404},
				"u3": "unexpected_raw_error"
			}
		}`))
	}))
	defer srv.Close()

	client, err := NewClient(WithBaseURL(srv.URL), WithToken(NewSecret("tok_sync_123456")), WithRetry(NoRetry()))
	if err != nil {
		t.Fatal(err)
	}

	res, _, err := client.Sync.Do(context.Background(), SyncRequest{SyncToken: "tok_1"})
	if !errors.Is(err, ErrSyncPartialFailure) {
		t.Fatalf("Sync.Do() error = %v, want ErrSyncPartialFailure", err)
	}
	if res.SyncToken != "tok_2" {
		t.Fatalf("expected SyncResponse to still be returned on partial failure, got %+v", res)
	}
	var se *SyncError
	if !errors.As(err, &se) || len(se.Failed) != 2 {
		t.Fatalf("SyncError = %+v, want 2 failed commands", se)
	}
	if se.Error() == "" {
		t.Fatal("expected non-empty SyncError.Error()")
	}
	single := &SyncError{Failed: se.Failed[:1]}
	if single.Error() == "" {
		t.Fatal("expected non-empty single-command SyncError.Error()")
	}
}

// TestSyncCommandBuildersAndErrors exercises all Sync command builder helpers.
func TestSyncCommandBuildersAndErrors(t *testing.T) {
	t.Parallel()

	if _, err := NewSyncCommand("", nil); err == nil {
		t.Fatal("expected error for empty cmdType")
	}
	if _, err := NewSyncCreateCommand("", nil); err == nil {
		t.Fatal("expected error for empty create cmdType")
	}
	cmds := []func() (SyncCommand, error){
		func() (SyncCommand, error) { return NewSyncCommand("custom", nil) },
		func() (SyncCommand, error) { return SyncItemAdd(map[string]any{"content": "x"}) },
		func() (SyncCommand, error) { return SyncItemUpdate(map[string]any{"id": "1"}) },
		func() (SyncCommand, error) { return SyncItemComplete("1") },
		func() (SyncCommand, error) { return SyncItemDelete("1") },
		func() (SyncCommand, error) { return SyncProjectAdd(map[string]any{"name": "p"}) },
		func() (SyncCommand, error) { return SyncProjectDelete("p1") },
		func() (SyncCommand, error) { return SyncFilterAdd("f", "today", map[string]any{"color": "red"}) },
		func() (SyncCommand, error) { return SyncFilterUpdate("f1", map[string]any{"name": "f2"}) },
		func() (SyncCommand, error) { return SyncFilterDelete("f1") },
		func() (SyncCommand, error) { return SyncShareProject("p1", "a@b.com") },
	}
	for i, fn := range cmds {
		c, err := fn()
		if err != nil || c.UUID == "" {
			t.Fatalf("builder %d = (%+v, %v)", i, c, err)
		}
	}
}

// TestSyncEntropyFailure covers UUID generation errors inside Sync helpers.
func TestSyncEntropyFailure(t *testing.T) {
	orig := randRead
	t.Cleanup(func() { randRead = orig })

	calls := 0
	randRead = func(p []byte) (int, error) {
		calls++
		if calls == 1 {
			return len(p), nil
		}
		return 0, errors.New("boom")
	}
	// First NewUUID succeeds, second (TempID) fails.
	if _, err := NewSyncCreateCommand("item_add", nil); err == nil {
		t.Fatal("expected TempID entropy error")
	}

	randRead = func([]byte) (int, error) { return 0, errors.New("boom") }
	if _, err := NewSyncCommand("item_add", nil); err == nil {
		t.Fatal("expected NewSyncCommand entropy error")
	}
	client, err := NewClient(WithToken(NewSecret("tok_sync_123456")))
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := client.Sync.Do(context.Background(), SyncRequest{
		Commands: []SyncCommand{{Type: "item_add", Args: map[string]any{}}},
	}); err == nil {
		t.Fatal("expected UUID generation error in Sync.Do")
	}
	// Unmarshalable command args.
	if _, _, err := client.Sync.Do(context.Background(), SyncRequest{
		Commands: []SyncCommand{{Type: "item_add", UUID: "u1", Args: map[string]any{"bad": make(chan int)}}},
	}); err == nil {
		t.Fatal("expected json marshal error in Sync.Do")
	}
}
