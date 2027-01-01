package meet

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

const (
	// defaultMaxPages is the default pagination cap for list helpers.
	defaultMaxPages = 50
	// defaultTranscriptMaxPages is the default pagination cap for transcript entries.
	defaultTranscriptMaxPages = 100
)

// High-level helper sentinel errors.
var (
	// ErrConfirmationRequired is returned by [Client.EndConference] when
	// ConfirmEndActive is false.
	ErrConfirmationRequired = errors.New("meet: explicit confirmation required to end active conference")
	// ErrRoomResultUncertain is returned by [Client.CreateRoom] when the tool
	// succeeded without returning a space name or meeting URI. Check Google
	// Meet before retrying to avoid creating a duplicate room.
	ErrRoomResultUncertain = errors.New("meet: room creation succeeded without space name or meeting URI; check Google Meet before retrying")
	// ErrConferenceNotFound is returned by [Client.LatestConference] when the
	// query returned a recognized empty conference list.
	ErrConferenceNotFound = errors.New("meet: no conference record found")
	// ErrTranscriptNotFound is returned by [Client.FullTranscript] when a
	// conference record has no transcripts available.
	ErrTranscriptNotFound = errors.New("meet: no transcript found for conference")
	// ErrRepeatedPageToken is returned by paginated helpers when the upstream
	// service repeats a pagination cursor. Partial items read so far are
	// returned alongside this error.
	ErrRepeatedPageToken = errors.New("meet: pagination cursor repeated")
)

// CreateRoomRequest configures [Client.CreateRoom].
type CreateRoomRequest struct {
	// AccessType sets the space access type (for example, "OPEN", "TRUSTED", or "RESTRICTED").
	AccessType string
	// EntryPointAccess sets entry point restrictions (for example, "ALL" or "CREATOR_APP_ONLY").
	EntryPointAccess string
	// Moderation sets host moderation ("ON" or "OFF").
	Moderation string
	// AutoRecording enables or disables automatic recording when non-nil.
	AutoRecording *bool
	// AutoTranscription enables or disables automatic transcription when non-nil.
	AutoTranscription *bool
	// AutoSmartNotes enables or disables automatic Gemini Smart Notes when non-nil.
	AutoSmartNotes *bool
	// CoHosts lists optional email addresses to register as COHOST members after
	// the space is created.
	CoHosts []string
}

// MemberSummary describes a configured Google Meet space member.
type MemberSummary struct {
	// Name is the member resource name (spaces/{space}/members/{member}).
	Name string
	// Email is the member email address.
	Email string
	// Role is the assigned meeting role (for example, "COHOST").
	Role string
}

// RoomResult holds the created room details returned by [Client.CreateRoom].
type RoomResult struct {
	// Name is the space resource name (spaces/{space}).
	Name string
	// SpaceID is the raw space identifier without the "spaces/" prefix.
	SpaceID string
	// MeetingURI is the joinable Google Meet URL.
	MeetingURI string
	// MeetingCode is the human-readable meeting code (for example, "abc-defg-hij").
	MeetingCode string
	// AccessType is the space access type returned by Google Meet when present.
	AccessType string
	// CoHostsAdded lists the co-host members added after space creation.
	CoHostsAdded []MemberSummary
	// CoHostRaws collects the raw JSON payload returned by each co-host
	// creation call in order.
	CoHostRaws []json.RawMessage
	// LogID is the Composio execution log ID of the space creation call.
	LogID string
	// LogIDs collects the Composio execution log IDs of all calls made.
	LogIDs []string
	// Raw holds the raw JSON payload returned by the space creation call.
	Raw json.RawMessage
	// Raws collects the raw JSON payload returned by every tool execution in order.
	Raws []json.RawMessage
}

// jsonMarshal is the JSON marshaler used by helpers; swappable in tests.
var jsonMarshal = json.Marshal

// CreateRoom creates a Google Meet space with optional moderation, artifact
// settings, and co-host members.
//
// This write operation is never retried automatically. When CoHosts are
// provided and a member call fails partway through, CreateRoom returns the
// already-created RoomResult and CoHostsAdded alongside the error so callers
// do not create a duplicate space.
func (c *Client) CreateRoom(ctx context.Context, req CreateRoomRequest) (RoomResult, error) {
	coHosts := make([]string, 0, len(req.CoHosts))
	for _, rawEmail := range req.CoHosts {
		email := strings.TrimSpace(rawEmail)
		if email == "" {
			return RoomResult{}, errors.New("meet: co-host email must not be empty")
		}
		coHosts = append(coHosts, email)
	}

	var configRaw json.RawMessage
	if cfg := buildSpaceConfig(req); len(cfg) > 0 {
		encoded, err := jsonMarshal(cfg)
		if err != nil {
			return RoomResult{}, fmt.Errorf("meet: encode room config: %w", err)
		}
		configRaw = encoded
	}

	res, _, err := c.CreateSpace(ctx, CreateSpaceParams{Config: configRaw})
	out := RoomResult{
		LogID:  res.LogID,
		LogIDs: appendLogID(nil, res.LogID),
		Raw:    res.Data,
		Raws:   appendRaw(nil, res.Data),
	}
	if err != nil {
		return out, err
	}

	obj, ok := unwrapObject(res.Data, "space", "data", "response_data")
	if !ok {
		return out, fmt.Errorf("%w: expected JSON object", ErrUnrecognizedResponse)
	}

	out.Name = firstString(obj, "name")
	out.MeetingURI = firstString(obj, "meetingUri", "meeting_uri")
	out.MeetingCode = firstString(obj, "meetingCode", "meeting_code")
	if cfgObj, hasCfg := nestedObject(obj, "config"); hasCfg {
		out.AccessType = firstString(cfgObj, "accessType", "access_type")
	}
	if out.Name != "" {
		out.SpaceID = stripPrefix(out.Name, "spaces/")
	}

	if out.Name == "" && out.MeetingURI == "" {
		return out, ErrRoomResultUncertain
	}

	if len(coHosts) > 0 {
		if out.Name == "" {
			return out, errors.New("meet: space created without resource name; cannot add co-hosts")
		}
		parent := normalizeSpaceName(out.Name)
		for _, email := range coHosts {
			mRes, _, mErr := c.CreateMember(ctx, CreateMemberParams{
				Parent: parent,
				Email:  email,
				Role:   "COHOST",
			})
			out.LogIDs = appendLogID(out.LogIDs, mRes.LogID)
			out.CoHostRaws = appendRaw(out.CoHostRaws, mRes.Data)
			out.Raws = appendRaw(out.Raws, mRes.Data)
			if mErr != nil {
				return out, fmt.Errorf("meet: add co-host %s: %w", email, mErr)
			}
			member := MemberSummary{Email: email, Role: "COHOST"}
			if mObj, mOK := unwrapObject(mRes.Data, "member", "data", "response_data"); mOK {
				if name := firstString(mObj, "name"); name != "" {
					member.Name = name
				}
				if gotEmail := firstString(mObj, "email"); gotEmail != "" {
					member.Email = gotEmail
				}
				if role := firstString(mObj, "role"); role != "" {
					member.Role = role
				}
			}
			out.CoHostsAdded = append(out.CoHostsAdded, member)
		}
	}

	return out, nil
}

// buildSpaceConfig translates CreateRoomRequest options into a Google Meet
// space config map.
func buildSpaceConfig(req CreateRoomRequest) map[string]any {
	cfg := map[string]any{}
	if v := strings.TrimSpace(req.AccessType); v != "" {
		cfg["accessType"] = v
	}
	if v := strings.TrimSpace(req.EntryPointAccess); v != "" {
		cfg["entryPointAccess"] = v
	}
	if v := strings.TrimSpace(req.Moderation); v != "" {
		cfg["moderation"] = v
	}
	artifact := map[string]any{}
	if req.AutoRecording != nil {
		artifact["recordingConfig"] = map[string]any{
			"autoRecordingGeneration": boolOnOff(*req.AutoRecording),
		}
	}
	if req.AutoTranscription != nil {
		artifact["transcriptionConfig"] = map[string]any{
			"autoTranscriptionGeneration": boolOnOff(*req.AutoTranscription),
		}
	}
	if req.AutoSmartNotes != nil {
		artifact["smartNotesConfig"] = map[string]any{
			"autoSmartNotesGeneration": boolOnOff(*req.AutoSmartNotes),
		}
	}
	if len(artifact) > 0 {
		cfg["artifactConfig"] = artifact
	}
	return cfg
}

// boolOnOff converts a boolean toggle to Google Meet's "ON"/"OFF" enum string.
func boolOnOff(v bool) string {
	if v {
		return "ON"
	}
	return "OFF"
}

// LatestConferenceRequest configures [Client.LatestConference].
type LatestConferenceRequest struct {
	// SpaceName filters by space resource name ("spaces/{id}") or raw space ID.
	SpaceName string
	// MeetingCode filters by meeting code (for example, "abc-defg-hij").
	MeetingCode string
	// Filter is a raw EBNF filter expression. Cannot be combined with SpaceName
	// or MeetingCode.
	Filter string
	// PageSize optionally limits the number of conference records fetched.
	PageSize int64
}

// ConferenceSummary describes a single Google Meet conference record.
type ConferenceSummary struct {
	// Name is the resource name (conferenceRecords/{id}).
	Name string
	// ID is the raw conference record identifier without "conferenceRecords/".
	ID string
	// Space is the space resource name associated with the conference.
	Space string
	// StartTime is when the conference started.
	StartTime time.Time
	// EndTime is when the conference ended (zero when still active).
	EndTime time.Time
	// Active reports whether the conference has no recorded end time.
	Active bool
}

// ConferenceResult holds the conference returned by [Client.LatestConference].
type ConferenceResult struct {
	// Conference is the most recent matching conference record.
	Conference ConferenceSummary
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw holds the raw JSON payload returned by Google Meet.
	Raw json.RawMessage
}

// LatestConference retrieves the most recent Google Meet conference record
// matching the optional filter criteria, selecting by StartTime rather than
// relying on provider ordering.
func (c *Client) LatestConference(ctx context.Context, req LatestConferenceRequest) (ConferenceResult, error) {
	if req.PageSize < 0 {
		return ConferenceResult{}, errors.New("meet: page_size must not be negative")
	}
	filter, err := buildConferenceFilter(req)
	if err != nil {
		return ConferenceResult{}, err
	}

	params := ListConferenceRecordsParams{Filter: filter}
	if req.PageSize > 0 {
		ps := req.PageSize
		params.PageSize = &ps
	}

	res, _, err := c.ListConferenceRecords(ctx, params)
	out := ConferenceResult{LogID: res.LogID, Raw: res.Data}
	if err != nil {
		return out, err
	}

	items, _, err := extractListPage(res.Data, "conferenceRecords", "conference_records", "items")
	if err != nil {
		return out, err
	}
	if len(items) == 0 {
		return out, ErrConferenceNotFound
	}

	var latest ConferenceSummary
	for i, item := range items {
		rec := parseConferenceSummary(item)
		if i == 0 || rec.StartTime.After(latest.StartTime) {
			latest = rec
		}
	}
	out.Conference = latest
	return out, nil
}

// buildConferenceFilter composes the EBNF filter for LatestConference.
func buildConferenceFilter(req LatestConferenceRequest) (string, error) {
	rawFilter := strings.TrimSpace(req.Filter)
	spaceName := strings.TrimSpace(req.SpaceName)
	meetingCode := strings.TrimSpace(req.MeetingCode)
	if rawFilter != "" && (spaceName != "" || meetingCode != "") {
		return "", errors.New("meet: filter cannot be combined with space_name or meeting_code")
	}
	if rawFilter != "" {
		return rawFilter, nil
	}
	var parts []string
	if spaceName != "" {
		parts = append(parts, fmt.Sprintf(`space.name = %q`, normalizeSpaceName(spaceName)))
	}
	if meetingCode != "" {
		parts = append(parts, fmt.Sprintf(`space.meeting_code = %q`, meetingCode))
	}
	return strings.Join(parts, " AND "), nil
}

// parseConferenceSummary extracts a ConferenceSummary from a decoded JSON object.
func parseConferenceSummary(obj map[string]json.RawMessage) ConferenceSummary {
	name := firstString(obj, "name")
	start := parseTimeField(obj, "startTime", "start_time")
	end := parseTimeField(obj, "endTime", "end_time")
	return ConferenceSummary{
		Name:      name,
		ID:        stripPrefix(name, "conferenceRecords/"),
		Space:     firstString(obj, "space"),
		StartTime: start,
		EndTime:   end,
		Active:    !start.IsZero() && end.IsZero(),
	}
}

// AttendanceRequest configures [Client.AttendanceReport].
type AttendanceRequest struct {
	// ConferenceRecordID is the conference record ID or resource name
	// ("conferenceRecords/{id}"). Required.
	ConferenceRecordID string
	// MaxPages caps the number of pages fetched per list endpoint (default 50).
	MaxPages int
	// PageSize optionally sets the requested page size per list call.
	PageSize int64
	// Now is the reference timestamp used to compute elapsed time for ongoing
	// sessions that have no end time. Defaults to time.Now().UTC().
	Now time.Time
}

// SessionInterval represents a single participant join/leave session.
type SessionInterval struct {
	// Name is the participant session resource name when available.
	Name string
	// StartTime is when the session started.
	StartTime time.Time
	// EndTime is when the session ended (zero when still ongoing; set to the
	// conference end time when EndEstimated is true).
	EndTime time.Time
	// Ongoing reports whether the session has no recorded end time and the
	// conference itself has not ended.
	Ongoing bool
	// EndEstimated reports whether EndTime was estimated from the conference
	// record's end time because the session had no recorded leave time.
	EndEstimated bool
}

// AttendanceEntry aggregates presence and total duration for one participant.
type AttendanceEntry struct {
	// ParticipantName is the participant resource name.
	ParticipantName string
	// ParticipantID is the raw participant identifier.
	ParticipantID string
	// DisplayName is the participant display name when available.
	DisplayName string
	// Email is the participant email address when available.
	Email string
	// UserType classifies the identity: "signedin", "anonymous", "phone", or "".
	UserType string
	// FirstJoin is the earliest recorded join time.
	FirstJoin time.Time
	// LastLeave is the latest recorded leave time (zero if still ongoing).
	LastLeave time.Time
	// TotalDuration is the merged duration across all sessions, counting
	// overlapping sessions only once.
	TotalDuration time.Duration
	// Ongoing reports whether any session for this participant is still ongoing
	// in an active conference.
	Ongoing bool
	// EndEstimated reports whether any session end time was estimated from the
	// conference end time.
	EndEstimated bool
	// Sessions holds the individual join/leave sessions sorted by StartTime.
	Sessions []SessionInterval
}

// AttendanceResult holds the attendance report returned by
// [Client.AttendanceReport].
type AttendanceResult struct {
	// ConferenceRecordID is the normalized conference record ID.
	ConferenceRecordID string
	// ConferenceEndTime is the conference end time reported by Google Meet, or
	// zero when the conference is still active.
	ConferenceEndTime time.Time
	// Entries lists attendance details for each participant.
	Entries []AttendanceEntry
	// PagesRead is the total number of list pages fetched.
	PagesRead int
	// Truncated reports whether pagination stopped because MaxPages was reached
	// while more pages remained available.
	Truncated bool
	// LogIDs collects the Composio execution log IDs of all calls made.
	LogIDs []string
	// Raw holds the raw JSON payload returned by the last tool execution.
	Raw json.RawMessage
	// Raws collects the raw JSON payload returned by every tool execution in order.
	Raws []json.RawMessage
}

// AttendanceReport reads the conference record once, then lists all
// participants and their sessions, computing each participant's total presence
// duration without double-counting overlapping sessions.
//
// A session without an end time is marked Ongoing only when the conference
// itself has not ended. If the conference already has an end time, open
// sessions are capped at that conference end time with EndEstimated set to
// true and never counted up to Now.
//
// If pagination fails or a cursor repeats partway through, AttendanceReport
// returns the entries already collected alongside the error.
func (c *Client) AttendanceReport(ctx context.Context, req AttendanceRequest) (AttendanceResult, error) {
	recordID := stripPrefix(strings.TrimSpace(req.ConferenceRecordID), "conferenceRecords/")
	if recordID == "" {
		return AttendanceResult{}, errors.New("meet: conference_record_id is required")
	}
	if req.MaxPages < 0 {
		return AttendanceResult{}, errors.New("meet: max_pages must not be negative")
	}
	if req.PageSize < 0 {
		return AttendanceResult{}, errors.New("meet: page_size must not be negative")
	}
	maxPages := req.MaxPages
	if maxPages == 0 {
		maxPages = defaultMaxPages
	}
	now := req.Now
	if now.IsZero() {
		now = time.Now().UTC()
	}

	out := AttendanceResult{ConferenceRecordID: recordID}
	parent := "conferenceRecords/" + recordID

	confRes, _, confErr := c.GetConferenceRecord(ctx, GetConferenceRecordParams{Name: parent})
	out.LogIDs = appendLogID(out.LogIDs, confRes.LogID)
	out.Raw = confRes.Data
	out.Raws = appendRaw(out.Raws, confRes.Data)
	if confErr != nil {
		return out, confErr
	}
	confObj, ok := unwrapObject(confRes.Data, "conferenceRecord", "conference_record", "data", "response_data")
	if !ok {
		return out, fmt.Errorf("%w: expected JSON object for conference record", ErrUnrecognizedResponse)
	}
	confEnd := parseConferenceSummary(confObj).EndTime
	out.ConferenceEndTime = confEnd

	participants, pPages, pTrunc, pLogIDs, pRaws, err := c.fetchAllParticipants(ctx, parent, maxPages, req.PageSize)
	out.PagesRead += pPages
	out.Truncated = out.Truncated || pTrunc
	out.LogIDs = append(out.LogIDs, pLogIDs...)
	out.Raws = append(out.Raws, pRaws...)
	if len(pRaws) > 0 {
		out.Raw = pRaws[len(pRaws)-1]
	}

	for _, p := range participants {
		entry := parseParticipantBase(p)
		if entry.ParticipantID == "" {
			return out, fmt.Errorf("%w: participant missing resource name", ErrUnrecognizedResponse)
		}
		sessions, sPages, sTrunc, sLogIDs, sRaws, sErr := c.fetchParticipantSessions(ctx, recordID, entry.ParticipantID, maxPages, req.PageSize)
		out.PagesRead += sPages
		out.Truncated = out.Truncated || sTrunc
		out.LogIDs = append(out.LogIDs, sLogIDs...)
		out.Raws = append(out.Raws, sRaws...)
		if len(sRaws) > 0 {
			out.Raw = sRaws[len(sRaws)-1]
		}
		applySessions(&entry, sessions, confEnd, now)
		out.Entries = append(out.Entries, entry)
		if sErr != nil {
			return out, sErr
		}
	}

	if err != nil {
		return out, err
	}
	return out, nil
}

// fetchAllParticipants paginates ListParticipants up to maxPages, stopping on
// repeated cursors and returning partial items on error.
func (c *Client) fetchAllParticipants(ctx context.Context, parent string, maxPages int, pageSize int64) ([]map[string]json.RawMessage, int, bool, []string, []json.RawMessage, error) {
	var all []map[string]json.RawMessage
	var logIDs []string
	var raws []json.RawMessage
	seenTokens := map[string]struct{}{}
	token := ""
	pages := 0

	for pages < maxPages {
		params := ListParticipantsParams{Parent: parent, PageToken: token}
		if pageSize > 0 {
			ps := pageSize
			params.PageSize = &ps
		}
		res, _, err := c.ListParticipants(ctx, params)
		logIDs = appendLogID(logIDs, res.LogID)
		raws = appendRaw(raws, res.Data)
		if err != nil {
			return all, pages, false, logIDs, raws, err
		}
		items, nextToken, err := extractListPage(res.Data, "participants", "items")
		if err != nil {
			return all, pages, false, logIDs, raws, err
		}
		pages++
		all = append(all, items...)
		if nextToken == "" {
			return all, pages, false, logIDs, raws, nil
		}
		if _, dup := seenTokens[nextToken]; dup || nextToken == token {
			return all, pages, false, logIDs, raws, ErrRepeatedPageToken
		}
		seenTokens[nextToken] = struct{}{}
		token = nextToken
	}

	return all, pages, true, logIDs, raws, nil
}

// fetchParticipantSessions paginates ListParticipantSessions up to maxPages.
func (c *Client) fetchParticipantSessions(ctx context.Context, recordID, participantID string, maxPages int, pageSize int64) ([]SessionInterval, int, bool, []string, []json.RawMessage, error) {
	var all []SessionInterval
	var logIDs []string
	var raws []json.RawMessage
	seenTokens := map[string]struct{}{}
	token := ""
	pages := 0

	for pages < maxPages {
		params := ListParticipantSessionsParams{
			ConferenceRecordID: recordID,
			ParticipantID:      participantID,
			PageToken:          token,
		}
		if pageSize > 0 {
			ps := pageSize
			params.PageSize = &ps
		}
		res, _, err := c.ListParticipantSessions(ctx, params)
		logIDs = appendLogID(logIDs, res.LogID)
		raws = appendRaw(raws, res.Data)
		if err != nil {
			return all, pages, false, logIDs, raws, err
		}
		items, nextToken, err := extractListPage(res.Data, "participantSessions", "participant_sessions", "sessions", "items")
		if err != nil {
			return all, pages, false, logIDs, raws, err
		}
		pages++
		for _, item := range items {
			start := parseTimeField(item, "startTime", "start_time")
			end := parseTimeField(item, "endTime", "end_time")
			all = append(all, SessionInterval{
				Name:      firstString(item, "name"),
				StartTime: start,
				EndTime:   end,
				Ongoing:   !start.IsZero() && end.IsZero(),
			})
		}
		if nextToken == "" {
			return all, pages, false, logIDs, raws, nil
		}
		if _, dup := seenTokens[nextToken]; dup || nextToken == token {
			return all, pages, false, logIDs, raws, ErrRepeatedPageToken
		}
		seenTokens[nextToken] = struct{}{}
		token = nextToken
	}

	return all, pages, true, logIDs, raws, nil
}

// parseParticipantBase extracts identity and top-level timestamps from a
// decoded Google Meet participant object.
func parseParticipantBase(obj map[string]json.RawMessage) AttendanceEntry {
	name := firstString(obj, "name")
	entry := AttendanceEntry{
		ParticipantName: name,
		ParticipantID:   extractTailID(name, "/participants/"),
		DisplayName:     firstString(obj, "displayName", "display_name"),
		Email:           firstString(obj, "email"),
		FirstJoin:       parseTimeField(obj, "earliestStartTime", "earliest_start_time"),
		LastLeave:       parseTimeField(obj, "latestEndTime", "latest_end_time"),
	}
	if sub, ok := nestedObject(obj, "signedinUser", "signedin_user"); ok {
		entry.UserType = "signedin"
		if dn := firstString(sub, "displayName", "display_name"); dn != "" {
			entry.DisplayName = dn
		}
		if em := firstString(sub, "email"); em != "" {
			entry.Email = em
		}
	} else if sub, ok := nestedObject(obj, "anonymousUser", "anonymous_user"); ok {
		entry.UserType = "anonymous"
		if dn := firstString(sub, "displayName", "display_name"); dn != "" {
			entry.DisplayName = dn
		}
	} else if sub, ok := nestedObject(obj, "phoneUser", "phone_user"); ok {
		entry.UserType = "phone"
		if dn := firstString(sub, "displayName", "display_name"); dn != "" {
			entry.DisplayName = dn
		}
	}
	return entry
}

// applySessions attaches sessions to entry, updates FirstJoin/LastLeave/Ongoing/
// EndEstimated, and computes TotalDuration by merging overlapping intervals.
// When confEnd is non-zero, sessions without an end time are capped at confEnd
// with EndEstimated set to true instead of being marked Ongoing or counted to now.
func applySessions(entry *AttendanceEntry, sessions []SessionInterval, confEnd, now time.Time) {
	if len(sessions) == 0 {
		if !entry.FirstJoin.IsZero() && entry.LastLeave.IsZero() {
			if confEnd.IsZero() {
				entry.Ongoing = true
			} else {
				entry.EndEstimated = true
				entry.LastLeave = confEnd
			}
		}
		return
	}

	for i := range sessions {
		if sessions[i].Ongoing && !confEnd.IsZero() {
			sessions[i].Ongoing = false
			sessions[i].EndEstimated = true
			sessions[i].EndTime = confEnd
		}
	}

	sort.SliceStable(sessions, func(i, j int) bool {
		if sessions[i].StartTime.IsZero() {
			return false
		}
		if sessions[j].StartTime.IsZero() {
			return true
		}
		return sessions[i].StartTime.Before(sessions[j].StartTime)
	})
	entry.Sessions = sessions

	type span struct {
		start time.Time
		end   time.Time
	}
	spans := make([]span, 0, len(sessions))
	for _, s := range sessions {
		if s.StartTime.IsZero() {
			continue
		}
		if entry.FirstJoin.IsZero() || s.StartTime.Before(entry.FirstJoin) {
			entry.FirstJoin = s.StartTime
		}
		if s.EndEstimated {
			entry.EndEstimated = true
		}
		if s.Ongoing {
			entry.Ongoing = true
			if now.After(s.StartTime) {
				spans = append(spans, span{start: s.StartTime, end: now})
			}
			continue
		}
		if s.EndTime.After(entry.LastLeave) {
			entry.LastLeave = s.EndTime
		}
		if s.EndTime.After(s.StartTime) {
			spans = append(spans, span{start: s.StartTime, end: s.EndTime})
		}
	}
	if entry.Ongoing {
		entry.LastLeave = time.Time{}
	}
	if len(spans) == 0 {
		return
	}

	sort.Slice(spans, func(i, j int) bool {
		if spans[i].start.Equal(spans[j].start) {
			return spans[i].end.Before(spans[j].end)
		}
		return spans[i].start.Before(spans[j].start)
	})

	curStart, curEnd := spans[0].start, spans[0].end
	var total time.Duration
	for _, sp := range spans[1:] {
		if !sp.start.After(curEnd) {
			if sp.end.After(curEnd) {
				curEnd = sp.end
			}
			continue
		}
		total += curEnd.Sub(curStart)
		curStart, curEnd = sp.start, sp.end
	}
	total += curEnd.Sub(curStart)
	entry.TotalDuration = total
}

// TranscriptRequest configures [Client.FullTranscript].
type TranscriptRequest struct {
	// ConferenceRecordID is the conference record ID or resource name
	// ("conferenceRecords/{id}"). Required.
	ConferenceRecordID string
	// TranscriptID optionally selects a specific transcript. When empty,
	// FullTranscript lists transcripts for the conference and picks the latest.
	TranscriptID string
	// MaxPages caps the number of pages fetched (default 100).
	MaxPages int
	// PageSize optionally sets the requested page size per list call.
	PageSize int64
	// ResolveSpeakers optionally fetches conference participants to populate
	// SpeakerName on each [TranscriptLine].
	ResolveSpeakers bool
}

// TranscriptLine holds a single spoken segment from a Google Meet transcript.
type TranscriptLine struct {
	// Name is the transcript entry resource name.
	Name string
	// Participant is the participant resource name of the speaker.
	Participant string
	// SpeakerName is the resolved speaker display name when available.
	SpeakerName string
	// Text is the spoken text preserved verbatim without trimming.
	Text string
	// LanguageCode is the BCP-47 language code reported for the segment.
	LanguageCode string
	// StartTime is when the spoken segment started.
	StartTime time.Time
	// EndTime is when the spoken segment ended.
	EndTime time.Time
}

// TranscriptResult holds the complete ordered transcript returned by
// [Client.FullTranscript].
type TranscriptResult struct {
	// ConferenceRecordID is the normalized conference record ID.
	ConferenceRecordID string
	// TranscriptID is the normalized transcript ID.
	TranscriptID string
	// State is the transcript generation state (for example, "FILE_GENERATED").
	State string
	// DocsDocumentID is the Google Docs document ID when exported.
	DocsDocumentID string
	// ExportURI is the Google Docs export URL when available.
	ExportURI string
	// Entries lists all spoken segments sorted chronologically by StartTime.
	Entries []TranscriptLine
	// PagesRead is the number of transcript entry pages fetched.
	PagesRead int
	// Truncated reports whether pagination stopped because MaxPages was reached
	// while more pages remained available.
	Truncated bool
	// LogIDs collects the Composio execution log IDs of all calls made.
	LogIDs []string
	// Raw holds the raw JSON payload returned by the last tool execution.
	Raw json.RawMessage
	// Raws collects the raw JSON payload returned by every tool execution in order.
	Raws []json.RawMessage
}

// FullTranscript retrieves all pages of a conference transcript, sorts dated
// spoken segments chronologically by StartTime while keeping segments with
// missing or invalid timestamps in their arrival position, preserves spoken
// text verbatim, and optionally resolves speaker names via conference
// participants.
//
// If pagination or speaker resolution fails partway through, FullTranscript
// returns the entries already read alongside the error.
func (c *Client) FullTranscript(ctx context.Context, req TranscriptRequest) (TranscriptResult, error) {
	recordID := stripPrefix(strings.TrimSpace(req.ConferenceRecordID), "conferenceRecords/")
	if recordID == "" {
		return TranscriptResult{}, errors.New("meet: conference_record_id is required")
	}
	if req.MaxPages < 0 {
		return TranscriptResult{}, errors.New("meet: max_pages must not be negative")
	}
	if req.PageSize < 0 {
		return TranscriptResult{}, errors.New("meet: page_size must not be negative")
	}
	maxPages := req.MaxPages
	if maxPages == 0 {
		maxPages = defaultTranscriptMaxPages
	}

	out := TranscriptResult{
		ConferenceRecordID: recordID,
		TranscriptID:       extractTailID(strings.TrimSpace(req.TranscriptID), "/transcripts/"),
	}

	if out.TranscriptID == "" {
		transcripts, _, tTrunc, tLogIDs, tRaws, err := c.fetchAllTranscripts(ctx, recordID, maxPages, req.PageSize)
		out.Truncated = out.Truncated || tTrunc
		out.LogIDs = append(out.LogIDs, tLogIDs...)
		out.Raws = append(out.Raws, tRaws...)
		if len(tRaws) > 0 {
			out.Raw = tRaws[len(tRaws)-1]
		}
		if err != nil {
			return out, err
		}
		if len(transcripts) == 0 {
			return out, ErrTranscriptNotFound
		}
		chosen := transcripts[0]
		chosenStart := parseTimeField(chosen, "startTime", "start_time")
		for _, item := range transcripts[1:] {
			st := parseTimeField(item, "startTime", "start_time")
			if st.After(chosenStart) {
				chosen = item
				chosenStart = st
			}
		}
		out.TranscriptID = extractTailID(firstString(chosen, "name"), "/transcripts/")
		out.State = firstString(chosen, "state")
		if dest, ok := nestedObject(chosen, "docsDestination", "docs_destination"); ok {
			out.DocsDocumentID = firstString(dest, "document")
			out.ExportURI = firstString(dest, "exportUri", "export_uri")
		}
		if out.TranscriptID == "" {
			return out, fmt.Errorf("%w: transcript missing name", ErrUnrecognizedResponse)
		}
	} else {
		trName := "conferenceRecords/" + recordID + "/transcripts/" + out.TranscriptID
		gRes, _, err := c.GetTranscript(ctx, GetTranscriptParams{Name: trName})
		out.LogIDs = appendLogID(out.LogIDs, gRes.LogID)
		out.Raw = gRes.Data
		out.Raws = appendRaw(out.Raws, gRes.Data)
		if err != nil {
			return out, err
		}
		tObj, ok := unwrapObject(gRes.Data, "transcript", "data", "response_data")
		if !ok {
			return out, fmt.Errorf("%w: expected JSON object for transcript", ErrUnrecognizedResponse)
		}
		out.State = firstString(tObj, "state")
		if dest, ok := nestedObject(tObj, "docsDestination", "docs_destination"); ok {
			out.DocsDocumentID = firstString(dest, "document")
			out.ExportURI = firstString(dest, "exportUri", "export_uri")
		}
	}

	seenTokens := map[string]struct{}{}
	token := ""
	for out.PagesRead < maxPages {
		params := ListTranscriptEntriesParams{
			ConferenceRecordID: recordID,
			TranscriptID:       out.TranscriptID,
			PageToken:          token,
		}
		if req.PageSize > 0 {
			ps := req.PageSize
			params.PageSize = &ps
		}
		res, _, err := c.ListTranscriptEntries(ctx, params)
		out.LogIDs = appendLogID(out.LogIDs, res.LogID)
		out.Raw = res.Data
		out.Raws = appendRaw(out.Raws, res.Data)
		if err != nil {
			sortTranscriptEntries(out.Entries)
			return out, err
		}
		items, nextToken, err := extractListPage(res.Data, "transcriptEntries", "transcript_entries", "entries", "items")
		if err != nil {
			sortTranscriptEntries(out.Entries)
			return out, err
		}
		out.PagesRead++
		for _, item := range items {
			out.Entries = append(out.Entries, TranscriptLine{
				Name:         firstString(item, "name"),
				Participant:  firstString(item, "participant"),
				SpeakerName:  firstString(item, "speaker", "speakerName", "speaker_name"),
				Text:         verbatimString(item, "text"),
				LanguageCode: firstString(item, "languageCode", "language_code"),
				StartTime:    parseTimeField(item, "startTime", "start_time"),
				EndTime:      parseTimeField(item, "endTime", "end_time"),
			})
		}
		if nextToken == "" {
			break
		}
		if _, dup := seenTokens[nextToken]; dup || nextToken == token {
			sortTranscriptEntries(out.Entries)
			return out, ErrRepeatedPageToken
		}
		seenTokens[nextToken] = struct{}{}
		token = nextToken
		if out.PagesRead == maxPages {
			out.Truncated = true
		}
	}

	sortTranscriptEntries(out.Entries)

	if req.ResolveSpeakers && len(out.Entries) > 0 {
		participants, _, _, pLogIDs, pRaws, pErr := c.fetchAllParticipants(ctx, "conferenceRecords/"+recordID, maxPages, req.PageSize)
		out.LogIDs = append(out.LogIDs, pLogIDs...)
		out.Raws = append(out.Raws, pRaws...)
		if len(pRaws) > 0 {
			out.Raw = pRaws[len(pRaws)-1]
		}
		speakers := map[string]string{}
		for _, p := range participants {
			entry := parseParticipantBase(p)
			if entry.DisplayName == "" {
				continue
			}
			if entry.ParticipantName != "" {
				speakers[entry.ParticipantName] = entry.DisplayName
			}
			if entry.ParticipantID != "" {
				speakers[entry.ParticipantID] = entry.DisplayName
			}
		}
		for i := range out.Entries {
			if out.Entries[i].SpeakerName != "" {
				continue
			}
			if name, ok := speakers[out.Entries[i].Participant]; ok {
				out.Entries[i].SpeakerName = name
			} else if id := extractTailID(out.Entries[i].Participant, "/participants/"); id != "" {
				if name, ok := speakers[id]; ok {
					out.Entries[i].SpeakerName = name
				}
			}
		}
		if pErr != nil {
			return out, pErr
		}
	}

	return out, nil
}

// fetchAllTranscripts paginates ListTranscripts up to maxPages, stopping on
// repeated cursors and returning partial items on error.
func (c *Client) fetchAllTranscripts(ctx context.Context, recordID string, maxPages int, pageSize int64) ([]map[string]json.RawMessage, int, bool, []string, []json.RawMessage, error) {
	var all []map[string]json.RawMessage
	var logIDs []string
	var raws []json.RawMessage
	seenTokens := map[string]struct{}{}
	token := ""
	pages := 0

	for pages < maxPages {
		params := ListTranscriptsParams{
			ConferenceRecordID: recordID,
			PageToken:          token,
		}
		if pageSize > 0 {
			ps := pageSize
			params.PageSize = &ps
		}
		res, _, err := c.ListTranscripts(ctx, params)
		logIDs = appendLogID(logIDs, res.LogID)
		raws = appendRaw(raws, res.Data)
		if err != nil {
			return all, pages, false, logIDs, raws, err
		}
		items, nextToken, err := extractListPage(res.Data, "transcripts", "items")
		if err != nil {
			return all, pages, false, logIDs, raws, err
		}
		pages++
		all = append(all, items...)
		if nextToken == "" {
			return all, pages, false, logIDs, raws, nil
		}
		if _, dup := seenTokens[nextToken]; dup || nextToken == token {
			return all, pages, false, logIDs, raws, ErrRepeatedPageToken
		}
		seenTokens[nextToken] = struct{}{}
		token = nextToken
	}

	return all, pages, true, logIDs, raws, nil
}

// sortTranscriptEntries orders dated spoken segments chronologically by
// StartTime while keeping segments with missing or invalid timestamps in their
// exact arrival positions.
func sortTranscriptEntries(entries []TranscriptLine) {
	datedIdx := make([]int, 0, len(entries))
	dated := make([]TranscriptLine, 0, len(entries))
	for i, e := range entries {
		if !e.StartTime.IsZero() {
			datedIdx = append(datedIdx, i)
			dated = append(dated, e)
		}
	}
	sort.SliceStable(dated, func(i, j int) bool {
		return dated[i].StartTime.Before(dated[j].StartTime)
	})
	for k, idx := range datedIdx {
		entries[idx] = dated[k]
	}
}

// RecordingsRequest configures [Client.ConferenceRecordings].
type RecordingsRequest struct {
	// ConferenceRecordID is the conference record ID or resource name
	// ("conferenceRecords/{id}"). Required.
	ConferenceRecordID string
	// MaxPages caps the number of pages fetched (default 50).
	MaxPages int
	// PageSize optionally sets the requested page size per list call.
	PageSize int64
}

// RecordingSummary describes a single Google Meet recording stored in Drive.
type RecordingSummary struct {
	// Name is the recording resource name.
	Name string
	// ID is the raw recording identifier.
	ID string
	// State is the recording generation state (for example, "FILE_GENERATED").
	State string
	// StartTime is when recording started.
	StartTime time.Time
	// EndTime is when recording ended.
	EndTime time.Time
	// DriveFileID is the Google Drive file ID of the MP4 recording when available.
	DriveFileID string
	// ExportURI is the Google Drive link to the recording when available.
	ExportURI string
}

// RecordingsResult holds the recordings returned by
// [Client.ConferenceRecordings].
type RecordingsResult struct {
	// ConferenceRecordID is the normalized conference record ID.
	ConferenceRecordID string
	// Recordings lists all fetched recording summaries.
	Recordings []RecordingSummary
	// PagesRead is the number of pages fetched.
	PagesRead int
	// Truncated reports whether pagination stopped because MaxPages was reached
	// while more pages remained available.
	Truncated bool
	// LogIDs collects the Composio execution log IDs of all calls made.
	LogIDs []string
	// Raw holds the raw JSON payload returned by the last tool execution.
	Raw json.RawMessage
	// Raws collects the raw JSON payload returned by every tool execution in order.
	Raws []json.RawMessage
}

// ConferenceRecordings lists all recordings for a conference record across
// pages, stopping at MaxPages or on a repeated cursor. Partial results are
// returned alongside any error.
func (c *Client) ConferenceRecordings(ctx context.Context, req RecordingsRequest) (RecordingsResult, error) {
	recordID := stripPrefix(strings.TrimSpace(req.ConferenceRecordID), "conferenceRecords/")
	if recordID == "" {
		return RecordingsResult{}, errors.New("meet: conference_record_id is required")
	}
	if req.MaxPages < 0 {
		return RecordingsResult{}, errors.New("meet: max_pages must not be negative")
	}
	if req.PageSize < 0 {
		return RecordingsResult{}, errors.New("meet: page_size must not be negative")
	}
	maxPages := req.MaxPages
	if maxPages == 0 {
		maxPages = defaultMaxPages
	}

	out := RecordingsResult{ConferenceRecordID: recordID}
	parent := "conferenceRecords/" + recordID
	seenTokens := map[string]struct{}{}
	token := ""

	for out.PagesRead < maxPages {
		params := ListRecordingsParams{Parent: parent, PageToken: token}
		if req.PageSize > 0 {
			ps := req.PageSize
			params.PageSize = &ps
		}
		res, _, err := c.ListRecordings(ctx, params)
		out.LogIDs = appendLogID(out.LogIDs, res.LogID)
		out.Raw = res.Data
		out.Raws = appendRaw(out.Raws, res.Data)
		if err != nil {
			return out, err
		}
		items, nextToken, err := extractListPage(res.Data, "recordings", "items")
		if err != nil {
			return out, err
		}
		out.PagesRead++
		for _, item := range items {
			name := firstString(item, "name")
			rec := RecordingSummary{
				Name:      name,
				ID:        extractTailID(name, "/recordings/"),
				State:     firstString(item, "state"),
				StartTime: parseTimeField(item, "startTime", "start_time"),
				EndTime:   parseTimeField(item, "endTime", "end_time"),
			}
			if dest, ok := nestedObject(item, "driveDestination", "drive_destination"); ok {
				rec.DriveFileID = firstString(dest, "file")
				rec.ExportURI = firstString(dest, "exportUri", "export_uri")
			}
			out.Recordings = append(out.Recordings, rec)
		}
		if nextToken == "" {
			return out, nil
		}
		if _, dup := seenTokens[nextToken]; dup || nextToken == token {
			return out, ErrRepeatedPageToken
		}
		seenTokens[nextToken] = struct{}{}
		token = nextToken
	}

	out.Truncated = true
	return out, nil
}

// EndConferenceRequest configures [Client.EndConference].
type EndConferenceRequest struct {
	// SpaceName is the space resource name ("spaces/{id}") or raw space ID.
	// Required.
	SpaceName string
	// ConfirmEndActive must be set to true to confirm disconnecting all active
	// participants. Leaving it false returns [ErrConfirmationRequired].
	ConfirmEndActive bool
}

// EndConferenceResult holds the result of [Client.EndConference].
type EndConferenceResult struct {
	// SpaceName is the normalized space resource name ("spaces/{id}").
	SpaceName string
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw holds the raw JSON payload returned by Google Meet.
	Raw json.RawMessage
}

// EndConference terminates an active Google Meet conference in the given space,
// immediately disconnecting all participants.
//
// This action cannot be undone and is never retried automatically. Callers must
// set ConfirmEndActive to true explicitly; otherwise EndConference returns
// [ErrConfirmationRequired] without calling the API.
func (c *Client) EndConference(ctx context.Context, req EndConferenceRequest) (EndConferenceResult, error) {
	if !req.ConfirmEndActive {
		return EndConferenceResult{}, ErrConfirmationRequired
	}
	space := normalizeSpaceName(req.SpaceName)
	if space == "" {
		return EndConferenceResult{}, errors.New("meet: space_name is required")
	}

	res, _, err := c.EndActiveConference(ctx, EndActiveConferenceParams{SpaceName: space})
	return EndConferenceResult{
		SpaceName: space,
		LogID:     res.LogID,
		Raw:       res.Data,
	}, err
}

// --- JSON & resource helpers ---

// normalizeSpaceName ensures a non-empty space identifier carries the "spaces/" prefix.
func normalizeSpaceName(s string) string {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" {
		return ""
	}
	if strings.HasPrefix(trimmed, "spaces/") {
		return trimmed
	}
	return "spaces/" + trimmed
}

// stripPrefix removes prefix from s when present.
func stripPrefix(s, prefix string) string {
	return strings.TrimPrefix(s, prefix)
}

// extractTailID returns the portion after marker when present, otherwise returns s.
func extractTailID(s, marker string) string {
	if idx := strings.LastIndex(s, marker); idx >= 0 {
		return s[idx+len(marker):]
	}
	return s
}

// appendLogID appends logID to dst when non-empty.
func appendLogID(dst []string, logID string) []string {
	if strings.TrimSpace(logID) != "" {
		return append(dst, logID)
	}
	return dst
}

// appendRaw appends a copy of raw to dst when non-empty.
func appendRaw(dst []json.RawMessage, raw json.RawMessage) []json.RawMessage {
	if len(bytes.TrimSpace(raw)) > 0 {
		return append(dst, bytes.Clone(raw))
	}
	return dst
}

// unwrapObject decodes raw as a JSON object, optionally unwrapping a single
// wrapper key (such as "data", "response_data", or a resource key).
func unwrapObject(raw json.RawMessage, wrappers ...string) (map[string]json.RawMessage, bool) {
	data := unwrapToolData(raw)
	if len(data) == 0 || data[0] != '{' {
		return nil, false
	}
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(data, &obj); err != nil {
		return nil, false
	}
	for _, key := range wrappers {
		if sub, ok := obj[key]; ok {
			if inner, ok := unwrapObject(sub); ok {
				return inner, true
			}
		}
	}
	return obj, true
}

// extractListPage decodes a paginated list response from raw, looking for one
// of listKeys (also checking inside "data" / "response_data" wrappers).
//
// An unrecognized shape or non-object item returns [ErrUnrecognizedResponse].
// A recognized list key with an empty array, or a page containing
// nextPageToken/next_page_token without items, is treated as a valid empty page.
func extractListPage(raw json.RawMessage, listKeys ...string) ([]map[string]json.RawMessage, string, error) {
	obj, ok := unwrapObject(raw, "data", "response_data")
	if !ok {
		return nil, "", fmt.Errorf("%w: expected JSON object", ErrUnrecognizedResponse)
	}

	nextToken := firstString(obj, "nextPageToken", "next_page_token")
	_, hasNextCamel := obj["nextPageToken"]
	_, hasNextSnake := obj["next_page_token"]

	var listRaw json.RawMessage
	foundList := false
	for _, k := range listKeys {
		if v, exists := obj[k]; exists {
			listRaw = bytes.TrimSpace(v)
			foundList = true
			break
		}
	}

	if !foundList {
		if hasNextCamel || hasNextSnake {
			return nil, nextToken, nil
		}
		return nil, "", fmt.Errorf("%w: missing expected list field", ErrUnrecognizedResponse)
	}

	if bytes.Equal(listRaw, []byte("null")) {
		return nil, nextToken, nil
	}

	var rawItems []json.RawMessage
	if err := json.Unmarshal(listRaw, &rawItems); err != nil {
		return nil, "", fmt.Errorf("%w: list field is not an array", ErrUnrecognizedResponse)
	}

	items := make([]map[string]json.RawMessage, 0, len(rawItems))
	for i, rawItem := range rawItems {
		itemObj, ok := unwrapObject(rawItem)
		if !ok {
			return nil, "", fmt.Errorf("%w: list item %d is not a JSON object", ErrUnrecognizedResponse, i)
		}
		items = append(items, itemObj)
	}
	return items, nextToken, nil
}

// nestedObject decodes the first matching key in obj as a JSON object.
func nestedObject(obj map[string]json.RawMessage, keys ...string) (map[string]json.RawMessage, bool) {
	for _, k := range keys {
		if v, ok := obj[k]; ok {
			if inner, ok := unwrapObject(v); ok {
				return inner, true
			}
		}
	}
	return nil, false
}

// firstString returns the first non-empty trimmed string value for keys in obj.
func firstString(obj map[string]json.RawMessage, keys ...string) string {
	for _, k := range keys {
		raw, ok := obj[k]
		if !ok {
			continue
		}
		var s string
		if err := json.Unmarshal(raw, &s); err == nil {
			if trimmed := strings.TrimSpace(s); trimmed != "" {
				return trimmed
			}
		}
	}
	return ""
}

// verbatimString returns the string value for key in obj without trimming
// whitespace, preserving user content verbatim.
func verbatimString(obj map[string]json.RawMessage, key string) string {
	raw, ok := obj[key]
	if !ok {
		return ""
	}
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		return s
	}
	return ""
}

// parseTimeField parses the first RFC3339 timestamp matching keys in obj.
func parseTimeField(obj map[string]json.RawMessage, keys ...string) time.Time {
	s := firstString(obj, keys...)
	if s == "" {
		return time.Time{}
	}
	if t, err := time.Parse(time.RFC3339Nano, s); err == nil {
		return t
	}
	return time.Time{}
}
