package clickup

import (
	"context"
	"net/http"
)

// WebhooksService provides operations for ClickUp Webhooks endpoints.
type WebhooksService struct {
	// client is the parent ClickUp API client.
	client *Client
}

// WebhooksCreateRequest represents a ClickUp API Webhooks object.
type WebhooksCreateRequest struct {
	// Endpoint is the endpoint field.
	Endpoint string `json:"endpoint,omitempty"`
	// Events: See [documentation](doc:webhooks#task-webhooks) for available event options. Use `*` to subscribe to all events.
	Events []string `json:"events,omitempty"`
	// SpaceID is the space_id field.
	SpaceID *int64 `json:"space_id,omitempty"`
	// FolderID is the folder_id field.
	FolderID *int64 `json:"folder_id,omitempty"`
	// ListID is the list_id field.
	ListID *int64 `json:"list_id,omitempty"`
	// TaskID is the task_id field.
	TaskID *StringID `json:"task_id,omitempty"`
}

// WebhooksUpdateRequest represents a ClickUp API Webhooks object.
type WebhooksUpdateRequest struct {
	// Endpoint is the endpoint field.
	Endpoint string `json:"endpoint,omitempty"`
	// Events is the events field.
	Events string `json:"events,omitempty"`
	// Status is the status field.
	Status string `json:"status,omitempty"`
}

// List calls GET /v2/team/{team_id}/webhook (Get Webhooks).
// ClickUp v2 refers to Workspaces as teams in the URL path.
func (s *WebhooksService) List(ctx context.Context, workspaceID string) (WebhooksListResponse, *Response, error) {
	var out WebhooksListResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v2Path("team", workspaceID, "webhook"),
	}, &out)
	return out, resp, err
}

// Create calls POST /v2/team/{team_id}/webhook (Create Webhook).
// ClickUp v2 refers to Workspaces as teams in the URL path.
func (s *WebhooksService) Create(ctx context.Context, workspaceID string, req WebhooksCreateRequest) (WebhookResponse, *Response, error) {
	var out WebhookResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: v2Path("team", workspaceID, "webhook"),
		body:         req,
	}, &out)
	return out, resp, err
}

// Update calls PUT /v2/webhook/{webhook_id} (Update Webhook).
func (s *WebhooksService) Update(ctx context.Context, webhookID string, req WebhooksUpdateRequest) (WebhookResponse, *Response, error) {
	var out WebhookResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPut,
		pathSegments: v2Path("webhook", webhookID),
		body:         req,
	}, &out)
	return out, resp, err
}

// Delete calls DELETE /v2/webhook/{webhook_id} (Delete Webhook).
// Warning: destructive operation that deletes or merges data; never retried automatically.
func (s *WebhooksService) Delete(ctx context.Context, webhookID string) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: v2Path("webhook", webhookID),
	}, nil)
}
