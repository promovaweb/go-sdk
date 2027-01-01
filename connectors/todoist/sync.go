package todoist

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strings"
)

// MaxSyncCommands is the maximum number of commands accepted in a single
// POST /api/v1/sync batch request, enforced client-side before sending.
const MaxSyncCommands = 100

// ErrSyncPartialFailure is matched via [errors.Is] when POST /api/v1/sync
// returns HTTP 200 OK but one or more commands in sync_status reported an
// error. Partial command failure never becomes overall success.
var ErrSyncPartialFailure = errors.New("todoist: sync batch completed with command errors")

// SyncService provides access to POST /api/v1/sync (documented separately from
// openapi.json at https://developer.todoist.com/api/v1/sync/overview.md).
type SyncService struct {
	// client is the parent Todoist API client.
	client *Client
}

// SyncCommand represents a single command executed inside a POST /api/v1/sync
// batch. Each command carries a stable UUID generated once and reused across
// network retries so Todoist's 14-day idempotency window prevents duplicate
// execution.
type SyncCommand struct {
	// Type is the Sync command name (for example, "item_add", "project_add",
	// "filter_add", "item_delete").
	Type string `json:"type"`
	// UUID is the client-generated idempotency UUID. If left empty when calling
	// [SyncService.Do], the SDK generates one once before sending and reuses it
	// on retries.
	UUID string `json:"uuid"`
	// TempID is an optional client-generated temporary ID for creation commands
	// that subsequent commands in the same batch may reference. Resolved real
	// IDs are returned in [SyncResponse.TempIDMapping].
	TempID string `json:"temp_id,omitempty"`
	// Args holds the command-specific parameter object.
	Args map[string]any `json:"args"`
}

// NewSyncCommand constructs a [SyncCommand] with a fresh UUID v4.
func NewSyncCommand(cmdType string, args map[string]any) (SyncCommand, error) {
	if strings.TrimSpace(cmdType) == "" {
		return SyncCommand{}, errors.New("todoist: sync command type is required")
	}
	id, err := NewUUID()
	if err != nil {
		return SyncCommand{}, err
	}
	if args == nil {
		args = map[string]any{}
	}
	return SyncCommand{
		Type: cmdType,
		UUID: id,
		Args: args,
	}, nil
}

// NewSyncCreateCommand constructs a creation [SyncCommand] with fresh UUID v4
// values for both UUID and TempID.
func NewSyncCreateCommand(cmdType string, args map[string]any) (SyncCommand, error) {
	cmd, err := NewSyncCommand(cmdType, args)
	if err != nil {
		return SyncCommand{}, err
	}
	tempID, err := NewUUID()
	if err != nil {
		return SyncCommand{}, err
	}
	cmd.TempID = tempID
	return cmd, nil
}

// SyncItemAdd builds an "item_add" creation command with fresh UUID and TempID.
func SyncItemAdd(args map[string]any) (SyncCommand, error) {
	return NewSyncCreateCommand("item_add", args)
}

// SyncItemUpdate builds an "item_update" command with a fresh UUID.
func SyncItemUpdate(args map[string]any) (SyncCommand, error) {
	return NewSyncCommand("item_update", args)
}

// SyncItemComplete builds an "item_complete" command with a fresh UUID.
func SyncItemComplete(id string) (SyncCommand, error) {
	return NewSyncCommand("item_complete", map[string]any{"id": id})
}

// SyncItemDelete builds an "item_delete" command with a fresh UUID.
//
// Destructive command: permanently deletes the task when executed via Sync.
func SyncItemDelete(id string) (SyncCommand, error) {
	return NewSyncCommand("item_delete", map[string]any{"id": id})
}

// SyncProjectAdd builds a "project_add" creation command with fresh UUID and
// TempID.
func SyncProjectAdd(args map[string]any) (SyncCommand, error) {
	return NewSyncCreateCommand("project_add", args)
}

// SyncProjectDelete builds a "project_delete" command with a fresh UUID.
//
// Destructive command: permanently deletes the project and its tasks when
// executed via Sync.
func SyncProjectDelete(id string) (SyncCommand, error) {
	return NewSyncCommand("project_delete", map[string]any{"id": id})
}

// SyncFilterAdd builds a "filter_add" creation command with fresh UUID and
// TempID (filters cannot be created via REST v1).
func SyncFilterAdd(name, query string, extra map[string]any) (SyncCommand, error) {
	args := make(map[string]any, len(extra)+2)
	for k, v := range extra {
		args[k] = v
	}
	args["name"] = name
	args["query"] = query
	return NewSyncCreateCommand("filter_add", args)
}

// SyncFilterUpdate builds a "filter_update" command with a fresh UUID.
func SyncFilterUpdate(id string, updates map[string]any) (SyncCommand, error) {
	args := make(map[string]any, len(updates)+1)
	for k, v := range updates {
		args[k] = v
	}
	args["id"] = id
	return NewSyncCommand("filter_update", args)
}

// SyncFilterDelete builds a "filter_delete" command with a fresh UUID.
//
// Destructive command: permanently deletes the filter when executed via Sync.
func SyncFilterDelete(id string) (SyncCommand, error) {
	return NewSyncCommand("filter_delete", map[string]any{"id": id})
}

// SyncShareProject builds a "share_project" command with a fresh UUID.
//
// External side effect: sends a project sharing invitation email to another
// person when executed via Sync.
func SyncShareProject(projectID, email string) (SyncCommand, error) {
	return NewSyncCommand("share_project", map[string]any{
		"project_id": projectID,
		"email":      email,
	})
}

// SyncRequest configures a POST /api/v1/sync call for full or incremental
// resource reads and/or batched command writes (at most 100 commands).
type SyncRequest struct {
	// SyncToken is "*" for a full sync, a previous [SyncResponse.SyncToken] for
	// an incremental sync, or empty for write-only command batches.
	SyncToken string
	// ResourceTypes lists resource types to read (for example, ["all"] or
	// ["projects", "items", "sections", "labels", "filters"]).
	ResourceTypes []string
	// Commands holds up to 100 commands to execute in order. Each command
	// receives a stable UUID before sending so retries remain idempotent.
	Commands []SyncCommand
}

// Filter represents a Todoist filter returned by Sync or template responses
// (FilterSyncView).
type Filter struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// ID is the filter identifier.
	ID string `json:"id"`
	// Name is the filter name.
	Name string `json:"name"`
	// Query is the Todoist filter query expression.
	Query string `json:"query"`
	// Color is the filter color identifier.
	Color string `json:"color"`
	// Description is the filter description.
	Description string `json:"description"`
	// ItemOrder is the filter order index.
	ItemOrder int `json:"item_order"`
	// OrderKey is the fractional indexing sort key.
	OrderKey string `json:"order_key,omitempty"`
	// IsFavorite reports whether the filter is marked as a favorite.
	IsFavorite bool `json:"is_favorite"`
	// IsFrozen reports whether the filter is frozen due to plan limits.
	IsFrozen bool `json:"is_frozen"`
	// IsDeleted reports whether the filter has been deleted.
	IsDeleted bool `json:"is_deleted"`
}

// UnmarshalJSON decodes a [Filter] while preserving unknown JSON fields.
func (f *Filter) UnmarshalJSON(data []byte) error {
	type alias Filter
	return unmarshalWithUnknown(data, (*alias)(f), &f.ExtraFields)
}

// MarshalJSON encodes f while preserving any unknown JSON fields.
func (f Filter) MarshalJSON() ([]byte, error) {
	type alias Filter
	return marshalWithUnknown(alias(f), f.ExtraFields)
}

// SyncCommandError describes a per-command failure reported inside
// [SyncResponse.SyncStatus] when a Sync batch returns HTTP 200 OK.
type SyncCommandError struct {
	// UUID is the command UUID that failed.
	UUID string `json:"-"`
	// ErrorMessage is the human-readable error string.
	ErrorMessage string `json:"error"`
	// ErrorCode is the numeric Todoist error code.
	ErrorCode int `json:"error_code"`
	// ErrorTag is the symbolic Todoist error tag.
	ErrorTag string `json:"error_tag"`
	// HTTPCode is the logical HTTP status code for this command.
	HTTPCode int `json:"http_code"`
	// ErrorExtra holds optional structured metadata.
	ErrorExtra json.RawMessage `json:"error_extra,omitempty"`
}

// SyncError is returned by [SyncService.Do] whenever one or more commands in
// sync_status did not succeed with "ok". It matches [ErrSyncPartialFailure]
// via [errors.Is].
type SyncError struct {
	// Failed lists the failed commands sorted by UUID.
	Failed []SyncCommandError
}

// Error implements the error interface.
func (e *SyncError) Error() string {
	if len(e.Failed) == 1 {
		f := e.Failed[0]
		return fmt.Sprintf("todoist: sync command %s failed (%s %d): %s", f.UUID, f.ErrorTag, f.ErrorCode, f.ErrorMessage)
	}
	return fmt.Sprintf("todoist: %d sync commands failed", len(e.Failed))
}

// Is reports whether target is [ErrSyncPartialFailure].
func (e *SyncError) Is(target error) bool {
	return target == ErrSyncPartialFailure
}

// SyncResponse is returned by [SyncService.Do] (POST /api/v1/sync).
type SyncResponse struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip
	// (including resource types not modeled as dedicated fields, such as
	// live_notifications, user_settings, or view_options).
	ExtraFields
	// SyncToken is the new incremental sync cursor to save for the next sync.
	SyncToken string `json:"sync_token"`
	// FullSync reports whether the response represents a full state snapshot.
	FullSync bool `json:"full_sync"`
	// TempIDMapping maps client-generated command temp_ids to server-assigned IDs.
	TempIDMapping map[string]string `json:"temp_id_mapping,omitempty"`
	// SyncStatus maps each command UUID to either `"ok"` or an error JSON object.
	SyncStatus map[string]json.RawMessage `json:"sync_status,omitempty"`
	// Projects holds synced projects when requested.
	Projects []Project `json:"projects,omitempty"`
	// Items holds synced tasks when requested.
	Items []Task `json:"items,omitempty"`
	// Sections holds synced sections when requested.
	Sections []Section `json:"sections,omitempty"`
	// Labels holds synced labels when requested.
	Labels []Label `json:"labels,omitempty"`
	// Filters holds synced filters when requested.
	Filters []Filter `json:"filters,omitempty"`
	// Notes holds synced task comments when requested.
	Notes []Comment `json:"notes,omitempty"`
	// ProjectNotes holds synced project comments when requested.
	ProjectNotes []Comment `json:"project_notes,omitempty"`
	// Reminders holds synced time-based reminders when requested.
	Reminders []Reminder `json:"reminders,omitempty"`
	// Folders holds synced workspace folders when requested.
	Folders []Folder `json:"folders,omitempty"`
	// Workspaces holds synced workspaces when requested.
	Workspaces []Workspace `json:"workspaces,omitempty"`
	// User holds the synced user profile when requested.
	User *User `json:"user,omitempty"`
}

// UnmarshalJSON decodes a [SyncResponse] while preserving unknown JSON fields.
func (r *SyncResponse) UnmarshalJSON(data []byte) error {
	type alias SyncResponse
	return unmarshalWithUnknown(data, (*alias)(r), &r.ExtraFields)
}

// MarshalJSON encodes r while preserving any unknown JSON fields.
func (r SyncResponse) MarshalJSON() ([]byte, error) {
	type alias SyncResponse
	return marshalWithUnknown(alias(r), r.ExtraFields)
}

// ResolveTempID returns the server-assigned ID mapped from tempID and true, or
// empty string and false if tempID is not in TempIDMapping.
func (r SyncResponse) ResolveTempID(tempID string) (string, bool) {
	if tempID == "" || r.TempIDMapping == nil {
		return "", false
	}
	realID, ok := r.TempIDMapping[tempID]
	return realID, ok
}

// Do executes a POST /api/v1/sync request.
//
// Validation and retries:
//   - Rejects batches with more than [MaxSyncCommands] (100) commands before
//     making any HTTP call.
//   - Generates a stable UUID v4 for any command whose UUID is empty and reuses
//     that exact UUID across network retries, making the batch idempotent under
//     Todoist's 14-day UUID deduplication window.
//   - Inspects every entry in sync_status: if any command did not return "ok",
//     Do returns both the populated [SyncResponse] and a [*SyncError] matching
//     [ErrSyncPartialFailure] so partial success never looks like full success.
func (s *SyncService) Do(ctx context.Context, req SyncRequest) (SyncResponse, *Response, error) {
	if len(req.Commands) > MaxSyncCommands {
		return SyncResponse{}, nil, fmt.Errorf("todoist: sync batch has %d commands, exceeding limit of %d", len(req.Commands), MaxSyncCommands)
	}

	form := url.Values{}
	if req.SyncToken != "" {
		form.Set("sync_token", req.SyncToken)
	}
	if len(req.ResourceTypes) > 0 {
		rtBytes, _ := json.Marshal(req.ResourceTypes)
		form.Set("resource_types", string(rtBytes))
	}

	var cmds []SyncCommand
	if len(req.Commands) > 0 {
		cmds = make([]SyncCommand, len(req.Commands))
		for i, c := range req.Commands {
			if strings.TrimSpace(c.Type) == "" {
				return SyncResponse{}, nil, fmt.Errorf("todoist: sync command at index %d has empty type", i)
			}
			if strings.TrimSpace(c.UUID) == "" {
				id, err := NewUUID()
				if err != nil {
					return SyncResponse{}, nil, err
				}
				c.UUID = id
			}
			cmds[i] = c
		}
		cmdBytes, err := json.Marshal(cmds)
		if err != nil {
			return SyncResponse{}, nil, fmt.Errorf("todoist: encode sync commands: %w", err)
		}
		form.Set("commands", string(cmdBytes))
	}

	var out SyncResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "sync"},
		rawBody:      []byte(form.Encode()),
		contentType:  "application/x-www-form-urlencoded",
		// Safe to retry on transient network failures because read-only syncs
		// have no writes and every command in cmds carries a stable UUID.
		retryable: true,
	}, &out)
	if err != nil {
		return SyncResponse{}, resp, err
	}

	if syncErr := inspectSyncStatus(out.SyncStatus); syncErr != nil {
		return out, resp, syncErr
	}
	return out, resp, nil
}

// inspectSyncStatus checks every entry in status and returns a [*SyncError] if
// any command did not complete with `"ok"`.
func inspectSyncStatus(status map[string]json.RawMessage) *SyncError {
	if len(status) == 0 {
		return nil
	}
	keys := make([]string, 0, len(status))
	for k := range status {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var failed []SyncCommandError
	for _, id := range keys {
		raw := bytes.TrimSpace(status[id])
		var okStr string
		if json.Unmarshal(raw, &okStr) == nil && okStr == "ok" {
			continue
		}
		cmdErr := SyncCommandError{UUID: id}
		if json.Unmarshal(raw, &cmdErr) != nil || (cmdErr.ErrorMessage == "" && cmdErr.ErrorCode == 0 && cmdErr.ErrorTag == "") {
			cmdErr.ErrorMessage = string(raw)
		}
		failed = append(failed, cmdErr)
	}
	if len(failed) == 0 {
		return nil
	}
	return &SyncError{Failed: failed}
}
