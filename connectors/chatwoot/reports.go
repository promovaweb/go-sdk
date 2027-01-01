package chatwoot

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strconv"
)

// ReportsService handles Application API v1 reporting events and v2 analytics
// report endpoints (/api/v1/accounts/{account_id}/reporting_events and
// /api/v2/accounts/{account_id}/reports...).
type ReportsService struct {
	// transport executes authenticated Application API HTTP requests.
	transport *transport
}

// ReportingEventsOptions configures [ReportsService.ReportingEvents].
type ReportingEventsOptions struct {
	// Since is the Unix start timestamp in seconds.
	Since int64
	// Until is the Unix end timestamp in seconds.
	Until int64
	// InboxID filters events by inbox.
	InboxID int64
	// UserID filters events by agent user.
	UserID int64
	// Name filters by event name (for example, "first_response").
	Name string
	// Page is the 1-based page number.
	Page int
}

// ReportQueryOptions configures v2 report endpoints.
type ReportQueryOptions struct {
	// Metric selects the report metric (for example, "conversations_count").
	Metric string
	// Type selects the entity type ("account", "agent", "inbox", "label", "team").
	Type string
	// ID is the target entity identifier when Type is not "account".
	ID string
	// Since is the Unix start timestamp in seconds.
	Since int64
	// Until is the Unix end timestamp in seconds.
	Until int64
	// GroupBy groups time-series points (for example, "day", "week", "month").
	GroupBy string
	// BusinessHours restricts metrics to business hours when non-nil.
	BusinessHours *bool
	// TimezoneOffset is the client timezone offset in hours.
	TimezoneOffset string
	// InboxIDs filters inbox-label matrix reports by inbox IDs.
	InboxIDs []int64
	// LabelIDs filters inbox-label matrix reports by label IDs.
	LabelIDs []int64
	// Page is the 1-based page number when paginated.
	Page int
}

// ConversationMetrics holds live conversation counters returned by
// /api/v2/accounts/{account_id}/reports/conversations.
type ConversationMetrics struct {
	// Open is the number of currently open conversations.
	Open int `json:"open"`
	// Unattended is the number of unattended conversations.
	Unattended int `json:"unattended"`
	// Unassigned is the number of unassigned conversations.
	Unassigned int `json:"unassigned"`
	// Agents holds per-agent live metrics when querying with type=agent.
	Agents []AgentConversationMetrics `json:"-"`
	// Raw preserves the raw JSON payload for account or per-agent metrics.
	Raw json.RawMessage `json:"-"`
}

// AgentConversationMetrics holds live conversation counters for a single agent
// returned by GET /api/v2/accounts/{account_id}/reports/conversations/ with
// type=agent.
type AgentConversationMetrics struct {
	// ID is the agent user identifier.
	ID int64 `json:"id"`
	// Name is the agent display name.
	Name string `json:"name"`
	// Email is the agent email address.
	Email string `json:"email,omitempty"`
	// Thumbnail is the agent avatar URL.
	Thumbnail string `json:"thumbnail,omitempty"`
	// Availability is the agent availability status.
	Availability string `json:"availability,omitempty"`
	// Metric holds the agent's live open and unattended conversation counters.
	Metric ConversationMetrics `json:"metric"`
}

// EntitySummaryReport represents one entity's aggregate conversation metrics
// returned by /api/v2/accounts/{account_id}/summary_reports/{agent,inbox,team}.
type EntitySummaryReport struct {
	// ID is the agent, inbox, or team identifier.
	ID int64 `json:"id"`
	// ConversationsCount is the number of conversations in the date range.
	ConversationsCount int `json:"conversations_count,omitempty"`
	// ResolvedConversationsCount is the number of resolved conversations in the date range.
	ResolvedConversationsCount int `json:"resolved_conversations_count,omitempty"`
	// AvgFirstResponseTime is the average first response time in seconds, or nil when unavailable.
	AvgFirstResponseTime *float64 `json:"avg_first_response_time,omitempty"`
	// AvgReplyTime is the average time between replies in seconds, or nil when unavailable.
	AvgReplyTime *float64 `json:"avg_reply_time,omitempty"`
	// AvgResolutionTime is the average resolution time in seconds, or nil when unavailable.
	AvgResolutionTime *float64 `json:"avg_resolution_time,omitempty"`
}

// InboxLabelMatrixResult holds the inbox-label matrix report returned by
// [ReportsService.InboxLabelMatrix].
type InboxLabelMatrixResult struct {
	// Inboxes lists the inboxes forming the matrix rows.
	Inboxes []Inbox `json:"inboxes"`
	// Labels lists the labels forming the matrix columns.
	Labels []Label `json:"labels"`
	// Matrix holds conversation counts indexed by [inbox][label].
	Matrix [][]int `json:"matrix"`
}

// ReportPoint represents one time-series datapoint returned by /api/v2/.../reports.
type ReportPoint struct {
	// Value is the metric value for this bucket.
	Value json.RawMessage `json:"value"`
	// Timestamp is the bucket Unix timestamp.
	Timestamp Timestamp `json:"timestamp,omitzero"`
	// Count is an optional event count for average metrics.
	Count int `json:"count,omitempty"`
}

// ReportSummary represents aggregate KPIs returned by /api/v2/.../reports/summary.
type ReportSummary struct {
	// AvgFirstResponseTime is the average first response time string/number.
	AvgFirstResponseTime json.RawMessage `json:"avg_first_response_time,omitempty"`
	// AvgResolutionTime is the average resolution time string/number.
	AvgResolutionTime json.RawMessage `json:"avg_resolution_time,omitempty"`
	// ConversationsCount is the total number of conversations.
	ConversationsCount int `json:"conversations_count,omitempty"`
	// IncomingMessagesCount is the count of incoming messages.
	IncomingMessagesCount int `json:"incoming_messages_count,omitempty"`
	// OutgoingMessagesCount is the count of outgoing messages.
	OutgoingMessagesCount int `json:"outgoing_messages_count,omitempty"`
	// ResolutionsCount is the count of resolved conversations.
	ResolutionsCount int `json:"resolutions_count,omitempty"`
	// Previous holds the previous period summary for comparison.
	Previous *ReportSummary `json:"previous,omitempty"`
}

// toQuery encodes opts into URL query parameters.
func (o ReportQueryOptions) toQuery() url.Values {
	q := url.Values{}
	if o.Metric != "" {
		q.Set("metric", o.Metric)
	}
	if o.Type != "" {
		q.Set("type", o.Type)
	}
	if o.ID != "" {
		q.Set("id", o.ID)
	}
	if o.Since > 0 {
		q.Set("since", strconv.FormatInt(o.Since, 10))
	}
	if o.Until > 0 {
		q.Set("until", strconv.FormatInt(o.Until, 10))
	}
	if o.GroupBy != "" {
		q.Set("group_by", o.GroupBy)
	}
	if o.BusinessHours != nil {
		q.Set("business_hours", strconv.FormatBool(*o.BusinessHours))
	}
	if o.TimezoneOffset != "" {
		q.Set("timezone_offset", o.TimezoneOffset)
	}
	for _, id := range o.InboxIDs {
		q.Add("inbox_ids", strconv.FormatInt(id, 10))
	}
	for _, id := range o.LabelIDs {
		q.Add("label_ids", strconv.FormatInt(id, 10))
	}
	applyPage(q, o.Page)
	return q
}

// ReportingEventMeta holds pagination metadata returned by
// [ReportsService.ReportingEvents].
type ReportingEventMeta struct {
	// Count is the total number of matching reporting events.
	Count int `json:"count,omitempty"`
	// CurrentPage is the current 1-based page number.
	CurrentPage int `json:"current_page,omitempty"`
	// TotalPages is the total number of available pages.
	TotalPages int `json:"total_pages,omitempty"`
}

// ReportingEventsResult holds the paginated reporting events and metadata
// returned by [ReportsService.ReportingEvents].
type ReportingEventsResult struct {
	// Meta holds total count and page counters.
	Meta ReportingEventMeta `json:"meta"`
	// Payload contains the reporting events for this page.
	Payload []ReportingEvent `json:"payload"`
}

// ReportingEvents lists account reporting events
// (GET /api/v1/accounts/{account_id}/reporting_events).
func (s *ReportsService) ReportingEvents(ctx context.Context, accountID int64, opts ReportingEventsOptions) (ReportingEventsResult, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return ReportingEventsResult{}, nil, err
	}
	q := url.Values{}
	if opts.Since > 0 {
		q.Set("since", strconv.FormatInt(opts.Since, 10))
	}
	if opts.Until > 0 {
		q.Set("until", strconv.FormatInt(opts.Until, 10))
	}
	if opts.InboxID > 0 {
		q.Set("inbox_id", strconv.FormatInt(opts.InboxID, 10))
	}
	if opts.UserID > 0 {
		q.Set("user_id", strconv.FormatInt(opts.UserID, 10))
	}
	if opts.Name != "" {
		q.Set("name", opts.Name)
	}
	applyPage(q, opts.Page)
	var raw json.RawMessage
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "reporting_events"},
		query:        q,
	}, &raw)
	if err != nil {
		return ReportingEventsResult{}, resp, err
	}
	trimmed := bytes.TrimSpace(raw)
	var out ReportingEventsResult
	if len(trimmed) > 0 && trimmed[0] == '[' {
		_ = json.Unmarshal(trimmed, &out.Payload)
	} else {
		_ = json.Unmarshal(trimmed, &out)
	}
	return out, resp, nil
}

// Get retrieves time-series report points
// (GET /api/v2/accounts/{account_id}/reports).
func (s *ReportsService) Get(ctx context.Context, accountID int64, opts ReportQueryOptions) ([]ReportPoint, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return nil, nil, err
	}
	var out []ReportPoint
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v2", "accounts", accSeg, "reports"},
		query:        opts.toQuery(),
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// Summary retrieves aggregate KPI metrics
// (GET /api/v2/accounts/{account_id}/reports/summary).
func (s *ReportsService) Summary(ctx context.Context, accountID int64, opts ReportQueryOptions) (ReportSummary, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return ReportSummary{}, nil, err
	}
	var out ReportSummary
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v2", "accounts", accSeg, "reports", "summary"},
		query:        opts.toQuery(),
	}, &out)
	if err != nil {
		return ReportSummary{}, resp, err
	}
	return out, resp, nil
}

// ConversationMetrics retrieves live conversation metrics for the account or
// per-agent when opts.Type is "agent"
// (GET /api/v2/accounts/{account_id}/reports/conversations).
func (s *ReportsService) ConversationMetrics(ctx context.Context, accountID int64, opts ReportQueryOptions) (ConversationMetrics, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return ConversationMetrics{}, nil, err
	}
	var raw json.RawMessage
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v2", "accounts", accSeg, "reports", "conversations"},
		query:        opts.toQuery(),
	}, &raw)
	if err != nil {
		return ConversationMetrics{}, resp, err
	}
	var out ConversationMetrics
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) > 0 && trimmed[0] == '[' {
		_ = json.Unmarshal(trimmed, &out.Agents)
	} else {
		_ = json.Unmarshal(trimmed, &out)
	}
	out.Raw = raw
	return out, resp, nil
}

// DownloadConversationsSummary streams aggregate conversation metrics as CSV
// into dst without buffering the full file in memory
// (GET /api/v2/accounts/{account_id}/reports/conversations_summary).
// Pass [DownloadOptions] to override the per-call maximum byte limit.
func (s *ReportsService) DownloadConversationsSummary(ctx context.Context, accountID int64, opts ReportQueryOptions, dst io.Writer, dlOpts ...DownloadOptions) (*Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return nil, err
	}
	var maxBytes int64
	for _, o := range dlOpts {
		if o.MaxBytes > 0 {
			maxBytes = o.MaxBytes
		}
	}
	return s.transport.doDownload(
		ctx,
		[]string{"api", "v2", "accounts", accSeg, "reports", "conversations_summary"},
		opts.toQuery(),
		"text/csv",
		dst,
		maxBytes,
	)
}

// FirstResponseTimeDistribution retrieves first response time distribution by
// channel (GET /api/v2/accounts/{account_id}/reports/first_response_time_distribution).
func (s *ReportsService) FirstResponseTimeDistribution(ctx context.Context, accountID int64, opts ReportQueryOptions) (json.RawMessage, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return nil, nil, err
	}
	var out json.RawMessage
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v2", "accounts", accSeg, "reports", "first_response_time_distribution"},
		query:        opts.toQuery(),
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// InboxLabelMatrix retrieves the inbox-label matrix report
// (GET /api/v2/accounts/{account_id}/reports/inbox_label_matrix).
func (s *ReportsService) InboxLabelMatrix(ctx context.Context, accountID int64, opts ReportQueryOptions) (InboxLabelMatrixResult, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return InboxLabelMatrixResult{}, nil, err
	}
	var out InboxLabelMatrixResult
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v2", "accounts", accSeg, "reports", "inbox_label_matrix"},
		query:        opts.toQuery(),
	}, &out)
	if err != nil {
		return InboxLabelMatrixResult{}, resp, err
	}
	return out, resp, nil
}

// OutgoingMessagesCount retrieves outgoing message counts grouped by entity
// (GET /api/v2/accounts/{account_id}/reports/outgoing_messages_count).
func (s *ReportsService) OutgoingMessagesCount(ctx context.Context, accountID int64, opts ReportQueryOptions) (json.RawMessage, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return nil, nil, err
	}
	var out json.RawMessage
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v2", "accounts", accSeg, "reports", "outgoing_messages_count"},
		query:        opts.toQuery(),
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// AgentSummary retrieves conversation statistics grouped by agent
// (GET /api/v2/accounts/{account_id}/summary_reports/agent).
func (s *ReportsService) AgentSummary(ctx context.Context, accountID int64, opts ReportQueryOptions) ([]EntitySummaryReport, *Response, error) {
	return s.entitySummaryReport(ctx, accountID, "agent", opts)
}

// ChannelSummary retrieves conversation statistics grouped by channel type
// (GET /api/v2/accounts/{account_id}/summary_reports/channel).
func (s *ReportsService) ChannelSummary(ctx context.Context, accountID int64, opts ReportQueryOptions) (json.RawMessage, *Response, error) {
	return s.summaryReport(ctx, accountID, "channel", opts)
}

// InboxSummary retrieves conversation statistics grouped by inbox
// (GET /api/v2/accounts/{account_id}/summary_reports/inbox).
func (s *ReportsService) InboxSummary(ctx context.Context, accountID int64, opts ReportQueryOptions) ([]EntitySummaryReport, *Response, error) {
	return s.entitySummaryReport(ctx, accountID, "inbox", opts)
}

// TeamSummary retrieves conversation statistics grouped by team
// (GET /api/v2/accounts/{account_id}/summary_reports/team).
func (s *ReportsService) TeamSummary(ctx context.Context, accountID int64, opts ReportQueryOptions) ([]EntitySummaryReport, *Response, error) {
	return s.entitySummaryReport(ctx, accountID, "team", opts)
}

// entitySummaryReport queries typed array summary reports
// (/api/v2/accounts/{account_id}/summary_reports/{agent,inbox,team}).
func (s *ReportsService) entitySummaryReport(ctx context.Context, accountID int64, kind string, opts ReportQueryOptions) ([]EntitySummaryReport, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return nil, nil, err
	}
	var out []EntitySummaryReport
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v2", "accounts", accSeg, "summary_reports", kind},
		query:        opts.toQuery(),
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// summaryReport queries /api/v2/accounts/{account_id}/summary_reports/{kind}.
func (s *ReportsService) summaryReport(ctx context.Context, accountID int64, kind string, opts ReportQueryOptions) (json.RawMessage, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return nil, nil, err
	}
	var out json.RawMessage
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v2", "accounts", accSeg, "summary_reports", kind},
		query:        opts.toQuery(),
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}
