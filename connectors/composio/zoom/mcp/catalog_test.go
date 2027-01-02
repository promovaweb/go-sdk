package zoommcp

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	zoom "github.com/promovaweb/go-sdk/connectors/composio/zoom"
)

// TestOperationCatalogExhaustiveAndContract verifies R9 and R10: every
// exported method on *zoom.Client is classified in OperationCatalog with
// objective exclusion reasons and passes mcptest.AssertCatalogContract.
func TestOperationCatalogExhaustiveAndContract(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	clientType := reflect.TypeOf((*zoom.Client)(nil))
	var discovered []string
	exported := make(map[string]bool, clientType.NumMethod())
	for i := range clientType.NumMethod() {
		name := "Client." + clientType.Method(i).Name
		discovered = append(discovered, name)
		exported[name] = true
	}

	rawCat := OperationCatalog()
	seen := make(map[string]bool, len(rawCat))
	entries := make([]mcptest.CatalogEntry, 0, len(rawCat))
	for _, e := range rawCat {
		if !exported[e.SDKMethod] {
			t.Errorf("catalog references unknown method %q", e.SDKMethod)
		}
		if seen[e.SDKMethod] {
			t.Errorf("duplicate catalog entry for %q", e.SDKMethod)
		}
		seen[e.SDKMethod] = true
		if e.Status == StatusExcluded {
			if strings.TrimSpace(e.Reason) == "" {
				t.Errorf("excluded method %q missing Reason", e.SDKMethod)
			}
			entries = append(entries, mcptest.CatalogEntry{
				Operation:      e.SDKMethod,
				ExcludedReason: e.Reason,
			})
			continue
		}
		entries = append(entries, mcptest.CatalogEntry{
			Operation: e.SDKMethod,
			Group:     e.Group,
			Tool:      e.ToolName,
		})
	}
	for method := range exported {
		if !seen[method] {
			t.Errorf("exported *zoom.Client method %q missing from OperationCatalog()", method)
		}
	}

	rec := &mcptest.RequestRecorder{}
	inner := newFakeComposioZoom(t)
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec.Record(r.Method, r.URL.Path)
		inner.handle(w, r)
	}))
	t.Cleanup(ts.Close)

	reg := NewAccountRegistry(WithCustomHosts())
	if err := reg.Register("local", Account{
		Alias:              "trabalho",
		Label:              "Zoom Equipe",
		APIKey:             composio.NewSecret("cmp_test_key_123456"),
		UserID:             "usr_alice",
		ConnectedAccountID: "ca_zoom_1",
		BaseURL:            ts.URL,
		HTTPClient:         ts.Client(),
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}

	srv, err := NewServer(
		reg,
		[]sdkmcp.Option{
			sdkmcp.AllowWrite(),
			sdkmcp.AllowDelete(),
			sdkmcp.WithAllGroups(),
			sdkmcp.WithGroups(GroupWrite, GroupMeetings, GroupCancel, GroupDeleteRecordings),
		},
		WithCreateMeeting(),
		WithCancelMeeting(),
		WithDeleteRecordings(),
	)
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	h, err := mcptest.NewHarness(ctx, srv)
	if err != nil {
		t.Fatalf("NewHarness: %v", err)
	}
	t.Cleanup(func() { _ = h.Close() })

	probes := map[string]mcptest.RouteProbe{
		"Client.GetUser":                    {Arguments: map[string]any{}, Method: "POST", PathContains: "/api/v3.1/tools/execute/ZOOM_GET_USER"},
		"Client.ListMeetings":               {Arguments: map[string]any{}, Method: "POST", PathContains: "/api/v3.1/tools/execute/ZOOM_LIST_MEETINGS"},
		"Client.GetMeeting":                 {Arguments: map[string]any{"meeting_id": "98765432101"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/ZOOM_GET_A_MEETING"},
		"Client.ListAllRecordings":          {Arguments: map[string]any{}, Method: "POST", PathContains: "/api/v3.1/tools/execute/ZOOM_LIST_ALL_RECORDINGS"},
		"Client.GetMeetingRecordings":       {Arguments: map[string]any{"meeting_id": "98765432101"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/ZOOM_GET_MEETING_RECORDINGS"},
		"Client.GetMeetingSummary":          {Arguments: map[string]any{"meeting_id": "98765432101"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/ZOOM_GET_A_MEETING_SUMMARY"},
		"Client.GetMeetingTranscript":       {Arguments: map[string]any{"meeting_id": "98765432101"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/ZOOM_GET_MEETING_TRANSCRIPT"},
		"Client.GetPastMeetingParticipants": {Arguments: map[string]any{"meeting_id": "98765432101"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/ZOOM_GET_PAST_MEETING_PARTICIPANTS"},
		"Client.ListMeetingRegistrants":     {Arguments: map[string]any{"meeting_id": "98765432101"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/ZOOM_LIST_MEETING_REGISTRANTS"},
		"Client.UpdateMeeting":              {Arguments: map[string]any{"meeting_id": "98765432101", "topic": "Updated Weekly Sync"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/ZOOM_UPDATE_A_MEETING", Confirmed: true},
		"Client.AddMeetingRegistrant":       {Arguments: map[string]any{"meeting_id": "98765432101", "email": "guest@example.com", "first_name": "Guest", "last_name": "User"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/ZOOM_ADD_A_MEETING_REGISTRANT", Confirmed: true},
		"Client.CreateMeeting":              {Arguments: map[string]any{"topic": "Architecture Review", "start_time": "2027-01-10T14:00:00Z", "timezone": "UTC", "duration": 30}, Method: "POST", PathContains: "/api/v3.1/tools/execute/ZOOM_CREATE_A_MEETING", Confirmed: true},
		"Client.DeleteMeeting":              {Arguments: map[string]any{"meeting_id": "98765432101"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/ZOOM_DELETE_A_MEETING", Confirmed: true},
		"Client.DeleteMeetingRecordings":    {Arguments: map[string]any{"meeting_id": "98765432101"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/ZOOM_DELETE_MEETING_RECORDINGS", Confirmed: true},
	}

	mcptest.AssertCatalogContract(ctx, t, h, mcptest.CatalogConfig{
		Discovered:       discovered,
		Catalog:          entries,
		Probes:           probes,
		ResetRequests:    rec.Reset,
		RecordedRequests: rec.Requests,
	})
}
