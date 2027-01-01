package sdkmcp

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// DefaultConfirmTTL is the default validity window for a single-use confirm_token or RequestState.
const DefaultConfirmTTL = 2 * time.Minute

// DefaultMaxPendingConfirms is the default maximum number of pending confirmations
// kept in memory before the oldest entry is evicted.
const DefaultMaxPendingConfirms = 1024

// confirmTokenField is the reserved argument field used in the fallback confirmation flow.
const confirmTokenField = "confirm_token"

// MaxConfirmationMessageBytes is the maximum byte length allowed for a
// confirmation message (Elicitation Message and fallback prompt_summary).
// Previews exceeding this limit are refused with CodePreviewTooLarge rather
// than truncated, so humans never approve a partial preview.
const MaxConfirmationMessageBytes = 32 * 1024

// Preview describes the impact of a dangerous action before it executes.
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

// PreviewFunc builds a Preview for a dangerous tool call before confirmation.
type PreviewFunc func(ctx context.Context, call ToolCall) (Preview, error)

// consumeStatus reports the outcome of validating a single-use confirm token
// or RequestState.
type consumeStatus int

const (
	// consumeOK indicates the token matched every bound field, including previewHash.
	consumeOK consumeStatus = iota
	// consumeInvalid indicates the token was missing, expired, reused, or
	// mismatched subject, clientID, toolName, account, or argsHash.
	consumeInvalid
	// consumePreviewChanged indicates the token matched caller, tool, account,
	// and arguments, but the recomputed preview hash differed.
	consumePreviewChanged
)

// confirmEntry binds a single-use token or RequestState to the exact caller
// (subject + clientID), tool, account, canonical arguments hash, and canonical
// preview hash.
type confirmEntry struct {
	// subject is the caller identity subject that requested the preview.
	subject string
	// clientID is the caller application identifier that requested the preview.
	clientID string
	// toolName is the exposed MCP tool name.
	toolName string
	// account is the targeted account alias.
	account string
	// argsHash is the SHA-256 hex digest of the canonical arguments without confirm_token.
	argsHash string
	// previewHash is the SHA-256 hex digest of the canonical preview shown to the user.
	previewHash string
	// expiresAt is the UTC deadline after which the token is rejected.
	expiresAt time.Time
}

// confirmStore manages bounded, short-lived, single-use confirmation tokens in memory.
type confirmStore struct {
	// mu guards entries.
	mu sync.Mutex
	// entries maps token strings to their bound metadata.
	entries map[string]confirmEntry
	// ttl is the lifetime of newly issued tokens.
	ttl time.Duration
	// maxEntries caps how many pending tokens may coexist in memory.
	maxEntries int
	// now returns the current time; injected for deterministic tests.
	now func() time.Time
}

// newConfirmStore creates a confirmStore with the given TTL, capacity limit, and clock.
func newConfirmStore(ttl time.Duration, maxEntries int, now func() time.Time) *confirmStore {
	return &confirmStore{
		entries:    make(map[string]confirmEntry),
		ttl:        ttl,
		maxEntries: maxEntries,
		now:        now,
	}
}

// issue creates and stores a short, cryptographically random, single-use token
// bound to caller identity, tool, account, arguments hash, and preview hash.
// When the store is at capacity after pruning expired entries, the oldest entry
// is evicted so memory stays strictly bounded.
func (c *confirmStore) issue(subject, clientID, toolName, account, argsHash, previewHash string) string {
	var raw [12]byte
	_, _ = rand.Read(raw[:])
	token := "cfm_" + hex.EncodeToString(raw[:])
	now := c.now()
	expiresAt := now.Add(c.ttl)

	c.mu.Lock()
	defer c.mu.Unlock()
	c.pruneLocked(now)
	if len(c.entries) >= c.maxEntries {
		c.evictOldestLocked()
	}
	c.entries[token] = confirmEntry{
		subject:     subject,
		clientID:    clientID,
		toolName:    toolName,
		account:     account,
		argsHash:    argsHash,
		previewHash: previewHash,
		expiresAt:   expiresAt,
	}
	return token
}

// consume atomically validates and removes token. The token is always spent on
// lookup (including when previewHash differs) so it can never be replayed.
func (c *confirmStore) consume(token, subject, clientID, toolName, account, argsHash, previewHash string) consumeStatus {
	if token == "" {
		return consumeInvalid
	}
	now := c.now()

	c.mu.Lock()
	defer c.mu.Unlock()
	c.pruneLocked(now)
	entry, ok := c.entries[token]
	if !ok {
		return consumeInvalid
	}
	delete(c.entries, token)
	if entry.subject != subject ||
		entry.clientID != clientID ||
		entry.toolName != toolName ||
		entry.account != account ||
		entry.argsHash != argsHash {
		return consumeInvalid
	}
	if entry.previewHash != previewHash {
		return consumePreviewChanged
	}
	return consumeOK
}

// pruneLocked removes expired tokens while c.mu is held.
func (c *confirmStore) pruneLocked(now time.Time) {
	for token, entry := range c.entries {
		if !now.Before(entry.expiresAt) {
			delete(c.entries, token)
		}
	}
}

// evictOldestLocked removes the entry with the earliest expiresAt while c.mu is held.
func (c *confirmStore) evictOldestLocked() {
	var oldestToken string
	var oldestTime time.Time
	first := true
	for token, entry := range c.entries {
		if first || entry.expiresAt.Before(oldestTime) {
			oldestToken = token
			oldestTime = entry.expiresAt
			first = false
		}
	}
	delete(c.entries, oldestToken)
}

// multiRoundTripProtocolVersion is the MCP protocol version that replaces
// server-initiated elicitation with SEP-2322 InputRequests/InputResponses.
const multiRoundTripProtocolVersion = "2026-07-28"

// confirmInputRequestID is the SEP-2322 input request key used for action confirmation.
const confirmInputRequestID = "confirm"

// usesMultiRoundTripElicitation reports whether the negotiated MCP protocol
// version requires SEP-2322 InputRequests instead of server-initiated Elicit.
func usesMultiRoundTripElicitation(session *mcp.ServerSession) bool {
	if session == nil {
		return false
	}
	initParams := session.InitializeParams()
	if initParams == nil {
		return false
	}
	return initParams.ProtocolVersion >= multiRoundTripProtocolVersion
}

// evaluateElicitResult inspects an MCP ElicitResult and returns nil when the
// user explicitly accepted with confirm=true, or a denial CallToolResult otherwise.
func evaluateElicitResult(elicitRes *mcp.ElicitResult) (*mcp.CallToolResult, Outcome, string) {
	if elicitRes == nil {
		toolErr := NewToolError(
			CodeConfirmationFailed,
			"The client returned an empty confirmation response.",
			"Retry the call or confirm the action in a client that supports MCP Elicitation.",
		)
		return errorToolResult(toolErr), OutcomeError, toolErr.Code
	}
	if elicitRes.Action == "cancel" {
		toolErr := NewToolError(
			CodeConfirmationCancelled,
			"The action was cancelled by the user.",
			"No changes were made. Call the tool again if you still want to run it.",
		)
		return errorToolResult(toolErr), OutcomeDenied, toolErr.Code
	}
	approved, _ := elicitRes.Content["confirm"].(bool)
	if elicitRes.Action != "accept" || !approved {
		toolErr := NewToolError(
			CodeConfirmationDeclined,
			"The action was declined by the user.",
			"No changes were made. Adjust the request or ask the user before retrying.",
		)
		return errorToolResult(toolErr), OutcomeDenied, toolErr.Code
	}
	return nil, "", ""
}

// supportsFormElicitation reports whether the MCP client session announced
// support for form-based MCP Elicitation.
func supportsFormElicitation(session *mcp.ServerSession) bool {
	if session == nil {
		return false
	}
	initParams := session.InitializeParams()
	if initParams == nil || initParams.Capabilities == nil || initParams.Capabilities.Elicitation == nil {
		return false
	}
	elicit := initParams.Capabilities.Elicitation
	return elicit.Form != nil || elicit.URL == nil
}

// elicitationConfirmSchema is the flat JSON Schema 2020-12 object requested
// when confirming a dangerous action via MCP Elicitation.
var elicitationConfirmSchema = json.RawMessage(`{
	"type": "object",
	"properties": {
		"confirm": {
			"type": "boolean",
			"title": "Confirm action",
			"description": "Set to true to approve executing this dangerous action."
		}
	},
	"required": ["confirm"]
}`)

// formatDetailValue converts a Preview.Details value into its string form.
func formatDetailValue(v any) string {
	if v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	return fmt.Sprint(v)
}

// splitSummaryHeaderAndBlocks separates summary into:
//   - headerLines: confirmation lines outside FormatPreviewBody blocks;
//   - bodyBlocks: exact inner "> ..." lines of each valid FormatPreviewBody block.
//
// Separating blocks from header lines ensures third-party text inside a body
// block (such as "> recipient: x") can never suppress a real Detail.
func splitSummaryHeaderAndBlocks(summary string) (headerLines []string, bodyBlocks []string) {
	if summary == "" {
		return nil, nil
	}
	lines := strings.Split(summary, "\n")
	headerLines = make([]string, 0, len(lines))
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		if strings.HasPrefix(line, "--- BEGIN ") && strings.HasSuffix(line, " ---") {
			rest := strings.TrimSuffix(strings.TrimPrefix(line, "--- BEGIN "), " ---")
			if parenIdx := strings.LastIndex(rest, " ("); parenIdx > 0 {
				endMarker := "--- END " + rest[:parenIdx] + " ---"
				foundEnd := -1
				for j := i + 1; j < len(lines); j++ {
					if lines[j] == endMarker {
						foundEnd = j
						break
					}
				}
				if foundEnd > i {
					if foundEnd > i+1 {
						bodyBlocks = append(bodyBlocks, strings.Join(lines[i+1:foundEnd], "\n"))
					}
					i = foundEnd
					continue
				}
			}
		}
		headerLines = append(headerLines, line)
	}
	return headerLines, bodyBlocks
}

// formatPreviewBodyInner returns the exact inner "> ..." lines that
// FormatPreviewBody produces for rawVal, or "" when rawVal renders empty.
func formatPreviewBodyInner(rawVal string) string {
	rendered := FormatPreviewBody("X", rawVal)
	lines := strings.Split(rendered, "\n")
	if len(lines) <= 2 {
		return ""
	}
	return strings.Join(lines[1:len(lines)-1], "\n")
}

// isLeftKeyBoundary reports whether b can legally precede a "key: val" match
// in a header line so "user_id: 1" never matches "id: 1".
func isLeftKeyBoundary(b byte) bool {
	return b == ' ' || b == '|' || b == '(' || b == '[' || b == ',' || b == ';'
}

// isRightValueBoundary reports whether line[end:] starts at a clean delimiter
// after an unquoted value so "id: 100" never matches "id: 1" and
// "title: Alpha 2" never matches "title: Alpha".
func isRightValueBoundary(line string, end int) bool {
	if end >= len(line) {
		return true
	}
	b := line[end]
	if b == '|' || b == ')' || b == ']' || b == ',' || b == ';' {
		return true
	}
	if b == ' ' && end+1 < len(line) {
		next := line[end+1]
		return next == '|' || next == '('
	}
	return false
}

// matchKeyValueAt reports whether line[idx:] begins with a case-insensitive
// key followed by ": " or "=" and either the exact case-sensitive quotedVal
// or the exact case-sensitive exactVal terminated by a clean boundary.
func matchKeyValueAt(line string, idx int, keys []string, exactVal, quotedVal string) bool {
	for _, k := range keys {
		afterKey := idx + len(k)
		if afterKey >= len(line) || !strings.EqualFold(line[idx:afterKey], k) {
			continue
		}
		var valStart int
		switch {
		case strings.HasPrefix(line[afterKey:], ": "):
			valStart = afterKey + 2
		case line[afterKey] == '=':
			valStart = afterKey + 1
		default:
			continue
		}
		if strings.HasPrefix(line[valStart:], quotedVal) {
			return true
		}
		if strings.HasPrefix(line[valStart:], exactVal) && isRightValueBoundary(line, valStart+len(exactVal)) {
			return true
		}
	}
	return false
}

// containsKeyValueOutsideQuotes scans a single confirmation header line outside
// any double-quoted string for a case-insensitive key paired with an exact
// case-sensitive value (either unquoted or QuotePreviewLabel-quoted).
func containsKeyValueOutsideQuotes(line string, keys []string, exactVal, quotedVal string) bool {
	inQuote := false
	escaped := false
	for i := 0; i < len(line); i++ {
		c := line[i]
		if inQuote {
			if escaped {
				escaped = false
				continue
			}
			if c == '\\' {
				escaped = true
				continue
			}
			if c == '"' {
				inQuote = false
			}
			continue
		}
		if c == '"' {
			inQuote = true
			continue
		}
		if (i == 0 || isLeftKeyBoundary(line[i-1])) && matchKeyValueAt(line, i, keys, exactVal, quotedVal) {
			return true
		}
	}
	return false
}

// minBodyBlockDedupRunes is the minimum character length for a single-line
// detail value to be deduplicated against a FormatPreviewBody block. Shorter
// single-line values (such as "yes" or "x") are always kept in Details so they
// never disappear by matching a short message body.
const minBodyBlockDedupRunes = 80

// eligibleForBodyBlockDedup reports whether rawVal is long enough (>= 80 runes)
// or spans multiple lines to be safely deduplicated against a FormatPreviewBody
// block without risking hiding unrelated short details.
func eligibleForBodyBlockDedup(rawVal string) bool {
	return strings.ContainsAny(rawVal, "\n\r") || utf8.RuneCountInString(rawVal) >= minBodyBlockDedupRunes
}

// detailRepeatedInSummary reports whether summary already displays the exact
// detail value without loss: either via a bounded "key: value" / "key=value"
// on a confirmation header line outside quotes and outside FormatPreviewBody
// blocks (case-insensitive key, exact case-sensitive value, unquoted or
// QuotePreviewLabel-quoted) or as the complete inner content of a
// FormatPreviewBody block in summary (only when the value has more than one
// line or at least 80 characters). When in doubt, it returns false so no detail
// is ever omitted.
func detailRepeatedInSummary(headerLines, bodyBlocks []string, key, rawVal string) bool {
	if len(headerLines) == 0 && len(bodyBlocks) == 0 {
		return false
	}
	safeKey := strings.ToLower(SanitizePreviewLine(key, 0))
	exactVal := sanitizeSingleLinePreserveFull(rawVal)
	if safeKey == "" || exactVal == "" {
		return false
	}
	quotedVal := QuotePreviewLabel(rawVal)
	keys := []string{safeKey}
	if spacedKey := strings.ReplaceAll(safeKey, "_", " "); spacedKey != safeKey {
		keys = append(keys, spacedKey)
	}
	for _, line := range headerLines {
		if containsKeyValueOutsideQuotes(line, keys, exactVal, quotedVal) {
			return true
		}
	}
	if len(bodyBlocks) > 0 && eligibleForBodyBlockDedup(rawVal) {
		if expectedInner := formatPreviewBodyInner(rawVal); expectedInner != "" && slices.Contains(bodyBlocks, expectedInner) {
			return true
		}
	}
	return false
}

// previewTooLargeError returns a structured CodePreviewTooLarge ToolError when
// a confirmation message exceeds MaxConfirmationMessageBytes.
func previewTooLargeError(size int) *ToolError {
	return NewToolError(
		CodePreviewTooLarge,
		fmt.Sprintf("The confirmation preview is %d bytes, exceeding the %d-byte maximum, so nothing was executed.", size, MaxConfirmationMessageBytes),
		"Split the operation into smaller batches or shorter payloads so the full preview can be reviewed before confirmation.",
	)
}

// formatConfirmationMessage renders the full confirmation message shown in MCP
// Elicitation and in fallback prompt_summary: the entire sanitized Summary
// (preserving intentional line breaks) followed by every non-duplicated Detail
// formatted as "key: value" on its own line, with no truncation. If the message
// exceeds MaxConfirmationMessageBytes, it returns CodePreviewTooLarge instead
// of truncating.
func formatConfirmationMessage(preview Preview) (string, *ToolError) {
	summary := sanitizePreviewSummary(preview.Summary)
	headerLines, bodyBlocks := splitSummaryHeaderAndBlocks(summary)

	lines := make([]string, 0, 1+len(preview.Details))
	if summary != "" {
		lines = append(lines, summary)
	}
	if len(preview.Details) > 0 {
		keys := make([]string, 0, len(preview.Details))
		for k := range preview.Details {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			rawVal := formatDetailValue(preview.Details[k])
			if detailRepeatedInSummary(headerLines, bodyBlocks, k, rawVal) {
				continue
			}
			lines = append(lines, FormatPreviewField(k, rawVal))
		}
	}
	msg := strings.Join(lines, "\n")
	if len(msg) > MaxConfirmationMessageBytes {
		return "", previewTooLargeError(len(msg))
	}
	return msg, nil
}

// canonicalArgsHash computes a deterministic SHA-256 hex digest of argsMap
// (which must already exclude confirm_token and preserve exact json.Number values).
func canonicalArgsHash(argsMap map[string]any) string {
	canonical, _ := json.Marshal(argsMap)
	sum := sha256.Sum256(canonical)
	return hex.EncodeToString(sum[:])
}

// canonicalPreviewHash computes a deterministic SHA-256 hex digest of p.
// When p.CompareValue is non-empty, only p.CompareValue is hashed; otherwise
// both p.Summary and p.Details are hashed canonically (with sorted map keys).
func canonicalPreviewHash(p Preview) string {
	if p.CompareValue != "" {
		sum := sha256.Sum256([]byte("compare:" + p.CompareValue))
		return hex.EncodeToString(sum[:])
	}
	payload := struct {
		// Summary is the human-readable preview summary.
		Summary string `json:"summary"`
		// Details holds the optional structured preview context.
		Details map[string]any `json:"details,omitempty"`
	}{
		Summary: p.Summary,
		Details: p.Details,
	}
	encoded, err := json.Marshal(payload)
	if err != nil {
		encoded = []byte(fmt.Sprintf("%s|%#v", p.Summary, p.Details))
	}
	sum := sha256.Sum256(append([]byte("full:"), encoded...))
	return hex.EncodeToString(sum[:])
}

// buildPreviewChangedResult builds the error MCP result returned when a
// confirm_token matched the caller and arguments, but the recomputed preview
// differed from the preview originally approved. Nothing is executed, the old
// token is already spent, and a refreshed preview plus fresh token are returned.
func buildPreviewChangedResult(toolName string, preview Preview, promptSummary string, token string, ttl time.Duration) *mcp.CallToolResult {
	payload := map[string]any{
		"code":               CodePreviewChanged,
		"message":            "The preview changed since confirmation was requested, so nothing was executed.",
		"hint":               fmt.Sprintf("Review the updated preview carefully and call %s again with the new confirm_token=%q to proceed.", toolName, token),
		"tool":               toolName,
		"preview":            preview,
		"prompt_summary":     promptSummary,
		"confirm_token":      token,
		"expires_in_seconds": int(ttl.Seconds()),
	}
	encoded, _ := json.Marshal(payload)
	return &mcp.CallToolResult{
		Content:           []mcp.Content{&mcp.TextContent{Text: string(encoded)}},
		StructuredContent: payload,
		IsError:           true,
	}
}

// buildElicitationPreviewChangedResult builds the error MCP result returned
// when the preview changed between the user's approval in single-round-trip
// Elicitation and the pre-execution recheck.
func buildElicitationPreviewChangedResult(toolName string, preview Preview, promptSummary string) *mcp.CallToolResult {
	payload := map[string]any{
		"code":           CodePreviewChanged,
		"message":        "The preview changed after you approved it, so nothing was executed.",
		"hint":           fmt.Sprintf("Review the updated preview and call %s again if you still want to proceed.", toolName),
		"tool":           toolName,
		"preview":        preview,
		"prompt_summary": promptSummary,
	}
	encoded, _ := json.Marshal(payload)
	return &mcp.CallToolResult{
		Content:           []mcp.Content{&mcp.TextContent{Text: string(encoded)}},
		StructuredContent: payload,
		IsError:           true,
	}
}

// injectConfirmTokenSchema adds the optional confirm_token string property to
// an object JSON schema if it is not already defined.
func injectConfirmTokenSchema(raw json.RawMessage) json.RawMessage {
	schema, err := unmarshalObjectUseNumber(raw)
	if err != nil || schema == nil {
		return raw
	}
	props, ok := schema["properties"].(map[string]any)
	if !ok || props == nil {
		props = make(map[string]any)
		schema["properties"] = props
	}
	if _, exists := props[confirmTokenField]; !exists {
		props[confirmTokenField] = map[string]any{
			"type":        "string",
			"description": "Single-use confirmation token returned by the preview step when the client does not support MCP Elicitation.",
		}
	}
	updated, _ := json.Marshal(schema)
	return updated
}

// buildPreviewResult builds the non-error MCP result returned during the
// fallback preview step when a client does not support MCP Elicitation.
func buildPreviewResult(toolName string, preview Preview, promptSummary string, token string, ttl time.Duration) *mcp.CallToolResult {
	payload := map[string]any{
		"status":             "confirmation_required",
		"tool":               toolName,
		"preview":            preview,
		"prompt_summary":     promptSummary,
		"confirm_token":      token,
		"expires_in_seconds": int(ttl.Seconds()),
		"instruction": fmt.Sprintf(
			"Review the preview carefully. To proceed, call %s again with the exact same arguments plus confirm_token=%q before it expires.",
			toolName, token,
		),
	}
	encoded, _ := json.Marshal(payload)
	return &mcp.CallToolResult{
		Content:           []mcp.Content{&mcp.TextContent{Text: string(encoded)}},
		StructuredContent: payload,
	}
}
