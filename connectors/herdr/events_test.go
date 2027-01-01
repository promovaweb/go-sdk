package herdrcore_test

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	herdrcore "github.com/promovaweb/go-sdk/connectors/herdr"
)

// eventsTestConnHandler handles one accepted in-memory plain JSON-RPC connection.
type eventsTestConnHandler func(conn net.Conn, connIndex int)

// newEventsTestClient creates a Client backed by net.Pipe connections routed to handler.
func newEventsTestClient(t *testing.T, handler eventsTestConnHandler, opts ...herdrcore.Option) *herdrcore.Client {
	t.Helper()
	var connCount atomic.Int32
	var wg sync.WaitGroup
	baseOpts := []herdrcore.Option{
		herdrcore.WithDialFunc(func(_ context.Context) (net.Conn, error) {
			cConn, sConn := net.Pipe()
			idx := int(connCount.Add(1))
			wg.Add(1)
			go func() {
				defer wg.Done()
				defer func() { _ = sConn.Close() }()
				handler(sConn, idx)
			}()
			return cConn, nil
		}),
	}
	baseOpts = append(baseOpts, opts...)
	client, err := herdrcore.NewClient(baseOpts...)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	t.Cleanup(func() {
		_ = client.Close()
		wg.Wait()
	})
	return client
}

// eventsTestWriteJSON writes one newline-delimited JSON object to conn.
func eventsTestWriteJSON(conn net.Conn, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	b = append(b, '\n')
	_, err = conn.Write(b)
	return err
}

// eventsTestHandleHelloAndSubscribe reads hello and events.subscribe on conn
// and replies with snapshotSeq and terminals. Returns decoded subscribe params.
func eventsTestHandleHelloAndSubscribe(conn net.Conn, snapshotSeq uint64, terminals []herdrcore.Terminal) (map[string]any, error) {
	sc := bufio.NewScanner(conn)
	sc.Buffer(make([]byte, 0, 64<<10), 1<<20)
	for sc.Scan() {
		var req struct {
			ID     json.RawMessage `json:"id"`
			Method string          `json:"method"`
			Params map[string]any  `json:"params"`
		}
		if err := json.Unmarshal(sc.Bytes(), &req); err != nil {
			return nil, err
		}
		switch req.Method {
		case "hello":
			if err := eventsTestWriteJSON(conn, map[string]any{
				"jsonrpc": "2.0",
				"id":      req.ID,
				"result": herdrcore.HelloResult{
					Generation: herdrcore.ProtocolGeneration,
					Version:    "0.1.23-test",
					Core:       herdrcore.CoreInfo{ID: "ev-core", Name: "ev"},
					Methods:    []string{"hello", "server.status", "events.subscribe"},
					Features:   []string{},
				},
			}); err != nil {
				return nil, err
			}
		case "events.subscribe":
			if terminals == nil {
				terminals = []herdrcore.Terminal{}
			}
			if err := eventsTestWriteJSON(conn, map[string]any{
				"jsonrpc": "2.0",
				"id":      req.ID,
				"result": map[string]any{
					"seq":       snapshotSeq,
					"terminals": terminals,
				},
			}); err != nil {
				return nil, err
			}
			return req.Params, nil
		case "server.status":
			if err := eventsTestWriteJSON(conn, map[string]any{
				"jsonrpc": "2.0",
				"id":      req.ID,
				"result": herdrcore.ServerStatus{
					Core:     herdrcore.CoreInfo{ID: "ev-core", Name: "ev"},
					Version:  "0.1.23-test",
					PID:      10,
					UptimeMS: 100,
					Holders:  []herdrcore.HolderInfo{},
				},
			}); err != nil {
				return nil, err
			}
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return nil, errors.New("eof before events.subscribe")
}

// TestEventsSubscribeTypedAndUnknown verifies snapshot delivery, all 13 typed
// event payloads, heartbeat, unknown future event types, and unknown
// notification methods.
func TestEventsSubscribeTypedAndUnknown(t *testing.T) {
	t.Parallel()

	sampleTerm := herdrcore.Terminal{
		Address:   "t1",
		Labels:    map[string]string{"role": "worker"},
		Argv:      []string{"sh"},
		Cwd:       "/work",
		State:     herdrcore.TerminalStateLive,
		CreatedMS: 1000,
		Screen:    herdrcore.ScreenExact,
		Cols:      120,
		Rows:      40,
	}

	var gotParams map[string]any
	var paramsMu sync.Mutex

	client := newEventsTestClient(t, func(conn net.Conn, _ int) {
		p, err := eventsTestHandleHelloAndSubscribe(conn, 10, []herdrcore.Terminal{sampleTerm})
		if err != nil {
			return
		}
		paramsMu.Lock()
		gotParams = p
		paramsMu.Unlock()

		notifications := []map[string]any{
			// seq <= 10 must be ignored (already covered by snapshot)
			{"jsonrpc": "2.0", "method": "event", "params": map[string]any{"seq": 10, "type": "title", "terminal": "t1", "data": map[string]any{"title": "stale"}}},
			{"jsonrpc": "2.0", "method": "event", "params": map[string]any{"seq": 11, "type": "created", "terminal": "t2", "data": sampleTerm}},
			{"jsonrpc": "2.0", "method": "event", "params": map[string]any{"seq": 12, "type": "lost", "terminal": "t1", "data": map[string]any{"reason": "signaled", "signal": 15, "finished_ms": nil}}},
			{"jsonrpc": "2.0", "method": "event", "params": map[string]any{"seq": 13, "type": "restarted", "terminal": "t1", "data": sampleTerm}},
			{"jsonrpc": "2.0", "method": "event", "params": map[string]any{"seq": 14, "type": "keep", "terminal": "t1", "data": map[string]any{"keep": true}}},
			{"jsonrpc": "2.0", "method": "event", "params": map[string]any{"seq": 15, "type": "finished", "terminal": "t1", "data": map[string]any{"reason": "exited", "exit_code": 0, "finished_ms": 2000}}},
			{"jsonrpc": "2.0", "method": "event", "params": map[string]any{"seq": 16, "type": "removed", "terminal": "t1", "data": map[string]any{}}},
			{"jsonrpc": "2.0", "method": "event", "params": map[string]any{"seq": 17, "type": "status", "terminal": "t2", "data": map[string]any{"status": map[string]any{"state": "working"}, "records": map[string]any{}, "reported": true, "status_ms": 2100}}},
			{"jsonrpc": "2.0", "method": "event", "params": map[string]any{"seq": 18, "type": "turn", "terminal": "t2", "data": map[string]any{"turn": 3, "state": "done"}}},
			{"jsonrpc": "2.0", "method": "event", "params": map[string]any{"seq": 19, "type": "title", "terminal": "t2", "data": map[string]any{"title": "build"}}},
			{"jsonrpc": "2.0", "method": "event", "params": map[string]any{"seq": 20, "type": "labels", "terminal": "t2", "data": map[string]any{"labels": map[string]string{"env": "dev"}, "record": sampleTerm}}},
			{"jsonrpc": "2.0", "method": "event", "params": map[string]any{"seq": 21, "type": "size", "terminal": "t2", "data": map[string]any{"cols": 100, "rows": 30}}},
			{"jsonrpc": "2.0", "method": "event", "params": map[string]any{"seq": 22, "type": "foreground", "terminal": "t2", "data": map[string]any{"pid": 55, "name": "go", "argv": []string{"go", "test"}, "cwd": "/work"}}},
			{"jsonrpc": "2.0", "method": "event", "params": map[string]any{"seq": 23, "type": "foreground", "terminal": "t2", "data": nil}},
			{"jsonrpc": "2.0", "method": "event", "params": map[string]any{"seq": 24, "type": "doc", "machine": "vps", "data": map[string]any{"name": "app-state", "version": 4}}},
			{"jsonrpc": "2.0", "method": "event", "params": map[string]any{"seq": 25, "type": "future_custom", "terminal": "t2", "data": map[string]any{"alpha": 1}}},
			{"jsonrpc": "2.0", "method": "heartbeat", "params": map[string]any{"seq": 25}},
			{"jsonrpc": "2.0", "method": "future_notice", "params": map[string]any{"info": "kept"}},
		}
		for _, n := range notifications {
			if err := eventsTestWriteJSON(conn, n); err != nil {
				return
			}
		}
		// Keep open until client breaks.
		buf := make([]byte, 1)
		_, _ = conn.Read(buf)
	})

	termFilter := "t2"
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var events []herdrcore.Event
	for ev, err := range client.Events.Subscribe(ctx, herdrcore.SubscribeParams{
		Terminal: &termFilter,
		Docs:     []string{"app-*"},
	}) {
		if err != nil {
			t.Fatalf("Subscribe() unexpected error = %v", err)
		}
		events = append(events, ev)
		if len(events) == 18 {
			break
		}
	}

	paramsMu.Lock()
	if gotParams["terminal"] != "t2" {
		t.Fatalf("wire terminal param = %v, want t2", gotParams["terminal"])
	}
	paramsMu.Unlock()

	if len(events) != 18 {
		t.Fatalf("got %d events, want 18", len(events))
	}
	if events[0].Kind != herdrcore.EventKindSnapshot || events[0].Seq != 10 || len(events[0].Snapshot.Terminals) != 1 {
		t.Fatalf("events[0] = %+v, want initial snapshot seq 10", events[0])
	}
	if events[1].Type != herdrcore.EventTypeCreated || events[1].Seq != 11 || events[1].Created == nil {
		t.Fatalf("events[1] = %+v, want created seq 11", events[1])
	}
	if events[2].Type != herdrcore.EventTypeLost || events[2].Lost == nil || *events[2].Lost.Signal != 15 {
		t.Fatalf("events[2] = %+v, want lost with signal 15", events[2])
	}
	if events[3].Type != herdrcore.EventTypeRestarted || events[3].Restarted == nil {
		t.Fatalf("events[3] = %+v, want restarted", events[3])
	}
	if events[4].Type != herdrcore.EventTypeKeep || events[4].Keep == nil || !events[4].Keep.Keep {
		t.Fatalf("events[4] = %+v, want keep=true", events[4])
	}
	if events[5].Type != herdrcore.EventTypeFinished || events[5].Finished == nil || *events[5].Finished.ExitCode != 0 {
		t.Fatalf("events[5] = %+v, want finished exit_code=0", events[5])
	}
	if events[6].Type != herdrcore.EventTypeRemoved || events[6].Removed == nil {
		t.Fatalf("events[6] = %+v, want removed", events[6])
	}
	if events[7].Type != herdrcore.EventTypeStatus || events[7].Status == nil || events[7].Status.Status.State != herdrcore.StatusWorking {
		t.Fatalf("events[7] = %+v, want status working", events[7])
	}
	if events[8].Type != herdrcore.EventTypeTurn || events[8].Turn == nil || events[8].Turn.Turn != 3 {
		t.Fatalf("events[8] = %+v, want turn=3", events[8])
	}
	if events[9].Type != herdrcore.EventTypeTitle || events[9].Title == nil || events[9].Title.Title != "build" {
		t.Fatalf("events[9] = %+v, want title=build", events[9])
	}
	if events[10].Type != herdrcore.EventTypeLabels || events[10].Labels == nil || events[10].Labels.Record == nil {
		t.Fatalf("events[10] = %+v, want labels with record", events[10])
	}
	if events[11].Type != herdrcore.EventTypeSize || events[11].Size == nil || events[11].Size.Cols != 100 {
		t.Fatalf("events[11] = %+v, want size 100x30", events[11])
	}
	if events[12].Type != herdrcore.EventTypeForeground || events[12].Foreground == nil || events[12].Foreground.PID != 55 {
		t.Fatalf("events[12] = %+v, want foreground pid 55", events[12])
	}
	if events[13].Type != herdrcore.EventTypeForeground || events[13].Foreground != nil || !events[13].ForegroundCleared {
		t.Fatalf("events[13] = %+v, want foreground cleared", events[13])
	}
	if events[14].Type != herdrcore.EventTypeDoc || events[14].Doc == nil || events[14].Doc.Name != "app-state" || events[14].Machine == nil || *events[14].Machine != "vps" {
		t.Fatalf("events[14] = %+v, want doc event from vps", events[14])
	}
	if events[15].Type != herdrcore.EventType("future_custom") || len(events[15].RawData) == 0 {
		t.Fatalf("events[15] = %+v, want preserved unknown event type", events[15])
	}
	if events[16].Kind != herdrcore.EventKindHeartbeat || events[16].Seq != 25 {
		t.Fatalf("events[16] = %+v, want heartbeat seq 25", events[16])
	}
	if events[17].Kind != herdrcore.EventKindUnknown || events[17].Method != "future_notice" || len(events[17].RawData) == 0 {
		t.Fatalf("events[17] = %+v, want preserved unknown notification", events[17])
	}
}

// TestEventsSubscribeMissedDropsStaleSeq verifies that after a `missed`
// snapshot, events with seq <= missed.seq are ignored and PossibleLoss is true.
func TestEventsSubscribeMissedDropsStaleSeq(t *testing.T) {
	t.Parallel()

	client := newEventsTestClient(t, func(conn net.Conn, _ int) {
		if _, err := eventsTestHandleHelloAndSubscribe(conn, 5, nil); err != nil {
			return
		}
		msgs := []map[string]any{
			{"jsonrpc": "2.0", "method": "missed", "params": map[string]any{"seq": 20, "terminals": []any{}}},
			{"jsonrpc": "2.0", "method": "event", "params": map[string]any{"seq": 19, "type": "title", "terminal": "t1", "data": map[string]any{"title": "drop-19"}}},
			{"jsonrpc": "2.0", "method": "event", "params": map[string]any{"seq": 20, "type": "title", "terminal": "t1", "data": map[string]any{"title": "drop-20"}}},
			{"jsonrpc": "2.0", "method": "event", "params": map[string]any{"seq": 21, "type": "title", "terminal": "t1", "data": map[string]any{"title": "keep-21"}}},
		}
		for _, m := range msgs {
			if err := eventsTestWriteJSON(conn, m); err != nil {
				return
			}
		}
		buf := make([]byte, 1)
		_, _ = conn.Read(buf)
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var got []herdrcore.Event
	for ev, err := range client.Events.Subscribe(ctx, herdrcore.SubscribeParams{}) {
		if err != nil {
			t.Fatalf("Subscribe() error = %v", err)
		}
		got = append(got, ev)
		if len(got) == 3 {
			break
		}
	}

	if got[1].Kind != herdrcore.EventKindMissed || !got[1].PossibleLoss || got[1].Seq != 20 {
		t.Fatalf("got[1] = %+v, want missed seq 20 with PossibleLoss=true", got[1])
	}
	if got[2].Seq != 21 || got[2].Title == nil || got[2].Title.Title != "keep-21" {
		t.Fatalf("got[2] = %+v, want title keep-21 at seq 21", got[2])
	}
}

// TestEventsSubscribeReconnect verifies optional read-only reconnection:
// drops mid-stream fail when disabled, and reconnect with Reconnected+PossibleLoss
// and reset sequence numbers when enabled.
func TestEventsSubscribeReconnect(t *testing.T) {
	t.Parallel()

	t.Run("disabled_by_default", func(t *testing.T) {
		t.Parallel()
		client := newEventsTestClient(t, func(conn net.Conn, _ int) {
			if _, err := eventsTestHandleHelloAndSubscribe(conn, 1, nil); err != nil {
				return
			}
			// Drop immediately after initial snapshot.
		})
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		var sawSnap bool
		var gotErr error
		for ev, err := range client.Events.Subscribe(ctx, herdrcore.SubscribeParams{}) {
			if err != nil {
				gotErr = err
				break
			}
			if ev.Kind == herdrcore.EventKindSnapshot {
				sawSnap = true
			}
		}
		if !sawSnap {
			t.Fatalf("expected initial snapshot before disconnect")
		}
		if !errors.Is(gotErr, herdrcore.ErrConnectionLost) {
			t.Fatalf("error after drop = %v, want ErrConnectionLost", gotErr)
		}
	})

	t.Run("enabled_reconnects_and_signals_possible_loss", func(t *testing.T) {
		t.Parallel()
		client := newEventsTestClient(t, func(conn net.Conn, connIndex int) {
			if connIndex == 1 {
				if _, err := eventsTestHandleHelloAndSubscribe(conn, 50, nil); err != nil {
					return
				}
				_ = eventsTestWriteJSON(conn, map[string]any{
					"jsonrpc": "2.0",
					"method":  "event",
					"params":  map[string]any{"seq": 51, "type": "title", "terminal": "t1", "data": map[string]any{"title": "before-drop"}},
				})
				return // drop connection
			}
			// Second connection simulates a restarted core where seq resets to 1.
			if _, err := eventsTestHandleHelloAndSubscribe(conn, 1, nil); err != nil {
				return
			}
			_ = eventsTestWriteJSON(conn, map[string]any{
				"jsonrpc": "2.0",
				"method":  "event",
				"params":  map[string]any{"seq": 2, "type": "title", "terminal": "t1", "data": map[string]any{"title": "after-reconnect"}},
			})
			buf := make([]byte, 1)
			_, _ = conn.Read(buf)
		})

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		var got []herdrcore.Event
		for ev, err := range client.Events.Subscribe(ctx, herdrcore.SubscribeParams{},
			herdrcore.WithReconnect(true),
			herdrcore.WithReconnectBackoff(time.Millisecond, 5*time.Millisecond),
		) {
			if err != nil {
				t.Fatalf("Subscribe(reconnect) unexpected error = %v", err)
			}
			got = append(got, ev)
			if len(got) == 4 {
				break
			}
		}

		if got[0].Kind != herdrcore.EventKindSnapshot || got[0].Reconnected || got[0].PossibleLoss {
			t.Fatalf("got[0] = %+v, want initial snapshot without reconnect flag", got[0])
		}
		if got[1].Seq != 51 || got[1].Title.Title != "before-drop" {
			t.Fatalf("got[1] = %+v, want before-drop", got[1])
		}
		if got[2].Kind != herdrcore.EventKindSnapshot || !got[2].Reconnected || !got[2].PossibleLoss || got[2].Seq != 1 {
			t.Fatalf("got[2] = %+v, want reconnected snapshot seq 1 with PossibleLoss=true", got[2])
		}
		if got[3].Seq != 2 || got[3].Title.Title != "after-reconnect" {
			t.Fatalf("got[3] = %+v, want after-reconnect at reset seq 2", got[3])
		}
	})
}

// TestEventsSubscribeSlowConsumerDropPolicies verifies OverflowDropOldest and
// OverflowDropNewest report DroppedBefore and PossibleLoss without ever
// dropping snapshot or missed events.
func TestEventsSubscribeSlowConsumerDropPolicies(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name   string
		policy herdrcore.OverflowPolicy
	}{
		{"drop_oldest", herdrcore.OverflowDropOldest},
		{"drop_newest", herdrcore.OverflowDropNewest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			allSent := make(chan struct{})
			client := newEventsTestClient(t, func(conn net.Conn, _ int) {
				if _, err := eventsTestHandleHelloAndSubscribe(conn, 0, nil); err != nil {
					return
				}
				for i := 1; i <= 20; i++ {
					_ = eventsTestWriteJSON(conn, map[string]any{
						"jsonrpc": "2.0",
						"method":  "event",
						"params":  map[string]any{"seq": i, "type": "title", "terminal": "t1", "data": map[string]any{"title": fmt.Sprintf("t-%d", i)}},
					})
				}
				close(allSent)
				buf := make([]byte, 1)
				_, _ = conn.Read(buf)
			})

			var droppedCalls atomic.Int32
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			var sawSnap bool
			var sawLoss bool
			var count int
			for ev, err := range client.Events.Subscribe(ctx, herdrcore.SubscribeParams{},
				herdrcore.WithEventBuffer(2),
				herdrcore.WithSlowConsumerPolicy(tc.policy),
				herdrcore.WithOnEventDropped(func(_ herdrcore.Event) {
					droppedCalls.Add(1)
				}),
			) {
				if err != nil {
					t.Fatalf("Subscribe() error = %v", err)
				}
				if count == 0 {
					// Wait until producer has flooded the small buffer.
					<-allSent
				}
				count++
				if ev.Kind == herdrcore.EventKindSnapshot {
					sawSnap = true
				}
				if ev.PossibleLoss && ev.DroppedBefore > 0 {
					sawLoss = true
					break
				}
			}

			if !sawSnap {
				t.Fatalf("snapshot was dropped or missing")
			}
			if !sawLoss || droppedCalls.Load() == 0 {
				t.Fatalf("expected drop accounting (sawLoss=%v, droppedCalls=%d)", sawLoss, droppedCalls.Load())
			}
		})
	}
}

// TestEventsSubscribeDoesNotBlockOrdinaryRPC verifies that a slow or active
// event subscription never blocks ordinary RPC calls on the same Client.
func TestEventsSubscribeDoesNotBlockOrdinaryRPC(t *testing.T) {
	t.Parallel()

	client := newEventsTestClient(t, func(conn net.Conn, _ int) {
		sc := bufio.NewScanner(conn)
		for sc.Scan() {
			var req struct {
				ID     json.RawMessage `json:"id"`
				Method string          `json:"method"`
			}
			if err := json.Unmarshal(sc.Bytes(), &req); err != nil {
				return
			}
			switch req.Method {
			case "hello":
				_ = eventsTestWriteJSON(conn, map[string]any{
					"jsonrpc": "2.0",
					"id":      req.ID,
					"result": herdrcore.HelloResult{
						Generation: herdrcore.ProtocolGeneration,
						Version:    "0.1.23-test",
						Core:       herdrcore.CoreInfo{ID: "c", Name: "c"},
						Methods:    []string{"hello", "server.status", "events.subscribe"},
						Features:   []string{},
					},
				})
			case "server.status":
				_ = eventsTestWriteJSON(conn, map[string]any{
					"jsonrpc": "2.0",
					"id":      req.ID,
					"result": herdrcore.ServerStatus{
						Core:     herdrcore.CoreInfo{ID: "c", Name: "c"},
						Version:  "0.1.23-test",
						PID:      42,
						UptimeMS: 1000,
						Holders:  []herdrcore.HolderInfo{},
					},
				})
			case "events.subscribe":
				_ = eventsTestWriteJSON(conn, map[string]any{
					"jsonrpc": "2.0",
					"id":      req.ID,
					"result":  map[string]any{"seq": 1, "terminals": []any{}},
				})
				// Block trying to push events to a slow consumer (buffer=1, OverflowBlock).
				for i := 2; i <= 10; i++ {
					if err := eventsTestWriteJSON(conn, map[string]any{
						"jsonrpc": "2.0",
						"method":  "event",
						"params":  map[string]any{"seq": i, "type": "title", "terminal": "t1", "data": map[string]any{"title": "flood"}},
					}); err != nil {
						return
					}
				}
				return
			}
		}
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	for ev, err := range client.Events.Subscribe(ctx, herdrcore.SubscribeParams{},
		herdrcore.WithEventBuffer(1),
		herdrcore.WithSlowConsumerPolicy(herdrcore.OverflowBlock),
	) {
		if err != nil {
			t.Fatalf("Subscribe() error = %v", err)
		}
		if ev.Kind == herdrcore.EventKindSnapshot {
			// While subscription is open and blocked on slow consumer, call Server.Status.
			st, rpcErr := client.Server.Status(ctx)
			if rpcErr != nil {
				t.Fatalf("Server.Status() while subscribed error = %v", rpcErr)
			}
			if st.PID != 42 {
				t.Fatalf("Server.Status().PID = %d, want 42", st.PID)
			}
			break
		}
	}
}

// TestEventsSubscribeCancelBreakAndReuse verifies that breaking out of the
// loop or canceling ctx closes the dedicated connection immediately without
// leaking goroutines, and reusing the iterator yields ErrIteratorReused.
func TestEventsSubscribeCancelBreakAndReuse(t *testing.T) {
	t.Parallel()

	serverSawClose := make(chan struct{}, 2)
	client := newEventsTestClient(t, func(conn net.Conn, _ int) {
		if _, err := eventsTestHandleHelloAndSubscribe(conn, 1, nil); err != nil {
			return
		}
		buf := make([]byte, 1)
		_, _ = conn.Read(buf)
		serverSawClose <- struct{}{}
	})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	seq := client.Events.Subscribe(ctx, herdrcore.SubscribeParams{})

	var cancelErr error
	for ev, err := range seq {
		if err != nil {
			cancelErr = err
			break
		}
		if ev.Kind == herdrcore.EventKindSnapshot {
			cancel()
		}
	}
	if !errors.Is(cancelErr, context.Canceled) {
		t.Fatalf("after cancel() error = %v, want context.Canceled", cancelErr)
	}

	select {
	case <-serverSawClose:
	case <-time.After(2 * time.Second):
		t.Fatalf("server did not observe connection close after cancel")
	}

	// Second range over the same iterator must yield ErrIteratorReused.
	var reuseErr error
	for _, err := range seq {
		reuseErr = err
		break
	}
	if !errors.Is(reuseErr, herdrcore.ErrIteratorReused) {
		t.Fatalf("reused iterator error = %v, want ErrIteratorReused", reuseErr)
	}

	// Breaking out of the range loop must also close the dedicated connection cleanly.
	for ev, err := range client.Events.Subscribe(context.Background(), herdrcore.SubscribeParams{}) {
		if err != nil {
			t.Fatalf("Subscribe(break) unexpected error = %v", err)
		}
		if ev.Kind == herdrcore.EventKindSnapshot {
			break
		}
	}
	select {
	case <-serverSawClose:
	case <-time.After(2 * time.Second):
		t.Fatalf("server did not observe connection close after break")
	}
}

// TestEventsSubscribeOptionValidation verifies invalid SubscribeOption values
// fail immediately without dialing.
func TestEventsSubscribeOptionValidation(t *testing.T) {
	t.Parallel()

	client, err := herdrcore.NewClient()
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	defer func() { _ = client.Close() }()

	cases := []struct {
		name string
		opt  herdrcore.SubscribeOption
	}{
		{"nil_option", nil},
		{"zero_backoff", herdrcore.WithReconnectBackoff(0, time.Second)},
		{"inverted_backoff", herdrcore.WithReconnectBackoff(2*time.Second, time.Second)},
		{"zero_buffer", herdrcore.WithEventBuffer(0)},
		{"unknown_policy", herdrcore.WithSlowConsumerPolicy(herdrcore.OverflowPolicy(99))},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var gotErr error
			for _, subErr := range client.Events.Subscribe(context.Background(), herdrcore.SubscribeParams{}, tc.opt) {
				gotErr = subErr
				break
			}
			if gotErr == nil {
				t.Fatalf("Subscribe(%s) error = nil, want error", tc.name)
			}
		})
	}
}

// TestEventsSubscribePermanentErrorDoesNotReconnect verifies that permanent
// RPC errors (such as not_found) stop immediately even when WithReconnect(true)
// is enabled.
func TestEventsSubscribePermanentErrorDoesNotReconnect(t *testing.T) {
	t.Parallel()

	var attempts atomic.Int32
	client := newEventsTestClient(t, func(conn net.Conn, _ int) {
		attempts.Add(1)
		sc := bufio.NewScanner(conn)
		for sc.Scan() {
			var req struct {
				ID     json.RawMessage `json:"id"`
				Method string          `json:"method"`
			}
			if err := json.Unmarshal(sc.Bytes(), &req); err != nil {
				return
			}
			switch req.Method {
			case "hello":
				_ = eventsTestWriteJSON(conn, map[string]any{
					"jsonrpc": "2.0",
					"id":      req.ID,
					"result": herdrcore.HelloResult{
						Generation: herdrcore.ProtocolGeneration,
						Version:    "0.1.23-test",
						Core:       herdrcore.CoreInfo{ID: "c", Name: "c"},
						Methods:    []string{"hello", "events.subscribe"},
						Features:   []string{},
					},
				})
			case "events.subscribe":
				_ = eventsTestWriteJSON(conn, map[string]any{
					"jsonrpc": "2.0",
					"id":      req.ID,
					"error": map[string]any{
						"code":    -32000,
						"message": "no terminal t99",
						"data":    map[string]any{"kind": "not_found"},
					},
				})
				return
			}
		}
	})

	var gotErr error
	for _, subErr := range client.Events.Subscribe(context.Background(), herdrcore.SubscribeParams{},
		herdrcore.WithReconnect(true),
		herdrcore.WithReconnectBackoff(time.Millisecond, 2*time.Millisecond),
	) {
		gotErr = subErr
		break
	}
	if !errors.Is(gotErr, herdrcore.ErrNotFound) {
		t.Fatalf("Subscribe(not_found) error = %v, want ErrNotFound", gotErr)
	}
	if n := attempts.Load(); n != 1 {
		t.Fatalf("reconnect attempts on permanent error = %d, want 1", n)
	}
}

// TestEventsSubscribeInvalidSnapshotAndEarlyNotification verifies:
//  1. null, empty {}, or missing seq/terminals snapshot returns ErrInvalidResponse.
//  2. A notification arriving before the events.subscribe reply is not misread
//     as the response (id matching) and is processed after the snapshot.
//  3. ErrMessageTooLarge and decode failures do not reconnect in a loop.
//  4. Silent dead connections trigger idle timeout (ErrConnectionLost) and
//     reconnect when WithReconnect(true) is set.
func TestEventsSubscribeInvalidSnapshotAndEarlyNotification(t *testing.T) {
	t.Parallel()

	t.Run("invalid_snapshot_returns_err_invalid_response", func(t *testing.T) {
		t.Parallel()
		for _, body := range []string{
			`{"jsonrpc":"2.0","id":2,"result":null}`,
			`{"jsonrpc":"2.0","id":2,"result":{}}`,
			`{"jsonrpc":"2.0","id":2,"result":{"terminals":[]}}`,
			`{"jsonrpc":"2.0","id":2,"result":{"seq":1}}`,
		} {
			respBody := body
			client := newEventsTestClient(t, func(conn net.Conn, _ int) {
				sc := bufio.NewScanner(conn)
				for sc.Scan() {
					var req struct {
						ID     json.RawMessage `json:"id"`
						Method string          `json:"method"`
					}
					if err := json.Unmarshal(sc.Bytes(), &req); err != nil {
						return
					}
					if req.Method == "hello" {
						_ = eventsTestWriteJSON(conn, map[string]any{
							"jsonrpc": "2.0",
							"id":      req.ID,
							"result": herdrcore.HelloResult{
								Generation: herdrcore.ProtocolGeneration,
								Version:    "0.1.23-test",
								Core:       herdrcore.CoreInfo{ID: "c", Name: "c"},
								Methods:    []string{"hello", "events.subscribe"},
								Features:   []string{},
							},
						})
						continue
					}
					_, _ = conn.Write([]byte(respBody + "\n"))
					return
				}
			})

			var gotErr error
			for _, err := range client.Events.Subscribe(context.Background(), herdrcore.SubscribeParams{}) {
				gotErr = err
				break
			}
			if !errors.Is(gotErr, herdrcore.ErrInvalidResponse) {
				t.Fatalf("Subscribe(%s) error = %v, want ErrInvalidResponse", respBody, gotErr)
			}
		}
	})

	t.Run("early_notification_before_response_matched_by_id", func(t *testing.T) {
		t.Parallel()
		client := newEventsTestClient(t, func(conn net.Conn, _ int) {
			sc := bufio.NewScanner(conn)
			for sc.Scan() {
				var req struct {
					ID     json.RawMessage `json:"id"`
					Method string          `json:"method"`
				}
				if err := json.Unmarshal(sc.Bytes(), &req); err != nil {
					return
				}
				if req.Method == "hello" {
					_ = eventsTestWriteJSON(conn, map[string]any{
						"jsonrpc": "2.0",
						"id":      req.ID,
						"result": herdrcore.HelloResult{
							Generation: herdrcore.ProtocolGeneration,
							Version:    "0.1.23-test",
							Core:       herdrcore.CoreInfo{ID: "c", Name: "c"},
							Methods:    []string{"hello", "events.subscribe"},
							Features:   []string{},
						},
					})
					continue
				}
				// Send a notification BEFORE replying to events.subscribe.
				_ = eventsTestWriteJSON(conn, map[string]any{
					"jsonrpc": "2.0",
					"method":  "event",
					"params":  map[string]any{"seq": 6, "type": "title", "terminal": "t1", "data": map[string]any{"title": "early"}},
				})
				_ = eventsTestWriteJSON(conn, map[string]any{
					"jsonrpc": "2.0",
					"id":      req.ID,
					"result":  map[string]any{"seq": 5, "terminals": []any{}},
				})
				buf := make([]byte, 1)
				_, _ = conn.Read(buf)
				return
			}
		})

		var got []herdrcore.Event
		for ev, err := range client.Events.Subscribe(context.Background(), herdrcore.SubscribeParams{}) {
			if err != nil {
				t.Fatalf("Subscribe() error = %v", err)
			}
			got = append(got, ev)
			if len(got) == 2 {
				break
			}
		}
		if len(got) != 2 || got[0].Kind != herdrcore.EventKindSnapshot || got[1].Title == nil || got[1].Title.Title != "early" {
			t.Fatalf("got events = %+v, want snapshot then early title event", got)
		}
	})

	t.Run("oversized_and_decode_error_do_not_reconnect_loop", func(t *testing.T) {
		t.Parallel()
		for _, tc := range []struct {
			name    string
			maxMsg  int
			line    string
			wantErr error
		}{
			{"oversized_notification", 256, `{"jsonrpc":"2.0","method":"event","params":{"seq":2,"type":"title","terminal":"t1","data":{"title":"` + string(make([]byte, 400)) + `"}}}` + "\n", herdrcore.ErrMessageTooLarge},
			{"malformed_json_notification", 4096, "{not-valid-json\n", herdrcore.ErrInvalidResponse},
		} {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				var attempts atomic.Int32
				client := newEventsTestClient(t, func(conn net.Conn, _ int) {
					attempts.Add(1)
					if _, err := eventsTestHandleHelloAndSubscribe(conn, 1, nil); err != nil {
						return
					}
					_, _ = conn.Write([]byte(tc.line))
				}, herdrcore.WithMaxMessageBytes(tc.maxMsg))

				var gotErr error
				for _, err := range client.Events.Subscribe(context.Background(), herdrcore.SubscribeParams{},
					herdrcore.WithReconnect(true),
					herdrcore.WithReconnectBackoff(time.Millisecond, 2*time.Millisecond),
				) {
					if err != nil {
						gotErr = err
						break
					}
				}
				if !errors.Is(gotErr, tc.wantErr) {
					t.Fatalf("Subscribe(%s) error = %v, want %v", tc.name, gotErr, tc.wantErr)
				}
				if n := attempts.Load(); n != 1 {
					t.Fatalf("attempts = %d, want 1 (must not reconnect loop)", n)
				}
			})
		}
	})

	t.Run("silent_connection_idle_timeout_reconnects", func(t *testing.T) {
		t.Parallel()
		client := newEventsTestClient(t, func(conn net.Conn, connIndex int) {
			if _, err := eventsTestHandleHelloAndSubscribe(conn, uint64(connIndex), nil); err != nil {
				return
			}
			if connIndex == 1 {
				// Stay completely silent until idle timeout closes the connection.
				buf := make([]byte, 1)
				_, _ = conn.Read(buf)
				return
			}
			_ = eventsTestWriteJSON(conn, map[string]any{
				"jsonrpc": "2.0",
				"method":  "event",
				"params":  map[string]any{"seq": 3, "type": "title", "terminal": "t1", "data": map[string]any{"title": "recovered"}},
			})
			buf := make([]byte, 1)
			_, _ = conn.Read(buf)
		})

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		var got []herdrcore.Event
		for ev, err := range client.Events.Subscribe(ctx, herdrcore.SubscribeParams{},
			herdrcore.WithEventIdleTimeout(60*time.Millisecond),
			herdrcore.WithReconnect(true),
			herdrcore.WithReconnectBackoff(time.Millisecond, 5*time.Millisecond),
		) {
			if err != nil {
				t.Fatalf("Subscribe(idle reconnect) error = %v", err)
			}
			got = append(got, ev)
			if len(got) == 3 {
				break
			}
		}
		if !got[1].Reconnected || !got[1].PossibleLoss || got[2].Title == nil || got[2].Title.Title != "recovered" {
			t.Fatalf("idle reconnect events = %+v, want reconnected snapshot + recovered title", got)
		}
	})
}

// TestEventsSubscribeOpenHandshakeTimeout verifies that WithTimeout bounds
// opening an event subscription (mute hello and mute events.subscribe) when
// ctx has no deadline, treats an opening timeout as ErrConnectionLost (so
// WithReconnect retries), and does not apply the opening deadline once live.
func TestEventsSubscribeOpenHandshakeTimeout(t *testing.T) {
	t.Parallel()

	t.Run("mute_hello_no_reconnect", func(t *testing.T) {
		t.Parallel()
		unblock := make(chan struct{})
		defer close(unblock)

		client := newEventsTestClient(t, func(conn net.Conn, _ int) {
			sc := bufio.NewScanner(conn)
			sc.Scan()
			<-unblock
		}, herdrcore.WithTimeout(80*time.Millisecond))

		var gotErr error
		for _, err := range client.Events.Subscribe(context.Background(), herdrcore.SubscribeParams{}) {
			gotErr = err
			break
		}
		if !errors.Is(gotErr, herdrcore.ErrConnectionLost) || !errors.Is(gotErr, context.DeadlineExceeded) {
			t.Fatalf("Subscribe(mute hello) error = %v, want ErrConnectionLost + DeadlineExceeded", gotErr)
		}
	})

	t.Run("mute_subscribe_reply_reconnects", func(t *testing.T) {
		t.Parallel()
		unblock := make(chan struct{})
		defer close(unblock)

		client := newEventsTestClient(t, func(conn net.Conn, connIndex int) {
			if connIndex == 1 {
				sc := bufio.NewScanner(conn)
				if sc.Scan() {
					var req struct {
						ID json.RawMessage `json:"id"`
					}
					_ = json.Unmarshal(sc.Bytes(), &req)
					_ = eventsTestWriteJSON(conn, map[string]any{
						"jsonrpc": "2.0",
						"id":      req.ID,
						"result": herdrcore.HelloResult{
							Generation: herdrcore.ProtocolGeneration,
							Version:    "0.1.23-test",
							Core:       herdrcore.CoreInfo{ID: "c", Name: "c"},
							Methods:    []string{"hello", "events.subscribe"},
							Features:   []string{},
						},
					})
				}
				// Read events.subscribe request and stay mute until timeout.
				sc.Scan()
				<-unblock
				return
			}
			if _, err := eventsTestHandleHelloAndSubscribe(conn, 7, nil); err != nil {
				return
			}
			buf := make([]byte, 1)
			_, _ = conn.Read(buf)
		}, herdrcore.WithTimeout(80*time.Millisecond))

		var gotSnap herdrcore.Event
		for ev, err := range client.Events.Subscribe(context.Background(), herdrcore.SubscribeParams{},
			herdrcore.WithReconnect(true),
			herdrcore.WithReconnectBackoff(time.Millisecond, 5*time.Millisecond),
		) {
			if err != nil {
				t.Fatalf("Subscribe(mute then reconnect) error = %v", err)
			}
			gotSnap = ev
			break
		}
		if gotSnap.Kind != herdrcore.EventKindSnapshot || gotSnap.Seq != 7 {
			t.Fatalf("recovered snapshot = %+v, want snapshot seq 7", gotSnap)
		}
	})

	t.Run("live_subscription_outlives_open_timeout", func(t *testing.T) {
		t.Parallel()
		client := newEventsTestClient(t, func(conn net.Conn, _ int) {
			if _, err := eventsTestHandleHelloAndSubscribe(conn, 1, nil); err != nil {
				return
			}
			timer := time.NewTimer(100 * time.Millisecond)
			defer timer.Stop()
			<-timer.C
			_ = eventsTestWriteJSON(conn, map[string]any{
				"jsonrpc": "2.0",
				"method":  "event",
				"params":  map[string]any{"seq": 2, "type": "title", "terminal": "t1", "data": map[string]any{"title": "after-open-timeout"}},
			})
			buf := make([]byte, 1)
			_, _ = conn.Read(buf)
		}, herdrcore.WithTimeout(50*time.Millisecond))

		var got []herdrcore.Event
		for ev, err := range client.Events.Subscribe(context.Background(), herdrcore.SubscribeParams{}) {
			if err != nil {
				t.Fatalf("Subscribe(outlive open timeout) error = %v", err)
			}
			got = append(got, ev)
			if len(got) == 2 {
				break
			}
		}
		if len(got) != 2 || got[1].Title == nil || got[1].Title.Title != "after-open-timeout" {
			t.Fatalf("events = %+v, want title after-open-timeout", got)
		}
	})
}
