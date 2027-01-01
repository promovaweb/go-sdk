package sdkmcp

import (
	"io"
	"time"
)

// serverConfig holds the resolved configuration built from Option functions.
type serverConfig struct {
	// branding configures MCP server identity and Stage 2 visual metadata.
	branding Branding
	// permissions controls the server-level permission ceiling.
	permissions Permissions
	// requireElicitationForBulk blocks bulk destructive tools unless the client supports elicitation.
	requireElicitationForBulk bool
	// modules lists the registered modules in registration order.
	modules []Module
	// resources lists server-level static MCP resources in registration order.
	resources []Resource
	// resourceTemplates lists server-level MCP resource templates in registration order.
	resourceTemplates []ResourceTemplate
	// prompts lists server-level MCP prompts in registration order.
	prompts []Prompt
	// completionHandler optionally serves MCP completion/complete requests.
	completionHandler CompletionHandler
	// groups optionally activates tools matching these group names across modules.
	groups []string
	// allGroups activates every non-isolated group across all modules.
	allGroups bool
	// tools optionally activates tools matching these local or full names across modules.
	tools []string
	// includeDefault keeps Default tools active alongside server-level groups or tools.
	includeDefault bool
	// prefixPolicy controls whether single-module tools are prefixed with the module name.
	prefixPolicy PrefixPolicy
	// maxResponseBytes caps the serialized JSON size returned by any tool.
	maxResponseBytes int
	// confirmTTL sets the lifetime of fallback confirm_token values.
	confirmTTL time.Duration
	// maxPendingConfirms caps the number of pending confirmation tokens in memory.
	maxPendingConfirms int
	// usageRecorder receives sanitized UsageEvent records.
	usageRecorder UsageRecorder
	// errorTranslator converts handler errors into actionable *ToolError values.
	errorTranslator ErrorTranslator
	// stderr receives startup and diagnostic messages in STDIO mode.
	stderr io.Writer
	// now returns the current UTC time; overridable in tests.
	now func() time.Time
}

// Option configures a Server constructed with New.
type Option func(*serverConfig)

// WithBranding sets the server identity and white-label metadata.
func WithBranding(b Branding) Option {
	return func(c *serverConfig) {
		c.branding = b
	}
}

// WithPermissions replaces the server-level permission policy.
func WithPermissions(p Permissions) Option {
	return func(c *serverConfig) {
		c.permissions = p
	}
}

// AllowWrite enables non-destructive write tools on the server.
func AllowWrite() Option {
	return func(c *serverConfig) {
		c.permissions.Write = true
	}
}

// AllowBulkWrite enables high-impact bulk write tools on the server.
// Write permission must also be enabled for bulk write tools to run.
func AllowBulkWrite() Option {
	return func(c *serverConfig) {
		c.permissions.BulkWrite = true
	}
}

// AllowDelete enables single-item destructive delete tools on the server.
func AllowDelete() Option {
	return func(c *serverConfig) {
		c.permissions.Delete = true
	}
}

// AllowBulkDestructive enables bulk destructive tools on the server.
// Delete permission must also be enabled for bulk destructive tools to run.
func AllowBulkDestructive() Option {
	return func(c *serverConfig) {
		c.permissions.BulkDestructive = true
	}
}

// RequireElicitationForBulk requires client MCP Elicitation support before
// executing any bulk destructive tool, refusing the confirm_token fallback.
func RequireElicitationForBulk() Option {
	return func(c *serverConfig) {
		c.requireElicitationForBulk = true
	}
}

// WithModule registers a Module on the server.
func WithModule(m Module) Option {
	return func(c *serverConfig) {
		c.modules = append(c.modules, m)
	}
}

// WithGroups activates all tools belonging to the listed groups across modules.
func WithGroups(groups ...string) Option {
	return func(c *serverConfig) {
		c.groups = append(c.groups, groups...)
	}
}

// WithAllGroups activates all tools belonging to non-isolated groups across
// all registered modules. Groups declared in Module.IsolatedGroups are never
// activated by WithAllGroups and must be named explicitly in WithGroups.
func WithAllGroups() Option {
	return func(c *serverConfig) {
		c.allGroups = true
	}
}

// WithTools activates tools matching the listed local or prefixed names.
func WithTools(names ...string) Option {
	return func(c *serverConfig) {
		c.tools = append(c.tools, names...)
	}
}

// WithIncludeDefault keeps default-profile tools active in addition to
// groups or tools selected with WithGroups or WithTools.
func WithIncludeDefault() Option {
	return func(c *serverConfig) {
		c.includeDefault = true
	}
}

// WithPrefixPolicy controls whether tool names are prefixed when a single
// module is registered. Multiple modules always prefix tool names.
func WithPrefixPolicy(policy PrefixPolicy) Option {
	return func(c *serverConfig) {
		c.prefixPolicy = policy
	}
}

// WithMaxResponseBytes sets the maximum serialized byte size of tool responses.
func WithMaxResponseBytes(n int) Option {
	return func(c *serverConfig) {
		c.maxResponseBytes = n
	}
}

// WithConfirmTTL sets the validity duration of fallback confirm_token values.
func WithConfirmTTL(d time.Duration) Option {
	return func(c *serverConfig) {
		c.confirmTTL = d
	}
}

// WithMaxPendingConfirms sets the maximum number of pending confirmation tokens
// or RequestState entries kept in memory simultaneously.
func WithMaxPendingConfirms(n int) Option {
	return func(c *serverConfig) {
		c.maxPendingConfirms = n
	}
}

// WithUsageRecorder configures where sanitized tool usage events are sent.
func WithUsageRecorder(r UsageRecorder) Option {
	return func(c *serverConfig) {
		c.usageRecorder = r
	}
}

// WithErrorTranslator configures a custom translator from domain errors to *ToolError.
func WithErrorTranslator(fn ErrorTranslator) Option {
	return func(c *serverConfig) {
		c.errorTranslator = fn
	}
}

// WithStderr sets the writer used for STDIO startup and diagnostic logs.
// Defaults to os.Stderr; never writes to os.Stdout.
func WithStderr(w io.Writer) Option {
	return func(c *serverConfig) {
		c.stderr = w
	}
}

// WithClock overrides the clock used for timestamps and confirm_token expiration.
func WithClock(now func() time.Time) Option {
	return func(c *serverConfig) {
		c.now = now
	}
}

// WithResource registers a static MCP resource on the server.
func WithResource(r Resource) Option {
	return func(c *serverConfig) {
		c.resources = append(c.resources, r)
	}
}

// WithResourceTemplate registers an RFC 6570 MCP resource template on the server.
func WithResourceTemplate(t ResourceTemplate) Option {
	return func(c *serverConfig) {
		c.resourceTemplates = append(c.resourceTemplates, t)
	}
}

// WithPrompt registers an MCP prompt on the server.
func WithPrompt(p Prompt) Option {
	return func(c *serverConfig) {
		c.prompts = append(c.prompts, p)
	}
}

// WithCompletionHandler configures the MCP completion/complete handler on the server.
func WithCompletionHandler(fn CompletionHandler) Option {
	return func(c *serverConfig) {
		c.completionHandler = fn
	}
}
