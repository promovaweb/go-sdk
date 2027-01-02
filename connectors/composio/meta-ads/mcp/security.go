package metaadsmcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	metaads "github.com/promovaweb/go-sdk/connectors/composio/meta-ads"
)

const (
	// defaultPageLimit is the default page size for list tools.
	defaultPageLimit = 25
	// maxPageLimit caps page sizes for list endpoints.
	maxPageLimit = 100
)

// resolveAccount resolves the caller's Meta Ads account and verifies connected
// account ownership on Composio before any toolkit call.
func resolveAccount(ctx context.Context, reg *AccountRegistry, call sdkmcp.ToolCall) (resolvedAccount, error) {
	alias, err := call.String("account")
	if err != nil {
		return resolvedAccount{}, err
	}
	acc, err := reg.Resolve(call.Identity.Subject, alias)
	if err != nil {
		return resolvedAccount{}, err
	}
	if err := verifyConnectedAccountOwnership(ctx, acc.Client); err != nil {
		return resolvedAccount{}, err
	}
	return acc, nil
}

// verifyConnectedAccountOwnership confirms via Composio Platform API v3.1 that
// bc.connectedAccountID belongs to bc.userID and is a Meta Ads toolkit account.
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
		if item.ID != bc.connectedAccountID || strings.TrimSpace(item.UserID) == "" || item.UserID != bc.userID {
			continue
		}
		if item.Toolkit != nil && strings.TrimSpace(item.Toolkit.Slug) != "" && !strings.EqualFold(strings.TrimSpace(item.Toolkit.Slug), metaAdsToolkitSlug) {
			return sdkmcp.NewToolError(
				"forbidden",
				fmt.Sprintf("Connected account %q is not a Meta Ads connection (toolkit=%q).", bc.connectedAccountID, item.Toolkit.Slug),
				"Register a Composio connected account for the metaads toolkit.",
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

// formatAccountDisplay formats alias and optional label for previews without
// empty parentheses when label is blank.
func formatAccountDisplay(acc resolvedAccount) string {
	if strings.TrimSpace(acc.Label) == "" {
		return sdkmcp.QuotePreviewLabel(acc.Alias)
	}
	return fmt.Sprintf("%s (%s)", sdkmcp.QuotePreviewLabel(acc.Alias), sdkmcp.QuotePreviewLabel(acc.Label))
}

// mapReadError converts Composio/Meta Ads read errors into sanitized ToolErrors.
func mapReadError(err error) error {
	var provErr *metaads.ProviderError
	if errors.As(err, &provErr) {
		return sdkmcp.UpstreamRejectionError(
			provErr.Status,
			fmt.Sprintf("Meta Ads rejected the request: %s", sdkmcp.MaskSensitiveText(provErr.Message)),
			"Verify the ad account, object ID, and permissions before trying again.",
		)
	}
	var toolErr *composio.ToolExecutionError
	if errors.As(err, &toolErr) {
		return sdkmcp.NewToolError(
			"upstream_error",
			fmt.Sprintf("Composio Meta Ads execution failed: %s", sdkmcp.MaskSensitiveText(toolErr.Error())),
			"Verify the connected account and arguments before trying again.",
		)
	}
	var apiErr *composio.APIError
	if errors.As(err, &apiErr) {
		return sdkmcp.UpstreamRejectionError(
			apiErr.StatusCode,
			fmt.Sprintf("Composio API rejected the request (HTTP %d).", apiErr.StatusCode),
			"Verify your Composio API key and connected account permissions.",
		)
	}
	return sdkmcp.NewToolError("upstream_error", "Could not reach Meta Ads via Composio.", "Verify connectivity and try again.")
}

// mapWriteError converts Composio/Meta Ads write/spend/delete errors into
// uncertain_outcome (on network/timeout/5xx/unreadable response) or a sanitized
// ToolError.
func mapWriteError(err error, checkHint string) error {
	if errors.Is(err, metaads.ErrWriteResultUncertain) {
		return sdkmcp.NewToolError("uncertain_outcome", "Meta Ads write may have succeeded but the response could not be verified.", checkHint)
	}
	statusCode := 0
	var apiErr *composio.APIError
	if errors.As(err, &apiErr) {
		statusCode = apiErr.StatusCode
	}
	var provErr *metaads.ProviderError
	if errors.As(err, &provErr) && provErr.Status > 0 {
		statusCode = provErr.Status
	}
	if uErr := sdkmcp.UncertainOutcomeError(err, statusCode, checkHint); uErr != nil {
		return uErr
	}
	return mapReadError(err)
}

// validateNumericID checks that raw is a non-empty ASCII digits-only Meta object ID.
func validateNumericID(raw, field string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", sdkmcp.NewToolError("invalid_arguments", fmt.Sprintf("Field %q is required.", field), fmt.Sprintf("Provide a numeric Meta %s.", field))
	}
	for i := range len(trimmed) {
		if trimmed[i] < '0' || trimmed[i] > '9' {
			return "", sdkmcp.NewToolError("invalid_arguments", fmt.Sprintf("Field %q must contain only digits (got %q).", field, trimmed), "Pass a numeric Meta object ID.")
		}
	}
	return trimmed, nil
}

// validateAdAccountID checks that raw is a valid Meta ad account ID ("act_123" or "123")
// and returns the normalized "act_<digits>" form.
func validateAdAccountID(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	digits := strings.TrimPrefix(trimmed, "act_")
	validDigits, err := validateNumericID(digits, "ad_account_id")
	if err != nil {
		return "", err
	}
	return "act_" + validDigits, nil
}

// validateObjectOrAccountID validates either an "act_<digits>" ad account ID or
// a numeric Meta object ID (campaign, ad set, or ad).
func validateObjectOrAccountID(raw, field string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if strings.HasPrefix(trimmed, "act_") {
		return validateAdAccountID(trimmed)
	}
	return validateNumericID(trimmed, field)
}

// parseExactDecimalMoney parses a positive decimal string (such as "50.00" for
// BRL/USD or "2000" for JPY) into a metaads.Money using exact integer
// arithmetic (zero float64). Unknown currencies, negative/zero values, or too
// many decimal places are rejected.
func parseExactDecimalMoney(raw, currency string) (metaads.Money, error) {
	normCur := strings.ToUpper(strings.TrimSpace(currency))
	offset, err := metaads.CurrencyOffset(normCur)
	if err != nil {
		return metaads.Money{}, sdkmcp.NewToolError(
			"invalid_arguments",
			fmt.Sprintf("Unsupported or unknown currency %q.", currency),
			"Provide a valid 3-letter ISO-4217 currency code supported by Meta Ads (for example, BRL, USD, EUR, JPY).",
		)
	}
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return metaads.Money{}, sdkmcp.NewToolError("invalid_arguments", "Monetary amount must not be empty.", "Pass a positive decimal string such as \"50.00\".")
	}
	if strings.HasPrefix(trimmed, "-") || strings.HasPrefix(trimmed, "+") {
		return metaads.Money{}, sdkmcp.NewToolError("invalid_arguments", fmt.Sprintf("Monetary amount %q must not have a sign.", trimmed), "Pass a positive decimal string such as \"50.00\".")
	}
	parts := strings.Split(trimmed, ".")
	if len(parts) > 2 {
		return metaads.Money{}, sdkmcp.NewToolError("invalid_arguments", fmt.Sprintf("Invalid decimal amount %q.", trimmed), "Use a dot decimal string such as \"50.00\" (no commas or currency symbols).")
	}
	majorStr := parts[0]
	if majorStr == "" {
		return metaads.Money{}, sdkmcp.NewToolError("invalid_arguments", fmt.Sprintf("Invalid decimal amount %q.", trimmed), "Include leading digits (for example, \"0.50\").")
	}
	for i := range len(majorStr) {
		if majorStr[i] < '0' || majorStr[i] > '9' {
			return metaads.Money{}, sdkmcp.NewToolError("invalid_arguments", fmt.Sprintf("Invalid decimal amount %q.", trimmed), "Use digits and optional decimal dot only (for example, \"50.00\").")
		}
	}
	major, err := strconv.ParseInt(majorStr, 10, 64)
	if err != nil {
		return metaads.Money{}, sdkmcp.NewToolError("invalid_arguments", fmt.Sprintf("Amount %q is too large.", trimmed), "Provide a smaller monetary amount.")
	}
	var minor int64
	if len(parts) == 2 {
		fracStr := parts[1]
		if fracStr == "" {
			return metaads.Money{}, sdkmcp.NewToolError("invalid_arguments", fmt.Sprintf("Invalid decimal amount %q.", trimmed), "Provide digits after the decimal point or omit the dot.")
		}
		for i := range len(fracStr) {
			if fracStr[i] < '0' || fracStr[i] > '9' {
				return metaads.Money{}, sdkmcp.NewToolError("invalid_arguments", fmt.Sprintf("Invalid decimal amount %q.", trimmed), "Use digits only after the decimal point.")
			}
		}
		if offset == 1 {
			if strings.Trim(fracStr, "0") != "" {
				return metaads.Money{}, sdkmcp.NewToolError("invalid_arguments", fmt.Sprintf("Currency %s is zero-decimal and does not accept fractional amount %q.", normCur, trimmed), fmt.Sprintf("Pass a whole number for %s (for example, \"2000\").", normCur))
			}
		} else {
			if len(fracStr) > 2 {
				return metaads.Money{}, sdkmcp.NewToolError("invalid_arguments", fmt.Sprintf("Amount %q has more than 2 decimal places for %s.", trimmed, normCur), "Use at most 2 decimal places (for example, \"50.00\").")
			}
			if len(fracStr) == 1 {
				fracStr += "0"
			}
			minor, _ = strconv.ParseInt(fracStr, 10, 64)
		}
	}
	if major > (metaads.MaxSafeMoneyUnits-minor)/offset {
		return metaads.Money{}, sdkmcp.NewToolError("invalid_arguments", fmt.Sprintf("Amount %q exceeds Meta Ads safe money limit.", trimmed), "Provide a smaller monetary amount.")
	}
	totalMinor := major*offset + minor
	m, err := metaads.NewMoney(totalMinor, normCur)
	if err != nil {
		return metaads.Money{}, sdkmcp.NewToolError("invalid_arguments", fmt.Sprintf("Invalid monetary amount %q for %s: %v", trimmed, normCur, err), "Provide a positive amount.")
	}
	return m, nil
}

// formatMinorBudget formats a Meta Graph API integer minor-unit budget string
// (like "5000") using exact integer arithmetic with currency, or "" if empty/0.
func formatMinorBudget(raw, currency string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || trimmed == "0" {
		return ""
	}
	n, err := strconv.ParseInt(trimmed, 10, 64)
	if err != nil || n <= 0 {
		return trimmed
	}
	cur := strings.ToUpper(strings.TrimSpace(currency))
	if cur == "" {
		return fmt.Sprintf("%d minor units (unknown currency)", n)
	}
	m := metaads.Money{MinorUnits: n, Currency: cur}
	return fmt.Sprintf("%s (%d minor units)", m.String(), n)
}

// formatMoneyOrNone formats *metaads.Money with minor units or "(none)".
func formatMoneyOrNone(m *metaads.Money) string {
	if m == nil {
		return "(none)"
	}
	return fmt.Sprintf("%s (%d minor units)", m.String(), m.MinorUnits)
}

// normalizePageLimit validates an optional page limit in [1, maxPageLimit].
func normalizePageLimit(limit int) (int64, error) {
	if limit == 0 {
		return defaultPageLimit, nil
	}
	if limit < 1 || limit > maxPageLimit {
		return 0, sdkmcp.NewToolError(
			"invalid_arguments",
			fmt.Sprintf("limit must be between 1 and %d (got %d).", maxPageLimit, limit),
			"Pass a limit between 1 and 100, or omit it to use the default (25).",
		)
	}
	return int64(limit), nil
}

// argString reads an optional string argument after schema validation.
func argString(call sdkmcp.ToolCall, key string) string {
	s, _ := call.String(key)
	return s
}

// argInt reads an optional integer argument after schema validation.
func argInt(call sdkmcp.ToolCall, key string) int {
	n, _ := call.Int(key)
	return n
}

// makePreview adapts a string-returning preview builder to sdkmcp.PreviewFunc.
func makePreview(fn func(context.Context, sdkmcp.ToolCall) (string, error)) sdkmcp.PreviewFunc {
	return func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
		summary, err := fn(ctx, call)
		if err != nil {
			return sdkmcp.Preview{}, err
		}
		return sdkmcp.Preview{Summary: summary}, nil
	}
}

// mustSchema marshals a JSON Schema map into json.RawMessage for sdkmcp.Tool.
func mustSchema(schema map[string]any) json.RawMessage {
	raw, err := json.Marshal(schema)
	if err != nil {
		panic(fmt.Sprintf("metaadsmcp: invalid tool input schema: %v", err))
	}
	return json.RawMessage(raw)
}

// jsonStringField extracts a trimmed string value from a map[string]json.RawMessage.
func jsonStringField(m map[string]json.RawMessage, key string) string {
	raw, ok := m[key]
	if !ok || len(raw) == 0 {
		return ""
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return strings.TrimSpace(s)
	}
	return strings.TrimSpace(string(raw))
}

// objectFieldsForType returns ONLY the Meta Graph API fields documented for
// objectType, including at least one type-identifying field (and explicit
// .limit(100) child edges when includeChildren is true). Never requests fields
// that do not exist on objectType (such as objective on AD_SET, status or
// effective_status on CUSTOM_AUDIENCE, or effective_status on AD_CREATIVE).
func objectFieldsForType(objectType string, includeChildren bool) (string, error) {
	switch strings.ToUpper(strings.TrimSpace(objectType)) {
	case "CAMPAIGN":
		if includeChildren {
			return "id,name,status,effective_status,objective,daily_budget,lifetime_budget,adsets.limit(100){id,name,status,daily_budget,lifetime_budget,ads.limit(100){id,name,status}}", nil
		}
		return "id,name,status,effective_status,objective", nil
	case "AD_SET":
		if includeChildren {
			return "id,name,status,effective_status,campaign_id,daily_budget,lifetime_budget,ads.limit(100){id,name,status}", nil
		}
		return "id,name,status,effective_status,campaign_id", nil
	case "AD":
		return "id,name,status,effective_status,adset_id,campaign_id", nil
	case "AD_CREATIVE":
		return "id,name,status,object_story_spec", nil
	case "CUSTOM_AUDIENCE":
		return "id,name,subtype", nil
	default:
		return "", sdkmcp.NewToolError(
			"invalid_arguments",
			fmt.Sprintf("Unsupported Meta object_type %q.", objectType),
			"Pass a valid object_type for this tool.",
		)
	}
}

// inferMetaObjectType determines the canonical Meta Ads object type
// (CAMPAIGN, AD_SET, AD, AD_CREATIVE, CUSTOM_AUDIENCE) from a GetObject payload.
// Returns "" when the payload does not contain enough fields to identify the type.
func inferMetaObjectType(obj map[string]json.RawMessage) string {
	if explicit := strings.ToUpper(strings.TrimSpace(jsonStringField(obj, "object_type"))); explicit != "" {
		switch explicit {
		case "CAMPAIGN", "AD_SET", "AD", "AD_CREATIVE", "CUSTOM_AUDIENCE":
			return explicit
		case "ADSET":
			return "AD_SET"
		case "ADCREATIVE":
			return "AD_CREATIVE"
		case "CUSTOMAUDIENCE":
			return "CUSTOM_AUDIENCE"
		}
	}
	if jsonStringField(obj, "adset_id") != "" {
		return "AD"
	}
	if jsonStringField(obj, "campaign_id") != "" {
		return "AD_SET"
	}
	if jsonStringField(obj, "objective") != "" {
		return "CAMPAIGN"
	}
	if raw, ok := obj["adsets"]; ok && len(raw) > 0 && strings.TrimSpace(string(raw)) != "null" {
		return "CAMPAIGN"
	}
	if raw, ok := obj["object_story_spec"]; ok && len(raw) > 0 && strings.TrimSpace(string(raw)) != "null" {
		return "AD_CREATIVE"
	}
	if jsonStringField(obj, "subtype") != "" {
		return "CUSTOM_AUDIENCE"
	}
	return ""
}

// verifyMetaObjectType ensures the real Meta object type inferred from obj
// matches expectedType, refusing both mismatches and unverifiable types.
func verifyMetaObjectType(obj map[string]json.RawMessage, expectedType string) error {
	expected := strings.ToUpper(strings.TrimSpace(expectedType))
	actual := inferMetaObjectType(obj)
	objID := jsonStringField(obj, "id")
	if actual == "" {
		return sdkmcp.NewToolError(
			"upstream_error",
			fmt.Sprintf("Could not verify real Meta object type for #%s; refusing requested %s action.", objID, expected),
			"Inspect the object with metaads_get_object before retrying.",
		)
	}
	if actual != expected {
		return sdkmcp.NewToolError(
			"invalid_arguments",
			fmt.Sprintf("Object #%s is a %s, not %s.", objID, actual, expected),
			fmt.Sprintf("Pass object_type=%q if you intend to act on this %s.", actual, actual),
		)
	}
	return nil
}

// verifyWriteConfirmation ensures a write/spend/delete operation returned a
// positive confirmation and matching object ID, returning uncertain_outcome
// otherwise so unconfirmed writes are never reported as normal success.
func verifyWriteConfirmation(confirmed bool, expectedID, gotID, action string) error {
	if !confirmed || strings.TrimSpace(gotID) == "" || (expectedID != "" && gotID != expectedID) {
		return sdkmcp.NewToolError(
			"uncertain_outcome",
			fmt.Sprintf("Meta %s response did not confirm the expected target (confirmed=%t expected=%q got=%q).", action, confirmed, expectedID, gotID),
			"Check metaads_get_object or metaads_list_campaigns before retrying.",
		)
	}
	return nil
}

// verifyWriteResult checks write confirmation and returns payload on success
// or an uncertain_outcome ToolError otherwise.
func verifyWriteResult(confirmed bool, expectedID, gotID, action string, payload map[string]any) (any, error) {
	if err := verifyWriteConfirmation(confirmed, expectedID, gotID, action); err != nil {
		return nil, err
	}
	return payload, nil
}

// fetchObjectStrict reads a Meta object via GetObject and verifies that the
// returned JSON contains an "id" matching objectID (refusing missing/mismatched
// IDs with not_found).
func fetchObjectStrict(ctx context.Context, cli *metaads.Client, objectID, fields string) (map[string]json.RawMessage, error) {
	tr, _, err := cli.GetObject(ctx, metaads.GetObjectParams{
		ObjectID: objectID,
		Fields:   fields,
	})
	if err != nil {
		return nil, mapReadError(err)
	}
	var obj map[string]json.RawMessage
	if err := tr.Decode(&obj); err != nil {
		return nil, sdkmcp.NewToolError("upstream_error", "Could not decode Meta object payload.", "Verify the object ID and try again.")
	}
	gotID := jsonStringField(obj, "id")
	if gotID == "" || gotID != objectID {
		return nil, sdkmcp.NewToolError(
			"not_found",
			fmt.Sprintf("Meta returned object ID %q for requested ID %q.", gotID, objectID),
			"Verify the object ID and ad account permissions.",
		)
	}
	return obj, nil
}

// fetchAdAccountCurrency fetches the currency code of an ad account via GetObject.
func fetchAdAccountCurrency(ctx context.Context, cli *metaads.Client, adAccountID string) (string, string, error) {
	normID, err := validateAdAccountID(adAccountID)
	if err != nil {
		return "", "", err
	}
	tr, _, err := cli.GetObject(ctx, metaads.GetObjectParams{
		ObjectID: normID,
		Fields:   "id,name,currency,timezone_name",
	})
	if err != nil {
		return "", "", mapReadError(err)
	}
	var obj map[string]json.RawMessage
	if err := tr.Decode(&obj); err != nil {
		return "", "", sdkmcp.NewToolError("upstream_error", "Could not decode Meta ad account payload.", "Verify the ad account ID and try again.")
	}
	gotID := jsonStringField(obj, "id")
	if gotID != normID && gotID != strings.TrimPrefix(normID, "act_") {
		return "", "", sdkmcp.NewToolError("not_found", fmt.Sprintf("Meta returned ad account ID %q for requested ID %q.", gotID, normID), "Verify the ad account ID.")
	}
	cur := strings.ToUpper(jsonStringField(obj, "currency"))
	if _, err := metaads.CurrencyOffset(cur); err != nil {
		return "", "", sdkmcp.NewToolError("upstream_error", fmt.Sprintf("Ad account %q has unknown or missing currency %q.", normID, cur), "Verify ad account currency settings in Meta Ads Manager.")
	}
	return cur, jsonStringField(obj, "timezone_name"), nil
}
