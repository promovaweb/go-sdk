package chatwoot

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
)

// DataExportsService handles Application API data export endpoints
// (/api/v1/accounts/{account_id}/data_exports).
type DataExportsService struct {
	// transport executes authenticated Application API HTTP requests.
	transport *transport
}

// DataExportInitiatedBy identifies the user who initiated a [DataExport].
type DataExportInitiatedBy struct {
	// ID is the initiating user identifier.
	ID int64 `json:"id,omitempty"`
	// Name is the initiating user's display name.
	Name string `json:"name,omitempty"`
	// Email is the initiating user's email address.
	Email string `json:"email,omitempty"`
}

// DataExport represents an asynchronous contact or conversation data export.
type DataExport struct {
	// ID is the data export identifier.
	ID int64 `json:"id"`
	// Name is the optional display name of the export job.
	Name string `json:"name,omitempty"`
	// Status is the job state (for example, "queued", "completed", "failed").
	Status string `json:"status,omitempty"`
	// DataType identifies the exported dataset ("contacts" or "conversations").
	DataType string `json:"data_type,omitempty"`
	// ExportType identifies the exported resource type when present.
	ExportType string `json:"export_type,omitempty"`
	// FileFormat is the output file format ("csv" or "zip").
	FileFormat string `json:"file_format,omitempty"`
	// FileURL is the download URL when present.
	FileURL string `json:"file_url,omitempty"`
	// Downloadable reports whether the export artifact is ready to download.
	Downloadable bool `json:"downloadable,omitempty"`
	// CanRetry reports whether a failed or stalled export can be retried.
	CanRetry bool `json:"can_retry,omitempty"`
	// CanRerun reports whether the legacy rerun endpoint is available.
	CanRerun bool `json:"can_rerun,omitempty"`
	// Stalled reports whether the export job is stalled.
	Stalled bool `json:"stalled,omitempty"`
	// ProcessedRecords is the number of processed records so far.
	ProcessedRecords int `json:"processed_records,omitempty"`
	// TotalRecords is the total number of records to export.
	TotalRecords int `json:"total_records,omitempty"`
	// ErrorMessage holds the failure reason when the job failed.
	ErrorMessage string `json:"error_message,omitempty"`
	// InitiatedBy holds metadata about the user who started the export.
	InitiatedBy *DataExportInitiatedBy `json:"initiated_by,omitempty"`
	// ExportOptions holds raw options applied to the export.
	ExportOptions json.RawMessage `json:"export_options,omitempty"`
	// StartedAt is when processing began.
	StartedAt Timestamp `json:"started_at,omitzero"`
	// CompletedAt is when processing finished.
	CompletedAt Timestamp `json:"completed_at,omitzero"`
	// ExpiresAt is when the artifact download expires.
	ExpiresAt Timestamp `json:"expires_at,omitzero"`
	// ArtifactsExpiredAt is when expired artifacts were purged.
	ArtifactsExpiredAt Timestamp `json:"artifacts_expired_at,omitzero"`
	// CreatedAt is when the export job was created.
	CreatedAt Timestamp `json:"created_at,omitzero"`
	// UpdatedAt is when the export job was last updated.
	UpdatedAt Timestamp `json:"updated_at,omitzero"`
	// Raw preserves additional fields returned by the server.
	Raw json.RawMessage `json:"-"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [DataExport] fields and preserves unknown JSON keys in Extra.
func (d *DataExport) UnmarshalJSON(data []byte) error {
	type alias DataExport
	return unmarshalWithExtra(data, (*alias)(d), &d.Extra)
}

// MarshalJSON encodes known [DataExport] fields merged with unknown fields preserved in Extra.
func (d DataExport) MarshalJSON() ([]byte, error) {
	type alias DataExport
	return marshalWithExtra(alias(d), d.Extra)
}

// DataExportCapacity holds concurrency and quota capacity counters returned by
// [DataExportsService.List].
type DataExportCapacity struct {
	// Limit is the maximum number of concurrent or allowed data exports.
	Limit int `json:"limit"`
	// InUse is the number of data export slots currently in use.
	InUse int `json:"in_use"`
}

// DataExportDateRange bounds a timestamp filter on [DataExportFilters].
type DataExportDateRange struct {
	// GTE is the inclusive lower bound timestamp (RFC 3339 or date string).
	GTE string `json:"gte,omitempty"`
	// LT is the exclusive upper bound timestamp (RFC 3339 or date string).
	LT string `json:"lt,omitempty"`
}

// DataExportFilters configures structured filter criteria for
// [DataExportsService.Create] and [DataExportsService.Preview].
type DataExportFilters struct {
	// AssigneeIDs filters conversations by assigned agent IDs.
	AssigneeIDs []int64 `json:"assignee_ids,omitempty"`
	// CreatedAt filters records by creation date range.
	CreatedAt *DataExportDateRange `json:"created_at,omitempty"`
	// InboxIDs filters records by inbox IDs.
	InboxIDs []int64 `json:"inbox_ids,omitempty"`
	// LabelIDs filters records by label IDs.
	LabelIDs []int64 `json:"label_ids,omitempty"`
	// Priorities filters conversations by priority values.
	Priorities []string `json:"priorities,omitempty"`
	// Statuses filters conversations by status values.
	Statuses []string `json:"statuses,omitempty"`
	// TeamIDs filters conversations by team IDs.
	TeamIDs []int64 `json:"team_ids,omitempty"`
}

// DataExportListResult holds the list of data exports and account capacity
// metadata returned by [DataExportsService.List].
type DataExportListResult struct {
	// Payload contains the returned export jobs.
	Payload []DataExport `json:"payload"`
	// HasMore reports whether older exports exist before the last item.
	HasMore bool `json:"has_more,omitempty"`
	// Capacity holds concurrency/quota capacity counters returned by Chatwoot.
	Capacity *DataExportCapacity `json:"capacity,omitempty"`
}

// DataExportCreate holds input fields for [DataExportsService.Create].
type DataExportCreate struct {
	// DataType selects "contacts" or "conversations".
	DataType string `json:"data_type"`
	// ScopeName optionally names the contact export scope.
	ScopeName *string `json:"scope_name,omitempty"`
	// Columns selects the ordered columns to export (conversation exports).
	Columns []string `json:"columns,omitempty"`
	// ColumnNames selects the ordered columns to export (contact exports).
	ColumnNames []string `json:"column_names,omitempty"`
	// Label filters contact exports by label.
	Label *string `json:"label,omitempty"`
	// Payload applies legacy contact filter predicates.
	Payload []FilterCondition `json:"payload,omitempty"`
	// Filters applies structured export filter criteria.
	Filters *DataExportFilters `json:"filters,omitempty"`
	// IncludeMessageHistory includes full conversation transcripts when true.
	IncludeMessageHistory *bool `json:"include_message_history,omitempty"`
}

// DataExportPreviewRequest holds input fields for [DataExportsService.Preview].
type DataExportPreviewRequest struct {
	// DataType selects "conversations" or "contacts".
	DataType string `json:"data_type,omitempty"`
	// Columns selects the ordered preview columns.
	Columns []string `json:"columns,omitempty"`
	// Filters applies structured export filter criteria.
	Filters *DataExportFilters `json:"filters,omitempty"`
	// IncludeMessageHistory includes message history when true.
	IncludeMessageHistory *bool `json:"include_message_history,omitempty"`
}

// DataExportPreviewResult holds the preview response returned by
// [DataExportsService.Preview].
type DataExportPreviewResult struct {
	// FileFormat is the resulting archive format ("csv" or "zip").
	FileFormat string `json:"file_format"`
	// Rows holds up to 5 preview rows as raw JSON objects.
	Rows []json.RawMessage `json:"rows"`
}

// DataExportDownload holds the signed download URL returned by
// [DataExportsService.Download].
type DataExportDownload struct {
	// DownloadURL is the temporary URL to download the export artifact.
	DownloadURL string `json:"download_url"`
}

// DataExportListOptions configures [DataExportsService.List].
type DataExportListOptions struct {
	// Status filters exports by job status.
	Status string
	// BeforeID paginates exports older than this export ID.
	BeforeID int64
}

// List lists data export jobs and capacity metadata in accountID
// (GET /api/v1/accounts/{account_id}/data_exports).
func (s *DataExportsService) List(ctx context.Context, accountID int64, opts DataExportListOptions) (DataExportListResult, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return DataExportListResult{}, nil, err
	}
	q := url.Values{}
	if opts.Status != "" {
		q.Set("status", opts.Status)
	}
	if opts.BeforeID > 0 {
		q.Set("before_id", strconv.FormatInt(opts.BeforeID, 10))
	}
	var out DataExportListResult
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "data_exports"},
		query:        q,
	}, &out)
	if err != nil {
		return DataExportListResult{}, resp, err
	}
	return out, resp, nil
}

// Create queues a new data export job
// (POST /api/v1/accounts/{account_id}/data_exports).
// This write operation is never retried automatically on failure.
func (s *DataExportsService) Create(ctx context.Context, accountID int64, in DataExportCreate) (DataExport, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return DataExport{}, nil, err
	}
	var raw json.RawMessage
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "data_exports"},
		body:         in,
	}, &raw)
	if err != nil {
		return DataExport{}, resp, err
	}
	var out DataExport
	_ = json.Unmarshal(raw, &out)
	out.Raw = raw
	return out, resp, nil
}

// Get retrieves exportID details
// (GET /api/v1/accounts/{account_id}/data_exports/{id}).
func (s *DataExportsService) Get(ctx context.Context, accountID, exportID int64) (DataExport, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return DataExport{}, nil, err
	}
	idSeg, err := formatID("export_id", exportID)
	if err != nil {
		return DataExport{}, nil, err
	}
	var raw json.RawMessage
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "data_exports", idSeg},
	}, &raw)
	if err != nil {
		return DataExport{}, resp, err
	}
	var out DataExport
	_ = json.Unmarshal(raw, &out)
	out.Raw = raw
	return out, resp, nil
}

// Download retrieves the signed download URL for a completed export
// (GET /api/v1/accounts/{account_id}/data_exports/{id}/download).
func (s *DataExportsService) Download(ctx context.Context, accountID, exportID int64) (DataExportDownload, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return DataExportDownload{}, nil, err
	}
	idSeg, err := formatID("export_id", exportID)
	if err != nil {
		return DataExportDownload{}, nil, err
	}
	var out DataExportDownload
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "data_exports", idSeg, "download"},
	}, &out)
	if err != nil {
		return DataExportDownload{}, resp, err
	}
	return out, resp, nil
}

// Retry retries a failed or stalled export job
// (POST /api/v1/accounts/{account_id}/data_exports/{id}/retry).
// This write operation is never retried automatically on failure.
func (s *DataExportsService) Retry(ctx context.Context, accountID, exportID int64) (DataExport, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return DataExport{}, nil, err
	}
	idSeg, err := formatID("export_id", exportID)
	if err != nil {
		return DataExport{}, nil, err
	}
	var raw json.RawMessage
	resp, err := s.transport.do(ctx, requestOptions{
		method:         http.MethodPost,
		pathSegments:   []string{"api", "v1", "accounts", accSeg, "data_exports", idSeg, "retry"},
		allowEmptyBody: true,
	}, &raw)
	if err != nil {
		return DataExport{}, resp, err
	}
	var out DataExport
	_ = json.Unmarshal(raw, &out)
	out.Raw = raw
	return out, resp, nil
}

// Preview returns sample rows and expected file format for a conversation export
// (POST /api/v1/accounts/{account_id}/data_exports/preview).
func (s *DataExportsService) Preview(ctx context.Context, accountID int64, in DataExportPreviewRequest) (DataExportPreviewResult, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return DataExportPreviewResult{}, nil, err
	}
	var out DataExportPreviewResult
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "data_exports", "preview"},
		body:         in,
	}, &out)
	if err != nil {
		return DataExportPreviewResult{}, resp, err
	}
	return out, resp, nil
}
