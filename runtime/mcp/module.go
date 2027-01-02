package sdkmcp

import (
	"context"
	"encoding/json"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
)

// PrefixPolicy controls how module names prefix registered MCP tool names.
type PrefixPolicy int

const (
	// PrefixAlways prefixes every tool with "<module>_" for consistent naming.
	PrefixAlways PrefixPolicy = iota
	// PrefixMultiOnly omits the prefix when only one module is registered and
	// applies "<module>_" automatically when two or more modules are registered.
	PrefixMultiOnly
)

// Branding configures the visible identity of the MCP server across protocol
// metadata and, in Stage 2, embedded HTTP login and consent screens.
type Branding struct {
	// Name is the MCP server implementation name.
	Name string
	// Version is the MCP server implementation version.
	Version string
	// Instructions is the optional server-level instructions sent to MCP clients.
	Instructions string
	// PrimaryHex is the optional brand accent color used on Stage 2 HTML screens.
	PrimaryHex string
	// LogoURL is the optional logo URL used on Stage 2 HTML screens.
	LogoURL string
	// SupportText is the optional support contact line shown on Stage 2 screens.
	SupportText string
	// TermsURL is the optional terms of service URL shown on Stage 2 screens.
	TermsURL string
	// PrivacyURL is the optional privacy policy URL shown on Stage 2 screens.
	PrivacyURL string
}

// AccountLister lists the non-secret account aliases owned by an authenticated subject.
type AccountLister interface {
	// ListAccounts returns the account aliases available to subject.
	ListAccounts(ctx context.Context, subject string) ([]string, error)
}

// AccountListerFunc adapts a function into an AccountLister.
type AccountListerFunc func(ctx context.Context, subject string) ([]string, error)

// ListAccounts calls f(ctx, subject).
func (f AccountListerFunc) ListAccounts(ctx context.Context, subject string) ([]string, error) {
	return f(ctx, subject)
}

// ToolCall provides the parsed arguments, account alias, and caller identity
// to a tool handler or preview builder.
type ToolCall struct {
	// Tool is the exposed MCP tool name.
	Tool string
	// Module is the owning module name.
	Module string
	// Account is the optional account alias extracted from the "account" argument.
	Account string
	// Identity is the authenticated caller identity (local identity in STDIO).
	Identity auth.Identity
	// Actor is the resolved go-sdk identity.Actor for the current caller.
	Actor identity.Actor
	// TenantID is the optional validated tenant identifier for the current call.
	TenantID string
	// RawArguments holds the raw JSON object arguments without confirm_token.
	RawArguments json.RawMessage
	// Arguments holds the decoded argument map without confirm_token.
	Arguments map[string]any
}

// Decode unmarshals the tool call arguments into dst.
func (c ToolCall) Decode(dst any) error {
	return json.Unmarshal(c.RawArguments, dst)
}

// ToolHandler executes one MCP tool and returns a JSON-serializable payload.
type ToolHandler func(ctx context.Context, call ToolCall) (any, error)

// ToolRateLimit configures an optional sliding-window rate limit for one tool.
type ToolRateLimit struct {
	// MaxUnits is the maximum number of units allowed within Window.
	MaxUnits int
	// Window is the sliding window duration.
	Window time.Duration
	// KeyFunc optionally derives the rate-limit bucket key from call.
	// When nil, defaults to call.Identity.Subject + ":" + call.Account.
	KeyFunc func(call ToolCall) string
	// CostFunc optionally computes how many units one call consumes.
	// When nil or returning <= 0, defaults to 1 unit per call.
	CostFunc func(call ToolCall) int
}

// Tool declares a single MCP tool owned by a Module.
type Tool struct {
	// Name is the local tool name within its module (for example, "list").
	Name string
	// Description explains what the tool does and when an agent should call it.
	Description string
	// Group classifies the tool into an optional feature group (for example, "tickets").
	Group string
	// Default marks whether this tool belongs to the lean default profile.
	Default bool
	// Permission declares the minimum permission class required for this tool.
	Permission Permission
	// BulkDestructive marks high-impact irreversible bulk actions, disabled by default.
	BulkDestructive bool
	// BulkWrite marks high-impact bulk write actions (such as broadcasts or campaigns), disabled by default.
	BulkWrite bool
	// RequireConfirmation forces confirmation even for non-delete tools.
	RequireConfirmation bool
	// ShouldConfirm optionally decides at call time whether a non-delete tool
	// requires human confirmation. It cannot bypass mandatory confirmation on
	// PermissionDelete, BulkDestructive, BulkWrite, or DestructiveHint tools.
	ShouldConfirm func(ctx context.Context, call ToolCall) (bool, error)
	// RateLimit optionally enforces a per-tool sliding-window rate limit using the server clock.
	RateLimit *ToolRateLimit
	// Preview optionally generates a custom human-readable preview before confirmation.
	Preview PreviewFunc
	// InputSchema is the JSON Schema object describing the tool input.
	// When nil, an empty JSON object schema is used.
	InputSchema json.RawMessage
	// OutputSchema is the optional JSON Schema object describing the tool output.
	OutputSchema json.RawMessage
	// Annotations holds the mandatory MCP ToolAnnotations for this tool.
	Annotations *mcp.ToolAnnotations
	// Handler implements the tool behavior.
	Handler ToolHandler
}

// requiresConfirmation reports whether executing t unconditionally requires human confirmation.
func (t Tool) requiresConfirmation() bool {
	if t.Permission == PermissionDelete || t.BulkDestructive || t.BulkWrite || t.RequireConfirmation {
		return true
	}
	return t.Annotations != nil && t.Annotations.DestructiveHint != nil && *t.Annotations.DestructiveHint
}

// mayRequireConfirmation reports whether executing t may require confirmation
// either unconditionally or conditionally via ShouldConfirm.
func (t Tool) mayRequireConfirmation() bool {
	return t.requiresConfirmation() || t.ShouldConfirm != nil
}

// Module groups the tools, optional permission ceiling, and account metadata
// exposed by one SDK or service.
type Module struct {
	// Name uniquely identifies the module (for example, "tickets" or "orkesio").
	Name string
	// Description summarizes what the module exposes.
	Description string
	// Tools lists all tools offered by the module.
	Tools []Tool
	// Groups optionally restricts enabled tools in this module to the listed groups.
	Groups []string
	// AllGroups enables every non-isolated group declared by this module.
	// Groups listed in IsolatedGroups are never activated by AllGroups.
	AllGroups bool
	// IsolatedGroups lists sensitive groups (for example, "money_out" or "integrations")
	// that can only be activated when explicitly named in Groups or WithGroups,
	// never by AllGroups or WithAllGroups.
	IsolatedGroups []string
	// EnabledTools optionally restricts enabled tools in this module to the listed local names.
	EnabledTools []string
	// IncludeDefault keeps Default tools enabled alongside Groups or EnabledTools.
	IncludeDefault bool
	// Permissions optionally caps permissions for tools in this module.
	Permissions *Permissions
	// Accounts optionally lists accounts available to the caller for this module.
	Accounts AccountLister
	// Resources optionally declares static MCP resources owned by this module.
	Resources []Resource
	// ResourceTemplates optionally declares RFC 6570 MCP resource templates owned by this module.
	ResourceTemplates []ResourceTemplate
	// Prompts optionally declares MCP prompts owned by this module.
	Prompts []Prompt
}
