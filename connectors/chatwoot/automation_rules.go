package chatwoot

import (
	"context"
	"encoding/json"
	"net/http"
)

// AutomationRulesService handles Application API automation rule endpoints
// (/api/v1/accounts/{account_id}/automation_rules).
type AutomationRulesService struct {
	// transport executes authenticated Application API HTTP requests.
	transport *transport
}

// AutomationRuleCondition describes one condition entry on an [AutomationRule].
type AutomationRuleCondition struct {
	// AttributeKey is the attribute being evaluated (for example, "content").
	AttributeKey string `json:"attribute_key"`
	// FilterOperator is the comparison operator (for example, "contains").
	FilterOperator string `json:"filter_operator"`
	// QueryOperator combines this condition with the next ("and" or "or").
	QueryOperator string `json:"query_operator,omitempty"`
	// Values holds the comparison values.
	Values []any `json:"values,omitempty"`
}

// AutomationRuleAction describes one action executed when an [AutomationRule]
// matches.
type AutomationRuleAction struct {
	// ActionName is the action identifier (for example, "add_label").
	ActionName string `json:"action_name"`
	// ActionParams holds the parameters passed to the action.
	ActionParams []any `json:"action_params,omitempty"`
}

// AutomationRule represents an event-driven automation rule in Chatwoot.
type AutomationRule struct {
	// ID is the automation rule identifier.
	ID int64 `json:"id"`
	// AccountID is the owning account identifier.
	AccountID int64 `json:"account_id,omitempty"`
	// Name is the display name of the rule.
	Name string `json:"name"`
	// Description explains what the rule automates.
	Description string `json:"description,omitempty"`
	// EventName is the triggering event (for example, "conversation_created").
	EventName string `json:"event_name"`
	// Conditions holds the rule trigger conditions.
	Conditions []AutomationRuleCondition `json:"conditions,omitempty"`
	// Actions holds the actions executed when Conditions match.
	Actions []AutomationRuleAction `json:"actions,omitempty"`
	// Active reports whether the rule is currently enabled.
	Active bool `json:"active"`
	// CreatedOn is the Unix/ISO creation timestamp returned by Chatwoot.
	CreatedOn Timestamp `json:"created_on,omitzero"`
	// CreatedAt is when the rule was created.
	CreatedAt Timestamp `json:"created_at,omitzero"`
	// UpdatedAt is when the rule was last updated.
	UpdatedAt Timestamp `json:"updated_at,omitzero"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [AutomationRule] fields and preserves unknown JSON keys in Extra.
func (a *AutomationRule) UnmarshalJSON(data []byte) error {
	type alias AutomationRule
	return unmarshalWithExtra(data, (*alias)(a), &a.Extra)
}

// MarshalJSON encodes known [AutomationRule] fields merged with unknown fields preserved in Extra.
func (a AutomationRule) MarshalJSON() ([]byte, error) {
	type alias AutomationRule
	return marshalWithExtra(alias(a), a.Extra)
}

// AutomationRuleCreate holds input fields for [AutomationRulesService.Create].
type AutomationRuleCreate struct {
	// Name is the display name of the rule.
	Name string `json:"name"`
	// Description is an optional description.
	Description *string `json:"description,omitempty"`
	// EventName is the triggering event name.
	EventName string `json:"event_name"`
	// Conditions defines the trigger conditions.
	Conditions []AutomationRuleCondition `json:"conditions"`
	// Actions defines the actions executed when Conditions match.
	Actions []AutomationRuleAction `json:"actions"`
	// Active enables or disables the rule on creation.
	Active *bool `json:"active,omitempty"`
}

// AutomationRuleUpdate holds partial update fields for [AutomationRulesService.Update].
type AutomationRuleUpdate struct {
	// Name updates the rule display name.
	Name *string `json:"name,omitempty"`
	// Description updates the rule description.
	Description *string `json:"description,omitempty"`
	// EventName updates the triggering event name.
	EventName *string `json:"event_name,omitempty"`
	// Conditions replaces the trigger conditions.
	Conditions []AutomationRuleCondition `json:"conditions,omitempty"`
	// Actions replaces the rule actions.
	Actions []AutomationRuleAction `json:"actions,omitempty"`
	// Active toggles whether the rule is active.
	Active *bool `json:"active,omitempty"`
}

// List lists all automation rules in accountID
// (GET /api/v1/accounts/{account_id}/automation_rules).
func (s *AutomationRulesService) List(ctx context.Context, accountID int64) ([]AutomationRule, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return nil, nil, err
	}
	var env struct {
		// Payload holds the automation rules.
		Payload []AutomationRule `json:"payload"`
	}
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "automation_rules"},
	}, &env)
	if err != nil {
		return nil, resp, err
	}
	return env.Payload, resp, nil
}

// Create creates a new automation rule in accountID
// (POST /api/v1/accounts/{account_id}/automation_rules).
// This write operation is never retried automatically on failure.
func (s *AutomationRulesService) Create(ctx context.Context, accountID int64, in AutomationRuleCreate) (AutomationRule, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return AutomationRule{}, nil, err
	}
	var env struct {
		// Payload holds the created automation rule.
		Payload AutomationRule `json:"payload"`
	}
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "automation_rules"},
		body:         in,
	}, &env)
	if err != nil {
		return AutomationRule{}, resp, err
	}
	return env.Payload, resp, nil
}

// Get retrieves ruleID (GET /api/v1/accounts/{account_id}/automation_rules/{id}).
func (s *AutomationRulesService) Get(ctx context.Context, accountID, ruleID int64) (AutomationRule, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return AutomationRule{}, nil, err
	}
	idSeg, err := formatID("rule_id", ruleID)
	if err != nil {
		return AutomationRule{}, nil, err
	}
	var env struct {
		// Payload holds the requested automation rule.
		Payload AutomationRule `json:"payload"`
	}
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "automation_rules", idSeg},
	}, &env)
	if err != nil {
		return AutomationRule{}, resp, err
	}
	return env.Payload, resp, nil
}

// Update modifies ruleID (PATCH /api/v1/accounts/{account_id}/automation_rules/{id}).
// This write operation is never retried automatically on failure.
func (s *AutomationRulesService) Update(ctx context.Context, accountID, ruleID int64, in AutomationRuleUpdate) (AutomationRule, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return AutomationRule{}, nil, err
	}
	idSeg, err := formatID("rule_id", ruleID)
	if err != nil {
		return AutomationRule{}, nil, err
	}
	var env struct {
		// Payload holds the updated automation rule.
		Payload AutomationRule `json:"payload"`
	}
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "automation_rules", idSeg},
		body:         in,
	}, &env)
	if err != nil {
		return AutomationRule{}, resp, err
	}
	return env.Payload, resp, nil
}

// Delete removes ruleID (DELETE /api/v1/accounts/{account_id}/automation_rules/{id}).
// WARNING: This destructive operation deletes the automation rule and is never
// retried automatically on failure.
func (s *AutomationRulesService) Delete(ctx context.Context, accountID, ruleID int64) (*Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return nil, err
	}
	idSeg, err := formatID("rule_id", ruleID)
	if err != nil {
		return nil, err
	}
	return s.transport.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "automation_rules", idSeg},
	}, nil)
}
