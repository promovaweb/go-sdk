package cloudflare

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// WorkflowsConfig holds the connection settings for the Cloudflare Workflows REST API.
type WorkflowsConfig struct {
	// AccountID is the Cloudflare account identifier.
	AccountID string
	// APIToken is the Cloudflare API token with Workflows permissions.
	APIToken string
	// BaseURL optionally overrides DefaultBaseURL.
	BaseURL string
}

// Instance represents a Cloudflare Workflows execution instance.
type Instance struct {
	ID        string          `json:"id"`
	Status    string          `json:"status,omitempty"`
	VersionID string          `json:"version_id,omitempty"`
	Params    json.RawMessage `json:"params,omitempty"`
	Output    json.RawMessage `json:"output,omitempty"`
	Error     string          `json:"error,omitempty"`
	Queued    *time.Time      `json:"queued,omitempty"`
	Start     *time.Time      `json:"start,omitempty"`
	End       *time.Time      `json:"end,omitempty"`
}

// WorkflowsClient triggers, queries, and sends events to Cloudflare Workflows instances.
type WorkflowsClient struct {
	accountID  string
	apiToken   string
	baseURL    string
	httpClient *http.Client
}

// NewClient creates a new WorkflowsClient for the Cloudflare Workflows REST API.
func NewClient(cfg WorkflowsConfig, opts ...Option) (*WorkflowsClient, error) {
	accountID := strings.TrimSpace(cfg.AccountID)
	if accountID == "" {
		return nil, ErrMissingAccountID
	}
	apiToken := strings.TrimSpace(cfg.APIToken)
	if apiToken == "" {
		return nil, ErrMissingAPIToken
	}

	co := commonOptions{
		baseURL:    strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/"),
		httpClient: &http.Client{Timeout: DefaultHTTPTimeout},
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&co)
		}
	}
	if co.baseURL == "" {
		co.baseURL = DefaultBaseURL
	}

	return &WorkflowsClient{
		accountID:  accountID,
		apiToken:   apiToken,
		baseURL:    co.baseURL,
		httpClient: co.httpClient,
	}, nil
}

// CreateInstance triggers a new Cloudflare Workflow instance.
// Endpoint: POST /accounts/{account_id}/workflows/{workflow_name}/instances
func (c *WorkflowsClient) CreateInstance(ctx context.Context, workflowName string, params any) (Instance, error) {
	workflowName = strings.TrimSpace(workflowName)
	if workflowName == "" {
		return Instance{}, ErrMissingWorkflowName
	}

	reqBody := map[string]any{}
	if params != nil {
		reqBody["params"] = params
	}
	payload, err := json.Marshal(reqBody)
	if err != nil {
		return Instance{}, fmt.Errorf("workflow/cloudflare: marshal create instance params: %w", err)
	}

	endpoint := fmt.Sprintf(
		"%s/accounts/%s/workflows/%s/instances",
		c.baseURL,
		url.PathEscape(c.accountID),
		url.PathEscape(workflowName),
	)

	status, body, err := doRequest(
		ctx,
		c.httpClient,
		c.apiToken,
		http.MethodPost,
		endpoint,
		"application/json",
		bytes.NewReader(payload),
	)
	if err != nil {
		return Instance{}, err
	}
	return c.decodeInstanceResponse("workflows.create_instance", status, body)
}

// GetInstance retrieves the status and details of a Cloudflare Workflow instance.
// Endpoint: GET /accounts/{account_id}/workflows/{workflow_name}/instances/{instance_id}
func (c *WorkflowsClient) GetInstance(ctx context.Context, workflowName, instanceID string) (Instance, error) {
	workflowName = strings.TrimSpace(workflowName)
	if workflowName == "" {
		return Instance{}, ErrMissingWorkflowName
	}
	instanceID = strings.TrimSpace(instanceID)
	if instanceID == "" {
		return Instance{}, ErrMissingInstanceID
	}

	endpoint := fmt.Sprintf(
		"%s/accounts/%s/workflows/%s/instances/%s",
		c.baseURL,
		url.PathEscape(c.accountID),
		url.PathEscape(workflowName),
		url.PathEscape(instanceID),
	)

	status, body, err := doRequest(
		ctx,
		c.httpClient,
		c.apiToken,
		http.MethodGet,
		endpoint,
		"",
		nil,
	)
	if err != nil {
		return Instance{}, err
	}
	return c.decodeInstanceResponse("workflows.get_instance", status, body)
}

// SendEvent delivers an external event to a running Cloudflare Workflow instance.
// Endpoint: POST /accounts/{account_id}/workflows/{workflow_name}/instances/{instance_id}/events/{event_type}
func (c *WorkflowsClient) SendEvent(ctx context.Context, workflowName, instanceID, eventType string, payload any) error {
	workflowName = strings.TrimSpace(workflowName)
	if workflowName == "" {
		return ErrMissingWorkflowName
	}
	instanceID = strings.TrimSpace(instanceID)
	if instanceID == "" {
		return ErrMissingInstanceID
	}
	eventType = strings.TrimSpace(eventType)
	if eventType == "" {
		return ErrMissingEventType
	}

	var encoded []byte
	var err error
	if payload == nil {
		encoded = []byte("{}")
	} else {
		encoded, err = json.Marshal(payload)
		if err != nil {
			return fmt.Errorf("workflow/cloudflare: marshal event payload: %w", err)
		}
	}

	endpoint := fmt.Sprintf(
		"%s/accounts/%s/workflows/%s/instances/%s/events/%s",
		c.baseURL,
		url.PathEscape(c.accountID),
		url.PathEscape(workflowName),
		url.PathEscape(instanceID),
		url.PathEscape(eventType),
	)

	status, body, err := doRequest(
		ctx,
		c.httpClient,
		c.apiToken,
		http.MethodPost,
		endpoint,
		"application/json",
		bytes.NewReader(encoded),
	)
	if err != nil {
		return err
	}
	if status < 200 || status >= 300 {
		return newAPIError("workflows.send_event", status, body, c.apiToken)
	}

	var env cfEnvelope
	if len(body) > 0 && json.Unmarshal(body, &env) == nil && !env.Success {
		return newAPIError("workflows.send_event", status, body, c.apiToken)
	}
	return nil
}

func (c *WorkflowsClient) decodeInstanceResponse(op string, status int, body []byte) (Instance, error) {
	if status < 200 || status >= 300 {
		return Instance{}, newAPIError(op, status, body, c.apiToken)
	}
	var env cfEnvelope
	if err := json.Unmarshal(body, &env); err != nil {
		return Instance{}, fmt.Errorf("workflow/cloudflare: decode %s response: %w", op, err)
	}
	if !env.Success {
		return Instance{}, newAPIError(op, status, body, c.apiToken)
	}
	var inst Instance
	if len(env.Result) > 0 {
		if err := json.Unmarshal(env.Result, &inst); err != nil {
			return Instance{}, fmt.Errorf("workflow/cloudflare: decode %s result: %w", op, err)
		}
	}
	return inst, nil
}
