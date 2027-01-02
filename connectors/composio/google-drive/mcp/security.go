package drivemcp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/mail"
	"strconv"
	"strings"

	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	drive "github.com/promovaweb/go-sdk/connectors/composio/google-drive"
)

const (
	// defaultListLimit is the default page size for Google Drive list tools.
	defaultListLimit = 20
	// maxListLimit is the maximum page size accepted by list tools.
	maxListLimit = 50
	// maxErrorTextLen caps sanitized upstream error messages.
	maxErrorTextLen = 280
)

// mustSchema marshals a JSON Schema map into json.RawMessage.
func mustSchema(schema map[string]any) json.RawMessage {
	raw, _ := json.Marshal(schema)
	return raw
}

// resolveAccount extracts the optional "account" argument and resolves the
// caller's registered Google Drive account from reg.
func resolveAccount(reg *AccountRegistry, call sdkmcp.ToolCall) (resolvedAccount, error) {
	alias, err := call.String("account")
	if err != nil {
		return resolvedAccount{}, err
	}
	return reg.Resolve(call.Identity.Subject, alias)
}

// verifyConnectedAccountOwnership confirms server-side that bc.connectedAccountID
// belongs to bc.userID, targets the Google Drive toolkit, and is active when
// status is reported. Responses without an explicit matching user_id are rejected.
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
		if strings.TrimSpace(item.ID) == "" || item.ID != bc.connectedAccountID {
			continue
		}
		if strings.TrimSpace(item.UserID) == "" || item.UserID != bc.userID {
			continue
		}
		if item.Toolkit != nil && strings.TrimSpace(item.Toolkit.Slug) != "" && !strings.EqualFold(strings.TrimSpace(item.Toolkit.Slug), googleDriveToolkitSlug) {
			return sdkmcp.NewToolError(
				sdkmcp.CodePermissionDenied,
				fmt.Sprintf("Connected account %q is not a Google Drive connection.", bc.connectedAccountID),
				"Register a Composio connected account for the googledrive toolkit.",
			)
		}
		if st := strings.TrimSpace(item.Status); st != "" && !strings.EqualFold(st, "ACTIVE") {
			return sdkmcp.NewToolError(
				sdkmcp.CodePermissionDenied,
				fmt.Sprintf("Connected account %q is not active (status=%q).", bc.connectedAccountID, sdkmcp.SanitizePreviewLine(st, 32)),
				"Reconnect or activate the Google Drive account in Composio before retrying.",
			)
		}
		return nil
	}
	return sdkmcp.NewToolError(
		sdkmcp.CodeNotFound,
		fmt.Sprintf("Connected account %q was not found or ownership could not be verified for this user.", bc.connectedAccountID),
		"Check the registered UserID and ConnectedAccountID for this account.",
	)
}

// resolveAccountAndVerify resolves the caller's Google Drive account and
// verifies server-side ownership of the Composio connected account.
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
func resolveBoundedLimit(call sdkmcp.ToolCall) (int64, error) {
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
			sdkmcp.CodeInvalidArguments,
			fmt.Sprintf("Parameter \"limit\" must be between 1 and %d (got %d).", maxListLimit, val),
			fmt.Sprintf("Pass a limit between 1 and %d.", maxListLimit),
		)
	}
	return int64(val), nil
}

// validateIdentifier rejects empty IDs or IDs containing path traversal,
// URL separators, whitespace, or control characters before any upstream call.
func validateIdentifier(field, raw string) (string, error) {
	val := strings.TrimSpace(raw)
	if val == "" {
		return "", sdkmcp.NewToolError(
			sdkmcp.CodeInvalidArguments,
			fmt.Sprintf("Parameter %q is required.", field),
			fmt.Sprintf("Provide a valid non-empty %s.", field),
		)
	}
	if strings.Contains(val, "..") || strings.ContainsAny(val, "/\\?# \t\r\n") {
		return "", sdkmcp.NewToolError(
			sdkmcp.CodeInvalidArguments,
			fmt.Sprintf("Parameter %q contains invalid path or whitespace characters.", field),
			fmt.Sprintf("Provide a plain Google Drive %s without slashes, spaces, or path traversal.", field),
		)
	}
	for _, r := range val {
		if r < 0x20 || r == 0x7f {
			return "", sdkmcp.NewToolError(
				sdkmcp.CodeInvalidArguments,
				fmt.Sprintf("Parameter %q contains control characters.", field),
				fmt.Sprintf("Provide a clean %s identifier.", field),
			)
		}
	}
	return val, nil
}

// verifyReturnedID confirms that the upstream response returned a non-empty
// identifier matching requestedID; empty or mismatched IDs are rejected.
func verifyReturnedID(resource, requestedID, returnedID string) error {
	got := strings.TrimSpace(returnedID)
	if got == "" || got != requestedID {
		return sdkmcp.NewToolError(
			sdkmcp.CodeUpstreamError,
			fmt.Sprintf("Upstream returned an empty or mismatched %s ID (requested %q, got %q).", resource, requestedID, sdkmcp.SanitizePreviewLine(got, 64)),
			fmt.Sprintf("Verify the %s ID and account before retrying.", resource),
		)
	}
	return nil
}

// untrustedMasked masks secrets in raw text and wraps it in sdkmcp.UntrustedText.
func untrustedMasked(source, raw string) sdkmcp.UntrustedText {
	return sdkmcp.Untrusted(source, sdkmcp.MaskSensitiveText(raw))
}

// maskEmail masks an email address for listing output, returning empty when blank.
func maskEmail(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	at := strings.IndexByte(trimmed, '@')
	if at <= 0 || at == len(trimmed)-1 {
		return "***"
	}
	local := []rune(trimmed[:at])
	return string(local[0]) + "***" + trimmed[at:]
}

// decodeJSONObject decodes raw JSON (either a JSON object or a JSON-encoded
// string containing an object) using UseNumber so integers never pass through float64.
func decodeJSONObject(raw json.RawMessage) map[string]any {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return map[string]any{}
	}
	if trimmed[0] == '"' {
		var inner string
		if err := json.Unmarshal(trimmed, &inner); err == nil {
			trimmed = bytes.TrimSpace([]byte(inner))
		}
	}
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	dec.UseNumber()
	var obj map[string]any
	if err := dec.Decode(&obj); err != nil || obj == nil {
		return map[string]any{}
	}
	// Unwrap Composio's occasional nested response_data envelope.
	if nested, ok := obj["response_data"].(map[string]any); ok && len(nested) > 0 {
		return nested
	}
	return obj
}

// firstJSONString returns the first non-empty string value among keys in obj.
func firstJSONString(obj map[string]any, keys ...string) string {
	for _, k := range keys {
		if v, ok := obj[k]; ok && v != nil {
			switch s := v.(type) {
			case string:
				if strings.TrimSpace(s) != "" {
					return s
				}
			case json.Number:
				if s.String() != "" {
					return s.String()
				}
			}
		}
	}
	return ""
}

// firstJSONInt64Ptr returns a pointer to the first present integer value among
// keys in obj, or nil when absent/unparseable (so unknown never becomes 0).
func firstJSONInt64Ptr(obj map[string]any, keys ...string) *int64 {
	for _, k := range keys {
		v, ok := obj[k]
		if !ok || v == nil {
			continue
		}
		switch n := v.(type) {
		case json.Number:
			if i, err := n.Int64(); err == nil {
				return &i
			}
		case string:
			if i, err := strconv.ParseInt(strings.TrimSpace(n), 10, 64); err == nil {
				return &i
			}
		}
	}
	return nil
}

// firstJSONBool returns the first boolean value among keys in obj.
func firstJSONBool(obj map[string]any, keys ...string) (bool, bool) {
	for _, k := range keys {
		if v, ok := obj[k]; ok && v != nil {
			if b, isBool := v.(bool); isBool {
				return b, true
			}
		}
	}
	return false, false
}

// firstJSONSlice returns the first []any value among keys in obj.
func firstJSONSlice(obj map[string]any, keys ...string) []any {
	for _, k := range keys {
		if v, ok := obj[k]; ok && v != nil {
			if arr, isSlice := v.([]any); isSlice {
				return arr
			}
		}
	}
	return nil
}

// hasAnyKey reports whether any of keys exists in obj.
func hasAnyKey(obj map[string]any, keys ...string) bool {
	for _, k := range keys {
		if _, ok := obj[k]; ok {
			return true
		}
	}
	return false
}

// listCompleteness computes whether a paginated Drive listing is provably
// complete, returning complete and any explanatory notices.
func listCompleteness(count int, limit int64, nextPageToken string, hasTokenKey bool, incompleteSearch bool, totalPtr *int64) (bool, []string) {
	complete := true
	notices := make([]string, 0)
	if nextPageToken != "" {
		complete = false
	}
	if incompleteSearch {
		complete = false
		notices = append(notices, "Google Drive reported incompleteSearch=true; some shared drives or items may be omitted.")
	}
	if totalPtr != nil && *totalPtr > int64(count) {
		complete = false
		notices = append(notices, fmt.Sprintf("Read %d of %d reported items; more items exist.", count, *totalPtr))
	}
	if complete && !hasTokenKey && totalPtr == nil && int64(count) >= limit && limit > 0 {
		complete = false
		notices = append(notices, "Page reached the requested limit without pagination metadata; additional items may exist.")
	}
	return complete, notices
}

// mapReadError translates Drive and Composio errors into sanitized MCP ToolErrors.
func mapReadError(err error) error {
	if err == nil {
		return nil
	}
	var toolErr *sdkmcp.ToolError
	if errors.As(err, &toolErr) {
		return toolErr
	}
	var provErr *drive.ProviderError
	if errors.As(err, &provErr) {
		msg := sdkmcp.SanitizePreviewLine(sdkmcp.MaskSensitiveText(provErr.Message), maxErrorTextLen)
		if msg == "" {
			msg = "Google Drive rejected the request."
		}
		return sdkmcp.NewToolError(
			mapHTTPStatusToCode(provErr.Status),
			msg,
			"Verify the parameters, permissions, and account connection before retrying.",
		)
	}
	var apiErr *composio.APIError
	if errors.As(err, &apiErr) {
		msg := sdkmcp.SanitizePreviewLine(sdkmcp.MaskSensitiveText(apiErr.Message), maxErrorTextLen)
		if msg == "" {
			msg = fmt.Sprintf("Composio API error (HTTP %d).", apiErr.StatusCode)
		}
		return sdkmcp.NewToolError(
			mapHTTPStatusToCode(apiErr.StatusCode),
			msg,
			"Check the Composio API key, account connection, and request parameters.",
		)
	}
	return sdkmcp.NewToolError(
		sdkmcp.CodeUpstreamError,
		sdkmcp.SanitizePreviewLine(sdkmcp.MaskSensitiveText(err.Error()), maxErrorTextLen),
		"Verify connectivity and try again.",
	)
}

// mapHTTPStatusToCode converts an HTTP status code to a standard sdkmcp error code.
func mapHTTPStatusToCode(status int) string {
	switch status {
	case http.StatusUnauthorized:
		return sdkmcp.CodeUpstreamUnauthorized
	case http.StatusForbidden:
		return sdkmcp.CodeUpstreamForbidden
	case http.StatusNotFound:
		return sdkmcp.CodeNotFound
	case http.StatusTooManyRequests:
		return sdkmcp.CodeRateLimited
	case http.StatusBadRequest, http.StatusUnprocessableEntity:
		return sdkmcp.CodeUpstreamRejected
	default:
		return sdkmcp.CodeUpstreamError
	}
}

// mapWriteError translates write errors into UncertainOutcomeError on network,
// timeout, unreadable response, or 5xx failures so assistants never retry a
// non-idempotent write automatically.
func mapWriteError(err error, verifyHint string) error {
	if err == nil {
		return nil
	}
	var toolErr *sdkmcp.ToolError
	if errors.As(err, &toolErr) {
		return toolErr
	}
	if errors.Is(err, composio.ErrWriteResponseUnreadable) {
		return sdkmcp.UncertainOutcomeError(err, 0, verifyHint)
	}
	var provErr *drive.ProviderError
	if errors.As(err, &provErr) {
		if u := sdkmcp.UncertainOutcomeError(err, provErr.Status, verifyHint); u != nil {
			return u
		}
		return mapReadError(err)
	}
	var apiErr *composio.APIError
	if errors.As(err, &apiErr) {
		if u := sdkmcp.UncertainOutcomeError(err, apiErr.StatusCode, verifyHint); u != nil {
			return u
		}
		return mapReadError(err)
	}
	return sdkmcp.UncertainOutcomeError(err, 0, verifyHint)
}

// validateSingleEmail validates that raw contains a single plain email address
// without commas, semicolons, line breaks, or multiple recipients.
func validateSingleEmail(field, raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || strings.ContainsAny(trimmed, ",;\r\n") {
		return "", sdkmcp.NewToolError(
			sdkmcp.CodeInvalidArguments,
			fmt.Sprintf("Parameter %q must be a single valid email address.", field),
			"Provide one email address such as \"user@example.com\" without commas or line breaks.",
		)
	}
	addr, err := mail.ParseAddress(trimmed)
	if err != nil || addr.Address != trimmed || !strings.Contains(addr.Address, "@") {
		return "", sdkmcp.NewToolError(
			sdkmcp.CodeInvalidArguments,
			fmt.Sprintf("Parameter %q is not a valid plain email address.", field),
			"Provide one plain email address such as \"user@example.com\".",
		)
	}
	return addr.Address, nil
}

// filePreviewMeta holds verified metadata read from Google Drive before a write.
type filePreviewMeta struct {
	// ID is the verified Google Drive file ID.
	ID string
	// Name is the current file or folder name.
	Name string
	// MIMEType is the file's MIME type.
	MIMEType string
	// Description is the current file description.
	Description string
	// DriveID is the shared drive ID when the file resides in a shared drive.
	DriveID string
	// Shared reports whether the file is shared with others when reported.
	Shared *bool
	// Owners lists human-readable owner labels when reported.
	Owners []string
	// SizeBytes is the optional file size when reported.
	SizeBytes *int64
	// Trashed reports whether the file is currently in trash when known.
	Trashed *bool
	// Parents holds the current parent folder IDs.
	Parents []string
}

// lookupFileForPreview reads file metadata from Google Drive and verifies that
// the returned ID matches fileID before any confirmation preview or write.
func lookupFileForPreview(ctx context.Context, acc resolvedAccount, fileID string) (filePreviewMeta, error) {
	supportsAll := true
	res, _, err := acc.Client.drive.GetFileMetadata(ctx, drive.GetFileMetadataParams{
		FileID:            fileID,
		SupportsAllDrives: &supportsAll,
	})
	if err != nil {
		return filePreviewMeta{}, mapReadError(err)
	}
	obj := decodeJSONObject(res.Data)
	if err := verifyReturnedID("file", fileID, firstJSONString(obj, "id")); err != nil {
		return filePreviewMeta{}, err
	}
	meta := filePreviewMeta{
		ID:          fileID,
		Name:        firstJSONString(obj, "name"),
		MIMEType:    firstJSONString(obj, "mimeType", "mime_type"),
		Description: firstJSONString(obj, "description"),
		DriveID:     firstJSONString(obj, "driveId", "drive_id", "teamDriveId"),
		SizeBytes:   firstJSONInt64Ptr(obj, "size"),
	}
	if sh, ok := firstJSONBool(obj, "shared"); ok {
		meta.Shared = &sh
	}
	for _, rawOwner := range firstJSONSlice(obj, "owners") {
		if m, ok := rawOwner.(map[string]any); ok {
			label := formatGranteeLabel(firstJSONString(m, "displayName", "display_name"), firstJSONString(m, "emailAddress", "email_address"), "")
			if label != "" {
				meta.Owners = append(meta.Owners, label)
			}
		}
	}
	if tr, ok := firstJSONBool(obj, "trashed"); ok {
		meta.Trashed = &tr
	}
	for _, p := range firstJSONSlice(obj, "parents") {
		if s, ok := p.(string); ok && strings.TrimSpace(s) != "" {
			meta.Parents = append(meta.Parents, s)
		}
	}
	return meta, nil
}

// formatGranteeLabel formats a person, domain, or type label for previews.
func formatGranteeLabel(displayName, email, fallback string) string {
	switch {
	case displayName != "" && email != "":
		return displayName + " <" + email + ">"
	case email != "":
		return email
	case displayName != "":
		return displayName
	default:
		return fallback
	}
}

// formatFileOwners formats the owner summary for trash and delete previews.
func formatFileOwners(meta filePreviewMeta) string {
	if len(meta.Owners) > 0 {
		return strings.Join(meta.Owners, ", ")
	}
	if meta.DriveID != "" {
		return fmt.Sprintf("shared drive (id=%s)", meta.DriveID)
	}
	return "unknown"
}

// previewPermissionEntry holds one normalized permission entry for previews.
type previewPermissionEntry struct {
	// Type is user, group, domain, or anyone.
	Type string
	// Role is owner, organizer, writer, commenter, or reader.
	Role string
	// Email is the grantee email address when present.
	Email string
	// Domain is the grantee domain when present.
	Domain string
	// Label is the human-readable description including role.
	Label string
}

// previewPermissionsSummary summarizes permissions read from the first page of
// ListPermissions for confirmation previews.
type previewPermissionsSummary struct {
	// Readable reports whether ListPermissions succeeded.
	Readable bool
	// Truncated reports whether additional permission pages exist beyond the first page.
	Truncated bool
	// Entries holds all permissions from the first page.
	Entries []previewPermissionEntry
}

// lookupPermissionsForPreview reads the first page of permissions for fileID.
// When the call fails, Readable is false so callers display "unknown" with a warning.
func lookupPermissionsForPreview(ctx context.Context, acc resolvedAccount, fileID string) previewPermissionsSummary {
	pageSize := int64(20)
	supportsAll := true
	res, _, err := acc.Client.drive.ListPermissions(ctx, drive.ListPermissionsParams{
		FileID:            fileID,
		PageSize:          &pageSize,
		SupportsAllDrives: &supportsAll,
	})
	if err != nil {
		return previewPermissionsSummary{Readable: false}
	}
	obj := decodeJSONObject(res.Data)
	rawPerms := firstJSONSlice(obj, "permissions", "items")
	nextToken := firstJSONString(obj, "nextPageToken", "next_page_token")
	hasTokenKey := hasAnyKey(obj, "nextPageToken", "next_page_token")
	totalPtr := firstJSONInt64Ptr(obj, "total", "totalCount", "total_count")
	complete, _ := listCompleteness(len(rawPerms), pageSize, nextToken, hasTokenKey, false, totalPtr)
	entries := make([]previewPermissionEntry, 0, len(rawPerms))
	for _, raw := range rawPerms {
		m, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		pType := strings.ToLower(firstJSONString(m, "type"))
		pRole := strings.ToLower(firstJSONString(m, "role"))
		pEmail := firstJSONString(m, "emailAddress", "email_address")
		pDomain := firstJSONString(m, "domain")
		pName := firstJSONString(m, "displayName", "display_name")
		fallback := pType
		if pType == "domain" && pDomain != "" {
			fallback = "domain:" + pDomain
		} else if pType == "anyone" {
			fallback = "anyone with the link"
		}
		who := formatGranteeLabel(pName, pEmail, fallback)
		label := fmt.Sprintf("%s (%s)", who, pRole)
		entries = append(entries, previewPermissionEntry{
			Type:   pType,
			Role:   pRole,
			Email:  pEmail,
			Domain: pDomain,
			Label:  label,
		})
	}
	return previewPermissionsSummary{
		Readable:  true,
		Truncated: !complete,
		Entries:   entries,
	}
}

// findMatchingRole returns the existing role for the target grantee if present
// in the first page of permissions.
func (s previewPermissionsSummary) findMatchingRole(permType, email, domain string) string {
	for _, e := range s.Entries {
		if e.Type != permType {
			continue
		}
		switch permType {
		case "user", "group":
			if strings.EqualFold(e.Email, email) {
				return e.Role
			}
		case "domain":
			if strings.EqualFold(e.Domain, domain) {
				return e.Role
			}
		case "anyone":
			return e.Role
		}
	}
	return ""
}

// formatSharingSummary returns a human-readable summary of who else has access
// (excluding owners) and an optional warning when permissions could not be read
// or the list was truncated on the first page.
func (s previewPermissionsSummary) formatSharingSummary(sharedPtr *bool) (string, string) {
	if !s.Readable {
		return "unknown", "WARNING: Could not read sharing permissions; access impact is unknown."
	}
	var others []string
	for _, e := range s.Entries {
		if e.Role == "owner" {
			continue
		}
		others = append(others, e.Label)
	}
	if len(others) == 0 {
		if sharedPtr != nil && *sharedPtr {
			if s.Truncated {
				return "yes (shared; more people not shown after first page)", ""
			}
			return "yes (shared with others)", ""
		}
		if s.Truncated {
			return "more people not shown (truncated after first page)", ""
		}
		return "no (not shared with others)", ""
	}
	text := "yes: " + strings.Join(others, ", ")
	if s.Truncated {
		text += "; and more people (list truncated after first page)"
	}
	return text, ""
}

// lookupConnectedAccountEmail fetches the connected Google account email via
// GetAbout so delete_permission can warn when revoking self access.
func lookupConnectedAccountEmail(ctx context.Context, acc resolvedAccount) string {
	res, _, err := acc.Client.drive.GetAbout(ctx, drive.GetAboutParams{Fields: "user"})
	if err != nil {
		return ""
	}
	obj := decodeJSONObject(res.Data)
	userObj, _ := obj["user"].(map[string]any)
	return firstJSONString(userObj, "emailAddress", "email_address")
}

// makeDrivePreview builds a confirmation preview bound to acc.Alias.
func makeDrivePreview(acc resolvedAccount, summary string) sdkmcp.Preview {
	return sdkmcp.Preview{
		Summary: summary,
		Details: map[string]any{
			"account": acc.Alias,
		},
	}
}

// verifyWriteResponseID checks that a write response returned a non-empty ID
// (and matches expectedID when expectedID != ""). Missing or mismatched IDs
// after a write return UncertainOutcomeError so callers inspect Drive before retrying.
func verifyWriteResponseID(resource, expectedID, returnedID, verifyHint string) error {
	got := strings.TrimSpace(returnedID)
	if got == "" || (expectedID != "" && got != expectedID) {
		return sdkmcp.UncertainOutcomeError(
			fmt.Errorf("drivemcp: write response for %s returned empty or mismatched ID (expected %q, got %q)", resource, expectedID, got),
			0,
			verifyHint,
		)
	}
	return nil
}

// verifyDeleteConfirmed validates a delete/revoke/empty-trash payload after
// Composio confirmed successful:true. Because the Google Drive API returns an
// empty body on delete, revoke, and emptyTrash, empty data ("", "null", "{}")
// is accepted as success. Non-object payloads, mismatched IDs, and explicit
// failure signals return UncertainOutcomeError.
func verifyDeleteConfirmed(raw json.RawMessage, resource, expectedID, verifyHint string) error {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" || trimmed == "null" {
		return nil
	}
	var obj map[string]any
	if err := json.Unmarshal([]byte(trimmed), &obj); err != nil {
		return sdkmcp.UncertainOutcomeError(
			fmt.Errorf("drivemcp: delete response for %s was not a valid JSON object", resource),
			0,
			verifyHint,
		)
	}
	returnedID := firstJSONString(obj, "id")
	if expectedID != "" && returnedID != "" && returnedID != expectedID {
		return sdkmcp.UncertainOutcomeError(
			fmt.Errorf("drivemcp: delete response for %s returned mismatched ID (expected %q, got %q)", resource, expectedID, returnedID),
			0,
			verifyHint,
		)
	}
	if confirmed, ok := firstJSONBool(obj, "deleted", "emptied", "revoked", "success", "ok"); ok && !confirmed {
		return sdkmcp.UncertainOutcomeError(
			fmt.Errorf("drivemcp: delete response for %s reported false confirmation", resource),
			0,
			verifyHint,
		)
	}
	if errMsg := firstJSONString(obj, "error", "error_message", "errorMessage"); errMsg != "" {
		return sdkmcp.UncertainOutcomeError(
			fmt.Errorf("drivemcp: delete response for %s reported an error", resource),
			0,
			verifyHint,
		)
	}
	switch strings.ToLower(strings.TrimSpace(firstJSONString(obj, "status"))) {
	case "failed", "error", "rejected":
		return sdkmcp.UncertainOutcomeError(
			fmt.Errorf("drivemcp: delete response for %s reported failure status", resource),
			0,
			verifyHint,
		)
	}
	return nil
}

// lookupFolderChildrenSummary reads child items of a folder so trash and
// permanent-delete previews show what child items will be affected.
func lookupFolderChildrenSummary(ctx context.Context, acc resolvedAccount, folderID string) (string, error) {
	pageSize := int64(20)
	res, _, err := acc.Client.drive.FindFile(ctx, drive.FindFileParams{
		FolderID: folderID,
		PageSize: &pageSize,
	})
	if err != nil {
		return "", mapReadError(err)
	}
	obj := decodeJSONObject(res.Data)
	rawFiles := firstJSONSlice(obj, "files", "items")
	nextToken := firstJSONString(obj, "nextPageToken", "next_page_token")
	hasTokenKey := hasAnyKey(obj, "nextPageToken", "next_page_token")
	incompleteSearch, _ := firstJSONBool(obj, "incompleteSearch", "incomplete_search")
	totalPtr := firstJSONInt64Ptr(obj, "total", "totalCount", "total_count")
	complete, _ := listCompleteness(len(rawFiles), pageSize, nextToken, hasTokenKey, incompleteSearch, totalPtr)
	if !complete {
		return fmt.Sprintf("at least %d child item(s) will also be affected", len(rawFiles)), nil
	}
	return fmt.Sprintf("%d child item(s) will also be affected", len(rawFiles)), nil
}
