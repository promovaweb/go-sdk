package metaads

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode"
)

const (
	// defaultMaxPages is the default maximum number of pages fetched by
	// paginated helpers when MaxPages is omitted.
	defaultMaxPages = 50
	// maxAudienceBatchSize is Meta's maximum number of users per
	// UploadCustomAudienceUsers request.
	maxAudienceBatchSize = 10000
	// minScheduleGap is Meta's minimum duration (3 hours) between start and
	// end of a temporary budget schedule.
	minScheduleGap = 3 * time.Hour
	// scheduleGridSeconds is Meta's 15-minute alignment requirement (900s).
	scheduleGridSeconds = 900
)

// accountInfo holds account-level metadata fetched from Meta Ads before
// budget, activation, or reporting operations.
type accountInfo struct {
	// ID is the normalized "act_..." ad account ID.
	ID string
	// Currency is the ISO-4217 account currency code.
	Currency string
	// Timezone is the account timezone name.
	Timezone string
	// AttributionSpec is the raw account attribution specification, when present.
	AttributionSpec json.RawMessage
	// LogID is the Composio log ID of the GetObject call.
	LogID string
	// Raw is the raw JSON response payload.
	Raw json.RawMessage
}

// normalizeAccountID ensures an ad account ID has the "act_" prefix.
func normalizeAccountID(raw string) (string, error) {
	id := strings.TrimSpace(raw)
	if id == "" {
		return "", errors.New("metaads: account_id is required")
	}
	if strings.HasPrefix(id, "act_") {
		if len(id) == len("act_") {
			return "", errors.New("metaads: account_id must contain digits after act_")
		}
		return id, nil
	}
	return "act_" + id, nil
}

// resolveAndVerifyAccountID validates that the object returned an account_id
// and, if the caller also supplied an explicit AccountID, that both match.
func resolveAndVerifyAccountID(requested, fromObject string) (string, error) {
	objRaw := strings.TrimSpace(fromObject)
	if objRaw == "" {
		return "", fmt.Errorf("metaads: object response missing account_id: %w", ErrUnrecognizedResponse)
	}
	objAct, err := normalizeAccountID(objRaw)
	if err != nil {
		return "", err
	}
	reqRaw := strings.TrimSpace(requested)
	if reqRaw != "" {
		reqAct, reqErr := normalizeAccountID(reqRaw)
		if reqErr != nil {
			return "", reqErr
		}
		if reqAct != objAct {
			return "", fmt.Errorf("%w: requested %s, object belongs to %s", ErrAccountMismatch, reqAct, objAct)
		}
	}
	return objAct, nil
}

// verifyWriteSuccess inspects a write tool payload to confirm the provider
// accepted the mutation. Returns [ErrWriteRejected] on explicit success=false
// and [ErrWriteResultUncertain] when confirmation is missing or unrecognized.
func verifyWriteSuccess(data json.RawMessage, allowAudienceReceipt bool) error {
	obj, err := decodeJSONObject(data)
	if err != nil {
		return ErrWriteResultUncertain
	}
	if rawSucc, ok := obj["success"]; ok {
		var okBool bool
		if uErr := json.Unmarshal(rawSucc, &okBool); uErr != nil {
			return ErrWriteResultUncertain
		}
		if !okBool {
			return ErrWriteRejected
		}
		return nil
	}
	if allowAudienceReceipt {
		if rawNum, ok := obj["num_received"]; ok {
			if n, nErr := parseOptionalInt64(map[string]json.RawMessage{"num_received": rawNum}, "num_received"); nErr == nil && n != nil && *n >= 0 {
				return nil
			}
		}
	}
	return ErrWriteResultUncertain
}

// decodeJSONObject unwraps a Composio tool response into a map of raw fields.
// If the payload is wrapped under a single "result" or "data" object envelope,
// it unwraps that envelope when it is a JSON object.
func decodeJSONObject(data json.RawMessage) (map[string]json.RawMessage, error) {
	raw := unwrapToolData(data)
	if len(raw) == 0 {
		return nil, ErrUnrecognizedResponse
	}
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(raw, &obj); err != nil || obj == nil {
		return nil, ErrUnrecognizedResponse
	}
	for _, key := range []string{"result", "data"} {
		if innerRaw, ok := obj[key]; ok {
			trimmed := bytes.TrimSpace(innerRaw)
			if len(trimmed) > 0 && trimmed[0] == '{' {
				var inner map[string]json.RawMessage
				if err := json.Unmarshal(trimmed, &inner); err == nil && inner != nil {
					return inner, nil
				}
			}
		}
	}
	return obj, nil
}

// parseJSONString extracts a string or integer-as-string field from an object map.
func parseJSONString(obj map[string]json.RawMessage, key string) string {
	raw, ok := obj[key]
	if !ok {
		return ""
	}
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return ""
	}
	var s string
	if err := json.Unmarshal(trimmed, &s); err == nil {
		return s
	}
	return string(trimmed)
}

// parseOptionalInt64 extracts an integer encoded as a JSON string or JSON
// integer without passing through float64.
func parseOptionalInt64(obj map[string]json.RawMessage, key string) (*int64, error) {
	raw, ok := obj[key]
	if !ok {
		return nil, nil
	}
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil, nil
	}
	var s string
	if trimmed[0] == '"' {
		if err := json.Unmarshal(trimmed, &s); err != nil {
			return nil, fmt.Errorf("metaads: invalid string for %s: %w", key, err)
		}
		s = strings.TrimSpace(s)
		if s == "" {
			return nil, nil
		}
	} else {
		s = string(trimmed)
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("metaads: invalid integer for %s: %w", key, err)
	}
	return &n, nil
}

// parseOptionalDecimalString extracts a decimal value (such as spend) as its
// exact string representation without converting through float64.
func parseOptionalDecimalString(obj map[string]json.RawMessage, key string) *string {
	raw, ok := obj[key]
	if !ok {
		return nil
	}
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil
	}
	var s string
	if trimmed[0] == '"' {
		if err := json.Unmarshal(trimmed, &s); err != nil {
			return nil
		}
		if s == "" {
			return nil
		}
		return &s
	}
	s = string(trimmed)
	return &s
}

// fetchAccountInfo retrieves currency, timezone_name, and attribution_spec for
// an ad account via [Client.GetObject].
func (c *Client) fetchAccountInfo(ctx context.Context, accountID string) (accountInfo, error) {
	actID, err := normalizeAccountID(accountID)
	if err != nil {
		return accountInfo{}, err
	}
	tr, _, err := c.GetObject(ctx, GetObjectParams{
		ObjectID: actID,
		Fields:   "id,currency,timezone_name,attribution_spec",
	})
	info := accountInfo{
		ID:    actID,
		LogID: tr.LogID,
		Raw:   tr.Data,
	}
	if err != nil {
		return info, fmt.Errorf("metaads: read ad account %s: %w", actID, err)
	}
	obj, err := decodeJSONObject(tr.Data)
	if err != nil {
		return info, fmt.Errorf("metaads: read ad account %s: %w", actID, err)
	}
	cur := strings.ToUpper(strings.TrimSpace(parseJSONString(obj, "currency")))
	if cur == "" {
		return info, fmt.Errorf("metaads: ad account %s missing currency: %w", actID, ErrUnrecognizedResponse)
	}
	if _, err := CurrencyOffset(cur); err != nil {
		return info, fmt.Errorf("metaads: ad account %s currency: %w", actID, err)
	}
	info.Currency = cur
	info.Timezone = strings.TrimSpace(parseJSONString(obj, "timezone_name"))
	if attrRaw, ok := obj["attribution_spec"]; ok && len(bytes.TrimSpace(attrRaw)) > 0 && !bytes.Equal(bytes.TrimSpace(attrRaw), []byte("null")) {
		info.AttributionSpec = attrRaw
	}
	return info, nil
}

// ---------------------------------------------------------------------------
// 1. CreatePausedCampaign
// ---------------------------------------------------------------------------

// PausedCampaignSpec configures the campaign created in PAUSED status by
// [Client.CreatePausedCampaign].
type PausedCampaignSpec struct {
	// Name is the campaign name (passed without TrimSpace).
	Name string
	// Objective is the Meta campaign objective (for example, "OUTCOME_LEADS").
	Objective string
	// BidStrategy is the optional campaign bid strategy.
	BidStrategy string
	// DailyBudget is the optional daily budget (mutually exclusive with LifetimeBudget).
	DailyBudget *Money
	// LifetimeBudget is the optional lifetime budget (mutually exclusive with DailyBudget).
	LifetimeBudget *Money
	// SpecialAdCategories lists any applicable special ad categories.
	SpecialAdCategories []string
	// AdSetBudgetSharing controls ad set budget sharing when no campaign budget is set.
	AdSetBudgetSharing *bool
}

// PausedAdSetSpec configures the optional ad set created in PAUSED status by
// [Client.CreatePausedCampaign].
type PausedAdSetSpec struct {
	// Name is the ad set name (passed without TrimSpace).
	Name string
	// Targeting is the Meta targeting specification JSON object (required).
	Targeting json.RawMessage
	// BillingEvent is the billing event (for example, "IMPRESSIONS").
	BillingEvent string
	// OptimizationGoal is the optimization goal (for example, "LINK_CLICKS").
	OptimizationGoal string
	// BidStrategy is the optional ad set bid strategy.
	BidStrategy string
	// BidAmount is the optional bid cap in account currency minor units.
	BidAmount *Money
	// BidConstraints holds optional bid constraint JSON.
	BidConstraints json.RawMessage
	// PromotedObject holds optional promoted object JSON.
	PromotedObject json.RawMessage
	// DailyBudget is the optional ad set daily budget (mutually exclusive with LifetimeBudget).
	DailyBudget *Money
	// LifetimeBudget is the optional ad set lifetime budget (mutually exclusive with DailyBudget).
	LifetimeBudget *Money
	// StartTime is the optional ISO-8601 start timestamp.
	StartTime string
	// EndTime is the optional ISO-8601 end timestamp.
	EndTime string
}

// PausedAdSpec configures the optional ad created in PAUSED status by
// [Client.CreatePausedCampaign].
type PausedAdSpec struct {
	// Name is the ad name (passed without TrimSpace).
	Name string
	// Creative is the Meta creative specification JSON object (required).
	Creative json.RawMessage
	// BidAmount is the optional ad-level bid override in account currency minor units.
	BidAmount *Money
	// TrackingSpecs holds optional tracking specification objects.
	TrackingSpecs []json.RawMessage
}

// CreatePausedCampaignRequest is the input for [Client.CreatePausedCampaign].
type CreatePausedCampaignRequest struct {
	// AccountID is the ad account ID (with or without "act_" prefix).
	AccountID string
	// Campaign holds the required campaign configuration (always created PAUSED).
	Campaign PausedCampaignSpec
	// AdSet holds the optional ad set configuration (always created PAUSED).
	AdSet *PausedAdSetSpec
	// Ad holds the optional ad configuration (always created PAUSED; requires AdSet).
	Ad *PausedAdSpec
}

// PausedCampaignResult holds the IDs and metadata created by
// [Client.CreatePausedCampaign].
type PausedCampaignResult struct {
	// AccountID is the normalized ad account ID.
	AccountID string
	// Currency is the ad account currency code.
	Currency string
	// Timezone is the ad account timezone name.
	Timezone string
	// CampaignID is the created campaign ID.
	CampaignID string
	// AdSetID is the created ad set ID, if requested.
	AdSetID string
	// AdID is the created ad ID, if requested.
	AdID string
	// Status is always "PAUSED".
	Status string
	// LogIDs records every Composio log ID produced during the call.
	LogIDs []string
	// Raw holds the last raw JSON payload returned.
	Raw json.RawMessage
	// Raws holds all raw JSON payloads returned in order.
	Raws []json.RawMessage
}

// CreatePausedCampaign creates a campaign (and optionally an ad set and an ad)
// strictly in PAUSED status so no money is spent until explicitly activated
// with [Client.ActivateObject].
//
// All [Money] values are validated against the ad account's currency before
// any write call is executed. Each write runs once without automatic retry.
func (c *Client) CreatePausedCampaign(ctx context.Context, req CreatePausedCampaignRequest) (PausedCampaignResult, error) {
	actID, err := normalizeAccountID(req.AccountID)
	if err != nil {
		return PausedCampaignResult{}, err
	}
	if req.Campaign.Name == "" {
		return PausedCampaignResult{}, errors.New("metaads: campaign name is required")
	}
	if strings.TrimSpace(req.Campaign.Objective) == "" {
		return PausedCampaignResult{}, errors.New("metaads: campaign objective is required")
	}
	if req.Campaign.DailyBudget != nil && req.Campaign.LifetimeBudget != nil {
		return PausedCampaignResult{}, errors.New("metaads: campaign daily_budget and lifetime_budget are mutually exclusive")
	}
	if req.Ad != nil && req.AdSet == nil {
		return PausedCampaignResult{}, errors.New("metaads: ad cannot be created without an ad set")
	}
	if req.AdSet != nil {
		if req.AdSet.Name == "" {
			return PausedCampaignResult{}, errors.New("metaads: ad set name is required")
		}
		if len(bytes.TrimSpace(req.AdSet.Targeting)) == 0 {
			return PausedCampaignResult{}, errors.New("metaads: ad set targeting is required")
		}
		if strings.TrimSpace(req.AdSet.BillingEvent) == "" {
			return PausedCampaignResult{}, errors.New("metaads: ad set billing_event is required")
		}
		if strings.TrimSpace(req.AdSet.OptimizationGoal) == "" {
			return PausedCampaignResult{}, errors.New("metaads: ad set optimization_goal is required")
		}
		if req.AdSet.DailyBudget != nil && req.AdSet.LifetimeBudget != nil {
			return PausedCampaignResult{}, errors.New("metaads: ad set daily_budget and lifetime_budget are mutually exclusive")
		}
	}
	if req.Ad != nil {
		if req.Ad.Name == "" {
			return PausedCampaignResult{}, errors.New("metaads: ad name is required")
		}
		if len(bytes.TrimSpace(req.Ad.Creative)) == 0 {
			return PausedCampaignResult{}, errors.New("metaads: ad creative is required")
		}
	}

	acct, err := c.fetchAccountInfo(ctx, actID)
	out := PausedCampaignResult{
		AccountID: actID,
		Status:    "PAUSED",
		LogIDs:    appendNonEmpty(nil, acct.LogID),
		Raw:       acct.Raw,
		Raws:      appendRaw(nil, acct.Raw),
	}
	if err != nil {
		return out, err
	}
	out.Currency = acct.Currency
	out.Timezone = acct.Timezone

	for _, m := range []*Money{req.Campaign.DailyBudget, req.Campaign.LifetimeBudget} {
		if mErr := validateMoneyForAccount(m, acct.Currency); mErr != nil {
			return out, mErr
		}
	}
	if req.AdSet != nil {
		for _, m := range []*Money{req.AdSet.DailyBudget, req.AdSet.LifetimeBudget, req.AdSet.BidAmount} {
			if mErr := validateMoneyForAccount(m, acct.Currency); mErr != nil {
				return out, mErr
			}
		}
	}
	if req.Ad != nil {
		if mErr := validateMoneyForAccount(req.Ad.BidAmount, acct.Currency); mErr != nil {
			return out, mErr
		}
	}

	// Step 1: Create Campaign (PAUSED).
	campParams := CreateCampaignParams{
		AccountID:                   actID,
		Name:                        req.Campaign.Name,
		Objective:                   strings.TrimSpace(req.Campaign.Objective),
		Status:                      "PAUSED",
		BidStrategy:                 strings.TrimSpace(req.Campaign.BidStrategy),
		SpecialAdCategories:         req.Campaign.SpecialAdCategories,
		IsAdsetBudgetSharingEnabled: req.Campaign.AdSetBudgetSharing,
	}
	if req.Campaign.DailyBudget != nil {
		v := float64(req.Campaign.DailyBudget.MinorUnits)
		campParams.DailyBudget = &v
	}
	if req.Campaign.LifetimeBudget != nil {
		v := float64(req.Campaign.LifetimeBudget.MinorUnits)
		campParams.LifetimeBudget = &v
	}
	campRes, _, err := c.CreateCampaign(ctx, campParams)
	out.LogIDs = appendNonEmpty(out.LogIDs, campRes.LogID)
	out.Raw = campRes.Data
	out.Raws = appendRaw(out.Raws, campRes.Data)
	if err != nil {
		return out, fmt.Errorf("metaads: create campaign: %w", err)
	}
	campID, err := extractObjectID(campRes.Data)
	if err != nil {
		return out, fmt.Errorf("metaads: create campaign: %w", err)
	}
	out.CampaignID = campID

	// Step 2: Optional Ad Set (PAUSED).
	if req.AdSet == nil {
		return out, nil
	}
	adSetParams := CreateAdSetParams{
		AccountID:        actID,
		CampaignID:       campID,
		Name:             req.AdSet.Name,
		Status:           "PAUSED",
		Targeting:        req.AdSet.Targeting,
		BillingEvent:     strings.TrimSpace(req.AdSet.BillingEvent),
		OptimizationGoal: strings.TrimSpace(req.AdSet.OptimizationGoal),
		BidStrategy:      strings.TrimSpace(req.AdSet.BidStrategy),
		BidConstraints:   req.AdSet.BidConstraints,
		PromotedObject:   req.AdSet.PromotedObject,
		StartTime:        strings.TrimSpace(req.AdSet.StartTime),
		EndTime:          strings.TrimSpace(req.AdSet.EndTime),
	}
	if req.AdSet.DailyBudget != nil {
		v := float64(req.AdSet.DailyBudget.MinorUnits)
		adSetParams.DailyBudget = &v
	}
	if req.AdSet.LifetimeBudget != nil {
		v := float64(req.AdSet.LifetimeBudget.MinorUnits)
		adSetParams.LifetimeBudget = &v
	}
	if req.AdSet.BidAmount != nil {
		v := req.AdSet.BidAmount.MinorUnits
		adSetParams.BidAmount = &v
	}
	adSetRes, _, err := c.CreateAdSet(ctx, adSetParams)
	out.LogIDs = appendNonEmpty(out.LogIDs, adSetRes.LogID)
	out.Raw = adSetRes.Data
	out.Raws = appendRaw(out.Raws, adSetRes.Data)
	if err != nil {
		return out, fmt.Errorf("metaads: create ad set (campaign %s already created): %w", campID, err)
	}
	adSetID, err := extractObjectID(adSetRes.Data)
	if err != nil {
		return out, fmt.Errorf("metaads: create ad set (campaign %s already created): %w", campID, err)
	}
	out.AdSetID = adSetID

	// Step 3: Optional Ad (PAUSED).
	if req.Ad == nil {
		return out, nil
	}
	adParams := CreateAdParams{
		AdAccountID:   actID,
		AdSetID:       adSetID,
		Name:          req.Ad.Name,
		Status:        "PAUSED",
		Creative:      req.Ad.Creative,
		TrackingSpecs: req.Ad.TrackingSpecs,
	}
	if req.Ad.BidAmount != nil {
		v := req.Ad.BidAmount.MinorUnits
		adParams.BidAmount = &v
	}
	adRes, _, err := c.CreateAd(ctx, adParams)
	out.LogIDs = appendNonEmpty(out.LogIDs, adRes.LogID)
	out.Raw = adRes.Data
	out.Raws = appendRaw(out.Raws, adRes.Data)
	if err != nil {
		return out, fmt.Errorf("metaads: create ad (campaign %s, ad set %s already created): %w", campID, adSetID, err)
	}
	adID, err := extractObjectID(adRes.Data)
	if err != nil {
		return out, fmt.Errorf("metaads: create ad (campaign %s, ad set %s already created): %w", campID, adSetID, err)
	}
	out.AdID = adID
	return out, nil
}

// ---------------------------------------------------------------------------
// 2. ActivateObject and PauseObject
// ---------------------------------------------------------------------------

// ChildAdSummary describes a child ad inspected during an activation preview.
type ChildAdSummary struct {
	// ID is the child ad ID.
	ID string
	// Name is the child ad name.
	Name string
	// Status is the configured ad status.
	Status string
	// EffectiveStatus is the effective delivery status.
	EffectiveStatus string
	// WillSpend reports whether activating the parent causes this ad to spend.
	WillSpend bool
}

// ChildAdSetBudget describes a child ad set and its budget/ads inspected
// during a campaign activation preview.
type ChildAdSetBudget struct {
	// ID is the child ad set ID.
	ID string
	// Name is the child ad set name.
	Name string
	// Status is the configured ad set status.
	Status string
	// EffectiveStatus is the effective delivery status.
	EffectiveStatus string
	// DailyBudget is the ad set daily budget, if configured.
	DailyBudget *Money
	// LifetimeBudget is the ad set lifetime budget, if configured.
	LifetimeBudget *Money
	// StartTime is the ad set start time, if configured.
	StartTime string
	// EndTime is the ad set end time, if configured.
	EndTime string
	// WillSpend reports whether activating the parent campaign causes this ad set to spend.
	WillSpend bool
	// Ads lists the child ads belonging to this ad set.
	Ads []ChildAdSummary
}

// ActivateObjectRequest is the input for [Client.ActivateObject].
type ActivateObjectRequest struct {
	// ObjectID is the numeric ID of the campaign, ad set, or ad.
	ObjectID string
	// ObjectType must be "CAMPAIGN", "AD_SET", or "AD".
	ObjectType string
	// AccountID is optional; if omitted, it is resolved from the object's account_id.
	AccountID string
	// DryRun previews budgets, schedule, and child spend impact without activating.
	DryRun bool
	// ConfirmActivation must be true when DryRun is false.
	ConfirmActivation bool
}

// ParentObjectSummary describes a parent campaign or ad set inspected when
// previewing a standalone ad activation.
type ParentObjectSummary struct {
	// ID is the parent object ID.
	ID string
	// Name is the parent object name.
	Name string
	// Status is the configured parent status.
	Status string
	// EffectiveStatus is the effective delivery status.
	EffectiveStatus string
	// DailyBudget is the parent daily budget, if configured.
	DailyBudget *Money
	// LifetimeBudget is the parent lifetime budget, if configured.
	LifetimeBudget *Money
	// SpendCap is the parent spend cap (campaign only), if configured.
	SpendCap *Money
	// StartTime is the parent start time, if configured.
	StartTime string
	// EndTime is the parent end/stop time, if configured.
	EndTime string
}

// ActivationResult holds the pre-activation budget/schedule preview and the
// activation status from [Client.ActivateObject].
type ActivationResult struct {
	// ObjectID is the target Meta object ID.
	ObjectID string
	// ObjectType is "CAMPAIGN", "AD_SET", or "AD".
	ObjectType string
	// Name is the target object name.
	Name string
	// PreviousStatus is the status before activation.
	PreviousStatus string
	// NewStatus is the status after the call ("ACTIVE" when activated).
	NewStatus string
	// Currency is the ad account currency code.
	Currency string
	// Timezone is the ad account timezone name.
	Timezone string
	// DailyBudget is the object-level daily budget, if configured.
	DailyBudget *Money
	// LifetimeBudget is the object-level lifetime budget, if configured.
	LifetimeBudget *Money
	// SpendCap is the object-level spend cap, if configured.
	SpendCap *Money
	// StartTime is the object start time, if configured.
	StartTime string
	// EndTime is the object end/stop time, if configured.
	EndTime string
	// ChildAdSets lists child ad sets and their budgets when ObjectType is CAMPAIGN.
	ChildAdSets []ChildAdSetBudget
	// ChildAds lists child ads when ObjectType is AD_SET.
	ChildAds []ChildAdSummary
	// ParentCampaign holds the parent campaign summary when ObjectType is AD.
	ParentCampaign *ParentObjectSummary
	// ParentAdSet holds the parent ad set summary when ObjectType is AD.
	ParentAdSet *ParentObjectSummary
	// EffectiveBudgetSource is "ad_set" or "campaign" for standalone AD activations.
	EffectiveBudgetSource string
	// EffectiveDailyBudget is the daily budget feeding a standalone AD, if any.
	EffectiveDailyBudget *Money
	// EffectiveLifetimeBudget is the lifetime budget feeding a standalone AD, if any.
	EffectiveLifetimeBudget *Money
	// WillSpendIDs lists IDs of child ad sets/ads (or the ad itself) that will start spending.
	WillSpendIDs []string
	// PausedChildren lists IDs of child ad sets/ads (or paused parents for AD) that prevent spend.
	PausedChildren []string
	// Activated reports whether SetAdObjectStatus(ACTIVE) succeeded with confirmation.
	Activated bool
	// LogIDs records every Composio log ID produced during the call.
	LogIDs []string
	// Raw holds the last raw JSON payload returned.
	Raw json.RawMessage
	// Raws holds all raw JSON payloads returned in order.
	Raws []json.RawMessage
}

// ActivateObject previews the object's budget, schedule, and child ad sets/ads
// (reporting which children will actually start spending and which remain
// paused) before setting its status to ACTIVE.
//
// When DryRun is false, ConfirmActivation must be true. If child ad sets or
// ads cannot be read completely (for example, truncated pagination), activation
// is refused with [ErrIncompleteActivationPreview].
func (c *Client) ActivateObject(ctx context.Context, req ActivateObjectRequest) (ActivationResult, error) {
	objID := strings.TrimSpace(req.ObjectID)
	if objID == "" {
		return ActivationResult{}, errors.New("metaads: object_id is required")
	}
	objType := strings.ToUpper(strings.TrimSpace(req.ObjectType))
	var fields string
	switch objType {
	case "CAMPAIGN":
		fields = "id,name,status,effective_status,daily_budget,lifetime_budget,spend_cap,start_time,stop_time,end_time,account_id,adsets.limit(500){id,name,status,effective_status,daily_budget,lifetime_budget,start_time,end_time,ads.limit(500){id,name,status,effective_status}}"
	case "AD_SET":
		fields = "id,name,status,effective_status,daily_budget,lifetime_budget,start_time,end_time,account_id,ads.limit(500){id,name,status,effective_status}"
	case "AD":
		fields = "id,name,status,effective_status,account_id,adset_id,campaign_id"
	default:
		return ActivationResult{}, fmt.Errorf("metaads: invalid object_type %q (expected CAMPAIGN, AD_SET, or AD)", req.ObjectType)
	}
	if !req.DryRun && !req.ConfirmActivation {
		return ActivationResult{}, ErrActivationConfirmationRequired
	}

	objRes, _, err := c.GetObject(ctx, GetObjectParams{
		ObjectID: objID,
		Fields:   fields,
	})
	out := ActivationResult{
		ObjectID:   objID,
		ObjectType: objType,
		LogIDs:     appendNonEmpty(nil, objRes.LogID),
		Raw:        objRes.Data,
		Raws:       appendRaw(nil, objRes.Data),
	}
	if err != nil {
		return out, fmt.Errorf("metaads: preview %s %s: %w", objType, objID, err)
	}
	obj, err := decodeJSONObject(objRes.Data)
	if err != nil {
		return out, fmt.Errorf("metaads: preview %s %s: %w", objType, objID, err)
	}
	out.Name = parseJSONString(obj, "name")
	out.PreviousStatus = strings.ToUpper(strings.TrimSpace(parseJSONString(obj, "status")))
	out.StartTime = parseJSONString(obj, "start_time")
	out.EndTime = parseJSONString(obj, "end_time")
	if out.EndTime == "" {
		out.EndTime = parseJSONString(obj, "stop_time")
	}

	acctID, err := resolveAndVerifyAccountID(req.AccountID, parseJSONString(obj, "account_id"))
	if err != nil {
		return out, err
	}
	acct, err := c.fetchAccountInfo(ctx, acctID)
	out.LogIDs = appendNonEmpty(out.LogIDs, acct.LogID)
	out.Raws = appendRaw(out.Raws, acct.Raw)
	if err != nil {
		return out, err
	}
	out.Currency = acct.Currency
	out.Timezone = acct.Timezone

	if out.DailyBudget, err = parseOptionalMoneyString(parseJSONString(obj, "daily_budget"), acct.Currency); err != nil {
		return out, err
	}
	if out.LifetimeBudget, err = parseOptionalMoneyString(parseJSONString(obj, "lifetime_budget"), acct.Currency); err != nil {
		return out, err
	}
	if out.SpendCap, err = parseOptionalMoneyString(parseJSONString(obj, "spend_cap"), acct.Currency); err != nil {
		return out, err
	}

	switch objType {
	case "CAMPAIGN":
		adSets, willSpend, paused, childErr := c.resolveCampaignChildren(ctx, obj, objID, acct.ID, acct.Currency, &out)
		if childErr != nil {
			return out, childErr
		}
		out.ChildAdSets = adSets
		out.WillSpendIDs = willSpend
		out.PausedChildren = paused
	case "AD_SET":
		ads, willSpend, paused, childErr := c.resolveAdSetChildren(ctx, obj, objID, acct.ID, &out, nil)
		if childErr != nil {
			return out, childErr
		}
		out.ChildAds = ads
		out.WillSpendIDs = willSpend
		out.PausedChildren = paused
	case "AD":
		if parentErr := c.resolveAdParents(ctx, obj, objID, acct.Currency, &out); parentErr != nil {
			return out, parentErr
		}
	}

	if req.DryRun {
		out.NewStatus = out.PreviousStatus
		return out, nil
	}

	actRes, _, err := c.SetAdObjectStatus(ctx, SetAdObjectStatusParams{
		ObjectID: objID,
		Status:   "ACTIVE",
	})
	out.LogIDs = appendNonEmpty(out.LogIDs, actRes.LogID)
	out.Raw = actRes.Data
	out.Raws = appendRaw(out.Raws, actRes.Data)
	if err != nil {
		return out, fmt.Errorf("metaads: activate %s %s: %w", objType, objID, err)
	}
	if err := verifyWriteSuccess(actRes.Data, false); err != nil {
		return out, fmt.Errorf("metaads: activate %s %s: %w", objType, objID, err)
	}
	out.NewStatus = "ACTIVE"
	out.Activated = true
	return out, nil
}

// graphEdge represents a nested Graph API connection edge ({data, paging}).
type graphEdge struct {
	// Data holds the edge items returned on this page.
	Data []json.RawMessage `json:"data"`
	// Paging holds pagination metadata if more pages exist.
	Paging *struct {
		Next string `json:"next"`
	} `json:"paging"`
}

// resolveCampaignChildren reads child ad sets and their ads from obj, falling
// back to ListAdSets / ListAds when Meta omits an empty edge. Refuses with
// [ErrIncompleteActivationPreview] if any edge is truncated or unreadable.
func (c *Client) resolveCampaignChildren(ctx context.Context, obj map[string]json.RawMessage, campaignID, accountID, currency string, out *ActivationResult) ([]ChildAdSetBudget, []string, []string, error) {
	var rawSets []json.RawMessage
	if rawEdge, ok := obj["adsets"]; ok {
		var edge graphEdge
		if err := json.Unmarshal(rawEdge, &edge); err != nil || edge.Data == nil {
			return nil, nil, nil, fmt.Errorf("%w: invalid adsets edge", ErrIncompleteActivationPreview)
		}
		if edge.Paging != nil && strings.TrimSpace(edge.Paging.Next) != "" {
			return nil, nil, nil, fmt.Errorf("%w: campaign has more ad sets than returned in one page", ErrIncompleteActivationPreview)
		}
		rawSets = edge.Data
	} else {
		// Meta omitted the adsets edge; confirm via ListAdSets.
		listRes, _, err := c.ListAdSets(ctx, ListAdSetsParams{
			AdAccountID: accountID,
			Fields:      "id,name,status,effective_status,daily_budget,lifetime_budget,start_time,end_time,campaign_id",
		})
		out.LogIDs = appendNonEmpty(out.LogIDs, listRes.LogID)
		out.Raws = appendRaw(out.Raws, listRes.Data)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("%w: list ad sets fallback failed: %w", ErrIncompleteActivationPreview, err)
		}
		items, hasNext, err := decodeCompleteEdge(listRes.Data)
		if err != nil || hasNext {
			return nil, nil, nil, fmt.Errorf("%w: incomplete ad sets fallback list", ErrIncompleteActivationPreview)
		}
		for _, item := range items {
			var m map[string]json.RawMessage
			if err := json.Unmarshal(item, &m); err != nil || m == nil {
				return nil, nil, nil, fmt.Errorf("%w: invalid ad set item in fallback", ErrIncompleteActivationPreview)
			}
			if parseJSONString(m, "campaign_id") == campaignID {
				rawSets = append(rawSets, item)
			}
		}
	}

	var adsCache map[string][]ChildAdSummary
	adSets := make([]ChildAdSetBudget, 0, len(rawSets))
	var willSpend []string
	var paused []string
	for _, rawSet := range rawSets {
		var setObj map[string]json.RawMessage
		if err := json.Unmarshal(rawSet, &setObj); err != nil || setObj == nil {
			return nil, nil, nil, fmt.Errorf("%w: invalid child ad set item", ErrIncompleteActivationPreview)
		}
		setID := parseJSONString(setObj, "id")
		setStatus := strings.ToUpper(strings.TrimSpace(parseJSONString(setObj, "status")))
		daily, err := parseOptionalMoneyString(parseJSONString(setObj, "daily_budget"), currency)
		if err != nil {
			return nil, nil, nil, err
		}
		lifetime, err := parseOptionalMoneyString(parseJSONString(setObj, "lifetime_budget"), currency)
		if err != nil {
			return nil, nil, nil, err
		}
		ads, _, _, err := c.resolveAdSetChildren(ctx, setObj, setID, accountID, out, &adsCache)
		if err != nil {
			return nil, nil, nil, err
		}

		setActive := setStatus == "ACTIVE"
		hasActiveAd := false
		for i := range ads {
			if setActive && ads[i].Status == "ACTIVE" {
				ads[i].WillSpend = true
				hasActiveAd = true
				willSpend = append(willSpend, ads[i].ID)
			} else {
				ads[i].WillSpend = false
				paused = append(paused, ads[i].ID)
			}
		}

		setWillSpend := setActive && hasActiveAd
		if setWillSpend {
			willSpend = append(willSpend, setID)
		} else {
			paused = append(paused, setID)
		}

		adSets = append(adSets, ChildAdSetBudget{
			ID:              setID,
			Name:            parseJSONString(setObj, "name"),
			Status:          setStatus,
			EffectiveStatus: strings.ToUpper(strings.TrimSpace(parseJSONString(setObj, "effective_status"))),
			DailyBudget:     daily,
			LifetimeBudget:  lifetime,
			StartTime:       parseJSONString(setObj, "start_time"),
			EndTime:         parseJSONString(setObj, "end_time"),
			WillSpend:       setWillSpend,
			Ads:             ads,
		})
	}
	return adSets, willSpend, paused, nil
}

// resolveAdSetChildren reads child ads from obj, falling back to ListAds when
// Meta omits an empty ads edge.
func (c *Client) resolveAdSetChildren(ctx context.Context, obj map[string]json.RawMessage, adSetID, accountID string, out *ActivationResult, cachePtr *map[string][]ChildAdSummary) ([]ChildAdSummary, []string, []string, error) {
	var ads []ChildAdSummary
	if rawEdge, ok := obj["ads"]; ok {
		var edge graphEdge
		if err := json.Unmarshal(rawEdge, &edge); err != nil || edge.Data == nil {
			return nil, nil, nil, fmt.Errorf("%w: invalid ads edge", ErrIncompleteActivationPreview)
		}
		if edge.Paging != nil && strings.TrimSpace(edge.Paging.Next) != "" {
			return nil, nil, nil, fmt.Errorf("%w: ad set has more ads than returned in one page", ErrIncompleteActivationPreview)
		}
		ads = make([]ChildAdSummary, 0, len(edge.Data))
		for _, rawAd := range edge.Data {
			var adObj map[string]json.RawMessage
			if err := json.Unmarshal(rawAd, &adObj); err != nil || adObj == nil {
				return nil, nil, nil, fmt.Errorf("%w: invalid child ad item", ErrIncompleteActivationPreview)
			}
			adStatus := strings.ToUpper(strings.TrimSpace(parseJSONString(adObj, "status")))
			ads = append(ads, ChildAdSummary{
				ID:              parseJSONString(adObj, "id"),
				Name:            parseJSONString(adObj, "name"),
				Status:          adStatus,
				EffectiveStatus: strings.ToUpper(strings.TrimSpace(parseJSONString(adObj, "effective_status"))),
			})
		}
	} else {
		var byAdSet map[string][]ChildAdSummary
		if cachePtr != nil && *cachePtr != nil {
			byAdSet = *cachePtr
		} else {
			limit := int64(100)
			listRes, _, err := c.ListAds(ctx, ListAdsParams{
				AdAccountID: accountID,
				Fields:      "id,name,status,effective_status,adset_id",
				Limit:       &limit,
			})
			out.LogIDs = appendNonEmpty(out.LogIDs, listRes.LogID)
			out.Raws = appendRaw(out.Raws, listRes.Data)
			if err != nil {
				return nil, nil, nil, fmt.Errorf("%w: list ads fallback failed: %w", ErrIncompleteActivationPreview, err)
			}
			items, hasNext, err := decodeCompleteEdge(listRes.Data)
			if err != nil || hasNext {
				return nil, nil, nil, fmt.Errorf("%w: incomplete ads fallback list", ErrIncompleteActivationPreview)
			}
			byAdSet = make(map[string][]ChildAdSummary)
			for _, item := range items {
				var adObj map[string]json.RawMessage
				if err := json.Unmarshal(item, &adObj); err != nil || adObj == nil {
					return nil, nil, nil, fmt.Errorf("%w: invalid ad item in fallback", ErrIncompleteActivationPreview)
				}
				parentSet := parseJSONString(adObj, "adset_id")
				adStatus := strings.ToUpper(strings.TrimSpace(parseJSONString(adObj, "status")))
				byAdSet[parentSet] = append(byAdSet[parentSet], ChildAdSummary{
					ID:              parseJSONString(adObj, "id"),
					Name:            parseJSONString(adObj, "name"),
					Status:          adStatus,
					EffectiveStatus: strings.ToUpper(strings.TrimSpace(parseJSONString(adObj, "effective_status"))),
				})
			}
			if cachePtr != nil {
				*cachePtr = byAdSet
			}
		}
		ads = append([]ChildAdSummary(nil), byAdSet[adSetID]...)
	}

	var willSpend []string
	var paused []string
	for i := range ads {
		if ads[i].Status == "ACTIVE" {
			ads[i].WillSpend = true
			willSpend = append(willSpend, ads[i].ID)
		} else {
			ads[i].WillSpend = false
			paused = append(paused, ads[i].ID)
		}
	}
	return ads, willSpend, paused, nil
}

// resolveAdParents reads the parent ad set and parent campaign of a standalone
// ad so ActivateObject reports whether activating the ad will actually spend
// and which budget feeds it.
func (c *Client) resolveAdParents(ctx context.Context, adObj map[string]json.RawMessage, adID, currency string, out *ActivationResult) error {
	adSetID := strings.TrimSpace(parseJSONString(adObj, "adset_id"))
	campID := strings.TrimSpace(parseJSONString(adObj, "campaign_id"))
	if adSetID == "" || campID == "" {
		return fmt.Errorf("%w: ad response missing adset_id or campaign_id", ErrIncompleteActivationPreview)
	}

	setRes, _, err := c.GetObject(ctx, GetObjectParams{
		ObjectID: adSetID,
		Fields:   "id,name,status,effective_status,daily_budget,lifetime_budget,start_time,end_time,account_id",
	})
	out.LogIDs = appendNonEmpty(out.LogIDs, setRes.LogID)
	out.Raws = appendRaw(out.Raws, setRes.Data)
	if err != nil {
		return fmt.Errorf("%w: read parent ad set %s: %w", ErrIncompleteActivationPreview, adSetID, err)
	}
	setSummary, err := decodeParentSummary(setRes.Data, adSetID, currency)
	if err != nil {
		return fmt.Errorf("%w: read parent ad set %s: %w", ErrIncompleteActivationPreview, adSetID, err)
	}

	campRes, _, err := c.GetObject(ctx, GetObjectParams{
		ObjectID: campID,
		Fields:   "id,name,status,effective_status,daily_budget,lifetime_budget,spend_cap,start_time,stop_time,end_time,account_id",
	})
	out.LogIDs = appendNonEmpty(out.LogIDs, campRes.LogID)
	out.Raws = appendRaw(out.Raws, campRes.Data)
	if err != nil {
		return fmt.Errorf("%w: read parent campaign %s: %w", ErrIncompleteActivationPreview, campID, err)
	}
	campSummary, err := decodeParentSummary(campRes.Data, campID, currency)
	if err != nil {
		return fmt.Errorf("%w: read parent campaign %s: %w", ErrIncompleteActivationPreview, campID, err)
	}

	out.ParentAdSet = setSummary
	out.ParentCampaign = campSummary
	if setSummary.DailyBudget != nil || setSummary.LifetimeBudget != nil {
		out.EffectiveBudgetSource = "ad_set"
		out.EffectiveDailyBudget = setSummary.DailyBudget
		out.EffectiveLifetimeBudget = setSummary.LifetimeBudget
	} else if campSummary.DailyBudget != nil || campSummary.LifetimeBudget != nil {
		out.EffectiveBudgetSource = "campaign"
		out.EffectiveDailyBudget = campSummary.DailyBudget
		out.EffectiveLifetimeBudget = campSummary.LifetimeBudget
	}

	if campSummary.Status == "ACTIVE" && setSummary.Status == "ACTIVE" {
		out.WillSpendIDs = []string{adID}
	} else {
		if campSummary.Status != "ACTIVE" {
			out.PausedChildren = append(out.PausedChildren, campID)
		}
		if setSummary.Status != "ACTIVE" {
			out.PausedChildren = append(out.PausedChildren, adSetID)
		}
	}
	return nil
}

// decodeParentSummary decodes a parent campaign or ad set GetObject payload.
func decodeParentSummary(data json.RawMessage, fallbackID, currency string) (*ParentObjectSummary, error) {
	obj, err := decodeJSONObject(data)
	if err != nil {
		return nil, err
	}
	daily, err := parseOptionalMoneyString(parseJSONString(obj, "daily_budget"), currency)
	if err != nil {
		return nil, err
	}
	lifetime, err := parseOptionalMoneyString(parseJSONString(obj, "lifetime_budget"), currency)
	if err != nil {
		return nil, err
	}
	spendCap, err := parseOptionalMoneyString(parseJSONString(obj, "spend_cap"), currency)
	if err != nil {
		return nil, err
	}
	endTime := parseJSONString(obj, "end_time")
	if endTime == "" {
		endTime = parseJSONString(obj, "stop_time")
	}
	id := parseJSONString(obj, "id")
	if id == "" {
		id = fallbackID
	}
	return &ParentObjectSummary{
		ID:              id,
		Name:            parseJSONString(obj, "name"),
		Status:          strings.ToUpper(strings.TrimSpace(parseJSONString(obj, "status"))),
		EffectiveStatus: strings.ToUpper(strings.TrimSpace(parseJSONString(obj, "effective_status"))),
		DailyBudget:     daily,
		LifetimeBudget:  lifetime,
		SpendCap:        spendCap,
		StartTime:       parseJSONString(obj, "start_time"),
		EndTime:         endTime,
	}, nil
}

// decodeCompleteEdge parses a list response and reports whether paging.next is present.
func decodeCompleteEdge(data json.RawMessage) ([]json.RawMessage, bool, error) {
	raw := unwrapToolData(data)
	if len(raw) == 0 {
		return nil, false, ErrUnrecognizedResponse
	}
	var env struct {
		Result json.RawMessage   `json:"result"`
		Data   []json.RawMessage `json:"data"`
		Paging *struct {
			Next string `json:"next"`
		} `json:"paging"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, false, ErrUnrecognizedResponse
	}
	if len(bytes.TrimSpace(env.Result)) > 0 && bytes.TrimSpace(env.Result)[0] == '{' {
		return decodeCompleteEdge(env.Result)
	}
	if env.Data == nil {
		return nil, false, ErrUnrecognizedResponse
	}
	hasNext := env.Paging != nil && strings.TrimSpace(env.Paging.Next) != ""
	return env.Data, hasNext, nil
}

// PauseObjectRequest is the input for [Client.PauseObject].
type PauseObjectRequest struct {
	// ObjectID is the numeric ID of the campaign, ad set, or ad to pause.
	ObjectID string
}

// StatusChangeResult is returned by [Client.PauseObject].
type StatusChangeResult struct {
	// ObjectID is the updated Meta object ID.
	ObjectID string
	// Status is the new status ("PAUSED").
	Status string
	// LogID is the Composio execution log ID.
	LogID string
	// Raw is the raw JSON response payload.
	Raw json.RawMessage
}

// PauseObject sets a campaign, ad set, or ad to PAUSED in a single attempt.
func (c *Client) PauseObject(ctx context.Context, req PauseObjectRequest) (StatusChangeResult, error) {
	objID := strings.TrimSpace(req.ObjectID)
	if objID == "" {
		return StatusChangeResult{}, errors.New("metaads: object_id is required")
	}
	tr, _, err := c.SetAdObjectStatus(ctx, SetAdObjectStatusParams{
		ObjectID: objID,
		Status:   "PAUSED",
	})
	out := StatusChangeResult{
		ObjectID: objID,
		LogID:    tr.LogID,
		Raw:      tr.Data,
	}
	if err != nil {
		return out, fmt.Errorf("metaads: pause %s: %w", objID, err)
	}
	if err := verifyWriteSuccess(tr.Data, false); err != nil {
		return out, fmt.Errorf("metaads: pause %s: %w", objID, err)
	}
	out.Status = "PAUSED"
	return out, nil
}

// ---------------------------------------------------------------------------
// 3. AdjustBudget
// ---------------------------------------------------------------------------

// BudgetScheduleInput configures a temporary budget increase via
// [Client.CreateAdObjectBudgetSchedule] (supported for CBO campaigns and ad sets).
type BudgetScheduleInput struct {
	// StartTime must be in the future and aligned to a 15-minute boundary.
	StartTime time.Time
	// EndTime must be aligned to a 15-minute boundary and at least 3 hours after StartTime.
	EndTime time.Time
	// AbsoluteIncrease increases the budget by a fixed Money amount (mutually exclusive with MultiplierPercent).
	AbsoluteIncrease *Money
	// MultiplierPercent increases the budget by a positive integer percentage (mutually exclusive with AbsoluteIncrease).
	MultiplierPercent *int64
}

// AdjustBudgetRequest is the input for [Client.AdjustBudget].
type AdjustBudgetRequest struct {
	// ObjectID is the numeric ID of the campaign or ad set.
	ObjectID string
	// ObjectType must be "CAMPAIGN" or "AD_SET".
	ObjectType string
	// AccountID is optional; if omitted, it is resolved from the object's account_id.
	AccountID string
	// DailyBudget updates the campaign's daily budget (CAMPAIGN only; mutually exclusive with LifetimeBudget).
	DailyBudget *Money
	// LifetimeBudget updates the campaign's lifetime budget (CAMPAIGN only; mutually exclusive with DailyBudget).
	LifetimeBudget *Money
	// SpendCap updates the campaign's spend cap (CAMPAIGN only).
	// Removing a campaign spend cap is not supported by UpdateCampaign (which
	// accepts only a positive number); see docs/guia.md.
	SpendCap *Money
	// TemporarySchedule schedules a temporary budget increase on a CBO campaign or AD_SET.
	TemporarySchedule *BudgetScheduleInput
	// ConfirmBudgetChange must be true when increasing any budget, switching between
	// daily and lifetime budgets, or scheduling a temporary increase.
	ConfirmBudgetChange bool
}

// AdjustBudgetResult holds the before/after budget details from [Client.AdjustBudget].
type AdjustBudgetResult struct {
	// ObjectID is the campaign or ad set ID.
	ObjectID string
	// ObjectType is "CAMPAIGN" or "AD_SET".
	ObjectType string
	// Currency is the ad account currency code.
	Currency string
	// PreviousDailyBudget is the daily budget before the change, if set.
	PreviousDailyBudget *Money
	// PreviousLifetimeBudget is the lifetime budget before the change, if set.
	PreviousLifetimeBudget *Money
	// PreviousSpendCap is the spend cap before the change, if set.
	PreviousSpendCap *Money
	// NewDailyBudget is the new daily budget, populated only after write confirmation.
	NewDailyBudget *Money
	// NewLifetimeBudget is the new lifetime budget, populated only after write confirmation.
	NewLifetimeBudget *Money
	// NewSpendCap is the new spend cap, populated only after write confirmation.
	NewSpendCap *Money
	// ScheduleID is the created budget schedule ID when TemporarySchedule was used.
	ScheduleID string
	// ConfirmationReasons lists why explicit confirmation was required, if any.
	ConfirmationReasons []string
	// LogIDs records every Composio log ID produced during the call.
	LogIDs []string
	// Raw holds the last raw JSON payload returned.
	Raw json.RawMessage
	// Raws holds all raw JSON payloads returned in order.
	Raws []json.RawMessage
}

// AdjustBudget updates a campaign's budget/spend cap or schedules a temporary
// budget increase on a CBO campaign or ad set.
//
// Any budget increase, switch between daily and lifetime budgets, or temporary
// budget schedule requires ConfirmBudgetChange=true.
func (c *Client) AdjustBudget(ctx context.Context, req AdjustBudgetRequest) (AdjustBudgetResult, error) {
	objID := strings.TrimSpace(req.ObjectID)
	if objID == "" {
		return AdjustBudgetResult{}, errors.New("metaads: object_id is required")
	}
	objType := strings.ToUpper(strings.TrimSpace(req.ObjectType))
	if objType != "CAMPAIGN" && objType != "AD_SET" {
		return AdjustBudgetResult{}, fmt.Errorf("metaads: invalid object_type %q (expected CAMPAIGN or AD_SET)", req.ObjectType)
	}

	hasPermanent := req.DailyBudget != nil || req.LifetimeBudget != nil || req.SpendCap != nil
	hasSchedule := req.TemporarySchedule != nil
	if !hasPermanent && !hasSchedule {
		return AdjustBudgetResult{}, errors.New("metaads: at least one budget field or TemporarySchedule is required")
	}
	if hasPermanent && hasSchedule {
		return AdjustBudgetResult{}, errors.New("metaads: cannot combine permanent budget fields with TemporarySchedule")
	}
	if req.DailyBudget != nil && req.LifetimeBudget != nil {
		return AdjustBudgetResult{}, errors.New("metaads: daily_budget and lifetime_budget are mutually exclusive")
	}
	if objType == "AD_SET" && hasPermanent {
		return AdjustBudgetResult{}, ErrUnsupportedAdSetBudgetUpdate
	}

	// Read current object budgets and account currency.
	objRes, _, err := c.GetObject(ctx, GetObjectParams{
		ObjectID: objID,
		Fields:   "id,name,daily_budget,lifetime_budget,spend_cap,account_id",
	})
	out := AdjustBudgetResult{
		ObjectID:   objID,
		ObjectType: objType,
		LogIDs:     appendNonEmpty(nil, objRes.LogID),
		Raw:        objRes.Data,
		Raws:       appendRaw(nil, objRes.Data),
	}
	if err != nil {
		return out, fmt.Errorf("metaads: read %s %s before budget adjustment: %w", objType, objID, err)
	}
	obj, err := decodeJSONObject(objRes.Data)
	if err != nil {
		return out, fmt.Errorf("metaads: read %s %s before budget adjustment: %w", objType, objID, err)
	}
	acctID, err := resolveAndVerifyAccountID(req.AccountID, parseJSONString(obj, "account_id"))
	if err != nil {
		return out, err
	}
	acct, err := c.fetchAccountInfo(ctx, acctID)
	out.LogIDs = appendNonEmpty(out.LogIDs, acct.LogID)
	out.Raws = appendRaw(out.Raws, acct.Raw)
	if err != nil {
		return out, err
	}
	out.Currency = acct.Currency

	if out.PreviousDailyBudget, err = parseOptionalMoneyString(parseJSONString(obj, "daily_budget"), acct.Currency); err != nil {
		return out, err
	}
	if out.PreviousLifetimeBudget, err = parseOptionalMoneyString(parseJSONString(obj, "lifetime_budget"), acct.Currency); err != nil {
		return out, err
	}
	if out.PreviousSpendCap, err = parseOptionalMoneyString(parseJSONString(obj, "spend_cap"), acct.Currency); err != nil {
		return out, err
	}

	if hasSchedule {
		return c.adjustBudgetSchedule(ctx, req, out, acct.Currency)
	}

	for _, m := range []*Money{req.DailyBudget, req.LifetimeBudget, req.SpendCap} {
		if mErr := validateMoneyForAccount(m, acct.Currency); mErr != nil {
			return out, mErr
		}
	}

	var reasons []string
	if req.DailyBudget != nil {
		if out.PreviousLifetimeBudget != nil {
			reasons = append(reasons, "switch lifetime_budget to daily_budget")
		}
		if out.PreviousDailyBudget == nil || req.DailyBudget.MinorUnits > out.PreviousDailyBudget.MinorUnits {
			reasons = append(reasons, "increase daily_budget")
		}
	}
	if req.LifetimeBudget != nil {
		if out.PreviousDailyBudget != nil {
			reasons = append(reasons, "switch daily_budget to lifetime_budget")
		}
		if out.PreviousLifetimeBudget == nil || req.LifetimeBudget.MinorUnits > out.PreviousLifetimeBudget.MinorUnits {
			reasons = append(reasons, "increase lifetime_budget")
		}
	}
	if req.SpendCap != nil && out.PreviousSpendCap != nil && req.SpendCap.MinorUnits > out.PreviousSpendCap.MinorUnits {
		reasons = append(reasons, "increase spend_cap")
	}
	out.ConfirmationReasons = reasons

	if len(reasons) > 0 && !req.ConfirmBudgetChange {
		return out, fmt.Errorf("%w (%s)", ErrBudgetChangeConfirmationRequired, strings.Join(reasons, ", "))
	}

	params := UpdateCampaignParams{
		CampaignID: objID,
	}
	if req.DailyBudget != nil {
		v := float64(req.DailyBudget.MinorUnits)
		params.DailyBudget = &v
	}
	if req.LifetimeBudget != nil {
		v := float64(req.LifetimeBudget.MinorUnits)
		params.LifetimeBudget = &v
	}
	if req.SpendCap != nil {
		v := float64(req.SpendCap.MinorUnits)
		params.SpendCap = &v
	}

	updRes, _, err := c.UpdateCampaign(ctx, params)
	out.LogIDs = appendNonEmpty(out.LogIDs, updRes.LogID)
	out.Raw = updRes.Data
	out.Raws = appendRaw(out.Raws, updRes.Data)
	if err != nil {
		return out, fmt.Errorf("metaads: update campaign %s budget: %w", objID, err)
	}
	if err := verifyWriteSuccess(updRes.Data, false); err != nil {
		return out, fmt.Errorf("metaads: update campaign %s budget: %w", objID, err)
	}
	out.NewDailyBudget = req.DailyBudget
	out.NewLifetimeBudget = req.LifetimeBudget
	out.NewSpendCap = req.SpendCap
	return out, nil
}

// adjustBudgetSchedule validates and executes a temporary budget increase via
// [Client.CreateAdObjectBudgetSchedule].
func (c *Client) adjustBudgetSchedule(ctx context.Context, req AdjustBudgetRequest, out AdjustBudgetResult, accountCurrency string) (AdjustBudgetResult, error) {
	sched := req.TemporarySchedule
	if sched.StartTime.IsZero() || sched.EndTime.IsZero() {
		return out, errors.New("metaads: temporary schedule requires start_time and end_time")
	}
	if !sched.StartTime.After(c.now()) {
		return out, errors.New("metaads: temporary schedule start_time must be in the future")
	}
	if sched.StartTime.Unix()%scheduleGridSeconds != 0 || sched.EndTime.Unix()%scheduleGridSeconds != 0 {
		return out, errors.New("metaads: temporary schedule start_time and end_time must align to 15-minute boundaries")
	}
	if sched.EndTime.Sub(sched.StartTime) < minScheduleGap {
		return out, errors.New("metaads: temporary schedule end_time must be at least 3 hours after start_time")
	}
	if (sched.AbsoluteIncrease == nil) == (sched.MultiplierPercent == nil) {
		return out, errors.New("metaads: temporary schedule requires either AbsoluteIncrease or MultiplierPercent")
	}

	var valueType string
	var budgetVal int64
	if sched.AbsoluteIncrease != nil {
		if err := validateMoneyForAccount(sched.AbsoluteIncrease, accountCurrency); err != nil {
			return out, err
		}
		valueType = "ABSOLUTE"
		budgetVal = sched.AbsoluteIncrease.MinorUnits
	} else {
		if *sched.MultiplierPercent <= 0 {
			return out, errors.New("metaads: temporary schedule MultiplierPercent must be positive")
		}
		valueType = "MULTIPLIER"
		budgetVal = *sched.MultiplierPercent
	}

	out.ConfirmationReasons = []string{"temporary budget increase"}
	if !req.ConfirmBudgetChange {
		return out, fmt.Errorf("%w (temporary budget increase)", ErrBudgetChangeConfirmationRequired)
	}

	schedRes, _, err := c.CreateAdObjectBudgetSchedule(ctx, CreateAdObjectBudgetScheduleParams{
		ObjectID:        out.ObjectID,
		TimeStart:       sched.StartTime.Unix(),
		TimeEnd:         sched.EndTime.Unix(),
		BudgetValue:     budgetVal,
		BudgetValueType: valueType,
	})
	out.LogIDs = appendNonEmpty(out.LogIDs, schedRes.LogID)
	out.Raw = schedRes.Data
	out.Raws = appendRaw(out.Raws, schedRes.Data)
	if err != nil {
		return out, fmt.Errorf("metaads: schedule budget increase on %s %s: %w", out.ObjectType, out.ObjectID, err)
	}
	schedID, err := extractObjectID(schedRes.Data)
	if err != nil {
		return out, fmt.Errorf("metaads: schedule budget increase on %s %s: %w", out.ObjectType, out.ObjectID, err)
	}
	out.ScheduleID = schedID
	return out, nil
}

// ---------------------------------------------------------------------------
// 4. InsightsReport
// ---------------------------------------------------------------------------

// ActionMetric holds a single conversion/action count returned in an insights
// row without converting decimal text through float64.
type ActionMetric struct {
	// ActionType is the Meta action type name (for example, "lead" or "purchase").
	ActionType string
	// Value is the exact numeric string returned by Meta without float64 conversion.
	Value string
}

// InsightRow represents a single row returned by [Client.InsightsReport].
// Absent metrics are nil rather than zero.
type InsightRow struct {
	// AccountID is the ad account ID for this row.
	AccountID string
	// AccountName is the ad account name for this row.
	AccountName string
	// CampaignID is the campaign ID for this row.
	CampaignID string
	// CampaignName is the campaign name for this row.
	CampaignName string
	// AdSetID is the ad set ID for this row.
	AdSetID string
	// AdSetName is the ad set name for this row.
	AdSetName string
	// AdID is the ad ID for this row.
	AdID string
	// AdName is the ad name for this row.
	AdName string
	// DateStart is the inclusive start date of the row period.
	DateStart string
	// DateStop is the inclusive end date of the row period.
	DateStop string
	// Spend is the exact decimal string reported by Meta, or nil if absent.
	Spend *string
	// Impressions is the impression count, or nil if absent.
	Impressions *int64
	// Clicks is the click count, or nil if absent.
	Clicks *int64
	// Reach is the unique reach count, or nil if absent.
	Reach *int64
	// Results lists conversion/action metrics returned in the actions array.
	Results []ActionMetric
	// Raw is the raw JSON row payload.
	Raw json.RawMessage
}

// InsightsReportRequest is the input for [Client.InsightsReport].
type InsightsReportRequest struct {
	// ObjectID is the ad account ("act_..."), campaign, ad set, or ad ID.
	ObjectID string
	// AccountID is optional; used to fetch currency and timezone when ObjectID
	// is not an ad account ID. If omitted, it is resolved via GetObject.
	AccountID string
	// Level selects aggregation level ("account", "campaign", "adset", "ad").
	Level string
	// Since is the inclusive start date (YYYY-MM-DD), mutually exclusive with DatePreset.
	Since string
	// Until is the inclusive end date (YYYY-MM-DD), mutually exclusive with DatePreset.
	Until string
	// DatePreset selects a predefined Meta date range (mutually exclusive with Since/Until).
	DatePreset string
	// TimeIncrement splits the range ("1"-"90", "monthly", or "all_days").
	TimeIncrement string
	// Fields overrides the default metric fields requested from GetInsights.
	Fields string
	// Breakdowns requests optional breakdown dimensions.
	Breakdowns []string
	// AttributionWindows overrides account attribution with explicit windows
	// (for example, []string{"7d_click", "1d_view"}). Mutually exclusive with
	// UseAccountAttribution=true.
	AttributionWindows []string
	// UseAccountAttribution explicitly selects or disables the ad account's
	// attribution setting. When nil and AttributionWindows is empty, defaults
	// to true (matching Meta Ads Manager).
	UseAccountAttribution *bool
	// PageSize limits rows per page (optional, must be > 0 if set).
	PageSize int64
	// MaxPages limits pages fetched (defaults to 50, must be > 0 if set).
	MaxPages int
	// MaxRows stops after collecting at most MaxRows rows (optional, > 0 if set).
	MaxRows int
}

// InsightsReportResult holds paginated insights rows along with the ad
// account's currency, timezone, and the attribution setting applied.
type InsightsReportResult struct {
	// ObjectID is the queried Meta object ID.
	ObjectID string
	// AccountID is the resolved ad account ID.
	AccountID string
	// Currency is the ad account currency code.
	Currency string
	// Timezone is the ad account timezone name.
	Timezone string
	// UseAccountAttribution reports whether use_account_attribution_setting was true.
	UseAccountAttribution bool
	// AttributionSource is "account", "custom", or "default_7d_click".
	AttributionSource string
	// AttributionWindowsUsed lists explicit attribution windows when sent.
	AttributionWindowsUsed []string
	// AccountAttributionSpec is the account's attribution_spec JSON, when returned.
	AccountAttributionSpec json.RawMessage
	// Rows holds all collected insights rows.
	Rows []InsightRow
	// NextCursor is the next pagination cursor when stopped at MaxPages (empty on MaxRows cut).
	NextCursor string
	// PagesRead is the number of pages fetched.
	PagesRead int
	// Truncated reports whether additional rows/pages remain unfetched.
	Truncated bool
	// LogIDs records every Composio log ID produced during the call.
	LogIDs []string
	// Raw holds the last raw JSON payload returned.
	Raw json.RawMessage
	// Raws holds all raw JSON payloads returned in order.
	Raws []json.RawMessage
}

// InsightsReport fetches paginated performance metrics for an ad account,
// campaign, ad set, or ad, preserving decimal strings without float64.
//
// By default, it uses the ad account's configured attribution setting
// (use_account_attribution_setting=true), matching Meta Ads Manager, and
// reports the account currency, timezone, and attribution mode used.
func (c *Client) InsightsReport(ctx context.Context, req InsightsReportRequest) (InsightsReportResult, error) {
	objID := strings.TrimSpace(req.ObjectID)
	if objID == "" {
		return InsightsReportResult{}, errors.New("metaads: object_id is required")
	}
	since := strings.TrimSpace(req.Since)
	until := strings.TrimSpace(req.Until)
	preset := strings.TrimSpace(req.DatePreset)
	if (since != "") != (until != "") {
		return InsightsReportResult{}, errors.New("metaads: since and until must be provided together")
	}
	if since != "" && preset != "" {
		return InsightsReportResult{}, errors.New("metaads: since/until and date_preset are mutually exclusive")
	}
	if since != "" {
		tSince, err := time.Parse("2006-01-02", since)
		if err != nil {
			return InsightsReportResult{}, fmt.Errorf("metaads: invalid since date %q (expected YYYY-MM-DD): %w", since, err)
		}
		tUntil, err := time.Parse("2006-01-02", until)
		if err != nil {
			return InsightsReportResult{}, fmt.Errorf("metaads: invalid until date %q (expected YYYY-MM-DD): %w", until, err)
		}
		if tUntil.Before(tSince) {
			return InsightsReportResult{}, errors.New("metaads: until date must not precede since date")
		}
	}
	if req.PageSize < 0 || req.MaxPages < 0 || req.MaxRows < 0 {
		return InsightsReportResult{}, errors.New("metaads: pagination limits must not be negative")
	}

	var useAcctAttr bool
	var attrSource string
	var attrWindows []string
	if len(req.AttributionWindows) > 0 {
		if req.UseAccountAttribution != nil && *req.UseAccountAttribution {
			return InsightsReportResult{}, errors.New("metaads: AttributionWindows and UseAccountAttribution=true are mutually exclusive")
		}
		useAcctAttr = false
		attrSource = "custom"
		attrWindows = append([]string(nil), req.AttributionWindows...)
	} else if req.UseAccountAttribution != nil && !*req.UseAccountAttribution {
		useAcctAttr = false
		attrSource = "default_7d_click"
		attrWindows = []string{"7d_click"}
	} else {
		useAcctAttr = true
		attrSource = "account"
	}

	maxPages := req.MaxPages
	if maxPages == 0 {
		maxPages = defaultMaxPages
	}

	out := InsightsReportResult{
		ObjectID:               objID,
		UseAccountAttribution:  useAcctAttr,
		AttributionSource:      attrSource,
		AttributionWindowsUsed: attrWindows,
	}

	// Resolve and verify ad account for currency, timezone, and attribution_spec.
	var acctID string
	if strings.HasPrefix(objID, "act_") {
		var verifyErr error
		acctID, verifyErr = resolveAndVerifyAccountID(req.AccountID, objID)
		if verifyErr != nil {
			return out, verifyErr
		}
	} else {
		metaRes, _, metaErr := c.GetObject(ctx, GetObjectParams{
			ObjectID: objID,
			Fields:   "id,account_id",
		})
		out.LogIDs = appendNonEmpty(out.LogIDs, metaRes.LogID)
		out.Raw = metaRes.Data
		out.Raws = appendRaw(out.Raws, metaRes.Data)
		if metaErr != nil {
			return out, fmt.Errorf("metaads: resolve account for %s: %w", objID, metaErr)
		}
		metaObj, decErr := decodeJSONObject(metaRes.Data)
		if decErr != nil {
			return out, fmt.Errorf("metaads: resolve account for %s: %w", objID, decErr)
		}
		var verifyErr error
		acctID, verifyErr = resolveAndVerifyAccountID(req.AccountID, parseJSONString(metaObj, "account_id"))
		if verifyErr != nil {
			return out, verifyErr
		}
	}
	acct, err := c.fetchAccountInfo(ctx, acctID)
	out.LogIDs = appendNonEmpty(out.LogIDs, acct.LogID)
	out.Raw = acct.Raw
	out.Raws = appendRaw(out.Raws, acct.Raw)
	if err != nil {
		return out, err
	}
	out.AccountID = acct.ID
	out.Currency = acct.Currency
	out.Timezone = acct.Timezone
	out.AccountAttributionSpec = acct.AttributionSpec

	fields := strings.TrimSpace(req.Fields)
	if fields == "" {
		fields = "account_id,account_name,campaign_id,campaign_name,adset_id,adset_name,ad_id,ad_name,date_start,date_stop,spend,impressions,clicks,reach,actions"
	}

	var timeRangeRaw json.RawMessage
	if since != "" {
		timeRangeRaw, _ = json.Marshal(map[string]string{
			"since": since,
			"until": until,
		})
	}

	seenCursors := make(map[string]struct{})
	cursor := ""
	for page := 0; page < maxPages; page++ {
		params := GetInsightsParams{
			ObjectID:                     objID,
			Level:                        strings.TrimSpace(req.Level),
			Fields:                       fields,
			TimeRange:                    timeRangeRaw,
			DatePreset:                   preset,
			TimeIncrement:                strings.TrimSpace(req.TimeIncrement),
			Breakdowns:                   req.Breakdowns,
			After:                        cursor,
			UseAccountAttributionSetting: &useAcctAttr,
		}
		if len(attrWindows) > 0 {
			params.ActionAttributionWindows = attrWindows
		}
		if req.PageSize > 0 {
			v := req.PageSize
			params.Limit = &v
		}

		tr, _, err := c.GetInsights(ctx, params)
		out.LogIDs = appendNonEmpty(out.LogIDs, tr.LogID)
		out.Raw = tr.Data
		out.Raws = appendRaw(out.Raws, tr.Data)
		if err != nil {
			return out, fmt.Errorf("metaads: insights page %d: %w", page+1, err)
		}
		rawItems, nextCursor, err := decodePaginatedList(tr.Data)
		if err != nil {
			return out, fmt.Errorf("metaads: insights page %d: %w", page+1, err)
		}
		out.PagesRead++

		for i, itemRaw := range rawItems {
			row, err := decodeInsightRow(itemRaw)
			if err != nil {
				return out, fmt.Errorf("metaads: insights page %d row %d: %w", page+1, i, err)
			}
			out.Rows = append(out.Rows, row)
			if req.MaxRows > 0 && len(out.Rows) >= req.MaxRows {
				if i < len(rawItems)-1 || nextCursor != "" {
					out.Truncated = true
					out.NextCursor = ""
				}
				return out, nil
			}
		}

		if nextCursor == "" {
			out.NextCursor = ""
			return out, nil
		}
		if _, dup := seenCursors[nextCursor]; dup {
			out.Truncated = true
			return out, ErrRepeatedCursor
		}
		seenCursors[nextCursor] = struct{}{}
		cursor = nextCursor
		out.NextCursor = nextCursor
	}
	out.Truncated = true
	return out, nil
}

// decodeInsightRow parses a single Meta Insights JSON row without float64.
func decodeInsightRow(raw json.RawMessage) (InsightRow, error) {
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(raw, &obj); err != nil || obj == nil {
		return InsightRow{}, ErrUnrecognizedResponse
	}
	impr, err := parseOptionalInt64(obj, "impressions")
	if err != nil {
		return InsightRow{}, err
	}
	clicks, err := parseOptionalInt64(obj, "clicks")
	if err != nil {
		return InsightRow{}, err
	}
	reach, err := parseOptionalInt64(obj, "reach")
	if err != nil {
		return InsightRow{}, err
	}
	var results []ActionMetric
	if actRaw, ok := obj["actions"]; ok && len(bytes.TrimSpace(actRaw)) > 0 && !bytes.Equal(bytes.TrimSpace(actRaw), []byte("null")) {
		var acts []map[string]json.RawMessage
		if err := json.Unmarshal(actRaw, &acts); err != nil {
			return InsightRow{}, fmt.Errorf("metaads: invalid actions array: %w", err)
		}
		for _, a := range acts {
			results = append(results, ActionMetric{
				ActionType: parseJSONString(a, "action_type"),
				Value:      parseJSONString(a, "value"),
			})
		}
	}
	return InsightRow{
		AccountID:    parseJSONString(obj, "account_id"),
		AccountName:  parseJSONString(obj, "account_name"),
		CampaignID:   parseJSONString(obj, "campaign_id"),
		CampaignName: parseJSONString(obj, "campaign_name"),
		AdSetID:      parseJSONString(obj, "adset_id"),
		AdSetName:    parseJSONString(obj, "adset_name"),
		AdID:         parseJSONString(obj, "ad_id"),
		AdName:       parseJSONString(obj, "ad_name"),
		DateStart:    parseJSONString(obj, "date_start"),
		DateStop:     parseJSONString(obj, "date_stop"),
		Spend:        parseOptionalDecimalString(obj, "spend"),
		Impressions:  impr,
		Clicks:       clicks,
		Reach:        reach,
		Results:      results,
		Raw:          raw,
	}, nil
}

// ---------------------------------------------------------------------------
// 5. FetchLeads
// ---------------------------------------------------------------------------

// Lead represents a single lead submitted to a Meta Ad or Leadgen Form.
// Personal fields are masked in [Lead.String] and [Lead.GoString].
type Lead struct {
	// ID is the lead ID.
	ID string
	// CreatedTime is the lead submission timestamp.
	CreatedTime string
	// FormID is the Leadgen Form ID.
	FormID string
	// AdID is the originating ad ID, if available.
	AdID string
	// AdSetID is the originating ad set ID, if available.
	AdSetID string
	// CampaignID is the originating campaign ID, if available.
	CampaignID string
	// IsOrganic reports whether the lead was organic, or nil if absent.
	IsOrganic *bool
	// Platform is the originating platform (for example, "fb" or "ig").
	Platform string
	// Fields maps form question names to submitted values (redacted in String/GoString).
	Fields map[string][]string
}

// String redacts personal lead form answers.
func (l Lead) String() string {
	return fmt.Sprintf("Lead{ID:%q, FormID:%q, Fields:[REDACTED %d]}", l.ID, l.FormID, len(l.Fields))
}

// GoString redacts personal lead form answers.
func (l Lead) GoString() string {
	return l.String()
}

// FetchLeadsRequest is the input for [Client.FetchLeads].
type FetchLeadsRequest struct {
	// SourceObjectID is the Ad ID or Leadgen Form ID (required).
	SourceObjectID string
	// Fields overrides the comma-separated lead fields requested.
	Fields string
	// PageSize limits leads per page (optional, > 0 if set).
	PageSize int64
	// MaxPages limits pages fetched (defaults to 50, > 0 if set).
	MaxPages int
	// MaxLeads stops after collecting at most MaxLeads leads (optional, > 0 if set).
	MaxLeads int
}

// LeadsResult holds paginated leads from [Client.FetchLeads]. Personal data is
// redacted from [LeadsResult.String] and [LeadsResult.GoString].
type LeadsResult struct {
	// SourceObjectID is the queried Ad or Leadgen Form ID.
	SourceObjectID string
	// Leads holds all collected leads.
	Leads []Lead
	// NextCursor is the next cursor when stopped at MaxPages (empty on MaxLeads cut).
	NextCursor string
	// PagesRead is the number of pages fetched.
	PagesRead int
	// Truncated reports whether additional leads remain unfetched.
	Truncated bool
	// LogIDs records every Composio log ID produced during the call.
	LogIDs []string
	// Raw holds the last raw JSON payload returned.
	Raw json.RawMessage
	// Raws holds all raw JSON payloads returned in order.
	Raws []json.RawMessage
}

// String redacts personal lead data and raw payloads.
func (r LeadsResult) String() string {
	return fmt.Sprintf("LeadsResult{SourceObjectID:%q, Count:%d, PagesRead:%d, Truncated:%v}", r.SourceObjectID, len(r.Leads), r.PagesRead, r.Truncated)
}

// GoString redacts personal lead data and raw payloads.
func (r LeadsResult) GoString() string {
	return r.String()
}

// FetchLeads downloads paginated leads for a Meta Ad or Leadgen Form.
func (c *Client) FetchLeads(ctx context.Context, req FetchLeadsRequest) (LeadsResult, error) {
	srcID := strings.TrimSpace(req.SourceObjectID)
	if srcID == "" {
		return LeadsResult{}, errors.New("metaads: source_object_id is required")
	}
	if req.PageSize < 0 || req.MaxPages < 0 || req.MaxLeads < 0 {
		return LeadsResult{}, errors.New("metaads: pagination limits must not be negative")
	}
	maxPages := req.MaxPages
	if maxPages == 0 {
		maxPages = defaultMaxPages
	}
	fields := strings.TrimSpace(req.Fields)
	if fields == "" {
		fields = "id,created_time,form_id,ad_id,adset_id,campaign_id,is_organic,platform,field_data"
	}

	out := LeadsResult{
		SourceObjectID: srcID,
	}
	seenCursors := make(map[string]struct{})
	cursor := ""
	for page := 0; page < maxPages; page++ {
		params := ListLeadsParams{
			SourceObjectID: srcID,
			Fields:         fields,
			After:          cursor,
		}
		if req.PageSize > 0 {
			v := req.PageSize
			params.Limit = &v
		}
		tr, _, err := c.ListLeads(ctx, params)
		out.LogIDs = appendNonEmpty(out.LogIDs, tr.LogID)
		out.Raw = tr.Data
		out.Raws = appendRaw(out.Raws, tr.Data)
		if err != nil {
			return out, fmt.Errorf("metaads: list leads page %d: %w", page+1, err)
		}
		rawItems, nextCursor, err := decodePaginatedList(tr.Data)
		if err != nil {
			return out, fmt.Errorf("metaads: list leads page %d: %w", page+1, err)
		}
		out.PagesRead++

		for i, itemRaw := range rawItems {
			lead, err := decodeLead(itemRaw)
			if err != nil {
				return out, fmt.Errorf("metaads: list leads page %d item %d: %w", page+1, i, ErrUnrecognizedResponse)
			}
			out.Leads = append(out.Leads, lead)
			if req.MaxLeads > 0 && len(out.Leads) >= req.MaxLeads {
				if i < len(rawItems)-1 || nextCursor != "" {
					out.Truncated = true
					out.NextCursor = ""
				}
				return out, nil
			}
		}

		if nextCursor == "" {
			out.NextCursor = ""
			return out, nil
		}
		if _, dup := seenCursors[nextCursor]; dup {
			out.Truncated = true
			return out, ErrRepeatedCursor
		}
		seenCursors[nextCursor] = struct{}{}
		cursor = nextCursor
		out.NextCursor = nextCursor
	}
	out.Truncated = true
	return out, nil
}

// decodeLead parses a single lead JSON object without leaking PII in errors.
func decodeLead(raw json.RawMessage) (Lead, error) {
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(raw, &obj); err != nil || obj == nil {
		return Lead{}, ErrUnrecognizedResponse
	}
	lead := Lead{
		ID:          parseJSONString(obj, "id"),
		CreatedTime: parseJSONString(obj, "created_time"),
		FormID:      parseJSONString(obj, "form_id"),
		AdID:        parseJSONString(obj, "ad_id"),
		AdSetID:     parseJSONString(obj, "adset_id"),
		CampaignID:  parseJSONString(obj, "campaign_id"),
		Platform:    parseJSONString(obj, "platform"),
	}
	if lead.ID == "" {
		return Lead{}, ErrUnrecognizedResponse
	}
	if orgRaw, ok := obj["is_organic"]; ok && len(bytes.TrimSpace(orgRaw)) > 0 && !bytes.Equal(bytes.TrimSpace(orgRaw), []byte("null")) {
		var b bool
		if err := json.Unmarshal(orgRaw, &b); err != nil {
			return Lead{}, ErrUnrecognizedResponse
		}
		lead.IsOrganic = &b
	}
	if fdRaw, ok := obj["field_data"]; ok && len(bytes.TrimSpace(fdRaw)) > 0 && !bytes.Equal(bytes.TrimSpace(fdRaw), []byte("null")) {
		var entries []struct {
			Name   string   `json:"name"`
			Values []string `json:"values"`
		}
		if err := json.Unmarshal(fdRaw, &entries); err != nil {
			return Lead{}, ErrUnrecognizedResponse
		}
		lead.Fields = make(map[string][]string, len(entries))
		for _, e := range entries {
			lead.Fields[e.Name] = e.Values
		}
	}
	return lead, nil
}

// ---------------------------------------------------------------------------
// 6. CreateCustomerAudience + Normalization / SHA-256
// ---------------------------------------------------------------------------

// NormalizeEmail normalizes an email address according to Meta Custom Audience
// rules: trim whitespace and convert to lowercase UTF-8 (preserving dots and
// '+' sub-addressing).
func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// NormalizePhone normalizes a phone number according to Meta Custom Audience
// rules: requires an explicit leading '+' country code (never guesses a
// country code), strips formatting symbols/spaces, and returns digits only.
// Rejects numbers without '+' or outside the E.164 digit length (8-15).
func NormalizePhone(phone string) (string, error) {
	trimmed := strings.TrimSpace(phone)
	if !strings.HasPrefix(trimmed, "+") {
		return "", ErrInvalidPhone
	}
	var b strings.Builder
	for _, r := range trimmed[1:] {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
			continue
		}
		if r == ' ' || r == '-' || r == '(' || r == ')' || r == '.' {
			continue
		}
		return "", ErrInvalidPhone
	}
	digits := b.String()
	if len(digits) < 8 || len(digits) > 15 {
		return "", ErrInvalidPhone
	}
	return digits, nil
}

// NormalizeName normalizes a first or last name according to Meta Custom
// Audience UTF-8 rules: converts to lowercase UTF-8 and keeps Unicode letters
// (preserving accented characters such as á, é, ç, ñ), stripping spaces,
// punctuation, digits, and symbols.
func NormalizeName(name string) string {
	lower := strings.ToLower(strings.TrimSpace(name))
	var b strings.Builder
	for _, r := range lower {
		if unicode.IsLetter(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// HashSHA256 returns the lowercase 64-character hexadecimal SHA-256 digest of
// a normalized UTF-8 string. Empty strings return "".
func HashSHA256(normalized string) string {
	if normalized == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(normalized))
	return hex.EncodeToString(sum[:])
}

// AudienceMember represents one person to add to a Meta Custom Audience.
// Personal identifiers are masked in [AudienceMember.String] and
// [AudienceMember.GoString].
type AudienceMember struct {
	// Email is the contact email address (normalized and SHA-256 hashed by the SDK).
	Email string
	// Phone is the international phone number starting with '+' (normalized and SHA-256 hashed by the SDK).
	Phone string
	// FirstName is the contact first name (normalized UTF-8 and SHA-256 hashed by the SDK).
	FirstName string
	// LastName is the contact last name (normalized UTF-8 and SHA-256 hashed by the SDK).
	LastName string
	// ExternalID is an advertiser external identifier (sent unhashed per Meta documentation).
	ExternalID string
}

// String redacts all personal identifiers.
func (m AudienceMember) String() string {
	return "AudienceMember{[REDACTED]}"
}

// GoString redacts all personal identifiers.
func (m AudienceMember) GoString() string {
	return m.String()
}

// CreateAudienceRequest is the input for [Client.CreateCustomerAudience].
// Personal member data is redacted in [CreateAudienceRequest.String] and
// [CreateAudienceRequest.GoString].
type CreateAudienceRequest struct {
	// AccountID is the ad account ID (with or without "act_" prefix).
	AccountID string
	// Name is the audience name (passed without TrimSpace).
	Name string
	// Description is an optional description (passed without TrimSpace).
	Description string
	// CustomerFileSource is required: USER_PROVIDED_ONLY, PARTNER_PROVIDED_ONLY,
	// or BOTH_USER_AND_PARTNER_PROVIDED.
	CustomerFileSource string
	// RetentionDays is optional (> 0 if set).
	RetentionDays *int64
	// Members is the optional list of people to normalize, hash (SHA-256), and
	// upload in batches of up to 10,000.
	Members []AudienceMember
}

// String redacts member personal data.
func (r CreateAudienceRequest) String() string {
	return fmt.Sprintf("CreateAudienceRequest{AccountID:%q, Name:%q, Members:[REDACTED %d]}", r.AccountID, r.Name, len(r.Members))
}

// GoString redacts member personal data.
func (r CreateAudienceRequest) GoString() string {
	return r.String()
}

// CreateAudienceResult holds the created audience ID and upload progress from
// [Client.CreateCustomerAudience].
type CreateAudienceResult struct {
	// AudienceID is the created Custom Audience ID.
	AudienceID string
	// AccountID is the normalized ad account ID.
	AccountID string
	// Name is the created audience name.
	Name string
	// UploadedCount is the total number of members successfully uploaded.
	UploadedCount int
	// BatchesSent is the number of upload batches successfully sent.
	BatchesSent int
	// LogIDs records every Composio log ID produced during the call.
	LogIDs []string
	// Raw holds the last raw JSON payload returned.
	Raw json.RawMessage
	// Raws holds all raw JSON payloads returned in order.
	Raws []json.RawMessage
}

// CreateCustomerAudience creates a customer-list Custom Audience
// (subtype="CUSTOM") and optionally uploads normalized SHA-256 hashed members
// in batches of up to 10,000.
//
// NOTICE (LGPD / data protection): You must have explicit authorization and a
// valid legal basis from the contacts before uploading personal data to Meta.
func (c *Client) CreateCustomerAudience(ctx context.Context, req CreateAudienceRequest) (CreateAudienceResult, error) {
	actID, err := normalizeAccountID(req.AccountID)
	if err != nil {
		return CreateAudienceResult{}, err
	}
	if req.Name == "" {
		return CreateAudienceResult{}, errors.New("metaads: audience name is required")
	}
	source := strings.ToUpper(strings.TrimSpace(req.CustomerFileSource))
	switch source {
	case "USER_PROVIDED_ONLY", "PARTNER_PROVIDED_ONLY", "BOTH_USER_AND_PARTNER_PROVIDED":
	default:
		return CreateAudienceResult{}, fmt.Errorf("metaads: invalid customer_file_source %q", req.CustomerFileSource)
	}
	if req.RetentionDays != nil && *req.RetentionDays <= 0 {
		return CreateAudienceResult{}, errors.New("metaads: retention_days must be positive")
	}

	// Validate and hash all members BEFORE creating the audience so invalid
	// inputs never leave an empty orphan audience behind.
	rows := make([][]string, 0, len(req.Members))
	for i, m := range req.Members {
		email := HashSHA256(NormalizeEmail(m.Email))
		var phone string
		if strings.TrimSpace(m.Phone) != "" {
			normPhone, phoneErr := NormalizePhone(m.Phone)
			if phoneErr != nil {
				return CreateAudienceResult{}, fmt.Errorf("metaads: member %d: %w", i, phoneErr)
			}
			phone = HashSHA256(normPhone)
		}
		fn := HashSHA256(NormalizeName(m.FirstName))
		ln := HashSHA256(NormalizeName(m.LastName))
		extID := strings.TrimSpace(m.ExternalID)
		if email == "" && phone == "" && fn == "" && ln == "" && extID == "" {
			return CreateAudienceResult{}, fmt.Errorf("metaads: member %d has no identifiers", i)
		}
		rows = append(rows, []string{email, phone, fn, ln, extID})
	}

	createRes, _, err := c.CreateCustomAudience(ctx, CreateCustomAudienceParams{
		AccountID:          actID,
		Name:               req.Name,
		Description:        req.Description,
		Subtype:            "CUSTOM",
		CustomerFileSource: source,
		RetentionDays:      req.RetentionDays,
	})
	out := CreateAudienceResult{
		AccountID: actID,
		Name:      req.Name,
		LogIDs:    appendNonEmpty(nil, createRes.LogID),
		Raw:       createRes.Data,
		Raws:      appendRaw(nil, createRes.Data),
	}
	if err != nil {
		return out, fmt.Errorf("metaads: create custom audience: %w", err)
	}
	audID, err := extractObjectID(createRes.Data)
	if err != nil {
		return out, fmt.Errorf("metaads: create custom audience: %w", err)
	}
	out.AudienceID = audID

	if len(rows) == 0 {
		return out, nil
	}

	schema := []string{"EMAIL", "PHONE", "FN", "LN", "EXTERN_ID"}
	totalBatches := (len(rows) + maxAudienceBatchSize - 1) / maxAudienceBatchSize
	sessionID := c.now().UnixNano()
	if sessionID <= 0 {
		sessionID = 1
	}

	for b := 0; b < totalBatches; b++ {
		start := b * maxAudienceBatchSize
		end := start + maxAudienceBatchSize
		if end > len(rows) {
			end = len(rows)
		}
		batchRows := rows[start:end]
		payloadRaw, _ := json.Marshal(map[string]any{
			"schema": schema,
			"data":   batchRows,
		})
		params := UploadCustomAudienceUsersParams{
			CustomAudienceID: audID,
			Payload:          payloadRaw,
		}
		if totalBatches > 1 {
			sessionRaw, _ := json.Marshal(map[string]any{
				"session_id":          sessionID,
				"batch_seq":           b + 1,
				"last_batch_flag":     b == totalBatches-1,
				"estimated_num_total": len(rows),
			})
			params.Session = sessionRaw
		}
		upRes, _, err := c.UploadCustomAudienceUsers(ctx, params)
		out.LogIDs = appendNonEmpty(out.LogIDs, upRes.LogID)
		out.Raw = upRes.Data
		out.Raws = appendRaw(out.Raws, upRes.Data)
		if err != nil {
			return out, fmt.Errorf("metaads: upload audience %s batch %d/%d: %w", audID, b+1, totalBatches, err)
		}
		if vErr := verifyWriteSuccess(upRes.Data, true); vErr != nil {
			return out, fmt.Errorf("metaads: upload audience %s batch %d/%d: %w", audID, b+1, totalBatches, vErr)
		}
		out.BatchesSent++
		out.UploadedCount += len(batchRows)
	}

	return out, nil
}

// ---------------------------------------------------------------------------
// 7. DeleteObject
// ---------------------------------------------------------------------------

// DeleteObjectRequest is the input for [Client.DeleteObject].
type DeleteObjectRequest struct {
	// ObjectType must be "CAMPAIGN", "AD_SET", "AD", "AD_CREATIVE", or
	// "CUSTOM_AUDIENCE".
	ObjectType string
	// ObjectID is the numeric Meta object ID to delete.
	ObjectID string
	// ConfirmDelete must be explicitly set to true.
	ConfirmDelete bool
}

// DeleteObjectResult is returned by [Client.DeleteObject].
type DeleteObjectResult struct {
	// ObjectType is the deleted Meta object type.
	ObjectType string
	// ObjectID is the deleted Meta object ID.
	ObjectID string
	// Deleted reports whether the deletion call succeeded.
	Deleted bool
	// LogID is the Composio execution log ID.
	LogID string
	// Raw is the raw JSON response payload.
	Raw json.RawMessage
}

// DeleteObject deletes a campaign, ad set, ad, ad creative, or custom audience
// in a single attempt. Requires ConfirmDelete=true.
func (c *Client) DeleteObject(ctx context.Context, req DeleteObjectRequest) (DeleteObjectResult, error) {
	objID := strings.TrimSpace(req.ObjectID)
	if objID == "" {
		return DeleteObjectResult{}, errors.New("metaads: object_id is required")
	}
	objType := strings.ToUpper(strings.TrimSpace(req.ObjectType))
	switch objType {
	case "CAMPAIGN", "AD_SET", "AD", "AD_CREATIVE", "CUSTOM_AUDIENCE":
	default:
		return DeleteObjectResult{}, fmt.Errorf("metaads: invalid object_type %q", req.ObjectType)
	}
	if !req.ConfirmDelete {
		return DeleteObjectResult{}, ErrDeleteConfirmationRequired
	}

	var (
		tr  ToolResult
		err error
	)
	switch objType {
	case "CAMPAIGN":
		tr, _, err = c.DeleteCampaign(ctx, DeleteCampaignParams{CampaignID: objID})
	case "CUSTOM_AUDIENCE":
		tr, _, err = c.DeleteCustomAudience(ctx, DeleteCustomAudienceParams{CustomAudienceID: objID})
	default:
		tr, _, err = c.DeleteAdObject(ctx, DeleteAdObjectParams{ObjectID: objID, ObjectType: objType})
	}
	out := DeleteObjectResult{
		ObjectType: objType,
		ObjectID:   objID,
		LogID:      tr.LogID,
		Raw:        tr.Data,
	}
	if err != nil {
		return out, fmt.Errorf("metaads: delete %s %s: %w", objType, objID, err)
	}
	if vErr := verifyWriteSuccess(tr.Data, false); vErr != nil {
		return out, fmt.Errorf("metaads: delete %s %s: %w", objType, objID, vErr)
	}
	out.Deleted = true
	return out, nil
}

// ---------------------------------------------------------------------------
// Internal helpers
// ---------------------------------------------------------------------------

// extractObjectID extracts an "id" string from a write tool response,
// returning [ErrWriteResultUncertain] if missing.
func extractObjectID(data json.RawMessage) (string, error) {
	obj, err := decodeJSONObject(data)
	if err != nil {
		return "", ErrWriteResultUncertain
	}
	id := strings.TrimSpace(parseJSONString(obj, "id"))
	if id == "" {
		return "", ErrWriteResultUncertain
	}
	return id, nil
}

// decodePaginatedList parses a Meta Graph API paginated list response
// ({data: [...], paging: {cursors: {after: "..."}}}).
func decodePaginatedList(data json.RawMessage) ([]json.RawMessage, string, error) {
	raw := unwrapToolData(data)
	if len(raw) == 0 {
		return nil, "", ErrUnrecognizedResponse
	}
	var resultProbe struct {
		Result json.RawMessage `json:"result"`
	}
	if err := json.Unmarshal(raw, &resultProbe); err != nil {
		return nil, "", ErrUnrecognizedResponse
	}
	if trimmedResult := bytes.TrimSpace(resultProbe.Result); len(trimmedResult) > 0 && trimmedResult[0] == '{' {
		return decodePaginatedList(trimmedResult)
	}
	var envelope struct {
		Data   *[]json.RawMessage `json:"data"`
		Paging *struct {
			Cursors *struct {
				After string `json:"after"`
			} `json:"cursors"`
			Next string `json:"next"`
		} `json:"paging"`
	}
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return nil, "", ErrUnrecognizedResponse
	}
	if envelope.Data == nil {
		return nil, "", ErrUnrecognizedResponse
	}
	var nextCursor string
	if envelope.Paging != nil && envelope.Paging.Cursors != nil {
		nextCursor = strings.TrimSpace(envelope.Paging.Cursors.After)
	}
	return *envelope.Data, nextCursor, nil
}

// appendNonEmpty appends v to dst when v is not empty.
func appendNonEmpty(dst []string, v string) []string {
	if v == "" {
		return dst
	}
	return append(dst, v)
}

// appendRaw appends v to dst when v contains non-whitespace bytes.
func appendRaw(dst []json.RawMessage, v json.RawMessage) []json.RawMessage {
	if len(bytes.TrimSpace(v)) == 0 {
		return dst
	}
	return append(dst, v)
}
