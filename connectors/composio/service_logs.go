package composio

import (
	"context"
	"net/http"
)

// LogsService exposes Composio Platform API v3.1 endpoints for Logs.
type LogsService struct {
	// client is the parent HTTP client.
	client *Client
}

// QueryExecutions calls POST /api/v3.1/logs/tool_execution.
//
// This operation mutates server state or executes external actions and is
// never retried automatically. If it returns [ErrWriteResponseUnreadable],
// verify the resulting state before retrying.
func (s *LogsService) QueryExecutions(ctx context.Context, in ExecutionLogQueryRequest) (ExecutionLogQueryResponse, *Response, error) {
	var out ExecutionLogQueryResponse
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v3.1", "logs", "tool_execution"},
		auth:         authAPIKey,
		body:         in,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// GetExecution calls GET /api/v3.1/logs/tool_execution/{id}.
func (s *LogsService) GetExecution(ctx context.Context, id string) (ExecutionLog, *Response, error) {
	var out ExecutionLog
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v3.1", "logs", "tool_execution", id},
		auth:         authAPIKey,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}
