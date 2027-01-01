package n8n

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"time"
)

// InsightsService provides instance insights summary metrics and Public API
// capability discovery.
type InsightsService struct {
	// client is the owning SDK client.
	client *Client
}

// InsightsMetric represents a single metric value with optional deviation and
// unit in [InsightsSummary].
type InsightsMetric struct {
	// Value is the metric numeric value.
	Value float64 `json:"value"`
	// Deviation is the percentage or delta deviation from the previous period.
	Deviation *float64 `json:"deviation,omitempty"`
	// Unit is the measurement unit ("count", "ratio", "minute", "millisecond").
	Unit string `json:"unit"`
}

// InsightsSummary is returned by [InsightsService.Summary].
type InsightsSummary struct {
	// Total is the total number of workflow executions.
	Total InsightsMetric `json:"total"`
	// Failed is the number of failed workflow executions.
	Failed InsightsMetric `json:"failed"`
	// FailureRate is the ratio of failed executions to total executions.
	FailureRate InsightsMetric `json:"failureRate"`
	// TimeSaved is the estimated time saved in minutes.
	TimeSaved InsightsMetric `json:"timeSaved"`
	// AverageRunTime is the average execution duration in milliseconds.
	AverageRunTime InsightsMetric `json:"averageRunTime"`
}

// InsightsSummaryOptions configures [InsightsService.Summary].
type InsightsSummaryOptions struct {
	// StartDate is the inclusive start of the summary window (RFC 3339).
	StartDate *time.Time
	// EndDate is the inclusive end of the summary window (RFC 3339).
	EndDate *time.Time
	// ProjectID optionally limits metrics to a specific project.
	ProjectID string
}

// toQuery converts InsightsSummaryOptions into URL query parameters.
func (o InsightsSummaryOptions) toQuery() url.Values {
	q := url.Values{}
	if o.StartDate != nil {
		q.Set("startDate", o.StartDate.UTC().Format(time.RFC3339))
	}
	if o.EndDate != nil {
		q.Set("endDate", o.EndDate.UTC().Format(time.RFC3339))
	}
	if o.ProjectID != "" {
		q.Set("projectId", o.ProjectID)
	}
	return q
}

// DiscoverOptions configures [InsightsService.Discover].
type DiscoverOptions struct {
	// Include requests additional metadata (for example, "schemas").
	Include string
	// Resource filters discovery output to a specific resource name.
	Resource string
	// Operation filters discovery output to a specific operation.
	Operation string
}

// toQuery converts DiscoverOptions into URL query parameters.
func (o DiscoverOptions) toQuery() url.Values {
	q := url.Values{}
	if o.Include != "" {
		q.Set("include", o.Include)
	}
	if o.Resource != "" {
		q.Set("resource", o.Resource)
	}
	if o.Operation != "" {
		q.Set("operation", o.Operation)
	}
	return q
}

// DiscoverData holds capability discovery details inside [DiscoverResponse].
type DiscoverData struct {
	// SpecURL is the URL to the instance OpenAPI specification.
	SpecURL string `json:"specUrl,omitempty"`
	// Scopes lists the API key scopes granted to the caller.
	Scopes []string `json:"scopes,omitempty"`
	// Resources holds discovered API resource metadata.
	Resources json.RawMessage `json:"resources,omitempty"`
	// Filters holds the applied discovery filters.
	Filters json.RawMessage `json:"filters,omitempty"`
}

// DiscoverResponse is returned by [InsightsService.Discover].
type DiscoverResponse struct {
	// Data holds the discovered API capabilities.
	Data DiscoverData `json:"data"`
}

// Summary retrieves aggregated execution insights for the instance or project.
func (s *InsightsService) Summary(ctx context.Context, opts InsightsSummaryOptions) (*InsightsSummary, *Response, error) {
	var out InsightsSummary
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"insights", "summary"}, opts.toQuery(), nil, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// Discover returns the Public API capabilities and scopes available to the
// current API key.
func (s *InsightsService) Discover(ctx context.Context, opts DiscoverOptions) (*DiscoverResponse, *Response, error) {
	var out DiscoverResponse
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"discover"}, opts.toQuery(), nil, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}
