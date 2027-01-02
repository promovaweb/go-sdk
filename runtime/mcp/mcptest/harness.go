package mcptest

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
)

// ElicitationHandler simulates a human responding to an MCP Elicitation request.
type ElicitationHandler func(ctx context.Context, req *mcp.ElicitRequest) (*mcp.ElicitResult, error)

// HarnessOption configures a Harness created with NewHarness.
type HarnessOption func(*harnessConfig)

// harnessConfig holds options for constructing a Harness.
type harnessConfig struct {
	// clientName is the MCP client name reported during initialization.
	clientName string
	// clientVersion is the MCP client version reported during initialization.
	clientVersion string
	// elicitationHandler handles form elicitation requests when non-nil.
	elicitationHandler ElicitationHandler
}

// WithClientInfo sets the MCP client Implementation name and version.
func WithClientInfo(name, version string) HarnessOption {
	return func(c *harnessConfig) {
		c.clientName = name
		c.clientVersion = version
	}
}

// WithElicitation configures the in-memory client to advertise MCP Elicitation
// support and delegate prompts to handler.
func WithElicitation(handler ElicitationHandler) HarnessOption {
	return func(c *harnessConfig) {
		c.elicitationHandler = handler
	}
}

// Harness pairs a *sdkmcp.Server with an in-memory *mcp.ClientSession over
// mcp.NewInMemoryTransports for fast, deterministic, zero-network tests.
type Harness struct {
	// serverSession is the connected server-side MCP session.
	serverSession *mcp.ServerSession
	// clientSession is the connected client-side MCP session.
	clientSession *mcp.ClientSession
}

// NewHarness connects srv to an in-memory MCP client and completes the MCP
// initialize handshake. Call Close when finished.
func NewHarness(ctx context.Context, srv *sdkmcp.Server, opts ...HarnessOption) (*Harness, error) {
	if srv == nil {
		return nil, errors.New("mcptest: server must not be nil")
	}
	cfg := harnessConfig{
		clientName:    "mcptest-client",
		clientVersion: "0.1.0",
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	serverTransport, clientTransport := mcp.NewInMemoryTransports()
	serverSession, err := srv.ConnectStdio(ctx, serverTransport)
	if err != nil {
		return nil, fmt.Errorf("mcptest: connect server: %w", err)
	}

	clientOpts := &mcp.ClientOptions{}
	if cfg.elicitationHandler != nil {
		clientOpts.ElicitationHandler = cfg.elicitationHandler
		clientOpts.Capabilities = &mcp.ClientCapabilities{
			Elicitation: &mcp.ElicitationCapabilities{
				Form: &mcp.FormElicitationCapabilities{},
			},
		}
	}

	client := mcp.NewClient(
		&mcp.Implementation{Name: cfg.clientName, Version: cfg.clientVersion},
		clientOpts,
	)
	clientSession, err := client.Connect(ctx, clientTransport, nil)
	if err != nil {
		_ = serverSession.Close()
		return nil, fmt.Errorf("mcptest: connect client: %w", err)
	}

	return &Harness{
		serverSession: serverSession,
		clientSession: clientSession,
	}, nil
}

// ClientSession returns the underlying *mcp.ClientSession for advanced assertions.
func (h *Harness) ClientSession() *mcp.ClientSession {
	return h.clientSession
}

// ListTools performs a tools/list call and returns the visible tools.
func (h *Harness) ListTools(ctx context.Context) ([]*mcp.Tool, error) {
	res, err := h.clientSession.ListTools(ctx, &mcp.ListToolsParams{})
	if err != nil {
		return nil, err
	}
	return res.Tools, nil
}

// CallTool invokes tool name with args over the in-memory MCP transport.
func (h *Harness) CallTool(ctx context.Context, name string, args map[string]any) (*mcp.CallToolResult, error) {
	return h.clientSession.CallTool(ctx, &mcp.CallToolParams{
		Name:      name,
		Arguments: args,
	})
}

// Close terminates both ends of the in-memory MCP session.
func (h *Harness) Close() error {
	clientErr := h.clientSession.Close()
	serverErr := h.serverSession.Close()
	return errors.Join(clientErr, serverErr)
}

// DecodeJSONResult extracts the first TextContent from res and unmarshals it into dst.
func DecodeJSONResult(res *mcp.CallToolResult, dst any) error {
	if res == nil || len(res.Content) == 0 {
		return errors.New("mcptest: empty tool result")
	}
	textContent, ok := res.Content[0].(*mcp.TextContent)
	if !ok {
		return errors.New("mcptest: first content block is not text")
	}
	return json.Unmarshal([]byte(textContent.Text), dst)
}

// RecordingUsage is a concurrency-safe in-memory sdkmcp.UsageRecorder for tests.
type RecordingUsage struct {
	// mu guards events.
	mu sync.Mutex
	// events stores recorded UsageEvent values in chronological order.
	events []sdkmcp.UsageEvent
}

// Record appends event to the in-memory log.
func (r *RecordingUsage) Record(_ context.Context, event sdkmcp.UsageEvent) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.events = append(r.events, event)
}

// Events returns a copy of all recorded UsageEvent entries.
func (r *RecordingUsage) Events() []sdkmcp.UsageEvent {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]sdkmcp.UsageEvent, len(r.events))
	copy(out, r.events)
	return out
}

// AssertAllToolsAnnotated fails t if any tool in tools is missing required MCP annotations.
func AssertAllToolsAnnotated(t testing.TB, tools []*mcp.Tool) {
	t.Helper()
	for _, tool := range tools {
		if tool.Annotations == nil {
			t.Errorf("tool %q has nil Annotations", tool.Name)
			continue
		}
		if strings.TrimSpace(tool.Annotations.Title) == "" {
			t.Errorf("tool %q has empty Annotations.Title", tool.Name)
		}
		if tool.Annotations.DestructiveHint == nil {
			t.Errorf("tool %q has nil Annotations.DestructiveHint", tool.Name)
		}
		if tool.Annotations.OpenWorldHint == nil {
			t.Errorf("tool %q has nil Annotations.OpenWorldHint", tool.Name)
		}
	}
}

// AssertNoSecrets fails t if any secret string appears inside output.
func AssertNoSecrets(t testing.TB, output string, secrets ...string) {
	t.Helper()
	for _, secret := range secrets {
		if secret != "" && strings.Contains(output, secret) {
			t.Errorf("output leaked forbidden value %q", secret)
		}
	}
}
