// Package cloudflare provides a pure-Go database/sql/driver and HTTP client
// for Cloudflare D1 over the Cloudflare REST API, using only the Go standard
// library (zero CGO, zero external dependencies).
package cloudflare

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	// DefaultBaseURL is the default Cloudflare API v4 base URL.
	DefaultBaseURL = "https://api.cloudflare.com/client/v4"

	defaultHTTPTimeout = 30 * time.Second
	redactedValue      = "[REDACTED]"
)

var (
	// ErrInvalidConfig is returned when required configuration fields are missing or invalid.
	ErrInvalidConfig = errors.New("cloudflare d1: invalid config")

	// ErrClosed is returned when an operation is attempted on a closed connection or statement.
	ErrClosed = errors.New("cloudflare d1: connection closed")

	// ErrTxDone is returned when Commit or Rollback is called on a finished transaction.
	ErrTxDone = errors.New("cloudflare d1: transaction already finished")

	// ErrTxActive is returned when Begin/BeginTx is called while a transaction is already active.
	ErrTxActive = errors.New("cloudflare d1: transaction already active")
)

// Config holds the settings required to connect to a Cloudflare D1 database.
type Config struct {
	// AccountID is the Cloudflare account identifier (required).
	AccountID string

	// DatabaseID is the Cloudflare D1 database UUID (required).
	DatabaseID string

	// APIToken is the Cloudflare Bearer API token with D1 permissions (required).
	// It is automatically redacted from any error returned by this package.
	APIToken string

	// BaseURL overrides the Cloudflare API base URL.
	// Defaults to DefaultBaseURL ("https://api.cloudflare.com/client/v4").
	BaseURL string

	// HTTPClient is an optional *http.Client used for API requests.
	// When nil, a default client with a 30s timeout is created.
	HTTPClient *http.Client
}

// APIError represents an error returned by the Cloudflare D1 REST API.
// Sensitive credentials such as APIToken are always redacted from its fields.
type APIError struct {
	StatusCode int
	Code       int
	Message    string
	Endpoint   string
}

// Error implements the error interface.
func (e *APIError) Error() string {
	if e.Code != 0 {
		return fmt.Sprintf("cloudflare d1: %s failed (status %d, code %d): %s", e.Endpoint, e.StatusCode, e.Code, e.Message)
	}
	return fmt.Sprintf("cloudflare d1: %s failed (status %d): %s", e.Endpoint, e.StatusCode, e.Message)
}

// QueryMeta contains execution metadata returned by Cloudflare D1.
type QueryMeta struct {
	ServedBy    string  `json:"served_by,omitempty"`
	Duration    float64 `json:"duration,omitempty"`
	Changes     int64   `json:"changes,omitempty"`
	LastRowID   int64   `json:"last_row_id,omitempty"`
	ChangedDB   bool    `json:"changed_db,omitempty"`
	SizeAfter   int64   `json:"size_after,omitempty"`
	RowsRead    int64   `json:"rows_read,omitempty"`
	RowsWritten int64   `json:"rows_written,omitempty"`
}

// QueryResult holds the parsed result of a Cloudflare D1 query execution.
type QueryResult struct {
	// Columns lists column names in the exact order returned by Cloudflare D1.
	Columns []string

	// Results holds each returned row as a map of column name to Go value.
	Results []map[string]any

	// Meta contains statement execution metadata (changes, last_row_id, etc.).
	Meta QueryMeta

	// Success reports whether Cloudflare D1 marked the statement as successful.
	Success bool

	// rows stores values positionally aligned with Columns for database/sql scanning.
	rows [][]any
}

// Client is a concurrency-safe HTTP client for the Cloudflare D1 REST API.
type Client struct {
	accountID  string
	databaseID string
	apiToken   string
	baseURL    string
	httpClient *http.Client
	endpoint   string
}

// NewClient validates cfg and returns a new Cloudflare D1 HTTP Client.
func NewClient(cfg Config) (*Client, error) {
	accountID := strings.TrimSpace(cfg.AccountID)
	databaseID := strings.TrimSpace(cfg.DatabaseID)
	apiToken := strings.TrimSpace(cfg.APIToken)

	if accountID == "" {
		return nil, fmt.Errorf("%w: account_id is required", ErrInvalidConfig)
	}
	if databaseID == "" {
		return nil, fmt.Errorf("%w: database_id is required", ErrInvalidConfig)
	}
	if apiToken == "" {
		return nil, fmt.Errorf("%w: api_token is required", ErrInvalidConfig)
	}

	baseURL := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}

	httpClient := cfg.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: defaultHTTPTimeout}
	}

	endpointPath := fmt.Sprintf(
		"/accounts/%s/d1/database/%s/query",
		url.PathEscape(accountID),
		url.PathEscape(databaseID),
	)

	return &Client{
		accountID:  accountID,
		databaseID: databaseID,
		apiToken:   apiToken,
		baseURL:    baseURL,
		httpClient: httpClient,
		endpoint:   endpointPath,
	}, nil
}

type d1QueryRequest struct {
	SQL    string `json:"sql"`
	Params []any  `json:"params"`
}

type cfErrorItem struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type d1StatementResponse struct {
	Results []json.RawMessage `json:"results"`
	Success *bool             `json:"success,omitempty"`
	Meta    QueryMeta         `json:"meta"`
}

type cfEnvelope struct {
	Success bool                  `json:"success"`
	Errors  []cfErrorItem         `json:"errors"`
	Result  []d1StatementResponse `json:"result"`
}

// Query executes a SQL statement with optional positional parameters against
// POST /accounts/{account_id}/d1/database/{database_id}/query.
func (c *Client) Query(ctx context.Context, query string, params ...any) (*QueryResult, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	normalizedParams := make([]any, len(params))
	for i, p := range params {
		normalizedParams[i] = normalizeParam(p)
	}

	payload, err := json.Marshal(d1QueryRequest{
		SQL:    query,
		Params: normalizedParams,
	})
	if err != nil {
		return nil, fmt.Errorf("cloudflare d1: marshal query request: %s", c.redact(err.Error()))
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+c.endpoint, bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("cloudflare d1: create request: %s", c.redact(err.Error()))
	}
	req.Header.Set("Authorization", "Bearer "+c.apiToken)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("cloudflare d1: request failed: %s", c.redact(err.Error()))
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("cloudflare d1: read response body: %s", c.redact(err.Error()))
	}

	var env cfEnvelope
	decodeErr := json.Unmarshal(body, &env)

	if resp.StatusCode >= http.StatusBadRequest {
		return nil, c.buildAPIError(resp.StatusCode, env.Errors, body)
	}
	if decodeErr != nil {
		return nil, &APIError{
			StatusCode: resp.StatusCode,
			Message:    c.redact(fmt.Sprintf("invalid JSON response: %v", decodeErr)),
			Endpoint:   c.endpoint,
		}
	}
	if !env.Success {
		return nil, c.buildAPIError(resp.StatusCode, env.Errors, body)
	}

	if len(env.Result) == 0 {
		return &QueryResult{Success: true}, nil
	}

	stmtRes := env.Result[0]
	if stmtRes.Success != nil && !*stmtRes.Success {
		return nil, c.buildAPIError(resp.StatusCode, env.Errors, body)
	}

	cols, maps, rows, err := parseRows(stmtRes.Results)
	if err != nil {
		return nil, fmt.Errorf("cloudflare d1: parse result rows: %s", c.redact(err.Error()))
	}

	return &QueryResult{
		Columns: cols,
		Results: maps,
		Meta:    stmtRes.Meta,
		Success: true,
		rows:    rows,
	}, nil
}

func (c *Client) buildAPIError(statusCode int, cfErrors []cfErrorItem, rawBody []byte) *APIError {
	apiErr := &APIError{
		StatusCode: statusCode,
		Endpoint:   c.endpoint,
	}
	if len(cfErrors) > 0 {
		apiErr.Code = cfErrors[0].Code
		apiErr.Message = c.redact(strings.TrimSpace(cfErrors[0].Message))
		if apiErr.Message == "" {
			apiErr.Message = http.StatusText(statusCode)
		}
		return apiErr
	}

	msg := strings.TrimSpace(string(rawBody))
	if msg == "" {
		msg = http.StatusText(statusCode)
	}
	apiErr.Message = c.redact(msg)
	return apiErr
}

func (c *Client) redact(s string) string {
	if c.apiToken == "" || s == "" {
		return s
	}
	redacted := strings.ReplaceAll(s, c.apiToken, redactedValue)
	if escaped := url.QueryEscape(c.apiToken); escaped != c.apiToken {
		redacted = strings.ReplaceAll(redacted, escaped, redactedValue)
	}
	return redacted
}

func normalizeParam(v any) any {
	switch val := v.(type) {
	case nil:
		return nil
	case time.Time:
		return val.UTC().Format(time.RFC3339Nano)
	case []byte:
		return string(val)
	default:
		return val
	}
}

func parseRows(rawRows []json.RawMessage) ([]string, []map[string]any, [][]any, error) {
	if len(rawRows) == 0 {
		return nil, nil, nil, nil
	}

	var cols []string
	colIndex := make(map[string]int)
	maps := make([]map[string]any, 0, len(rawRows))
	orderedMaps := make([]map[string]any, 0, len(rawRows))

	for i, raw := range rawRows {
		keys, rowMap, err := decodeOrderedObject(raw)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("row %d: %w", i, err)
		}
		for _, k := range keys {
			if _, exists := colIndex[k]; !exists {
				colIndex[k] = len(cols)
				cols = append(cols, k)
			}
		}
		maps = append(maps, rowMap)
		orderedMaps = append(orderedMaps, rowMap)
	}

	rows := make([][]any, len(orderedMaps))
	for i, rowMap := range orderedMaps {
		vals := make([]any, len(cols))
		for j, col := range cols {
			vals[j] = rowMap[col]
		}
		rows[i] = vals
	}

	return cols, maps, rows, nil
}

func decodeOrderedObject(raw json.RawMessage) ([]string, map[string]any, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()

	tok, err := dec.Token()
	if err != nil {
		return nil, nil, err
	}
	delim, ok := tok.(json.Delim)
	if !ok || delim != '{' {
		return nil, nil, fmt.Errorf("expected JSON object, got %v", tok)
	}

	var keys []string
	row := make(map[string]any)

	for dec.More() {
		keyTok, err := dec.Token()
		if err != nil {
			return nil, nil, err
		}
		key, ok := keyTok.(string)
		if !ok {
			return nil, nil, fmt.Errorf("expected string key, got %T", keyTok)
		}

		var rawVal any
		if err := dec.Decode(&rawVal); err != nil {
			return nil, nil, err
		}
		keys = append(keys, key)
		row[key] = normalizeJSONValue(rawVal)
	}

	// Consume closing '}'.
	if _, err := dec.Token(); err != nil {
		return nil, nil, err
	}

	return keys, row, nil
}

func normalizeJSONValue(v any) any {
	switch val := v.(type) {
	case json.Number:
		s := val.String()
		if !strings.ContainsAny(s, ".eE") {
			if i, err := strconv.ParseInt(s, 10, 64); err == nil {
				return i
			}
		}
		if f, err := val.Float64(); err == nil {
			return f
		}
		return s
	case []any:
		out := make([]any, len(val))
		for i, item := range val {
			out[i] = normalizeJSONValue(item)
		}
		return out
	case map[string]any:
		out := make(map[string]any, len(val))
		for k, item := range val {
			out[k] = normalizeJSONValue(item)
		}
		return out
	default:
		return val
	}
}
