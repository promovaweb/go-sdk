package linkedin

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

// DefaultVersion is the pinned Composio LinkedIn toolkit version used by
// [NewClient] when [WithVersion] is not supplied.
const DefaultVersion = "20261225_00"

// DefaultPollInterval is the default delay between asset processing status
// checks in multi-step helpers.
const DefaultPollInterval = 3 * time.Second

// DefaultMaxPollAttempts is the default maximum number of status checks before
// a multi-step helper aborts without publishing.
const DefaultMaxPollAttempts = 20

// ErrAssetNotReady is returned by multi-step helpers when an uploaded LinkedIn
// image, document, or video fails processing or does not reach AVAILABLE within
// the configured polling limit. Publishing is never attempted in this state.
var ErrAssetNotReady = errors.New("linkedin: uploaded asset is not ready to publish")

// ErrPublishResultUncertain is returned when a publish call succeeded without
// returning a post ID or URN. The post may already be live on LinkedIn; inspect
// the feed before retrying to avoid duplicate posts.
var ErrPublishResultUncertain = errors.New("linkedin: publish succeeded without returning post_id; check the feed before retrying")

// ImageFile describes an uploaded file reference passed in [ImageAttachment]
// when attaching an image uploaded through Composio's file storage.
type ImageFile struct {
	// Name is the original filename (for example, "banner.png").
	Name string `json:"name"`
	// MIMEType is the image MIME type (for example, "image/png").
	MIMEType string `json:"mimetype"`
	// S3Key is the Composio storage key returned by Files.RequestUpload.
	S3Key string `json:"s3key"`
}

// ImageAttachment represents one item in [CreatePostParams.Images].
//
// Composio's LinkedIn documentation does not fix a single element format for
// the images array (some examples use image URNs from
// LINKEDIN_INITIALIZE_IMAGE_UPLOAD while others describe uploaded file
// objects). Construct values with [ImageFromURN] or [ImageFromFile].
type ImageAttachment struct {
	// urn is the LinkedIn image URN ("urn:li:image:...") when created via [ImageFromURN].
	urn string
	// file is the uploaded file descriptor when created via [ImageFromFile].
	file *ImageFile
}

// ImageFromURN returns an [ImageAttachment] serialized as a LinkedIn image URN
// string (the format produced by LINKEDIN_INITIALIZE_IMAGE_UPLOAD).
func ImageFromURN(urn string) ImageAttachment {
	return ImageAttachment{urn: urn}
}

// ImageFromFile returns an [ImageAttachment] serialized as a Composio uploaded
// file object with name, mimetype, and s3key.
func ImageFromFile(name, mimeType, s3Key string) ImageAttachment {
	return ImageAttachment{
		file: &ImageFile{
			Name:     name,
			MIMEType: mimeType,
			S3Key:    s3Key,
		},
	}
}

// MarshalJSON encodes a as a JSON string when created with [ImageFromURN], or
// as a JSON object when created with [ImageFromFile].
func (a ImageAttachment) MarshalJSON() ([]byte, error) {
	if a.file != nil {
		return json.Marshal(a.file)
	}
	return json.Marshal(a.urn)
}

// UnmarshalJSON decodes a JSON string URN, a file object, or null into a.
func (a *ImageAttachment) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if bytes.Equal(trimmed, []byte("null")) {
		return nil
	}
	var urn string
	if err := json.Unmarshal(trimmed, &urn); err == nil {
		a.urn = urn
		a.file = nil
		return nil
	}
	var f ImageFile
	if err := json.Unmarshal(trimmed, &f); err != nil {
		return err
	}
	a.urn = ""
	a.file = &f
	return nil
}

// Option configures a LinkedIn [Client] created by [NewClient].
type Option func(*Client) error

// WithVersion overrides the pinned Composio LinkedIn toolkit version
// (default [DefaultVersion]).
func WithVersion(version string) Option {
	return func(c *Client) error {
		if strings.TrimSpace(version) == "" {
			return errors.New("linkedin: version must not be empty")
		}
		c.version = strings.TrimSpace(version)
		return nil
	}
}

// WithConnectedAccountID sets the default Composio connected account ID
// (for example, "ca_...") sent with every LinkedIn tool execution.
func WithConnectedAccountID(id string) Option {
	return func(c *Client) error {
		if strings.TrimSpace(id) == "" {
			return errors.New("linkedin: connected account id must not be empty")
		}
		c.connectedAccountID = strings.TrimSpace(id)
		return nil
	}
}

// WithUserID sets the default Composio end-user ID sent with every LinkedIn
// tool execution.
func WithUserID(id string) Option {
	return func(c *Client) error {
		if strings.TrimSpace(id) == "" {
			return errors.New("linkedin: user id must not be empty")
		}
		c.userID = strings.TrimSpace(id)
		return nil
	}
}

// WithPollInterval overrides the wait interval between status polls in
// multi-step helpers (default [DefaultPollInterval]).
func WithPollInterval(d time.Duration) Option {
	return func(c *Client) error {
		if d <= 0 {
			return errors.New("linkedin: poll interval must be positive")
		}
		c.pollInterval = d
		return nil
	}
}

// WithMaxPollAttempts overrides the maximum number of status polls in
// multi-step helpers (default [DefaultMaxPollAttempts]).
func WithMaxPollAttempts(n int) Option {
	return func(c *Client) error {
		if n < 1 {
			return errors.New("linkedin: max poll attempts must be at least 1")
		}
		c.maxPollAttempts = n
		return nil
	}
}

// ToolResult holds the structured output returned by a Composio LinkedIn tool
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
		return errors.New("linkedin: empty tool result data")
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

// Client executes typed LinkedIn toolkit actions through a parent
// [*composio.Client]. It is safe for concurrent use.
type Client struct {
	// composio is the underlying Platform API v3.1 client.
	composio *composio.Client
	// version is the pinned LinkedIn toolkit version.
	version string
	// connectedAccountID is the optional default connected account ID.
	connectedAccountID string
	// userID is the optional default Composio user ID.
	userID string
	// pollInterval is the delay between asset status checks.
	pollInterval time.Duration
	// maxPollAttempts is the maximum number of status checks per asset.
	maxPollAttempts int
}

// NewClient constructs a typed LinkedIn [Client] backed by base.
func NewClient(base *composio.Client, opts ...Option) (*Client, error) {
	if base == nil {
		return nil, errors.New("linkedin: composio client must not be nil")
	}
	c := &Client{
		composio:        base,
		version:         DefaultVersion,
		pollInterval:    DefaultPollInterval,
		maxPollAttempts: DefaultMaxPollAttempts,
	}
	for _, opt := range opts {
		if opt == nil {
			return nil, errors.New("linkedin: option must not be nil")
		}
		if err := opt(c); err != nil {
			return nil, err
		}
	}
	return c, nil
}

// Version returns the active pinned LinkedIn toolkit version.
func (c *Client) Version() string {
	return c.version
}

// execute marshals args and invokes slug through [composio.ToolsService.Execute].
func (c *Client) execute(ctx context.Context, slug string, args any) (ToolResult, *composio.Response, error) {
	rawArgs, err := json.Marshal(args)
	if err != nil {
		return ToolResult{}, nil, fmt.Errorf("linkedin: encode %s arguments: %w", slug, err)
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
