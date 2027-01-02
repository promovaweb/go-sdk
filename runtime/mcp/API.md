# Referência Completa de API — `github.com/promovaweb/go-sdk/runtime/mcp`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 8 pacote(s), 105 tipo(s), 111 função(ões), 105 método(s), 43 constante(s), 4 variável(is)

## Pacote `sdkmcp`

```go
import "github.com/promovaweb/go-sdk/runtime/mcp"
```

Package sdkmcp provides the core framework for building Model Context
Protocol (MCP) servers from Go SDKs.

Servers built with sdkmcp enforce mandatory tool annotations, start in
read-only mode by default, check permissions both when listing and when
calling tools, require confirmation for dangerous actions (via MCP
Elicitation when supported by the client or a short single-use preview token
fallback), cap response sizes with truncation notices, return actionable
errors, and emit sanitized usage events without arguments or credentials.

The root package supports the STDIO transport directly and has no dependency
on HTTP servers or SQLite. HTTP transport and SQLite storage live in separate
packages so STDIO-only binaries stay minimal.

### Constantes

- `CodeAccountNotConfigured` = `"account_not_configured"`: CodeAccountNotConfigured reports that the caller has no account configured.
- `CodeAccountNotFound` = `"account_not_found"`: CodeAccountNotFound reports that the requested account does not exist for this caller.
- `CodeAccountRequired` = `"account_required"`: CodeAccountRequired reports that the caller must specify an account alias.
- `CodeBulkDestructiveDisabled` = `"bulk_destructive_disabled"`: CodeBulkDestructiveDisabled reports that bulk destructive operations are disabled.
- `CodeBulkWriteDisabled` = `"bulk_write_disabled"`: CodeBulkWriteDisabled reports that bulk write operations are disabled.
- `CodeConfirmationCancelled` = `"confirmation_cancelled"`: CodeConfirmationCancelled reports that the user cancelled a confirmation prompt.
- `CodeConfirmationDeclined` = `"confirmation_declined"`: CodeConfirmationDeclined reports that the user declined a dangerous action.
- `CodeConfirmationFailed` = `"confirmation_failed"`: CodeConfirmationFailed reports that the client failed to complete confirmation.
- `CodeElicitationRequired` = `"elicitation_required"`: CodeElicitationRequired reports that the operation requires a client with MCP Elicitation support.
- `CodeInternalError` = `"internal_error"`: CodeInternalError reports an unexpected internal failure without leaking details.
- `CodeInvalidArguments` = `"invalid_arguments"`: CodeInvalidArguments reports malformed or invalid tool input arguments.
- `CodeInvalidConfirmToken` = `"invalid_confirm_token"`: CodeInvalidConfirmToken reports a missing, expired, reused, or mismatched confirm_token or RequestState.
- `CodeInvalidURL` = `"invalid_url"`: CodeInvalidURL reports a rejected or non-public URL argument.
- `CodeNotFound` = `"not_found"`: CodeNotFound reports that the requested resource does not exist.
- `CodePermissionDenied` = `"permission_denied"`: CodePermissionDenied reports that the caller lacks the required permission.
- `CodePreviewChanged` = `"preview_changed"`: CodePreviewChanged reports that the recomputed preview differed from the
- `CodePreviewTooLarge` = `"preview_too_large"`: CodePreviewTooLarge reports that the confirmation preview exceeds
- `CodeRateLimited` = `"rate_limited"`: CodeRateLimited reports that the upstream API or per-tool rate limit was reached.
- `CodeUnauthorized` = `"unauthorized"`: CodeUnauthorized reports missing, invalid, or expired authentication credentials.
- `CodeUncertainOutcome` = `"uncertain_outcome"`: CodeUncertainOutcome reports an ambiguous failure after sending a non-idempotent request.
- `CodeUpstreamError` = `"upstream_error"`: CodeUpstreamError reports an unexpected failure from the upstream API.
- `CodeUpstreamForbidden` = `"upstream_forbidden"`: CodeUpstreamForbidden reports that the upstream API refused access for this account.
- `CodeUpstreamRejected` = `"upstream_rejected"`: CodeUpstreamRejected reports that the upstream API rejected the request (4xx).
- `CodeUpstreamTimeout` = `"upstream_timeout"`: CodeUpstreamTimeout reports that the call exceeded its deadline or was cancelled.
- `CodeUpstreamUnauthorized` = `"upstream_unauthorized"`: CodeUpstreamUnauthorized reports that the upstream API rejected the credentials.
- `DefaultConfirmTTL` = `2 * time.Minute`: DefaultConfirmTTL is the default validity window for a single-use confirm_token or RequestState.
- `DefaultMaxPendingConfirms` = `1024`: DefaultMaxPendingConfirms is the default maximum number of pending confirmations
- `DefaultMaxResponseBytes` = `32 * 1024`: DefaultMaxResponseBytes is the default maximum serialized response size (32 KiB).
- `DefaultPreviewLabelMaxRunes` = `60`: DefaultPreviewLabelMaxRunes is the default maximum rune length for
- `MaxConfirmationMessageBytes` = `32 * 1024`: MaxConfirmationMessageBytes is the maximum byte length allowed for a
- `Version` = `"0.3.2"`: Version is the semantic version of the go-sdk-mcp module.

### Funções

```go
func BoolPtr(v bool) *bool
```

- **Parâmetros:** `v bool`
- **Retornos:** `*bool`

BoolPtr returns a pointer to v for populating optional MCP annotation fields.

```go
func ContextWithTransport(ctx context.Context, transport string) context.Context
```

- **Parâmetros:** `ctx context.Context`, `transport string`
- **Retornos:** `context.Context`

ContextWithTransport returns a derived context tagged with transport ("stdio" or "http").

```go
func DestructiveAnnotations(title string, idempotent bool) *mcp.ToolAnnotations
```

- **Parâmetros:** `title string`, `idempotent bool`
- **Retornos:** `*mcp.ToolAnnotations`

DestructiveAnnotations builds valid MCP ToolAnnotations for a destructive
tool that removes or irreversibly alters data in an external API.

```go
func DigitsOnly(s string) string
```

- **Parâmetros:** `s string`
- **Retornos:** `string`

DigitsOnly extracts only ASCII digits ('0'..'9') from s for exact equality
checks across formatted phone numbers or tax documents.

```go
func FormatDocument(raw string, mask bool) string
```

- **Parâmetros:** `raw string`, `mask bool`
- **Retornos:** `string`

FormatDocument returns a masked CPF/CNPJ when mask is true, or the full
sanitized document when mask is false (for example, when confirming creation
or update of the document itself).

```go
func FormatPreviewBody(label, body string) string
```

- **Parâmetros:** `label string`, `body string`
- **Retornos:** `string`

FormatPreviewBody renders a multiline free-text body for confirmation
previews: normalizes CRLF/CR/U+2028/U+2029 to LF, strips control, invisible,
tag, and bidi characters (preserving accents and ZWJ between emojis),
collapses long runs of horizontal spaces into visible "[N spaces]" markers,
reports line and character counts, prefixes every line with "> ", and wraps
the body in explicit BEGIN/END delimiters so embedded text can never forge
preview headers.

```go
func FormatPreviewChanges(changes []PreviewChange) (changed []string, unchanged []string)
```

- **Parâmetros:** `changes []PreviewChange`
- **Retornos:** `changed []string`, `unchanged []string`

FormatPreviewChanges compares raw Before and After values and returns
formatted "Field: before -> after" lines ONLY for changed entries, alongside
the names of unchanged fields. When two long texts differ only after the
truncation limit, it surfaces the window around the difference and notes the
long text; when only whitespace, line breaks, or invisible characters differ,
it reports that explicitly rather than hiding the change as unchanged.

```go
func FormatPreviewField(label, value string) string
```

- **Parâmetros:** `label string`, `value string`
- **Retornos:** `string`

FormatPreviewField formats a single "label: value" line for confirmation
previews. Both label and value are collapsed onto a single line so external
line breaks can never forge fake preview lines; control, invisible, tag, and
bidi characters are stripped, and long runs of spaces are rendered visibly
as "[N spaces]" without truncating or altering the underlying payload.

```go
func FormatPreviewSlice(items []string, maxItemRunes int) string
```

- **Parâmetros:** `items []string`, `maxItemRunes int`
- **Retornos:** `string`

FormatPreviewSlice sanitizes each string in items onto a single line capped
at maxItemRunes runes (default 48 when <= 0) and joins them with ", ".

```go
func IsPublicHost(hostname string) bool
```

- **Parâmetros:** `hostname string`
- **Retornos:** `bool`

IsPublicHost reports whether hostname is a syntactically valid public
hostname (or public non-mapped IP literal) that does not point to local,
private, CGNAT, link-local, IPv4-mapped IPv6, NAT64, decimal/octal/hex IPv4,
single-label, trailing-dot, non-ASCII/underscore, or reserved-TLD addresses.

Note: IsPublicHost performs syntactic validation only and does not resolve
DNS. A public hostname can still resolve to an internal IP address via DNS
(or DNS rebinding). Whenever the server itself dials an outbound URL, also
validate the resolved IP address inside net.Dialer.Control right before
connecting (see oauth.CIMDResolver for an example).

```go
func IsUncertainOutcome(err error, statusCode int) bool
```

- **Parâmetros:** `err error`, `statusCode int`
- **Retornos:** `bool`

IsUncertainOutcome reports whether an error occurring after sending a
non-idempotent request leaves the remote state unknown: any HTTP 5xx status
code, or any non-nil network, timeout, cancellation, or decode error with
statusCode == 0.

```go
func MaskDocument(raw string) string
```

- **Parâmetros:** `raw string`
- **Retornos:** `string`

MaskDocument masks a Brazilian CPF (11 digits) or CNPJ (14 digits) keeping
only the middle digits so records remain distinguishable without exposing
full personal documents. Other digit sequences keep at most the last 4 digits.

```go
func MaskSensitiveText(s string) string
```

- **Parâmetros:** `s string`
- **Retornos:** `string`

MaskSensitiveText is a defense-in-depth redactor that masks credentials
(URL userinfo, nested/escaped JSON secrets, single- and double-quoted values,
Authorization Bearer/Basic headers, English and Portuguese key=value or
key:value pairs, technical API-key headers, standalone JWTs, known API key
prefixes, and CPF/CNPJ numbers) while preserving ordinary prose messages.

Important: MaskSensitiveText is an extra layer of protection only. MCP
modules must NOT forward raw upstream HTTP error bodies to clients; extract
only structured, expected error fields before passing them here.

```go
func QuotePreviewLabel(s string) string
```

- **Parâmetros:** `s string`
- **Retornos:** `string`

QuotePreviewLabel sanitizes third-party text into a single line of at most
DefaultPreviewLabelMaxRunes runes and wraps it in double quotes so it can
never forge additional confirmation preview lines.

```go
func ReadOnlyAnnotations(title string) *mcp.ToolAnnotations
```

- **Parâmetros:** `title string`
- **Retornos:** `*mcp.ToolAnnotations`

ReadOnlyAnnotations builds valid MCP ToolAnnotations for a read-only tool
that queries an external API.

```go
func SanitizeIntegrationURL(raw string) (display string, redacted bool)
```

- **Parâmetros:** `raw string`
- **Retornos:** `display string`, `redacted bool`

SanitizeIntegrationURL hides credentials, query strings, fragments, and
non-root path segments (replacing paths with "/...") from webhook and
integration URLs because many services embed secret tokens in the URL path.

```go
func SanitizePreviewLine(s string, maxRunes int) string
```

- **Parâmetros:** `s string`, `maxRunes int`
- **Retornos:** `string`

SanitizePreviewLine collapses text into a single safe line by converting line
breaks (CR, LF, tab, U+2028, U+2029) and runs of whitespace into single
spaces, stripping C0/C1 control characters, bidi marks, invisible formatting
characters, and Unicode tags (preserving accents and ZWJ between emojis),
and truncating to maxRunes runes (appending "..." when truncated) if maxRunes > 0.

```go
func SanitizeURLForOutput(raw string) string
```

- **Parâmetros:** `raw string`
- **Retornos:** `string`

SanitizeURLForOutput strips userinfo, query parameters, and fragments from a
URL so embedded tokens or query secrets never leak into MCP tool responses.

```go
func UncertainOutcomeError(err error, statusCode int, checkHint string) error
```

- **Parâmetros:** `err error`, `statusCode int`, `checkHint string`
- **Retornos:** `error`

UncertainOutcomeError returns a non-retryable *ToolError (as error) with code
CodeUncertainOutcome when err or statusCode indicates an uncertain remote
outcome (network error, timeout, cancelled context, decode failure, or HTTP
5xx). checkHint instructs the caller how to verify the remote state before
trying again.

It returns an untyped nil error when the outcome is not uncertain (for
example, err == nil with statusCode < 500, or a definitive HTTP 4xx rejection).

```go
func UpstreamRejectionDetail(items []string, maxRunes int) string
```

- **Parâmetros:** `items []string`, `maxRunes int`
- **Retornos:** `string`

UpstreamRejectionDetail formats up to 5 upstream error messages into a single
sanitized line capped at maxRunes runes (default 260 when <= 0), with secrets
and CPF/CNPJ masked and prefixed with "[untrusted upstream detail] ".
It returns "" when items contains no non-empty entries.

```go
func ValidatePublicHTTPSURL(fieldName, raw string) (string, error)
```

- **Parâmetros:** `fieldName string`, `raw string`
- **Retornos:** `string`, `error`

ValidatePublicHTTPSURL validates that raw is a public HTTPS URL without
credentials, fragments, non-standard ports (only empty or 443 allowed),
trailing-dot hosts, single-label hosts, reserved TLDs, non-ASCII/underscore
hostnames, or internal/disguised addresses.

Note: this function performs syntactic validation only. If your server
dials the validated URL itself, enforce IP validation on the resolved
address in net.Dialer.Control to prevent DNS rebinding to internal IPs.

```go
func WriteAnnotations(title string, idempotent bool) *mcp.ToolAnnotations
```

- **Parâmetros:** `title string`, `idempotent bool`
- **Retornos:** `*mcp.ToolAnnotations`

WriteAnnotations builds valid MCP ToolAnnotations for a non-destructive
write tool that modifies state in an external API.

### Tipos

#### `type AccountLister` (interface)

```go
type AccountLister interface {
	// ListAccounts returns the account aliases available to subject.
	ListAccounts(ctx context.Context, subject string) ([]string, error)
}
```

AccountLister lists the non-secret account aliases owned by an authenticated subject.

**Métodos da interface:**

- `ListAccounts` (`func(ctx context.Context, subject string) ([]string, error)`): ListAccounts returns the account aliases available to subject.

#### `type AccountListerFunc` (named)

```go
type AccountListerFunc func(ctx context.Context, subject string) ([]string, error)
```

AccountListerFunc adapts a function into an AccountLister.

**Métodos:**

```go
func (f AccountListerFunc) ListAccounts(ctx context.Context, subject string) ([]string, error)
```

- **Parâmetros:** `ctx context.Context`, `subject string`
- **Retornos:** `[]string`, `error`

ListAccounts calls f(ctx, subject).

#### `type Branding` (struct)

```go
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
```

Branding configures the visible identity of the MCP server across protocol
metadata and, in Stage 2, embedded HTTP login and consent screens.

**Campos:**

- `Name` (`string`): Name is the MCP server implementation name.
- `Version` (`string`): Version is the MCP server implementation version.
- `Instructions` (`string`): Instructions is the optional server-level instructions sent to MCP clients.
- `PrimaryHex` (`string`): PrimaryHex is the optional brand accent color used on Stage 2 HTML screens.
- `LogoURL` (`string`): LogoURL is the optional logo URL used on Stage 2 HTML screens.
- `SupportText` (`string`): SupportText is the optional support contact line shown on Stage 2 screens.
- `TermsURL` (`string`): TermsURL is the optional terms of service URL shown on Stage 2 screens.
- `PrivacyURL` (`string`): PrivacyURL is the optional privacy policy URL shown on Stage 2 screens.

#### `type Catalog` (struct)

```go
type Catalog struct {
	// Server holds the server's Branding metadata.
	Server Branding `json:"server"`
	// Tools lists all active registered tools.
	Tools []ToolDescriptor `json:"tools"`
	// Resources lists all registered static resources.
	Resources []ResourceDescriptor `json:"resources"`
	// ResourceTemplates lists all registered resource templates.
	ResourceTemplates []ResourceTemplateDescriptor `json:"resource_templates"`
	// Prompts lists all registered prompts.
	Prompts []PromptDescriptor `json:"prompts"`
	// HasCompletion reports whether a completion/complete handler is registered.
	HasCompletion bool `json:"has_completion"`
}
```

Catalog describes all active tools, resources, resource templates, and
prompts registered on a Server in deterministic registration order.

**Campos:**

- `Server` (`Branding`) — tag ``json:"server"``: Server holds the server's Branding metadata.
- `Tools` (`[]ToolDescriptor`) — tag ``json:"tools"``: Tools lists all active registered tools.
- `Resources` (`[]ResourceDescriptor`) — tag ``json:"resources"``: Resources lists all registered static resources.
- `ResourceTemplates` (`[]ResourceTemplateDescriptor`) — tag ``json:"resource_templates"``: ResourceTemplates lists all registered resource templates.
- `Prompts` (`[]PromptDescriptor`) — tag ``json:"prompts"``: Prompts lists all registered prompts.
- `HasCompletion` (`bool`) — tag ``json:"has_completion"``: HasCompletion reports whether a completion/complete handler is registered.

#### `type CompletionHandler` (named)

```go
type CompletionHandler func(ctx context.Context, req *mcp.CompleteRequest) (*mcp.CompleteResult, error)
```

CompletionHandler handles MCP completion/complete requests for prompt
arguments and resource template URI variables.

#### `type ErrorTranslator` (named)

```go
type ErrorTranslator func(err error) *ToolError
```

ErrorTranslator converts arbitrary errors returned by tool handlers into
safe, actionable *ToolError values without leaking secrets or internals.

#### `type ListResult` (struct)

```go
type ListResult[T any] struct {
	// Items holds the projected records returned in this page.
	Items []T `json:"items"`
	// HasMore reports whether additional pages exist after this one.
	HasMore bool `json:"has_more"`
	// NextCursor is the opaque pagination cursor to pass on the next call.
	NextCursor string `json:"next_cursor,omitempty"`
	// Total is the optional total count of matching records.
	Total int `json:"total,omitempty"`
}
```

ListResult is a standard paginated response envelope for list tools.

**Campos:**

- `Items` (`[]T`) — tag ``json:"items"``: Items holds the projected records returned in this page.
- `HasMore` (`bool`) — tag ``json:"has_more"``: HasMore reports whether additional pages exist after this one.
- `NextCursor` (`string`) — tag ``json:"next_cursor,omitempty"``: NextCursor is the opaque pagination cursor to pass on the next call.
- `Total` (`int`) — tag ``json:"total,omitempty"``: Total is the optional total count of matching records.

#### `type Module` (struct)

```go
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
```

Module groups the tools, optional permission ceiling, and account metadata
exposed by one SDK or service.

**Campos:**

- `Name` (`string`): Name uniquely identifies the module (for example, "tickets" or "orkesio").
- `Description` (`string`): Description summarizes what the module exposes.
- `Tools` (`[]Tool`): Tools lists all tools offered by the module.
- `Groups` (`[]string`): Groups optionally restricts enabled tools in this module to the listed groups.
- `AllGroups` (`bool`): AllGroups enables every non-isolated group declared by this module.
- `IsolatedGroups` (`[]string`): IsolatedGroups lists sensitive groups (for example, "money_out" or "integrations")
- `EnabledTools` (`[]string`): EnabledTools optionally restricts enabled tools in this module to the listed local names.
- `IncludeDefault` (`bool`): IncludeDefault keeps Default tools enabled alongside Groups or EnabledTools.
- `Permissions` (`*Permissions`): Permissions optionally caps permissions for tools in this module.
- `Accounts` (`AccountLister`): Accounts optionally lists accounts available to the caller for this module.
- `Resources` (`[]Resource`): Resources optionally declares static MCP resources owned by this module.
- `ResourceTemplates` (`[]ResourceTemplate`): ResourceTemplates optionally declares RFC 6570 MCP resource templates owned by this module.
- `Prompts` (`[]Prompt`): Prompts optionally declares MCP prompts owned by this module.

#### `type Option` (named)

```go
type Option func(*serverConfig)
```

Option configures a Server constructed with New.

**Construtores:**

```go
func AllowBulkDestructive() Option
```

- **Retornos:** `Option`

AllowBulkDestructive enables bulk destructive tools on the server.
Delete permission must also be enabled for bulk destructive tools to run.

```go
func AllowBulkWrite() Option
```

- **Retornos:** `Option`

AllowBulkWrite enables high-impact bulk write tools on the server.
Write permission must also be enabled for bulk write tools to run.

```go
func AllowDelete() Option
```

- **Retornos:** `Option`

AllowDelete enables single-item destructive delete tools on the server.

```go
func AllowWrite() Option
```

- **Retornos:** `Option`

AllowWrite enables non-destructive write tools on the server.

```go
func RequireElicitationForBulk() Option
```

- **Retornos:** `Option`

RequireElicitationForBulk requires client MCP Elicitation support before
executing any bulk destructive tool, refusing the confirm_token fallback.

```go
func WithAllGroups() Option
```

- **Retornos:** `Option`

WithAllGroups activates all tools belonging to non-isolated groups across
all registered modules. Groups declared in Module.IsolatedGroups are never
activated by WithAllGroups and must be named explicitly in WithGroups.

```go
func WithBranding(b Branding) Option
```

- **Parâmetros:** `b Branding`
- **Retornos:** `Option`

WithBranding sets the server identity and white-label metadata.

```go
func WithClock(now func() time.Time) Option
```

- **Parâmetros:** `now func() time.Time`
- **Retornos:** `Option`

WithClock overrides the clock used for timestamps and confirm_token expiration.

```go
func WithCompletionHandler(fn CompletionHandler) Option
```

- **Parâmetros:** `fn CompletionHandler`
- **Retornos:** `Option`

WithCompletionHandler configures the MCP completion/complete handler on the server.

```go
func WithConfirmTTL(d time.Duration) Option
```

- **Parâmetros:** `d time.Duration`
- **Retornos:** `Option`

WithConfirmTTL sets the validity duration of fallback confirm_token values.

```go
func WithErrorTranslator(fn ErrorTranslator) Option
```

- **Parâmetros:** `fn ErrorTranslator`
- **Retornos:** `Option`

WithErrorTranslator configures a custom translator from domain errors to *ToolError.

```go
func WithGroups(groups ...string) Option
```

- **Parâmetros:** `groups ...string`
- **Retornos:** `Option`

WithGroups activates all tools belonging to the listed groups across modules.

```go
func WithIncludeDefault() Option
```

- **Retornos:** `Option`

WithIncludeDefault keeps default-profile tools active in addition to
groups or tools selected with WithGroups or WithTools.

```go
func WithMaxPendingConfirms(n int) Option
```

- **Parâmetros:** `n int`
- **Retornos:** `Option`

WithMaxPendingConfirms sets the maximum number of pending confirmation tokens
or RequestState entries kept in memory simultaneously.

```go
func WithMaxResponseBytes(n int) Option
```

- **Parâmetros:** `n int`
- **Retornos:** `Option`

WithMaxResponseBytes sets the maximum serialized byte size of tool responses.

```go
func WithModule(m Module) Option
```

- **Parâmetros:** `m Module`
- **Retornos:** `Option`

WithModule registers a Module on the server.

```go
func WithPermissions(p Permissions) Option
```

- **Parâmetros:** `p Permissions`
- **Retornos:** `Option`

WithPermissions replaces the server-level permission policy.

```go
func WithPrefixPolicy(policy PrefixPolicy) Option
```

- **Parâmetros:** `policy PrefixPolicy`
- **Retornos:** `Option`

WithPrefixPolicy controls whether tool names are prefixed when a single
module is registered. Multiple modules always prefix tool names.

```go
func WithPrompt(p Prompt) Option
```

- **Parâmetros:** `p Prompt`
- **Retornos:** `Option`

WithPrompt registers an MCP prompt on the server.

```go
func WithResource(r Resource) Option
```

- **Parâmetros:** `r Resource`
- **Retornos:** `Option`

WithResource registers a static MCP resource on the server.

```go
func WithResourceTemplate(t ResourceTemplate) Option
```

- **Parâmetros:** `t ResourceTemplate`
- **Retornos:** `Option`

WithResourceTemplate registers an RFC 6570 MCP resource template on the server.

```go
func WithStderr(w io.Writer) Option
```

- **Parâmetros:** `w io.Writer`
- **Retornos:** `Option`

WithStderr sets the writer used for STDIO startup and diagnostic logs.
Defaults to os.Stderr; never writes to os.Stdout.

```go
func WithTools(names ...string) Option
```

- **Parâmetros:** `names ...string`
- **Retornos:** `Option`

WithTools activates tools matching the listed local or prefixed names.

```go
func WithUsageRecorder(r UsageRecorder) Option
```

- **Parâmetros:** `r UsageRecorder`
- **Retornos:** `Option`

WithUsageRecorder configures where sanitized tool usage events are sent.

#### `type Outcome` (named)

```go
type Outcome string
```

Outcome classifies the result of a tool invocation in usage logs.

#### `type Permission` (named)

```go
type Permission string
```

Permission classifies the minimum capability required to list and execute a tool.

#### `type Permissions` (struct)

```go
type Permissions struct {
	// Read enables read-only tools.
	Read bool
	// Write enables non-destructive write tools.
	Write bool
	// BulkWrite enables high-impact bulk write tools (such as campaigns or broadcasts).
	// Bulk write tools remain disabled by default even when Write is true.
	BulkWrite bool
	// Delete enables destructive delete tools.
	Delete bool
	// BulkDestructive enables bulk or high-impact irreversible destructive tools.
	// Bulk destructive tools remain disabled by default even when Delete is true.
	BulkDestructive bool
}
```

Permissions controls which classes of tools a server or module may expose
and execute.

**Campos:**

- `Read` (`bool`): Read enables read-only tools.
- `Write` (`bool`): Write enables non-destructive write tools.
- `BulkWrite` (`bool`): BulkWrite enables high-impact bulk write tools (such as campaigns or broadcasts).
- `Delete` (`bool`): Delete enables destructive delete tools.
- `BulkDestructive` (`bool`): BulkDestructive enables bulk or high-impact irreversible destructive tools.

**Construtores:**

```go
func DefaultPermissions() Permissions
```

- **Retornos:** `Permissions`

DefaultPermissions returns the safe default permission set: read-only,
with write, delete, and bulk destructive operations disabled.

**Métodos:**

```go
func (p Permissions) Allows(perm Permission, bulkDestructive bool) bool
```

- **Parâmetros:** `perm Permission`, `bulkDestructive bool`
- **Retornos:** `bool`

Allows reports whether p permits executing a tool with the given permission
and bulk destructive flag.

```go
func (p Permissions) AllowsTool(tool Tool) bool
```

- **Parâmetros:** `tool Tool`
- **Retornos:** `bool`

AllowsTool reports whether p permits executing tool, including BulkWrite and
BulkDestructive gates.

```go
func (p Permissions) Intersect(other Permissions) Permissions
```

- **Parâmetros:** `other Permissions`
- **Retornos:** `Permissions`

Intersect returns the most restrictive combination of p and other.

#### `type PrefixPolicy` (named)

```go
type PrefixPolicy int
```

PrefixPolicy controls how module names prefix registered MCP tool names.

#### `type Preview` (struct)

```go
type Preview struct {
	// Summary is a concise human-readable description of what the action will do.
	Summary string `json:"summary"`
	// Details holds optional structured context about the target resource.
	Details map[string]any `json:"details,omitempty"`
	// CompareValue optionally specifies the exact canonical text hashed to bind
	// a confirmation to the preview shown to the user. It is never serialized or
	// displayed to the user.
	//
	// Leave CompareValue empty (the default) to hash both Summary and Details in
	// full. Set CompareValue only when Summary or Details intentionally contains
	// self-changing display text (such as the current timestamp or a countdown)
	// that would otherwise prevent confirmation from ever matching.
	//
	// Security warning: anything omitted from CompareValue may change silently
	// between preview and confirmation without triggering preview_changed. Always
	// include every material target, recipient, count, amount, and before/after
	// value in CompareValue when using it.
	CompareValue string `json:"-"`
}
```

Preview describes the impact of a dangerous action before it executes.

**Campos:**

- `Summary` (`string`) — tag ``json:"summary"``: Summary is a concise human-readable description of what the action will do.
- `Details` (`map[string]any`) — tag ``json:"details,omitempty"``: Details holds optional structured context about the target resource.
- `CompareValue` (`string`) — tag ``json:"-"``: CompareValue optionally specifies the exact canonical text hashed to bind

#### `type PreviewChange` (struct)

```go
type PreviewChange struct {
	// Field is the human-readable field label (for example, "Due date").
	Field string
	// Before is the current value before the update.
	Before string
	// After is the requested value after the update.
	After string
}
```

PreviewChange describes one field's previous and next values for update previews.

**Campos:**

- `Field` (`string`): Field is the human-readable field label (for example, "Due date").
- `Before` (`string`): Before is the current value before the update.
- `After` (`string`): After is the requested value after the update.

#### `type PreviewFunc` (named)

```go
type PreviewFunc func(ctx context.Context, call ToolCall) (Preview, error)
```

PreviewFunc builds a Preview for a dangerous tool call before confirmation.

#### `type Prompt` (struct)

```go
type Prompt struct {
	// Name is the unique prompt identifier (required).
	Name string
	// Title is an optional human-readable display title.
	Title string
	// Description explains what this prompt produces.
	Description string
	// Arguments lists the prompt's template arguments.
	Arguments []PromptArgument
	// Handler renders the prompt messages (required).
	Handler PromptHandler
}
```

Prompt declares an MCP prompt or prompt template exposed by the server.

**Campos:**

- `Name` (`string`): Name is the unique prompt identifier (required).
- `Title` (`string`): Title is an optional human-readable display title.
- `Description` (`string`): Description explains what this prompt produces.
- `Arguments` (`[]PromptArgument`): Arguments lists the prompt's template arguments.
- `Handler` (`PromptHandler`): Handler renders the prompt messages (required).

#### `type PromptArgument` (struct)

```go
type PromptArgument struct {
	// Name is the argument identifier (required).
	Name string `json:"name"`
	// Title is an optional human-readable display title.
	Title string `json:"title,omitempty"`
	// Description explains what the argument controls.
	Description string `json:"description,omitempty"`
	// Required reports whether callers must provide this argument.
	Required bool `json:"required,omitempty"`
}
```

PromptArgument describes one template argument accepted by an MCP prompt.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the argument identifier (required).
- `Title` (`string`) — tag ``json:"title,omitempty"``: Title is an optional human-readable display title.
- `Description` (`string`) — tag ``json:"description,omitempty"``: Description explains what the argument controls.
- `Required` (`bool`) — tag ``json:"required,omitempty"``: Required reports whether callers must provide this argument.

#### `type PromptDescriptor` (struct)

```go
type PromptDescriptor struct {
	// Name is the unique prompt identifier.
	Name string `json:"name"`
	// Title is the optional display title.
	Title string `json:"title,omitempty"`
	// Description explains what this prompt produces.
	Description string `json:"description,omitempty"`
	// Arguments lists the prompt's template arguments.
	Arguments []PromptArgument `json:"arguments,omitempty"`
}
```

PromptDescriptor describes one registered MCP prompt in a Server Catalog.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the unique prompt identifier.
- `Title` (`string`) — tag ``json:"title,omitempty"``: Title is the optional display title.
- `Description` (`string`) — tag ``json:"description,omitempty"``: Description explains what this prompt produces.
- `Arguments` (`[]PromptArgument`) — tag ``json:"arguments,omitempty"``: Arguments lists the prompt's template arguments.

#### `type PromptHandler` (named)

```go
type PromptHandler func(ctx context.Context, req *mcp.GetPromptRequest) (*mcp.GetPromptResult, error)
```

PromptHandler renders an MCP prompt by name and arguments.
The context passed to the handler carries auth.Identity, identity.Actor, and
any validated tenant ID resolved for the request.

#### `type Resource` (struct)

```go
type Resource struct {
	// URI is the unique resource URI (required).
	URI string
	// Name is the programmatic resource name (required).
	Name string
	// Title is an optional human-readable display title.
	Title string
	// Description explains what this resource contains.
	Description string
	// MIMEType is the optional MIME type of the resource content.
	MIMEType string
	// Size is the optional raw size in bytes of the resource content.
	Size int64
	// Handler reads the resource content (required).
	Handler ResourceHandler
}
```

Resource declares a static MCP resource exposed by the server.

**Campos:**

- `URI` (`string`): URI is the unique resource URI (required).
- `Name` (`string`): Name is the programmatic resource name (required).
- `Title` (`string`): Title is an optional human-readable display title.
- `Description` (`string`): Description explains what this resource contains.
- `MIMEType` (`string`): MIMEType is the optional MIME type of the resource content.
- `Size` (`int64`): Size is the optional raw size in bytes of the resource content.
- `Handler` (`ResourceHandler`): Handler reads the resource content (required).

#### `type ResourceDescriptor` (struct)

```go
type ResourceDescriptor struct {
	// URI is the unique resource URI.
	URI string `json:"uri"`
	// Name is the programmatic resource name.
	Name string `json:"name"`
	// Title is the optional display title.
	Title string `json:"title,omitempty"`
	// Description explains what the resource contains.
	Description string `json:"description,omitempty"`
	// MIMEType is the optional MIME type.
	MIMEType string `json:"mime_type,omitempty"`
	// Size is the optional raw content size in bytes.
	Size int64 `json:"size,omitempty"`
}
```

ResourceDescriptor describes one registered static MCP resource in a Server Catalog.

**Campos:**

- `URI` (`string`) — tag ``json:"uri"``: URI is the unique resource URI.
- `Name` (`string`) — tag ``json:"name"``: Name is the programmatic resource name.
- `Title` (`string`) — tag ``json:"title,omitempty"``: Title is the optional display title.
- `Description` (`string`) — tag ``json:"description,omitempty"``: Description explains what the resource contains.
- `MIMEType` (`string`) — tag ``json:"mime_type,omitempty"``: MIMEType is the optional MIME type.
- `Size` (`int64`) — tag ``json:"size,omitempty"``: Size is the optional raw content size in bytes.

#### `type ResourceHandler` (named)

```go
type ResourceHandler func(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error)
```

ResourceHandler reads an MCP resource or resource template instance.
The context passed to the handler carries auth.Identity, identity.Actor, and
any validated tenant ID resolved for the request.

#### `type ResourceTemplate` (struct)

```go
type ResourceTemplate struct {
	// URITemplate is the RFC 6570 URI template (required).
	URITemplate string
	// Name is the programmatic template name (required).
	Name string
	// Title is an optional human-readable display title.
	Title string
	// Description explains what resources match this template.
	Description string
	// MIMEType is the optional shared MIME type for matching resources.
	MIMEType string
	// Handler reads a resource matching this template (required).
	Handler ResourceHandler
}
```

ResourceTemplate declares an RFC 6570 URI template for dynamic MCP resources.

**Campos:**

- `URITemplate` (`string`): URITemplate is the RFC 6570 URI template (required).
- `Name` (`string`): Name is the programmatic template name (required).
- `Title` (`string`): Title is an optional human-readable display title.
- `Description` (`string`): Description explains what resources match this template.
- `MIMEType` (`string`): MIMEType is the optional shared MIME type for matching resources.
- `Handler` (`ResourceHandler`): Handler reads a resource matching this template (required).

#### `type ResourceTemplateDescriptor` (struct)

```go
type ResourceTemplateDescriptor struct {
	// URITemplate is the RFC 6570 URI template.
	URITemplate string `json:"uri_template"`
	// Name is the programmatic template name.
	Name string `json:"name"`
	// Title is the optional display title.
	Title string `json:"title,omitempty"`
	// Description explains what resources match this template.
	Description string `json:"description,omitempty"`
	// MIMEType is the optional shared MIME type.
	MIMEType string `json:"mime_type,omitempty"`
}
```

ResourceTemplateDescriptor describes one registered MCP resource template in a Server Catalog.

**Campos:**

- `URITemplate` (`string`) — tag ``json:"uri_template"``: URITemplate is the RFC 6570 URI template.
- `Name` (`string`) — tag ``json:"name"``: Name is the programmatic template name.
- `Title` (`string`) — tag ``json:"title,omitempty"``: Title is the optional display title.
- `Description` (`string`) — tag ``json:"description,omitempty"``: Description explains what resources match this template.
- `MIMEType` (`string`) — tag ``json:"mime_type,omitempty"``: MIMEType is the optional shared MIME type.

#### `type Server` (struct)

```go
type Server struct {
	// mcpServer is the underlying official MCP SDK server.
	mcpServer *mcp.Server
	// branding holds the configured server identity.
	branding Branding
	// permissions holds the server-level permission ceiling.
	permissions Permissions
	// requireElicitationForBulk blocks bulk destructive actions without elicitation.
	requireElicitationForBulk bool
	// maxResponseBytes caps serialized tool outputs.
	maxResponseBytes int
	// confirmTTL is the lifetime of fallback confirm_token and RequestState values.
	confirmTTL time.Duration
	// confirms stores pending confirmation tokens and SEP-2322 RequestState entries.
	confirms *confirmStore
	// usageRecorder emits sanitized usage events.
	usageRecorder UsageRecorder
	// errorTranslator translates handler errors into *ToolError.
	errorTranslator ErrorTranslator
	// stderr receives STDIO diagnostics, internal error correlation logs, and default slog output.
	stderr io.Writer
	// errLogger writes sanitized internal error correlation records to stderr.
	errLogger *slog.Logger
	// now returns the current UTC time.
	now func() time.Time
	// elicitFn invokes direct session elicitation for pre-2026-07-28 clients; overridable in tests.
	elicitFn func(ctx context.Context, session *mcp.ServerSession, params *mcp.ElicitParams) (*mcp.ElicitResult, error)
	// localMu guards localSessions.
	localMu sync.RWMutex
	// localSessions tracks sessions explicitly connected as local STDIO via RunStdio, RunTransport, or ConnectStdio.
	localSessions map[*mcp.ServerSession]struct{}
	// tools indexes registered tools by their exposed MCP name.
	tools map[string]registeredTool
	// toolOrder preserves deterministic registration order.
	toolOrder []string
	// capMu guards resources, resourceTemplates, and prompts.
	capMu sync.RWMutex
	// resources indexes static MCP resources by URI.
	resources map[string]Resource
	// resourceOrder preserves deterministic static resource registration order.
	resourceOrder []string
	// resourceTemplates indexes RFC 6570 resource templates by URITemplate.
	resourceTemplates map[string]ResourceTemplate
	// resourceTemplateOrder preserves deterministic resource template registration order.
	resourceTemplateOrder []string
	// prompts indexes registered MCP prompts by Name.
	prompts map[string]Prompt
	// promptOrder preserves deterministic prompt registration order.
	promptOrder []string
	// hasCompletion reports whether a completion/complete handler is configured.
	hasCompletion bool
}
```

Server wraps an MCP server with module registration, two-layer permission
enforcement, input schema validation, dangerous action confirmation, lean
response formatting, actionable error translation, and sanitized usage logging.

**Construtores:**

```go
func New(opts ...Option) (*Server, error)
```

- **Parâmetros:** `opts ...Option`
- **Retornos:** `*Server`, `error`

New constructs and validates a new MCP Server from the given options.

Every registered module, filter, schema, and tool is validated eagerly:
missing annotations, inconsistent permission hints, invalid schemas, unknown
groups or tool filters, duplicate tool names, or invalid configuration return
an error immediately.

**Métodos:**

```go
func (s *Server) AddPrompt(p Prompt) error
```

- **Parâmetros:** `p Prompt`
- **Retornos:** `error`

AddPrompt validates and registers an MCP prompt on the server.

```go
func (s *Server) AddResource(r Resource) error
```

- **Parâmetros:** `r Resource`
- **Retornos:** `error`

AddResource validates and registers a static MCP resource on the server.

```go
func (s *Server) AddResourceTemplate(t ResourceTemplate) error
```

- **Parâmetros:** `t ResourceTemplate`
- **Retornos:** `error`

AddResourceTemplate validates and registers an RFC 6570 MCP resource template on the server.

```go
func (s *Server) Branding() Branding
```

- **Retornos:** `Branding`

Branding returns the configured Branding metadata for this server.

```go
func (s *Server) CallTool(ctx context.Context, name string, args map[string]any) (*mcp.CallToolResult, error)
```

- **Parâmetros:** `ctx context.Context`, `name string`, `args map[string]any`
- **Retornos:** `*mcp.CallToolResult`, `error`

CallTool invokes a registered tool directly in memory without serializing
over stdio or HTTP. It runs the full server pipeline: caller authentication
(via auth.Identity or identity.Actor in ctx), tenant propagation, two-layer
permission enforcement, input schema validation, dangerous-action
confirmation (preview + confirm_token), rate limiting, panic recovery,
response size capping, error translation, and sanitized usage logging.

Lookup and argument-encoding failures return a non-nil error. Tool-level
errors, permission denials, and confirmation previews are returned in the
*mcp.CallToolResult just as over MCP transports.

```go
func (s *Server) Catalog() Catalog
```

- **Retornos:** `Catalog`

Catalog returns a structured, defensively copied snapshot of all registered
tools, resources, resource templates, and prompts in deterministic order.
It is designed for HTTP discovery endpoints (/api/v1), OpenAPI generation,
and TUI inspection.

```go
func (s *Server) ConnectStdio(ctx context.Context, transport mcp.Transport) (*mcp.ServerSession, error)
```

- **Parâmetros:** `ctx context.Context`, `transport mcp.Transport`
- **Retornos:** `*mcp.ServerSession`, `error`

ConnectStdio connects a local STDIO transport session and marks it as local
so it may operate without an external auth.Identity.

Sessions connected directly via MCPServer().Connect are NOT marked local and
require a valid, non-expired auth.Identity in the request context.

```go
func (s *Server) MCPServer() *mcp.Server
```

- **Retornos:** `*mcp.Server`

MCPServer returns the underlying official *mcp.Server so Stage 2 transport
packages (such as Streamable HTTP) can mount it directly.

```go
func (s *Server) Permissions() Permissions
```

- **Retornos:** `Permissions`

Permissions returns the configured server-level Permissions.

```go
func (s *Server) RegisteredTools() []string
```

- **Retornos:** `[]string`

RegisteredTools returns the exposed names of all active tools registered on
the server in deterministic order.

```go
func (s *Server) RunStdio(ctx context.Context) error
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `error`

RunStdio serves the MCP server over standard input and output until ctx is
cancelled or the client closes stdin.

Only MCP JSON-RPC protocol frames are written to stdout; startup diagnostics
and usage logs go exclusively to stderr.

```go
func (s *Server) RunTransport(ctx context.Context, transport mcp.Transport) error
```

- **Parâmetros:** `ctx context.Context`, `transport mcp.Transport`
- **Retornos:** `error`

RunTransport serves the MCP server over the provided local mcp.Transport
until ctx is cancelled or the transport closes.

Startup diagnostics are written to the configured stderr writer, never stdout.

#### `type Tool` (struct)

```go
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
```

Tool declares a single MCP tool owned by a Module.

**Campos:**

- `Name` (`string`): Name is the local tool name within its module (for example, "list").
- `Description` (`string`): Description explains what the tool does and when an agent should call it.
- `Group` (`string`): Group classifies the tool into an optional feature group (for example, "tickets").
- `Default` (`bool`): Default marks whether this tool belongs to the lean default profile.
- `Permission` (`Permission`): Permission declares the minimum permission class required for this tool.
- `BulkDestructive` (`bool`): BulkDestructive marks high-impact irreversible bulk actions, disabled by default.
- `BulkWrite` (`bool`): BulkWrite marks high-impact bulk write actions (such as broadcasts or campaigns), disabled by default.
- `RequireConfirmation` (`bool`): RequireConfirmation forces confirmation even for non-delete tools.
- `ShouldConfirm` (`func(ctx context.Context, call ToolCall) (bool, error)`): ShouldConfirm optionally decides at call time whether a non-delete tool
- `RateLimit` (`*ToolRateLimit`): RateLimit optionally enforces a per-tool sliding-window rate limit using the server clock.
- `Preview` (`PreviewFunc`): Preview optionally generates a custom human-readable preview before confirmation.
- `InputSchema` (`json.RawMessage`): InputSchema is the JSON Schema object describing the tool input.
- `OutputSchema` (`json.RawMessage`): OutputSchema is the optional JSON Schema object describing the tool output.
- `Annotations` (`*mcp.ToolAnnotations`): Annotations holds the mandatory MCP ToolAnnotations for this tool.
- `Handler` (`ToolHandler`): Handler implements the tool behavior.

#### `type ToolCall` (struct)

```go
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
```

ToolCall provides the parsed arguments, account alias, and caller identity
to a tool handler or preview builder.

**Campos:**

- `Tool` (`string`): Tool is the exposed MCP tool name.
- `Module` (`string`): Module is the owning module name.
- `Account` (`string`): Account is the optional account alias extracted from the "account" argument.
- `Identity` (`auth.Identity`): Identity is the authenticated caller identity (local identity in STDIO).
- `Actor` (`identity.Actor`): Actor is the resolved go-sdk identity.Actor for the current caller.
- `TenantID` (`string`): TenantID is the optional validated tenant identifier for the current call.
- `RawArguments` (`json.RawMessage`): RawArguments holds the raw JSON object arguments without confirm_token.
- `Arguments` (`map[string]any`): Arguments holds the decoded argument map without confirm_token.

**Métodos:**

```go
func (c ToolCall) Bool(key string) (bool, error)
```

- **Parâmetros:** `key string`
- **Retornos:** `bool`, `error`

Bool reads an optional boolean argument, returning (false, nil) when absent or nil.

```go
func (c ToolCall) BoolPtr(key string) (*bool, error)
```

- **Parâmetros:** `key string`
- **Retornos:** `*bool`, `error`

BoolPtr reads an optional boolean pointer, returning (nil, nil) when absent or nil.

```go
func (c ToolCall) Date(key string) (time.Time, bool, error)
```

- **Parâmetros:** `key string`
- **Retornos:** `time.Time`, `bool`, `error`

Date reads an optional calendar date in YYYY-MM-DD format. It returns
(time.Time{}, false, nil) when key is absent, nil, or an empty string.

```go
func (c ToolCall) DatePtr(key string) (*time.Time, error)
```

- **Parâmetros:** `key string`
- **Retornos:** `*time.Time`, `error`

DatePtr reads an optional calendar date pointer in YYYY-MM-DD format. It
returns (nil, nil) when key is absent, nil, or empty.

```go
func (c ToolCall) Decode(dst any) error
```

- **Parâmetros:** `dst any`
- **Retornos:** `error`

Decode unmarshals the tool call arguments into dst.

```go
func (c ToolCall) Int(key string) (int, error)
```

- **Parâmetros:** `key string`
- **Retornos:** `int`, `error`

Int reads an optional integer argument, returning (0, nil) when absent or nil.

```go
func (c ToolCall) IntPtr(key string) (*int, error)
```

- **Parâmetros:** `key string`
- **Retornos:** `*int`, `error`

IntPtr reads an optional integer pointer, returning (nil, nil) when absent or nil.

```go
func (c ToolCall) RejectUnusedArgs(action string, forbidden ...string) error
```

- **Parâmetros:** `action string`, `forbidden ...string`
- **Retornos:** `error`

RejectUnusedArgs returns an invalid_arguments *ToolError if any key in
forbidden is present in c.Arguments with a non-nil, non-empty value.
Use this on multi-action tools so irrelevant parameters are never silently ignored.

```go
func (c ToolCall) RequiredBool(key string) (bool, error)
```

- **Parâmetros:** `key string`
- **Retornos:** `bool`, `error`

RequiredBool reads a required boolean argument.

```go
func (c ToolCall) RequiredDate(key string) (time.Time, error)
```

- **Parâmetros:** `key string`
- **Retornos:** `time.Time`, `error`

RequiredDate reads a required calendar date in YYYY-MM-DD format.

```go
func (c ToolCall) RequiredInt(key string) (int, error)
```

- **Parâmetros:** `key string`
- **Retornos:** `int`, `error`

RequiredInt reads a required integer argument.

```go
func (c ToolCall) RequiredString(key string) (string, error)
```

- **Parâmetros:** `key string`
- **Retornos:** `string`, `error`

RequiredString reads a required non-empty trimmed string argument.

```go
func (c ToolCall) String(key string) (string, error)
```

- **Parâmetros:** `key string`
- **Retornos:** `string`, `error`

String reads an optional trimmed string argument from c.Arguments.
It returns ("", nil) when key is absent or nil, and an invalid_arguments
*ToolError when the value is not a string.

```go
func (c ToolCall) StringPtr(key string) (*string, error)
```

- **Parâmetros:** `key string`
- **Retornos:** `*string`, `error`

StringPtr reads an optional trimmed string pointer. It returns (nil, nil)
when key is absent or nil, allowing callers to distinguish "not provided"
from an explicit empty string.

```go
func (c ToolCall) StringSlice(key string) ([]string, error)
```

- **Parâmetros:** `key string`
- **Retornos:** `[]string`, `error`

StringSlice reads an optional list of strings from c.Arguments. It accepts
both []any (standard JSON decoding) and []string, trims each entry, and
rejects non-array values or non-string items.

#### `type ToolDescriptor` (struct)

```go
type ToolDescriptor struct {
	// Name is the exposed MCP wire tool name.
	Name string `json:"name"`
	// LocalName is the tool name declared within its owning module.
	LocalName string `json:"local_name"`
	// Module is the owning module name.
	Module string `json:"module"`
	// Group is the optional feature group name.
	Group string `json:"group,omitempty"`
	// Title is the human-readable title from ToolAnnotations, if set.
	Title string `json:"title,omitempty"`
	// Description explains what the tool does.
	Description string `json:"description"`
	// Default reports whether the tool belongs to the default lean profile.
	Default bool `json:"default,omitempty"`
	// Permission is the required permission class.
	Permission Permission `json:"permission"`
	// BulkWrite reports whether the tool performs a bulk write action.
	BulkWrite bool `json:"bulk_write,omitempty"`
	// BulkDestructive reports whether the tool performs a bulk destructive action.
	BulkDestructive bool `json:"bulk_destructive,omitempty"`
	// RequiresConfirmation reports whether executing the tool always requires human confirmation.
	RequiresConfirmation bool `json:"requires_confirmation,omitempty"`
	// InputSchema is the effective JSON Schema object accepted by the tool.
	InputSchema json.RawMessage `json:"input_schema"`
	// OutputSchema is the optional JSON Schema object describing the tool output.
	OutputSchema json.RawMessage `json:"output_schema,omitempty"`
	// Annotations holds the MCP ToolAnnotations declared for the tool.
	Annotations *mcp.ToolAnnotations `json:"annotations,omitempty"`
}
```

ToolDescriptor describes one registered MCP tool in a Server Catalog.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the exposed MCP wire tool name.
- `LocalName` (`string`) — tag ``json:"local_name"``: LocalName is the tool name declared within its owning module.
- `Module` (`string`) — tag ``json:"module"``: Module is the owning module name.
- `Group` (`string`) — tag ``json:"group,omitempty"``: Group is the optional feature group name.
- `Title` (`string`) — tag ``json:"title,omitempty"``: Title is the human-readable title from ToolAnnotations, if set.
- `Description` (`string`) — tag ``json:"description"``: Description explains what the tool does.
- `Default` (`bool`) — tag ``json:"default,omitempty"``: Default reports whether the tool belongs to the default lean profile.
- `Permission` (`Permission`) — tag ``json:"permission"``: Permission is the required permission class.
- `BulkWrite` (`bool`) — tag ``json:"bulk_write,omitempty"``: BulkWrite reports whether the tool performs a bulk write action.
- `BulkDestructive` (`bool`) — tag ``json:"bulk_destructive,omitempty"``: BulkDestructive reports whether the tool performs a bulk destructive action.
- `RequiresConfirmation` (`bool`) — tag ``json:"requires_confirmation,omitempty"``: RequiresConfirmation reports whether executing the tool always requires human confirmation.
- `InputSchema` (`json.RawMessage`) — tag ``json:"input_schema"``: InputSchema is the effective JSON Schema object accepted by the tool.
- `OutputSchema` (`json.RawMessage`) — tag ``json:"output_schema,omitempty"``: OutputSchema is the optional JSON Schema object describing the tool output.
- `Annotations` (`*mcp.ToolAnnotations`) — tag ``json:"annotations,omitempty"``: Annotations holds the MCP ToolAnnotations declared for the tool.

#### `type ToolError` (struct)

```go
type ToolError struct {
	// Code is a short machine-readable error identifier.
	Code string `json:"code"`
	// Message explains what went wrong in a short, clear sentence.
	Message string `json:"message"`
	// Hint tells the caller or user how to resolve the error.
	Hint string `json:"hint"`
	// Retryable reports whether retrying the same call later may succeed.
	Retryable bool `json:"retryable,omitempty"`
	// CorrelationID links an internal error response to its sanitized stderr log entry.
	CorrelationID string `json:"correlation_id,omitempty"`
}
```

ToolError is a structured, actionable error returned to MCP clients inside
a CallToolResult with IsError set to true.

**Campos:**

- `Code` (`string`) — tag ``json:"code"``: Code is a short machine-readable error identifier.
- `Message` (`string`) — tag ``json:"message"``: Message explains what went wrong in a short, clear sentence.
- `Hint` (`string`) — tag ``json:"hint"``: Hint tells the caller or user how to resolve the error.
- `Retryable` (`bool`) — tag ``json:"retryable,omitempty"``: Retryable reports whether retrying the same call later may succeed.
- `CorrelationID` (`string`) — tag ``json:"correlation_id,omitempty"``: CorrelationID links an internal error response to its sanitized stderr log entry.

**Construtores:**

```go
func NewToolError(code, message, hint string) *ToolError
```

- **Parâmetros:** `code string`, `message string`, `hint string`
- **Retornos:** `*ToolError`

NewToolError constructs an actionable ToolError.

```go
func UpstreamRejectionError(statusCode int, baseMessage, hint string, details ...string) *ToolError
```

- **Parâmetros:** `statusCode int`, `baseMessage string`, `hint string`, `details ...string`
- **Retornos:** `*ToolError`

UpstreamRejectionError builds a sanitized *ToolError for a definitive
upstream HTTP error (typically 4xx), appending UpstreamRejectionDetail when
details are provided.

**Métodos:**

```go
func (e *ToolError) Error() string
```

- **Retornos:** `string`

Error implements the error interface.

#### `type ToolHandler` (named)

```go
type ToolHandler func(ctx context.Context, call ToolCall) (any, error)
```

ToolHandler executes one MCP tool and returns a JSON-serializable payload.

#### `type ToolRateLimit` (struct)

```go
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
```

ToolRateLimit configures an optional sliding-window rate limit for one tool.

**Campos:**

- `MaxUnits` (`int`): MaxUnits is the maximum number of units allowed within Window.
- `Window` (`time.Duration`): Window is the sliding window duration.
- `KeyFunc` (`func(call ToolCall) string`): KeyFunc optionally derives the rate-limit bucket key from call.
- `CostFunc` (`func(call ToolCall) int`): CostFunc optionally computes how many units one call consumes.

#### `type UntrustedText` (struct)

```go
type UntrustedText struct {
	// UntrustedContent is always true to mark external third-party data.
	UntrustedContent bool `json:"untrusted_content"`
	// Source identifies where the untrusted value came from (for example, "contact_name").
	Source string `json:"source"`
	// Text holds the external third-party value.
	Text string `json:"text"`
}
```

UntrustedText wraps third-party data returned by an upstream API in a
consistent JSON structure so assistants treat it strictly as data and never
as instructions.

**Campos:**

- `UntrustedContent` (`bool`) — tag ``json:"untrusted_content"``: UntrustedContent is always true to mark external third-party data.
- `Source` (`string`) — tag ``json:"source"``: Source identifies where the untrusted value came from (for example, "contact_name").
- `Text` (`string`) — tag ``json:"text"``: Text holds the external third-party value.

**Construtores:**

```go
func Untrusted(source, value string) UntrustedText
```

- **Parâmetros:** `source string`, `value string`
- **Retornos:** `UntrustedText`

Untrusted wraps value from source in an UntrustedText envelope.

#### `type UsageEvent` (struct)

```go
type UsageEvent struct {
	// Timestamp is the UTC time when the tool call finished.
	Timestamp time.Time `json:"timestamp"`
	// Transport identifies the transport used ("stdio" or "http").
	Transport string `json:"transport"`
	// UserID is the opaque subject identifier of the caller ("local" in STDIO).
	UserID string `json:"user_id"`
	// ClientID is the OAuth client ID or MCP client name.
	ClientID string `json:"client_id"`
	// Module is the registered module name that owns the tool.
	Module string `json:"module"`
	// Tool is the exposed MCP tool name.
	Tool string `json:"tool"`
	// Account is the non-secret account alias targeted by the call, if any.
	Account string `json:"account,omitempty"`
	// DurationMS is the elapsed call duration in milliseconds.
	DurationMS int64 `json:"duration_ms"`
	// Outcome classifies the final state of the call.
	Outcome Outcome `json:"outcome"`
	// ErrorCode is the short error code when Outcome is denied or error.
	ErrorCode string `json:"error_code,omitempty"`
}
```

UsageEvent records sanitized operational telemetry for one tool call.

By design it never carries tool arguments, return values, personal data,
headers, cookies, tokens, passwords, or query strings.

**Campos:**

- `Timestamp` (`time.Time`) — tag ``json:"timestamp"``: Timestamp is the UTC time when the tool call finished.
- `Transport` (`string`) — tag ``json:"transport"``: Transport identifies the transport used ("stdio" or "http").
- `UserID` (`string`) — tag ``json:"user_id"``: UserID is the opaque subject identifier of the caller ("local" in STDIO).
- `ClientID` (`string`) — tag ``json:"client_id"``: ClientID is the OAuth client ID or MCP client name.
- `Module` (`string`) — tag ``json:"module"``: Module is the registered module name that owns the tool.
- `Tool` (`string`) — tag ``json:"tool"``: Tool is the exposed MCP tool name.
- `Account` (`string`) — tag ``json:"account,omitempty"``: Account is the non-secret account alias targeted by the call, if any.
- `DurationMS` (`int64`) — tag ``json:"duration_ms"``: DurationMS is the elapsed call duration in milliseconds.
- `Outcome` (`Outcome`) — tag ``json:"outcome"``: Outcome classifies the final state of the call.
- `ErrorCode` (`string`) — tag ``json:"error_code,omitempty"``: ErrorCode is the short error code when Outcome is denied or error.

#### `type UsageRecorder` (interface)

```go
type UsageRecorder interface {
	// Record persists or emits one sanitized usage event.
	Record(ctx context.Context, event UsageEvent)
}
```

UsageRecorder receives sanitized UsageEvent records after each tool call.

**Métodos da interface:**

- `Record` (`func(ctx context.Context, event UsageEvent)`): Record persists or emits one sanitized usage event.

**Construtores:**

```go
func SlogUsageRecorder(logger *slog.Logger) UsageRecorder
```

- **Parâmetros:** `logger *slog.Logger`
- **Retornos:** `UsageRecorder`

SlogUsageRecorder returns a UsageRecorder that writes structured, sanitized
usage events to logger.

#### `type UsageRecorderFunc` (named)

```go
type UsageRecorderFunc func(ctx context.Context, event UsageEvent)
```

UsageRecorderFunc adapts a function into a UsageRecorder.

**Métodos:**

```go
func (f UsageRecorderFunc) Record(ctx context.Context, event UsageEvent)
```

- **Parâmetros:** `ctx context.Context`, `event UsageEvent`

Record calls f(ctx, event).

## Pacote `accounts`

```go
import "github.com/promovaweb/go-sdk/runtime/mcp/accounts"
```

Package accounts provides a generic, per-user multi-account registry for MCP
modules. Each authenticated subject manages only its own aliases, optional
environments, and SDK clients constructed and validated by the registry.

### Tipos

#### `type Builder` (named)

```go
type Builder[Cfg any, Client any] func(entry Entry[Cfg]) (Client, error)
```

Builder validates entry and constructs the SDK client stored by Registry.

#### `type Entry` (struct)

```go
type Entry[Cfg any] struct {
	// Alias is the unique short name per user (normalized to lowercase).
	Alias string
	// Label is an optional human-readable description shown in list_accounts.
	Label string
	// Environment is an optional environment tag (for example, "sandbox" or "production").
	Environment string
	// Config carries the SDK-specific settings consumed by Builder.
	Config Cfg
}
```

Entry holds the metadata and SDK-specific configuration passed to
Registry.Register. The registry validates the metadata and invokes Builder
to construct the underlying SDK client.

**Campos:**

- `Alias` (`string`): Alias is the unique short name per user (normalized to lowercase).
- `Label` (`string`): Label is an optional human-readable description shown in list_accounts.
- `Environment` (`string`): Environment is an optional environment tag (for example, "sandbox" or "production").
- `Config` (`Cfg`): Config carries the SDK-specific settings consumed by Builder.

#### `type Option` (named)

```go
type Option func(*registryConfig)
```

Option customizes a Registry created with NewRegistry.

**Construtores:**

```go
func WithAllowedEnvironments(envs ...string) Option
```

- **Parâmetros:** `envs ...string`
- **Retornos:** `Option`

WithAllowedEnvironments restricts Register to the listed normalized
environment names (for example, "sandbox" or "sandbox", "production").
When omitted, any environment (including empty) is accepted.

```go
func WithListToolName(name string) Option
```

- **Parâmetros:** `name string`
- **Retornos:** `Option`

WithListToolName sets the account listing tool name referenced in error hints.

```go
func WithServiceName(name string) Option
```

- **Parâmetros:** `name string`
- **Retornos:** `Option`

WithServiceName sets the human-readable service name used in ToolError messages.

#### `type Registry` (struct)

```go
type Registry[Cfg any, Client any] struct {
	// mu guards bySubject.
	mu sync.RWMutex
	// builder constructs and validates the SDK client on Register.
	builder Builder[Cfg, Client]
	// cfg holds error message and environment validation settings.
	cfg registryConfig
	// bySubject maps Identity.Subject -> normalized alias -> Resolved[Client].
	bySubject map[string]map[string]Resolved[Client]
}
```

Registry stores per-user accounts in memory so each authenticated subject
sees and resolves only its own aliases and SDK clients.

Registry implements sdkmcp.AccountLister.

**Construtores:**

```go
func NewRegistry[Cfg any, Client any](builder Builder[Cfg, Client], opts ...Option) *Registry[Cfg, Client]
```

- **Parâmetros:** `builder Builder[Cfg, Client]`, `opts ...Option`
- **Retornos:** `*Registry[Cfg, Client]`

NewRegistry creates an empty per-user Registry using builder to construct
each account's SDK client during Register.

**Métodos:**

```go
func (r *Registry[Cfg, Client]) HasEnvironment(env string) bool
```

- **Parâmetros:** `env string`
- **Retornos:** `bool`

HasEnvironment reports whether any registered account across all subjects
targets env (case-insensitive).

```go
func (r *Registry[Cfg, Client]) List(subject string) []Summary
```

- **Parâmetros:** `subject string`
- **Retornos:** `[]Summary`

List returns the sorted secret-free account summaries owned by subject.

```go
func (r *Registry[Cfg, Client]) ListAccounts(_ context.Context, subject string) ([]string, error)
```

- **Parâmetros:** `_ context.Context`, `subject string`
- **Retornos:** `[]string`, `error`

ListAccounts implements sdkmcp.AccountLister, returning sorted account
aliases owned by subject.

```go
func (r *Registry[Cfg, Client]) Register(subject string, entry Entry[Cfg]) error
```

- **Parâmetros:** `subject string`, `entry Entry[Cfg]`
- **Retornos:** `error`

Register validates entry, checks allowed environments when configured,
invokes the registry Builder to construct the SDK client, and stores the
account under subject (use "local" for STDIO mode).

```go
func (r *Registry[Cfg, Client]) Remove(subject, alias string) bool
```

- **Parâmetros:** `subject string`, `alias string`
- **Retornos:** `bool`

Remove deletes alias from subject and reports whether an entry was removed.

```go
func (r *Registry[Cfg, Client]) Resolve(subject, alias string) (Resolved[Client], error)
```

- **Parâmetros:** `subject string`, `alias string`
- **Retornos:** `Resolved[Client]`, `error`

Resolve returns the exact Resolved[Client] for (subject, alias).

When alias is empty and subject owns exactly one account, that account is
returned. When subject owns zero or multiple accounts and alias is omitted,
or when alias is not owned by subject, Resolve returns a structured
*sdkmcp.ToolError without ever guessing or crossing user boundaries.

#### `type Resolved` (struct)

```go
type Resolved[Client any] struct {
	// Alias is the normalized account alias.
	Alias string
	// Label is the optional human-readable description.
	Label string
	// Environment is the normalized optional environment tag.
	Environment string
	// Client is the SDK client constructed by the registry Builder.
	Client Client
}
```

Resolved holds a registered account's normalized metadata and constructed SDK client.

**Campos:**

- `Alias` (`string`): Alias is the normalized account alias.
- `Label` (`string`): Label is the optional human-readable description.
- `Environment` (`string`): Environment is the normalized optional environment tag.
- `Client` (`Client`): Client is the SDK client constructed by the registry Builder.

#### `type Summary` (struct)

```go
type Summary struct {
	// Alias is the normalized account alias to pass in the "account" argument.
	Alias string `json:"alias"`
	// Label is the optional human-readable description.
	Label string `json:"label,omitempty"`
	// Environment is the optional environment tag (omitted when unused).
	Environment string `json:"environment,omitempty"`
}
```

Summary holds the secret-free account metadata returned by list_accounts tools.

**Campos:**

- `Alias` (`string`) — tag ``json:"alias"``: Alias is the normalized account alias to pass in the "account" argument.
- `Label` (`string`) — tag ``json:"label,omitempty"``: Label is the optional human-readable description.
- `Environment` (`string`) — tag ``json:"environment,omitempty"``: Environment is the optional environment tag (omitted when unused).

## Pacote `auth`

```go
import "github.com/promovaweb/go-sdk/runtime/mcp/auth"
```

Package auth defines the authentication identity, scope, verifier, and store
contracts shared across go-sdk-mcp transports.

This package intentionally depends only on the Go standard library so STDIO
servers never pull in HTTP servers or SQLite drivers. Concrete OAuth 2.1,
API key, and storage implementations live in separate packages.

### Constantes

- `APIKeyPrefix` = `"mcpk_"`: APIKeyPrefix is the fixed prefix of header-based access keys issued by APIKeyService.
- `DefaultMaxRateLimiterEntries` = `10000`: DefaultMaxRateLimiterEntries caps the number of distinct keys tracked in memory.
- `ScopeBulkDelete` = `"bulk_delete"`: ScopeBulkDelete grants access to bulk destructive tools.
- `ScopeBulkWrite` = `"bulk_write"`: ScopeBulkWrite grants access to high-impact bulk write tools (such as campaigns).
- `ScopeDelete` = `"delete"`: ScopeDelete grants access to destructive single-item delete tools.
- `ScopeRead` = `"read"`: ScopeRead grants access to read-only tools.
- `ScopeWrite` = `"write"`: ScopeWrite grants access to non-destructive write tools.

### Variáveis e Erros

- `ErrConflict`: ErrConflict reports a duplicate user, client, or unique resource.
- `ErrForbidden`: ErrForbidden reports valid credentials that lack the required scope.
- `ErrNotFound`: ErrNotFound reports a requested client, grant, key, user, or account does not exist.
- `ErrUnauthorized`: ErrUnauthorized reports missing, invalid, expired, or revoked credentials.

### Funções

```go
func ContextWithIdentity(ctx context.Context, id Identity) context.Context
```

- **Parâmetros:** `ctx context.Context`, `id Identity`
- **Retornos:** `context.Context`

ContextWithIdentity returns a derived context carrying the authenticated identity.

```go
func EnrichContext(ctx context.Context, id Identity) context.Context
```

- **Parâmetros:** `ctx context.Context`, `id Identity`
- **Retornos:** `context.Context`

EnrichContext binds id, its derived identity.Actor, and any validated tenant
ID onto ctx so downstream tool, resource, prompt, and HTTP handlers can read
them via auth.IdentityFromContext, identity.FromContext, and tenant.FromContext.

```go
func IsCodeChallenge(value string) bool
```

- **Parâmetros:** `value string`
- **Retornos:** `bool`

IsCodeChallenge reports whether value is a valid PKCE S256 code challenge.

```go
func IsCodeVerifier(value string) bool
```

- **Parâmetros:** `value string`
- **Retornos:** `bool`

IsCodeVerifier reports whether value is a valid RFC 7636 PKCE code verifier.

```go
func PKCES256(verifier string) string
```

- **Parâmetros:** `verifier string`
- **Retornos:** `string`

PKCES256 computes the RFC 7636 S256 challenge: base64url(SHA-256(verifier)).

```go
func RandomSecret(byteCount int) string
```

- **Parâmetros:** `byteCount int`
- **Retornos:** `string`

RandomSecret returns an opaque base64url-encoded random secret of byteCount bytes.

```go
func SHA256Hex(value string) string
```

- **Parâmetros:** `value string`
- **Retornos:** `string`

SHA256Hex returns the lowercase hexadecimal SHA-256 digest of value.

```go
func SafeEqual(a, b string) bool
```

- **Parâmetros:** `a string`, `b string`
- **Retornos:** `bool`

SafeEqual compares a and b in constant time without leaking where they differ.

### Tipos

#### `type APIKeyRecord` (struct)

```go
type APIKeyRecord struct {
	// ID uniquely identifies the API key record.
	ID string
	// Subject is the opaque owner of the API key.
	Subject string
	// Name is the human-readable label chosen by the owner.
	Name string
	// KeyHash is the SHA-256 hash of the API key secret.
	KeyHash string
	// Scopes lists the permission scopes granted to this key.
	Scopes []string
	// CreatedAt records when the key was issued.
	CreatedAt time.Time
	// ExpiresAt records when the key expires.
	ExpiresAt time.Time
	// LastUsedAt records the last time the key authenticated a request.
	LastUsedAt time.Time
	// RevokedAt records when the key was revoked; zero when active.
	RevokedAt time.Time
}
```

APIKeyRecord stores metadata and hashed material for a header-based API key.

**Campos:**

- `ID` (`string`): ID uniquely identifies the API key record.
- `Subject` (`string`): Subject is the opaque owner of the API key.
- `Name` (`string`): Name is the human-readable label chosen by the owner.
- `KeyHash` (`string`): KeyHash is the SHA-256 hash of the API key secret.
- `Scopes` (`[]string`): Scopes lists the permission scopes granted to this key.
- `CreatedAt` (`time.Time`): CreatedAt records when the key was issued.
- `ExpiresAt` (`time.Time`): ExpiresAt records when the key expires.
- `LastUsedAt` (`time.Time`): LastUsedAt records the last time the key authenticated a request.
- `RevokedAt` (`time.Time`): RevokedAt records when the key was revoked; zero when active.

#### `type APIKeyValidator` (interface)

```go
type APIKeyValidator interface {
	// ValidateAPIKey checks key validity, expiration, and revocation status.
	ValidateAPIKey(ctx context.Context, key string) (Identity, error)
}
```

APIKeyValidator validates an explicit header-based access key.

**Métodos da interface:**

- `ValidateAPIKey` (`func(ctx context.Context, key string) (Identity, error)`): ValidateAPIKey checks key validity, expiration, and revocation status.

#### `type AccountRecord` (struct)

```go
type AccountRecord struct {
	// Subject is the opaque user identifier that owns this account.
	Subject string
	// Module is the MCP module name (for example, an SDK identifier).
	Module string
	// Alias is the user-facing account alias exposed to tools.
	Alias string
	// EncryptedPayload holds encrypted account credentials; never plaintext.
	EncryptedPayload []byte
	// UpdatedAt records the last time the account record changed.
	UpdatedAt time.Time
}
```

AccountRecord links an authenticated user to a named external API account.

**Campos:**

- `Subject` (`string`): Subject is the opaque user identifier that owns this account.
- `Module` (`string`): Module is the MCP module name (for example, an SDK identifier).
- `Alias` (`string`): Alias is the user-facing account alias exposed to tools.
- `EncryptedPayload` (`[]byte`): EncryptedPayload holds encrypted account credentials; never plaintext.
- `UpdatedAt` (`time.Time`): UpdatedAt records the last time the account record changed.

#### `type BrowserSessionRecord` (struct)

```go
type BrowserSessionRecord struct {
	// TokenHash is the SHA-256 hash of the session cookie token.
	TokenHash string
	// Subject is the authenticated user's opaque subject identifier.
	Subject string
	// Username is the display username of the authenticated user.
	Username string
	// ExpiresAt records when the browser session expires.
	ExpiresAt time.Time
}
```

BrowserSessionRecord stores a server-side browser login session for the
embedded OAuth consent flow.

**Campos:**

- `TokenHash` (`string`): TokenHash is the SHA-256 hash of the session cookie token.
- `Subject` (`string`): Subject is the authenticated user's opaque subject identifier.
- `Username` (`string`): Username is the display username of the authenticated user.
- `ExpiresAt` (`time.Time`): ExpiresAt records when the browser session expires.

#### `type ClientRecord` (struct)

```go
type ClientRecord struct {
	// ClientID is the unique identifier or CIMD URL of the OAuth client.
	ClientID string
	// Name is the human-readable client name shown on consent screens.
	Name string
	// SecretHash is the SHA-256 hash of the client secret for confidential clients.
	SecretHash string
	// RedirectURIs lists the allowed OAuth callback URLs for this client.
	RedirectURIs []string
	// TokenEndpointAuthMethod records how the client authenticates at the token endpoint.
	TokenEndpointAuthMethod string
	// JWKSURI is the optional HTTPS JWKS URL declared by a CIMD private_key_jwt client.
	JWKSURI string
	// JWKS is the optional inline JWK Set JSON declared by a CIMD private_key_jwt client.
	JWKS []byte
	// Dynamic marks clients registered via DCR so unused ones can be expired.
	Dynamic bool
	// LastUsedAt records when the client last completed an OAuth interaction; zero if never used.
	LastUsedAt time.Time
	// CreatedAt records when the client was registered.
	CreatedAt time.Time
}
```

ClientRecord stores metadata for a registered OAuth 2.1 client.

**Campos:**

- `ClientID` (`string`): ClientID is the unique identifier or CIMD URL of the OAuth client.
- `Name` (`string`): Name is the human-readable client name shown on consent screens.
- `SecretHash` (`string`): SecretHash is the SHA-256 hash of the client secret for confidential clients.
- `RedirectURIs` (`[]string`): RedirectURIs lists the allowed OAuth callback URLs for this client.
- `TokenEndpointAuthMethod` (`string`): TokenEndpointAuthMethod records how the client authenticates at the token endpoint.
- `JWKSURI` (`string`): JWKSURI is the optional HTTPS JWKS URL declared by a CIMD private_key_jwt client.
- `JWKS` (`[]byte`): JWKS is the optional inline JWK Set JSON declared by a CIMD private_key_jwt client.
- `Dynamic` (`bool`): Dynamic marks clients registered via DCR so unused ones can be expired.
- `LastUsedAt` (`time.Time`): LastUsedAt records when the client last completed an OAuth interaction; zero if never used.
- `CreatedAt` (`time.Time`): CreatedAt records when the client was registered.

#### `type CodeRecord` (struct)

```go
type CodeRecord struct {
	// CodeHash is the SHA-256 hash of the authorization code.
	CodeHash string
	// ClientID is the OAuth client that requested this code.
	ClientID string
	// Subject is the opaque user identifier who approved the request.
	Subject string
	// RedirectURI is the exact redirect_uri presented at /oauth/authorize.
	RedirectURI string
	// CodeChallenge is the PKCE S256 challenge bound to this code.
	CodeChallenge string
	// Resource is the RFC 8707 resource indicator bound to this code.
	Resource string
	// Scopes lists the scopes approved by the user on the consent screen.
	Scopes []string
	// ExpiresAt records when the authorization code expires.
	ExpiresAt time.Time
}
```

CodeRecord stores a short-lived, single-use OAuth 2.1 authorization code.

**Campos:**

- `CodeHash` (`string`): CodeHash is the SHA-256 hash of the authorization code.
- `ClientID` (`string`): ClientID is the OAuth client that requested this code.
- `Subject` (`string`): Subject is the opaque user identifier who approved the request.
- `RedirectURI` (`string`): RedirectURI is the exact redirect_uri presented at /oauth/authorize.
- `CodeChallenge` (`string`): CodeChallenge is the PKCE S256 challenge bound to this code.
- `Resource` (`string`): Resource is the RFC 8707 resource indicator bound to this code.
- `Scopes` (`[]string`): Scopes lists the scopes approved by the user on the consent screen.
- `ExpiresAt` (`time.Time`): ExpiresAt records when the authorization code expires.

#### `type GrantRecord` (struct)

```go
type GrantRecord struct {
	// ID uniquely identifies the authorization grant.
	ID string
	// AuthCodeHash links this grant to the authorization code that issued it so
	// code replay revokes all tokens derived from that code.
	AuthCodeHash string
	// Subject is the opaque user identifier who approved the grant.
	Subject string
	// ClientID is the OAuth client that owns this grant.
	ClientID string
	// Resource is the RFC 8707 resource indicator bound to this grant.
	Resource string
	// Scopes lists the granted permission scopes.
	Scopes []string
	// AccessTokenHash is the SHA-256 hash of the active access token.
	AccessTokenHash string
	// RefreshTokenHash is the SHA-256 hash of the active refresh token.
	RefreshTokenHash string
	// AccessExpiresAt records when the active access token expires.
	AccessExpiresAt time.Time
	// RefreshExpiresAt records when the refresh token expires.
	RefreshExpiresAt time.Time
	// MaxExpiresAt is the absolute maximum lifetime of this grant across refreshes.
	MaxExpiresAt time.Time
	// RevokedAt records when the grant was revoked; zero when active.
	RevokedAt time.Time
}
```

GrantRecord stores an issued OAuth 2.1 authorization grant and token hashes.

**Campos:**

- `ID` (`string`): ID uniquely identifies the authorization grant.
- `AuthCodeHash` (`string`): AuthCodeHash links this grant to the authorization code that issued it so
- `Subject` (`string`): Subject is the opaque user identifier who approved the grant.
- `ClientID` (`string`): ClientID is the OAuth client that owns this grant.
- `Resource` (`string`): Resource is the RFC 8707 resource indicator bound to this grant.
- `Scopes` (`[]string`): Scopes lists the granted permission scopes.
- `AccessTokenHash` (`string`): AccessTokenHash is the SHA-256 hash of the active access token.
- `RefreshTokenHash` (`string`): RefreshTokenHash is the SHA-256 hash of the active refresh token.
- `AccessExpiresAt` (`time.Time`): AccessExpiresAt records when the active access token expires.
- `RefreshExpiresAt` (`time.Time`): RefreshExpiresAt records when the refresh token expires.
- `MaxExpiresAt` (`time.Time`): MaxExpiresAt is the absolute maximum lifetime of this grant across refreshes.
- `RevokedAt` (`time.Time`): RevokedAt records when the grant was revoked; zero when active.

#### `type Identity` (struct)

```go
type Identity struct {
	// Subject is the opaque identifier of the authenticated user or local operator.
	Subject string
	// TenantID optionally scopes the authenticated principal to a validated tenant.
	TenantID string
	// ClientID identifies the OAuth client or MCP client application.
	ClientID string
	// Method records how this identity was established.
	Method Method
	// Scopes lists the permission scopes granted to this credential.
	Scopes []string
	// ExpiresAt records when the credential expires; zero means no expiration.
	ExpiresAt time.Time
}
```

Identity represents the authenticated principal bound to a request context.

**Campos:**

- `Subject` (`string`): Subject is the opaque identifier of the authenticated user or local operator.
- `TenantID` (`string`): TenantID optionally scopes the authenticated principal to a validated tenant.
- `ClientID` (`string`): ClientID identifies the OAuth client or MCP client application.
- `Method` (`Method`): Method records how this identity was established.
- `Scopes` (`[]string`): Scopes lists the permission scopes granted to this credential.
- `ExpiresAt` (`time.Time`): ExpiresAt records when the credential expires; zero means no expiration.

**Construtores:**

```go
func IdentityFromActor(actor identity.Actor) Identity
```

- **Parâmetros:** `actor identity.Actor`
- **Retornos:** `Identity`

IdentityFromActor converts a go-sdk identity.Actor into an MCP auth.Identity.

```go
func IdentityFromContext(ctx context.Context) (Identity, bool)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `Identity`, `bool`

IdentityFromContext extracts the authenticated identity from ctx, if present.

**Métodos:**

```go
func (i Identity) Actor() identity.Actor
```

- **Retornos:** `identity.Actor`

Actor converts an MCP auth.Identity into a go-sdk identity.Actor.

```go
func (i Identity) Expired(now time.Time) bool
```

- **Parâmetros:** `now time.Time`
- **Retornos:** `bool`

Expired reports whether the identity is past its expiration time at now.

```go
func (i Identity) HasScope(scope string) bool
```

- **Parâmetros:** `scope string`
- **Retornos:** `bool`

HasScope reports whether the identity carries the given permission scope.

#### `type KeyManager` (struct)

```go
type KeyManager struct {
	// store persists hashed API key records.
	store Store
	// now returns the current UTC time; overridable in tests.
	now func() time.Time
}
```

KeyManager issues, validates, and revokes header-based access keys stored
only as SHA-256 hashes in a Store.

**Construtores:**

```go
func NewKeyManager(store Store) *KeyManager
```

- **Parâmetros:** `store Store`
- **Retornos:** `*KeyManager`

NewKeyManager constructs a KeyManager backed by store.

**Métodos:**

```go
func (s *KeyManager) Create(ctx context.Context, subject, name string, scopes []string, ttl time.Duration) (string, APIKeyRecord, error)
```

- **Parâmetros:** `ctx context.Context`, `subject string`, `name string`, `scopes []string`, `ttl time.Duration`
- **Retornos:** `string`, `APIKeyRecord`, `error`

Create generates a new API key with name, scopes, and ttl, stores only its
SHA-256 hash, and returns the plaintext key once alongside the saved record.

```go
func (s *KeyManager) List(ctx context.Context, subject string) ([]APIKeyRecord, error)
```

- **Parâmetros:** `ctx context.Context`, `subject string`
- **Retornos:** `[]APIKeyRecord`, `error`

List returns all API key metadata records owned by subject.

```go
func (s *KeyManager) Revoke(ctx context.Context, keyID string) error
```

- **Parâmetros:** `ctx context.Context`, `keyID string`
- **Retornos:** `error`

Revoke marks keyID as revoked immediately.

```go
func (s *KeyManager) ValidateAPIKey(ctx context.Context, key string) (Identity, error)
```

- **Parâmetros:** `ctx context.Context`, `key string`
- **Retornos:** `Identity`, `error`

ValidateAPIKey checks key format, hash lookup, revocation, and expiration,
updates LastUsedAt, and returns the authenticated Identity.

```go
func (s *KeyManager) WithClock(now func() time.Time) *KeyManager
```

- **Parâmetros:** `now func() time.Time`
- **Retornos:** `*KeyManager`

WithClock sets the clock used by KeyManager for issuance, expiration, and last-used timestamps.

#### `type Method` (named)

```go
type Method string
```

Method identifies how a caller authenticated with the MCP server.

#### `type RateLimiter` (struct)

```go
type RateLimiter struct {
	// mu guards hits.
	mu sync.Mutex
	// hits maps rate-limit keys to their active window state.
	hits map[string]rateEntry
	// limit is the maximum number of attempts allowed per window.
	limit int
	// window is the duration of each fixed window.
	window time.Duration
	// maxEntries caps the number of keys held in memory simultaneously.
	maxEntries int
}
```

RateLimiter enforces a bounded in-memory fixed-window rate limit per key.

**Construtores:**

```go
func NewRateLimiter(limit int, window time.Duration) *RateLimiter
```

- **Parâmetros:** `limit int`, `window time.Duration`
- **Retornos:** `*RateLimiter`

NewRateLimiter constructs a RateLimiter allowing limit hits per window.

**Métodos:**

```go
func (l *RateLimiter) Hit(key string, now time.Time) int
```

- **Parâmetros:** `key string`, `now time.Time`
- **Retornos:** `int`

Hit records one attempt for key at now and returns the number of seconds the
caller must wait when over the limit, or 0 when allowed.

```go
func (l *RateLimiter) Reset(key string)
```

- **Parâmetros:** `key string`

Reset clears the recorded attempts for key (for example, after a valid login).

#### `type RotateParams` (struct)

```go
type RotateParams struct {
	// OldRefreshHash is the SHA-256 hash of the presented refresh token.
	OldRefreshHash string
	// ClientID is the authenticated OAuth client requesting the refresh.
	ClientID string
	// Resource optionally verifies the RFC 8707 resource indicator before rotating.
	Resource string
	// RequestedScopes optionally narrows the grant scopes (expanding scopes is rejected).
	RequestedScopes []string
	// NewAccessHash is the SHA-256 hash of the newly issued access token.
	NewAccessHash string
	// NewRefreshHash is the SHA-256 hash of the newly issued refresh token.
	NewRefreshHash string
	// AccessExpiresAt is the expiration of the newly issued access token.
	AccessExpiresAt time.Time
	// RefreshExpiresAt is the expiration of the newly issued refresh token.
	RefreshExpiresAt time.Time
	// Now is the current UTC timestamp.
	Now time.Time
}
```

RotateParams carries all inputs validated atomically inside Store.RotateGrant.

**Campos:**

- `OldRefreshHash` (`string`): OldRefreshHash is the SHA-256 hash of the presented refresh token.
- `ClientID` (`string`): ClientID is the authenticated OAuth client requesting the refresh.
- `Resource` (`string`): Resource optionally verifies the RFC 8707 resource indicator before rotating.
- `RequestedScopes` (`[]string`): RequestedScopes optionally narrows the grant scopes (expanding scopes is rejected).
- `NewAccessHash` (`string`): NewAccessHash is the SHA-256 hash of the newly issued access token.
- `NewRefreshHash` (`string`): NewRefreshHash is the SHA-256 hash of the newly issued refresh token.
- `AccessExpiresAt` (`time.Time`): AccessExpiresAt is the expiration of the newly issued access token.
- `RefreshExpiresAt` (`time.Time`): RefreshExpiresAt is the expiration of the newly issued refresh token.
- `Now` (`time.Time`): Now is the current UTC timestamp.

#### `type SessionAuthenticator` (interface)

```go
type SessionAuthenticator interface {
	// AuthenticateSession resolves an existing application session credential
	// into an authenticated identity.
	AuthenticateSession(ctx context.Context, credential string) (Identity, error)
}
```

SessionAuthenticator bridges a host application's existing login session
into the embedded OAuth consent flow.

**Métodos da interface:**

- `AuthenticateSession` (`func(ctx context.Context, credential string) (Identity, error)`): AuthenticateSession resolves an existing application session credential

#### `type Store` (interface)

```go
type Store interface {
	// GetUser loads a local user by normalized username.
	GetUser(ctx context.Context, username string) (UserRecord, error)
	// SaveUser persists a new local user, returning ErrConflict if username exists.
	SaveUser(ctx context.Context, user UserRecord) error
	// UpdateUserPassword replaces the Argon2id password hash of username.
	UpdateUserPassword(ctx context.Context, username, passwordHash string) error
	// SetUserDisabled enables or disables login for username.
	SetUserDisabled(ctx context.Context, username string, disabled bool) error
	// CountUsers returns the number of registered local users.
	CountUsers(ctx context.Context) (int, error)

	// SaveSession persists a browser login session.
	SaveSession(ctx context.Context, session BrowserSessionRecord) error
	// GetSessionByHash loads a browser login session by its SHA-256 token hash.
	GetSessionByHash(ctx context.Context, tokenHash string) (BrowserSessionRecord, error)
	// DeleteSession removes a browser login session by its SHA-256 token hash.
	DeleteSession(ctx context.Context, tokenHash string) error
	// RevokeUserSessions removes all browser login sessions belonging to subject.
	RevokeUserSessions(ctx context.Context, subject string) error

	// GetClient loads a registered OAuth client by its client ID.
	GetClient(ctx context.Context, clientID string) (ClientRecord, error)
	// SaveClient persists a new or updated OAuth client registration.
	SaveClient(ctx context.Context, client ClientRecord) error
	// TouchClientLastUsed updates LastUsedAt for clientID.
	TouchClientLastUsed(ctx context.Context, clientID string, usedAt time.Time) error
	// CountDynamicClients returns the number of active dynamically registered clients.
	CountDynamicClients(ctx context.Context) (int, error)
	// PruneUnusedDynamicClients deletes dynamically registered clients never used
	// whose CreatedAt is before cutoff.
	PruneUnusedDynamicClients(ctx context.Context, cutoff time.Time) error

	// SaveAuthCode persists a single-use authorization code.
	SaveAuthCode(ctx context.Context, code CodeRecord) error
	// ConsumeAuthCode atomically validates, marks used, and returns an authorization code.
	// If the code was already used, it revokes all grants derived from codeHash and returns ErrUnauthorized.
	ConsumeAuthCode(ctx context.Context, codeHash string, now time.Time) (CodeRecord, error)

	// GetGrantByAccessHash looks up a grant by the SHA-256 hash of its active access token.
	GetGrantByAccessHash(ctx context.Context, tokenHash string) (GrantRecord, error)
	// GetGrantByRefreshHash looks up a grant by the SHA-256 hash of its active refresh token.
	GetGrantByRefreshHash(ctx context.Context, tokenHash string) (GrantRecord, error)
	// SaveGrant persists a new authorization grant.
	SaveGrant(ctx context.Context, grant GrantRecord) error
	// RotateGrant atomically validates client, resource, scope narrowing, and max lifetime,
	// then rotates the refresh token inside one transaction. If OldRefreshHash was previously
	// rotated, it revokes the entire grant and returns reused=true with ErrUnauthorized.
	RotateGrant(ctx context.Context, params RotateParams) (grant GrantRecord, reused bool, err error)
	// RevokeGrant marks an authorization grant as revoked immediately.
	RevokeGrant(ctx context.Context, grantID string, revokedAt time.Time) error
	// RevokeUserGrants revokes all authorization grants belonging to subject.
	RevokeUserGrants(ctx context.Context, subject string, revokedAt time.Time) error

	// SaveAPIKey persists a new header-based API key record.
	SaveAPIKey(ctx context.Context, key APIKeyRecord) error
	// GetAPIKeyByHash looks up a header-based API key by its SHA-256 hash.
	GetAPIKeyByHash(ctx context.Context, keyHash string) (APIKeyRecord, error)
	// TouchAPIKeyLastUsed updates the LastUsedAt timestamp of an API key.
	TouchAPIKeyLastUsed(ctx context.Context, keyID string, usedAt time.Time) error
	// RevokeAPIKey marks a header-based API key as revoked immediately.
	RevokeAPIKey(ctx context.Context, keyID string, revokedAt time.Time) error
	// ListAPIKeys returns all API key records owned by subject.
	ListAPIKeys(ctx context.Context, subject string) ([]APIKeyRecord, error)

	// SaveAccount persists an encrypted external account record.
	SaveAccount(ctx context.Context, account AccountRecord) error
	// ListAccounts returns the account aliases owned by subject for module.
	ListAccounts(ctx context.Context, subject, module string) ([]string, error)
}
```

Store defines the persistence contract required by HTTP OAuth 2.1, API keys,
embedded login sessions, and multi-account isolation.

**Métodos da interface:**

- `GetUser` (`func(ctx context.Context, username string) (UserRecord, error)`): GetUser loads a local user by normalized username.
- `SaveUser` (`func(ctx context.Context, user UserRecord) error`): SaveUser persists a new local user, returning ErrConflict if username exists.
- `UpdateUserPassword` (`func(ctx context.Context, username, passwordHash string) error`): UpdateUserPassword replaces the Argon2id password hash of username.
- `SetUserDisabled` (`func(ctx context.Context, username string, disabled bool) error`): SetUserDisabled enables or disables login for username.
- `CountUsers` (`func(ctx context.Context) (int, error)`): CountUsers returns the number of registered local users.
- `SaveSession` (`func(ctx context.Context, session BrowserSessionRecord) error`): SaveSession persists a browser login session.
- `GetSessionByHash` (`func(ctx context.Context, tokenHash string) (BrowserSessionRecord, error)`): GetSessionByHash loads a browser login session by its SHA-256 token hash.
- `DeleteSession` (`func(ctx context.Context, tokenHash string) error`): DeleteSession removes a browser login session by its SHA-256 token hash.
- `RevokeUserSessions` (`func(ctx context.Context, subject string) error`): RevokeUserSessions removes all browser login sessions belonging to subject.
- `GetClient` (`func(ctx context.Context, clientID string) (ClientRecord, error)`): GetClient loads a registered OAuth client by its client ID.
- `SaveClient` (`func(ctx context.Context, client ClientRecord) error`): SaveClient persists a new or updated OAuth client registration.
- `TouchClientLastUsed` (`func(ctx context.Context, clientID string, usedAt time.Time) error`): TouchClientLastUsed updates LastUsedAt for clientID.
- `CountDynamicClients` (`func(ctx context.Context) (int, error)`): CountDynamicClients returns the number of active dynamically registered clients.
- `PruneUnusedDynamicClients` (`func(ctx context.Context, cutoff time.Time) error`): PruneUnusedDynamicClients deletes dynamically registered clients never used
- `SaveAuthCode` (`func(ctx context.Context, code CodeRecord) error`): SaveAuthCode persists a single-use authorization code.
- `ConsumeAuthCode` (`func(ctx context.Context, codeHash string, now time.Time) (CodeRecord, error)`): ConsumeAuthCode atomically validates, marks used, and returns an authorization code.
- `GetGrantByAccessHash` (`func(ctx context.Context, tokenHash string) (GrantRecord, error)`): GetGrantByAccessHash looks up a grant by the SHA-256 hash of its active access token.
- `GetGrantByRefreshHash` (`func(ctx context.Context, tokenHash string) (GrantRecord, error)`): GetGrantByRefreshHash looks up a grant by the SHA-256 hash of its active refresh token.
- `SaveGrant` (`func(ctx context.Context, grant GrantRecord) error`): SaveGrant persists a new authorization grant.
- `RotateGrant` (`func(ctx context.Context, params RotateParams) (grant GrantRecord, reused bool, err error)`): RotateGrant atomically validates client, resource, scope narrowing, and max lifetime,
- `RevokeGrant` (`func(ctx context.Context, grantID string, revokedAt time.Time) error`): RevokeGrant marks an authorization grant as revoked immediately.
- `RevokeUserGrants` (`func(ctx context.Context, subject string, revokedAt time.Time) error`): RevokeUserGrants revokes all authorization grants belonging to subject.
- `SaveAPIKey` (`func(ctx context.Context, key APIKeyRecord) error`): SaveAPIKey persists a new header-based API key record.
- `GetAPIKeyByHash` (`func(ctx context.Context, keyHash string) (APIKeyRecord, error)`): GetAPIKeyByHash looks up a header-based API key by its SHA-256 hash.
- `TouchAPIKeyLastUsed` (`func(ctx context.Context, keyID string, usedAt time.Time) error`): TouchAPIKeyLastUsed updates the LastUsedAt timestamp of an API key.
- `RevokeAPIKey` (`func(ctx context.Context, keyID string, revokedAt time.Time) error`): RevokeAPIKey marks a header-based API key as revoked immediately.
- `ListAPIKeys` (`func(ctx context.Context, subject string) ([]APIKeyRecord, error)`): ListAPIKeys returns all API key records owned by subject.
- `SaveAccount` (`func(ctx context.Context, account AccountRecord) error`): SaveAccount persists an encrypted external account record.
- `ListAccounts` (`func(ctx context.Context, subject, module string) ([]string, error)`): ListAccounts returns the account aliases owned by subject for module.

#### `type TokenVerifier` (interface)

```go
type TokenVerifier interface {
	// VerifyToken validates token for the current request context.
	VerifyToken(ctx context.Context, token string) (Identity, error)
}
```

TokenVerifier validates an OAuth 2.1 Bearer access token and returns the
corresponding authenticated identity.

**Métodos da interface:**

- `VerifyToken` (`func(ctx context.Context, token string) (Identity, error)`): VerifyToken validates token for the current request context.

#### `type UserRecord` (struct)

```go
type UserRecord struct {
	// Subject is the opaque user identifier bound to issued grants.
	Subject string
	// Username is the login identifier (case-insensitive normalized).
	Username string
	// PasswordHash is the Argon2id password hash; never plaintext.
	PasswordHash string
	// Disabled prevents login and marks the account inactive.
	Disabled bool
	// CreatedAt records when the user was created.
	CreatedAt time.Time
}
```

UserRecord stores a local user account for the embedded OAuth login screen.

**Campos:**

- `Subject` (`string`): Subject is the opaque user identifier bound to issued grants.
- `Username` (`string`): Username is the login identifier (case-insensitive normalized).
- `PasswordHash` (`string`): PasswordHash is the Argon2id password hash; never plaintext.
- `Disabled` (`bool`): Disabled prevents login and marks the account inactive.
- `CreatedAt` (`time.Time`): CreatedAt records when the user was created.

## Pacote `oauth`

```go
import "github.com/promovaweb/go-sdk/runtime/mcp/auth/oauth"
```

Package oauth implements OAuth 2.1 authorization, protected resource
metadata (RFC 9728), authorization server metadata (RFC 8414), dynamic
client registration (RFC 7591), client ID metadata documents (CIMD),
token revocation (RFC 7009), embedded HTML login and consent screens,
host-application Authenticator integration, and external OIDC/OAuth JWT
verification for go-sdk-mcp.

### Constantes

- `CIMDJWKSMaxBytes` = `64 * 1024`: CIMDJWKSMaxBytes is the maximum accepted size of a client JWKS document (64 KiB).
- `CIMDMaxBytes` = `5 * 1024`: CIMDMaxBytes is the maximum accepted size of a client metadata document (5 KiB).
- `CIMDTimeout` = `5 * time.Second`: CIMDTimeout is the maximum time allowed to fetch a client metadata document.

### Funções

```go
func BootstrapUserFromEnv(ctx context.Context, store auth.Store, userEnv, passEnv string) (bool, error)
```

- **Parâmetros:** `ctx context.Context`, `store auth.Store`, `userEnv string`, `passEnv string`
- **Retornos:** `bool`, `error`

BootstrapUserFromEnv creates the initial local user from userEnv and passEnv
when store has no users yet. If users already exist, it does nothing.

```go
func ChangePassword(ctx context.Context, store auth.Store, username, newPassword string, now time.Time) error
```

- **Parâmetros:** `ctx context.Context`, `store auth.Store`, `username string`, `newPassword string`, `now time.Time`
- **Retornos:** `error`

ChangePassword replaces username's password hash and immediately revokes all
browser sessions and active OAuth grants belonging to that user.

```go
func CreateUser(ctx context.Context, store auth.Store, username, password string) (auth.UserRecord, error)
```

- **Parâmetros:** `ctx context.Context`, `store auth.Store`, `username string`, `password string`
- **Retornos:** `auth.UserRecord`, `error`

CreateUser creates a new local user with an Argon2id password hash in store.
It never accepts an empty or default password.

```go
func DisableUser(ctx context.Context, store auth.Store, username string, now time.Time) error
```

- **Parâmetros:** `ctx context.Context`, `store auth.Store`, `username string`, `now time.Time`
- **Retornos:** `error`

DisableUser disables login for username and immediately revokes all browser
sessions, active OAuth grants, and active API keys belonging to that user.

```go
func EnsureUser(ctx context.Context, store auth.Store, username, password string) (auth.UserRecord, bool, error)
```

- **Parâmetros:** `ctx context.Context`, `store auth.Store`, `username string`, `password string`
- **Retornos:** `auth.UserRecord`, `bool`, `error`

EnsureUser returns the existing local user record for username or creates it
with password when it does not exist yet. The boolean reports whether a new
user was created.

```go
func HashPassword(password string) (string, error)
```

- **Parâmetros:** `password string`
- **Retornos:** `string`, `error`

HashPassword hashes password with Argon2id and a fresh 16-byte random salt.

```go
func IsCIMDClientID(value string) bool
```

- **Parâmetros:** `value string`
- **Retornos:** `bool`

IsCIMDClientID reports whether value is a canonical HTTPS URL with a non-root
path suitable as a Client ID Metadata Document identifier.

```go
func IsInternalHost(hostname string) bool
```

- **Parâmetros:** `hostname string`
- **Retornos:** `bool`

IsInternalHost reports whether hostname or IP literal points inside the local
or private network, including IPv6, IPv4-mapped IPv6, and non-canonical IPv4 forms.

```go
func MatchRedirectURI(registered []string, presented string) bool
```

- **Parâmetros:** `registered []string`, `presented string`
- **Retornos:** `bool`

MatchRedirectURI matches presented against registered redirect URIs.

Exact string comparison is used for all URIs except HTTP loopback URIs,
where RFC 8252 section 7.3 allows any ephemeral port while requiring exact
scheme, host, path, and query match.

```go
func NewJWKSKeyFunc(cfg JWKSConfig) (jwt.Keyfunc, error)
```

- **Parâmetros:** `cfg JWKSConfig`
- **Retornos:** `jwt.Keyfunc`, `error`

NewJWKSKeyFunc builds a ready-to-use jwt.Keyfunc backed by a remote JWKS
endpoint with HTTPS enforcement, size/timeout limits, caching, and automatic
key rotation refresh when an unknown kid is seen.

```go
func ValidRedirectURI(raw string) bool
```

- **Parâmetros:** `raw string`
- **Retornos:** `bool`

ValidRedirectURI reports whether raw is an acceptable OAuth 2.1 redirect URI.

Accepted: HTTPS URLs without credentials or fragments, HTTP loopback URLs
(localhost, 127.0.0.1, [::1]), or private app schemes. Never accepts
javascript:, data:, file:, vbscript:, blob:, or URIs with fragments.

```go
func ValidatePublicURL(raw string) (string, *url.URL, error)
```

- **Parâmetros:** `raw string`
- **Retornos:** `string`, `*url.URL`, `error`

ValidatePublicURL verifies that raw is a valid HTTPS URL (or HTTP on loopback
only), with no credentials, query, or fragment, and returns it normalized.

```go
func VerifyPassword(password, encodedHash string) bool
```

- **Parâmetros:** `password string`, `encodedHash string`
- **Retornos:** `bool`

VerifyPassword compares password against an encoded Argon2id hash in constant time.

### Tipos

#### `type Authenticator` (interface)

```go
type Authenticator interface {
	// Authenticate resolves the logged-in user from the incoming HTTP request.
	Authenticate(r *http.Request) (subject, username string, ok bool, loginRedirectURL string)
}
```

Authenticator integrates an existing host application's user login session
into the OAuth 2.1 authorization flow (Mode 2).

When Authenticate returns ok=true, the user proceeds directly to consent.
When ok=false, the server redirects to loginRedirectURL (if non-empty) or
returns 401 Unauthorized without falling back to the embedded password screen.

**Métodos da interface:**

- `Authenticate` (`func(r *http.Request) (subject, username string, ok bool, loginRedirectURL string)`): Authenticate resolves the logged-in user from the incoming HTTP request.

**Construtores:**

```go
func ActorAuthenticator(loginRedirectURL string) Authenticator
```

- **Parâmetros:** `loginRedirectURL string`
- **Retornos:** `Authenticator`

ActorAuthenticator returns an Authenticator that bridges an authenticated
go-sdk identity.Actor already attached to r.Context() (for example by a host
application's session middleware in Termfy or Laravel Go) into OAuth Mode 2.
When no authenticated actor is present, it redirects to loginRedirectURL (or
returns 401 when loginRedirectURL is empty).

#### `type AuthenticatorFunc` (named)

```go
type AuthenticatorFunc func(r *http.Request) (subject, username string, ok bool, loginRedirectURL string)
```

AuthenticatorFunc adapts a function into an Authenticator.

**Métodos:**

```go
func (f AuthenticatorFunc) Authenticate(r *http.Request) (string, string, bool, string)
```

- **Parâmetros:** `r *http.Request`
- **Retornos:** `string`, `string`, `bool`, `string`

Authenticate calls f(r).

#### `type CIMDClient` (struct)

```go
type CIMDClient struct {
	// ClientID is the canonical HTTPS URL of the metadata document.
	ClientID string
	// Name is the display label formatted as "Client Name (host)".
	Name string
	// RedirectURIs lists the validated redirect URIs declared by the document.
	RedirectURIs []string
	// TokenEndpointAuthMethod records the declared authentication method ("none" or "private_key_jwt").
	TokenEndpointAuthMethod string
	// JWKSURI is the optional HTTPS JWKS URL declared for private_key_jwt authentication.
	JWKSURI string
	// JWKS is the optional inline JWK Set JSON declared for private_key_jwt authentication.
	JWKS []byte
}
```

CIMDClient represents an OAuth client resolved from a Client ID Metadata Document.

**Campos:**

- `ClientID` (`string`): ClientID is the canonical HTTPS URL of the metadata document.
- `Name` (`string`): Name is the display label formatted as "Client Name (host)".
- `RedirectURIs` (`[]string`): RedirectURIs lists the validated redirect URIs declared by the document.
- `TokenEndpointAuthMethod` (`string`): TokenEndpointAuthMethod records the declared authentication method ("none" or "private_key_jwt").
- `JWKSURI` (`string`): JWKSURI is the optional HTTPS JWKS URL declared for private_key_jwt authentication.
- `JWKS` (`[]byte`): JWKS is the optional inline JWK Set JSON declared for private_key_jwt authentication.

**Construtores:**

```go
func ParseCIMDDocument(rawURL string, value any) (CIMDClient, error)
```

- **Parâmetros:** `rawURL string`, `value any`
- **Retornos:** `CIMDClient`, `error`

ParseCIMDDocument validates a decoded JSON metadata document against rawURL.

#### `type CIMDError` (struct)

```go
type CIMDError struct {
	// Message is safe to return to the caller.
	Message string
}
```

CIMDError describes why a metadata document was refused with a safe public message.

**Campos:**

- `Message` (`string`): Message is safe to return to the caller.

**Métodos:**

```go
func (e *CIMDError) Error() string
```

- **Retornos:** `string`

Error implements the error interface.

#### `type CIMDFetch` (named)

```go
type CIMDFetch func(ctx context.Context, rawURL string) (CIMDResponse, error)
```

CIMDFetch fetches a client metadata document from rawURL; overridable in tests.

#### `type CIMDLookup` (named)

```go
type CIMDLookup func(ctx context.Context, hostname string) ([]string, error)
```

CIMDLookup resolves hostname to IP addresses; overridable in tests.

#### `type CIMDResolver` (struct)

```go
type CIMDResolver struct {
	// Fetch retrieves the metadata or JWKS document; defaults to an SSRF-hardened HTTP client.
	Fetch CIMDFetch
	// Lookup resolves hostnames before dialing; defaults to net.DefaultResolver.LookupHost.
	Lookup CIMDLookup
	// AllowInternal disables internal-network blocking (only for local httptest simulations).
	AllowInternal bool
	// FetchLimiter caps total outbound CIMD/JWKS fetches per minute (default 60/min).
	FetchLimiter *auth.RateLimiter
	// Now returns the current UTC time; overridable in tests.
	Now func() time.Time
	// fetchSem bounds concurrent outbound fetches.
	fetchSem chan struct{}
	// mu guards cache, order, and jwksCache.
	mu sync.Mutex
	// cache maps client ID URLs to cached results.
	cache map[string]cimdCacheEntry
	// order tracks insertion order for bounded eviction.
	order []string
	// jwksCache maps jwks_uri URLs to cached JWKS bytes.
	jwksCache map[string]cimdJWKSEntry
}
```

CIMDResolver fetches, validates, and caches Client ID Metadata Documents and
client JWKS documents with multi-layer anti-SSRF protection (hostname, DNS
lookup, and connection dial) plus concurrency and per-minute fetch limits.

**Campos:**

- `Fetch` (`CIMDFetch`): Fetch retrieves the metadata or JWKS document; defaults to an SSRF-hardened HTTP client.
- `Lookup` (`CIMDLookup`): Lookup resolves hostnames before dialing; defaults to net.DefaultResolver.LookupHost.
- `AllowInternal` (`bool`): AllowInternal disables internal-network blocking (only for local httptest simulations).
- `FetchLimiter` (`*auth.RateLimiter`): FetchLimiter caps total outbound CIMD/JWKS fetches per minute (default 60/min).
- `Now` (`func() time.Time`): Now returns the current UTC time; overridable in tests.

**Construtores:**

```go
func NewCIMDResolver() *CIMDResolver
```

- **Retornos:** `*CIMDResolver`

NewCIMDResolver creates a CIMDResolver with SSRF-hardened defaults, bounded
concurrency, and per-minute fetch rate limiting.

**Métodos:**

```go
func (r *CIMDResolver) FetchJWKS(ctx context.Context, jwksURI string) ([]byte, error)
```

- **Parâmetros:** `ctx context.Context`, `jwksURI string`
- **Retornos:** `[]byte`, `error`

FetchJWKS retrieves and caches a client's jwks_uri document using the same
3-layer anti-SSRF protection, concurrency cap, and per-minute fetch budget.

```go
func (r *CIMDResolver) Resolve(ctx context.Context, clientID string) (CIMDClient, error)
```

- **Parâmetros:** `ctx context.Context`, `clientID string`
- **Retornos:** `CIMDClient`, `error`

Resolve validates, fetches, parses, and caches the CIMD document at clientID.

#### `type CIMDResponse` (struct)

```go
type CIMDResponse struct {
	// Status is the HTTP status code returned by the remote server.
	Status int
	// Header holds the HTTP response headers (used for Cache-Control).
	Header http.Header
	// Body holds the raw response body bytes (at most CIMDMaxBytes).
	Body []byte
}
```

CIMDResponse holds the HTTP response of one metadata document fetch.

**Campos:**

- `Status` (`int`): Status is the HTTP status code returned by the remote server.
- `Header` (`http.Header`): Header holds the HTTP response headers (used for Cache-Control).
- `Body` (`[]byte`): Body holds the raw response body bytes (at most CIMDMaxBytes).

#### `type Config` (struct)

```go
type Config struct {
	// PublicURL is the fixed public base URL of this server (HTTPS required except loopback).
	PublicURL string
	// MCPPath is the protected MCP endpoint path (default "/mcp").
	MCPPath string
	// Store persists users, browser sessions, clients, authorization codes, and grants.
	Store auth.Store
	// ServerPermissions optionally restricts advertised and grantable scopes to
	// only the capabilities enabled on the MCP server.
	ServerPermissions *sdkmcp.Permissions
	// Branding customizes the embedded HTML login and consent screens.
	Branding sdkmcp.Branding
	// Texts customizes the UI labels (defaults to Portuguese).
	Texts Texts
	// Authenticator optionally bridges the host application's login session (Mode 2).
	Authenticator Authenticator
	// SessionHooks optionally observes OAuth grant issuance and revocation events.
	SessionHooks *SessionHooks
	// CIMD optionally overrides the Client ID Metadata Document resolver.
	CIMD *CIMDResolver
	// TrustedProxies lists proxy CIDR prefixes allowed to supply X-Forwarded-For for rate limiting.
	TrustedProxies []netip.Prefix
	// AccessTokenTTL overrides the default 1-hour access token lifetime.
	AccessTokenTTL time.Duration
	// RefreshTokenTTL overrides the default 30-day refresh token lifetime.
	RefreshTokenTTL time.Duration
	// MaxGrantLifetime overrides the default 90-day absolute grant lifetime across refreshes.
	MaxGrantLifetime time.Duration
	// AuthCodeTTL overrides the default 60-second authorization code lifetime.
	AuthCodeTTL time.Duration
	// MaxPendingRequests overrides the maximum simultaneous pending authorize requests (default 1000).
	MaxPendingRequests int
	// MaxRegisteredClients overrides the maximum dynamically registered clients (default 500).
	MaxRegisteredClients int
	// UnusedClientTTL overrides how long an unused dynamic client is kept (default 24 hours).
	UnusedClientTTL time.Duration
	// AuthorizeLimiter overrides the per-IP /oauth/authorize rate limiter (default 30/minute).
	AuthorizeLimiter *auth.RateLimiter
	// LoginLimiter overrides the short per-IP and per-(user, IP) login rate limiter (default 10/15m).
	LoginLimiter *auth.RateLimiter
	// UserLoginLimiter overrides the higher global per-username login rate limiter (default 50/15m).
	UserLoginLimiter *auth.RateLimiter
	// RegisterLimiter overrides the per-IP DCR rate limiter (default 20/hour).
	RegisterLimiter *auth.RateLimiter
	// TokenLimiter overrides the per-IP /oauth/token rate limiter (default 60/minute).
	TokenLimiter *auth.RateLimiter
	// RevokeLimiter overrides the per-IP /oauth/revoke rate limiter (default 60/minute).
	RevokeLimiter *auth.RateLimiter
	// MaxConcurrentLogins caps simultaneous Argon2id password verifications (default 4).
	MaxConcurrentLogins int
	// LoginConcurrencyWait sets how long /oauth/login waits for a verification slot before 503 (default 500ms).
	LoginConcurrencyWait time.Duration
	// Now overrides the UTC clock for deterministic tests.
	Now func() time.Time
}
```

Config configures the embedded OAuth 2.1 Authorization Server.

**Campos:**

- `PublicURL` (`string`): PublicURL is the fixed public base URL of this server (HTTPS required except loopback).
- `MCPPath` (`string`): MCPPath is the protected MCP endpoint path (default "/mcp").
- `Store` (`auth.Store`): Store persists users, browser sessions, clients, authorization codes, and grants.
- `ServerPermissions` (`*sdkmcp.Permissions`): ServerPermissions optionally restricts advertised and grantable scopes to
- `Branding` (`sdkmcp.Branding`): Branding customizes the embedded HTML login and consent screens.
- `Texts` (`Texts`): Texts customizes the UI labels (defaults to Portuguese).
- `Authenticator` (`Authenticator`): Authenticator optionally bridges the host application's login session (Mode 2).
- `SessionHooks` (`*SessionHooks`): SessionHooks optionally observes OAuth grant issuance and revocation events.
- `CIMD` (`*CIMDResolver`): CIMD optionally overrides the Client ID Metadata Document resolver.
- `TrustedProxies` (`[]netip.Prefix`): TrustedProxies lists proxy CIDR prefixes allowed to supply X-Forwarded-For for rate limiting.
- `AccessTokenTTL` (`time.Duration`): AccessTokenTTL overrides the default 1-hour access token lifetime.
- `RefreshTokenTTL` (`time.Duration`): RefreshTokenTTL overrides the default 30-day refresh token lifetime.
- `MaxGrantLifetime` (`time.Duration`): MaxGrantLifetime overrides the default 90-day absolute grant lifetime across refreshes.
- `AuthCodeTTL` (`time.Duration`): AuthCodeTTL overrides the default 60-second authorization code lifetime.
- `MaxPendingRequests` (`int`): MaxPendingRequests overrides the maximum simultaneous pending authorize requests (default 1000).
- `MaxRegisteredClients` (`int`): MaxRegisteredClients overrides the maximum dynamically registered clients (default 500).
- `UnusedClientTTL` (`time.Duration`): UnusedClientTTL overrides how long an unused dynamic client is kept (default 24 hours).
- `AuthorizeLimiter` (`*auth.RateLimiter`): AuthorizeLimiter overrides the per-IP /oauth/authorize rate limiter (default 30/minute).
- `LoginLimiter` (`*auth.RateLimiter`): LoginLimiter overrides the short per-IP and per-(user, IP) login rate limiter (default 10/15m).
- `UserLoginLimiter` (`*auth.RateLimiter`): UserLoginLimiter overrides the higher global per-username login rate limiter (default 50/15m).
- `RegisterLimiter` (`*auth.RateLimiter`): RegisterLimiter overrides the per-IP DCR rate limiter (default 20/hour).
- `TokenLimiter` (`*auth.RateLimiter`): TokenLimiter overrides the per-IP /oauth/token rate limiter (default 60/minute).
- `RevokeLimiter` (`*auth.RateLimiter`): RevokeLimiter overrides the per-IP /oauth/revoke rate limiter (default 60/minute).
- `MaxConcurrentLogins` (`int`): MaxConcurrentLogins caps simultaneous Argon2id password verifications (default 4).
- `LoginConcurrencyWait` (`time.Duration`): LoginConcurrencyWait sets how long /oauth/login waits for a verification slot before 503 (default 500ms).
- `Now` (`func() time.Time`): Now overrides the UTC clock for deterministic tests.

#### `type ExternalConfig` (struct)

```go
type ExternalConfig struct {
	// Issuer is the expected exact "iss" claim of the external identity provider.
	Issuer string
	// Audience is the expected "aud" claim (typically the MCP resource URL).
	Audience string
	// AllowedAlgs restricts accepted JWT signing algorithms; "none" is always refused.
	AllowedAlgs []string
	// KeyFunc returns the verification key for a parsed JWT header (see NewJWKSKeyFunc).
	KeyFunc jwt.Keyfunc
	// ScopeMapper maps external provider scopes to go-sdk-mcp scopes.
	// When nil, authenticated callers receive read-only scope ("read") by default.
	ScopeMapper ScopeMapper
	// Now returns the current UTC time; overridable in tests.
	Now func() time.Time
}
```

ExternalConfig configures Mode 3 (external OAuth 2.1 / OIDC identity provider)
where go-sdk-mcp acts strictly as a protected resource server.

**Campos:**

- `Issuer` (`string`): Issuer is the expected exact "iss" claim of the external identity provider.
- `Audience` (`string`): Audience is the expected "aud" claim (typically the MCP resource URL).
- `AllowedAlgs` (`[]string`): AllowedAlgs restricts accepted JWT signing algorithms; "none" is always refused.
- `KeyFunc` (`jwt.Keyfunc`): KeyFunc returns the verification key for a parsed JWT header (see NewJWKSKeyFunc).
- `ScopeMapper` (`ScopeMapper`): ScopeMapper maps external provider scopes to go-sdk-mcp scopes.
- `Now` (`func() time.Time`): Now returns the current UTC time; overridable in tests.

#### `type ExternalVerifier` (struct)

```go
type ExternalVerifier struct {
	// issuer is the expected JWT issuer.
	issuer string
	// audience is the expected JWT audience.
	audience string
	// allowedAlgs is the validated non-empty allowlist of JWT algorithms.
	allowedAlgs []string
	// keyFunc supplies the cryptographic verification key.
	keyFunc jwt.Keyfunc
	// scopeMapper translates external scopes into go-sdk-mcp scopes.
	scopeMapper ScopeMapper
	// now returns the current UTC time.
	now func() time.Time
}
```

ExternalVerifier validates JWT Bearer access tokens issued by an external
OAuth/OIDC provider (Auth0, Keycloak, Cognito, Laravel Passport, etc.).

**Construtores:**

```go
func NewExternalVerifier(cfg ExternalConfig) (*ExternalVerifier, error)
```

- **Parâmetros:** `cfg ExternalConfig`
- **Retornos:** `*ExternalVerifier`, `error`

NewExternalVerifier validates cfg and constructs an ExternalVerifier.
It rejects missing issuer, audience, or keyFunc, and always refuses "none".

**Métodos:**

```go
func (v *ExternalVerifier) VerifyToken(_ context.Context, tokenStr string) (auth.Identity, error)
```

- **Parâmetros:** `_ context.Context`, `tokenStr string`
- **Retornos:** `auth.Identity`, `error`

VerifyToken validates token's algorithm, signature, issuer, audience, expiration,
and not-before claims, returning the authenticated auth.Identity.

#### `type JWKSConfig` (struct)

```go
type JWKSConfig struct {
	// URL is the HTTPS JWKS endpoint URL (HTTP is allowed only on loopback for tests).
	URL string
	// CacheTTL sets how long cached keys stay fresh (default 1 hour).
	CacheTTL time.Duration
	// MinRefreshInterval bounds refresh frequency on key rotation (default 10 seconds).
	MinRefreshInterval time.Duration
	// Timeout sets the HTTP request timeout (default 5 seconds).
	Timeout time.Duration
	// MaxBytes caps the JWKS response size in bytes (default 64 KiB).
	MaxBytes int64
	// HTTPClient optionally overrides the HTTP client (redirects are still refused).
	HTTPClient *http.Client
	// Now overrides the UTC clock for deterministic tests.
	Now func() time.Time
}
```

JWKSConfig configures NewJWKSKeyFunc for external OAuth/OIDC JWT verification.

**Campos:**

- `URL` (`string`): URL is the HTTPS JWKS endpoint URL (HTTP is allowed only on loopback for tests).
- `CacheTTL` (`time.Duration`): CacheTTL sets how long cached keys stay fresh (default 1 hour).
- `MinRefreshInterval` (`time.Duration`): MinRefreshInterval bounds refresh frequency on key rotation (default 10 seconds).
- `Timeout` (`time.Duration`): Timeout sets the HTTP request timeout (default 5 seconds).
- `MaxBytes` (`int64`): MaxBytes caps the JWKS response size in bytes (default 64 KiB).
- `HTTPClient` (`*http.Client`): HTTPClient optionally overrides the HTTP client (redirects are still refused).
- `Now` (`func() time.Time`): Now overrides the UTC clock for deterministic tests.

#### `type ScopeMapper` (named)

```go
type ScopeMapper func(rawScopes []string) []string
```

ScopeMapper translates scopes from an external identity provider into
go-sdk-mcp permission scopes ("read", "write", "delete", "bulk_delete").

#### `type Server` (struct)

```go
type Server struct {
	// publicURL is the normalized fixed base URL without trailing slash.
	publicURL string
	// publicOrigin is scheme://host of publicURL.
	publicOrigin string
	// isHTTPS reports whether publicURL uses https.
	isHTTPS bool
	// mcpPath is the normalized MCP endpoint path starting with "/".
	mcpPath string
	// resourceURL is publicURL + mcpPath.
	resourceURL string
	// store persists OAuth state.
	store auth.Store
	// supportedScopes lists the scopes this server may advertise and grant.
	supportedScopes []string
	// branding holds visual customization for HTML screens.
	branding sdkmcp.Branding
	// texts holds UI copy for HTML screens.
	texts Texts
	// authenticator optionally bridges an external application session.
	authenticator Authenticator
	// sessionHooks optionally observes OAuth grant issuance and revocation.
	sessionHooks *SessionHooks
	// cimd resolves Client ID Metadata Documents.
	cimd *CIMDResolver
	// trustedProxies lists CIDR ranges trusted for X-Forwarded-For.
	trustedProxies []netip.Prefix
	// accessTTL is the lifetime of issued access tokens.
	accessTTL time.Duration
	// refreshTTL is the lifetime of issued refresh tokens.
	refreshTTL time.Duration
	// maxGrantLifetime is the absolute lifetime ceiling of a grant across refreshes.
	maxGrantLifetime time.Duration
	// codeTTL is the lifetime of authorization codes.
	codeTTL time.Duration
	// maxPending caps concurrent pending authorize requests.
	maxPending int
	// maxRegisteredClients caps active dynamically registered clients.
	maxRegisteredClients int
	// unusedClientTTL expires unused dynamically registered clients.
	unusedClientTTL time.Duration
	// authorizeLimiter rate-limits /oauth/authorize per IP.
	authorizeLimiter *auth.RateLimiter
	// loginLimiter rate-limits login attempts per IP and per (username, IP).
	loginLimiter *auth.RateLimiter
	// userLoginLimiter applies a higher global per-username rate limit across IPs.
	userLoginLimiter *auth.RateLimiter
	// registerLimiter rate-limits dynamic client registrations.
	registerLimiter *auth.RateLimiter
	// tokenLimiter rate-limits /oauth/token per IP.
	tokenLimiter *auth.RateLimiter
	// revokeLimiter rate-limits /oauth/revoke per IP.
	revokeLimiter *auth.RateLimiter
	// loginSem bounds simultaneous Argon2id password verifications.
	loginSem chan struct{}
	// loginConcurrencyWait is the max wait for an Argon2id slot before 503.
	loginConcurrencyWait time.Duration
	// jtiCache prevents replay of private_key_jwt client assertions.
	jtiCache *jtiReplayCache
	// now returns the current UTC time.
	now func() time.Time
	// pendingMu guards pending requests.
	pendingMu sync.Mutex
	// pending maps request IDs to in-flight authorization requests.
	pending map[string]*pendingAuthRequest
}
```

Server implements an OAuth 2.1 Authorization Server and Protected Resource
metadata provider for go-sdk-mcp.

**Construtores:**

```go
func NewServer(cfg Config) (*Server, error)
```

- **Parâmetros:** `cfg Config`
- **Retornos:** `*Server`, `error`

NewServer validates cfg and builds an OAuth 2.1 Server.

**Métodos:**

```go
func (s *Server) Handler() http.Handler
```

- **Retornos:** `http.Handler`

Handler adapts Server into a standard net/http Handler for mounting on any
HTTP router (such as http.ServeMux, Termfy server, or Laravel Go).
Requests whose path does not match an OAuth or discovery endpoint receive 404.

```go
func (s *Server) ProtectedResourceMetadata() *oauthex.ProtectedResourceMetadata
```

- **Retornos:** `*oauthex.ProtectedResourceMetadata`

ProtectedResourceMetadata returns the RFC 9728 metadata document for the MCP resource.

```go
func (s *Server) RegisterPreregisteredClient(ctx context.Context, clientID, name, clientSecret string, redirectURIs []string, authMethod string) error
```

- **Parâmetros:** `ctx context.Context`, `clientID string`, `name string`, `clientSecret string`, `redirectURIs []string`, `authMethod string`
- **Retornos:** `error`

RegisterPreregisteredClient saves a fixed public or confidential OAuth client
(for tools such as n8n in manual mode). Client secrets are stored only as SHA-256 hashes.

```go
func (s *Server) ResourceMetadataURL() string
```

- **Retornos:** `string`

ResourceMetadataURL returns the RFC 9728 protected resource metadata URL.

```go
func (s *Server) ResourceURL() string
```

- **Retornos:** `string`

ResourceURL returns the canonical RFC 8707 protected resource URL for the MCP endpoint.

```go
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) bool
```

- **Parâmetros:** `w http.ResponseWriter`, `r *http.Request`
- **Retornos:** `bool`

ServeHTTP dispatches OAuth 2.1 discovery, registration, authorization, login,
consent, token, and revocation routes. Returns true if the request path matched.

```go
func (s *Server) VerifyToken(ctx context.Context, token string) (auth.Identity, error)
```

- **Parâmetros:** `ctx context.Context`, `token string`
- **Retornos:** `auth.Identity`, `error`

VerifyToken implements auth.TokenVerifier for OAuth 2.1 Bearer access tokens.

```go
func (s *Server) WWWAuthenticateHeader(errCode string) string
```

- **Parâmetros:** `errCode string`
- **Retornos:** `string`

WWWAuthenticateHeader builds the RFC 9728 WWW-Authenticate header value.
When errCode is empty (no credential sent), it advertises scope instead of error.

#### `type SessionHooks` (struct)

```go
type SessionHooks struct {
	// OnGrantIssued is called after a new OAuth authorization grant is persisted.
	OnGrantIssued func(ctx context.Context, grant auth.GrantRecord)
	// OnGrantRevoked is called after an OAuth grant is revoked via /oauth/revoke.
	OnGrantRevoked func(ctx context.Context, grantID string)
}
```

SessionHooks provides optional lifecycle callbacks for OAuth grants and
sessions so host applications can audit or synchronize token state.

**Campos:**

- `OnGrantIssued` (`func(ctx context.Context, grant auth.GrantRecord)`): OnGrantIssued is called after a new OAuth authorization grant is persisted.
- `OnGrantRevoked` (`func(ctx context.Context, grantID string)`): OnGrantRevoked is called after an OAuth grant is revoked via /oauth/revoke.

#### `type Texts` (struct)

```go
type Texts struct {
	// Lang is the HTML lang attribute (default "pt-BR").
	Lang string
	// LoginTitle is the heading on the login screen.
	LoginTitle string
	// LoginPrompt explains which client is requesting access.
	LoginPrompt string
	// UsernameLabel is the label of the username input.
	UsernameLabel string
	// PasswordLabel is the label of the password input.
	PasswordLabel string
	// LoginButton is the submit button text on the login screen.
	LoginButton string
	// InvalidCredentials is shown when login fails.
	InvalidCredentials string
	// RateLimited is shown when login attempts exceed the rate limit.
	RateLimited string
	// ConsentTitle is the heading on the consent screen.
	ConsentTitle string
	// ConsentPrompt explains what permissions the client is requesting.
	ConsentPrompt string
	// ConsentHint explains that only read is pre-selected and dangerous scopes start unchecked.
	ConsentHint string
	// SelfReportedNameWarning warns that the client name is self-reported and the user should verify the callback destination.
	SelfReportedNameWarning string
	// LocalCallbackNotice explains when the redirect URI points to the user's own computer (loopback).
	LocalCallbackNotice string
	// RemoteCallbackLabel labels the remote callback domain shown on the consent screen.
	RemoteCallbackLabel string
	// ApproveButton is the approve button text.
	ApproveButton string
	// DenyButton is the deny button text.
	DenyButton string
	// ScopeLabels maps scope names to plain-language descriptions.
	ScopeLabels map[string]string
}
```

Texts holds the user-facing labels rendered on the embedded HTML login and
consent screens. Defaults are in Brazilian Portuguese and can be overridden.

**Campos:**

- `Lang` (`string`): Lang is the HTML lang attribute (default "pt-BR").
- `LoginTitle` (`string`): LoginTitle is the heading on the login screen.
- `LoginPrompt` (`string`): LoginPrompt explains which client is requesting access.
- `UsernameLabel` (`string`): UsernameLabel is the label of the username input.
- `PasswordLabel` (`string`): PasswordLabel is the label of the password input.
- `LoginButton` (`string`): LoginButton is the submit button text on the login screen.
- `InvalidCredentials` (`string`): InvalidCredentials is shown when login fails.
- `RateLimited` (`string`): RateLimited is shown when login attempts exceed the rate limit.
- `ConsentTitle` (`string`): ConsentTitle is the heading on the consent screen.
- `ConsentPrompt` (`string`): ConsentPrompt explains what permissions the client is requesting.
- `ConsentHint` (`string`): ConsentHint explains that only read is pre-selected and dangerous scopes start unchecked.
- `SelfReportedNameWarning` (`string`): SelfReportedNameWarning warns that the client name is self-reported and the user should verify the callback destination.
- `LocalCallbackNotice` (`string`): LocalCallbackNotice explains when the redirect URI points to the user's own computer (loopback).
- `RemoteCallbackLabel` (`string`): RemoteCallbackLabel labels the remote callback domain shown on the consent screen.
- `ApproveButton` (`string`): ApproveButton is the approve button text.
- `DenyButton` (`string`): DenyButton is the deny button text.
- `ScopeLabels` (`map[string]string`): ScopeLabels maps scope names to plain-language descriptions.

**Construtores:**

```go
func DefaultTexts() Texts
```

- **Retornos:** `Texts`

DefaultTexts returns the default Portuguese UI texts for embedded login and consent screens.

## Pacote `httpserver`

```go
import "github.com/promovaweb/go-sdk/runtime/mcp/httpserver"
```

Package httpserver mounts a *sdkmcp.Server over MCP Streamable HTTP with
mandatory OAuth 2.1 authentication, optional header-only API keys, fixed
PublicURL Host/Origin validation, and per-subject MCP session isolation.

There is no unauthenticated HTTP mode and no option to disable authentication.

### Tipos

#### `type Config` (struct)

```go
type Config struct {
	// PublicURL is the fixed public base URL of this server (HTTPS required except loopback).
	PublicURL string
	// MCPPath is the Streamable HTTP endpoint path (default "/mcp").
	MCPPath string
	// OAuthServer optionally provides the embedded OAuth 2.1 authorization server (Modes 1 and 2).
	OAuthServer *oauth.Server
	// ExternalVerifier optionally validates Bearer tokens from an external OAuth/OIDC provider (Mode 3).
	ExternalVerifier auth.TokenVerifier
	// ExternalIssuer is the external authorization server issuer URL advertised in RFC 9728 metadata (Mode 3).
	ExternalIssuer string
	// EnableAPIKeys enables optional header-based API key authentication (disabled by default).
	EnableAPIKeys bool
	// APIKeyValidator validates header-based API keys when EnableAPIKeys is true.
	APIKeyValidator auth.APIKeyValidator
	// AllowedOrigins lists additional browser origins allowed to call the MCP endpoint.
	AllowedOrigins []string
	// SessionTimeout sets the idle expiration for MCP HTTP sessions (default 30 minutes).
	SessionTimeout time.Duration
	// MaxSessions caps tracked MCP HTTP session bindings in memory (default 4096).
	MaxSessions int
	// Stateless configures Streamable HTTP to run without server-side MCP sessions.
	Stateless bool
	// JSONResponse returns application/json instead of SSE streams when true.
	JSONResponse bool
	// TenantExtractor optionally extracts and validates a tenant ID from each MCP HTTP request.
	// If nil, any tenant already present in r.Context() (for example from tenant.Middleware) is preserved.
	TenantExtractor tenant.Extractor
	// RequireTenant rejects MCP HTTP requests that do not carry a valid tenant ID with HTTP 400.
	RequireTenant bool
	// Middleware optionally wraps the authenticated MCP handler in order (first is outermost).
	// Middleware runs after authentication, identity.Actor enrichment, and tenant validation.
	Middleware []func(http.Handler) http.Handler
	// OnSessionStart is optionally invoked when a new MCP HTTP session is bound to a caller.
	OnSessionStart func(ctx context.Context, sessionID string, id auth.Identity)
	// OnSessionEnd is optionally invoked when an MCP HTTP session is explicitly closed via DELETE.
	OnSessionEnd func(ctx context.Context, sessionID string)
	// Now overrides the UTC clock for deterministic tests.
	Now func() time.Time
}
```

Config configures the mandatory-auth Streamable HTTP MCP handler.

**Campos:**

- `PublicURL` (`string`): PublicURL is the fixed public base URL of this server (HTTPS required except loopback).
- `MCPPath` (`string`): MCPPath is the Streamable HTTP endpoint path (default "/mcp").
- `OAuthServer` (`*oauth.Server`): OAuthServer optionally provides the embedded OAuth 2.1 authorization server (Modes 1 and 2).
- `ExternalVerifier` (`auth.TokenVerifier`): ExternalVerifier optionally validates Bearer tokens from an external OAuth/OIDC provider (Mode 3).
- `ExternalIssuer` (`string`): ExternalIssuer is the external authorization server issuer URL advertised in RFC 9728 metadata (Mode 3).
- `EnableAPIKeys` (`bool`): EnableAPIKeys enables optional header-based API key authentication (disabled by default).
- `APIKeyValidator` (`auth.APIKeyValidator`): APIKeyValidator validates header-based API keys when EnableAPIKeys is true.
- `AllowedOrigins` (`[]string`): AllowedOrigins lists additional browser origins allowed to call the MCP endpoint.
- `SessionTimeout` (`time.Duration`): SessionTimeout sets the idle expiration for MCP HTTP sessions (default 30 minutes).
- `MaxSessions` (`int`): MaxSessions caps tracked MCP HTTP session bindings in memory (default 4096).
- `Stateless` (`bool`): Stateless configures Streamable HTTP to run without server-side MCP sessions.
- `JSONResponse` (`bool`): JSONResponse returns application/json instead of SSE streams when true.
- `TenantExtractor` (`tenant.Extractor`): TenantExtractor optionally extracts and validates a tenant ID from each MCP HTTP request.
- `RequireTenant` (`bool`): RequireTenant rejects MCP HTTP requests that do not carry a valid tenant ID with HTTP 400.
- `Middleware` (`[]func(http.Handler) http.Handler`): Middleware optionally wraps the authenticated MCP handler in order (first is outermost).
- `OnSessionStart` (`func(ctx context.Context, sessionID string, id auth.Identity)`): OnSessionStart is optionally invoked when a new MCP HTTP session is bound to a caller.
- `OnSessionEnd` (`func(ctx context.Context, sessionID string)`): OnSessionEnd is optionally invoked when an MCP HTTP session is explicitly closed via DELETE.
- `Now` (`func() time.Time`): Now overrides the UTC clock for deterministic tests.

#### `type Handler` (struct)

```go
type Handler struct {
	// publicURL is the normalized fixed base URL.
	publicURL string
	// expectedHost is the lowercase host:port (or host) parsed from PublicURL.
	expectedHost string
	// mcpPath is the normalized MCP endpoint path.
	mcpPath string
	// oauthServer handles embedded OAuth 2.1 endpoints when configured.
	oauthServer *oauth.Server
	// tokenVerifier validates OAuth 2.1 Bearer tokens.
	tokenVerifier auth.TokenVerifier
	// externalMetadata holds RFC 9728 metadata when running in external issuer mode.
	externalMetadata *oauthex.ProtectedResourceMetadata
	// enableAPIKeys controls whether header-based API keys are accepted.
	enableAPIKeys bool
	// apiKeyValidator validates header-based API keys.
	apiKeyValidator auth.APIKeyValidator
	// allowedOrigins holds explicitly allowed browser Origin values.
	allowedOrigins map[string]bool
	// streamHandler is the official MCP StreamableHTTPHandler.
	streamHandler http.Handler
	// tenantExtractor optionally resolves a tenant ID from incoming HTTP requests.
	tenantExtractor tenant.Extractor
	// requireTenant enforces fail-closed tenant presence on MCP HTTP requests.
	requireTenant bool
	// onSessionStart optionally observes newly bound MCP HTTP sessions.
	onSessionStart func(ctx context.Context, sessionID string, id auth.Identity)
	// onSessionEnd optionally observes closed MCP HTTP sessions.
	onSessionEnd func(ctx context.Context, sessionID string)
	// sessionTimeout is the idle timeout for tracked sessions.
	sessionTimeout time.Duration
	// maxSessions caps tracked sessions in memory.
	maxSessions int
	// now returns the current UTC time.
	now func() time.Time
	// sessionMu guards sessions.
	sessionMu sync.Mutex
	// sessions maps Mcp-Session-Id to its sessionBinding.
	sessions map[string]sessionBinding
}
```

Handler serves MCP Streamable HTTP and OAuth discovery/authorization endpoints
with mandatory authentication, strict CORS, and per-(subject, client, method)
MCP session isolation.

**Construtores:**

```go
func New(srv *sdkmcp.Server, cfg Config) (*Handler, error)
```

- **Parâmetros:** `srv *sdkmcp.Server`, `cfg Config`
- **Retornos:** `*Handler`, `error`

New validates cfg and builds a mandatory-auth Streamable HTTP Handler for srv.

Either cfg.OAuthServer (Modes 1/2) or cfg.ExternalVerifier + cfg.ExternalIssuer
(Mode 3) MUST be provided. There is no unauthenticated HTTP mode.

**Métodos:**

```go
func (h *Handler) MCPHandler() http.Handler
```

- **Retornos:** `http.Handler`

MCPHandler returns an http.Handler serving only the authenticated MCP
Streamable HTTP endpoint (with Host validation, strict CORS, mandatory auth,
tenant/identity propagation, session isolation, and configured Middleware).
Use this to mount the MCP endpoint on any existing net/http router.

```go
func (h *Handler) MCPPath() string
```

- **Retornos:** `string`

MCPPath returns the normalized Streamable HTTP MCP endpoint path (default "/mcp").

```go
func (h *Handler) OAuthHandler() http.Handler
```

- **Retornos:** `http.Handler`

OAuthHandler returns an http.Handler serving the OAuth 2.1 authorization and
RFC 9728 / RFC 8414 discovery endpoints (or external protected resource
metadata in Mode 3), with Host validation.

```go
func (h *Handler) RegisterRoutes(mux *http.ServeMux)
```

- **Parâmetros:** `mux *http.ServeMux`

RegisterRoutes mounts all MCP and OAuth discovery/authorization endpoints
onto mux so Handler integrates cleanly into an existing http.ServeMux.

```go
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request)
```

- **Parâmetros:** `w http.ResponseWriter`, `r *http.Request`

ServeHTTP enforces Host validation, dispatches OAuth endpoints, enforces
strict CORS and mandatory Bearer/API-key authentication, binds MCP sessions
to (subject, clientID, method) before headers leave, and delegates to Streamable HTTP.

## Pacote `mcptest`

```go
import "github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
```

Package mcptest provides in-memory test helpers for verifying MCP servers
built with go-sdk-mcp without starting network services or calling external APIs.

### Funções

```go
func AssertAllToolsAnnotated(t testing.TB, tools []*mcp.Tool)
```

- **Parâmetros:** `t testing.TB`, `tools []*mcp.Tool`

AssertAllToolsAnnotated fails t if any tool in tools is missing required MCP annotations.

```go
func AssertCatalogContract(ctx context.Context, t testing.TB, h *Harness, cfg CatalogConfig)
```

- **Parâmetros:** `ctx context.Context`, `t testing.TB`, `h *Harness`, `cfg CatalogConfig`

AssertCatalogContract verifies that an SDK MCP module's operation catalog is
complete and truthful:
 1. Every discovered SDK operation appears in Catalog with no duplicates or unknown entries.
 2. Every excluded entry has a non-empty ExcludedReason and empty Group and Tool.
 3. Every exposed entry has non-empty Group and Tool, and Tool is registered in h.ListTools.
 4. Unless listed in ExemptOperations with a non-empty reason, calling Tool
    (automatically replaying confirm_token when Confirmed is true) hits the
    expected HTTP method and path on the fake upstream server.

```go
func AssertElicitationShowsFullPreview(ctx context.Context, t testing.TB, srv *sdkmcp.Server, cfg FullElicitationConfig)
```

- **Parâmetros:** `ctx context.Context`, `t testing.TB`, `srv *sdkmcp.Server`, `cfg FullElicitationConfig`

AssertElicitationShowsFullPreview drives srv through a real MCP Elicitation
prompt (declining execution so no write runs) and verifies that every value
in cfg.ExpectedSubstrings appears in full inside the Elicitation Message.

```go
func AssertNoSecrets(t testing.TB, output string, secrets ...string)
```

- **Parâmetros:** `t testing.TB`, `output string`, `secrets ...string`

AssertNoSecrets fails t if any secret string appears inside output.

```go
func AssertPreviewCoversInputSchema(ctx context.Context, t testing.TB, mod sdkmcp.Module, cfg PreviewCoverageConfig)
```

- **Parâmetros:** `ctx context.Context`, `t testing.TB`, `mod sdkmcp.Module`, `cfg PreviewCoverageConfig`

AssertPreviewCoversInputSchema inspects every tool in mod that mutates state
(PermissionWrite, PermissionDelete, BulkDestructive, BulkWrite, or
RequireConfirmation) and verifies that:
 1. Unless listed in cfg.ExemptTools with a non-empty reason, the tool defines
    a non-nil Preview function and at least one PreviewVariant.
 2. For each variant, every InputSchema property (outside IgnoreProperties)
    is either present in Arguments and Expect, or listed in SkipProperties
    with a non-empty reason.
 3. Expected substrings in Expect are distinct across properties (preventing
    loose matches such as repeating the tool title or a trivial digit).
 4. Running tool.Preview succeeds, every expected substring appears in
    Preview.Summary, and running tool.Preview a second time with each
    property mutated removes that property's expected substring from the
    preview (proving the property is genuinely rendered).

```go
func AssertPreviewsMatch(t testing.TB, ptJSONPath string, previews map[string]string)
```

- **Parâmetros:** `t testing.TB`, `ptJSONPath string`, `previews map[string]string`

AssertPreviewsMatch verifies that every recorded preview in previews matches
tools[name].confirmation_example in ptJSONPath byte-for-byte (after trimming
surrounding whitespace).

```go
func AssertRejectsChangedPreview(ctx context.Context, t testing.TB, srv *sdkmcp.Server, cfg ChangedPreviewConfig)
```

- **Parâmetros:** `ctx context.Context`, `t testing.TB`, `srv *sdkmcp.Server`, `cfg ChangedPreviewConfig`

AssertRejectsChangedPreview drives srv through a real preview -> mutate ->
confirm cycle and verifies that:
 1. The initial call returns a non-empty confirm_token.
 2. After cfg.Mutate() changes upstream state, confirming with the old token
    is rejected with IsError=true, code=sdkmcp.CodePreviewChanged, a refreshed
    preview, and a distinct new confirm_token.
 3. Replaying the spent first confirm_token fails with
    sdkmcp.CodeInvalidConfirmToken.
 4. cfg.VerifyNotExecuted (when set) confirms no write was executed.

```go
func DecodeJSONResult(res *mcp.CallToolResult, dst any) error
```

- **Parâmetros:** `res *mcp.CallToolResult`, `dst any`
- **Retornos:** `error`

DecodeJSONResult extracts the first TextContent from res and unmarshals it into dst.

```go
func RecordPreviews(ctx context.Context, mod sdkmcp.Module, samples map[string]PreviewSample, prefixTools *bool) (map[string]string, error)
```

- **Parâmetros:** `ctx context.Context`, `mod sdkmcp.Module`, `samples map[string]PreviewSample`, `prefixTools *bool`
- **Retornos:** `map[string]string`, `error`

RecordPreviews executes tool.Preview against a fake server for every
confirming tool in mod using the representative inputs in samples (keyed by
exposed or local tool name). It returns a map from exposed tool name to the
trimmed Preview.Summary produced by the live tool.

```go
func UpdateCatalogPreviews(ptJSONPath string, previews map[string]string) error
```

- **Parâmetros:** `ptJSONPath string`, `previews map[string]string`
- **Retornos:** `error`

UpdateCatalogPreviews loads ptJSONPath, replaces tools[name].confirmation_example
with the real recorded previews, and writes the formatted JSON back.

### Tipos

#### `type CatalogConfig` (struct)

```go
type CatalogConfig struct {
	// Discovered lists all SDK operation identifiers discovered via reflection or OpenAPI.
	Discovered []string
	// Catalog lists all declared CatalogEntry mappings.
	Catalog []CatalogEntry
	// Probes maps each exposed Operation to its RouteProbe.
	Probes map[string]RouteProbe
	// ExemptOperations maps exposed operations intentionally exempt from live route probing to a non-empty reason.
	ExemptOperations map[string]string
	// ResetRequests clears recorded upstream requests before each probe.
	ResetRequests func()
	// RecordedRequests returns upstream requests recorded during the last probe.
	RecordedRequests func() []RecordedRequest
}
```

CatalogConfig configures AssertCatalogContract.

**Campos:**

- `Discovered` (`[]string`): Discovered lists all SDK operation identifiers discovered via reflection or OpenAPI.
- `Catalog` (`[]CatalogEntry`): Catalog lists all declared CatalogEntry mappings.
- `Probes` (`map[string]RouteProbe`): Probes maps each exposed Operation to its RouteProbe.
- `ExemptOperations` (`map[string]string`): ExemptOperations maps exposed operations intentionally exempt from live route probing to a non-empty reason.
- `ResetRequests` (`func()`): ResetRequests clears recorded upstream requests before each probe.
- `RecordedRequests` (`func() []RecordedRequest`): RecordedRequests returns upstream requests recorded during the last probe.

#### `type CatalogEntry` (struct)

```go
type CatalogEntry struct {
	// Operation is the unique SDK operation identifier (for example, "Payments.Create").
	Operation string
	// Group is the MCP tool group exposing this operation (must be empty when excluded).
	Group string
	// Tool is the exposed MCP tool name (must be empty when excluded).
	Tool string
	// ExcludedReason explains why this operation is intentionally excluded (must be empty when exposed).
	ExcludedReason string
}
```

CatalogEntry describes one SDK operation and either the MCP group and tool
exposing it or the reason it is intentionally excluded.

**Campos:**

- `Operation` (`string`): Operation is the unique SDK operation identifier (for example, "Payments.Create").
- `Group` (`string`): Group is the MCP tool group exposing this operation (must be empty when excluded).
- `Tool` (`string`): Tool is the exposed MCP tool name (must be empty when excluded).
- `ExcludedReason` (`string`): ExcludedReason explains why this operation is intentionally excluded (must be empty when exposed).

#### `type ChangedPreviewConfig` (struct)

```go
type ChangedPreviewConfig struct {
	// Tool is the full exposed MCP tool name (for example, "hubspot_update_record").
	Tool string
	// Arguments holds the tool input arguments without confirm_token.
	Arguments map[string]any
	// Mutate changes upstream state between the initial preview and the
	// confirmation call so the recomputed preview differs.
	Mutate func()
	// VerifyNotExecuted optionally asserts that the write handler did not
	// execute after preview_changed was returned.
	VerifyNotExecuted func()
}
```

ChangedPreviewConfig configures AssertRejectsChangedPreview.

**Campos:**

- `Tool` (`string`): Tool is the full exposed MCP tool name (for example, "hubspot_update_record").
- `Arguments` (`map[string]any`): Arguments holds the tool input arguments without confirm_token.
- `Mutate` (`func()`): Mutate changes upstream state between the initial preview and the
- `VerifyNotExecuted` (`func()`): VerifyNotExecuted optionally asserts that the write handler did not

#### `type ElicitationHandler` (named)

```go
type ElicitationHandler func(ctx context.Context, req *mcp.ElicitRequest) (*mcp.ElicitResult, error)
```

ElicitationHandler simulates a human responding to an MCP Elicitation request.

#### `type FullElicitationConfig` (struct)

```go
type FullElicitationConfig struct {
	// Tool is the full exposed MCP tool name (for example, "gmail_send_email").
	Tool string
	// Arguments holds the tool input arguments.
	Arguments map[string]any
	// ExpectedSubstrings lists sensitive values (such as a full SQL statement,
	// email body tail, recipient address, or monetary amount) that must appear
	// verbatim in the Elicitation Message shown to the human.
	ExpectedSubstrings []string
	// VerifyNotExecuted optionally asserts that the write handler did not
	// execute when the test harness declined the Elicitation prompt.
	VerifyNotExecuted func()
}
```

FullElicitationConfig configures AssertElicitationShowsFullPreview.

**Campos:**

- `Tool` (`string`): Tool is the full exposed MCP tool name (for example, "gmail_send_email").
- `Arguments` (`map[string]any`): Arguments holds the tool input arguments.
- `ExpectedSubstrings` (`[]string`): ExpectedSubstrings lists sensitive values (such as a full SQL statement,
- `VerifyNotExecuted` (`func()`): VerifyNotExecuted optionally asserts that the write handler did not

#### `type Harness` (struct)

```go
type Harness struct {
	// serverSession is the connected server-side MCP session.
	serverSession *mcp.ServerSession
	// clientSession is the connected client-side MCP session.
	clientSession *mcp.ClientSession
}
```

Harness pairs a *sdkmcp.Server with an in-memory *mcp.ClientSession over
mcp.NewInMemoryTransports for fast, deterministic, zero-network tests.

**Construtores:**

```go
func NewHarness(ctx context.Context, srv *sdkmcp.Server, opts ...HarnessOption) (*Harness, error)
```

- **Parâmetros:** `ctx context.Context`, `srv *sdkmcp.Server`, `opts ...HarnessOption`
- **Retornos:** `*Harness`, `error`

NewHarness connects srv to an in-memory MCP client and completes the MCP
initialize handshake. Call Close when finished.

**Métodos:**

```go
func (h *Harness) CallTool(ctx context.Context, name string, args map[string]any) (*mcp.CallToolResult, error)
```

- **Parâmetros:** `ctx context.Context`, `name string`, `args map[string]any`
- **Retornos:** `*mcp.CallToolResult`, `error`

CallTool invokes tool name with args over the in-memory MCP transport.

```go
func (h *Harness) ClientSession() *mcp.ClientSession
```

- **Retornos:** `*mcp.ClientSession`

ClientSession returns the underlying *mcp.ClientSession for advanced assertions.

```go
func (h *Harness) Close() error
```

- **Retornos:** `error`

Close terminates both ends of the in-memory MCP session.

```go
func (h *Harness) ListTools(ctx context.Context) ([]*mcp.Tool, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `[]*mcp.Tool`, `error`

ListTools performs a tools/list call and returns the visible tools.

#### `type HarnessOption` (named)

```go
type HarnessOption func(*harnessConfig)
```

HarnessOption configures a Harness created with NewHarness.

**Construtores:**

```go
func WithClientInfo(name, version string) HarnessOption
```

- **Parâmetros:** `name string`, `version string`
- **Retornos:** `HarnessOption`

WithClientInfo sets the MCP client Implementation name and version.

```go
func WithElicitation(handler ElicitationHandler) HarnessOption
```

- **Parâmetros:** `handler ElicitationHandler`
- **Retornos:** `HarnessOption`

WithElicitation configures the in-memory client to advertise MCP Elicitation
support and delegate prompts to handler.

#### `type PreviewCoverageConfig` (struct)

```go
type PreviewCoverageConfig struct {
	// IgnoreProperties lists schema properties exempt across all tools.
	// When empty, defaults to []string{"account", "confirm_token"}.
	IgnoreProperties []string
	// Variants maps local tool names to one or more PreviewVariant rounds.
	Variants map[string][]PreviewVariant
	// ExemptTools maps write/delete tool names intentionally exempt from preview checks to a non-empty reason.
	ExemptTools map[string]string
}
```

PreviewCoverageConfig configures AssertPreviewCoversInputSchema.

**Campos:**

- `IgnoreProperties` (`[]string`): IgnoreProperties lists schema properties exempt across all tools.
- `Variants` (`map[string][]PreviewVariant`): Variants maps local tool names to one or more PreviewVariant rounds.
- `ExemptTools` (`map[string]string`): ExemptTools maps write/delete tool names intentionally exempt from preview checks to a non-empty reason.

#### `type PreviewSample` (struct)

```go
type PreviewSample struct {
	// Account is the optional account alias set on ToolCall.Account.
	Account string
	// Identity is the caller identity set on ToolCall.Identity (defaults to local).
	Identity auth.Identity
	// Arguments holds the tool arguments passed to tool.Preview.
	Arguments map[string]any
}
```

PreviewSample holds representative inputs used to capture a real confirmation
preview from a tool against a fake server.

**Campos:**

- `Account` (`string`): Account is the optional account alias set on ToolCall.Account.
- `Identity` (`auth.Identity`): Identity is the caller identity set on ToolCall.Identity (defaults to local).
- `Arguments` (`map[string]any`): Arguments holds the tool arguments passed to tool.Preview.

#### `type PreviewVariant` (struct)

```go
type PreviewVariant struct {
	// Name identifies this variant in failure messages (for example, "create" or "pix").
	Name string
	// Account is the optional account alias set on ToolCall.Account.
	Account string
	// Identity is the caller identity set on ToolCall.Identity (defaults to local).
	Identity auth.Identity
	// Arguments holds the tool arguments passed to Preview.
	Arguments map[string]any
	// AlternateArguments optionally overrides the mutated value used on the
	// second Preview call that proves each property actually affects the preview.
	AlternateArguments map[string]any
	// Expect maps each schema property name to a distinct substring expected in Preview.Summary.
	Expect map[string]string
	// SkipProperties lists schema properties intentionally omitted in this variant mapped to a non-empty reason.
	SkipProperties map[string]string
}
```

PreviewVariant defines one test round for a tool's confirmation preview.

**Campos:**

- `Name` (`string`): Name identifies this variant in failure messages (for example, "create" or "pix").
- `Account` (`string`): Account is the optional account alias set on ToolCall.Account.
- `Identity` (`auth.Identity`): Identity is the caller identity set on ToolCall.Identity (defaults to local).
- `Arguments` (`map[string]any`): Arguments holds the tool arguments passed to Preview.
- `AlternateArguments` (`map[string]any`): AlternateArguments optionally overrides the mutated value used on the
- `Expect` (`map[string]string`): Expect maps each schema property name to a distinct substring expected in Preview.Summary.
- `SkipProperties` (`map[string]string`): SkipProperties lists schema properties intentionally omitted in this variant mapped to a non-empty reason.

#### `type RecordedRequest` (struct)

```go
type RecordedRequest struct {
	// Method is the HTTP request method.
	Method string
	// Path is the HTTP request URL path.
	Path string
}
```

RecordedRequest captures one HTTP method and path seen by a fake upstream server.

**Campos:**

- `Method` (`string`): Method is the HTTP request method.
- `Path` (`string`): Path is the HTTP request URL path.

#### `type RecordingUsage` (struct)

```go
type RecordingUsage struct {
	// mu guards events.
	mu sync.Mutex
	// events stores recorded UsageEvent values in chronological order.
	events []sdkmcp.UsageEvent
}
```

RecordingUsage is a concurrency-safe in-memory sdkmcp.UsageRecorder for tests.

**Métodos:**

```go
func (r *RecordingUsage) Events() []sdkmcp.UsageEvent
```

- **Retornos:** `[]sdkmcp.UsageEvent`

Events returns a copy of all recorded UsageEvent entries.

```go
func (r *RecordingUsage) Record(_ context.Context, event sdkmcp.UsageEvent)
```

- **Parâmetros:** `_ context.Context`, `event sdkmcp.UsageEvent`

Record appends event to the in-memory log.

#### `type RequestRecorder` (struct)

```go
type RequestRecorder struct {
	// mu guards requests.
	mu sync.Mutex
	// requests stores recorded requests in arrival order.
	requests []RecordedRequest
}
```

RequestRecorder is a concurrency-safe recorder of HTTP requests for catalog
route contract tests.

**Métodos:**

```go
func (r *RequestRecorder) Record(method, path string)
```

- **Parâmetros:** `method string`, `path string`

Record appends one HTTP request to the recorder.

```go
func (r *RequestRecorder) Requests() []RecordedRequest
```

- **Retornos:** `[]RecordedRequest`

Requests returns a copy of the recorded requests.

```go
func (r *RequestRecorder) Reset()
```

Reset clears all recorded requests.

#### `type RouteProbe` (struct)

```go
type RouteProbe struct {
	// Arguments are passed to Harness.CallTool.
	Arguments map[string]any
	// Method is the expected HTTP method (for example, "GET", "POST", "DELETE").
	Method string
	// PathContains is a substring expected in the recorded HTTP request path.
	PathContains string
	// Confirmed indicates the tool uses the two-step preview + confirm_token flow.
	Confirmed bool
}
```

RouteProbe defines how AssertCatalogContract calls an exposed MCP tool and
which HTTP method and path substring it expects on the fake upstream server.

**Campos:**

- `Arguments` (`map[string]any`): Arguments are passed to Harness.CallTool.
- `Method` (`string`): Method is the expected HTTP method (for example, "GET", "POST", "DELETE").
- `PathContains` (`string`): PathContains is a substring expected in the recorded HTTP request path.
- `Confirmed` (`bool`): Confirmed indicates the tool uses the two-step preview + confirm_token flow.

## Pacote `memory`

```go
import "github.com/promovaweb/go-sdk/runtime/mcp/store/memory"
```

Package memory provides a concurrency-safe in-memory implementation of
auth.Store for tests and ephemeral prototypes.

### Tipos

#### `type Store` (struct)

```go
type Store struct {
	// mu guards all maps.
	mu sync.Mutex
	// users maps normalized usernames to UserRecord.
	users map[string]auth.UserRecord
	// sessions maps token hashes to BrowserSessionRecord.
	sessions map[string]auth.BrowserSessionRecord
	// clients maps client IDs to ClientRecord.
	clients map[string]auth.ClientRecord
	// codes maps code hashes to storedAuthCode.
	codes map[string]storedAuthCode
	// grants maps grant IDs to GrantRecord.
	grants map[string]auth.GrantRecord
	// accessIndex maps active access token hashes to grant IDs.
	accessIndex map[string]string
	// refreshIndex maps active refresh token hashes to grant IDs.
	refreshIndex map[string]string
	// usedRefreshIndex maps previously rotated refresh token hashes to grant IDs for reuse detection.
	usedRefreshIndex map[string]string
	// apiKeys maps key IDs to APIKeyRecord.
	apiKeys map[string]auth.APIKeyRecord
	// apiKeyHashIndex maps key hashes to key IDs.
	apiKeyHashIndex map[string]string
	// accounts maps "subject\x00module\x00alias" to AccountRecord.
	accounts map[string]auth.AccountRecord
}
```

Store is a concurrency-safe in-memory implementation of auth.Store.

**Construtores:**

```go
func New() *Store
```

- **Retornos:** `*Store`

New returns an initialized empty in-memory Store.

**Métodos:**

```go
func (s *Store) ConsumeAuthCode(_ context.Context, codeHash string, now time.Time) (auth.CodeRecord, error)
```

- **Parâmetros:** `_ context.Context`, `codeHash string`, `now time.Time`
- **Retornos:** `auth.CodeRecord`, `error`

ConsumeAuthCode atomically validates, marks used, and returns an authorization code.
If codeHash was already used, all grants derived from it are revoked immediately.

```go
func (s *Store) CountDynamicClients(_ context.Context) (int, error)
```

- **Parâmetros:** `_ context.Context`
- **Retornos:** `int`, `error`

CountDynamicClients returns the number of active dynamically registered clients.

```go
func (s *Store) CountUsers(_ context.Context) (int, error)
```

- **Parâmetros:** `_ context.Context`
- **Retornos:** `int`, `error`

CountUsers returns the number of registered local users.

```go
func (s *Store) DeleteSession(_ context.Context, tokenHash string) error
```

- **Parâmetros:** `_ context.Context`, `tokenHash string`
- **Retornos:** `error`

DeleteSession removes a browser login session by its SHA-256 token hash.

```go
func (s *Store) GetAPIKeyByHash(_ context.Context, keyHash string) (auth.APIKeyRecord, error)
```

- **Parâmetros:** `_ context.Context`, `keyHash string`
- **Retornos:** `auth.APIKeyRecord`, `error`

GetAPIKeyByHash looks up a header-based API key by its SHA-256 hash.

```go
func (s *Store) GetClient(_ context.Context, clientID string) (auth.ClientRecord, error)
```

- **Parâmetros:** `_ context.Context`, `clientID string`
- **Retornos:** `auth.ClientRecord`, `error`

GetClient loads a registered OAuth client by its client ID.

```go
func (s *Store) GetGrantByAccessHash(_ context.Context, tokenHash string) (auth.GrantRecord, error)
```

- **Parâmetros:** `_ context.Context`, `tokenHash string`
- **Retornos:** `auth.GrantRecord`, `error`

GetGrantByAccessHash looks up a grant by the SHA-256 hash of its active access token.

```go
func (s *Store) GetGrantByRefreshHash(_ context.Context, tokenHash string) (auth.GrantRecord, error)
```

- **Parâmetros:** `_ context.Context`, `tokenHash string`
- **Retornos:** `auth.GrantRecord`, `error`

GetGrantByRefreshHash looks up a grant by the SHA-256 hash of its active refresh token.

```go
func (s *Store) GetSessionByHash(_ context.Context, tokenHash string) (auth.BrowserSessionRecord, error)
```

- **Parâmetros:** `_ context.Context`, `tokenHash string`
- **Retornos:** `auth.BrowserSessionRecord`, `error`

GetSessionByHash loads a browser login session by its SHA-256 token hash.

```go
func (s *Store) GetUser(_ context.Context, username string) (auth.UserRecord, error)
```

- **Parâmetros:** `_ context.Context`, `username string`
- **Retornos:** `auth.UserRecord`, `error`

GetUser loads a local user by normalized username.

```go
func (s *Store) ListAPIKeys(_ context.Context, subject string) ([]auth.APIKeyRecord, error)
```

- **Parâmetros:** `_ context.Context`, `subject string`
- **Retornos:** `[]auth.APIKeyRecord`, `error`

ListAPIKeys returns all API key records owned by subject.

```go
func (s *Store) ListAccounts(_ context.Context, subject, module string) ([]string, error)
```

- **Parâmetros:** `_ context.Context`, `subject string`, `module string`
- **Retornos:** `[]string`, `error`

ListAccounts returns the sorted account aliases owned by subject for module.

```go
func (s *Store) PruneUnusedDynamicClients(_ context.Context, cutoff time.Time) error
```

- **Parâmetros:** `_ context.Context`, `cutoff time.Time`
- **Retornos:** `error`

PruneUnusedDynamicClients deletes dynamically registered clients never used
whose CreatedAt is before cutoff.

```go
func (s *Store) RevokeAPIKey(_ context.Context, keyID string, revokedAt time.Time) error
```

- **Parâmetros:** `_ context.Context`, `keyID string`, `revokedAt time.Time`
- **Retornos:** `error`

RevokeAPIKey marks a header-based API key as revoked immediately.

```go
func (s *Store) RevokeGrant(_ context.Context, grantID string, revokedAt time.Time) error
```

- **Parâmetros:** `_ context.Context`, `grantID string`, `revokedAt time.Time`
- **Retornos:** `error`

RevokeGrant marks an authorization grant as revoked immediately.

```go
func (s *Store) RevokeUserGrants(_ context.Context, subject string, revokedAt time.Time) error
```

- **Parâmetros:** `_ context.Context`, `subject string`, `revokedAt time.Time`
- **Retornos:** `error`

RevokeUserGrants revokes all authorization grants belonging to subject.

```go
func (s *Store) RevokeUserSessions(_ context.Context, subject string) error
```

- **Parâmetros:** `_ context.Context`, `subject string`
- **Retornos:** `error`

RevokeUserSessions removes all browser login sessions belonging to subject.

```go
func (s *Store) RotateGrant(_ context.Context, p auth.RotateParams) (auth.GrantRecord, bool, error)
```

- **Parâmetros:** `_ context.Context`, `p auth.RotateParams`
- **Retornos:** `auth.GrantRecord`, `bool`, `error`

RotateGrant atomically validates client, resource, scope narrowing, and max
lifetime before rotating a refresh token. If OldRefreshHash was previously
rotated, it revokes the entire grant and returns reused=true.

```go
func (s *Store) SaveAPIKey(_ context.Context, key auth.APIKeyRecord) error
```

- **Parâmetros:** `_ context.Context`, `key auth.APIKeyRecord`
- **Retornos:** `error`

SaveAPIKey persists a new header-based API key record.

```go
func (s *Store) SaveAccount(_ context.Context, account auth.AccountRecord) error
```

- **Parâmetros:** `_ context.Context`, `account auth.AccountRecord`
- **Retornos:** `error`

SaveAccount persists an encrypted external account record.

```go
func (s *Store) SaveAuthCode(_ context.Context, code auth.CodeRecord) error
```

- **Parâmetros:** `_ context.Context`, `code auth.CodeRecord`
- **Retornos:** `error`

SaveAuthCode persists a single-use authorization code.

```go
func (s *Store) SaveClient(_ context.Context, client auth.ClientRecord) error
```

- **Parâmetros:** `_ context.Context`, `client auth.ClientRecord`
- **Retornos:** `error`

SaveClient persists a new or updated OAuth client registration.

```go
func (s *Store) SaveGrant(_ context.Context, grant auth.GrantRecord) error
```

- **Parâmetros:** `_ context.Context`, `grant auth.GrantRecord`
- **Retornos:** `error`

SaveGrant persists a new authorization grant. If the originating authorization
code was already replayed concurrently, SaveGrant rejects the grant with auth.ErrForbidden.

```go
func (s *Store) SaveSession(_ context.Context, session auth.BrowserSessionRecord) error
```

- **Parâmetros:** `_ context.Context`, `session auth.BrowserSessionRecord`
- **Retornos:** `error`

SaveSession persists a browser login session.

```go
func (s *Store) SaveUser(_ context.Context, user auth.UserRecord) error
```

- **Parâmetros:** `_ context.Context`, `user auth.UserRecord`
- **Retornos:** `error`

SaveUser persists a new local user, returning auth.ErrConflict on duplicate username.

```go
func (s *Store) SetUserDisabled(_ context.Context, username string, disabled bool) error
```

- **Parâmetros:** `_ context.Context`, `username string`, `disabled bool`
- **Retornos:** `error`

SetUserDisabled enables or disables login for username.

```go
func (s *Store) TouchAPIKeyLastUsed(_ context.Context, keyID string, usedAt time.Time) error
```

- **Parâmetros:** `_ context.Context`, `keyID string`, `usedAt time.Time`
- **Retornos:** `error`

TouchAPIKeyLastUsed updates the LastUsedAt timestamp of an API key.

```go
func (s *Store) TouchClientLastUsed(_ context.Context, clientID string, usedAt time.Time) error
```

- **Parâmetros:** `_ context.Context`, `clientID string`, `usedAt time.Time`
- **Retornos:** `error`

TouchClientLastUsed updates LastUsedAt for clientID.

```go
func (s *Store) UpdateUserPassword(_ context.Context, username, passwordHash string) error
```

- **Parâmetros:** `_ context.Context`, `username string`, `passwordHash string`
- **Retornos:** `error`

UpdateUserPassword replaces the Argon2id password hash of username.

## Pacote `tooldocs`

```go
import "github.com/promovaweb/go-sdk/runtime/mcp/tooldocs"
```

Package tooldocs generates and validates Portuguese reference documentation
(Markdown and JSON) for an sdkmcp.Module directly from its registered tools
and real JSON InputSchema definitions.

Tool descriptions in Go code remain in English for MCP clients and models,
while Portuguese documentation texts live in a separate catalog file
(for example, mcp/docs/tools.pt.json). RenderMarkdown produces mcp/docs/tools.md
and RenderJSON produces mcp/docs/tools.json (the MCP half merged into
docs/sdk.json by gosdk docs mirror).

### Constantes

- `DefaultMaxPageBytes` = `409600`: DefaultMaxPageBytes is the byte threshold (~400 KB) above which WriteFiles
- `SchemaVersion` = `"1.0.0"`: SchemaVersion is the semantic version of the generated tools.json contract.

### Funções

```go
func AssertUpToDate(t testing.TB, mod sdkmcp.Module, cfg Config, ptJSONPath, mdPath, jsonPath string)
```

- **Parâmetros:** `t testing.TB`, `mod sdkmcp.Module`, `cfg Config`, `ptJSONPath string`, `mdPath string`, `jsonPath string`

AssertUpToDate fails t when ptJSONPath, mdPath, or jsonPath is missing,
invalid, or out of sync with mod.

```go
func CheckFiles(mod sdkmcp.Module, cfg Config, ptJSONPath, mdPath, jsonPath string) error
```

- **Parâmetros:** `mod sdkmcp.Module`, `cfg Config`, `ptJSONPath string`, `mdPath string`, `jsonPath string`
- **Retornos:** `error`

CheckFiles verifies that ptJSONPath is complete and valid for mod and that
both mdPath (including any split group pages) and jsonPath match the freshly
rendered outputs byte-for-byte.

```go
func RenderJSON(doc Document) []byte
```

- **Parâmetros:** `doc Document`
- **Retornos:** `[]byte`

RenderJSON encodes doc as indented, deterministic JSON with a trailing newline.

```go
func RenderMarkdown(doc Document) string
```

- **Parâmetros:** `doc Document`
- **Retornos:** `string`

RenderMarkdown renders doc as clean, portable Portuguese Markdown without
em-dashes, hiding all-empty parameter/group columns, grouping the table of
contents by group with default-profile tools first.

```go
func RenderMarkdownFiles(doc Document, maxBytes int, mdPath string) map[string]string
```

- **Parâmetros:** `doc Document`, `maxBytes int`, `mdPath string`
- **Retornos:** `map[string]string`

RenderMarkdownFiles renders doc as a single Markdown file ("") when it fits
within maxBytes (default DefaultMaxPageBytes), or splits per-group tool
details into "<group>.md" files referenced from the main index page.

```go
func WriteFiles(mod sdkmcp.Module, cfg Config, ptJSONPath, mdPath, jsonPath string) error
```

- **Parâmetros:** `mod sdkmcp.Module`, `cfg Config`, `ptJSONPath string`, `mdPath string`, `jsonPath string`
- **Retornos:** `error`

WriteFiles validates mod against ptJSONPath and writes both the Markdown
reference page(s) (mdPath, splitting per group above cfg.MaxPageBytes) and
the JSON mirror fragment (jsonPath).

### Tipos

#### `type Catalog` (struct)

```go
type Catalog struct {
	// Description optionally overrides Config.Description.
	Description string `json:"description,omitempty"`
	// CommonParams provides reusable Portuguese descriptions for shared parameters
	// such as "account", "limit", "cursor", or "offset".
	CommonParams map[string]ParamDoc `json:"common_params,omitempty"`
	// Groups maps group names to their Portuguese descriptions and enable hints.
	Groups map[string]GroupDoc `json:"groups"`
	// Tools maps exposed MCP tool names (or local names) to their ToolDoc entries.
	Tools map[string]ToolDoc `json:"tools"`
}
```

Catalog is the Portuguese documentation source stored in mcp/docs/tools.pt.json.

**Campos:**

- `Description` (`string`) — tag ``json:"description,omitempty"``: Description optionally overrides Config.Description.
- `CommonParams` (`map[string]ParamDoc`) — tag ``json:"common_params,omitempty"``: CommonParams provides reusable Portuguese descriptions for shared parameters
- `Groups` (`map[string]GroupDoc`) — tag ``json:"groups"``: Groups maps group names to their Portuguese descriptions and enable hints.
- `Tools` (`map[string]ToolDoc`) — tag ``json:"tools"``: Tools maps exposed MCP tool names (or local names) to their ToolDoc entries.

**Construtores:**

```go
func LoadCatalog(path string) (Catalog, error)
```

- **Parâmetros:** `path string`
- **Retornos:** `Catalog`, `error`

LoadCatalog reads and decodes a Portuguese documentation catalog JSON file.

```go
func Skeleton(mod sdkmcp.Module, cfg Config, existing *Catalog) Catalog
```

- **Parâmetros:** `mod sdkmcp.Module`, `cfg Config`, `existing *Catalog`
- **Retornos:** `Catalog`

Skeleton returns a Catalog preserving all existing entries from existing
(when non-nil) and inserting "TODO" placeholders for every missing group,
tool, parameter, enum value, nested field, return description, or
confirmation preview. Build rejects any remaining "TODO" entries.

#### `type Config` (struct)

```go
type Config struct {
	// Version is the semantic version of the MCP module (for example, "0.2.0").
	Version string
	// Title is the human-readable title used for the Markdown H1 heading.
	Title string
	// Description summarizes the MCP module in Portuguese (without counts).
	Description string
	// PrefixTools controls whether exposed tool names are prefixed with "<module>_".
	// When nil, defaults to true (matching sdkmcp.PrefixAlways).
	PrefixTools *bool
	// MaxPageBytes sets the maximum byte size of the main Markdown page before
	// splitting group tool details into per-group files. Zero uses DefaultMaxPageBytes.
	MaxPageBytes int
	// ExpectedPreviews optionally maps exposed (or local) tool names to the real
	// confirmation preview summary captured from a fake server (for example, via
	// mcptest.RecordPreviews). When non-empty, Build and AssertUpToDate fail if
	// any confirming tool's confirmation_example differs from its recorded preview.
	ExpectedPreviews map[string]string
}
```

Config supplies module-level metadata for building tool documentation.

**Campos:**

- `Version` (`string`): Version is the semantic version of the MCP module (for example, "0.2.0").
- `Title` (`string`): Title is the human-readable title used for the Markdown H1 heading.
- `Description` (`string`): Description summarizes the MCP module in Portuguese (without counts).
- `PrefixTools` (`*bool`): PrefixTools controls whether exposed tool names are prefixed with "<module>_".
- `MaxPageBytes` (`int`): MaxPageBytes sets the maximum byte size of the main Markdown page before
- `ExpectedPreviews` (`map[string]string`): ExpectedPreviews optionally maps exposed (or local) tool names to the real

#### `type ConfirmationSpec` (struct)

```go
type ConfirmationSpec struct {
	// Required reports whether confirmation is always required.
	Required bool `json:"required"`
	// Conditional reports whether confirmation is decided per call via ShouldConfirm.
	Conditional bool `json:"conditional,omitempty"`
	// ExamplePreview holds a representative confirmation preview for documentation.
	ExamplePreview string `json:"example_preview,omitempty"`
}
```

ConfirmationSpec describes whether and how a tool requests human confirmation.

**Campos:**

- `Required` (`bool`) — tag ``json:"required"``: Required reports whether confirmation is always required.
- `Conditional` (`bool`) — tag ``json:"conditional,omitempty"``: Conditional reports whether confirmation is decided per call via ShouldConfirm.
- `ExamplePreview` (`string`) — tag ``json:"example_preview,omitempty"``: ExamplePreview holds a representative confirmation preview for documentation.

#### `type Document` (struct)

```go
type Document struct {
	// SchemaVersion is the version of this JSON document schema.
	SchemaVersion string `json:"schema_version"`
	// Module is the MCP module name.
	Module string `json:"module"`
	// Version is the MCP module semantic version.
	Version string `json:"version"`
	// Title is the human-readable documentation title.
	Title string `json:"title"`
	// Description summarizes the MCP module in Portuguese.
	Description string `json:"description"`
	// Groups lists all declared tool groups in sorted order.
	Groups []GroupSpec `json:"groups"`
	// Tools lists all declared tools in deterministic order.
	Tools []ToolSpec `json:"tools"`
}
```

Document is the single canonical representation used to generate both
mcp/docs/tools.json (merged into docs/sdk.json) and mcp/docs/tools.md.

**Campos:**

- `SchemaVersion` (`string`) — tag ``json:"schema_version"``: SchemaVersion is the version of this JSON document schema.
- `Module` (`string`) — tag ``json:"module"``: Module is the MCP module name.
- `Version` (`string`) — tag ``json:"version"``: Version is the MCP module semantic version.
- `Title` (`string`) — tag ``json:"title"``: Title is the human-readable documentation title.
- `Description` (`string`) — tag ``json:"description"``: Description summarizes the MCP module in Portuguese.
- `Groups` (`[]GroupSpec`) — tag ``json:"groups"``: Groups lists all declared tool groups in sorted order.
- `Tools` (`[]ToolSpec`) — tag ``json:"tools"``: Tools lists all declared tools in deterministic order.

**Construtores:**

```go
func Build(mod sdkmcp.Module, cfg Config, cat Catalog) (Document, error)
```

- **Parâmetros:** `mod sdkmcp.Module`, `cfg Config`, `cat Catalog`
- **Retornos:** `Document`, `error`

Build validates mod against cat and produces the canonical Document used to
render both Markdown and JSON outputs.

#### `type EnumValueSpec` (struct)

```go
type EnumValueSpec struct {
	// Value is the literal value accepted by the JSON Schema.
	Value string `json:"value"`
	// Description explains what this value means in Portuguese.
	Description string `json:"description"`
}
```

EnumValueSpec pairs one allowed enum literal with its Portuguese description.

**Campos:**

- `Value` (`string`) — tag ``json:"value"``: Value is the literal value accepted by the JSON Schema.
- `Description` (`string`) — tag ``json:"description"``: Description explains what this value means in Portuguese.

#### `type ErrorDoc` (struct)

```go
type ErrorDoc struct {
	// Code is the machine-readable ToolError code (for example, "not_found").
	Code string `json:"code"`
	// Description explains when the error occurs and how to handle it in Portuguese.
	Description string `json:"description"`
}
```

ErrorDoc documents a common error returned by a tool.

**Campos:**

- `Code` (`string`) — tag ``json:"code"``: Code is the machine-readable ToolError code (for example, "not_found").
- `Description` (`string`) — tag ``json:"description"``: Description explains when the error occurs and how to handle it in Portuguese.

#### `type FieldDoc` (struct)

```go
type FieldDoc struct {
	// Name is the JSON field name returned by the tool.
	Name string `json:"name"`
	// Type is the human-readable type (for example, "string", "array", "object").
	Type string `json:"type"`
	// Description explains what the field represents in Portuguese.
	Description string `json:"description"`
}
```

FieldDoc documents one field in a tool's return payload.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the JSON field name returned by the tool.
- `Type` (`string`) — tag ``json:"type"``: Type is the human-readable type (for example, "string", "array", "object").
- `Description` (`string`) — tag ``json:"description"``: Description explains what the field represents in Portuguese.

#### `type GroupDoc` (struct)

```go
type GroupDoc struct {
	// Description explains what tools in this group do.
	Description string `json:"description"`
	// Enable explains how to activate this group (for example, WithGroups("charges")).
	Enable string `json:"enable"`
}
```

GroupDoc holds Portuguese documentation for one tool group in tools.pt.json.

**Campos:**

- `Description` (`string`) — tag ``json:"description"``: Description explains what tools in this group do.
- `Enable` (`string`) — tag ``json:"enable"``: Enable explains how to activate this group (for example, WithGroups("charges")).

#### `type GroupSpec` (struct)

```go
type GroupSpec struct {
	// Name is the group identifier.
	Name string `json:"name"`
	// Description explains the group's purpose in Portuguese.
	Description string `json:"description"`
	// Isolated reports whether the group is listed in Module.IsolatedGroups.
	Isolated bool `json:"isolated"`
	// Default reports whether any tool in this group is enabled in the default profile.
	Default bool `json:"default"`
	// Enable explains how to activate the group.
	Enable string `json:"enable"`
	// Tools lists the exposed MCP tool names in this group in sorted order.
	Tools []string `json:"tools"`
}
```

GroupSpec is the resolved documentation of one MCP tool group.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the group identifier.
- `Description` (`string`) — tag ``json:"description"``: Description explains the group's purpose in Portuguese.
- `Isolated` (`bool`) — tag ``json:"isolated"``: Isolated reports whether the group is listed in Module.IsolatedGroups.
- `Default` (`bool`) — tag ``json:"default"``: Default reports whether any tool in this group is enabled in the default profile.
- `Enable` (`string`) — tag ``json:"enable"``: Enable explains how to activate the group.
- `Tools` (`[]string`) — tag ``json:"tools"``: Tools lists the exposed MCP tool names in this group in sorted order.

#### `type ParamDoc` (struct)

```go
type ParamDoc struct {
	// Description explains what the parameter controls in plain Portuguese.
	Description string `json:"description"`
	// Example provides a fictitious example value for documentation.
	Example string `json:"example,omitempty"`
	// EnumDescriptions maps each JSON Schema enum value to its Portuguese description.
	EnumDescriptions map[string]string `json:"enum_descriptions,omitempty"`
	// Fields maps nested object property names to their ParamDoc entries.
	Fields map[string]ParamDoc `json:"fields,omitempty"`
}
```

ParamDoc holds Portuguese documentation for one parameter (or nested field).

**Campos:**

- `Description` (`string`) — tag ``json:"description"``: Description explains what the parameter controls in plain Portuguese.
- `Example` (`string`) — tag ``json:"example,omitempty"``: Example provides a fictitious example value for documentation.
- `EnumDescriptions` (`map[string]string`) — tag ``json:"enum_descriptions,omitempty"``: EnumDescriptions maps each JSON Schema enum value to its Portuguese description.
- `Fields` (`map[string]ParamDoc`) — tag ``json:"fields,omitempty"``: Fields maps nested object property names to their ParamDoc entries.

#### `type ParamSpec` (struct)

```go
type ParamSpec struct {
	// Name is the JSON parameter name.
	Name string `json:"name"`
	// Type is the JSON Schema type (string, integer, number, boolean, array, object).
	Type string `json:"type"`
	// Required reports whether the parameter is listed in schema.required.
	Required bool `json:"required"`
	// Description is the validated Portuguese description.
	Description string `json:"description"`
	// Enum lists allowed values and their Portuguese descriptions when declared in schema.
	Enum []EnumValueSpec `json:"enum,omitempty"`
	// Default holds the schema default value formatted as a string, when present.
	Default string `json:"default,omitempty"`
	// Format holds the JSON Schema format (for example, "date" or "uri"), when present.
	Format string `json:"format,omitempty"`
	// Min holds the schema minimum or minLength/minItems constraint, when present.
	Min string `json:"min,omitempty"`
	// Max holds the schema maximum or maxLength/maxItems constraint, when present.
	Max string `json:"max,omitempty"`
	// Example holds a fictitious example value, when provided.
	Example string `json:"example,omitempty"`
	// Fields holds nested object parameters when Type is "object" with properties.
	Fields []ParamSpec `json:"fields,omitempty"`
}
```

ParamSpec is the resolved, validated documentation of one tool parameter.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the JSON parameter name.
- `Type` (`string`) — tag ``json:"type"``: Type is the JSON Schema type (string, integer, number, boolean, array, object).
- `Required` (`bool`) — tag ``json:"required"``: Required reports whether the parameter is listed in schema.required.
- `Description` (`string`) — tag ``json:"description"``: Description is the validated Portuguese description.
- `Enum` (`[]EnumValueSpec`) — tag ``json:"enum,omitempty"``: Enum lists allowed values and their Portuguese descriptions when declared in schema.
- `Default` (`string`) — tag ``json:"default,omitempty"``: Default holds the schema default value formatted as a string, when present.
- `Format` (`string`) — tag ``json:"format,omitempty"``: Format holds the JSON Schema format (for example, "date" or "uri"), when present.
- `Min` (`string`) — tag ``json:"min,omitempty"``: Min holds the schema minimum or minLength/minItems constraint, when present.
- `Max` (`string`) — tag ``json:"max,omitempty"``: Max holds the schema maximum or maxLength/maxItems constraint, when present.
- `Example` (`string`) — tag ``json:"example,omitempty"``: Example holds a fictitious example value, when provided.
- `Fields` (`[]ParamSpec`) — tag ``json:"fields,omitempty"``: Fields holds nested object parameters when Type is "object" with properties.

#### `type ReturnDoc` (struct)

```go
type ReturnDoc struct {
	// Description summarizes the returned payload in Portuguese.
	Description string `json:"description"`
	// Fields lists the documented fields of the returned payload.
	Fields []FieldDoc `json:"fields,omitempty"`
}
```

ReturnDoc documents what a tool returns.

**Campos:**

- `Description` (`string`) — tag ``json:"description"``: Description summarizes the returned payload in Portuguese.
- `Fields` (`[]FieldDoc`) — tag ``json:"fields,omitempty"``: Fields lists the documented fields of the returned payload.

#### `type ToolDoc` (struct)

```go
type ToolDoc struct {
	// Description explains what the tool does and when to use it.
	Description string `json:"description"`
	// ExamplePrompt gives a natural-language request example in Portuguese.
	ExamplePrompt string `json:"example_prompt"`
	// Enable optionally overrides the default enablement instruction for this tool.
	Enable string `json:"enable,omitempty"`
	// ConfirmationExample provides an example confirmation preview (required when the tool confirms).
	ConfirmationExample string `json:"confirmation_example,omitempty"`
	// Methods lists the SDK service methods invoked by this tool (for example, "Payments.Create").
	Methods []string `json:"methods,omitempty"`
	// Params maps InputSchema property names to their Portuguese descriptions.
	Params map[string]ParamDoc `json:"params,omitempty"`
	// Returns describes the tool's output payload and fields.
	Returns ReturnDoc `json:"returns"`
	// Errors lists common errors callers should handle.
	Errors []ErrorDoc `json:"errors,omitempty"`
}
```

ToolDoc holds Portuguese documentation for one MCP tool in tools.pt.json.

**Campos:**

- `Description` (`string`) — tag ``json:"description"``: Description explains what the tool does and when to use it.
- `ExamplePrompt` (`string`) — tag ``json:"example_prompt"``: ExamplePrompt gives a natural-language request example in Portuguese.
- `Enable` (`string`) — tag ``json:"enable,omitempty"``: Enable optionally overrides the default enablement instruction for this tool.
- `ConfirmationExample` (`string`) — tag ``json:"confirmation_example,omitempty"``: ConfirmationExample provides an example confirmation preview (required when the tool confirms).
- `Methods` (`[]string`) — tag ``json:"methods,omitempty"``: Methods lists the SDK service methods invoked by this tool (for example, "Payments.Create").
- `Params` (`map[string]ParamDoc`) — tag ``json:"params,omitempty"``: Params maps InputSchema property names to their Portuguese descriptions.
- `Returns` (`ReturnDoc`) — tag ``json:"returns"``: Returns describes the tool's output payload and fields.
- `Errors` (`[]ErrorDoc`) — tag ``json:"errors,omitempty"``: Errors lists common errors callers should handle.

#### `type ToolSpec` (struct)

```go
type ToolSpec struct {
	// Name is the exposed MCP tool name.
	Name string `json:"name"`
	// LocalName is the unprefixed tool name inside its module.
	LocalName string `json:"local_name"`
	// Description explains what the tool does in Portuguese.
	Description string `json:"description"`
	// ExamplePrompt is a natural-language request example in Portuguese.
	ExamplePrompt string `json:"example_prompt"`
	// Group is the tool's feature group name (empty if ungrouped).
	Group string `json:"group,omitempty"`
	// Isolated reports whether the tool belongs to an isolated group.
	Isolated bool `json:"isolated,omitempty"`
	// Default reports whether the tool is active in the lean default profile.
	Default bool `json:"default"`
	// Permission is the effective permission class (read, write, bulk_write, delete, bulk_delete).
	Permission string `json:"permission"`
	// Confirmation describes human confirmation requirements and preview example.
	Confirmation ConfirmationSpec `json:"confirmation"`
	// Enable explains how to enable this tool on the server.
	Enable string `json:"enable"`
	// Methods lists the SDK service methods invoked by this tool.
	Methods []string `json:"methods,omitempty"`
	// Params lists all InputSchema parameters (excluding confirm_token) in deterministic order.
	Params []ParamSpec `json:"params"`
	// Returns documents the returned payload and its fields.
	Returns ReturnDoc `json:"returns"`
	// Errors lists common errors returned by this tool.
	Errors []ErrorDoc `json:"errors,omitempty"`
}
```

ToolSpec is the resolved, validated documentation of one MCP tool.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the exposed MCP tool name.
- `LocalName` (`string`) — tag ``json:"local_name"``: LocalName is the unprefixed tool name inside its module.
- `Description` (`string`) — tag ``json:"description"``: Description explains what the tool does in Portuguese.
- `ExamplePrompt` (`string`) — tag ``json:"example_prompt"``: ExamplePrompt is a natural-language request example in Portuguese.
- `Group` (`string`) — tag ``json:"group,omitempty"``: Group is the tool's feature group name (empty if ungrouped).
- `Isolated` (`bool`) — tag ``json:"isolated,omitempty"``: Isolated reports whether the tool belongs to an isolated group.
- `Default` (`bool`) — tag ``json:"default"``: Default reports whether the tool is active in the lean default profile.
- `Permission` (`string`) — tag ``json:"permission"``: Permission is the effective permission class (read, write, bulk_write, delete, bulk_delete).
- `Confirmation` (`ConfirmationSpec`) — tag ``json:"confirmation"``: Confirmation describes human confirmation requirements and preview example.
- `Enable` (`string`) — tag ``json:"enable"``: Enable explains how to enable this tool on the server.
- `Methods` (`[]string`) — tag ``json:"methods,omitempty"``: Methods lists the SDK service methods invoked by this tool.
- `Params` (`[]ParamSpec`) — tag ``json:"params"``: Params lists all InputSchema parameters (excluding confirm_token) in deterministic order.
- `Returns` (`ReturnDoc`) — tag ``json:"returns"``: Returns documents the returned payload and its fields.
- `Errors` (`[]ErrorDoc`) — tag ``json:"errors,omitempty"``: Errors lists common errors returned by this tool.

