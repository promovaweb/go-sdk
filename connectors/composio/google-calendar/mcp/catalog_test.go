package calendarmcp_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	calendar "github.com/promovaweb/go-sdk/connectors/composio/google-calendar"
	calendarmcp "github.com/promovaweb/go-sdk/connectors/composio/google-calendar/mcp"
)

// TestOperationCatalogExhaustiveAndContract verifies by reflection that every
// exported context-taking method on *calendar.Client is classified in
// OperationCatalog(), confirms destructive calendar operations and ACL/watch
// endpoints are excluded with objective reasons, and runs
// mcptest.AssertCatalogContract.
func TestOperationCatalogExhaustiveAndContract(t *testing.T) {
	t.Parallel()

	ctxType := reflect.TypeOf((*context.Context)(nil)).Elem()
	clientType := reflect.TypeOf((*calendar.Client)(nil))

	var discovered []string
	for m := range clientType.NumMethod() {
		method := clientType.Method(m)
		if !method.IsExported() {
			continue
		}
		if method.Type.NumIn() < 2 || !method.Type.In(1).Implements(ctxType) {
			continue
		}
		discovered = append(discovered, method.Name)
	}
	if len(discovered) != 54 {
		t.Fatalf("expected 54 exported *calendar.Client context methods, discovered %d", len(discovered))
	}

	rawCat := calendarmcp.OperationCatalog()
	excludedByMethod := make(map[string]string)
	entries := make([]mcptest.CatalogEntry, 0, len(rawCat))
	for _, e := range rawCat {
		if e.ExcludedReason != "" {
			excludedByMethod[e.Method] = e.ExcludedReason
			entries = append(entries, mcptest.CatalogEntry{
				Operation:      e.Method,
				ExcludedReason: e.ExcludedReason,
			})
			continue
		}
		entries = append(entries, mcptest.CatalogEntry{
			Operation: e.Method,
			Group:     e.Group,
			Tool:      e.Tool,
		})
	}

	for _, mustExclude := range []string{
		"DeleteCalendar",
		"ClearCalendar",
		"InsertACL",
		"DeleteACL",
		"WatchEvents",
		"StopChannel",
	} {
		if reason := excludedByMethod[mustExclude]; reason == "" {
			t.Fatalf("expected %s to be excluded with an objective reason", mustExclude)
		}
	}

	rec := &mcptest.RequestRecorder{}
	inner := newFakeCalendarServer()
	defer inner.Close()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec.Record(r.Method, r.URL.Path)
		inner.handle(w, r)
	}))
	defer ts.Close()

	reg := calendarmcp.NewAccountRegistry(calendarmcp.WithCustomHosts())
	if err := reg.Register("local", calendarmcp.Account{
		Alias:              "trabalho",
		Label:              "Agenda Trabalho",
		APIKey:             composio.NewSecret("ak_local_test"),
		UserID:             "user_alice",
		ConnectedAccountID: "ca_alice_gcal",
		BaseURL:            ts.URL,
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}

	srv, err := calendarmcp.NewServer(
		reg,
		[]sdkmcp.Option{
			sdkmcp.AllowWrite(),
			sdkmcp.AllowDelete(),
			sdkmcp.WithAllGroups(),
			sdkmcp.WithGroups("events_write"),
		},
		calendarmcp.WithClock(fixedClock),
		calendarmcp.WithEventWrite(),
	)
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}

	ctx := context.Background()
	h, err := mcptest.NewHarness(ctx, srv)
	if err != nil {
		t.Fatalf("NewHarness: %v", err)
	}
	defer func() { _ = h.Close() }()

	probes := map[string]mcptest.RouteProbe{
		"ListCalendars":      {Arguments: map[string]any{}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLECALENDAR_LIST_CALENDARS"},
		"ListEvents":         {Arguments: map[string]any{}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLECALENDAR_EVENTS_LIST"},
		"FindEvent":          {Arguments: map[string]any{"query": "Alinhamento"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLECALENDAR_FIND_EVENT"},
		"GetEvent":           {Arguments: map[string]any{"event_id": "evt_1"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLECALENDAR_EVENTS_GET"},
		"FindFreeSlots":      {Arguments: map[string]any{"start_date": "2027-01-04", "end_date": "2027-01-04"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLECALENDAR_FIND_FREE_SLOTS"},
		"ListEventInstances": {Arguments: map[string]any{"event_id": "evt_rec"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLECALENDAR_EVENTS_INSTANCES"},
		"CreateEvent": {
			Arguments: map[string]any{
				"summary":    "Nova Reunião",
				"start_time": "2027-01-04T16:00:00-03:00",
				"end_time":   "2027-01-04T17:00:00-03:00",
			},
			Method:       "POST",
			PathContains: "/api/v3.1/tools/execute/GOOGLECALENDAR_CREATE_EVENT",
			Confirmed:    true,
		},
		"PatchEvent": {
			Arguments: map[string]any{
				"event_id": "evt_1",
				"summary":  "Alinhamento Atualizado",
			},
			Method:       "POST",
			PathContains: "/api/v3.1/tools/execute/GOOGLECALENDAR_PATCH_EVENT",
			Confirmed:    true,
		},
		"DeleteEvent": {
			Arguments: map[string]any{
				"event_id": "evt_1",
			},
			Method:       "POST",
			PathContains: "/api/v3.1/tools/execute/GOOGLECALENDAR_DELETE_EVENT",
			Confirmed:    true,
		},
	}

	mcptest.AssertCatalogContract(ctx, t, h, mcptest.CatalogConfig{
		Discovered:       discovered,
		Catalog:          entries,
		Probes:           probes,
		ResetRequests:    rec.Reset,
		RecordedRequests: rec.Requests,
	})
}
