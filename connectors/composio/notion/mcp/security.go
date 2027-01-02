package notionmcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strings"

	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	notion "github.com/promovaweb/go-sdk/connectors/composio/notion"
)

// Limits enforced across read tools.
const (
	// defaultListLimit is the default page size for Notion search, query, and list calls.
	defaultListLimit = 20
	// maxListLimit is the maximum page size accepted by list/search/query tools.
	maxListLimit = 50
	// maxErrorTextLen caps sanitized upstream error messages.
	maxErrorTextLen = 280
)

// boolPtr returns a pointer to v.
func boolPtr(v bool) *bool {
	return &v
}

// int64Ptr returns a pointer to v.
func int64Ptr(v int64) *int64 {
	return &v
}

// normalizeNotionID normalizes Notion UUIDs (with or without hyphens) to
// lowercase unhyphenated form for strict equality checks.
func normalizeNotionID(id string) string {
	return strings.ToLower(strings.ReplaceAll(strings.TrimSpace(id), "-", ""))
}

// notionIDsMatch reports whether returnedID is non-empty and matches
// requestedID (ignoring hyphen formatting and case).
func notionIDsMatch(requestedID, returnedID string) bool {
	req := normalizeNotionID(requestedID)
	ret := normalizeNotionID(returnedID)
	return req != "" && ret != "" && req == ret
}

// resolveAccount extracts the optional "account" argument and resolves the
// caller's registered Notion account from reg.
func resolveAccount(reg *AccountRegistry, call sdkmcp.ToolCall) (resolvedAccount, error) {
	alias, err := call.String("account")
	if err != nil {
		return resolvedAccount{}, err
	}
	return reg.Resolve(call.Identity.Subject, alias)
}

// verifyConnectedAccountOwnership confirms server-side that bc.connectedAccountID
// belongs to bc.userID and targets the Notion toolkit. Responses without an
// explicit matching user_id are always rejected.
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
		if item.Toolkit != nil && strings.TrimSpace(item.Toolkit.Slug) != "" && !strings.EqualFold(strings.TrimSpace(item.Toolkit.Slug), notionToolkitSlug) {
			return sdkmcp.NewToolError(
				"forbidden",
				fmt.Sprintf("Connected account %q is not a Notion connection.", bc.connectedAccountID),
				"Register a Composio connected account for the notion toolkit.",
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

// resolveAccountAndVerify resolves the caller's Notion account and verifies
// server-side ownership of the Composio connected account before any Notion call.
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
			fmt.Sprintf("Parameter \"limit\" must be between 1 and %d (got %d).", maxListLimit, val),
			fmt.Sprintf("Pass a limit between 1 and %d.", maxListLimit),
		)
	}
	return val, nil
}

// formatAccountDisplay formats the account alias and optional non-empty label
// safely for confirmation previews, omitting parentheses when Label is empty.
func formatAccountDisplay(acc resolvedAccount) string {
	alias := sdkmcp.QuotePreviewLabel(acc.Alias)
	if strings.TrimSpace(acc.Label) == "" {
		return alias
	}
	return fmt.Sprintf("%s (%s)", alias, sdkmcp.QuotePreviewLabel(acc.Label))
}

// untrustedField wraps value with sdkmcp.Untrusted when non-empty.
func untrustedField(source, value string) *sdkmcp.UntrustedText {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	u := sdkmcp.Untrusted(source, value)
	return &u
}

// sanitizeErrText masks sensitive tokens and bounds error length.
func sanitizeErrText(s string) string {
	if s == "" {
		return ""
	}
	masked := sdkmcp.MaskSensitiveText(s)
	if len(masked) > maxErrorTextLen {
		return masked[:maxErrorTextLen] + "..."
	}
	return masked
}

// mapReadError translates Notion and Composio SDK errors from read operations
// into safe ToolErrors without leaking secrets.
func mapReadError(err error) error {
	if err == nil {
		return nil
	}
	var toolErr *sdkmcp.ToolError
	if errors.As(err, &toolErr) {
		return toolErr
	}
	var provErr *notion.ProviderError
	if errors.As(err, &provErr) {
		switch provErr.Status {
		case http.StatusNotFound:
			return sdkmcp.NewToolError(
				"not_found",
				"The requested Notion resource was not found.",
				"Verify the identifier using notion_search.",
			)
		case http.StatusForbidden:
			return sdkmcp.NewToolError(
				"forbidden",
				"The connected Notion integration does not have access to this resource.",
				"Share the page or database with the Notion integration in Composio.",
			)
		case http.StatusTooManyRequests:
			return &sdkmcp.ToolError{
				Code:      "rate_limited",
				Message:   "Notion API rate limit reached.",
				Hint:      "Wait briefly and try again.",
				Retryable: true,
			}
		default:
			if provErr.Status >= 500 {
				return &sdkmcp.ToolError{
					Code:      "upstream_unavailable",
					Message:   fmt.Sprintf("Notion API returned HTTP %d.", provErr.Status),
					Hint:      "Retry after a short delay.",
					Retryable: true,
				}
			}
			return sdkmcp.UpstreamRejectionError(provErr.Status, provErr.Code, sanitizeErrText(provErr.Message))
		}
	}
	var execErr *composio.ToolExecutionError
	if errors.As(err, &execErr) {
		return sdkmcp.NewToolError(
			"upstream_rejected",
			fmt.Sprintf("Notion tool execution failed: %s", sanitizeErrText(execErr.Message)),
			"Verify the request parameters and Notion connection status.",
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
			return sdkmcp.UpstreamRejectionError(apiErr.StatusCode, apiErr.Code, sanitizeErrText(apiErr.Message))
		}
	}
	return &sdkmcp.ToolError{
		Code:      "upstream_error",
		Message:   "Failed to reach Notion through Composio.",
		Hint:      "Check network connectivity and retry.",
		Retryable: true,
	}
}

// mapWriteError translates Notion and Composio SDK errors from write or archive
// operations into either uncertain_outcome or a sanitized 4xx rejection.
func mapWriteError(err error, checkTool string) error {
	if err == nil {
		return nil
	}
	var toolErr *sdkmcp.ToolError
	if errors.As(err, &toolErr) {
		return toolErr
	}
	hint := fmt.Sprintf("Check the current Notion state with %s before retrying.", checkTool)
	if errors.Is(err, notion.ErrPageCreateUncertain) ||
		errors.Is(err, notion.ErrItemCreateUncertain) ||
		errors.Is(err, notion.ErrAppendCursorMissing) ||
		errors.Is(err, composio.ErrWriteResponseUnreadable) {
		return &sdkmcp.ToolError{
			Code:      "uncertain_outcome",
			Message:   "The Notion operation completed without a confirmable identifier; it may already have taken effect.",
			Hint:      hint,
			Retryable: false,
		}
	}
	var provErr *notion.ProviderError
	if errors.As(err, &provErr) {
		if provErr.Status >= 500 || provErr.Status == 0 {
			return &sdkmcp.ToolError{
				Code:      "uncertain_outcome",
				Message:   fmt.Sprintf("Notion returned an indeterminate failure (status %d); the action may already have taken effect.", provErr.Status),
				Hint:      hint,
				Retryable: false,
			}
		}
		return sdkmcp.UpstreamRejectionError(provErr.Status, provErr.Code, sanitizeErrText(provErr.Message))
	}
	var execErr *composio.ToolExecutionError
	if errors.As(err, &execErr) {
		return sdkmcp.NewToolError(
			"upstream_rejected",
			fmt.Sprintf("Notion tool execution failed: %s", sanitizeErrText(execErr.Message)),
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
	return sdkmcp.UpstreamRejectionError(apiErr.StatusCode, apiErr.Code, sanitizeErrText(apiErr.Message))
}

// decodeJSONObject unmarshals a JSON object (including JSON-encoded object
// strings) into a map[string]json.RawMessage.
func decodeJSONObject(raw json.RawMessage) map[string]json.RawMessage {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" || trimmed == "null" {
		return nil
	}
	if strings.HasPrefix(trimmed, "\"") {
		var inner string
		if json.Unmarshal([]byte(trimmed), &inner) == nil {
			trimmed = strings.TrimSpace(inner)
		}
	}
	var m map[string]json.RawMessage
	if json.Unmarshal([]byte(trimmed), &m) != nil {
		return nil
	}
	return m
}

// firstJSONString returns the first non-empty string value among keys in obj.
func firstJSONString(obj map[string]json.RawMessage, keys ...string) string {
	for _, k := range keys {
		raw, ok := obj[k]
		if !ok {
			continue
		}
		var s string
		if json.Unmarshal(raw, &s) == nil && s != "" {
			return s
		}
	}
	return ""
}

// firstJSONBool returns the boolean value of the first matching key in obj.
func firstJSONBool(obj map[string]json.RawMessage, keys ...string) bool {
	for _, k := range keys {
		raw, ok := obj[k]
		if !ok {
			continue
		}
		var b bool
		if json.Unmarshal(raw, &b) == nil {
			return b
		}
	}
	return false
}

// extractRichTextPlain joins plain_text or text.content fields from a Notion
// rich_text JSON array.
func extractRichTextPlain(raw json.RawMessage) string {
	var items []struct {
		PlainText string `json:"plain_text"`
		Text      struct {
			Content string `json:"content"`
		} `json:"text"`
	}
	if json.Unmarshal(raw, &items) != nil {
		return ""
	}
	var b strings.Builder
	for _, it := range items {
		if it.PlainText != "" {
			b.WriteString(it.PlainText)
		} else if it.Text.Content != "" {
			b.WriteString(it.Text.Content)
		}
	}
	return strings.TrimSpace(b.String())
}

// extractNotionTitle extracts a human-readable title from a Notion page or
// database JSON object.
func extractNotionTitle(obj map[string]json.RawMessage) string {
	if obj == nil {
		return ""
	}
	if s := firstJSONString(obj, "title"); s != "" {
		return s
	}
	if raw, ok := obj["title"]; ok {
		if plain := extractRichTextPlain(raw); plain != "" {
			return plain
		}
	}
	if rawProps, ok := obj["properties"]; ok {
		props := decodeJSONObject(rawProps)
		for _, v := range props {
			pObj := decodeJSONObject(v)
			if pObj == nil {
				continue
			}
			if firstJSONString(pObj, "type") == "title" || pObj["title"] != nil {
				if plain := extractRichTextPlain(pObj["title"]); plain != "" {
					return plain
				}
			}
		}
	}
	return ""
}

// pageSummary holds verified metadata for a Notion page read by ID.
type pageSummary struct {
	// ID is the verified Notion page UUID.
	ID string
	// Title is the page title.
	Title string
	// URL is the Notion page URL.
	URL string
	// PublicURL is the public web URL when the page is published to the internet.
	PublicURL string
	// ParentType is the Notion parent type (page_id, database_id, data_source_id, block_id, workspace).
	ParentType string
	// ParentID is the parent resource UUID when ParentType is not workspace.
	ParentID string
	// Archived reports whether the page is currently archived/in trash.
	Archived bool
	// LastEditedTime is the page's last_edited_time timestamp.
	LastEditedTime string
	// CreatedTime is the page's created_time timestamp.
	CreatedTime string
	// RawObj is the decoded JSON object.
	RawObj map[string]json.RawMessage
}

// extractParentInfo extracts the parent type and parent UUID from a Notion
// page or database JSON object.
func extractParentInfo(obj map[string]json.RawMessage) (string, string) {
	if obj == nil {
		return "", ""
	}
	pObj := decodeJSONObject(obj["parent"])
	if pObj == nil {
		return "", ""
	}
	pType := firstJSONString(pObj, "type")
	if pType == "workspace" || firstJSONBool(pObj, "workspace") {
		return "workspace", ""
	}
	pID := firstJSONString(pObj, "page_id", "database_id", "data_source_id", "block_id")
	return pType, pID
}

// fetchPageForPreview retrieves a Notion page by pageID and strictly verifies
// that the returned page ID matches pageID.
func fetchPageForPreview(ctx context.Context, cli *notion.Client, pageID string) (pageSummary, error) {
	res, _, err := cli.RetrievePage(ctx, notion.RetrievePageParams{PageID: pageID})
	if err != nil {
		return pageSummary{}, mapReadError(err)
	}
	obj := decodeJSONObject(res.Data)
	if obj == nil {
		return pageSummary{}, sdkmcp.NewToolError("not_found", fmt.Sprintf("Page %q returned an unrecognized payload.", pageID), "Verify page_id using notion_search.")
	}
	returnedID := firstJSONString(obj, "id", "page_id", "pageId")
	if !notionIDsMatch(pageID, returnedID) {
		return pageSummary{}, sdkmcp.NewToolError(
			"not_found",
			fmt.Sprintf("Notion returned page ID %q instead of requested %q.", returnedID, pageID),
			"Verify page_id using notion_search.",
		)
	}
	pType, pID := extractParentInfo(obj)
	return pageSummary{
		ID:             returnedID,
		Title:          extractNotionTitle(obj),
		URL:            firstJSONString(obj, "url"),
		PublicURL:      firstJSONString(obj, "public_url"),
		ParentType:     pType,
		ParentID:       pID,
		Archived:       firstJSONBool(obj, "archived", "in_trash"),
		LastEditedTime: firstJSONString(obj, "last_edited_time"),
		CreatedTime:    firstJSONString(obj, "created_time"),
		RawObj:         obj,
	}, nil
}

// databaseSummary holds verified metadata for a Notion database read by ID.
type databaseSummary struct {
	// ID is the verified Notion database UUID.
	ID string
	// Title is the database title.
	Title string
	// Description is the database description.
	Description string
	// URL is the Notion database URL.
	URL string
	// PublicURL is the public web URL when the database is published to the internet.
	PublicURL string
	// Archived reports whether the database is archived.
	Archived bool
	// Properties maps property name to property type.
	Properties map[string]string
}

// fetchDatabaseForPreview retrieves a Notion database by databaseID and
// strictly verifies that the returned database ID matches databaseID.
func fetchDatabaseForPreview(ctx context.Context, cli *notion.Client, databaseID string) (databaseSummary, error) {
	res, _, err := cli.FetchDatabase(ctx, notion.FetchDatabaseParams{DatabaseID: databaseID})
	if err != nil {
		return databaseSummary{}, mapReadError(err)
	}
	obj := decodeJSONObject(res.Data)
	if obj == nil {
		return databaseSummary{}, sdkmcp.NewToolError("not_found", fmt.Sprintf("Database %q returned an unrecognized payload.", databaseID), "Verify database_id using notion_search.")
	}
	returnedID := firstJSONString(obj, "id", "database_id", "databaseId")
	if !notionIDsMatch(databaseID, returnedID) {
		return databaseSummary{}, sdkmcp.NewToolError(
			"not_found",
			fmt.Sprintf("Notion returned database ID %q instead of requested %q.", returnedID, databaseID),
			"Verify database_id using notion_search.",
		)
	}
	props := make(map[string]string)
	if rawProps, ok := obj["properties"]; ok {
		for name, rawProp := range decodeJSONObject(rawProps) {
			pObj := decodeJSONObject(rawProp)
			props[name] = firstJSONString(pObj, "type")
		}
	}
	var desc string
	if rawDesc, ok := obj["description"]; ok {
		desc = extractRichTextPlain(rawDesc)
	}
	return databaseSummary{
		ID:          returnedID,
		Title:       extractNotionTitle(obj),
		Description: desc,
		URL:         firstJSONString(obj, "url"),
		PublicURL:   firstJSONString(obj, "public_url"),
		Archived:    firstJSONBool(obj, "archived", "in_trash"),
		Properties:  props,
	}, nil
}

// findDatabaseTitleProperty returns the property name whose Notion type is
// "title" (using sorted keys for determinism), or "" if none is present.
func findDatabaseTitleProperty(props map[string]string) string {
	keys := make([]string, 0, len(props))
	for k := range props {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if props[k] == "title" {
			return k
		}
	}
	return ""
}

// parentSummary holds verified metadata for a destination or current parent
// resolved as either a Notion page or database.
type parentSummary struct {
	// Kind is "page" or "database".
	Kind string
	// ID is the verified Notion UUID.
	ID string
	// Title is the resolved human-readable title.
	Title string
	// PublicURL is non-empty when the parent is published publicly on the web.
	PublicURL string
	// Archived reports whether the parent page or database is archived.
	Archived bool
	// TitleProperty holds the title property name when Kind is "database".
	TitleProperty string
}

// fetchParentForPreview resolves parentID as either a Notion page or database,
// strictly verifying the returned ID matches parentID. If neither can be read
// or if the returned ID mismatches, it returns an error so the preview refuses.
func fetchParentForPreview(ctx context.Context, cli *notion.Client, parentID string) (parentSummary, error) {
	pg, pageErr := fetchPageForPreview(ctx, cli, parentID)
	if pageErr == nil {
		return parentSummary{
			Kind:      "page",
			ID:        pg.ID,
			Title:     pg.Title,
			PublicURL: pg.PublicURL,
			Archived:  pg.Archived,
		}, nil
	}
	if strings.Contains(pageErr.Error(), "instead of requested") {
		return parentSummary{}, pageErr
	}
	db, dbErr := fetchDatabaseForPreview(ctx, cli, parentID)
	if dbErr == nil {
		return parentSummary{
			Kind:          "database",
			ID:            db.ID,
			Title:         db.Title,
			PublicURL:     db.PublicURL,
			Archived:      db.Archived,
			TitleProperty: findDatabaseTitleProperty(db.Properties),
		}, nil
	}
	return parentSummary{}, dbErr
}

// formatPublicWarning formats a prominent preview warning when a page or
// destination has a public_url making its content visible on the internet.
func formatPublicWarning(publicURL string) string {
	trimmed := strings.TrimSpace(publicURL)
	if trimmed == "" {
		return ""
	}
	return fmt.Sprintf("WARNING: Public Notion page/destination (%s) — this content will be visible on the internet!", sdkmcp.QuotePreviewLabel(sdkmcp.SanitizeURLForOutput(trimmed)))
}

// fetchDiscussionPreview reads comments on pageID to find a matching
// discussion_id and returns a short preview snippet if present.
func fetchDiscussionPreview(ctx context.Context, cli *notion.Client, pageID, discussionID string) (string, bool) {
	res, _, err := cli.FetchComments(ctx, notion.FetchCommentsParams{BlockID: pageID})
	if err != nil {
		return "", false
	}
	obj := decodeJSONObject(res.Data)
	if obj == nil {
		return "", false
	}
	var rawResults []json.RawMessage
	if json.Unmarshal(obj["results"], &rawResults) != nil {
		return "", false
	}
	for _, raw := range rawResults {
		cObj := decodeJSONObject(raw)
		if cObj == nil {
			continue
		}
		if !notionIDsMatch(discussionID, firstJSONString(cObj, "discussion_id")) {
			continue
		}
		snippet := extractRichTextPlain(cObj["rich_text"])
		if snippet == "" {
			snippet = firstJSONString(cObj, "text")
		}
		return snippet, true
	}
	return "", false
}

// blockSummary holds verified metadata for a Notion block read by ID.
type blockSummary struct {
	// ID is the verified Notion block UUID.
	ID string
	// Type is the Notion block type (for example, "paragraph", "heading_2").
	Type string
	// Text is the extracted plain text snippet of the block when present.
	Text string
	// Archived reports whether the block is archived.
	Archived bool
	// HasChildren reports whether the block has nested child blocks.
	HasChildren bool
}

// childBlockSummary holds one child block's metadata for loss-prevention previews.
type childBlockSummary struct {
	// ID is the child block UUID.
	ID string
	// Type is the Notion block type (for example, "child_page", "child_database", "paragraph").
	Type string
	// Text is the child block's title or plain text snippet.
	Text string
}

// blockChildrenPreview holds the inspected children of a Notion page or block
// together with completeness metadata so partial reads never appear as zero.
type blockChildrenPreview struct {
	// Children holds all returned child blocks.
	Children []childBlockSummary
	// Subpages holds child_page blocks that would be affected.
	Subpages []childBlockSummary
	// Databases holds child_database blocks that would be affected.
	Databases []childBlockSummary
	// Complete reports whether all children were read (no has_more and no read error).
	Complete bool
	// ReadFailed reports whether fetching child blocks failed.
	ReadFailed bool
}

// fetchPageMarkdownForPreview retrieves the full current Markdown content of
// pageID before replacing it. Returns an error if the current content cannot
// be read so destructive replacement never proceeds blindly.
func fetchPageMarkdownForPreview(ctx context.Context, cli *notion.Client, pageID string) (string, error) {
	res, _, err := cli.GetPageMarkdown(ctx, notion.GetPageMarkdownParams{PageID: pageID})
	if err != nil {
		return "", mapReadError(err)
	}
	obj := decodeJSONObject(res.Data)
	if obj == nil {
		return "", sdkmcp.NewToolError(
			"upstream_unavailable",
			fmt.Sprintf("Could not read current Markdown of page %q: unrecognized payload.", pageID),
			"Verify the page with notion_get_page_markdown before replacing its content.",
		)
	}
	rawMD, ok := obj["markdown"]
	if !ok {
		return "", sdkmcp.NewToolError(
			"upstream_unavailable",
			fmt.Sprintf("Could not read current Markdown of page %q: missing markdown field.", pageID),
			"Verify the page with notion_get_page_markdown before replacing its content.",
		)
	}
	var md string
	if err := json.Unmarshal(rawMD, &md); err != nil {
		return "", sdkmcp.NewToolError(
			"upstream_unavailable",
			fmt.Sprintf("Could not read current Markdown of page %q: invalid markdown field.", pageID),
			"Verify the page with notion_get_page_markdown before replacing its content.",
		)
	}
	return md, nil
}

// fetchBlockChildrenForPreview reads child blocks of blockID for
// loss-prevention confirmation previews, classifying subpages and child
// databases and preserving completeness state.
func fetchBlockChildrenForPreview(ctx context.Context, cli *notion.Client, blockID string) blockChildrenPreview {
	ps := int64(100)
	res, _, err := cli.FetchBlockContents(ctx, notion.FetchBlockContentsParams{
		BlockID:  blockID,
		PageSize: &ps,
	})
	if err != nil {
		return blockChildrenPreview{Complete: false, ReadFailed: true}
	}
	obj := decodeJSONObject(res.Data)
	if obj == nil {
		return blockChildrenPreview{Complete: false, ReadFailed: true}
	}
	var rawResults []json.RawMessage
	if r, ok := obj["results"]; ok {
		_ = json.Unmarshal(r, &rawResults)
	}
	out := blockChildrenPreview{
		Complete: !firstJSONBool(obj, "has_more"),
	}
	for _, raw := range rawResults {
		bObj := decodeJSONObject(raw)
		if bObj == nil {
			continue
		}
		bType := firstJSONString(bObj, "type")
		item := childBlockSummary{
			ID:   firstJSONString(bObj, "id"),
			Type: bType,
			Text: extractBlockText(bObj, bType),
		}
		out.Children = append(out.Children, item)
		switch bType {
		case "child_page":
			out.Subpages = append(out.Subpages, item)
		case "child_database":
			out.Databases = append(out.Databases, item)
		}
	}
	return out
}

// formatChildItemsLine formats a list of child blocks/subpages for a
// confirmation preview line.
func formatChildItemsLine(items []childBlockSummary) string {
	parts := make([]string, 0, len(items))
	for _, it := range items {
		label := it.Text
		if label == "" {
			label = it.Type
		}
		if it.ID != "" {
			parts = append(parts, fmt.Sprintf("%s (%s, %s)", sdkmcp.QuotePreviewLabel(label), sdkmcp.QuotePreviewLabel(it.Type), sdkmcp.QuotePreviewLabel(it.ID)))
		} else {
			parts = append(parts, fmt.Sprintf("%s (%s)", sdkmcp.QuotePreviewLabel(label), sdkmcp.QuotePreviewLabel(it.Type)))
		}
	}
	return strings.Join(parts, "; ")
}

// extractBlockText extracts plain text from a Notion block JSON object.
func extractBlockText(obj map[string]json.RawMessage, blockType string) string {
	if obj == nil {
		return ""
	}
	if blockType != "" {
		if rawTypeObj, ok := obj[blockType]; ok {
			tObj := decodeJSONObject(rawTypeObj)
			if tObj != nil {
				if plain := extractRichTextPlain(tObj["rich_text"]); plain != "" {
					return plain
				}
				if title := firstJSONString(tObj, "title"); title != "" {
					return title
				}
			}
		}
	}
	return firstJSONString(obj, "text", "plain_text")
}

// fetchBlockForPreview retrieves a Notion block by blockID and strictly
// verifies that the returned block ID matches blockID.
func fetchBlockForPreview(ctx context.Context, cli *notion.Client, blockID string) (blockSummary, error) {
	res, _, err := cli.FetchBlockMetadata(ctx, notion.FetchBlockMetadataParams{BlockID: blockID})
	if err != nil {
		return blockSummary{}, mapReadError(err)
	}
	obj := decodeJSONObject(res.Data)
	if obj == nil {
		return blockSummary{}, sdkmcp.NewToolError("not_found", fmt.Sprintf("Block %q returned an unrecognized payload.", blockID), "Verify block_id using notion_list_block_children.")
	}
	returnedID := firstJSONString(obj, "id", "block_id", "blockId")
	if !notionIDsMatch(blockID, returnedID) {
		return blockSummary{}, sdkmcp.NewToolError(
			"not_found",
			fmt.Sprintf("Notion returned block ID %q instead of requested %q.", returnedID, blockID),
			"Verify block_id using notion_list_block_children.",
		)
	}
	bType := firstJSONString(obj, "type")
	return blockSummary{
		ID:          returnedID,
		Type:        bType,
		Text:        extractBlockText(obj, bType),
		Archived:    firstJSONBool(obj, "archived", "in_trash"),
		HasChildren: firstJSONBool(obj, "has_children"),
	}, nil
}

// mustSchema marshals a JSON Schema map into json.RawMessage.
func mustSchema(schema map[string]any) json.RawMessage {
	b, err := json.Marshal(schema)
	if err != nil {
		panic(fmt.Sprintf("notionmcp: invalid tool input schema: %v", err))
	}
	return b
}
