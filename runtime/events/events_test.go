package events_test

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/runtime/events"
)

func tenantCtx(t *testing.T, id string) context.Context {
	t.Helper()
	ctx, err := tenant.WithTenant(context.Background(), id)
	if err != nil {
		t.Fatalf("WithTenant(%q): %v", id, err)
	}
	return ctx
}

func TestPublishSubscribeBasic(t *testing.T) {
	fixedTime := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	bus := events.NewBus(events.WithClock(func() time.Time { return fixedTime }))
	defer bus.Close()

	ctx := tenantCtx(t, "acme")
	sub, err := bus.Subscribe(ctx, "chat.message")
	if err != nil {
		t.Fatalf("Subscribe: %v", err)
	}
	defer sub.Close()

	type msg struct {
		Text string `json:"text"`
	}
	published, err := bus.Publish(
		ctx,
		"chat.message",
		msg{Text: "ola"},
		events.WithEventType("message.created"),
		events.WithMetadata(map[string]string{"source": "web"}),
	)
	if err != nil {
		t.Fatalf("Publish: %v", err)
	}

	select {
	case got := <-sub.Events():
		if got.ID != published.ID || got.ID == "" {
			t.Fatalf("unexpected ID: got %q want %q", got.ID, published.ID)
		}
		if got.TenantID != "acme" {
			t.Fatalf("unexpected TenantID: %q", got.TenantID)
		}
		if got.Topic != "chat.message" {
			t.Fatalf("unexpected Topic: %q", got.Topic)
		}
		if got.Type != "message.created" {
			t.Fatalf("unexpected Type: %q", got.Type)
		}
		if !got.Timestamp.Equal(fixedTime) {
			t.Fatalf("unexpected Timestamp: %v", got.Timestamp)
		}
		if got.Metadata["source"] != "web" {
			t.Fatalf("unexpected Metadata: %v", got.Metadata)
		}
		var decoded msg
		if err := json.Unmarshal(got.Payload, &decoded); err != nil {
			t.Fatalf("unmarshal payload: %v", err)
		}
		if decoded.Text != "ola" {
			t.Fatalf("unexpected payload text: %q", decoded.Text)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for event")
	}
}

func TestMatchPatternWildcards(t *testing.T) {
	cases := []struct {
		pattern string
		topic   string
		want    bool
	}{
		{"*", "chat.message", true},
		{"*", "a", true},
		{"*", "", false},
		{"chat.*", "chat.message", true},
		{"chat.*", "chat.message.created", true},
		{"chat.*", "chat", false},
		{"chat.*", "billing.invoice", false},
		{"chat.message.*", "chat.message.created", true},
		{"chat.message.*", "chat.message.v1.created", true},
		{"chat.message.*", "chat.room.created", false},
		{"chat.*.created", "chat.message.created", true},
		{"chat.*.created", "chat.room.created", true},
		{"chat.*.created", "chat.room.deleted", false},
		{"chat.message", "chat.message", true},
		{"chat.message", "chat.message.created", false},
		{"", "chat.message", false},
	}

	for _, tc := range cases {
		if got := events.MatchPattern(tc.pattern, tc.topic); got != tc.want {
			t.Errorf("MatchPattern(%q, %q) = %v, want %v", tc.pattern, tc.topic, got, tc.want)
		}
	}
}

func TestWildcardSubscriptions(t *testing.T) {
	bus := events.NewBus()
	defer bus.Close()

	ctx := tenantCtx(t, "acme")
	subAll, err := bus.Subscribe(ctx, "*")
	if err != nil {
		t.Fatalf("Subscribe(*): %v", err)
	}
	defer subAll.Close()

	subChat, err := bus.Subscribe(ctx, "chat.*")
	if err != nil {
		t.Fatalf("Subscribe(chat.*): %v", err)
	}
	defer subChat.Close()

	subMsg, err := bus.Subscribe(ctx, "chat.message.*")
	if err != nil {
		t.Fatalf("Subscribe(chat.message.*): %v", err)
	}
	defer subMsg.Close()

	topics := []string{"chat.message.created", "chat.room.joined", "billing.paid"}
	for _, topic := range topics {
		if _, err := bus.Publish(ctx, topic, map[string]string{"topic": topic}); err != nil {
			t.Fatalf("Publish(%q): %v", topic, err)
		}
	}

	collect := func(sub *events.Subscription, n int) []string {
		t.Helper()
		var got []string
		for range n {
			select {
			case ev := <-sub.Events():
				got = append(got, ev.Topic)
			case <-time.After(time.Second):
				t.Fatalf("timed out after %d/%d events", len(got), n)
			}
		}
		select {
		case extra := <-sub.Events():
			t.Fatalf("unexpected extra event: %s", extra.Topic)
		default:
		}
		return got
	}

	if got := collect(subAll, 3); len(got) != 3 {
		t.Fatalf("subAll got %v", got)
	}
	if got := collect(subChat, 2); got[0] != "chat.message.created" || got[1] != "chat.room.joined" {
		t.Fatalf("subChat got %v", got)
	}
	if got := collect(subMsg, 1); got[0] != "chat.message.created" {
		t.Fatalf("subMsg got %v", got)
	}
}

func TestMultiTenantIsolation(t *testing.T) {
	bus := events.NewBus()
	defer bus.Close()

	ctxA := tenantCtx(t, "tenant-a")
	ctxB := tenantCtx(t, "tenant-b")

	subA, err := bus.Subscribe(ctxA, "*")
	if err != nil {
		t.Fatalf("Subscribe A: %v", err)
	}
	defer subA.Close()

	subB, err := bus.Subscribe(ctxB, "*")
	if err != nil {
		t.Fatalf("Subscribe B: %v", err)
	}
	defer subB.Close()

	evA, err := bus.Publish(ctxA, "orders.created", map[string]string{"owner": "a"})
	if err != nil {
		t.Fatalf("Publish A: %v", err)
	}
	evB, err := bus.Publish(ctxB, "orders.created", map[string]string{"owner": "b"})
	if err != nil {
		t.Fatalf("Publish B: %v", err)
	}

	gotA := <-subA.Events()
	if gotA.TenantID != "tenant-a" || gotA.ID != evA.ID {
		t.Fatalf("tenant-a received wrong event: %+v", gotA)
	}
	select {
	case leak := <-subA.Events():
		t.Fatalf("tenant-a received leaked event: %+v", leak)
	default:
	}

	gotB := <-subB.Events()
	if gotB.TenantID != "tenant-b" || gotB.ID != evB.ID {
		t.Fatalf("tenant-b received wrong event: %+v", gotB)
	}

	// Replay must also be strictly isolated by tenant.
	replayed, err := bus.Replay(ctxB, "*", evA.ID)
	if err != nil {
		t.Fatalf("Replay B with A's ID: %v", err)
	}
	if len(replayed) != 0 {
		t.Fatalf("expected 0 replayed events across tenants, got %d", len(replayed))
	}
}

func TestFailClosedWithoutTenant(t *testing.T) {
	bus := events.NewBus()
	defer bus.Close()

	noTenant := context.Background()

	if _, err := bus.Publish(noTenant, "chat.message", "hi"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("Publish without tenant: got %v, want ErrMissingTenant", err)
	}
	if _, err := bus.Subscribe(noTenant, "*"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("Subscribe without tenant: got %v, want ErrMissingTenant", err)
	}
	if _, err := bus.Replay(noTenant, "*", "evt-1"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("Replay without tenant: got %v, want ErrMissingTenant", err)
	}

	// SSEHandler default 403 Forbidden.
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/events", nil)
	events.SSEHandler(bus, "*").ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("SSEHandler without tenant: got %d, want 403", rec.Code)
	}

	// SSEHandler configured for 401 Unauthorized.
	rec401 := httptest.NewRecorder()
	events.SSEHandler(bus, "*", events.WithUnauthorizedStatus(http.StatusUnauthorized)).ServeHTTP(rec401, req)
	if rec401.Code != http.StatusUnauthorized {
		t.Fatalf("SSEHandler without tenant (401): got %d, want 401", rec401.Code)
	}
}

func TestReplayWithLastEventID(t *testing.T) {
	bus := events.NewBus(events.WithReplaySize(4))
	defer bus.Close()

	ctx := tenantCtx(t, "acme")
	var ids []string
	topics := []string{"chat.a", "chat.b", "billing.c", "chat.d", "chat.e"}
	for _, topic := range topics {
		ev, err := bus.Publish(ctx, topic, map[string]string{"topic": topic})
		if err != nil {
			t.Fatalf("Publish(%q): %v", topic, err)
		}
		ids = append(ids, ev.ID)
	}

	// Ring size is 4, so ids[0] ("chat.a") was evicted; ids[1]..ids[4] remain.
	sub, err := bus.Subscribe(ctx, "chat.*", events.WithLastEventID(ids[1]))
	if err != nil {
		t.Fatalf("Subscribe with Last-Event-ID: %v", err)
	}
	defer sub.Close()

	// Expect only "chat.d" and "chat.e" (skipping "billing.c").
	wantTopics := []string{"chat.d", "chat.e"}
	for _, want := range wantTopics {
		select {
		case ev := <-sub.Events():
			if ev.Topic != want {
				t.Fatalf("replayed topic = %q, want %q", ev.Topic, want)
			}
		case <-time.After(time.Second):
			t.Fatalf("timed out waiting for replayed topic %q", want)
		}
	}

	// Evicted ID yields no replay.
	evicted, err := bus.Replay(ctx, "*", ids[0])
	if err != nil {
		t.Fatalf("Replay evicted: %v", err)
	}
	if len(evicted) != 0 {
		t.Fatalf("expected 0 events for evicted ID, got %d", len(evicted))
	}
}

func TestSSEHandlerRecorderReplayAndCancel(t *testing.T) {
	bus := events.NewBus()
	defer bus.Close()

	ctx := tenantCtx(t, "acme")
	ev1, err := bus.Publish(ctx, "chat.message", map[string]string{"n": "1"}, events.WithEventType("msg"))
	if err != nil {
		t.Fatalf("Publish 1: %v", err)
	}
	ev2, err := bus.Publish(ctx, "chat.message", map[string]string{"n": "2"}, events.WithEventType("msg"))
	if err != nil {
		t.Fatalf("Publish 2: %v", err)
	}

	reqCtx, cancel := context.WithCancel(ctx)
	req := httptest.NewRequest(http.MethodGet, "/events", nil).WithContext(reqCtx)
	req.Header.Set("Last-Event-ID", ev1.ID)

	rec := httptest.NewRecorder()
	done := make(chan struct{})
	go func() {
		defer close(done)
		events.SSEHandler(bus, "chat.*", events.WithKeepAlive(0), events.WithRetry(2*time.Second)).ServeHTTP(rec, req)
	}()

	// Give handler a moment to flush the replayed event, then cancel.
	time.Sleep(30 * time.Millisecond)
	cancel()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("SSEHandler did not exit after context cancellation")
	}

	if ct := rec.Header().Get("Content-Type"); ct != "text/event-stream" {
		t.Fatalf("Content-Type = %q, want text/event-stream", ct)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "retry: 2000\n\n") {
		t.Fatalf("missing retry directive in body: %q", body)
	}
	if !strings.Contains(body, "id: "+ev2.ID+"\n") {
		t.Fatalf("missing replayed event ID %s in body: %q", ev2.ID, body)
	}
	if !strings.Contains(body, "event: msg\n") {
		t.Fatalf("missing event name in body: %q", body)
	}
}

func TestSSEHandlerServerLiveAndKeepAlive(t *testing.T) {
	bus := events.NewBus()
	defer bus.Close()

	// Inject tenant via middleware on httptest.NewServer.
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, err := tenant.WithTenant(r.Context(), "acme")
		if err != nil {
			http.Error(w, err.Error(), http.StatusForbidden)
			return
		}
		events.SSEHandler(bus, "chat.*", events.WithKeepAlive(25*time.Millisecond)).ServeHTTP(w, r.WithContext(ctx))
	})

	srv := httptest.NewServer(handler)
	defer srv.Close()

	reqCtx, cancel := context.WithCancel(context.Background())
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, srv.URL, nil)
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}

	resp, err := srv.Client().Do(req)
	if err != nil {
		t.Fatalf("Do: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "text/event-stream" {
		t.Fatalf("Content-Type = %q, want text/event-stream", ct)
	}

	// Publish a live event after connection is established.
	ctx := tenantCtx(t, "acme")
	ev, err := bus.Publish(ctx, "chat.message", map[string]string{"hello": "world"})
	if err != nil {
		t.Fatalf("Publish: %v", err)
	}

	scanner := bufio.NewScanner(resp.Body)
	var sawEvent, sawKeepAlive bool
	deadline := time.After(2 * time.Second)

	lines := make(chan string, 32)
	go func() {
		for scanner.Scan() {
			lines <- scanner.Text()
		}
		close(lines)
	}()

	for !(sawEvent && sawKeepAlive) {
		select {
		case line, ok := <-lines:
			if !ok {
				t.Fatalf("stream closed early; sawEvent=%v sawKeepAlive=%v", sawEvent, sawKeepAlive)
			}
			if line == "id: "+ev.ID {
				sawEvent = true
			}
			if line == ": keepalive" {
				sawKeepAlive = true
			}
		case <-deadline:
			t.Fatalf("timed out waiting for SSE frames; sawEvent=%v sawKeepAlive=%v", sawEvent, sawKeepAlive)
		}
	}

	cancel()
}

func TestSlowConsumerDoesNotBlockPublisher(t *testing.T) {
	bus := events.NewBus()
	defer bus.Close()

	ctx := tenantCtx(t, "acme")
	sub, err := bus.Subscribe(ctx, "*", events.WithBufferSize(2))
	if err != nil {
		t.Fatalf("Subscribe: %v", err)
	}
	defer sub.Close()

	const total = 20
	for i := range total {
		if _, err := bus.Publish(ctx, "metrics.tick", map[string]int{"i": i}); err != nil {
			t.Fatalf("Publish %d: %v", i, err)
		}
	}

	if got := sub.Dropped(); got != total-2 {
		t.Fatalf("sub.Dropped() = %d, want %d", got, total-2)
	}
	if got := bus.Dropped(); got != total-2 {
		t.Fatalf("bus.Dropped() = %d, want %d", got, total-2)
	}
}

func TestConcurrencyRace(t *testing.T) {
	bus := events.NewBus(events.WithReplaySize(32), events.WithDefaultBufferSize(8))

	var wg sync.WaitGroup
	tenants := []string{"t1", "t2", "t3"}

	for _, tid := range tenants {
		ctx := tenantCtx(t, tid)

		// Concurrent publishers.
		for p := range 4 {
			wg.Add(1)
			go func(p int) {
				defer wg.Done()
				for i := range 25 {
					topic := fmt.Sprintf("chat.room%d.msg", p)
					_, _ = bus.Publish(ctx, topic, map[string]int{"i": i})
				}
			}(p)
		}

		// Concurrent subscribers & unsubscribes.
		for s := range 4 {
			wg.Add(1)
			go func(s int) {
				defer wg.Done()
				subCtx, cancel := context.WithCancel(ctx)
				sub, err := bus.Subscribe(subCtx, "chat.*")
				if err != nil {
					cancel()
					return
				}
				for range 5 {
					select {
					case <-sub.Events():
					case <-time.After(5 * time.Millisecond):
					}
				}
				cancel()
				sub.Close()
			}(s)
		}
	}

	wg.Wait()
	bus.Close()

	// Operations after Close must return ErrBusClosed.
	ctx := tenantCtx(t, "t1")
	if _, err := bus.Publish(ctx, "chat.msg", nil); !errors.Is(err, events.ErrBusClosed) {
		t.Fatalf("Publish after Close: got %v, want ErrBusClosed", err)
	}
	if _, err := bus.Subscribe(ctx, "*"); !errors.Is(err, events.ErrBusClosed) {
		t.Fatalf("Subscribe after Close: got %v, want ErrBusClosed", err)
	}
}
