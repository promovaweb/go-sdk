package instagram

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
)

// DefaultVersion is the pinned Composio Instagram toolkit version used by
// [NewClient] when [WithVersion] is not supplied.
const DefaultVersion = "20261225_00"

// DefaultPollInterval is the default delay between media processing status
// checks in multi-step publishing helpers.
const DefaultPollInterval = 3 * time.Second

// DefaultMaxPollAttempts is the default maximum number of status checks before
// a multi-step helper aborts without publishing.
const DefaultMaxPollAttempts = 20

// ErrMediaNotReady is returned by multi-step publishing helpers when a media
// container fails processing, expires, or does not reach FINISHED within the
// configured polling limit. Publishing is never attempted in this state.
var ErrMediaNotReady = errors.New("instagram: media container is not ready to publish")

// ErrPublishResultUncertain is returned when the publish call succeeded
// without returning a media ID. The post may already be published on Instagram;
// inspect the account before retrying to avoid duplicate posts.
var ErrPublishResultUncertain = errors.New("instagram: publish succeeded without returning media_id; check the account before retrying")

// Option configures an Instagram [Client] created by [NewClient].
type Option func(*Client) error

// WithVersion overrides the pinned Composio Instagram toolkit version
// (default [DefaultVersion]).
func WithVersion(version string) Option {
	return func(c *Client) error {
		if strings.TrimSpace(version) == "" {
			return errors.New("instagram: version must not be empty")
		}
		c.version = strings.TrimSpace(version)
		return nil
	}
}

// WithConnectedAccountID sets the default Composio connected account ID
// (for example, "ca_...") sent with every Instagram tool execution.
func WithConnectedAccountID(id string) Option {
	return func(c *Client) error {
		if strings.TrimSpace(id) == "" {
			return errors.New("instagram: connected account id must not be empty")
		}
		c.connectedAccountID = strings.TrimSpace(id)
		return nil
	}
}

// WithUserID sets the default Composio end-user ID sent with every Instagram
// tool execution.
func WithUserID(id string) Option {
	return func(c *Client) error {
		if strings.TrimSpace(id) == "" {
			return errors.New("instagram: user id must not be empty")
		}
		c.userID = strings.TrimSpace(id)
		return nil
	}
}

// WithPollInterval overrides the wait interval between status polls in
// multi-step publishing helpers (default [DefaultPollInterval]).
func WithPollInterval(d time.Duration) Option {
	return func(c *Client) error {
		if d <= 0 {
			return errors.New("instagram: poll interval must be positive")
		}
		c.pollInterval = d
		return nil
	}
}

// WithMaxPollAttempts overrides the maximum number of status polls in
// multi-step publishing helpers (default [DefaultMaxPollAttempts]).
func WithMaxPollAttempts(n int) Option {
	return func(c *Client) error {
		if n < 1 {
			return errors.New("instagram: max poll attempts must be at least 1")
		}
		c.maxPollAttempts = n
		return nil
	}
}

// ToolResult holds the structured output returned by a Composio Instagram tool
// execution.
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
		return errors.New("instagram: empty tool result data")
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

// Client executes typed Instagram toolkit actions through a parent
// [*composio.Client]. It is safe for concurrent use.
type Client struct {
	// composio is the underlying Platform API v3.1 client.
	composio *composio.Client
	// version is the pinned Instagram toolkit version.
	version string
	// connectedAccountID is the optional default connected account ID.
	connectedAccountID string
	// userID is the optional default Composio user ID.
	userID string
	// pollInterval is the delay between media status checks.
	pollInterval time.Duration
	// maxPollAttempts is the maximum number of status checks per container.
	maxPollAttempts int
}

// NewClient constructs a typed Instagram [Client] backed by base.
func NewClient(base *composio.Client, opts ...Option) (*Client, error) {
	if base == nil {
		return nil, errors.New("instagram: composio client must not be nil")
	}
	c := &Client{
		composio:        base,
		version:         DefaultVersion,
		pollInterval:    DefaultPollInterval,
		maxPollAttempts: DefaultMaxPollAttempts,
	}
	for _, opt := range opts {
		if opt == nil {
			return nil, errors.New("instagram: option must not be nil")
		}
		if err := opt(c); err != nil {
			return nil, err
		}
	}
	return c, nil
}

// Version returns the active pinned Instagram toolkit version.
func (c *Client) Version() string {
	return c.version
}

// execute marshals args and invokes slug through [composio.ToolsService.Execute].
func (c *Client) execute(ctx context.Context, slug string, args any) (ToolResult, *composio.Response, error) {
	rawArgs, err := json.Marshal(args)
	if err != nil {
		return ToolResult{}, nil, fmt.Errorf("instagram: encode %s arguments: %w", slug, err)
	}
	req := composio.ToolExecuteRequest{
		Arguments:          rawArgs,
		ConnectedAccountID: c.connectedAccountID,
		UserID:             c.userID,
		Version:            c.version,
	}
	execResp, resp, err := c.composio.Tools.Execute(ctx, slug, req)
	if err != nil {
		return ToolResult{LogID: execResp.LogID, Data: execResp.Data, SessionInfo: execResp.SessionInfo}, resp, classifyToolExecutionError(err)
	}
	return ToolResult{
		LogID:       execResp.LogID,
		Data:        execResp.Data,
		SessionInfo: execResp.SessionInfo,
	}, resp, nil
}
