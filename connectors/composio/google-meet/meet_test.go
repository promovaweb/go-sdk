package meet

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
	"github.com/promovaweb/go-sdk/connectors/composio/composiotest"
)

// newTestClient constructs a Google Meet client backed by srv.
func newTestClient(t *testing.T, srv *composiotest.Server, opts ...Option) *Client {
	t.Helper()
	c, err := NewClient(srv.Client(), opts...)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	return c
}

// boolPtr returns a pointer to v.
func boolPtr(v bool) *bool { return &v }

// int64Ptr returns a pointer to v.
func int64Ptr(v int64) *int64 { return &v }

// TestNewClientAndOptions verifies constructor and option validation.
func TestNewClientAndOptions(t *testing.T) {
	t.Parallel()

	if _, err := NewClient(nil); err == nil {
		t.Fatal("expected error for nil base client")
	}

	srv := composiotest.NewServer(t)
	base := srv.Client()

	if _, err := NewClient(base, nil); err == nil {
		t.Fatal("expected error for nil option")
	}
	if _, err := NewClient(base, WithVersion("   ")); err == nil {
		t.Fatal("expected error for empty version")
	}
	if _, err := NewClient(base, WithConnectedAccountID("  ")); err == nil {
		t.Fatal("expected error for empty connected account id")
	}
	if _, err := NewClient(base, WithUserID("  ")); err == nil {
		t.Fatal("expected error for empty user id")
	}

	c, err := NewClient(
		base,
		WithVersion(" 20261201_00 "),
		WithConnectedAccountID(" ca_123 "),
		WithUserID(" usr_456 "),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	if c.Version() != "20261201_00" {
		t.Fatalf("Version() = %q, want 20261201_00", c.Version())
	}
	if c.connectedAccountID != "ca_123" || c.userID != "usr_456" {
		t.Fatalf("unexpected defaults: ca=%q user=%q", c.connectedAccountID, c.userID)
	}
}

// TestNewClientFromEnv verifies environment variable configuration and overrides.
func TestNewClientFromEnv(t *testing.T) {
	t.Setenv("COMPOSIO_API_KEY", "")
	if _, err := NewClientFromEnv(); err == nil {
		t.Fatal("expected error when COMPOSIO_API_KEY is missing")
	}

	srv := composiotest.NewServer(t)
	t.Setenv("COMPOSIO_API_KEY", "env-key")
	t.Setenv("COMPOSIO_BASE_URL", srv.URL())
	t.Setenv(envConnectedAccountID, "ca_env")
	t.Setenv(envUserID, "user_env")
	t.Setenv(envVersion, "20261202_00")

	c, err := NewClientFromEnv()
	if err != nil {
		t.Fatalf("NewClientFromEnv: %v", err)
	}
	if c.connectedAccountID != "ca_env" || c.userID != "user_env" || c.Version() != "20261202_00" {
		t.Fatalf("unexpected env client: %+v", c)
	}

	c2, err := NewClientFromEnv(WithVersion("20261203_00"))
	if err != nil {
		t.Fatalf("NewClientFromEnv override: %v", err)
	}
	if c2.Version() != "20261203_00" {
		t.Fatalf("Version() = %q, want override", c2.Version())
	}
}

// TestToolResultDecodeAndExecuteErrors covers ToolResult.Decode and marshal errors.
func TestToolResultDecodeAndExecuteErrors(t *testing.T) {
	t.Parallel()

	var dst map[string]string
	if err := (ToolResult{}).Decode(&dst); err == nil {
		t.Fatal("expected error on empty ToolResult")
	}

	if err := (ToolResult{Data: json.RawMessage(`{"a":"b"}`)}).Decode(&dst); err != nil || dst["a"] != "b" {
		t.Fatalf("Decode object failed: err=%v dst=%v", err, dst)
	}

	// JSON serialized inside a JSON string.
	if err := (ToolResult{Data: json.RawMessage(`"{\"a\":\"quoted\"}"`)}).Decode(&dst); err != nil || dst["a"] != "quoted" {
		t.Fatalf("Decode quoted JSON failed: err=%v dst=%v", err, dst)
	}

	// Non-JSON string falls through to raw string.
	var s string
	if err := (ToolResult{Data: json.RawMessage(`"plain"`)}).Decode(&s); err != nil || s != "plain" {
		t.Fatalf("Decode plain string failed: err=%v s=%q", err, s)
	}

	srv := composiotest.NewServer(t)
	c := newTestClient(t, srv)
	if _, _, err := c.execute(context.Background(), SlugGetSpace, make(chan int)); err == nil {
		t.Fatal("expected marshal error")
	}
}

// TestProviderErrorAndClassification covers ProviderError formatting and error classification.
func TestProviderErrorAndClassification(t *testing.T) {
	t.Parallel()

	var nilErr *ProviderError
	if nilErr.Unwrap() != nil {
		t.Fatal("expected nil Unwrap for nil ProviderError")
	}

	baseErr := &composio.ToolExecutionError{
		ToolSlug: SlugGetSpace,
		LogID:    "log_1",
		Message:  "forbidden",
	}
	pe := &ProviderError{
		ToolSlug: SlugGetSpace,
		LogID:    "log_1",
		Message:  "forbidden\nnext\tline\x7f",
		Code:     "PERMISSION_DENIED",
		Status:   403,
		Err:      baseErr,
	}
	if !errors.Is(pe, ErrProviderAPI) || !errors.Is(pe, composio.ErrProviderError) {
		t.Fatal("ProviderError should match ErrProviderAPI and composio.ErrProviderError")
	}
	if !errors.Is(pe.Unwrap(), baseErr) {
		t.Fatal("Unwrap did not return baseErr")
	}
	msg := pe.Error()
	if strings.ContainsAny(msg, "\n\t\x7f") {
		t.Fatalf("Error() leaked control chars: %q", msg)
	}
	if !strings.Contains(msg, "PERMISSION_DENIED") || !strings.Contains(msg, "(log_id=log_1)") {
		t.Fatalf("unexpected Error(): %q", msg)
	}

	// No slug, status instead of code, truncation with multi-byte UTF-8.
	longMsg := strings.Repeat("á", 400)
	pe2 := &ProviderError{
		Status:  429,
		Message: longMsg,
		LogID:   strings.Repeat("x", 80),
	}
	got2 := pe2.Error()
	if len(got2) > maxErrorStringBytes {
		t.Fatalf("Error() exceeded max bytes: %d > %d", len(got2), maxErrorStringBytes)
	}
	if !strings.Contains(got2, "tool failed [meet 429]") {
		t.Fatalf("unexpected status formatting: %q", got2)
	}

	// Non-ToolExecutionError passes through unchanged.
	plain := errors.New("network boom")
	if !errors.Is(classifyError(plain), plain) {
		t.Fatal("expected plain error unchanged")
	}

	// Composio platform hint passes through unchanged.
	compErr := &composio.ToolExecutionError{
		ToolSlug: SlugGetSpace,
		Message:  "Invalid connected account",
	}
	if !errors.Is(classifyError(compErr), compErr) {
		t.Fatal("expected composio platform error unchanged")
	}

	// ToolExecutionError without provider indicators passes through unchanged.
	genericToolErr := &composio.ToolExecutionError{
		ToolSlug: SlugGetSpace,
		Message:  "unexpected failure",
	}
	if !errors.Is(classifyError(genericToolErr), genericToolErr) {
		t.Fatal("expected generic tool error unchanged")
	}

	// Provider error via nested error.code + error.status.
	nested := &composio.ToolExecutionError{
		ToolSlug: SlugGetSpace,
		LogID:    "log_nested",
		Message:  "permission denied",
		Data:     json.RawMessage(`{"error":{"code":403,"status":"PERMISSION_DENIED"}}`),
	}
	var gotPE *ProviderError
	if !errors.As(classifyError(nested), &gotPE) || gotPE.Status != 403 || gotPE.Code != "403" {
		t.Fatalf("expected ProviderError 403, got %+v", gotPE)
	}

	// Provider error via error.status only (code null).
	statusOnly := &composio.ToolExecutionError{
		ToolSlug: SlugGetSpace,
		Message:  "quota exceeded",
		Data:     json.RawMessage(`{"code":null,"error":{"status":"RESOURCE_EXHAUSTED"}}`),
	}
	if !errors.As(classifyError(statusOnly), &gotPE) || gotPE.Code != "RESOURCE_EXHAUSTED" {
		t.Fatalf("expected RESOURCE_EXHAUSTED, got %+v", gotPE)
	}

	// Provider error via status_code + ProviderCode fallback.
	scFallback := &composio.ToolExecutionError{
		ToolSlug:       SlugGetSpace,
		Message:        "not found",
		ProviderCode:   "NOT_FOUND",
		ProviderStatus: 404,
		Data:           json.RawMessage(`{"status_code":404}`),
	}
	if !errors.As(classifyError(scFallback), &gotPE) || gotPE.Status != 404 || gotPE.Code != "NOT_FOUND" {
		t.Fatalf("expected 404 NOT_FOUND, got %+v", gotPE)
	}

	// Provider error via ProviderStatus only.
	psFallback := &composio.ToolExecutionError{
		ToolSlug:       SlugGetSpace,
		Message:        "rate limit",
		ProviderStatus: 429,
	}
	if !errors.As(classifyError(psFallback), &gotPE) || gotPE.Status != 429 {
		t.Fatalf("expected 429, got %+v", gotPE)
	}

	// parseJSONScalar with quoted string.
	if got := parseJSONScalar(json.RawMessage(`"QUOTA"`)); got != "QUOTA" {
		t.Fatalf("parseJSONScalar = %q, want QUOTA", got)
	}
	// sanitizeErrorText with repeated spaces.
	if got := sanitizeErrorText("  a   b \n c  "); got != "a b c" {
		t.Fatalf("sanitizeErrorText = %q", got)
	}
	// truncateUTF8 when string fits and when cutting mid-rune.
	if got := truncateUTF8("abc", 10); got != "abc" {
		t.Fatalf("truncateUTF8 short = %q", got)
	}
	if got := truncateUTF8("áá", 3); got != "á" {
		t.Fatalf("truncateUTF8 mid-rune = %q", got)
	}
	// appendLogID ignores empty log IDs.
	if got := appendLogID(nil, "   "); len(got) != 0 {
		t.Fatalf("appendLogID blank = %v", got)
	}
	// appendRaw ignores empty payloads.
	if got := appendRaw(nil, json.RawMessage("   ")); len(got) != 0 {
		t.Fatalf("appendRaw blank = %v", got)
	}
}

// TestAllGeneratedToolsValidationAndExecution exercises all 25 generated tool methods.
func TestAllGeneratedToolsValidationAndExecution(t *testing.T) {
	t.Parallel()

	srv := composiotest.NewServer(t)
	var seenSlugs []string
	srv.HandleFunc("POST /api/v3.1/tools/execute/", func(w http.ResponseWriter, r *http.Request) {
		slug := strings.TrimPrefix(r.URL.Path, "/api/v3.1/tools/execute/")
		seenSlugs = append(seenSlugs, slug)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"successful": true,
			"log_id":     "log_" + slug,
			"data":       map[string]any{"ok": true, "slug": slug},
		})
	})

	c := newTestClient(t, srv, WithConnectedAccountID("ca_1"))
	ctx := context.Background()

	// Validation errors for every required parameter.
	if _, _, err := c.BatchUpdateMembers(ctx, BatchUpdateMembersParams{}); err == nil {
		t.Fatal("BatchUpdateMembers: expected parent required")
	}
	if _, _, err := c.BatchUpdateMembers(ctx, BatchUpdateMembersParams{Parent: "spaces/s1"}); err == nil {
		t.Fatal("BatchUpdateMembers: expected requests required")
	}
	if _, _, err := c.CreateMember(ctx, CreateMemberParams{}); err == nil {
		t.Fatal("CreateMember: expected email required")
	}
	if _, _, err := c.CreateMember(ctx, CreateMemberParams{Email: "a@b.com"}); err == nil {
		t.Fatal("CreateMember: expected parent required")
	}
	if _, _, err := c.DeleteMember(ctx, DeleteMemberParams{}); err == nil {
		t.Fatal("DeleteMember: expected name required")
	}
	if _, _, err := c.EndActiveConference(ctx, EndActiveConferenceParams{}); err == nil {
		t.Fatal("EndActiveConference: expected space_name required")
	}
	if _, _, err := c.GetConferenceRecord(ctx, GetConferenceRecordParams{}); err == nil {
		t.Fatal("GetConferenceRecord: expected name required")
	}
	if _, _, err := c.GetMember(ctx, GetMemberParams{}); err == nil {
		t.Fatal("GetMember: expected name required")
	}
	if _, _, err := c.GetParticipant(ctx, GetParticipantParams{}); err == nil {
		t.Fatal("GetParticipant: expected name required")
	}
	if _, _, err := c.GetParticipantSession(ctx, GetParticipantSessionParams{}); err == nil {
		t.Fatal("GetParticipantSession: expected name required")
	}
	if _, _, err := c.GetRecording(ctx, GetRecordingParams{}); err == nil {
		t.Fatal("GetRecording: expected name required")
	}
	if _, _, err := c.GetRecordingsByConference(ctx, GetRecordingsByConferenceParams{}); err == nil {
		t.Fatal("GetRecordingsByConference: expected conference_record_id required")
	}
	if _, _, err := c.GetSmartNote(ctx, GetSmartNoteParams{}); err == nil {
		t.Fatal("GetSmartNote: expected name required")
	}
	if _, _, err := c.GetSpace(ctx, GetSpaceParams{}); err == nil {
		t.Fatal("GetSpace: expected space_name required")
	}
	if _, _, err := c.GetTranscript(ctx, GetTranscriptParams{}); err == nil {
		t.Fatal("GetTranscript: expected name required")
	}
	if _, _, err := c.GetTranscriptEntry(ctx, GetTranscriptEntryParams{}); err == nil {
		t.Fatal("GetTranscriptEntry: expected name required")
	}
	if _, _, err := c.ListMembers(ctx, ListMembersParams{}); err == nil {
		t.Fatal("ListMembers: expected parent required")
	}
	if _, _, err := c.ListParticipantSessions(ctx, ListParticipantSessionsParams{}); err == nil {
		t.Fatal("ListParticipantSessions: expected participant_id required")
	}
	if _, _, err := c.ListParticipantSessions(ctx, ListParticipantSessionsParams{ParticipantID: "p1"}); err == nil {
		t.Fatal("ListParticipantSessions: expected conference_record_id required")
	}
	if _, _, err := c.ListParticipants(ctx, ListParticipantsParams{}); err == nil {
		t.Fatal("ListParticipants: expected parent required")
	}
	if _, _, err := c.ListRecordings(ctx, ListRecordingsParams{}); err == nil {
		t.Fatal("ListRecordings: expected parent required")
	}
	if _, _, err := c.ListSmartNotes(ctx, ListSmartNotesParams{}); err == nil {
		t.Fatal("ListSmartNotes: expected parent required")
	}
	if _, _, err := c.ListTranscriptEntries(ctx, ListTranscriptEntriesParams{}); err == nil {
		t.Fatal("ListTranscriptEntries: expected transcript_id required")
	}
	if _, _, err := c.ListTranscriptEntries(ctx, ListTranscriptEntriesParams{TranscriptID: "t1"}); err == nil {
		t.Fatal("ListTranscriptEntries: expected conference_record_id required")
	}
	if _, _, err := c.ListTranscripts(ctx, ListTranscriptsParams{}); err == nil {
		t.Fatal("ListTranscripts: expected conference_record_id required")
	}
	if _, _, err := c.UpdateMember(ctx, UpdateMemberParams{}); err == nil {
		t.Fatal("UpdateMember: expected name required")
	}
	if _, _, err := c.UpdateSpace(ctx, UpdateSpaceParams{}); err == nil {
		t.Fatal("UpdateSpace: expected name required")
	}

	// Execute all 25 tools successfully.
	calls := []func() (ToolResult, *composio.Response, error){
		func() (ToolResult, *composio.Response, error) {
			return c.BatchUpdateMembers(ctx, BatchUpdateMembersParams{Parent: "spaces/s1", Requests: []json.RawMessage{json.RawMessage(`{"member":{"name":"spaces/s1/members/m1"}}`)}})
		},
		func() (ToolResult, *composio.Response, error) {
			return c.CreateMember(ctx, CreateMemberParams{Parent: "spaces/s1", Email: "cohost@example.com", Role: "COHOST"})
		},
		func() (ToolResult, *composio.Response, error) {
			return c.CreateSpace(ctx, CreateSpaceParams{})
		},
		func() (ToolResult, *composio.Response, error) {
			return c.DeleteMember(ctx, DeleteMemberParams{Name: "spaces/s1/members/m1"})
		},
		func() (ToolResult, *composio.Response, error) {
			return c.EndActiveConference(ctx, EndActiveConferenceParams{SpaceName: "spaces/s1"})
		},
		func() (ToolResult, *composio.Response, error) {
			return c.GetConferenceRecord(ctx, GetConferenceRecordParams{Name: "conferenceRecords/c1"})
		},
		func() (ToolResult, *composio.Response, error) {
			return c.GetMember(ctx, GetMemberParams{Name: "spaces/s1/members/m1"})
		},
		func() (ToolResult, *composio.Response, error) {
			return c.GetParticipant(ctx, GetParticipantParams{Name: "conferenceRecords/c1/participants/p1"})
		},
		func() (ToolResult, *composio.Response, error) {
			return c.GetParticipantSession(ctx, GetParticipantSessionParams{Name: "conferenceRecords/c1/participants/p1/participantSessions/ps1"})
		},
		func() (ToolResult, *composio.Response, error) {
			return c.GetRecording(ctx, GetRecordingParams{Name: "conferenceRecords/c1/recordings/r1"})
		},
		func() (ToolResult, *composio.Response, error) {
			return c.GetRecordingsByConference(ctx, GetRecordingsByConferenceParams{ConferenceRecordID: "c1"})
		},
		func() (ToolResult, *composio.Response, error) {
			return c.GetSmartNote(ctx, GetSmartNoteParams{Name: "conferenceRecords/c1/smartNotes/sn1"})
		},
		func() (ToolResult, *composio.Response, error) {
			return c.GetSpace(ctx, GetSpaceParams{SpaceName: "s1"})
		},
		func() (ToolResult, *composio.Response, error) {
			return c.GetTranscript(ctx, GetTranscriptParams{Name: "conferenceRecords/c1/transcripts/t1"})
		},
		func() (ToolResult, *composio.Response, error) {
			return c.GetTranscriptEntry(ctx, GetTranscriptEntryParams{Name: "conferenceRecords/c1/transcripts/t1/entries/e1"})
		},
		func() (ToolResult, *composio.Response, error) {
			return c.ListConferenceRecords(ctx, ListConferenceRecordsParams{PageSize: int64Ptr(10)})
		},
		func() (ToolResult, *composio.Response, error) {
			return c.ListMembers(ctx, ListMembersParams{Parent: "spaces/s1"})
		},
		func() (ToolResult, *composio.Response, error) {
			return c.ListParticipantSessions(ctx, ListParticipantSessionsParams{ConferenceRecordID: "c1", ParticipantID: "p1"})
		},
		func() (ToolResult, *composio.Response, error) {
			return c.ListParticipants(ctx, ListParticipantsParams{Parent: "conferenceRecords/c1"})
		},
		func() (ToolResult, *composio.Response, error) {
			return c.ListRecordings(ctx, ListRecordingsParams{Parent: "conferenceRecords/c1"})
		},
		func() (ToolResult, *composio.Response, error) {
			return c.ListSmartNotes(ctx, ListSmartNotesParams{Parent: "conferenceRecords/c1"})
		},
		func() (ToolResult, *composio.Response, error) {
			return c.ListTranscriptEntries(ctx, ListTranscriptEntriesParams{ConferenceRecordID: "c1", TranscriptID: "t1"})
		},
		func() (ToolResult, *composio.Response, error) {
			return c.ListTranscripts(ctx, ListTranscriptsParams{ConferenceRecordID: "c1"})
		},
		func() (ToolResult, *composio.Response, error) {
			return c.UpdateMember(ctx, UpdateMemberParams{Name: "spaces/s1/members/m1", Role: "COHOST"})
		},
		func() (ToolResult, *composio.Response, error) {
			return c.UpdateSpace(ctx, UpdateSpaceParams{Name: "spaces/s1"})
		},
	}

	for i, fn := range calls {
		res, resp, err := fn()
		if err != nil {
			t.Fatalf("call %d failed: %v", i, err)
		}
		if resp == nil || res.LogID == "" {
			t.Fatalf("call %d missing resp or log_id", i)
		}
	}
	if len(seenSlugs) != 25 {
		t.Fatalf("executed %d tools, want 25", len(seenSlugs))
	}
}

// TestCreateRoomHelper covers CreateRoom options, co-hosts, and partial failure paths.
func TestCreateRoomHelper(t *testing.T) {
	ctx := context.Background()

	// Validation: empty co-host email rejected before calling API.
	srv0 := composiotest.NewServer(t)
	c0 := newTestClient(t, srv0)
	if _, err := c0.CreateRoom(ctx, CreateRoomRequest{CoHosts: []string{"  "}}); err == nil {
		t.Fatal("expected error for blank co-host email")
	}

	// Marshal error branch.
	origMarshal := jsonMarshal
	jsonMarshal = func(any) ([]byte, error) { return nil, errors.New("marshal boom") }
	_, mErr := c0.CreateRoom(ctx, CreateRoomRequest{AccessType: "OPEN"})
	jsonMarshal = origMarshal
	if mErr == nil {
		t.Fatal("expected marshal error")
	}

	// Full success with config + co-hosts.
	srv := composiotest.NewServer(t)
	var gotConfig map[string]any
	srv.HandleFunc("POST /api/v3.1/tools/execute/"+SlugCreateSpace, func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Arguments struct {
				Config map[string]any `json:"config"`
			} `json:"arguments"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		gotConfig = body.Arguments.Config
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"successful": true,
			"log_id":     "log_space",
			"data": map[string]any{
				"name":        "spaces/sp123",
				"meetingUri":  "https://meet.google.com/abc-defg-hij",
				"meetingCode": "abc-defg-hij",
				"config":      map[string]any{"accessType": "TRUSTED"},
			},
		})
	})
	srv.HandleFunc("POST /api/v3.1/tools/execute/"+SlugCreateMember, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"successful": true,
			"log_id":     "log_mem",
			"data": map[string]any{
				"name":  "spaces/sp123/members/m1",
				"email": "host@example.com",
				"role":  "COHOST",
			},
		})
	})

	c := newTestClient(t, srv)
	room, err := c.CreateRoom(ctx, CreateRoomRequest{
		AccessType:        "TRUSTED",
		EntryPointAccess:  "ALL",
		Moderation:        "ON",
		AutoRecording:     boolPtr(true),
		AutoTranscription: boolPtr(false),
		AutoSmartNotes:    boolPtr(true),
		CoHosts:           []string{"host@example.com"},
	})
	if err != nil {
		t.Fatalf("CreateRoom: %v", err)
	}
	if room.SpaceID != "sp123" || room.MeetingCode != "abc-defg-hij" || room.AccessType != "TRUSTED" {
		t.Fatalf("unexpected room: %+v", room)
	}
	if len(room.CoHostsAdded) != 1 || room.CoHostsAdded[0].Name != "spaces/sp123/members/m1" {
		t.Fatalf("unexpected co-hosts: %+v", room.CoHostsAdded)
	}
	if len(room.LogIDs) != 2 || len(room.Raws) != 2 || len(room.CoHostRaws) != 1 || !strings.Contains(string(room.Raw), "spaces/sp123") || gotConfig["moderation"] != "ON" {
		t.Fatalf("unexpected logIDs=%v raws=%d cohostRaws=%d raw=%s config=%v", room.LogIDs, len(room.Raws), len(room.CoHostRaws), string(room.Raw), gotConfig)
	}

	// API error on CreateSpace preserves LogID and Raw.
	srvErr := composiotest.NewServer(t)
	srvErr.HandleFunc("POST /api/v3.1/tools/execute/"+SlugCreateSpace, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"successful": false,
			"log_id":     "log_fail",
			"error":      "forbidden",
			"data":       map[string]any{"status": 403},
		})
	})
	resFail, err := newTestClient(t, srvErr).CreateRoom(ctx, CreateRoomRequest{})
	if !errors.Is(err, ErrProviderAPI) || resFail.LogID != "log_fail" || len(resFail.Raw) == 0 {
		t.Fatalf("expected ErrProviderAPI with LogID+Raw, got err=%v res=%+v", err, resFail)
	}

	// Unrecognized non-object response.
	srvUnrec := composiotest.NewServer(t)
	srvUnrec.HandleFunc("POST /api/v3.1/tools/execute/"+SlugCreateSpace, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"successful": true, "log_id": "log_u", "data": "not-an-object"})
	})
	if uRes, uErr := newTestClient(t, srvUnrec).CreateRoom(ctx, CreateRoomRequest{}); !errors.Is(uErr, ErrUnrecognizedResponse) || uRes.LogID != "log_u" {
		t.Fatalf("expected ErrUnrecognizedResponse, got err=%v res=%+v", uErr, uRes)
	}

	// Missing name and meetingUri -> ErrRoomResultUncertain.
	srvUncertain := composiotest.NewServer(t)
	srvUncertain.HandleFunc("POST /api/v3.1/tools/execute/"+SlugCreateSpace, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"successful": true, "log_id": "log_unc", "data": map[string]any{}})
	})
	if uRes, uErr := newTestClient(t, srvUncertain).CreateRoom(ctx, CreateRoomRequest{}); !errors.Is(uErr, ErrRoomResultUncertain) || uRes.LogID != "log_unc" {
		t.Fatalf("expected ErrRoomResultUncertain, got err=%v res=%+v", uErr, uRes)
	}

	// MeetingURI only + CoHosts -> returns created room + error.
	srvNoName := composiotest.NewServer(t)
	srvNoName.HandleFunc("POST /api/v3.1/tools/execute/"+SlugCreateSpace, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"successful": true, "log_id": "log_nn", "data": map[string]any{"meetingUri": "https://meet.google.com/aaa-bbbb-ccc"}})
	})
	if nnRes, nnErr := newTestClient(t, srvNoName).CreateRoom(ctx, CreateRoomRequest{CoHosts: []string{"a@b.com"}}); nnErr == nil || nnRes.MeetingURI == "" {
		t.Fatalf("expected error with created MeetingURI, got err=%v res=%+v", nnErr, nnRes)
	}

	// Co-host failure partway returns created room + LogIDs.
	srvPartial := composiotest.NewServer(t)
	srvPartial.HandleFunc("POST /api/v3.1/tools/execute/"+SlugCreateSpace, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"successful": true, "log_id": "log_sp", "data": map[string]any{"name": "spaces/s9", "meetingUri": "https://meet.google.com/x"}})
	})
	srvPartial.HandleFunc("POST /api/v3.1/tools/execute/"+SlugCreateMember, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"successful": false, "log_id": "log_mfail", "error": "forbidden", "data": map[string]any{"status": 403}})
	})
	pRes, err := newTestClient(t, srvPartial).CreateRoom(ctx, CreateRoomRequest{CoHosts: []string{"a@b.com"}})
	if !errors.Is(err, ErrProviderAPI) || !strings.Contains(err.Error(), "a@b.com") || pRes.SpaceID != "s9" || len(pRes.LogIDs) != 2 || len(pRes.CoHostRaws) != 1 || !strings.Contains(string(pRes.Raw), "spaces/s9") {
		t.Fatalf("expected partial room + email in error + space Raw preserved, got err=%v res=%+v", err, pRes)
	}
}

// TestLatestConferenceHelper covers LatestConference filtering, ordering, and error paths.
func TestLatestConferenceHelper(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	srv := composiotest.NewServer(t)
	var gotFilter string
	srv.HandleFunc("POST /api/v3.1/tools/execute/"+SlugListConferenceRecords, func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Arguments struct {
				Filter string `json:"filter"`
			} `json:"arguments"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		gotFilter = body.Arguments.Filter
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"successful": true,
			"log_id":     "log_conf",
			"data": map[string]any{
				"conferenceRecords": []map[string]any{
					{"name": "conferenceRecords/old", "space": "spaces/s1", "startTime": "2027-01-01T08:00:00Z", "endTime": "2027-01-01T09:00:00Z"},
					{"name": "conferenceRecords/new", "space": "spaces/s1", "startTime": "2027-01-01T10:00:00Z"},
				},
			},
		})
	})

	c := newTestClient(t, srv)
	if _, err := c.LatestConference(ctx, LatestConferenceRequest{PageSize: -1}); err == nil {
		t.Fatal("expected error for negative page_size")
	}
	if _, err := c.LatestConference(ctx, LatestConferenceRequest{Filter: "a=1", SpaceName: "s1"}); err == nil {
		t.Fatal("expected error when combining filter with space_name")
	}

	res, err := c.LatestConference(ctx, LatestConferenceRequest{
		SpaceName:   "s1",
		MeetingCode: "abc-defg-hij",
		PageSize:    10,
	})
	if err != nil {
		t.Fatalf("LatestConference: %v", err)
	}
	if res.Conference.ID != "new" || !res.Conference.Active {
		t.Fatalf("expected newest active conference, got %+v", res.Conference)
	}
	if !strings.Contains(gotFilter, `space.name = "spaces/s1"`) || !strings.Contains(gotFilter, `space.meeting_code = "abc-defg-hij"`) {
		t.Fatalf("unexpected filter: %q", gotFilter)
	}

	// Raw filter path.
	if _, err := c.LatestConference(ctx, LatestConferenceRequest{Filter: `space.name = "spaces/s2"`}); err != nil {
		t.Fatalf("LatestConference raw filter: %v", err)
	}

	// Empty list -> ErrConferenceNotFound.
	srvEmpty := composiotest.NewServer(t)
	srvEmpty.HandleFunc("POST /api/v3.1/tools/execute/"+SlugListConferenceRecords, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"successful": true, "log_id": "log_e", "data": map[string]any{"conferenceRecords": []any{}}})
	})
	if eRes, err := newTestClient(t, srvEmpty).LatestConference(ctx, LatestConferenceRequest{}); !errors.Is(err, ErrConferenceNotFound) || eRes.LogID != "log_e" {
		t.Fatalf("expected ErrConferenceNotFound, got err=%v res=%+v", err, eRes)
	}

	// Unrecognized response -> ErrUnrecognizedResponse.
	srvBad := composiotest.NewServer(t)
	srvBad.HandleFunc("POST /api/v3.1/tools/execute/"+SlugListConferenceRecords, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"successful": true, "log_id": "log_b", "data": map[string]any{"weird": true}})
	})
	if bRes, err := newTestClient(t, srvBad).LatestConference(ctx, LatestConferenceRequest{}); !errors.Is(err, ErrUnrecognizedResponse) || bRes.LogID != "log_b" {
		t.Fatalf("expected ErrUnrecognizedResponse, got err=%v res=%+v", err, bRes)
	}

	// API error propagates with LogID.
	srvFail := composiotest.NewServer(t)
	srvFail.HandleFunc("POST /api/v3.1/tools/execute/"+SlugListConferenceRecords, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"successful": false, "log_id": "log_f", "error": "quota", "data": map[string]any{"status": 429}})
	})
	if fRes, err := newTestClient(t, srvFail).LatestConference(ctx, LatestConferenceRequest{}); !errors.Is(err, ErrProviderAPI) || fRes.LogID != "log_f" {
		t.Fatalf("expected ErrProviderAPI, got err=%v res=%+v", err, fRes)
	}
}

// TestAttendanceReportHelper covers pagination, overlapping session merging, and ongoing sessions.
func TestAttendanceReportHelper(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	now := time.Date(2027, 1, 1, 11, 30, 0, 0, time.UTC)

	srv := composiotest.NewServer(t)
	srv.HandleFunc("POST /api/v3.1/tools/execute/"+SlugGetConferenceRecord, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		// Active conference (no endTime): open sessions are marked Ongoing and use Now.
		_ = json.NewEncoder(w).Encode(map[string]any{
			"successful": true,
			"log_id":     "log_conf",
			"data":       map[string]any{"name": "conferenceRecords/c1", "startTime": "2027-01-01T10:00:00Z"},
		})
	})
	srv.HandleFunc("POST /api/v3.1/tools/execute/"+SlugListParticipants, func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Arguments struct {
				PageToken string `json:"page_token"`
			} `json:"arguments"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		w.Header().Set("Content-Type", "application/json")
		if body.Arguments.PageToken == "" {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"successful": true,
				"log_id":     "log_p1",
				"data": map[string]any{
					"participants": []map[string]any{
						{
							"name":         "conferenceRecords/c1/participants/p1",
							"signedinUser": map[string]any{"displayName": "Ana", "email": "ana@example.com"},
						},
						{
							"name":          "conferenceRecords/c1/participants/p2",
							"anonymousUser": map[string]any{"displayName": "Convidado"},
						},
					},
					"nextPageToken": "tok_p2",
				},
			})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"successful": true,
			"log_id":     "log_p2",
			"data": map[string]any{
				"participants": []map[string]any{
					{
						"name":              "conferenceRecords/c1/participants/p3",
						"phoneUser":         map[string]any{"displayName": "+55 11 99999-0000"},
						"earliestStartTime": "2027-01-01T10:00:00Z",
					},
				},
			},
		})
	})

	srv.HandleFunc("POST /api/v3.1/tools/execute/"+SlugListParticipantSessions, func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Arguments struct {
				ParticipantID string `json:"participant_id"`
				PageToken     string `json:"page_token"`
			} `json:"arguments"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		w.Header().Set("Content-Type", "application/json")
		switch body.Arguments.ParticipantID {
		case "p1":
			if body.Arguments.PageToken == "" {
				// Overlapping sessions: [10:00,10:30] + [10:15,10:45] -> 45m, plus [10:00,10:20] nested!
				_ = json.NewEncoder(w).Encode(map[string]any{
					"successful": true,
					"log_id":     "log_s1a",
					"data": map[string]any{
						"participantSessions": []map[string]any{
							{"name": "s2", "startTime": "2027-01-01T10:15:00Z", "endTime": "2027-01-01T10:45:00Z"},
							{"name": "s1", "startTime": "2027-01-01T10:00:00Z", "endTime": "2027-01-01T10:30:00Z"},
							{"name": "s0", "startTime": "2027-01-01T10:00:00Z", "endTime": "2027-01-01T10:20:00Z"},
							{"name": "szero"},
						},
						"nextPageToken": "tok_s1b",
					},
				})
				return
			}
			// Disjoint session: [11:00, 11:20] -> +20m = 65m total.
			_ = json.NewEncoder(w).Encode(map[string]any{
				"successful": true,
				"log_id":     "log_s1b",
				"data": map[string]any{
					"participantSessions": []map[string]any{
						{"name": "s3", "startTime": "2027-01-01T11:00:00Z", "endTime": "2027-01-01T11:20:00Z"},
					},
				},
			})
		case "p2":
			// Ongoing session from 11:00 to now (11:30) = 30m, plus inverted session ignored.
			_ = json.NewEncoder(w).Encode(map[string]any{
				"successful": true,
				"log_id":     "log_s2",
				"data": map[string]any{
					"participantSessions": []map[string]any{
						{"name": "s_ong", "startTime": "2027-01-01T11:00:00Z"},
						{"name": "s_bad", "startTime": "2027-01-01T10:30:00Z", "endTime": "2027-01-01T10:20:00Z"},
					},
				},
			})
		default:
			// p3: no sessions returned -> inherits Ongoing from earliestStartTime without latestEndTime.
			_ = json.NewEncoder(w).Encode(map[string]any{
				"successful": true,
				"log_id":     "log_s3",
				"data":       map[string]any{"participantSessions": []any{}},
			})
		}
	})

	c := newTestClient(t, srv)
	if _, err := c.AttendanceReport(ctx, AttendanceRequest{}); err == nil {
		t.Fatal("expected error for missing conference_record_id")
	}
	if _, err := c.AttendanceReport(ctx, AttendanceRequest{ConferenceRecordID: "c1", MaxPages: -1}); err == nil {
		t.Fatal("expected error for negative max_pages")
	}
	if _, err := c.AttendanceReport(ctx, AttendanceRequest{ConferenceRecordID: "c1", PageSize: -1}); err == nil {
		t.Fatal("expected error for negative page_size")
	}

	report, err := c.AttendanceReport(ctx, AttendanceRequest{
		ConferenceRecordID: "conferenceRecords/c1",
		PageSize:           50,
		Now:                now,
	})
	if err != nil {
		t.Fatalf("AttendanceReport: %v", err)
	}
	if len(report.Entries) != 3 {
		t.Fatalf("expected 3 entries, got %d", len(report.Entries))
	}
	if report.Entries[0].TotalDuration != 65*time.Minute || report.Entries[0].Ongoing {
		t.Fatalf("p1 duration=%v ongoing=%v, want 65m false", report.Entries[0].TotalDuration, report.Entries[0].Ongoing)
	}
	if report.Entries[1].TotalDuration != 30*time.Minute || !report.Entries[1].Ongoing || !report.Entries[1].LastLeave.IsZero() {
		t.Fatalf("p2 duration=%v ongoing=%v lastLeave=%v, want 30m true zero", report.Entries[1].TotalDuration, report.Entries[1].Ongoing, report.Entries[1].LastLeave)
	}
	if !report.Entries[2].Ongoing || report.Entries[2].UserType != "phone" {
		t.Fatalf("p3 ongoing=%v userType=%q", report.Entries[2].Ongoing, report.Entries[2].UserType)
	}
	if len(report.LogIDs) != len(report.Raws) || len(report.Raws) < 6 {
		t.Fatalf("expected LogIDs and Raws for every call, got logIDs=%d raws=%d", len(report.LogIDs), len(report.Raws))
	}

	// Participant missing name/ID must return ErrUnrecognizedResponse with partial entries already read.
	srvNoID := composiotest.NewServer(t)
	srvNoID.HandleFunc("POST /api/v3.1/tools/execute/"+SlugGetConferenceRecord, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"successful": true, "log_id": "log_nc", "data": map[string]any{"name": "conferenceRecords/c1"}})
	})
	srvNoID.HandleFunc("POST /api/v3.1/tools/execute/"+SlugListParticipants, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"successful": true,
			"log_id":     "log_np",
			"data": map[string]any{
				"participants": []map[string]any{
					{"name": "conferenceRecords/c1/participants/p1", "signedinUser": map[string]any{"displayName": "Ok"}},
					{"displayName": "SemID"},
				},
			},
		})
	})
	srvNoID.HandleFunc("POST /api/v3.1/tools/execute/"+SlugListParticipantSessions, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"successful": true,
			"log_id":     "log_ns",
			"data":       map[string]any{"participantSessions": []any{}},
		})
	})
	noIDRes, noIDErr := newTestClient(t, srvNoID).AttendanceReport(ctx, AttendanceRequest{ConferenceRecordID: "c1"})
	if !errors.Is(noIDErr, ErrUnrecognizedResponse) || len(noIDRes.Entries) != 1 {
		t.Fatalf("expected ErrUnrecognizedResponse with 1 partial entry, got err=%v entries=%d", noIDErr, len(noIDRes.Entries))
	}

	// Ended conference: open sessions must cap at ConferenceEndTime with EndEstimated=true, never Now.
	confEnd := time.Date(2027, 1, 1, 11, 15, 0, 0, time.UTC)
	farNow := time.Date(2027, 1, 1, 15, 0, 0, 0, time.UTC)
	srvEnded := composiotest.NewServer(t)
	srvEnded.HandleFunc("POST /api/v3.1/tools/execute/"+SlugGetConferenceRecord, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"successful": true,
			"log_id":     "log_ce",
			"data": map[string]any{
				"name":      "conferenceRecords/c_end",
				"startTime": "2027-01-01T10:00:00Z",
				"endTime":   confEnd.Format(time.RFC3339),
			},
		})
	})
	srvEnded.HandleFunc("POST /api/v3.1/tools/execute/"+SlugListParticipants, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"successful": true,
			"log_id":     "log_pe",
			"data": map[string]any{
				"participants": []map[string]any{
					{"name": "conferenceRecords/c_end/participants/p_open", "signedinUser": map[string]any{"displayName": "Open"}},
					{"name": "conferenceRecords/c_end/participants/p_nosess", "earliestStartTime": "2027-01-01T10:30:00Z"},
				},
			},
		})
	})
	srvEnded.HandleFunc("POST /api/v3.1/tools/execute/"+SlugListParticipantSessions, func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Arguments struct {
				ParticipantID string `json:"participant_id"`
			} `json:"arguments"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		w.Header().Set("Content-Type", "application/json")
		if body.Arguments.ParticipantID == "p_open" {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"successful": true,
				"log_id":     "log_se1",
				"data": map[string]any{
					"participantSessions": []map[string]any{
						{"name": "s_open", "startTime": "2027-01-01T11:00:00Z"},
					},
				},
			})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"successful": true,
			"log_id":     "log_se2",
			"data":       map[string]any{"participantSessions": []any{}},
		})
	})
	endedReport, err := newTestClient(t, srvEnded).AttendanceReport(ctx, AttendanceRequest{
		ConferenceRecordID: "c_end",
		Now:                farNow,
	})
	if err != nil {
		t.Fatalf("AttendanceReport ended conference: %v", err)
	}
	if !endedReport.ConferenceEndTime.Equal(confEnd) {
		t.Fatalf("ConferenceEndTime = %v, want %v", endedReport.ConferenceEndTime, confEnd)
	}
	pOpen := endedReport.Entries[0]
	if pOpen.Ongoing || !pOpen.EndEstimated || pOpen.TotalDuration != 15*time.Minute || !pOpen.Sessions[0].EndEstimated {
		t.Fatalf("ended conference open session must cap at confEnd (15m), got %+v", pOpen)
	}
	pNoSess := endedReport.Entries[1]
	if pNoSess.Ongoing || !pNoSess.EndEstimated || !pNoSess.LastLeave.Equal(confEnd) {
		t.Fatalf("ended conference participant without sessions must estimate LastLeave=confEnd, got %+v", pNoSess)
	}

	// GetConferenceRecord error and unrecognized response branches.
	for _, tc := range []struct {
		name string
		resp map[string]any
		want error
	}{
		{"conf_api_err", map[string]any{"successful": false, "log_id": "lc1", "error": "not found", "data": map[string]any{"status": 404}}, ErrProviderAPI},
		{"conf_unrec", map[string]any{"successful": true, "log_id": "lc2", "data": "bad"}, ErrUnrecognizedResponse},
	} {
		srvCase := composiotest.NewServer(t)
		respCopy := tc.resp
		srvCase.HandleFunc("POST /api/v3.1/tools/execute/"+SlugGetConferenceRecord, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(respCopy)
		})
		if r, cErr := newTestClient(t, srvCase).AttendanceReport(ctx, AttendanceRequest{ConferenceRecordID: "c1"}); !errors.Is(cErr, tc.want) || len(r.LogIDs) != 1 || len(r.Raws) != 1 {
			t.Fatalf("%s: got err=%v logIDs=%v raws=%d, want %v", tc.name, cErr, r.LogIDs, len(r.Raws), tc.want)
		}
	}

	// Default Now path + repeated cursor + maxPages truncation + mid-session error.
	srvRep := composiotest.NewServer(t)
	srvRep.HandleFunc("POST /api/v3.1/tools/execute/"+SlugGetConferenceRecord, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"successful": true, "log_id": "log_rc", "data": map[string]any{"name": "conferenceRecords/c1"}})
	})
	srvRep.HandleFunc("POST /api/v3.1/tools/execute/"+SlugListParticipants, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"successful": true,
			"log_id":     "log_rp",
			"data": map[string]any{
				"participants":  []map[string]any{{"name": "conferenceRecords/c1/participants/p1"}},
				"nextPageToken": "loop_tok",
			},
		})
	})
	srvRep.HandleFunc("POST /api/v3.1/tools/execute/"+SlugListParticipantSessions, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"successful": true,
			"log_id":     "log_rs",
			"data":       map[string]any{"participantSessions": []any{}},
		})
	})
	repRes, err := newTestClient(t, srvRep).AttendanceReport(ctx, AttendanceRequest{ConferenceRecordID: "c1"})
	if !errors.Is(err, ErrRepeatedPageToken) || len(repRes.Entries) == 0 {
		t.Fatalf("expected ErrRepeatedPageToken with partial entries, got err=%v entries=%d", err, len(repRes.Entries))
	}

	// MaxPages = 1 truncation on participants and sessions.
	truncRes, err := newTestClient(t, srvRep).AttendanceReport(ctx, AttendanceRequest{ConferenceRecordID: "c1", MaxPages: 1})
	if err != nil || !truncRes.Truncated {
		t.Fatalf("expected Truncated=true without error, got err=%v trunc=%v", err, truncRes.Truncated)
	}

	// Session pagination errors (repeated cursor, API error, unrecognized, truncation).
	srvSess := composiotest.NewServer(t)
	srvSess.HandleFunc("POST /api/v3.1/tools/execute/"+SlugGetConferenceRecord, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"successful": true, "log_id": "log_sc", "data": map[string]any{"name": "conferenceRecords/c1"}})
	})
	srvSess.HandleFunc("POST /api/v3.1/tools/execute/"+SlugListParticipants, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"successful": true,
			"log_id":     "log_sp",
			"data":       map[string]any{"participants": []map[string]any{{"name": "conferenceRecords/c1/participants/p1"}}},
		})
	})
	srvSess.HandleFunc("POST /api/v3.1/tools/execute/"+SlugListParticipantSessions, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"successful": true,
			"log_id":     "log_ss",
			"data": map[string]any{
				"participantSessions": []map[string]any{{"name": "s1", "startTime": "2027-01-01T10:00:00Z", "endTime": "2027-01-01T10:10:00Z"}},
				"nextPageToken":       "same_s",
			},
		})
	})
	if sRes, err := newTestClient(t, srvSess).AttendanceReport(ctx, AttendanceRequest{ConferenceRecordID: "c1"}); !errors.Is(err, ErrRepeatedPageToken) || len(sRes.Entries) != 1 {
		t.Fatalf("expected session ErrRepeatedPageToken, got err=%v res=%+v", err, sRes)
	}
	if sRes, err := newTestClient(t, srvSess).AttendanceReport(ctx, AttendanceRequest{ConferenceRecordID: "c1", MaxPages: 1}); err != nil || !sRes.Truncated {
		t.Fatalf("expected session Truncated=true, got err=%v trunc=%v", err, sRes.Truncated)
	}

	// Session API error & unrecognized list.
	for _, tc := range []struct {
		name string
		resp map[string]any
		want error
	}{
		{"api_err", map[string]any{"successful": false, "log_id": "lf", "error": "forbidden", "data": map[string]any{"status": 403}}, ErrProviderAPI},
		{"unrec", map[string]any{"successful": true, "log_id": "lu", "data": map[string]any{"bad": 1}}, ErrUnrecognizedResponse},
	} {
		srvCase := composiotest.NewServer(t)
		srvCase.HandleFunc("POST /api/v3.1/tools/execute/"+SlugGetConferenceRecord, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{"successful": true, "log_id": "lc", "data": map[string]any{"name": "conferenceRecords/c1"}})
		})
		srvCase.HandleFunc("POST /api/v3.1/tools/execute/"+SlugListParticipants, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{"successful": true, "log_id": "lp", "data": map[string]any{"participants": []map[string]any{{"name": "conferenceRecords/c1/participants/p1"}}}})
		})
		respCopy := tc.resp
		srvCase.HandleFunc("POST /api/v3.1/tools/execute/"+SlugListParticipantSessions, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(respCopy)
		})
		if _, err := newTestClient(t, srvCase).AttendanceReport(ctx, AttendanceRequest{ConferenceRecordID: "c1"}); !errors.Is(err, tc.want) {
			t.Fatalf("%s: got err=%v, want %v", tc.name, err, tc.want)
		}
	}

	// Participant list API error & unrecognized list.
	for _, tc := range []struct {
		name string
		resp map[string]any
		want error
	}{
		{"p_api_err", map[string]any{"successful": false, "log_id": "lf", "error": "forbidden", "data": map[string]any{"status": 403}}, ErrProviderAPI},
		{"p_unrec", map[string]any{"successful": true, "log_id": "lu", "data": map[string]any{"bad": 1}}, ErrUnrecognizedResponse},
	} {
		srvCase := composiotest.NewServer(t)
		srvCase.HandleFunc("POST /api/v3.1/tools/execute/"+SlugGetConferenceRecord, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{"successful": true, "log_id": "lc", "data": map[string]any{"name": "conferenceRecords/c1"}})
		})
		respCopy := tc.resp
		srvCase.HandleFunc("POST /api/v3.1/tools/execute/"+SlugListParticipants, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(respCopy)
		})
		if _, err := newTestClient(t, srvCase).AttendanceReport(ctx, AttendanceRequest{ConferenceRecordID: "c1"}); !errors.Is(err, tc.want) {
			t.Fatalf("%s: got err=%v, want %v", tc.name, err, tc.want)
		}
	}

	// applySessions with zero-duration / future ongoing session -> empty spans branch.
	entry := AttendanceEntry{}
	applySessions(&entry, []SessionInterval{
		{StartTime: now.Add(time.Hour), Ongoing: true},
		{StartTime: time.Time{}},
	}, time.Time{}, now)
	if !entry.Ongoing || entry.TotalDuration != 0 {
		t.Fatalf("expected ongoing with 0 duration, got %+v", entry)
	}
}

// TestFullTranscriptHelper covers transcript discovery, pagination, sorting, verbatim text, and speaker resolution.
func TestFullTranscriptHelper(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	srv := composiotest.NewServer(t)
	srv.HandleFunc("POST /api/v3.1/tools/execute/"+SlugListTranscripts, func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Arguments struct {
				PageToken string `json:"page_token"`
			} `json:"arguments"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		w.Header().Set("Content-Type", "application/json")
		if body.Arguments.PageToken == "" {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"successful": true,
				"log_id":     "log_tr1",
				"data": map[string]any{
					"transcripts": []map[string]any{
						{"name": "conferenceRecords/c1/transcripts/t_old", "startTime": "2027-01-01T08:00:00Z"},
					},
					"nextPageToken": "tr_p2",
				},
			})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"successful": true,
			"log_id":     "log_tr2",
			"data": map[string]any{
				"transcripts": []map[string]any{
					{
						"name":            "conferenceRecords/c1/transcripts/t_new",
						"state":           "FILE_GENERATED",
						"startTime":       "2027-01-01T10:00:00Z",
						"docsDestination": map[string]any{"document": "doc_123", "exportUri": "https://docs.google.com/document/d/doc_123"},
					},
				},
			},
		})
	})
	srv.HandleFunc("POST /api/v3.1/tools/execute/"+SlugGetTranscript, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"successful": true,
			"log_id":     "log_gt",
			"data": map[string]any{
				"name":            "conferenceRecords/c1/transcripts/t_new",
				"state":           "FILE_GENERATED",
				"docsDestination": map[string]any{"document": "doc_explicit", "exportUri": "https://docs.google.com/document/d/doc_explicit"},
			},
		})
	})
	srv.HandleFunc("POST /api/v3.1/tools/execute/"+SlugListTranscriptEntries, func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Arguments struct {
				PageToken string `json:"page_token"`
			} `json:"arguments"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		w.Header().Set("Content-Type", "application/json")
		if body.Arguments.PageToken == "" {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"successful": true,
				"log_id":     "log_e1",
				"data": map[string]any{
					"transcriptEntries": []map[string]any{
						{"name": "e2", "participant": "conferenceRecords/c1/participants/p2", "text": "  second line\n", "startTime": "2027-01-01T10:02:00Z"},
						{"name": "e0", "participant": "p1", "text": "no time"},
					},
					"nextPageToken": "tok_2",
				},
			})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"successful": true,
			"log_id":     "log_e2",
			"data": map[string]any{
				"transcriptEntries": []map[string]any{
					{"name": "e1", "participant": "conferenceRecords/c1/participants/p1", "text": "first line", "languageCode": "pt-BR", "startTime": "2027-01-01T10:01:00Z", "endTime": "2027-01-01T10:01:10Z"},
					{"name": "e3", "participant": "conferenceRecords/c1/participants/p3", "speakerName": "Preset", "text": "third", "startTime": "2027-01-01T10:03:00Z"},
				},
			},
		})
	})
	srv.HandleFunc("POST /api/v3.1/tools/execute/"+SlugListParticipants, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"successful": true,
			"log_id":     "log_sp",
			"data": map[string]any{
				"participants": []map[string]any{
					{"name": "conferenceRecords/c1/participants/p1", "signedinUser": map[string]any{"displayName": "Luiz"}},
					{"name": "conferenceRecords/c1/participants/p2", "anonymousUser": map[string]any{"displayName": "Maria"}},
					{"name": "conferenceRecords/c1/participants/p_noname"},
				},
			},
		})
	})

	c := newTestClient(t, srv)
	if _, err := c.FullTranscript(ctx, TranscriptRequest{}); err == nil {
		t.Fatal("expected error for missing conference_record_id")
	}
	if _, err := c.FullTranscript(ctx, TranscriptRequest{ConferenceRecordID: "c1", MaxPages: -1}); err == nil {
		t.Fatal("expected error for negative max_pages")
	}
	if _, err := c.FullTranscript(ctx, TranscriptRequest{ConferenceRecordID: "c1", PageSize: -1}); err == nil {
		t.Fatal("expected error for negative page_size")
	}

	res, err := c.FullTranscript(ctx, TranscriptRequest{
		ConferenceRecordID: "c1",
		PageSize:           50,
		ResolveSpeakers:    true,
	})
	if err != nil {
		t.Fatalf("FullTranscript: %v", err)
	}
	if res.TranscriptID != "t_new" || res.DocsDocumentID != "doc_123" || res.PagesRead != 2 {
		t.Fatalf("unexpected transcript meta: %+v", res)
	}
	if len(res.Entries) != 4 {
		t.Fatalf("expected 4 entries, got %d", len(res.Entries))
	}
	// Dated entries sorted chronologically while undated/invalid entry e0 keeps its exact arrival index (1)!
	// Arrival: [e2(10:02), e0(zero), e1(10:01), e3(10:03)] -> [e1(10:01), e0(zero), e2(10:02), e3(10:03)].
	if res.Entries[0].Name != "e1" || res.Entries[0].SpeakerName != "Luiz" {
		t.Fatalf("entries[0]=%+v", res.Entries[0])
	}
	if res.Entries[1].Name != "e0" || res.Entries[1].SpeakerName != "Luiz" {
		t.Fatalf("entries[1]=%+v (undated line must keep arrival position)", res.Entries[1])
	}
	// Verbatim text preserved!
	if res.Entries[2].Name != "e2" || res.Entries[2].Text != "  second line\n" || res.Entries[2].SpeakerName != "Maria" {
		t.Fatalf("entries[2]=%+v (verbatim text must not be trimmed)", res.Entries[2])
	}
	if res.Entries[3].Name != "e3" || res.Entries[3].SpeakerName != "Preset" {
		t.Fatalf("entries[3]=%+v", res.Entries[3])
	}
	if len(res.LogIDs) != 5 || len(res.Raws) != 5 {
		t.Fatalf("expected 5 LogIDs and 5 Raws, got logIDs=%d raws=%d", len(res.LogIDs), len(res.Raws))
	}

	// Explicit TranscriptID populates State and DocsDocumentID via GetTranscript, plus MaxPages truncation.
	trunc, err := c.FullTranscript(ctx, TranscriptRequest{ConferenceRecordID: "c1", TranscriptID: "t_new", MaxPages: 1})
	if err != nil || !trunc.Truncated || len(trunc.Entries) != 2 || trunc.State != "FILE_GENERATED" || trunc.DocsDocumentID != "doc_explicit" {
		t.Fatalf("expected truncated transcript with metadata, got err=%v trunc=%+v", err, trunc)
	}

	// MaxPages truncation on ListTranscripts discovery (no TranscriptID).
	truncDisc, err := c.FullTranscript(ctx, TranscriptRequest{ConferenceRecordID: "c1", MaxPages: 1})
	if err != nil || !truncDisc.Truncated || truncDisc.TranscriptID != "t_old" {
		t.Fatalf("expected truncated discovery, got err=%v res=%+v", err, truncDisc)
	}

	// Repeated cursor on ListTranscripts discovery.
	srvTrRep := composiotest.NewServer(t)
	srvTrRep.HandleFunc("POST /api/v3.1/tools/execute/"+SlugListTranscripts, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"successful": true,
			"log_id":     "ltr_rep",
			"data":       map[string]any{"transcripts": []map[string]any{{"name": "conferenceRecords/c1/transcripts/t1"}}, "nextPageToken": "dup"},
		})
	})
	if _, rErr := newTestClient(t, srvTrRep).FullTranscript(ctx, TranscriptRequest{ConferenceRecordID: "c1"}); !errors.Is(rErr, ErrRepeatedPageToken) {
		t.Fatalf("expected ErrRepeatedPageToken on ListTranscripts, got %v", rErr)
	}

	// GetTranscript error and unrecognized response when TranscriptID is explicit.
	for _, tc := range []struct {
		name string
		resp map[string]any
		want error
	}{
		{"get_tr_err", map[string]any{"successful": false, "log_id": "lg1", "error": "not found", "data": map[string]any{"status": 404}}, ErrProviderAPI},
		{"get_tr_unrec", map[string]any{"successful": true, "log_id": "lg2", "data": "bad"}, ErrUnrecognizedResponse},
	} {
		srvCase := composiotest.NewServer(t)
		respCopy := tc.resp
		srvCase.HandleFunc("POST /api/v3.1/tools/execute/"+SlugGetTranscript, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(respCopy)
		})
		if _, gErr := newTestClient(t, srvCase).FullTranscript(ctx, TranscriptRequest{ConferenceRecordID: "c1", TranscriptID: "t1"}); !errors.Is(gErr, tc.want) {
			t.Fatalf("%s: got err=%v, want %v", tc.name, gErr, tc.want)
		}
	}

	// Transcript discovery error branches: API err, unrecognized, empty -> ErrTranscriptNotFound, missing name.
	for _, tc := range []struct {
		name string
		resp map[string]any
		want error
	}{
		{"api_err", map[string]any{"successful": false, "log_id": "l1", "error": "forbidden", "data": map[string]any{"status": 403}}, ErrProviderAPI},
		{"unrec", map[string]any{"successful": true, "log_id": "l2", "data": map[string]any{"bad": 1}}, ErrUnrecognizedResponse},
		{"empty", map[string]any{"successful": true, "log_id": "l3", "data": map[string]any{"transcripts": []any{}}}, ErrTranscriptNotFound},
		{"no_name", map[string]any{"successful": true, "log_id": "l4", "data": map[string]any{"transcripts": []map[string]any{{"state": "ENDED"}}}}, ErrUnrecognizedResponse},
	} {
		srvCase := composiotest.NewServer(t)
		respCopy := tc.resp
		srvCase.HandleFunc("POST /api/v3.1/tools/execute/"+SlugListTranscripts, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(respCopy)
		})
		if _, err := newTestClient(t, srvCase).FullTranscript(ctx, TranscriptRequest{ConferenceRecordID: "c1"}); !errors.Is(err, tc.want) {
			t.Fatalf("%s: got err=%v, want %v", tc.name, err, tc.want)
		}
	}

	// Entries pagination error branches: repeated token, API err, unrecognized, speaker resolution err.
	srvRep := composiotest.NewServer(t)
	srvRep.HandleFunc("POST /api/v3.1/tools/execute/"+SlugGetTranscript, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"successful": true, "log_id": "lgt", "data": map[string]any{"name": "conferenceRecords/c1/transcripts/t1"}})
	})
	srvRep.HandleFunc("POST /api/v3.1/tools/execute/"+SlugListTranscriptEntries, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"successful": true,
			"log_id":     "lrep",
			"data":       map[string]any{"transcriptEntries": []map[string]any{{"name": "e1", "text": "hi"}}, "nextPageToken": "dup"},
		})
	})
	if r, err := newTestClient(t, srvRep).FullTranscript(ctx, TranscriptRequest{ConferenceRecordID: "c1", TranscriptID: "t1"}); !errors.Is(err, ErrRepeatedPageToken) || len(r.Entries) == 0 {
		t.Fatalf("expected ErrRepeatedPageToken with partial entries, got err=%v len=%d", err, len(r.Entries))
	}

	for _, tc := range []struct {
		name string
		resp map[string]any
		want error
	}{
		{"entries_api_err", map[string]any{"successful": false, "log_id": "l1", "error": "forbidden", "data": map[string]any{"status": 403}}, ErrProviderAPI},
		{"entries_unrec", map[string]any{"successful": true, "log_id": "l2", "data": map[string]any{"bad": 1}}, ErrUnrecognizedResponse},
	} {
		srvCase := composiotest.NewServer(t)
		srvCase.HandleFunc("POST /api/v3.1/tools/execute/"+SlugGetTranscript, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{"successful": true, "log_id": "lgt", "data": map[string]any{"name": "conferenceRecords/c1/transcripts/t1"}})
		})
		respCopy := tc.resp
		srvCase.HandleFunc("POST /api/v3.1/tools/execute/"+SlugListTranscriptEntries, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(respCopy)
		})
		if _, err := newTestClient(t, srvCase).FullTranscript(ctx, TranscriptRequest{ConferenceRecordID: "c1", TranscriptID: "t1"}); !errors.Is(err, tc.want) {
			t.Fatalf("%s: got err=%v, want %v", tc.name, err, tc.want)
		}
	}

	// Speaker resolution fails -> returns entries already read + error.
	srvSpErr := composiotest.NewServer(t)
	srvSpErr.HandleFunc("POST /api/v3.1/tools/execute/"+SlugGetTranscript, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"successful": true, "log_id": "lgt", "data": map[string]any{"name": "conferenceRecords/c1/transcripts/t1"}})
	})
	srvSpErr.HandleFunc("POST /api/v3.1/tools/execute/"+SlugListTranscriptEntries, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"successful": true,
			"log_id":     "le",
			"data":       map[string]any{"transcriptEntries": []map[string]any{{"name": "e1", "participant": "conferenceRecords/c1/participants/p1", "text": "ok"}}},
		})
	})
	srvSpErr.HandleFunc("POST /api/v3.1/tools/execute/"+SlugListParticipants, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"successful": false, "log_id": "lp", "error": "forbidden", "data": map[string]any{"status": 403}})
	})
	if r, spErr := newTestClient(t, srvSpErr).FullTranscript(ctx, TranscriptRequest{ConferenceRecordID: "c1", TranscriptID: "t1", ResolveSpeakers: true}); !errors.Is(spErr, ErrProviderAPI) || len(r.Entries) != 1 || len(r.LogIDs) != 3 || len(r.Raws) != 3 {
		t.Fatalf("expected entries + LogIDs + Raws preserved on speaker error, got err=%v len=%d logIDs=%d raws=%d", spErr, len(r.Entries), len(r.LogIDs), len(r.Raws))
	}

	// Exercise ResolveSpeakers tail-ID fallback when full participant name differs.
	srvTail := composiotest.NewServer(t)
	srvTail.HandleFunc("POST /api/v3.1/tools/execute/"+SlugGetTranscript, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"successful": true, "log_id": "lgt", "data": map[string]any{"name": "conferenceRecords/c1/transcripts/t1"}})
	})
	srvTail.HandleFunc("POST /api/v3.1/tools/execute/"+SlugListTranscriptEntries, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"successful": true,
			"log_id":     "le",
			"data":       map[string]any{"transcriptEntries": []map[string]any{{"name": "e1", "participant": "conferenceRecords/other/participants/p9", "text": "ok"}}},
		})
	})
	srvTail.HandleFunc("POST /api/v3.1/tools/execute/"+SlugListParticipants, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"successful": true,
			"log_id":     "lp",
			"data":       map[string]any{"participants": []map[string]any{{"name": "conferenceRecords/c1/participants/p9", "signedinUser": map[string]any{"displayName": "Tail"}}}},
		})
	})
	if r, err := newTestClient(t, srvTail).FullTranscript(ctx, TranscriptRequest{ConferenceRecordID: "c1", TranscriptID: "t1", ResolveSpeakers: true}); err != nil || r.Entries[0].SpeakerName != "Tail" {
		t.Fatalf("expected Tail speaker, got err=%v entries=%+v", err, r.Entries)
	}
}

// TestConferenceRecordingsHelper covers paginated recording listing and error paths.
func TestConferenceRecordingsHelper(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	srv := composiotest.NewServer(t)
	srv.HandleFunc("POST /api/v3.1/tools/execute/"+SlugListRecordings, func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Arguments struct {
				PageToken string `json:"page_token"`
			} `json:"arguments"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		w.Header().Set("Content-Type", "application/json")
		if body.Arguments.PageToken == "" {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"successful": true,
				"log_id":     "log_r1",
				"data": map[string]any{
					"recordings": []map[string]any{
						{
							"name":             "conferenceRecords/c1/recordings/r1",
							"state":            "FILE_GENERATED",
							"startTime":        "2027-01-01T10:00:00Z",
							"endTime":          "2027-01-01T11:00:00Z",
							"driveDestination": map[string]any{"file": "drv_1", "exportUri": "https://drive.google.com/file/d/drv_1"},
						},
					},
					"nextPageToken": "tok_r2",
				},
			})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"successful": true,
			"log_id":     "log_r2",
			"data": map[string]any{
				"recordings": []map[string]any{
					{"name": "conferenceRecords/c1/recordings/r2", "state": "ENDED"},
				},
			},
		})
	})

	c := newTestClient(t, srv)
	if _, err := c.ConferenceRecordings(ctx, RecordingsRequest{}); err == nil {
		t.Fatal("expected error for missing conference_record_id")
	}
	if _, err := c.ConferenceRecordings(ctx, RecordingsRequest{ConferenceRecordID: "c1", MaxPages: -1}); err == nil {
		t.Fatal("expected error for negative max_pages")
	}
	if _, err := c.ConferenceRecordings(ctx, RecordingsRequest{ConferenceRecordID: "c1", PageSize: -1}); err == nil {
		t.Fatal("expected error for negative page_size")
	}

	res, err := c.ConferenceRecordings(ctx, RecordingsRequest{ConferenceRecordID: "c1", PageSize: 10})
	if err != nil {
		t.Fatalf("ConferenceRecordings: %v", err)
	}
	if len(res.Recordings) != 2 || res.Recordings[0].DriveFileID != "drv_1" || res.PagesRead != 2 || len(res.Raws) != 2 {
		t.Fatalf("unexpected recordings: %+v", res)
	}

	// MaxPages truncation.
	trunc, err := c.ConferenceRecordings(ctx, RecordingsRequest{ConferenceRecordID: "c1", MaxPages: 1})
	if err != nil || !trunc.Truncated || len(trunc.Recordings) != 1 {
		t.Fatalf("expected Truncated=true, got err=%v trunc=%v", err, trunc.Truncated)
	}

	// Repeated cursor, API error, unrecognized.
	srvRep := composiotest.NewServer(t)
	srvRep.HandleFunc("POST /api/v3.1/tools/execute/"+SlugListRecordings, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"successful": true, "log_id": "lr", "data": map[string]any{"recordings": []map[string]any{{"name": "conferenceRecords/c1/recordings/r1"}}, "nextPageToken": "dup"}})
	})
	if r, err := newTestClient(t, srvRep).ConferenceRecordings(ctx, RecordingsRequest{ConferenceRecordID: "c1"}); !errors.Is(err, ErrRepeatedPageToken) || len(r.Recordings) == 0 {
		t.Fatalf("expected ErrRepeatedPageToken, got err=%v len=%d", err, len(r.Recordings))
	}

	for _, tc := range []struct {
		name string
		resp map[string]any
		want error
	}{
		{"api_err", map[string]any{"successful": false, "log_id": "lf", "error": "forbidden", "data": map[string]any{"status": 403}}, ErrProviderAPI},
		{"unrec", map[string]any{"successful": true, "log_id": "lu", "data": map[string]any{"bad": 1}}, ErrUnrecognizedResponse},
	} {
		srvCase := composiotest.NewServer(t)
		respCopy := tc.resp
		srvCase.HandleFunc("POST /api/v3.1/tools/execute/"+SlugListRecordings, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(respCopy)
		})
		if _, err := newTestClient(t, srvCase).ConferenceRecordings(ctx, RecordingsRequest{ConferenceRecordID: "c1"}); !errors.Is(err, tc.want) {
			t.Fatalf("%s: got err=%v, want %v", tc.name, err, tc.want)
		}
	}
}

// TestEndConferenceHelper verifies explicit confirmation and termination flow.
func TestEndConferenceHelper(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	called := false
	srv := composiotest.NewServer(t)
	srv.HandleFunc("POST /api/v3.1/tools/execute/"+SlugEndActiveConference, func(w http.ResponseWriter, _ *http.Request) {
		called = true
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"successful": true, "log_id": "log_end", "data": map[string]any{}})
	})
	c := newTestClient(t, srv)

	if _, err := c.EndConference(ctx, EndConferenceRequest{SpaceName: "s1"}); !errors.Is(err, ErrConfirmationRequired) {
		t.Fatalf("expected ErrConfirmationRequired, got %v", err)
	}
	if called {
		t.Fatal("API must not be called without ConfirmEndActive")
	}
	if _, err := c.EndConference(ctx, EndConferenceRequest{ConfirmEndActive: true}); err == nil {
		t.Fatal("expected error for missing space_name")
	}

	res, err := c.EndConference(ctx, EndConferenceRequest{SpaceName: "s1", ConfirmEndActive: true})
	if err != nil || res.SpaceName != "spaces/s1" || res.LogID != "log_end" {
		t.Fatalf("unexpected EndConference result: err=%v res=%+v", err, res)
	}
}

// TestJSONHelperEdgeCases covers internal JSON unwrapping and list extraction edge cases.
func TestJSONHelperEdgeCases(t *testing.T) {
	t.Parallel()

	// unwrapObject with invalid JSON starting with '{'.
	if _, ok := unwrapObject(json.RawMessage(`{invalid`)); ok {
		t.Fatal("expected unwrapObject false for invalid JSON")
	}
	// unwrapObject unwrapping "data" wrapper.
	if obj, ok := unwrapObject(json.RawMessage(`{"data":{"k":"v"}}`), "data"); !ok || firstString(obj, "k") != "v" {
		t.Fatalf("expected unwrapped data object, got ok=%v obj=%v", ok, obj)
	}

	// extractListPage edge cases.
	if _, _, err := extractListPage(json.RawMessage(`"bad"`), "items"); !errors.Is(err, ErrUnrecognizedResponse) {
		t.Fatalf("expected ErrUnrecognizedResponse for non-object, got %v", err)
	}
	if items, tok, err := extractListPage(json.RawMessage(`{"nextPageToken":"t1"}`), "items"); err != nil || len(items) != 0 || tok != "t1" {
		t.Fatalf("expected empty page with nextPageToken, got err=%v items=%v tok=%q", err, items, tok)
	}
	if items, _, err := extractListPage(json.RawMessage(`{"items":null}`), "items"); err != nil || len(items) != 0 {
		t.Fatalf("expected empty page for null list, got err=%v items=%v", err, items)
	}
	if _, _, err := extractListPage(json.RawMessage(`{"items":"not-array"}`), "items"); !errors.Is(err, ErrUnrecognizedResponse) {
		t.Fatalf("expected ErrUnrecognizedResponse for non-array list, got %v", err)
	}
	if _, _, err := extractListPage(json.RawMessage(`{"items":["not-object"]}`), "items"); !errors.Is(err, ErrUnrecognizedResponse) {
		t.Fatalf("expected ErrUnrecognizedResponse for non-object item, got %v", err)
	}

	// verbatimString missing & non-string.
	if got := verbatimString(map[string]json.RawMessage{"text": json.RawMessage(`123`)}, "text"); got != "" {
		t.Fatalf("expected empty string for non-string, got %q", got)
	}
	if got := verbatimString(map[string]json.RawMessage{}, "text"); got != "" {
		t.Fatalf("expected empty string for missing key, got %q", got)
	}

	// parseTimeField invalid timestamp.
	if got := parseTimeField(map[string]json.RawMessage{"t": json.RawMessage(`"not-a-time"`)}, "t"); !got.IsZero() {
		t.Fatalf("expected zero time for invalid timestamp, got %v", got)
	}
}
