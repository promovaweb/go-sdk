package supabase

import (
	"context"
	"net/http"
	"net/url"
)

// AnalyticsService provides Analytics operations on the Supabase Management API.
type AnalyticsService struct {
	// tr is the Management API HTTP transport.
	tr *transport
}

// AnalyticsGetProjectFunctionCombinedStatsParams holds query parameters for [AnalyticsService.GetProjectFunctionCombinedStats].
type AnalyticsGetProjectFunctionCombinedStatsParams struct {
	// Interval sets the "interval" query parameter.
	Interval string
	// FunctionID sets the "function_id" query parameter.
	FunctionID string
}

// toValues converts p into URL query values.
func (p *AnalyticsGetProjectFunctionCombinedStatsParams) toValues() url.Values {
	if p == nil {
		return nil
	}
	q := make(url.Values)
	if p.Interval != "" {
		q.Set("interval", p.Interval)
	}
	if p.FunctionID != "" {
		q.Set("function_id", p.FunctionID)
	}
	return q
}

// AnalyticsGetProjectLogsParams holds query parameters for [AnalyticsService.GetProjectLogs].
type AnalyticsGetProjectLogsParams struct {
	// SQL sets the "sql" query parameter: Custom SQL query to execute on the logs. See [querying logs](https://supabase.com/docs/guides/monitoring-and-debugging/logs#querying-with-the-logs-explorer) for more details.
	SQL string
	// Lql sets the "lql" query parameter: Custom LQL query to execute on the logs. See [querying logs](https://supabase.com/docs/guides/monitoring-and-debugging/logs#querying-with-the-logs-explorer) for more details.
	Lql string
	// IsoTimestampStart sets the "iso_timestamp_start" query parameter.
	IsoTimestampStart string
	// IsoTimestampEnd sets the "iso_timestamp_end" query parameter.
	IsoTimestampEnd string
}

// toValues converts p into URL query values.
func (p *AnalyticsGetProjectLogsParams) toValues() url.Values {
	if p == nil {
		return nil
	}
	q := make(url.Values)
	if p.SQL != "" {
		q.Set("sql", p.SQL)
	}
	if p.Lql != "" {
		q.Set("lql", p.Lql)
	}
	if p.IsoTimestampStart != "" {
		q.Set("iso_timestamp_start", p.IsoTimestampStart)
	}
	if p.IsoTimestampEnd != "" {
		q.Set("iso_timestamp_end", p.IsoTimestampEnd)
	}
	return q
}

// AnalyticsScrapeProjectMetricsLegacyParams holds query parameters for [AnalyticsService.ScrapeProjectMetricsLegacy].
type AnalyticsScrapeProjectMetricsLegacyParams struct {
	// InstanceID sets the "instance_id" query parameter: Identifier of the instance to scrape, either the project ref/primary database identifier or a read replica identifier. Defaults to the project ref.
	InstanceID string
}

// toValues converts p into URL query values.
func (p *AnalyticsScrapeProjectMetricsLegacyParams) toValues() url.Values {
	if p == nil {
		return nil
	}
	q := make(url.Values)
	if p.InstanceID != "" {
		q.Set("instance_id", p.InstanceID)
	}
	return q
}

// AnalyticsGetProjectUsageAPICountParams holds query parameters for [AnalyticsService.GetProjectUsageAPICount].
type AnalyticsGetProjectUsageAPICountParams struct {
	// Interval sets the "interval" query parameter.
	Interval string
}

// toValues converts p into URL query values.
func (p *AnalyticsGetProjectUsageAPICountParams) toValues() url.Values {
	if p == nil {
		return nil
	}
	q := make(url.Values)
	if p.Interval != "" {
		q.Set("interval", p.Interval)
	}
	return q
}

// AnalyticsScrapeProjectMetricsParams holds query parameters for [AnalyticsService.ScrapeProjectMetrics].
type AnalyticsScrapeProjectMetricsParams struct {
	// InstanceID sets the "instance_id" query parameter: Identifier of the instance to scrape, either the project ref/primary database identifier or a read replica identifier. Defaults to the project ref.
	InstanceID string
}

// toValues converts p into URL query values.
func (p *AnalyticsScrapeProjectMetricsParams) toValues() url.Values {
	if p == nil {
		return nil
	}
	q := make(url.Values)
	if p.InstanceID != "" {
		q.Set("instance_id", p.InstanceID)
	}
	return q
}

// GetProjectFunctionCombinedStats calls GET /v1/projects/{ref}/analytics/endpoints/functions.combined-stats: Gets a project's function combined statistics.
func (s *AnalyticsService) GetProjectFunctionCombinedStats(ctx context.Context, ref string, params *AnalyticsGetProjectFunctionCombinedStatsParams) (*AnalyticsResponse, *Response, error) {
	var out AnalyticsResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "projects", ref, "analytics", "endpoints", "functions.combined-stats"},
		query:        params.toValues(),
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// GetProjectLogsAll calls GET /v1/projects/{ref}/analytics/endpoints/logs.all: Gets project's logs.
func (s *AnalyticsService) GetProjectLogsAll(ctx context.Context, ref string) (*Response, error) {
	return s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "projects", ref, "analytics", "endpoints", "logs.all"},
	}, nil)
}

// GetProjectLogs calls GET /v1/projects/{ref}/analytics/endpoints/logs: Gets all project's logs in a single log stream.
func (s *AnalyticsService) GetProjectLogs(ctx context.Context, ref string, params *AnalyticsGetProjectLogsParams) (*AnalyticsResponse, *Response, error) {
	var redacted []string
	if params != nil && params.SQL != "" {
		redacted = extractSQLRedactions(params.SQL, nil)
	}
	var out AnalyticsResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:         http.MethodGet,
		pathSegments:   []string{"v1", "projects", ref, "analytics", "endpoints", "logs"},
		query:          params.toValues(),
		redactedValues: redacted,
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// PostProjectLogs calls POST /v1/projects/{ref}/analytics/endpoints/logs: Gets all project's logs in a single log stream.
func (s *AnalyticsService) PostProjectLogs(ctx context.Context, ref string, body PostProjectLogsBody) (*AnalyticsResponse, *Response, error) {
	var redacted []string
	if body.SQL != nil {
		redacted = extractSQLRedactions(*body.SQL, nil)
	}
	var out AnalyticsResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:         http.MethodPost,
		pathSegments:   []string{"v1", "projects", ref, "analytics", "endpoints", "logs"},
		body:           body,
		redactedValues: redacted,
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// ScrapeProjectMetricsLegacy calls GET /v1/projects/{ref}/analytics/endpoints/metrics: Scrape a project's metrics (deprecated path).
func (s *AnalyticsService) ScrapeProjectMetricsLegacy(ctx context.Context, ref string, params *AnalyticsScrapeProjectMetricsLegacyParams) (string, *Response, error) {
	return s.tr.doText(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "projects", ref, "analytics", "endpoints", "metrics"},
		query:        params.toValues(),
	})
}

// GetProjectUsageAPICount calls GET /v1/projects/{ref}/analytics/endpoints/usage.api-counts: Gets project's usage api counts.
func (s *AnalyticsService) GetProjectUsageAPICount(ctx context.Context, ref string, params *AnalyticsGetProjectUsageAPICountParams) (*GetUsageAPICountResponse, *Response, error) {
	var out GetUsageAPICountResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "projects", ref, "analytics", "endpoints", "usage.api-counts"},
		query:        params.toValues(),
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// GetProjectUsageRequestCount calls GET /v1/projects/{ref}/analytics/endpoints/usage.api-requests-count: Gets project's usage api requests count.
func (s *AnalyticsService) GetProjectUsageRequestCount(ctx context.Context, ref string) (*GetUsageAPIRequestsCountResponse, *Response, error) {
	var out GetUsageAPIRequestsCountResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "projects", ref, "analytics", "endpoints", "usage.api-requests-count"},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// ScrapeProjectMetrics calls GET /v1/projects/{ref}/analytics/metrics: Scrape a project's metrics.
func (s *AnalyticsService) ScrapeProjectMetrics(ctx context.Context, ref string, params *AnalyticsScrapeProjectMetricsParams) (string, *Response, error) {
	return s.tr.doText(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "projects", ref, "analytics", "metrics"},
		query:        params.toValues(),
	})
}
