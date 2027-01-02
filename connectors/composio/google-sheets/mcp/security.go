package sheetsmcp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	sheets "github.com/promovaweb/go-sdk/connectors/composio/google-sheets"
)

const (
	// defaultSearchLimit is the default page size for spreadsheet search.
	defaultSearchLimit = 20
	// maxSearchLimit caps the page size accepted by sheets_search_spreadsheets.
	maxSearchLimit = 50
	// maxReadRows caps the number of rows returned in one range or table read
	// so responses stay compact and within the MCP response byte budget.
	maxReadRows = 50
	// maxWriteRows caps the number of rows accepted in one append, update, or create call.
	maxWriteRows = 50
	// maxDeleteSpan caps the number of rows or columns deleted in one delete_dimension call.
	maxDeleteSpan = 50
)

// secretPatterns masks common credentials and private keys found in external
// spreadsheet cell text. Masking is best-effort and cannot catch every custom
// secret format.
var secretPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?s)-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----.*?-----END [A-Z0-9 ]*PRIVATE KEY-----`),
	regexp.MustCompile(`(?i)\b(bearer\s+)[A-Za-z0-9._\-~+/]+=*`),
	regexp.MustCompile(`(?i)\b(api[_-]?key|token|secret|password|passwd|pwd|authorization)(\s*[:=]\s*["']?)[^\s"';,]+`),
	regexp.MustCompile(`\b(ghp_[A-Za-z0-9]{20,}|github_pat_[A-Za-z0-9_]{20,}|sk-[A-Za-z0-9_-]{16,}|xkeysib-[A-Za-z0-9_-]{16,}|AKIA[0-9A-Z]{16})\b`),
	regexp.MustCompile(`([a-zA-Z][a-zA-Z0-9+.-]*://[^/\s:@]+:)[^\s@]+(@)`),
}

// reSpreadsheetID validates a Google Spreadsheet identifier (alphanumeric,
// hyphen, underscore only — never URLs, slashes, traversal, or control chars).
var reSpreadsheetID = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

// maskSecrets replaces common tokens, passwords, API keys, URL credentials,
// and private key blocks with [REDACTED].
func maskSecrets(raw string) string {
	out := raw
	out = secretPatterns[0].ReplaceAllString(out, "[REDACTED_PRIVATE_KEY]")
	out = secretPatterns[1].ReplaceAllString(out, "${1}[REDACTED]")
	out = secretPatterns[2].ReplaceAllString(out, "${1}${2}[REDACTED]")
	out = secretPatterns[3].ReplaceAllString(out, "[REDACTED]")
	out = secretPatterns[4].ReplaceAllString(out, "${1}[REDACTED]${2}")
	return out
}

// untrustedText masks secrets in raw and wraps it in sdkmcp.Untrusted.
func untrustedText(kind, raw string) any {
	return sdkmcp.Untrusted(kind, maskSecrets(raw))
}

// untrustedValue recursively masks and wraps external string values inside
// sdkmcp.Untrusted while preserving json.Number, booleans, and nil without
// float64 conversion.
func untrustedValue(v any) any {
	switch val := v.(type) {
	case string:
		return untrustedText("cell_value", val)
	case []any:
		out := make([]any, 0, len(val))
		for _, item := range val {
			out = append(out, untrustedValue(item))
		}
		return out
	case map[string]any:
		out := make(map[string]any, len(val))
		for k, item := range val {
			out[maskSecrets(k)] = untrustedValue(item)
		}
		return out
	default:
		return v
	}
}

// untrustedMatrix wraps every string cell in a 2D value matrix with secret
// masking and sdkmcp.Untrusted, returning [] instead of nil.
func untrustedMatrix(rows [][]any) [][]any {
	out := make([][]any, 0, len(rows))
	for _, row := range rows {
		cleanRow := make([]any, 0, len(row))
		for _, cell := range row {
			cleanRow = append(cleanRow, untrustedValue(cell))
		}
		out = append(out, cleanRow)
	}
	return out
}

// validateSpreadsheetID validates raw as a bare Google Spreadsheet ID without
// slashes, path traversal, query characters, or control characters.
func validateSpreadsheetID(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", sdkmcp.NewToolError(
			sdkmcp.CodeInvalidArguments,
			`Parameter "spreadsheet_id" is required.`,
			"Pass a bare Google Spreadsheet ID from sheets_search_spreadsheets.",
		)
	}
	if !reSpreadsheetID.MatchString(trimmed) {
		return "", sdkmcp.NewToolError(
			sdkmcp.CodeInvalidArguments,
			`Parameter "spreadsheet_id" must be a valid Google Spreadsheet ID (letters, digits, hyphens, and underscores only).`,
			"Pass only the bare spreadsheet ID, not a URL or path.",
		)
	}
	return trimmed, nil
}

// verifyReturnedSpreadsheetID ensures that returned is non-empty and matches
// requested exactly.
func verifyReturnedSpreadsheetID(requested, returned string) error {
	clean := strings.TrimSpace(returned)
	if clean == "" {
		return sdkmcp.NewToolError(
			sdkmcp.CodeUpstreamError,
			"Google Sheets returned an empty spreadsheet ID.",
			"Verify the spreadsheet_id with sheets_search_spreadsheets and try again.",
		)
	}
	if clean != requested {
		return sdkmcp.NewToolError(
			sdkmcp.CodeUpstreamError,
			fmt.Sprintf("Google Sheets returned spreadsheet ID %q which does not match requested %q.", clean, requested),
			"Verify the spreadsheet_id before trusting the response.",
		)
	}
	return nil
}

// decodeCallArgs unmarshals tool arguments into dst using json.Decoder with
// UseNumber and DisallowUnknownFields so large integers keep full precision
// and unexpected parameters are rejected before execution.
func decodeCallArgs(call sdkmcp.ToolCall, dst any) error {
	raw := call.RawArguments
	if len(raw) == 0 {
		if len(call.Arguments) == 0 {
			return nil
		}
		b, err := json.Marshal(call.Arguments)
		if err != nil {
			return sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "Tool arguments cannot be encoded as JSON.", "Check argument types and try again.")
		}
		raw = b
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "Invalid tool argument types or unknown parameter.", "Check the parameter names and types against the tool schema.")
	}
	return nil
}

// decodeToolData decodes raw JSON tool output into a map using json.Number so
// numeric cell values and IDs never lose precision through float64.
func decodeToolData(raw json.RawMessage) (map[string]any, error) {
	if len(bytes.TrimSpace(raw)) == 0 {
		return map[string]any{}, nil
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var m map[string]any
	if err := dec.Decode(&m); err != nil {
		return nil, sdkmcp.NewToolError(
			sdkmcp.CodeUpstreamError,
			"Google Sheets returned a non-object JSON payload.",
			"Retry the read call or inspect the spreadsheet metadata first.",
		)
	}
	if m == nil {
		return map[string]any{}, nil
	}
	return m, nil
}

// firstNonEmptyString returns the first non-empty string value among keys in m.
func firstNonEmptyString(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if v, ok := m[k].(string); ok && strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

// resolveAccount extracts the optional "account" argument and resolves the
// caller's registered Google Sheets account from reg.
func resolveAccount(reg *AccountRegistry, call sdkmcp.ToolCall) (resolvedAccount, error) {
	alias, err := call.String("account")
	if err != nil {
		return resolvedAccount{}, err
	}
	return reg.Resolve(call.Identity.Subject, alias)
}

// verifyConnectedAccountOwnership confirms server-side that bc.connectedAccountID
// belongs to bc.userID and targets the Google Sheets toolkit. Responses without
// an explicit matching user_id are always rejected.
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
		if item.Toolkit != nil && strings.TrimSpace(item.Toolkit.Slug) != "" && !strings.EqualFold(strings.TrimSpace(item.Toolkit.Slug), sheetsToolkitSlug) {
			return sdkmcp.NewToolError(
				sdkmcp.CodePermissionDenied,
				fmt.Sprintf("Connected account %q is not a Google Sheets connection.", bc.connectedAccountID),
				"Register a Composio connected account for the googlesheets toolkit.",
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

// resolveAccountAndVerify resolves the caller's Google Sheets account and
// verifies server-side ownership of the Composio connected account before any
// Google Sheets call.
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

// mapReadError translates an upstream Composio or Google Sheets error into a
// safe *sdkmcp.ToolError without leaking secrets.
func mapReadError(err error) error {
	if err == nil {
		return nil
	}
	var toolErr *sdkmcp.ToolError
	if errors.As(err, &toolErr) {
		return toolErr
	}
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return sdkmcp.NewToolError(sdkmcp.CodeUpstreamTimeout, "The request to Google Sheets timed out or was canceled.", "Retry with a smaller range or page limit.")
	}
	var apiErr *composio.APIError
	if errors.As(err, &apiErr) {
		switch apiErr.StatusCode {
		case http.StatusUnauthorized:
			return sdkmcp.NewToolError(sdkmcp.CodeUpstreamUnauthorized, "Composio rejected the API key for this account.", "Check the registered Composio API key.")
		case http.StatusForbidden:
			return sdkmcp.NewToolError(sdkmcp.CodeUpstreamForbidden, "Google Sheets refused access to this resource.", "Check that the connected account has permission to read this spreadsheet.")
		case http.StatusNotFound:
			return sdkmcp.NewToolError(sdkmcp.CodeNotFound, "Requested spreadsheet or resource was not found.", "Verify the spreadsheet_id with sheets_search_spreadsheets.")
		case http.StatusTooManyRequests:
			return sdkmcp.NewToolError(sdkmcp.CodeRateLimited, "Google Sheets or Composio rate limit reached.", "Wait briefly and retry the read call.")
		default:
			if apiErr.StatusCode >= 400 && apiErr.StatusCode < 500 {
				return sdkmcp.NewToolError(sdkmcp.CodeUpstreamRejected, fmt.Sprintf("Google Sheets rejected the request (HTTP %d).", apiErr.StatusCode), "Check the range or parameters and try again.")
			}
			return sdkmcp.NewToolError(sdkmcp.CodeUpstreamError, fmt.Sprintf("Upstream Google Sheets error (HTTP %d).", apiErr.StatusCode), "Retry the read call shortly.")
		}
	}
	var execErr *composio.ToolExecutionError
	if errors.As(err, &execErr) {
		return sdkmcp.NewToolError(sdkmcp.CodeUpstreamRejected, "Google Sheets tool reported unsuccessful execution.", "Verify the spreadsheet_id, sheet name, and range, then retry.")
	}
	var sheetsErr *sheets.ProviderError
	if errors.As(err, &sheetsErr) {
		return sdkmcp.NewToolError(sdkmcp.CodeUpstreamRejected, "Google Sheets tool returned an error.", "Verify the spreadsheet_id, sheet name, and range, then retry.")
	}
	return sdkmcp.NewToolError(sdkmcp.CodeUpstreamError, "Google Sheets request failed.", "Retry the read call shortly.")
}

// formatPreviewSingleLine renders raw on a single line without truncation,
// replacing line breaks and control characters with visible escapes so
// external text cannot forge new lines in a confirmation preview.
func formatPreviewSingleLine(raw string) string {
	var b strings.Builder
	b.Grow(len(raw))
	for _, r := range raw {
		switch r {
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			if r < 0x20 || r == 0x7f {
				fmt.Fprintf(&b, `\x%02x`, r)
			} else {
				b.WriteRune(r)
			}
		}
	}
	return b.String()
}

// maxPreviewMatrixCells caps how many cells formatPreviewMatrix serializes
// before appending an explicit omitted-cells notice (never truncating silently).
const maxPreviewMatrixCells = 200

// formatPreviewMatrix serializes a 2D cell matrix as compact single-line JSON.
// When the matrix exceeds maxPreviewMatrixCells, it includes an explicit count
// of omitted cells instead of truncating silently.
func formatPreviewMatrix(rows [][]any) string {
	if len(rows) == 0 {
		return "[]"
	}
	totalCells := 0
	for _, row := range rows {
		totalCells += len(row)
	}
	if totalCells <= maxPreviewMatrixCells {
		b, err := json.Marshal(rows)
		if err != nil {
			return "[]"
		}
		return formatPreviewSingleLine(string(b))
	}
	shown := make([][]any, 0, len(rows))
	shownCells := 0
	for _, row := range rows {
		if shownCells >= maxPreviewMatrixCells {
			break
		}
		remaining := maxPreviewMatrixCells - shownCells
		if len(row) <= remaining {
			shown = append(shown, row)
			shownCells += len(row)
		} else {
			shown = append(shown, row[:remaining])
			shownCells += remaining
		}
	}
	b, err := json.Marshal(shown)
	if err != nil {
		return "[]"
	}
	omitted := totalCells - shownCells
	return fmt.Sprintf("%s ... (%d cell(s) omitted; not shown in confirmation)", formatPreviewSingleLine(string(b)), omitted)
}

// externalFormulaFuncs lists Google Sheets formula functions that can fetch or
// exfiltrate data to external hosts when evaluated under USER_ENTERED.
var externalFormulaFuncs = []string{
	"IMPORTXML(",
	"IMPORTDATA(",
	"IMPORTHTML(",
	"IMPORTFEED(",
	"IMAGE(",
	"HYPERLINK(",
}

// formatUserEnteredFormulaWarning inspects rows when valueInputOption is
// USER_ENTERED and returns an explicit warning listing every cell starting
// with =, +, -, or @, highlighting external data formulas.
func formatUserEnteredFormulaWarning(valueInputOption string, rows [][]any) string {
	if valueInputOption != sheets.ValueInputUserEntered {
		return ""
	}
	var formulaCells []string
	var externalCells []string
	for rIdx, row := range rows {
		for cIdx, cell := range row {
			s, ok := cell.(string)
			if !ok {
				continue
			}
			trimmed := strings.TrimSpace(s)
			if trimmed == "" {
				continue
			}
			first := trimmed[0]
			if first != '=' && first != '+' && first != '-' && first != '@' {
				continue
			}
			entry := fmt.Sprintf("row %d col %d: %q", rIdx+1, cIdx+1, formatPreviewSingleLine(sdkmcp.MaskSensitiveText(s)))
			formulaCells = append(formulaCells, entry)
			upper := strings.ToUpper(trimmed)
			for _, fn := range externalFormulaFuncs {
				if strings.Contains(upper, fn) {
					externalCells = append(externalCells, entry)
					break
				}
			}
		}
	}
	if len(formulaCells) == 0 {
		return ""
	}
	msg := "Warning (USER_ENTERED): cells starting with =, +, -, or @ will be evaluated as formulas: " + strings.Join(formulaCells, "; ")
	if len(externalCells) > 0 {
		msg += ". EXTERNAL DATA FORMULA WARNING (fetches or sends data externally): " + strings.Join(externalCells, "; ")
	}
	return msg
}

// lookupDriveFolderName fetches the Google Drive folder name for folderID via
// GetDriveFileMetadata, returning verified=false when metadata cannot be read
// or does not match folderID.
func lookupDriveFolderName(ctx context.Context, bc boundClient, folderID string) (name string, verified bool) {
	res, _, err := bc.sheets.GetDriveFileMetadata(ctx, sheets.GetDriveFileMetadataParams{
		FileID: folderID,
		Fields: "id,name,mimeType",
	})
	if err != nil {
		return "", false
	}
	data, err := decodeToolData(res.Data)
	if err != nil {
		return "", false
	}
	if retID := firstNonEmptyString(data, "id"); retID != "" && retID != folderID {
		return "", false
	}
	name = firstNonEmptyString(data, "name")
	if name == "" {
		return "", false
	}
	return name, true
}

// resolveUniqueTabTitle checks title against existing worksheet tabs. When
// title already exists, it returns an error unless forceUnique is true, in
// which case it computes the next unused "title (N)" suffix.
func resolveUniqueTabTitle(title string, existing []sheetTabInfo, forceUnique bool) (finalTitle string, renamed bool, err error) {
	hasTitle := func(candidate string) bool {
		for _, tab := range existing {
			if strings.EqualFold(strings.TrimSpace(tab.title), candidate) {
				return true
			}
		}
		return false
	}
	if !hasTitle(title) {
		return title, false, nil
	}
	if !forceUnique {
		return "", false, sdkmcp.NewToolError(
			sdkmcp.CodeInvalidArguments,
			fmt.Sprintf("Worksheet tab %q already exists in this spreadsheet.", formatPreviewSingleLine(title)),
			"Choose another tab title or pass force_unique=true.",
		)
	}
	for n := 2; ; n++ {
		candidate := fmt.Sprintf("%s (%d)", title, n)
		if !hasTitle(candidate) {
			return candidate, true, nil
		}
	}
}

// formatPreviewStrings renders a string slice on a single line without truncation.
func formatPreviewStrings(items []string) string {
	if len(items) == 0 {
		return "(none)"
	}
	out := make([]string, 0, len(items))
	for _, s := range items {
		out = append(out, formatPreviewSingleLine(s))
	}
	return strings.Join(out, ", ")
}

// validateValueInputOption validates optional Google Sheets value_input_option,
// defaulting to sheets.ValueInputRaw when empty.
func validateValueInputOption(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return sheets.ValueInputRaw, nil
	}
	if trimmed != sheets.ValueInputRaw && trimmed != sheets.ValueInputUserEntered {
		return "", sdkmcp.NewToolError(
			sdkmcp.CodeInvalidArguments,
			fmt.Sprintf("Invalid \"value_input_option\" %q.", formatPreviewSingleLine(trimmed)),
			`Pass "RAW" or "USER_ENTERED".`,
		)
	}
	return trimmed, nil
}

// spreadsheetSummary holds verified metadata fetched before a write or
// destructive confirmation preview.
type spreadsheetSummary struct {
	// title is the spreadsheet's visible title.
	title string
	// sheets lists each tab's ID and title.
	sheets []sheetTabInfo
}

// sheetTabInfo holds one worksheet's numeric ID, title, and grid dimensions.
type sheetTabInfo struct {
	// id is the numeric Google Sheets sheetId.
	id int64
	// title is the visible worksheet tab name.
	title string
	// rowCount is the grid row count reported in gridProperties (0 if absent).
	rowCount int64
	// columnCount is the grid column count reported in gridProperties (0 if absent).
	columnCount int64
}

// fetchVerifiedSpreadsheet retrieves spreadsheet metadata and verifies that the
// returned spreadsheetId matches sheetID.
func fetchVerifiedSpreadsheet(ctx context.Context, bc boundClient, sheetID string) (spreadsheetSummary, error) {
	includeGrid := false
	res, _, err := bc.sheets.GetSpreadsheetInfo(ctx, sheets.GetSpreadsheetInfoParams{
		SpreadsheetID:   sheetID,
		IncludeGridData: &includeGrid,
	})
	if err != nil {
		return spreadsheetSummary{}, mapReadError(err)
	}
	data, err := decodeToolData(res.Data)
	if err != nil {
		return spreadsheetSummary{}, err
	}
	if err := verifyReturnedSpreadsheetID(sheetID, firstNonEmptyString(data, "spreadsheetId", "spreadsheet_id")); err != nil {
		return spreadsheetSummary{}, err
	}
	title := ""
	if props, ok := data["properties"].(map[string]any); ok {
		title = firstNonEmptyString(props, "title")
	}
	rawSheets := extractSlice(data, "sheets")
	tabs := make([]sheetTabInfo, 0, len(rawSheets))
	for _, entry := range rawSheets {
		m, ok := entry.(map[string]any)
		if !ok {
			continue
		}
		props, _ := m["properties"].(map[string]any)
		if props == nil {
			props = m
		}
		var tabID int64
		if num, ok := props["sheetId"].(json.Number); ok {
			if parsed, pErr := num.Int64(); pErr == nil {
				tabID = parsed
			}
		}
		var rowCount, colCount int64
		if gp, ok := props["gridProperties"].(map[string]any); ok {
			if num, ok := gp["rowCount"].(json.Number); ok {
				if parsed, pErr := num.Int64(); pErr == nil && parsed > 0 {
					rowCount = parsed
				}
			}
			if num, ok := gp["columnCount"].(json.Number); ok {
				if parsed, pErr := num.Int64(); pErr == nil && parsed > 0 {
					colCount = parsed
				}
			}
		}
		tabs = append(tabs, sheetTabInfo{
			id:          tabID,
			title:       firstNonEmptyString(props, "title", "name"),
			rowCount:    rowCount,
			columnCount: colCount,
		})
	}
	return spreadsheetSummary{title: title, sheets: tabs}, nil
}

// columnIndexToLetters converts a 0-based column index into spreadsheet column
// letters (0 -> "A", 25 -> "Z", 26 -> "AA").
func columnIndexToLetters(idx int64) string {
	n := idx + 1
	var out []byte
	for n > 0 {
		n--
		out = append(out, byte('A'+n%26))
		n /= 26
	}
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return string(out)
}

// parseA1Part parses one half of an A1 range (such as "B2", "$A$1", "C", or
// "5") into 1-based column and row numbers (0 when omitted).
func parseA1Part(part string) (col int, row int, ok bool) {
	s := strings.ReplaceAll(strings.TrimSpace(part), "$", "")
	if s == "" {
		return 0, 0, false
	}
	i := 0
	for i < len(s) {
		ch := s[i]
		if ch >= 'a' && ch <= 'z' {
			ch -= 'a' - 'A'
		}
		if ch < 'A' || ch > 'Z' {
			break
		}
		col = col*26 + int(ch-'A'+1)
		i++
	}
	for i < len(s) {
		ch := s[i]
		if ch < '0' || ch > '9' {
			return 0, 0, false
		}
		row = row*10 + int(ch-'0')
		i++
	}
	if col == 0 && row == 0 {
		return 0, 0, false
	}
	return col, row, true
}

// validateValuesFitA1Range checks that values does not exceed the explicit row
// or column bounds of rng when rng specifies bounded A1 coordinates.
func validateValuesFitA1Range(rng string, values [][]any) error {
	a1 := rng
	if idx := strings.LastIndex(a1, "!"); idx >= 0 {
		a1 = a1[idx+1:]
	}
	a1 = strings.TrimSpace(a1)
	if a1 == "" {
		return nil
	}
	parts := strings.Split(a1, ":")
	var maxRows, maxCols int
	switch len(parts) {
	case 1:
		c, r, ok := parseA1Part(parts[0])
		if !ok {
			return nil
		}
		if c > 0 {
			maxCols = 1
		}
		if r > 0 {
			maxRows = 1
		}
	case 2:
		c1, r1, ok1 := parseA1Part(parts[0])
		c2, r2, ok2 := parseA1Part(parts[1])
		if !ok1 || !ok2 {
			return nil
		}
		if c1 > 0 && c2 > 0 && c2 >= c1 {
			maxCols = c2 - c1 + 1
		}
		if r1 > 0 && r2 > 0 && r2 >= r1 {
			maxRows = r2 - r1 + 1
		}
	default:
		return nil
	}
	if maxRows > 0 && len(values) > maxRows {
		return sdkmcp.NewToolError(
			sdkmcp.CodeInvalidArguments,
			fmt.Sprintf("Values have %d row(s), which exceeds the %d-row range %q.", len(values), maxRows, formatPreviewSingleLine(rng)),
			"Expand the target range or reduce the number of rows in values.",
		)
	}
	if maxCols > 0 {
		for idx, row := range values {
			if len(row) > maxCols {
				return sdkmcp.NewToolError(
					sdkmcp.CodeInvalidArguments,
					fmt.Sprintf("Row %d has %d column(s), which exceeds the %d-column range %q.", idx+1, len(row), maxCols, formatPreviewSingleLine(rng)),
					"Expand the target range or reduce the number of columns in values.",
				)
			}
		}
	}
	return nil
}

// resolveRangeWithSheetName ensures rng identifies a worksheet name. When rng
// omits "Sheet!", it resolves the first worksheet of summary (matching Google
// Sheets default behavior) or returns an error asking for the worksheet name
// when no worksheet metadata is available.
func resolveRangeWithSheetName(rng string, summary spreadsheetSummary) (qualifiedRange, sheetName string, err error) {
	if idx := strings.LastIndex(rng, "!"); idx >= 0 {
		raw := strings.TrimSpace(rng[:idx])
		if len(raw) >= 2 && raw[0] == '\'' && raw[len(raw)-1] == '\'' {
			raw = strings.ReplaceAll(raw[1:len(raw)-1], "''", "'")
		}
		return rng, raw, nil
	}
	if len(summary.sheets) == 0 || strings.TrimSpace(summary.sheets[0].title) == "" {
		return "", "", sdkmcp.NewToolError(
			sdkmcp.CodeInvalidArguments,
			`Parameter "range" does not include a worksheet name and the default worksheet could not be determined.`,
			"Specify the worksheet name in the range, such as 'Sheet1'!A1:C3.",
		)
	}
	sheetName = summary.sheets[0].title
	escaped := strings.ReplaceAll(sheetName, "'", "''")
	return fmt.Sprintf("'%s'!%s", escaped, rng), sheetName, nil
}

// fetchVerifiedRangeFormulas retrieves formulas in rng using
// ValueRenderOption="FORMULA". When reading formulas fails, unavailable is
// returned as true so previews can warn that formulas may be present and lost.
func fetchVerifiedRangeFormulas(ctx context.Context, bc boundClient, sheetID, rng string) (formulas []string, unavailable bool) {
	res, _, err := bc.sheets.GetValues(ctx, sheets.GetValuesParams{
		SpreadsheetID:     sheetID,
		Range:             rng,
		ValueRenderOption: "FORMULA",
	})
	if err != nil {
		return nil, true
	}
	data, err := decodeToolData(res.Data)
	if err != nil {
		return nil, true
	}
	if returnedID := firstNonEmptyString(data, "spreadsheetId", "spreadsheet_id"); returnedID != "" {
		if verifyReturnedSpreadsheetID(sheetID, returnedID) != nil {
			return nil, true
		}
	}
	rows := extractMatrix(data, "values")
	for _, row := range rows {
		for _, cell := range row {
			if s, ok := cell.(string); ok && strings.HasPrefix(s, "=") {
				formulas = append(formulas, formatPreviewSingleLine(sdkmcp.MaskSensitiveText(s)))
			}
		}
	}
	return formulas, false
}

// fetchVerifiedRangeValues retrieves current values in rng for before/after
// previews and verifies the returned spreadsheetId when present.
func fetchVerifiedRangeValues(ctx context.Context, bc boundClient, sheetID, rng string) ([][]any, error) {
	res, _, err := bc.sheets.GetValues(ctx, sheets.GetValuesParams{
		SpreadsheetID: sheetID,
		Range:         rng,
	})
	if err != nil {
		return nil, mapReadError(err)
	}
	data, err := decodeToolData(res.Data)
	if err != nil {
		return nil, err
	}
	if returnedID := firstNonEmptyString(data, "spreadsheetId", "spreadsheet_id"); returnedID != "" {
		if err := verifyReturnedSpreadsheetID(sheetID, returnedID); err != nil {
			return nil, err
		}
	}
	rows := extractMatrix(data, "values")
	if len(rows) > maxReadRows {
		rows = rows[:maxReadRows]
	}
	return rows, nil
}

// mapWriteError translates an upstream error from a mutating or destructive
// tool. Timeouts, cancellations, network failures, and 5xx responses become
// uncertain_outcome (never auto-retried) pointing to checkTool.
func mapWriteError(err error, checkTool string) error {
	if err == nil {
		return nil
	}
	var toolErr *sdkmcp.ToolError
	if errors.As(err, &toolErr) {
		return toolErr
	}
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return sdkmcp.UncertainOutcomeError(err, 504, fmt.Sprintf("Inspect the spreadsheet with %s before retrying; do not repeat automatically.", checkTool))
	}
	var apiErr *composio.APIError
	if errors.As(err, &apiErr) {
		switch apiErr.StatusCode {
		case http.StatusUnauthorized:
			return sdkmcp.NewToolError(sdkmcp.CodeUpstreamUnauthorized, "Composio rejected the API key for this account.", "Check the registered Composio API key.")
		case http.StatusForbidden:
			return sdkmcp.NewToolError(sdkmcp.CodeUpstreamForbidden, "Google Sheets refused write access to this spreadsheet.", "Check that the connected account has edit permission.")
		case http.StatusNotFound:
			return sdkmcp.NewToolError(sdkmcp.CodeNotFound, "Requested spreadsheet or worksheet was not found.", fmt.Sprintf("Verify the spreadsheet with %s.", checkTool))
		case http.StatusTooManyRequests:
			return sdkmcp.NewToolError(sdkmcp.CodeRateLimited, "Google Sheets or Composio rate limit reached.", fmt.Sprintf("Wait briefly and inspect with %s before retrying.", checkTool))
		default:
			if apiErr.StatusCode >= 400 && apiErr.StatusCode < 500 {
				return sdkmcp.NewToolError(sdkmcp.CodeUpstreamRejected, fmt.Sprintf("Google Sheets rejected the write request (HTTP %d).", apiErr.StatusCode), fmt.Sprintf("Check the arguments and inspect with %s.", checkTool))
			}
			return sdkmcp.UncertainOutcomeError(err, apiErr.StatusCode, fmt.Sprintf("Upstream returned HTTP %d during a write; inspect with %s before retrying.", apiErr.StatusCode, checkTool))
		}
	}
	var execErr *composio.ToolExecutionError
	if errors.As(err, &execErr) {
		return sdkmcp.NewToolError(sdkmcp.CodeUpstreamRejected, "Google Sheets tool reported unsuccessful execution.", fmt.Sprintf("Inspect current state with %s before retrying.", checkTool))
	}
	var sheetsErr *sheets.ProviderError
	if errors.As(err, &sheetsErr) {
		return sdkmcp.NewToolError(sdkmcp.CodeUpstreamRejected, "Google Sheets tool reported unsuccessful execution.", fmt.Sprintf("Inspect current state with %s before retrying.", checkTool))
	}
	return sdkmcp.UncertainOutcomeError(err, 502, fmt.Sprintf("Write outcome is uncertain due to a transport error; inspect with %s before retrying.", checkTool))
}
