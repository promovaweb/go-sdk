package sheets

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
)

// DefaultVersion is the pinned Composio Google Sheets toolkit version used by
// [NewClient] when [WithVersion] is not supplied.
const DefaultVersion = "20261224_00"

// Option configures a Google Sheets [Client] created by [NewClient].
type Option func(*Client) error

// WithVersion overrides the pinned Composio Google Sheets toolkit version
// (default [DefaultVersion]).
func WithVersion(version string) Option {
	return func(c *Client) error {
		if strings.TrimSpace(version) == "" {
			return errors.New("sheets: version must not be empty")
		}
		c.version = strings.TrimSpace(version)
		return nil
	}
}

// WithConnectedAccountID sets the default Composio connected account ID
// (for example, "ca_...") sent with every Google Sheets tool execution.
func WithConnectedAccountID(id string) Option {
	return func(c *Client) error {
		if strings.TrimSpace(id) == "" {
			return errors.New("sheets: connected account id must not be empty")
		}
		c.connectedAccountID = strings.TrimSpace(id)
		return nil
	}
}

// WithUserID sets the default Composio end-user ID sent with every Google Sheets
// tool execution.
func WithUserID(id string) Option {
	return func(c *Client) error {
		if strings.TrimSpace(id) == "" {
			return errors.New("sheets: user id must not be empty")
		}
		c.userID = strings.TrimSpace(id)
		return nil
	}
}

// ToolResult holds the structured output returned by a Composio Google Sheets
// tool execution.
type ToolResult struct {
	// LogID is the Composio execution log identifier.
	LogID string
	// Data holds the raw JSON data returned by the tool.
	Data json.RawMessage
	// SessionInfo holds any session metadata returned alongside the execution.
	SessionInfo json.RawMessage
}

// Decode unmarshals r.Data (handling both JSON objects and JSON-encoded
// strings) into dst.
func (r ToolResult) Decode(dst any) error {
	raw := unwrapToolData(r.Data)
	if len(raw) == 0 {
		return errors.New("sheets: empty tool result data")
	}
	return json.Unmarshal(raw, dst)
}

// unwrapToolData returns data directly when it is already a JSON object/array,
// or unquotes it when the Composio API returned JSON serialized inside a JSON
// string.
func unwrapToolData(data json.RawMessage) json.RawMessage {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return nil
	}
	if trimmed[0] == '"' {
		var inner string
		if err := json.Unmarshal(trimmed, &inner); err == nil {
			innerBytes := bytes.TrimSpace([]byte(inner))
			if len(innerBytes) > 0 && (innerBytes[0] == '{' || innerBytes[0] == '[') {
				return json.RawMessage(innerBytes)
			}
		}
	}
	return trimmed
}

// Client executes typed Google Sheets toolkit actions through a parent
// [*composio.Client]. It is safe for concurrent use.
type Client struct {
	// composio is the underlying Platform API v3.1 client.
	composio *composio.Client
	// version is the pinned Google Sheets toolkit version.
	version string
	// connectedAccountID is the optional default connected account ID.
	connectedAccountID string
	// userID is the optional default Composio user ID.
	userID string
}

// NewClient constructs a typed Google Sheets [Client] backed by base.
func NewClient(base *composio.Client, opts ...Option) (*Client, error) {
	if base == nil {
		return nil, errors.New("sheets: composio client must not be nil")
	}
	c := &Client{
		composio: base,
		version:  DefaultVersion,
	}
	for _, opt := range opts {
		if opt == nil {
			return nil, errors.New("sheets: option must not be nil")
		}
		if err := opt(c); err != nil {
			return nil, err
		}
	}
	return c, nil
}

// Version returns the active pinned Google Sheets toolkit version.
func (c *Client) Version() string {
	return c.version
}

// execute marshals args and invokes slug through [composio.ToolsService.Execute].
func (c *Client) execute(ctx context.Context, slug string, args any) (ToolResult, *composio.Response, error) {
	rawArgs, err := json.Marshal(args)
	if err != nil {
		return ToolResult{}, nil, fmt.Errorf("sheets: encode %s arguments: %w", slug, err)
	}
	req := composio.ToolExecuteRequest{
		Arguments:          rawArgs,
		ConnectedAccountID: c.connectedAccountID,
		UserID:             c.userID,
		Version:            c.version,
	}
	execResp, resp, err := c.composio.Tools.Execute(ctx, slug, req)
	if err != nil {
		return ToolResult{LogID: execResp.LogID, Data: execResp.Data, SessionInfo: execResp.SessionInfo}, resp, classifyError(err)
	}
	return ToolResult{
		LogID:       execResp.LogID,
		Data:        execResp.Data,
		SessionInfo: execResp.SessionInfo,
	}, resp, nil
}
