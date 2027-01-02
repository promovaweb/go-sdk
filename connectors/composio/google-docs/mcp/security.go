package docsmcp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	docs "github.com/promovaweb/go-sdk/connectors/composio/google-docs"
)

// Limits enforced across read operations and error sanitization.
const (
	// defaultListLimit is the default page size for search and permission lists.
	defaultListLimit = 20
	// maxListLimit is the maximum page size accepted by list tools.
	maxListLimit = 50
	// maxErrorTextLen caps sanitized upstream error messages.
	maxErrorTextLen = 280
)

// reMultiNewline collapses three or more consecutive newlines into two.
var reMultiNewline = regexp.MustCompile(`\n{3,}`)

// reProviderSecret matches common bare API key and OAuth token prefixes that
// may appear in external document text, spreadsheet cells, or upstream errors.
var reProviderSecret = regexp.MustCompile(`\b(?:sk-(?:proj-|live-|test-)?[A-Za-z0-9_\-]{16,}|AIza[0-9A-Za-z_\-]{20,}|ya29\.[0-9A-Za-z_\-.]{16,}|gh[pousr]_[A-Za-z0-9_]{20,}|xox[baprs]-[A-Za-z0-9\-]{10,}|AKIA[0-9A-Z]{16})\b`)

// maskSecrets masks sensitive credentials, tokens, and provider API keys.
func maskSecrets(s string) string {
	if s == "" {
		return ""
	}
	masked := sdkmcp.MaskSensitiveText(s)
	return reProviderSecret.ReplaceAllString(masked, "[REDACTED]")
}

// resolveAccount extracts the optional "account" argument and resolves the
// caller's registered Google Docs account from reg.
func resolveAccount(reg *AccountRegistry, call sdkmcp.ToolCall) (resolvedAccount, error) {
	alias, err := call.String("account")
	if err != nil {
		return resolvedAccount{}, err
	}
	return reg.Resolve(call.Identity.Subject, alias)
}

// verifyConnectedAccountOwnership confirms server-side that
// bc.connectedAccountID belongs to bc.userID and targets the Google Docs
// toolkit. Responses with an empty or mismatched user_id, missing/mismatched
// id, or wrong toolkit slug are rejected.
func verifyConnectedAccountOwnership(ctx context.Context, bc boundClient) error {
	page, _, err := bc.composio.ConnectedAccounts.List(ctx, &composio.ConnectedAccountListOptions{
		UserIDs:             []string{bc.userID},
		ConnectedAccountIDs: []string{bc.connectedAccountID},
		Limit:               1,
	})
	if err != nil {
		return mapReadError(err)
	}
	for _, item := range page.Items {
		if item.ID != bc.connectedAccountID || item.UserID != bc.userID {
			continue
		}
		if item.Toolkit != nil && strings.TrimSpace(item.Toolkit.Slug) != "" && !strings.EqualFold(strings.TrimSpace(item.Toolkit.Slug), docsToolkitSlug) {
			return sdkmcp.NewToolError(
				"forbidden",
				fmt.Sprintf("Connected account %q is not a Google Docs connection.", bc.connectedAccountID),
				"Register a Composio connected account for the googledocs toolkit.",
			)
		}
		return nil
	}
	return sdkmcp.NewToolError(
		"not_found",
		fmt.Sprintf("Connected account %q was not found or ownership could not be verified for this user.", bc.connectedAccountID),
		"Check the registered UserID and ConnectedAccountID for this account.",
	)
}

// resolveAccountAndVerify resolves the caller's Google Docs account and
// verifies server-side ownership of the Composio connected account before any
// Google Docs call.
func resolveAccountAndVerify(ctx context.Context, reg *AccountRegistry, call sdkmcp.ToolCall) (resolvedAccount, error) {
	acc, err := resolveAccount(reg, call)
	if err != nil {
		return resolvedAccount{}, err
	}
	if err := verifyConnectedAccountOwnership(ctx, acc.Client); err != nil {
		return resolvedAccount{}, err
	}
	return acc, nil
}

// resolveBoundedLimit reads an optional integer "limit" parameter bounded
// between 1 and maxListLimit, falling back to defaultListLimit when omitted.
func resolveBoundedLimit(call sdkmcp.ToolCall) (int, error) {
	ptr, err := call.IntPtr("limit")
	if err != nil {
		return 0, err
	}
	if ptr == nil {
		return defaultListLimit, nil
	}
	val := *ptr
	if val < 1 || val > maxListLimit {
		return 0, sdkmcp.NewToolError(
			"invalid_argument",
			fmt.Sprintf("Parameter %q must be between 1 and %d (got %d).", "limit", maxListLimit, val),
			fmt.Sprintf("Pass a limit between 1 and %d.", maxListLimit),
		)
	}
	return val, nil
}

// validateIdentifier rejects empty, whitespace-containing, control-character,
// or path/query-traversal identifiers before they are sent to upstream APIs.
func validateIdentifier(field, raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", sdkmcp.NewToolError(
			"invalid_argument",
			fmt.Sprintf("Parameter %q is required.", field),
			fmt.Sprintf("Provide a valid %s.", field),
		)
	}
	if strings.Contains(trimmed, "..") || strings.ContainsAny(trimmed, "/\\?# \t\r\n") {
		return "", sdkmcp.NewToolError(
			"invalid_argument",
			fmt.Sprintf("Parameter %q contains disallowed characters.", field),
			fmt.Sprintf("Provide a clean %s without spaces, slashes, query markers, or line breaks.", field),
		)
	}
	for _, r := range trimmed {
		if r < 0x20 || r == 0x7f {
			return "", sdkmcp.NewToolError(
				"invalid_argument",
				fmt.Sprintf("Parameter %q contains control characters.", field),
				fmt.Sprintf("Provide a valid %s.", field),
			)
		}
	}
	return trimmed, nil
}

// validateOptionalIdentifier validates an optional identifier when non-empty.
func validateOptionalIdentifier(field, raw string) (string, error) {
	if strings.TrimSpace(raw) == "" {
		return "", nil
	}
	return validateIdentifier(field, raw)
}

// stripInvisibleRunes strips zero-width and bidirectional override runes from s
// and reports how many were removed.
func stripInvisibleRunes(s string) (string, int) {
	var b strings.Builder
	b.Grow(len(s))
	removed := 0
	for _, r := range s {
		switch {
		case r == '\u200B' || r == '\u200C' || r == '\u200D' || r == '\u2060' || r == '\uFEFF':
			removed++
		case (r >= '\u202A' && r <= '\u202E') || (r >= '\u2066' && r <= '\u2069'):
			removed++
		default:
			b.WriteRune(r)
		}
	}
	return b.String(), removed
}

// normalizeMultilineText normalizes line endings and trims excessive blank lines.
func normalizeMultilineText(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		lines[i] = strings.TrimRight(line, " \t")
	}
	joined := strings.Join(lines, "\n")
	joined = reMultiNewline.ReplaceAllString(joined, "\n\n")
	return strings.TrimSpace(joined)
}

// sanitizeExternalText strips invisible Unicode characters, normalizes line
// breaks, and masks sensitive secrets in untrusted external text.
func sanitizeExternalText(raw string) (string, int) {
	if raw == "" {
		return "", 0
	}
	clean, removed := stripInvisibleRunes(raw)
	clean = normalizeMultilineText(clean)
	clean = maskSecrets(clean)
	return clean, removed
}

// untrustedField sanitizes value, masks secrets, and wraps it with
// sdkmcp.Untrusted when non-empty.
func untrustedField(source, value string) (*sdkmcp.UntrustedText, int) {
	clean, removed := sanitizeExternalText(value)
	if strings.TrimSpace(clean) == "" {
		return nil, removed
	}
	u := sdkmcp.Untrusted(source, clean)
	return &u, removed
}

// sanitizeErrorText masks sensitive tokens and caps length for error messages.
func sanitizeErrorText(s string) string {
	if s == "" {
		return ""
	}
	masked := maskSecrets(s)
	if len(masked) > maxErrorTextLen {
		return masked[:maxErrorTextLen] + "..."
	}
	return masked
}

// mapReadError translates Google Docs and Composio SDK errors from read
// operations into safe ToolErrors without leaking secrets.
func mapReadError(err error) error {
	if err == nil {
		return nil
	}
	var toolErr *sdkmcp.ToolError
	if errors.As(err, &toolErr) {
		return toolErr
	}
	var provErr *docs.ProviderError
	if errors.As(err, &provErr) {
		switch provErr.Status {
		case http.StatusNotFound:
			return sdkmcp.NewToolError(
				"not_found",
				"The requested Google Docs resource was not found.",
				"Verify the identifier using gdocs_search_documents.",
			)
		case http.StatusForbidden:
			return sdkmcp.NewToolError(
				"forbidden",
				"The connected Google Docs account does not have permission for this resource.",
				"Check the Google Docs and Drive OAuth scopes and file sharing permissions.",
			)
		case http.StatusTooManyRequests:
			return &sdkmcp.ToolError{
				Code:      "rate_limited",
				Message:   "Google Docs API rate limit reached.",
				Hint:      "Wait briefly and try again.",
				Retryable: true,
			}
		default:
			if provErr.Status >= 500 {
				return &sdkmcp.ToolError{
					Code:      "upstream_unavailable",
					Message:   fmt.Sprintf("Google Docs API returned HTTP %d.", provErr.Status),
					Hint:      "Retry after a short delay.",
					Retryable: true,
				}
			}
			return sdkmcp.UpstreamRejectionError(provErr.Status, provErr.Code, sanitizeErrorText(provErr.Message))
		}
	}
	var execErr *composio.ToolExecutionError
	if errors.As(err, &execErr) {
		return sdkmcp.NewToolError(
			"upstream_rejected",
			fmt.Sprintf("Google Docs tool execution failed: %s", sanitizeErrorText(execErr.Message)),
			"Verify the request parameters and Google Docs connection status.",
		)
	}
	var apiErr *composio.APIError
	if errors.As(err, &apiErr) {
		switch apiErr.StatusCode {
		case http.StatusUnauthorized:
			return sdkmcp.NewToolError(
				"unauthorized",
				"Composio rejected the API key for this account.",
				"Check the registered COMPOSIO_API_KEY and retry.",
			)
		case http.StatusForbidden:
			return sdkmcp.NewToolError(
				"forbidden",
				"This Composio API key does not have permission for the requested resource.",
				"Verify the project permissions for this account.",
			)
		case http.StatusNotFound:
			return sdkmcp.NewToolError(
				"not_found",
				"The requested resource was not found.",
				"Verify the account and resource identifiers.",
			)
		case http.StatusTooManyRequests:
			return &sdkmcp.ToolError{
				Code:      "rate_limited",
				Message:   "Composio rate limit reached.",
				Hint:      "Wait briefly and try again.",
				Retryable: true,
			}
		default:
			if apiErr.StatusCode >= 500 {
				return &sdkmcp.ToolError{
					Code:      "upstream_unavailable",
					Message:   fmt.Sprintf("Composio returned HTTP %d.", apiErr.StatusCode),
					Hint:      "Retry after a short delay.",
					Retryable: true,
				}
			}
			return sdkmcp.UpstreamRejectionError(apiErr.StatusCode, apiErr.Code, sanitizeErrorText(apiErr.Message))
		}
	}
	return &sdkmcp.ToolError{
		Code:      "upstream_error",
		Message:   "Failed to reach Google Docs through Composio.",
		Hint:      "Check network connectivity and retry.",
		Retryable: true,
	}
}

// mapWriteError translates Google Docs and Composio SDK errors from write,
// overwrite, or delete operations into either uncertain_outcome (network,
// timeout, 5xx, unreadable write response) or a sanitized 4xx/execution
// rejection without leaking secrets. Uncertain outcomes are never retryable.
func mapWriteError(err error, checkTool string) error {
	if err == nil {
		return nil
	}
	var toolErr *sdkmcp.ToolError
	if errors.As(err, &toolErr) {
		return toolErr
	}
	hint := fmt.Sprintf("Inspect the current document state with %s before retrying; do not repeat blindly.", checkTool)
	if errors.Is(err, composio.ErrWriteResponseUnreadable) {
		return &sdkmcp.ToolError{
			Code:      "uncertain_outcome",
			Message:   "The operation completed without a confirmable response; it may already have taken effect.",
			Hint:      hint,
			Retryable: false,
		}
	}
	var provErr *docs.ProviderError
	if errors.As(err, &provErr) {
		if provErr.Status >= 500 || provErr.Status == 0 {
			return &sdkmcp.ToolError{
				Code:      "uncertain_outcome",
				Message:   fmt.Sprintf("Google Docs returned an indeterminate failure (status %d); the action may already have taken effect.", provErr.Status),
				Hint:      hint,
				Retryable: false,
			}
		}
		return sdkmcp.UpstreamRejectionError(provErr.Status, provErr.Code, sanitizeErrorText(provErr.Message))
	}
	var execErr *composio.ToolExecutionError
	if errors.As(err, &execErr) {
		return sdkmcp.NewToolError(
			"upstream_rejected",
			fmt.Sprintf("Google Docs tool execution failed: %s", sanitizeErrorText(execErr.Message)),
			hint,
		)
	}
	statusCode := 0
	var apiErr *composio.APIError
	if errors.As(err, &apiErr) {
		statusCode = apiErr.StatusCode
	}
	if uncertain := sdkmcp.UncertainOutcomeError(err, statusCode, hint); uncertain != nil {
		return uncertain
	}
	return sdkmcp.UpstreamRejectionError(apiErr.StatusCode, apiErr.Code, sanitizeErrorText(apiErr.Message))
}

// formatAccountDisplay formats the account alias and optional non-empty label
// safely for confirmation previews.
func formatAccountDisplay(acc resolvedAccount) string {
	alias := sdkmcp.QuotePreviewLabel(acc.Alias)
	if strings.TrimSpace(acc.Label) == "" {
		return alias
	}
	return fmt.Sprintf("%s (%s)", alias, sdkmcp.QuotePreviewLabel(acc.Label))
}

// sharingStatus represents whether a Google Document's Drive sharing status
// is confirmed shared, confirmed private, or unknown (read failed or omitted).
type sharingStatus string

const (
	// sharingUnknown indicates Drive sharing metadata could not be read or lacked the shared field.
	sharingUnknown sharingStatus = "unknown"
	// sharingPrivate indicates Drive metadata explicitly reported shared=false.
	sharingPrivate sharingStatus = "not_shared"
	// sharingShared indicates Drive metadata explicitly reported shared=true.
	sharingShared sharingStatus = "shared"
)

// previewDocContext holds verified current document state, owners, sharing
// status, tabs, headers, and footers used to build accurate before/after
// confirmation previews.
type previewDocContext struct {
	// DocumentID is the verified Google Document ID.
	DocumentID string
	// Title is the sanitized current document title.
	Title string
	// RevisionID is the current revision ID when reported.
	RevisionID string
	// BodyText is the sanitized current plain text of the first tab (or legacy root body).
	BodyText string
	// BodyContent holds the raw StructuralElements of the first tab (or legacy root body).
	BodyContent []json.RawMessage
	// Owners lists formatted owner names (and emails when available).
	Owners []string
	// Shared reports the verified Drive sharing status (shared, not_shared, or unknown).
	Shared sharingStatus
	// Tabs holds summary info for all tabs (recursively flattened) present in the document.
	Tabs []previewTabInfo
	// Headers maps header IDs of the first tab (or legacy root) to their sanitized plain text.
	Headers map[string]string
	// Footers maps footer IDs of the first tab (or legacy root) to their sanitized plain text.
	Footers map[string]string
	// Footnotes maps footnote IDs of the first tab (or legacy root) to their sanitized plain text.
	Footnotes map[string]string
	// Segments maps header, footer, and footnote IDs of the first tab (or legacy root) to their raw StructuralElements.
	Segments map[string]previewSegmentContent
}

// previewTabInfo holds verified metadata for one tab in a Google Document.
type previewTabInfo struct {
	// TabID is the tab identifier.
	TabID string
	// Title is the sanitized tab title.
	Title string
	// BodyText is the sanitized tab body text.
	BodyText string
	// BodyContent holds the raw StructuralElements of this tab's body.
	BodyContent []json.RawMessage
	// Headers maps header IDs inside this tab to their sanitized plain text.
	Headers map[string]string
	// Footers maps footer IDs inside this tab to their sanitized plain text.
	Footers map[string]string
	// Footnotes maps footnote IDs inside this tab to their sanitized plain text.
	Footnotes map[string]string
	// Segments maps header, footer, and footnote IDs inside this tab.
	Segments map[string]previewSegmentContent
	// ChildTabTitles lists sanitized titles of nested child tabs that would also be affected.
	ChildTabTitles []string
}

// extractSegmentMap extracts a map of segment ID -> sanitized plain text from
// Google Docs "headers" or "footers" JSON objects.
func extractSegmentMap(objs []map[string]json.RawMessage, field string) map[string]string {
	out := make(map[string]string)
	for _, obj := range objs {
		rawMap, ok := obj[field]
		if !ok {
			continue
		}
		segMap := decodeJSONObject(rawMap)
		if segMap == nil {
			continue
		}
		for segID, segRaw := range segMap {
			segObj := decodeJSONObject(segRaw)
			if segObj == nil {
				continue
			}
			text, _ := sanitizeExternalText(extractDocumentBodyText(segRaw))
			out[segID] = text
		}
		if len(out) > 0 {
			return out
		}
	}
	return out
}

// extractChildTabTitles recursively collects sanitized titles of nested childTabs.
func extractChildTabTitles(tabObj map[string]json.RawMessage) []string {
	rawChildren, ok := firstJSONArray([]map[string]json.RawMessage{tabObj}, "childTabs")
	if !ok {
		return nil
	}
	var titles []string
	for _, rawChild := range rawChildren {
		childObj := decodeJSONObject(rawChild)
		if childObj == nil {
			continue
		}
		if propsRaw, ok := childObj["tabProperties"]; ok {
			if props := decodeJSONObject(propsRaw); props != nil {
				title, _ := sanitizeExternalText(firstJSONString([]map[string]json.RawMessage{props}, "title"))
				tabID := firstJSONString([]map[string]json.RawMessage{props}, "tabId", "tab_id")
				if title != "" {
					titles = append(titles, fmt.Sprintf("%s (%s)", title, tabID))
				} else if tabID != "" {
					titles = append(titles, tabID)
				}
			}
		}
		titles = append(titles, extractChildTabTitles(childObj)...)
	}
	return titles
}

// fetchDocumentContextForPreview loads the current document (verifying its ID)
// and best-effort Drive owner names and sharing status so previews always
// display current state, people by name, and shared-document warnings.
func fetchDocumentContextForPreview(ctx context.Context, cli *docs.Client, docID string) (previewDocContext, error) {
	includeTabs := true
	res, _, err := cli.GetDocument(ctx, docs.GetDocumentParams{
		ID:                 docID,
		IncludeTabsContent: &includeTabs,
	})
	if err != nil {
		return previewDocContext{}, mapReadError(err)
	}
	objs := responseObjects(res.Data)
	if len(objs) == 0 {
		return previewDocContext{}, sdkmcp.NewToolError(
			"not_found",
			fmt.Sprintf("Document %q returned an unrecognized payload.", docID),
			"Verify document_id using gdocs_search_documents.",
		)
	}
	returnedID := firstJSONString(objs, "documentId", "document_id", "id")
	if err := verifyReturnedID("document", docID, returnedID, "Verify document_id using gdocs_search_documents."); err != nil {
		return previewDocContext{}, err
	}

	title, _ := sanitizeExternalText(firstJSONString(objs, "title", "name"))
	rawTabs, _ := firstJSONArray(objs, "tabs")
	tabs := parsePreviewTabs(rawTabs)

	var (
		bodyText    string
		bodyContent []json.RawMessage
		headers     map[string]string
		footers     map[string]string
		footnotes   map[string]string
		segments    map[string]previewSegmentContent
	)
	// Per Google Docs documents.get(includeTabsContent=true), content is placed
	// exclusively in Document.tabs while legacy root fields remain empty; single-tab
	// requests without tab_id act on the first tab (tabs[0]).
	if len(tabs) > 0 {
		first := tabs[0]
		bodyText = first.BodyText
		bodyContent = first.BodyContent
		headers = first.Headers
		footers = first.Footers
		footnotes = first.Footnotes
		segments = first.Segments
	} else {
		for _, obj := range objs {
			if bodyRaw, ok := obj["body"]; ok {
				if bodyContent == nil {
					bodyContent = extractRawContentArray(bodyRaw)
				}
				if rawText := extractDocumentBodyText(bodyRaw); rawText != "" {
					bodyText, _ = sanitizeExternalText(rawText)
					break
				}
			}
		}
		headers = extractSegmentMap(objs, "headers")
		footers = extractSegmentMap(objs, "footers")
		footnotes = extractSegmentMap(objs, "footnotes")
		segments = extractSegmentContents(objs)
	}

	owners, shared := fetchDocumentSharingBestEffort(ctx, cli, docID)

	return previewDocContext{
		DocumentID:  returnedID,
		Title:       title,
		RevisionID:  firstJSONString(objs, "revisionId", "revision_id"),
		BodyText:    bodyText,
		BodyContent: bodyContent,
		Owners:      owners,
		Shared:      shared,
		Tabs:        tabs,
		Headers:     headers,
		Footers:     footers,
		Footnotes:   footnotes,
		Segments:    segments,
	}, nil
}

// parsePreviewTabs recursively parses top-level and nested childTabs into a
// flat slice of previewTabInfo entries.
func parsePreviewTabs(rawTabs []json.RawMessage) []previewTabInfo {
	tabs := make([]previewTabInfo, 0, len(rawTabs))
	for _, rawTab := range rawTabs {
		tabObj := decodeJSONObject(rawTab)
		if tabObj == nil {
			continue
		}
		var info previewTabInfo
		if propsRaw, ok := tabObj["tabProperties"]; ok {
			if props := decodeJSONObject(propsRaw); props != nil {
				pObjs := []map[string]json.RawMessage{props}
				info.TabID = firstJSONString(pObjs, "tabId", "tab_id")
				info.Title, _ = sanitizeExternalText(firstJSONString(pObjs, "title"))
			}
		}
		if docTabRaw, ok := tabObj["documentTab"]; ok {
			if docTab := decodeJSONObject(docTabRaw); docTab != nil {
				dtObjs := []map[string]json.RawMessage{docTab}
				if bodyRaw, ok := docTab["body"]; ok {
					info.BodyContent = extractRawContentArray(bodyRaw)
					info.BodyText, _ = sanitizeExternalText(extractDocumentBodyText(bodyRaw))
				}
				info.Headers = extractSegmentMap(dtObjs, "headers")
				info.Footers = extractSegmentMap(dtObjs, "footers")
				info.Footnotes = extractSegmentMap(dtObjs, "footnotes")
				info.Segments = extractSegmentContents(dtObjs)
			}
		}
		info.ChildTabTitles = extractChildTabTitles(tabObj)
		tabs = append(tabs, info)
		if rawChildren, ok := firstJSONArray([]map[string]json.RawMessage{tabObj}, "childTabs"); ok {
			tabs = append(tabs, parsePreviewTabs(rawChildren)...)
		}
	}
	return tabs
}

// fetchDocumentSharingBestEffort fetches Drive file owners by name (and email)
// and whether the document is shared for confirmation previews. If the read
// fails or omits the shared field, it returns sharingUnknown (never private).
func fetchDocumentSharingBestEffort(ctx context.Context, cli *docs.Client, fileID string) ([]string, sharingStatus) {
	res, _, err := cli.GetDriveFileMetadata(ctx, docs.GetDriveFileMetadataParams{
		FileID: fileID,
		Fields: "id,shared,owners(displayName,emailAddress)",
	})
	if err != nil {
		return []string{}, sharingUnknown
	}
	objs := responseObjects(res.Data)
	if len(objs) == 0 {
		return []string{}, sharingUnknown
	}
	if returnedID := firstJSONString(objs, "id", "fileId", "file_id"); returnedID != "" && returnedID != fileID {
		return []string{}, sharingUnknown
	}
	sharedPtr := firstJSONBoolPtr(objs, "shared")
	status := sharingUnknown
	if sharedPtr != nil {
		if *sharedPtr {
			status = sharingShared
		} else {
			status = sharingPrivate
		}
	}
	rawOwners, ok := firstJSONArray(objs, "owners")
	if !ok {
		return []string{}, status
	}
	owners := make([]string, 0, len(rawOwners))
	for _, rawOwner := range rawOwners {
		oObj := decodeJSONObject(rawOwner)
		if oObj == nil {
			continue
		}
		oObjs := []map[string]json.RawMessage{oObj}
		name, _ := sanitizeExternalText(firstJSONString(oObjs, "displayName", "display_name", "name"))
		email, _ := sanitizeExternalText(firstJSONString(oObjs, "emailAddress", "email_address", "email"))
		switch {
		case name != "" && email != "":
			owners = append(owners, fmt.Sprintf("%s <%s>", name, email))
		case name != "":
			owners = append(owners, name)
		case email != "":
			owners = append(owners, email)
		}
	}
	return owners, status
}

// formatSharedWarning returns a prominent warning line when a document is
// shared with external collaborators or when its sharing status is unknown.
func formatSharedWarning(status sharingStatus) string {
	switch status {
	case sharingShared:
		return "\nWARNING: This document is shared with other people; changes will be visible to collaborators."
	case sharingPrivate:
		return ""
	default:
		return "\nWARNING: Sharing status is UNKNOWN (could not read Google Drive permissions); this document may be shared with external people."
	}
}

// verifyWriteReturnedID checks that a write/delete response returned the
// expected document ID; if empty or mismatched, returns uncertain_outcome so
// the caller inspects before retrying.
func verifyWriteReturnedID(raw json.RawMessage, expectedID, checkTool string) error {
	objs := responseObjects(raw)
	returnedID := firstJSONString(objs, "documentId", "document_id", "id")
	if returnedID == "" || returnedID != expectedID {
		return &sdkmcp.ToolError{
			Code:      "uncertain_outcome",
			Message:   fmt.Sprintf("Google Docs returned document ID %q instead of expected %q; the operation may already have taken effect.", returnedID, expectedID),
			Hint:      fmt.Sprintf("Inspect the current document state with %s before retrying; do not repeat blindly.", checkTool),
			Retryable: false,
		}
	}
	return nil
}

// resolveTabLabelForPreview validates tabID (when non-empty) against docCtx.Tabs
// and returns a human-readable label with the tab's title and ID.
func resolveTabLabelForPreview(docCtx previewDocContext, tabID string) (string, error) {
	if strings.TrimSpace(tabID) == "" {
		return "(default)", nil
	}
	tb, found := findPreviewTab(docCtx.Tabs, tabID)
	if !found {
		return "", sdkmcp.NewToolError(
			"not_found",
			fmt.Sprintf("Tab %q was not found in document %q.", tabID, docCtx.DocumentID),
			"Inspect available tabs with gdocs_get_document.",
		)
	}
	if tb.Title != "" {
		return fmt.Sprintf("%s (%s)", sdkmcp.QuotePreviewLabel(tb.Title), sdkmcp.QuotePreviewLabel(tabID)), nil
	}
	return sdkmcp.QuotePreviewLabel(tabID), nil
}

// formatOwnersPreview joins owner names for preview display, or returns
// "(unknown)" when Drive metadata did not report owners.
func formatOwnersPreview(owners []string) string {
	if len(owners) == 0 {
		return "(unknown)"
	}
	quoted := make([]string, 0, len(owners))
	for _, o := range owners {
		quoted = append(quoted, sdkmcp.QuotePreviewLabel(o))
	}
	return strings.Join(quoted, ", ")
}

// fetchEndIndexForPreview fetches and verifies the current document end index.
func fetchEndIndexForPreview(ctx context.Context, cli *docs.Client, docID, tabID, segmentID string) (int64, error) {
	res, _, err := cli.GetDocumentEndIndex(ctx, docs.GetDocumentEndIndexParams{
		DocumentID: docID,
		TabID:      tabID,
		SegmentID:  segmentID,
	})
	if err != nil {
		return 0, mapReadError(err)
	}
	objs := responseObjects(res.Data)
	if len(objs) == 0 {
		return 0, sdkmcp.NewToolError(
			"not_found",
			fmt.Sprintf("Document %q returned an unrecognized end index payload.", docID),
			"Verify document_id using gdocs_search_documents.",
		)
	}
	returnedID := firstJSONString(objs, "documentId", "document_id", "id")
	if err := verifyReturnedID("document", docID, returnedID, "Verify document_id using gdocs_search_documents."); err != nil {
		return 0, err
	}
	idx := firstJSONInt64Ptr(objs, "end_index", "endIndex", "index")
	if idx == nil {
		return 0, sdkmcp.NewToolError(
			"upstream_error",
			fmt.Sprintf("Document %q response omitted end_index.", docID),
			"Retry or inspect the document with gdocs_get_document.",
		)
	}
	return *idx, nil
}

// mustSchema marshals a JSON Schema map into json.RawMessage.
func mustSchema(schema map[string]any) json.RawMessage {
	b, err := json.Marshal(schema)
	if err != nil {
		panic(fmt.Sprintf("docsmcp: invalid tool input schema: %v", err))
	}
	return b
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

// decodeJSONObject unmarshals a JSON object (including JSON-encoded object
// strings) into a map[string]json.RawMessage.
func decodeJSONObject(raw json.RawMessage) map[string]json.RawMessage {
	unwrapped := unwrapToolData(raw)
	if len(unwrapped) == 0 || bytes.Equal(unwrapped, []byte("null")) {
		return nil
	}
	var m map[string]json.RawMessage
	if json.Unmarshal(unwrapped, &m) != nil {
		return nil
	}
	return m
}

// responseObjects unwraps raw JSON into the top-level object and any common
// nested envelope objects ("response_data", "data", "document", "file",
// "result") so tools tolerate shape variations from Composio.
func responseObjects(raw json.RawMessage) []map[string]json.RawMessage {
	root := decodeJSONObject(raw)
	if len(root) == 0 {
		return nil
	}
	objs := []map[string]json.RawMessage{root}
	for _, key := range []string{"response_data", "data", "document", "file", "result"} {
		childRaw, ok := root[key]
		if !ok {
			continue
		}
		if child := decodeJSONObject(childRaw); len(child) > 0 {
			objs = append(objs, child)
		}
	}
	return objs
}

// firstJSONString returns the first non-empty trimmed string value among keys
// across objs.
func firstJSONString(objs []map[string]json.RawMessage, keys ...string) string {
	for _, obj := range objs {
		for _, k := range keys {
			raw, ok := obj[k]
			if !ok {
				continue
			}
			var s string
			if json.Unmarshal(raw, &s) == nil && strings.TrimSpace(s) != "" {
				return strings.TrimSpace(s)
			}
		}
	}
	return ""
}

// firstJSONRawString returns the first string value (including empty string)
// found under keys across objs, plus whether any key matched.
func firstJSONRawString(objs []map[string]json.RawMessage, keys ...string) (string, bool) {
	for _, obj := range objs {
		for _, k := range keys {
			raw, ok := obj[k]
			if !ok {
				continue
			}
			var s string
			if json.Unmarshal(raw, &s) == nil {
				return s, true
			}
		}
	}
	return "", false
}

// firstJSONInt64Ptr returns a pointer to the first integer value found under
// keys across objs, or nil when absent/unparseable (never defaulting unknown
// totals to zero).
func firstJSONInt64Ptr(objs []map[string]json.RawMessage, keys ...string) *int64 {
	for _, obj := range objs {
		for _, k := range keys {
			raw, ok := obj[k]
			if !ok {
				continue
			}
			trimmed := bytes.TrimSpace(raw)
			if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
				continue
			}
			var n int64
			if json.Unmarshal(trimmed, &n) == nil {
				return &n
			}
			var s string
			if json.Unmarshal(trimmed, &s) == nil {
				if parsed, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64); err == nil {
					return &parsed
				}
			}
		}
	}
	return nil
}

// firstJSONBoolPtr returns a pointer to the first boolean value found under
// keys across objs, or nil when absent.
func firstJSONBoolPtr(objs []map[string]json.RawMessage, keys ...string) *bool {
	for _, obj := range objs {
		for _, k := range keys {
			raw, ok := obj[k]
			if !ok {
				continue
			}
			var b bool
			if json.Unmarshal(raw, &b) == nil {
				return &b
			}
		}
	}
	return nil
}

// firstJSONArray returns the first JSON array found under keys across objs,
// plus whether any key matched as a JSON array.
func firstJSONArray(objs []map[string]json.RawMessage, keys ...string) ([]json.RawMessage, bool) {
	for _, obj := range objs {
		for _, k := range keys {
			raw, ok := obj[k]
			if !ok {
				continue
			}
			unwrapped := unwrapToolData(raw)
			if len(unwrapped) == 0 || unwrapped[0] != '[' {
				continue
			}
			var list []json.RawMessage
			if json.Unmarshal(unwrapped, &list) == nil {
				return list, true
			}
		}
	}
	return nil, false
}

// verifyReturnedID checks that returnedID is non-empty and equals expectedID,
// returning a not_found ToolError otherwise.
func verifyReturnedID(resource, expectedID, returnedID, hint string) error {
	if strings.TrimSpace(returnedID) == "" {
		return sdkmcp.NewToolError(
			"not_found",
			fmt.Sprintf("Google Docs returned an empty %s ID instead of requested %q.", resource, expectedID),
			hint,
		)
	}
	if returnedID != expectedID {
		return sdkmcp.NewToolError(
			"not_found",
			fmt.Sprintf("Google Docs returned %s ID %q instead of requested %q.", resource, returnedID, expectedID),
			hint,
		)
	}
	return nil
}

// computeListComplete reports whether a paginated list response contains the
// entire result set. It is true only when starting from the first page (empty
// requestedPageToken), no nextPageToken is returned, neither hasMore nor
// incompleteSearch is true, and when an explicit total is known, itemCount is
// at least *total.
func computeListComplete(requestedPageToken, nextPageToken string, hasMore, incompleteSearch *bool, total *int64, itemCount int) bool {
	if strings.TrimSpace(requestedPageToken) != "" {
		return false
	}
	if strings.TrimSpace(nextPageToken) != "" {
		return false
	}
	if hasMore != nil && *hasMore {
		return false
	}
	if incompleteSearch != nil && *incompleteSearch {
		return false
	}
	if total != nil && int64(itemCount) < *total {
		return false
	}
	return true
}

// extractDocumentBodyText traverses a Google Docs structured body JSON object
// and concatenates plain text runs without fetching any remote links or images.
func extractDocumentBodyText(raw json.RawMessage) string {
	bodyObj := decodeJSONObject(raw)
	if bodyObj == nil {
		return ""
	}
	contentRaw, ok := bodyObj["content"]
	if !ok {
		return ""
	}
	var elements []json.RawMessage
	if json.Unmarshal(contentRaw, &elements) != nil {
		return ""
	}
	var b strings.Builder
	for _, elemRaw := range elements {
		elem := decodeJSONObject(elemRaw)
		if elem == nil {
			continue
		}
		if paraRaw, ok := elem["paragraph"]; ok {
			para := decodeJSONObject(paraRaw)
			if para == nil {
				continue
			}
			var pElems []json.RawMessage
			if json.Unmarshal(para["elements"], &pElems) == nil {
				for _, peRaw := range pElems {
					pe := decodeJSONObject(peRaw)
					if pe == nil {
						continue
					}
					if trRaw, ok := pe["textRun"]; ok {
						tr := decodeJSONObject(trRaw)
						if tr != nil {
							var content string
							if json.Unmarshal(tr["content"], &content) == nil {
								b.WriteString(content)
							}
						}
					}
				}
			}
		}
	}
	return b.String()
}
