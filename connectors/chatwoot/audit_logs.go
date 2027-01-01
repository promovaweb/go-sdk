package chatwoot

import (
	"context"
	"encoding/json"
	"iter"
	"net/http"
	"net/url"
	"strconv"
)

// AuditLogsService handles Application API audit log endpoints
// (/api/v1/accounts/{account_id}/audit_logs).
type AuditLogsService struct {
	// transport executes authenticated Application API HTTP requests.
	transport *transport
}

// AuditLog represents a single account audit trail entry.
type AuditLog struct {
	// ID is the audit log entry identifier.
	ID int64 `json:"id"`
	// AuditableID is the affected record identifier.
	AuditableID int64 `json:"auditable_id,omitempty"`
	// AuditableType is the affected model class name.
	AuditableType string `json:"auditable_type,omitempty"`
	// Auditable holds the raw affected record summary when returned.
	Auditable json.RawMessage `json:"auditable,omitempty"`
	// AssociatedID is the optional associated parent record identifier.
	AssociatedID *int64 `json:"associated_id,omitempty"`
	// AssociatedType is the optional associated parent model class name.
	AssociatedType string `json:"associated_type,omitempty"`
	// Action is the performed operation (for example, "create", "update", "destroy").
	Action string `json:"action,omitempty"`
	// UserID is the acting user identifier.
	UserID int64 `json:"user_id,omitempty"`
	// UserType is the acting user class name.
	UserType string `json:"user_type,omitempty"`
	// Username is the acting user's name or email.
	Username string `json:"username,omitempty"`
	// Version is the sequential audit revision number.
	Version int `json:"version,omitempty"`
	// Comment is an optional audit annotation.
	Comment string `json:"comment,omitempty"`
	// RemoteAddress is the client IP address recorded for the action.
	RemoteAddress string `json:"remote_address,omitempty"`
	// Location is the optional geographic location derived from RemoteAddress.
	Location string `json:"location,omitempty"`
	// RequestUUID is the unique HTTP request correlation UUID.
	RequestUUID string `json:"request_uuid,omitempty"`
	// AuditedChanges holds the raw diff of changed attributes.
	AuditedChanges json.RawMessage `json:"audited_changes,omitempty"`
	// CreatedAt is when the audit entry was recorded.
	CreatedAt Timestamp `json:"created_at,omitzero"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [AuditLog] fields and preserves unknown JSON keys in Extra.
func (a *AuditLog) UnmarshalJSON(data []byte) error {
	type alias AuditLog
	return unmarshalWithExtra(data, (*alias)(a), &a.Extra)
}

// MarshalJSON encodes known [AuditLog] fields merged with unknown fields preserved in Extra.
func (a AuditLog) MarshalJSON() ([]byte, error) {
	type alias AuditLog
	return marshalWithExtra(alias(a), a.Extra)
}

// AuditLogListOptions configures [AuditLogsService.List] and [AuditLogsService.All].
type AuditLogListOptions struct {
	// Page is the 1-based page number.
	Page int
	// Query filters audit logs by search text.
	Query string
	// Types filters by comma-separated auditable types.
	Types string
	// Since is the Unix start timestamp in seconds.
	Since int64
	// Until is the Unix end timestamp in seconds.
	Until int64
	// Sort orders returned audit logs.
	Sort string
}

// List returns a page of audit logs in accountID
// (GET /api/v1/accounts/{account_id}/audit_logs).
func (s *AuditLogsService) List(ctx context.Context, accountID int64, opts AuditLogListOptions) (Page[AuditLog], *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return Page[AuditLog]{}, nil, err
	}
	q := url.Values{}
	applyPage(q, opts.Page)
	if opts.Query != "" {
		q.Set("q", opts.Query)
	}
	if opts.Types != "" {
		q.Set("types", opts.Types)
	}
	if opts.Since > 0 {
		q.Set("since", strconv.FormatInt(opts.Since, 10))
	}
	if opts.Until > 0 {
		q.Set("until", strconv.FormatInt(opts.Until, 10))
	}
	if opts.Sort != "" {
		q.Set("sort", opts.Sort)
	}

	var env struct {
		// AuditLogs holds the entries on the current page.
		AuditLogs []AuditLog `json:"audit_logs"`
		// CurrentPage is the current 1-based page number.
		CurrentPage int `json:"current_page"`
		// PerPage is the number of entries per page.
		PerPage int `json:"per_page"`
		// TotalEntries is the total number of matching audit log entries.
		TotalEntries int `json:"total_entries"`
	}
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "audit_logs"},
		query:        q,
	}, &env)
	if err != nil {
		return Page[AuditLog]{}, resp, err
	}
	page := env.CurrentPage
	if page < 1 {
		page = opts.Page
		if page < 1 {
			page = 1
		}
	}
	perPage := env.PerPage
	if perPage < 1 {
		perPage = 15
	}
	hasMore := len(env.AuditLogs) > 0 && env.TotalEntries > page*perPage
	return Page[AuditLog]{
		Items:      env.AuditLogs,
		Page:       page,
		TotalCount: env.TotalEntries,
		HasMore:    hasMore,
	}, resp, nil
}

// All returns an iterator over all audit logs matching opts across pages.
func (s *AuditLogsService) All(ctx context.Context, accountID int64, opts AuditLogListOptions) iter.Seq2[AuditLog, error] {
	return paginatePages(ctx, opts.Page, func(ctx context.Context, pageNum int) (Page[AuditLog], error) {
		cur := opts
		cur.Page = pageNum
		p, _, err := s.List(ctx, accountID, cur)
		return p, err
	})
}
