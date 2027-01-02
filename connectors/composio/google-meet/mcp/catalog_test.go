package meetmcp_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	meet "github.com/promovaweb/go-sdk/connectors/composio/google-meet"
	meetmcp "github.com/promovaweb/go-sdk/connectors/composio/google-meet/mcp"
)

// TestOperationCatalogExhaustiveAndContract verifies by reflection that every
// exported API and helper method on *meet.Client appears in
// OperationCatalog(), confirms member management is excluded with objective
// reasons, and runs mcptest.AssertCatalogContract against real fake-server routes.
func TestOperationCatalogExhaustiveAndContract(t *testing.T) {
	t.Parallel()

	ctxType := reflect.TypeOf((*context.Context)(nil)).Elem()
	clientType := reflect.TypeOf((*meet.Client)(nil))
	var discovered []string
	for m := range clientType.NumMethod() {
		method := clientType.Method(m)
		if !method.IsExported() {
			continue
		}
		if method.Type.NumIn() < 2 || !method.Type.In(1).Implements(ctxType) {
			continue
		}
		discovered = append(discovered, "Client."+method.Name)
	}
	if len(discovered) != 31 {
		t.Fatalf("expected 31 exported *meet.Client API/helper methods, discovered %d", len(discovered))
	}

	rawCat := meetmcp.OperationCatalog()
	excludedByMethod := make(map[string]string)
	entries := make([]mcptest.CatalogEntry, 0, len(rawCat))
	for _, e := range rawCat {
		if e.Status == meetmcp.StatusExcluded {
			excludedByMethod[e.SDKMethod] = e.Reason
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

	for _, mustExclude := range []string{
		"Client.CreateMember",
		"Client.UpdateMember",
		"Client.DeleteMember",
		"Client.BatchUpdateMembers",
		"Client.GetMember",
		"Client.ListMembers",
	} {
		if reason := excludedByMethod[mustExclude]; reason == "" {
			t.Fatalf("expected %s to be excluded with an objective reason", mustExclude)
		}
	}

	rec := &mcptest.RequestRecorder{}
	inner := newFakeMeetServer()
	defer inner.Close()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec.Record(r.Method, r.URL.Path)
		inner.handle(w, r)
	}))
	defer ts.Close()

	reg := meetmcp.NewAccountRegistry(meetmcp.WithCustomHosts())
	if err := reg.Register("local", meetmcp.Account{
		Alias:              "trabalho",
		Label:              "Meet Trabalho",
		APIKey:             composio.NewSecret("ak_local_test"),
		UserID:             "user_alice",
		ConnectedAccountID: "ca_alice_meet",
		BaseURL:            ts.URL,
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}

	srv, err := meetmcp.NewServer(
		reg,
		[]sdkmcp.Option{
			sdkmcp.AllowWrite(),
			sdkmcp.AllowDelete(),
			sdkmcp.WithAllGroups(),
			sdkmcp.WithGroups(meetmcp.GroupSpacesWrite, meetmcp.GroupConferenceControl),
		},
		meetmcp.WithSpacesWrite(),
		meetmcp.WithConferenceControl(),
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
		"Client.ListConferenceRecords":   {Arguments: map[string]any{}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLEMEET_LIST_CONFERENCE_RECORDS"},
		"Client.GetConferenceRecord":     {Arguments: map[string]any{"conference_record_id": "conferenceRecords/conf-100"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLEMEET_GET_CONFERENCE_RECORD_BY_NAME"},
		"Client.GetSpace":                {Arguments: map[string]any{"space_name": "spaces/spc-100"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLEMEET_GET_MEET"},
		"Client.ListParticipants":        {Arguments: map[string]any{"conference_record_id": "conferenceRecords/conf-100"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLEMEET_LIST_PARTICIPANTS"},
		"Client.ListParticipantSessions": {Arguments: map[string]any{"conference_record_id": "conferenceRecords/conf-100", "participant_id": "p-1"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLEMEET_LIST_PARTICIPANT_SESSIONS"},
		"Client.ListTranscripts":         {Arguments: map[string]any{"conference_record_id": "conferenceRecords/conf-100"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLEMEET_GET_TRANSCRIPTS_BY_CONFERENCE_RECORD_ID"},
		"Client.ListTranscriptEntries":   {Arguments: map[string]any{"conference_record_id": "conferenceRecords/conf-100", "transcript_id": "tr-1"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLEMEET_LIST_TRANSCRIPT_ENTRIES"},
		"Client.ListRecordings":          {Arguments: map[string]any{"conference_record_id": "conferenceRecords/conf-100"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLEMEET_LIST_RECORDINGS"},
		"Client.ListSmartNotes":          {Arguments: map[string]any{"conference_record_id": "conferenceRecords/conf-100"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLEMEET_LIST_SMART_NOTES"},
		"Client.CreateSpace":             {Arguments: map[string]any{"access_type": "TRUSTED"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLEMEET_CREATE_MEET", Confirmed: true},
		"Client.UpdateSpace":             {Arguments: map[string]any{"space_name": "spaces/spc-100", "moderation": "OFF"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLEMEET_UPDATE_SPACE", Confirmed: true},
		"Client.EndActiveConference":     {Arguments: map[string]any{"space_name": "spaces/spc-100"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLEMEET_END_ACTIVE_CONFERENCE", Confirmed: true},
	}

	mcptest.AssertCatalogContract(ctx, t, h, mcptest.CatalogConfig{
		Discovered:       discovered,
		Catalog:          entries,
		Probes:           probes,
		ResetRequests:    rec.Reset,
		RecordedRequests: rec.Requests,
	})
}
