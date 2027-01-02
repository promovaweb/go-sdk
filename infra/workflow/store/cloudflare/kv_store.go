package cloudflare

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/promovaweb/go-sdk/infra/workflow"
)

// Compile-time check that KVStateStore implements workflow.StateStore.
var _ workflow.StateStore = (*KVStateStore)(nil)

// KVConfig holds the connection settings for Cloudflare Workers KV.
type KVConfig struct {
	// AccountID is the Cloudflare account identifier.
	AccountID string
	// NamespaceID is the Workers KV namespace identifier.
	NamespaceID string
	// APIToken is the Cloudflare API token with Workers KV permissions.
	APIToken string
	// KeyPrefix optionally prefixes all stored execution keys (default: "workflow").
	KeyPrefix string
	// BaseURL optionally overrides DefaultBaseURL.
	BaseURL string
}

// KVStateStore persists and retrieves workflow.ExecutionReport values in
// Cloudflare Workers KV via the Cloudflare REST API.
type KVStateStore struct {
	accountID   string
	namespaceID string
	apiToken    string
	keyPrefix   string
	baseURL     string
	httpClient  *http.Client
}

// NewStateStore creates a new KVStateStore backed by Cloudflare Workers KV.
func NewStateStore(cfg KVConfig, opts ...Option) (*KVStateStore, error) {
	accountID := strings.TrimSpace(cfg.AccountID)
	if accountID == "" {
		return nil, ErrMissingAccountID
	}
	namespaceID := strings.TrimSpace(cfg.NamespaceID)
	if namespaceID == "" {
		return nil, ErrMissingNamespaceID
	}
	apiToken := strings.TrimSpace(cfg.APIToken)
	if apiToken == "" {
		return nil, ErrMissingAPIToken
	}

	co := commonOptions{
		baseURL:    strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/"),
		httpClient: &http.Client{Timeout: DefaultHTTPTimeout},
		keyPrefix:  strings.TrimSpace(cfg.KeyPrefix),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&co)
		}
	}
	if co.baseURL == "" {
		co.baseURL = DefaultBaseURL
	}
	if !co.hasPrefix && co.keyPrefix == "" {
		co.keyPrefix = DefaultKeyPrefix
	}

	return &KVStateStore{
		accountID:   accountID,
		namespaceID: namespaceID,
		apiToken:    apiToken,
		keyPrefix:   co.keyPrefix,
		baseURL:     co.baseURL,
		httpClient:  co.httpClient,
	}, nil
}

func (s *KVStateStore) valueURL(id string) string {
	key := id
	if s.keyPrefix != "" {
		key = s.keyPrefix + ":" + id
	}
	return fmt.Sprintf(
		"%s/accounts/%s/storage/kv/namespaces/%s/values/%s",
		s.baseURL,
		url.PathEscape(s.accountID),
		url.PathEscape(s.namespaceID),
		url.PathEscape(key),
	)
}

// Save marshals report as JSON and stores it in Cloudflare Workers KV.
func (s *KVStateStore) Save(ctx context.Context, report workflow.ExecutionReport) error {
	id := strings.TrimSpace(report.ID)
	if id == "" {
		return ErrInvalidID
	}
	payload, err := json.Marshal(report)
	if err != nil {
		return fmt.Errorf("workflow/cloudflare: marshal execution report: %w", err)
	}

	status, body, err := doRequest(
		ctx,
		s.httpClient,
		s.apiToken,
		http.MethodPut,
		s.valueURL(id),
		"application/json",
		bytes.NewReader(payload),
	)
	if err != nil {
		return err
	}
	if status < 200 || status >= 300 {
		return newAPIError("kv.save", status, body, s.apiToken)
	}

	var env cfEnvelope
	if len(body) > 0 && json.Unmarshal(body, &env) == nil && !env.Success && len(env.Errors) > 0 {
		return newAPIError("kv.save", status, body, s.apiToken)
	}
	return nil
}

// Get fetches and decodes the workflow.ExecutionReport for id from Cloudflare Workers KV.
// Returns workflow.ErrNotFound when the key does not exist (HTTP 404).
func (s *KVStateStore) Get(ctx context.Context, id string) (workflow.ExecutionReport, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return workflow.ExecutionReport{}, ErrInvalidID
	}

	status, body, err := doRequest(
		ctx,
		s.httpClient,
		s.apiToken,
		http.MethodGet,
		s.valueURL(id),
		"",
		nil,
	)
	if err != nil {
		return workflow.ExecutionReport{}, err
	}
	if status == http.StatusNotFound {
		return workflow.ExecutionReport{}, workflow.ErrNotFound
	}
	if status < 200 || status >= 300 {
		return workflow.ExecutionReport{}, newAPIError("kv.get", status, body, s.apiToken)
	}

	var report workflow.ExecutionReport
	if err := json.Unmarshal(body, &report); err != nil {
		return workflow.ExecutionReport{}, fmt.Errorf("workflow/cloudflare: decode execution report: %w", err)
	}
	return report, nil
}
