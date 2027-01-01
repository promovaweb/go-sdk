package mautic

import (
	"context"
	"encoding/json"
	"errors"
	"iter"
	"net/http"
	"net/url"
)

// Form represents a Mautic form.
type Form struct {
	// ID is the form identifier.
	ID FlexInt `json:"id"`
	// Name is the form name.
	Name string `json:"name"`
	// Alias is the form alias.
	Alias string `json:"alias"`
	// Description is the form description.
	Description string `json:"description"`
	// FormType is "standalone" or "campaign".
	FormType string `json:"formType"`
	// IsPublished indicates whether the form is published.
	IsPublished bool `json:"isPublished"`
	// InKioskMode indicates whether tracking cookies are disabled on submission.
	InKioskMode bool `json:"inKioskMode"`
	// RenderStyle indicates whether Mautic renders default CSS styles.
	RenderStyle bool `json:"renderStyle"`
	// PostAction is the post-submit behavior ("return", "redirect", "message").
	PostAction string `json:"postAction"`
	// PostActionProperty is the message text or redirect URL for PostAction.
	PostActionProperty string `json:"postActionProperty"`
	// Fields holds the form field definitions.
	Fields ListMap[FormField] `json:"fields"`
	// Actions holds the form submit action definitions.
	Actions ListMap[FormAction] `json:"actions"`
	// Category holds the form category summary, if assigned.
	Category *CategorySummary `json:"category"`
	// DateAdded is when the form was created.
	DateAdded Timestamp `json:"dateAdded"`
	// DateModified is when the form was last updated.
	DateModified Timestamp `json:"dateModified"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.
func (f *Form) UnmarshalJSON(data []byte) error {
	type alias Form
	return unmarshalWithExtra(data, (*alias)(f), &f.Extra)
}

// FormInput holds fields for creating, updating, or replacing a [Form].
type FormInput struct {
	// ID is used in batch edit payloads to identify the target form.
	ID *int `json:"id,omitempty"`
	// Name sets the form name.
	Name *string `json:"name,omitempty"`
	// Alias sets the form alias.
	Alias *string `json:"alias,omitempty"`
	// Description sets the form description.
	Description *string `json:"description,omitempty"`
	// FormType sets "standalone" or "campaign".
	FormType *string `json:"formType,omitempty"`
	// IsPublished sets whether the form is published.
	IsPublished *bool `json:"isPublished,omitempty"`
	// InKioskMode sets whether kiosk mode is enabled.
	InKioskMode *bool `json:"inKioskMode,omitempty"`
	// RenderStyle sets whether default styles are rendered.
	RenderStyle *bool `json:"renderStyle,omitempty"`
	// PostAction sets the post-submit behavior.
	PostAction *string `json:"postAction,omitempty"`
	// PostActionProperty sets the post-submit message or redirect URL.
	PostActionProperty *string `json:"postActionProperty,omitempty"`
	// Fields sets the form field definitions.
	Fields []FormField `json:"fields,omitempty"`
	// Actions sets the form action definitions.
	Actions []FormAction `json:"actions,omitempty"`
	// Category sets the category ID.
	Category *int `json:"category,omitempty"`
}

// FormSubmission represents a recorded submission for a Mautic [Form].
type FormSubmission struct {
	// ID is the submission identifier.
	ID FlexInt `json:"id"`
	// DateSubmitted is when the form was submitted.
	DateSubmitted Timestamp `json:"dateSubmitted"`
	// Referer is the referring page URL.
	Referer string `json:"referer"`
	// Form holds the submitted form summary.
	Form *FormSummary `json:"form"`
	// Lead holds the submitting contact summary.
	Lead *ContactSummary `json:"lead"`
	// IPAddress holds the submitter IP address record.
	IPAddress *IPAddress `json:"ipAddress"`
	// Results holds the submitted field values keyed by field alias.
	Results FormSubmissionResults `json:"results"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.
func (s *FormSubmission) UnmarshalJSON(data []byte) error {
	type alias FormSubmission
	return unmarshalWithExtra(data, (*alias)(s), &s.Extra)
}

// FormsService provides access to Mautic form endpoints.
type FormsService struct {
	// crud implements the 10 standard form routes.
	crud entityCRUD[Form, FormInput]
	// client is the owning HTTP client for custom form routes.
	client *Client
}

// newFormsService constructs a [FormsService] bound to c.
func newFormsService(c *Client) *FormsService {
	return &FormsService{
		crud: entityCRUD[Form, FormInput]{
			client:      c,
			basePath:    []string{"api", "forms"},
			singularKey: "form",
			pluralKey:   "forms",
			codec:       formCodec(),
		},
		client: c,
	}
}

// List returns a single page of forms matching opts.
func (s *FormsService) List(ctx context.Context, opts ListOptions) (Page[Form], *Response, error) {
	return s.crud.list(ctx, opts)
}

// All returns an iterator over all forms matching opts.
func (s *FormsService) All(ctx context.Context, opts ListOptions) iter.Seq2[Form, error] {
	return s.crud.all(ctx, opts)
}

// Get retrieves a single form by ID.
func (s *FormsService) Get(ctx context.Context, id int) (Form, *Response, error) {
	return s.crud.get(ctx, id, nil)
}

// Create creates a new form.
func (s *FormsService) Create(ctx context.Context, in FormInput) (Form, *Response, error) {
	return s.crud.create(ctx, in)
}

// BatchCreate creates multiple forms in one request.
func (s *FormsService) BatchCreate(ctx context.Context, items []FormInput) (BatchResult[Form], *Response, error) {
	return s.crud.batchCreate(ctx, items)
}

// Replace performs a full PUT replacement of form id.
//
// WARNING: Mautic PUT clears omitted fields and creates a new form if id does
// not exist. Prefer [FormsService.Update] (PATCH) for partial edits.
func (s *FormsService) Replace(ctx context.Context, id int, in FormInput) (Form, *Response, error) {
	return s.crud.replace(ctx, id, in)
}

// Update applies a partial PATCH update to form id.
func (s *FormsService) Update(ctx context.Context, id int, in FormInput) (Form, *Response, error) {
	return s.crud.update(ctx, id, in)
}

// BatchReplace performs a full PUT replacement of multiple forms.
func (s *FormsService) BatchReplace(ctx context.Context, items []FormInput) (BatchResult[Form], *Response, error) {
	return s.crud.batchReplace(ctx, items)
}

// BatchUpdate applies partial PATCH updates to multiple forms.
func (s *FormsService) BatchUpdate(ctx context.Context, items []FormInput) (BatchResult[Form], *Response, error) {
	return s.crud.batchUpdate(ctx, items)
}

// Delete permanently deletes form id. Never retried automatically.
func (s *FormsService) Delete(ctx context.Context, id int) (Form, *Response, error) {
	return s.crud.delete(ctx, id)
}

// BatchDelete permanently deletes all forms listed in ids. Never retried automatically.
func (s *FormsService) BatchDelete(ctx context.Context, ids []int) (BatchResult[Form], *Response, error) {
	return s.crud.batchDelete(ctx, ids)
}

// ListSubmissions lists submissions recorded for formID.
func (s *FormsService) ListSubmissions(ctx context.Context, formID int, opts ListOptions) (Page[FormSubmission], *Response, error) {
	idStr, err := formatEntityID(formID)
	if err != nil {
		return Page[FormSubmission]{}, nil, err
	}
	var env formSubmissionsPageEnvelope
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "forms", idStr, "submissions"},
		query:        opts.toQuery(),
	}, &env)
	if err != nil {
		return Page[FormSubmission]{}, resp, err
	}
	return Page[FormSubmission]{Total: int(env.Total), Items: []FormSubmission(env.Submissions)}, resp, nil
}

// GetSubmission retrieves a single submission by formID and submissionID.
func (s *FormsService) GetSubmission(ctx context.Context, formID, submissionID int) (FormSubmission, *Response, error) {
	fStr, err := formatEntityID(formID)
	if err != nil {
		return FormSubmission{}, nil, err
	}
	sStr, err := formatEntityID(submissionID)
	if err != nil {
		return FormSubmission{}, nil, err
	}
	var raw json.RawMessage
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "forms", fStr, "submissions", sStr},
	}, &raw)
	if err != nil {
		return FormSubmission{}, resp, err
	}
	return decodeSingleWithCodec(raw, "submission", func(b []byte) (*FormSubmission, error) {
		var env formSubmissionSingleEnvelope
		err := json.Unmarshal(b, &env)
		return env.Submission, err
	}, resp, false)
}

// ListSubmissionsByContact lists submissions made by contactID for formID.
func (s *FormsService) ListSubmissionsByContact(ctx context.Context, formID, contactID int, opts ListOptions) (Page[FormSubmission], *Response, error) {
	fStr, err := formatEntityID(formID)
	if err != nil {
		return Page[FormSubmission]{}, nil, err
	}
	cStr, err := formatEntityID(contactID)
	if err != nil {
		return Page[FormSubmission]{}, nil, err
	}
	var env formSubmissionsPageEnvelope
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "forms", fStr, "submissions", "contact", cStr},
		query:        opts.toQuery(),
	}, &env)
	if err != nil {
		return Page[FormSubmission]{}, resp, err
	}
	return Page[FormSubmission]{Total: int(env.Total), Items: []FormSubmission(env.Submissions)}, resp, nil
}

// DeleteFields permanently removes the specified fieldIDs from formID.
// Never retried automatically.
func (s *FormsService) DeleteFields(ctx context.Context, formID int, fieldIDs []int) (Form, *Response, error) {
	return s.deleteSubItems(ctx, formID, "fields", "fields[]", fieldIDs)
}

// DeleteActions permanently removes the specified actionIDs from formID.
// Never retried automatically.
func (s *FormsService) DeleteActions(ctx context.Context, formID int, actionIDs []int) (Form, *Response, error) {
	return s.deleteSubItems(ctx, formID, "actions", "actions[]", actionIDs)
}

// deleteSubItems sends DELETE /api/forms/{formID}/{sub}/delete?{param}=...
func (s *FormsService) deleteSubItems(ctx context.Context, formID int, sub, param string, ids []int) (Form, *Response, error) {
	fStr, err := formatEntityID(formID)
	if err != nil {
		return Form{}, nil, err
	}
	if len(ids) == 0 {
		return Form{}, nil, errors.New("mautic: ids must not be empty")
	}
	q := url.Values{}
	for _, id := range ids {
		idStr, idErr := formatEntityID(id)
		if idErr != nil {
			return Form{}, nil, idErr
		}
		q.Add(param, idStr)
	}
	var raw map[string]json.RawMessage
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"api", "forms", fStr, sub, "delete"},
		query:        q,
	}, &raw)
	if err != nil {
		return Form{}, resp, err
	}
	return decodeSingleEntity[Form](raw, "form", resp, true)
}

// TypesMapResponse holds Mautic type catalog responses such as point action
// types and point trigger event types.
type TypesMapResponse struct {
	// Types holds the raw JSON map of available type keys and definitions.
	Types json.RawMessage `json:"types"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.
func (t *TypesMapResponse) UnmarshalJSON(data []byte) error {
	type alias TypesMapResponse
	return unmarshalWithExtra(data, (*alias)(t), &t.Extra)
}

// PointAction represents a Mautic point scoring action.
type PointAction struct {
	// ID is the point action identifier.
	ID FlexInt `json:"id"`
	// Name is the point action name.
	Name string `json:"name"`
	// Description is the point action description.
	Description string `json:"description"`
	// Type is the Mautic action type key (e.g. "email.open").
	Type string `json:"type"`
	// Delta is the number of points added or subtracted.
	Delta FlexInt `json:"delta"`
	// IsPublished indicates whether the action is published.
	IsPublished bool `json:"isPublished"`
	// Repeatable indicates whether the action can award points multiple times.
	Repeatable bool `json:"repeatable"`
	// Properties holds raw type-specific properties.
	Properties json.RawMessage `json:"properties"`
	// Category holds the point action category summary, if assigned.
	Category *CategorySummary `json:"category"`
	// Group holds the point group summary, if assigned.
	Group *PointGroupSummary `json:"group"`
	// DateAdded is when the action was created.
	DateAdded Timestamp `json:"dateAdded"`
	// DateModified is when the action was last updated.
	DateModified Timestamp `json:"dateModified"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.
func (p *PointAction) UnmarshalJSON(data []byte) error {
	type alias PointAction
	return unmarshalWithExtra(data, (*alias)(p), &p.Extra)
}

// PointActionInput holds fields for creating, updating, or replacing a [PointAction].
type PointActionInput struct {
	// ID is used in batch edit payloads to identify the target point action.
	ID *int `json:"id,omitempty"`
	// Name sets the point action name.
	Name *string `json:"name,omitempty"`
	// Description sets the point action description.
	Description *string `json:"description,omitempty"`
	// Type sets the Mautic action type key.
	Type *string `json:"type,omitempty"`
	// Delta sets the point delta.
	Delta *int `json:"delta,omitempty"`
	// IsPublished sets whether the action is published.
	IsPublished *bool `json:"isPublished,omitempty"`
	// Repeatable sets whether the action is repeatable.
	Repeatable *bool `json:"repeatable,omitempty"`
	// Properties sets raw type-specific properties.
	Properties json.RawMessage `json:"properties,omitempty"`
	// Category sets the category ID.
	Category *int `json:"category,omitempty"`
	// Group sets the point group ID.
	Group *int `json:"group,omitempty"`
}

// PointsService provides access to Mautic point action endpoints.
type PointsService struct {
	// crud implements the 10 standard point action routes.
	crud entityCRUD[PointAction, PointActionInput]
	// client is the owning HTTP client for custom point routes.
	client *Client
}

// newPointsService constructs a [PointsService] bound to c.
func newPointsService(c *Client) *PointsService {
	return &PointsService{
		crud: entityCRUD[PointAction, PointActionInput]{
			client:      c,
			basePath:    []string{"api", "points"},
			singularKey: "point",
			pluralKey:   "points",
			codec:       pointActionCodec(),
		},
		client: c,
	}
}

// List returns a single page of point actions matching opts.
func (s *PointsService) List(ctx context.Context, opts ListOptions) (Page[PointAction], *Response, error) {
	return s.crud.list(ctx, opts)
}

// All returns an iterator over all point actions matching opts.
func (s *PointsService) All(ctx context.Context, opts ListOptions) iter.Seq2[PointAction, error] {
	return s.crud.all(ctx, opts)
}

// Get retrieves a single point action by ID.
func (s *PointsService) Get(ctx context.Context, id int) (PointAction, *Response, error) {
	return s.crud.get(ctx, id, nil)
}

// Create creates a new point action.
func (s *PointsService) Create(ctx context.Context, in PointActionInput) (PointAction, *Response, error) {
	return s.crud.create(ctx, in)
}

// BatchCreate creates multiple point actions in one request.
func (s *PointsService) BatchCreate(ctx context.Context, items []PointActionInput) (BatchResult[PointAction], *Response, error) {
	return s.crud.batchCreate(ctx, items)
}

// Replace performs a full PUT replacement of point action id.
//
// WARNING: Mautic PUT clears omitted fields and creates a new record if id
// does not exist. Prefer [PointsService.Update] (PATCH) for partial edits.
func (s *PointsService) Replace(ctx context.Context, id int, in PointActionInput) (PointAction, *Response, error) {
	return s.crud.replace(ctx, id, in)
}

// Update applies a partial PATCH update to point action id.
func (s *PointsService) Update(ctx context.Context, id int, in PointActionInput) (PointAction, *Response, error) {
	return s.crud.update(ctx, id, in)
}

// BatchReplace performs a full PUT replacement of multiple point actions.
func (s *PointsService) BatchReplace(ctx context.Context, items []PointActionInput) (BatchResult[PointAction], *Response, error) {
	return s.crud.batchReplace(ctx, items)
}

// BatchUpdate applies partial PATCH updates to multiple point actions.
func (s *PointsService) BatchUpdate(ctx context.Context, items []PointActionInput) (BatchResult[PointAction], *Response, error) {
	return s.crud.batchUpdate(ctx, items)
}

// Delete permanently deletes point action id. Never retried automatically.
func (s *PointsService) Delete(ctx context.Context, id int) (PointAction, *Response, error) {
	return s.crud.delete(ctx, id)
}

// BatchDelete permanently deletes all point actions listed in ids. Never retried automatically.
func (s *PointsService) BatchDelete(ctx context.Context, ids []int) (BatchResult[PointAction], *Response, error) {
	return s.crud.batchDelete(ctx, ids)
}

// ActionTypes lists the available point action types in the Mautic instance.
func (s *PointsService) ActionTypes(ctx context.Context) (TypesMapResponse, *Response, error) {
	var out TypesMapResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "points", "actions", "types"},
	}, &out)
	return out, resp, err
}

// PointTrigger represents a Mautic point threshold trigger.
type PointTrigger struct {
	// ID is the point trigger identifier.
	ID FlexInt `json:"id"`
	// Name is the trigger name.
	Name string `json:"name"`
	// Description is the trigger description.
	Description string `json:"description"`
	// Points is the minimum point threshold that fires the trigger.
	Points FlexInt `json:"points"`
	// Color is the contact badge color assigned when triggered.
	Color string `json:"color"`
	// TriggerExistingLeads indicates whether existing contacts matching the threshold are triggered.
	TriggerExistingLeads bool `json:"triggerExistingLeads"`
	// IsPublished indicates whether the trigger is published.
	IsPublished bool `json:"isPublished"`
	// Events holds the trigger event definitions.
	Events ListMap[PointTriggerEvent] `json:"events"`
	// Category holds the point trigger category summary, if assigned.
	Category *CategorySummary `json:"category"`
	// Group holds the point group summary, if assigned.
	Group *PointGroupSummary `json:"group"`
	// DateAdded is when the trigger was created.
	DateAdded Timestamp `json:"dateAdded"`
	// DateModified is when the trigger was last updated.
	DateModified Timestamp `json:"dateModified"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.
func (p *PointTrigger) UnmarshalJSON(data []byte) error {
	type alias PointTrigger
	return unmarshalWithExtra(data, (*alias)(p), &p.Extra)
}

// PointTriggerInput holds fields for creating, updating, or replacing a [PointTrigger].
type PointTriggerInput struct {
	// ID is used in batch edit payloads to identify the target trigger.
	ID *int `json:"id,omitempty"`
	// Name sets the trigger name.
	Name *string `json:"name,omitempty"`
	// Description sets the trigger description.
	Description *string `json:"description,omitempty"`
	// Points sets the threshold score.
	Points *int `json:"points,omitempty"`
	// Color sets the badge color hex code.
	Color *string `json:"color,omitempty"`
	// TriggerExistingLeads sets whether existing leads should be triggered.
	TriggerExistingLeads *bool `json:"triggerExistingLeads,omitempty"`
	// IsPublished sets whether the trigger is published.
	IsPublished *bool `json:"isPublished,omitempty"`
	// Events sets the trigger event definitions.
	Events []PointTriggerEvent `json:"events,omitempty"`
	// Category sets the category ID.
	Category *int `json:"category,omitempty"`
	// Group sets the point group ID.
	Group *int `json:"group,omitempty"`
}

// PointTriggersService provides access to Mautic point trigger endpoints.
type PointTriggersService struct {
	// crud implements the 10 standard point trigger routes.
	crud entityCRUD[PointTrigger, PointTriggerInput]
	// client is the owning HTTP client for custom point trigger routes.
	client *Client
}

// newPointTriggersService constructs a [PointTriggersService] bound to c.
func newPointTriggersService(c *Client) *PointTriggersService {
	return &PointTriggersService{
		crud: entityCRUD[PointTrigger, PointTriggerInput]{
			client:      c,
			basePath:    []string{"api", "points", "triggers"},
			singularKey: "trigger",
			pluralKey:   "triggers",
			codec:       pointTriggerCodec(),
		},
		client: c,
	}
}

// List returns a single page of point triggers matching opts.
func (s *PointTriggersService) List(ctx context.Context, opts ListOptions) (Page[PointTrigger], *Response, error) {
	return s.crud.list(ctx, opts)
}

// All returns an iterator over all point triggers matching opts.
func (s *PointTriggersService) All(ctx context.Context, opts ListOptions) iter.Seq2[PointTrigger, error] {
	return s.crud.all(ctx, opts)
}

// Get retrieves a single point trigger by ID.
func (s *PointTriggersService) Get(ctx context.Context, id int) (PointTrigger, *Response, error) {
	return s.crud.get(ctx, id, nil)
}

// Create creates a new point trigger.
func (s *PointTriggersService) Create(ctx context.Context, in PointTriggerInput) (PointTrigger, *Response, error) {
	return s.crud.create(ctx, in)
}

// BatchCreate creates multiple point triggers in one request.
func (s *PointTriggersService) BatchCreate(ctx context.Context, items []PointTriggerInput) (BatchResult[PointTrigger], *Response, error) {
	return s.crud.batchCreate(ctx, items)
}

// Replace performs a full PUT replacement of point trigger id.
//
// WARNING: Mautic PUT clears omitted fields and creates a new record if id
// does not exist. Prefer [PointTriggersService.Update] (PATCH) for partial edits.
func (s *PointTriggersService) Replace(ctx context.Context, id int, in PointTriggerInput) (PointTrigger, *Response, error) {
	return s.crud.replace(ctx, id, in)
}

// Update applies a partial PATCH update to point trigger id.
func (s *PointTriggersService) Update(ctx context.Context, id int, in PointTriggerInput) (PointTrigger, *Response, error) {
	return s.crud.update(ctx, id, in)
}

// BatchReplace performs a full PUT replacement of multiple point triggers.
func (s *PointTriggersService) BatchReplace(ctx context.Context, items []PointTriggerInput) (BatchResult[PointTrigger], *Response, error) {
	return s.crud.batchReplace(ctx, items)
}

// BatchUpdate applies partial PATCH updates to multiple point triggers.
func (s *PointTriggersService) BatchUpdate(ctx context.Context, items []PointTriggerInput) (BatchResult[PointTrigger], *Response, error) {
	return s.crud.batchUpdate(ctx, items)
}

// Delete permanently deletes point trigger id. Never retried automatically.
func (s *PointTriggersService) Delete(ctx context.Context, id int) (PointTrigger, *Response, error) {
	return s.crud.delete(ctx, id)
}

// BatchDelete permanently deletes all point triggers listed in ids. Never retried automatically.
func (s *PointTriggersService) BatchDelete(ctx context.Context, ids []int) (BatchResult[PointTrigger], *Response, error) {
	return s.crud.batchDelete(ctx, ids)
}

// EventTypes lists available point trigger event types.
func (s *PointTriggersService) EventTypes(ctx context.Context) (TypesMapResponse, *Response, error) {
	var out TypesMapResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "points", "triggers", "events", "types"},
	}, &out)
	return out, resp, err
}

// DeleteEvents permanently deletes eventIDs from point trigger triggerID.
// Never retried automatically.
func (s *PointTriggersService) DeleteEvents(ctx context.Context, triggerID int, eventIDs []int) (PointTrigger, *Response, error) {
	tStr, err := formatEntityID(triggerID)
	if err != nil {
		return PointTrigger{}, nil, err
	}
	if len(eventIDs) == 0 {
		return PointTrigger{}, nil, errors.New("mautic: event ids must not be empty")
	}
	q := url.Values{}
	for _, id := range eventIDs {
		idStr, idErr := formatEntityID(id)
		if idErr != nil {
			return PointTrigger{}, nil, idErr
		}
		q.Add("events[]", idStr)
	}
	var raw map[string]json.RawMessage
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"api", "points", "triggers", tStr, "events", "delete"},
		query:        q,
	}, &raw)
	if err != nil {
		return PointTrigger{}, resp, err
	}
	return decodeSingleEntity[PointTrigger](raw, "trigger", resp, true)
}

// PointGroup represents a Mautic multi-score point group.
type PointGroup struct {
	// ID is the point group identifier.
	ID FlexInt `json:"id"`
	// Name is the point group name.
	Name string `json:"name"`
	// Description is the point group description.
	Description string `json:"description"`
	// IsPublished indicates whether the point group is published.
	IsPublished bool `json:"isPublished"`
	// DateAdded is when the point group was created.
	DateAdded Timestamp `json:"dateAdded"`
	// DateModified is when the point group was last updated.
	DateModified Timestamp `json:"dateModified"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.
func (g *PointGroup) UnmarshalJSON(data []byte) error {
	type alias PointGroup
	return unmarshalWithExtra(data, (*alias)(g), &g.Extra)
}

// PointGroupInput holds fields for creating, updating, or replacing a [PointGroup].
type PointGroupInput struct {
	// ID is used in batch edit payloads to identify the target point group.
	ID *int `json:"id,omitempty"`
	// Name sets the point group name.
	Name *string `json:"name,omitempty"`
	// Description sets the point group description.
	Description *string `json:"description,omitempty"`
	// IsPublished sets whether the point group is published.
	IsPublished *bool `json:"isPublished,omitempty"`
}

// PointGroupScore represents a contact's score in a specific [PointGroup].
type PointGroupScore struct {
	// Score is the numeric score value.
	Score FlexInt `json:"score"`
	// Group is the associated point group.
	Group PointGroup `json:"group"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.
func (s *PointGroupScore) UnmarshalJSON(data []byte) error {
	type alias PointGroupScore
	return unmarshalWithExtra(data, (*alias)(s), &s.Extra)
}

// PointGroupsService provides access to Mautic point group endpoints.
type PointGroupsService struct {
	// crud implements the 10 standard point group routes.
	crud entityCRUD[PointGroup, PointGroupInput]
}

// newPointGroupsService constructs a [PointGroupsService] bound to c.
func newPointGroupsService(c *Client) *PointGroupsService {
	return &PointGroupsService{
		crud: entityCRUD[PointGroup, PointGroupInput]{
			client:      c,
			basePath:    []string{"api", "points", "groups"},
			singularKey: "pointGroup",
			pluralKey:   "pointGroups",
			codec:       pointGroupCodec(),
		},
	}
}

// List returns a single page of point groups matching opts.
func (s *PointGroupsService) List(ctx context.Context, opts ListOptions) (Page[PointGroup], *Response, error) {
	return s.crud.list(ctx, opts)
}

// All returns an iterator over all point groups matching opts.
func (s *PointGroupsService) All(ctx context.Context, opts ListOptions) iter.Seq2[PointGroup, error] {
	return s.crud.all(ctx, opts)
}

// Get retrieves a single point group by ID.
func (s *PointGroupsService) Get(ctx context.Context, id int) (PointGroup, *Response, error) {
	return s.crud.get(ctx, id, nil)
}

// Create creates a new point group.
func (s *PointGroupsService) Create(ctx context.Context, in PointGroupInput) (PointGroup, *Response, error) {
	return s.crud.create(ctx, in)
}

// BatchCreate creates multiple point groups in one request.
func (s *PointGroupsService) BatchCreate(ctx context.Context, items []PointGroupInput) (BatchResult[PointGroup], *Response, error) {
	return s.crud.batchCreate(ctx, items)
}

// Replace performs a full PUT replacement of point group id.
//
// WARNING: Mautic PUT clears omitted fields and creates a new record if id
// does not exist. Prefer [PointGroupsService.Update] (PATCH) for partial edits.
func (s *PointGroupsService) Replace(ctx context.Context, id int, in PointGroupInput) (PointGroup, *Response, error) {
	return s.crud.replace(ctx, id, in)
}

// Update applies a partial PATCH update to point group id.
func (s *PointGroupsService) Update(ctx context.Context, id int, in PointGroupInput) (PointGroup, *Response, error) {
	return s.crud.update(ctx, id, in)
}

// BatchReplace performs a full PUT replacement of multiple point groups.
func (s *PointGroupsService) BatchReplace(ctx context.Context, items []PointGroupInput) (BatchResult[PointGroup], *Response, error) {
	return s.crud.batchReplace(ctx, items)
}

// BatchUpdate applies partial PATCH updates to multiple point groups.
func (s *PointGroupsService) BatchUpdate(ctx context.Context, items []PointGroupInput) (BatchResult[PointGroup], *Response, error) {
	return s.crud.batchUpdate(ctx, items)
}

// Delete permanently deletes point group id. Never retried automatically.
func (s *PointGroupsService) Delete(ctx context.Context, id int) (PointGroup, *Response, error) {
	return s.crud.delete(ctx, id)
}

// BatchDelete permanently deletes all point groups listed in ids. Never retried automatically.
func (s *PointGroupsService) BatchDelete(ctx context.Context, ids []int) (BatchResult[PointGroup], *Response, error) {
	return s.crud.batchDelete(ctx, ids)
}

// PointInsight represents a Mautic point insight resource.
type PointInsight struct {
	// ID is the point insight identifier.
	ID FlexInt `json:"id"`
	// Name is the point insight name.
	Name string `json:"name"`
	// Description is the point insight description.
	Description string `json:"description"`
	// IsPublished indicates whether the point insight is published.
	IsPublished bool `json:"isPublished"`
	// DateAdded is when the insight was created.
	DateAdded Timestamp `json:"dateAdded"`
	// DateModified is when the insight was last updated.
	DateModified Timestamp `json:"dateModified"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.
func (p *PointInsight) UnmarshalJSON(data []byte) error {
	type alias PointInsight
	return unmarshalWithExtra(data, (*alias)(p), &p.Extra)
}

// PointInsightInput holds fields for creating, updating, or replacing a [PointInsight].
type PointInsightInput struct {
	// ID is used in batch edit payloads to identify the target point insight.
	ID *int `json:"id,omitempty"`
	// Name sets the point insight name.
	Name *string `json:"name,omitempty"`
	// Description sets the point insight description.
	Description *string `json:"description,omitempty"`
	// IsPublished sets whether the point insight is published.
	IsPublished *bool `json:"isPublished,omitempty"`
}

// PointInsightsService provides access to Mautic point insight endpoints.
type PointInsightsService struct {
	// crud implements the 10 standard point insight routes.
	crud entityCRUD[PointInsight, PointInsightInput]
}

// newPointInsightsService constructs a [PointInsightsService] bound to c.
func newPointInsightsService(c *Client) *PointInsightsService {
	return &PointInsightsService{
		crud: entityCRUD[PointInsight, PointInsightInput]{
			client:      c,
			basePath:    []string{"api", "points", "insights"},
			singularKey: "pointInsight",
			pluralKey:   "pointInsights",
			codec:       pointInsightCodec(),
		},
	}
}

// List returns a single page of point insights matching opts.
func (s *PointInsightsService) List(ctx context.Context, opts ListOptions) (Page[PointInsight], *Response, error) {
	return s.crud.list(ctx, opts)
}

// All returns an iterator over all point insights matching opts.
func (s *PointInsightsService) All(ctx context.Context, opts ListOptions) iter.Seq2[PointInsight, error] {
	return s.crud.all(ctx, opts)
}

// Get retrieves a single point insight by ID.
func (s *PointInsightsService) Get(ctx context.Context, id int) (PointInsight, *Response, error) {
	return s.crud.get(ctx, id, nil)
}

// Create creates a new point insight.
func (s *PointInsightsService) Create(ctx context.Context, in PointInsightInput) (PointInsight, *Response, error) {
	return s.crud.create(ctx, in)
}

// BatchCreate creates multiple point insights in one request.
func (s *PointInsightsService) BatchCreate(ctx context.Context, items []PointInsightInput) (BatchResult[PointInsight], *Response, error) {
	return s.crud.batchCreate(ctx, items)
}

// Replace performs a full PUT replacement of point insight id.
func (s *PointInsightsService) Replace(ctx context.Context, id int, in PointInsightInput) (PointInsight, *Response, error) {
	return s.crud.replace(ctx, id, in)
}

// Update applies a partial PATCH update to point insight id.
func (s *PointInsightsService) Update(ctx context.Context, id int, in PointInsightInput) (PointInsight, *Response, error) {
	return s.crud.update(ctx, id, in)
}

// BatchReplace performs a full PUT replacement of multiple point insights.
func (s *PointInsightsService) BatchReplace(ctx context.Context, items []PointInsightInput) (BatchResult[PointInsight], *Response, error) {
	return s.crud.batchReplace(ctx, items)
}

// BatchUpdate applies partial PATCH updates to multiple point insights.
func (s *PointInsightsService) BatchUpdate(ctx context.Context, items []PointInsightInput) (BatchResult[PointInsight], *Response, error) {
	return s.crud.batchUpdate(ctx, items)
}

// Delete permanently deletes point insight id. Never retried automatically.
func (s *PointInsightsService) Delete(ctx context.Context, id int) (PointInsight, *Response, error) {
	return s.crud.delete(ctx, id)
}

// BatchDelete permanently deletes all point insights listed in ids. Never retried automatically.
func (s *PointInsightsService) BatchDelete(ctx context.Context, ids []int) (BatchResult[PointInsight], *Response, error) {
	return s.crud.batchDelete(ctx, ids)
}
