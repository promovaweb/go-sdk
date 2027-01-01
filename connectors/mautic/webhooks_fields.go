package mautic

import (
	"context"
	"encoding/json"
	"fmt"
	"iter"
	"net/http"
)

// Field objects accepted by [FieldsService].
const (
	// FieldObjectContact selects custom fields belonging to contacts.
	FieldObjectContact = "contact"
	// FieldObjectCompany selects custom fields belonging to companies.
	FieldObjectCompany = "company"
)

// Webhook represents a Mautic webhook subscription.
type Webhook struct {
	// ID is the webhook identifier.
	ID FlexInt `json:"id"`
	// Name is the webhook name.
	Name string `json:"name"`
	// Description is the webhook description.
	Description string `json:"description"`
	// WebhookURL is the destination URL receiving webhook POSTs.
	WebhookURL string `json:"webhookUrl"`
	// Secret is the HMAC-SHA256 signing secret configured for this webhook,
	// wrapped in [Secret] so it is never logged or accidentally serialized.
	Secret Secret `json:"secret"`
	// EventsOrderbyDir is the event ordering direction ("ASC" or "DESC").
	EventsOrderbyDir string `json:"eventsOrderbyDir"`
	// IsPublished indicates whether the webhook is active.
	IsPublished bool `json:"isPublished"`
	// Triggers lists the subscribed event trigger keys.
	Triggers []string `json:"triggers"`
	// Category holds the webhook category summary, if assigned.
	Category *CategorySummary `json:"category"`
	// DateAdded is when the webhook was created.
	DateAdded Timestamp `json:"dateAdded"`
	// DateModified is when the webhook was last updated.
	DateModified Timestamp `json:"dateModified"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.
func (w *Webhook) UnmarshalJSON(data []byte) error {
	type alias Webhook
	return unmarshalWithExtra(data, (*alias)(w), &w.Extra)
}

// WebhookInput holds fields for creating, updating, or replacing a [Webhook].
type WebhookInput struct {
	// ID is used in batch edit payloads to identify the target webhook.
	ID *int `json:"id,omitempty"`
	// Name sets the webhook name.
	Name *string `json:"name,omitempty"`
	// Description sets the webhook description.
	Description *string `json:"description,omitempty"`
	// WebhookURL sets the destination URL.
	WebhookURL *string `json:"webhookUrl,omitempty"`
	// Secret sets the signing secret wrapped in [Secret]. Revealed only when
	// marshaling the outgoing API request.
	Secret *Secret `json:"secret,omitempty"`
	// EventsOrderbyDir sets the ordering direction ("ASC" or "DESC").
	EventsOrderbyDir *string `json:"eventsOrderbyDir,omitempty"`
	// IsPublished sets whether the webhook is published.
	IsPublished *bool `json:"isPublished,omitempty"`
	// Triggers sets the list of subscribed event trigger keys.
	Triggers []string `json:"triggers,omitempty"`
	// Category sets the category ID.
	Category *int `json:"category,omitempty"`
}

// MarshalJSON implements [json.Marshaler], revealing [WebhookInput.Secret]
// only when serializing the outgoing HTTP request body.
func (w WebhookInput) MarshalJSON() ([]byte, error) {
	type wire struct {
		ID               *int     `json:"id,omitempty"`
		Name             *string  `json:"name,omitempty"`
		Description      *string  `json:"description,omitempty"`
		WebhookURL       *string  `json:"webhookUrl,omitempty"`
		Secret           *string  `json:"secret,omitempty"`
		EventsOrderbyDir *string  `json:"eventsOrderbyDir,omitempty"`
		IsPublished      *bool    `json:"isPublished,omitempty"`
		Triggers         []string `json:"triggers,omitempty"`
		Category         *int     `json:"category,omitempty"`
	}
	out := wire{
		ID:               w.ID,
		Name:             w.Name,
		Description:      w.Description,
		WebhookURL:       w.WebhookURL,
		EventsOrderbyDir: w.EventsOrderbyDir,
		IsPublished:      w.IsPublished,
		Triggers:         w.Triggers,
		Category:         w.Category,
	}
	if w.Secret != nil {
		raw := w.Secret.Reveal()
		out.Secret = &raw
	}
	return json.Marshal(out)
}

// WebhookTriggersResponse holds available webhook triggers returned by
// GET /api/hooks/triggers.
type WebhookTriggersResponse struct {
	// Triggers holds the raw JSON map of trigger keys to metadata.
	Triggers json.RawMessage `json:"triggers"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.
func (r *WebhookTriggersResponse) UnmarshalJSON(data []byte) error {
	type alias WebhookTriggersResponse
	return unmarshalWithExtra(data, (*alias)(r), &r.Extra)
}

// WebhooksService provides access to Mautic webhook management endpoints.
type WebhooksService struct {
	// crud implements the 10 standard webhook routes.
	crud entityCRUD[Webhook, WebhookInput]
	// client is the owning HTTP client for custom webhook routes.
	client *Client
}

// newWebhooksService constructs a [WebhooksService] bound to c.
func newWebhooksService(c *Client) *WebhooksService {
	return &WebhooksService{
		crud: entityCRUD[Webhook, WebhookInput]{
			client:      c,
			basePath:    []string{"api", "hooks"},
			singularKey: "hook",
			pluralKey:   "hooks",
			codec:       webhookCodec(),
		},
		client: c,
	}
}

// List returns a single page of webhooks matching opts.
func (s *WebhooksService) List(ctx context.Context, opts ListOptions) (Page[Webhook], *Response, error) {
	return s.crud.list(ctx, opts)
}

// All returns an iterator over all webhooks matching opts.
func (s *WebhooksService) All(ctx context.Context, opts ListOptions) iter.Seq2[Webhook, error] {
	return s.crud.all(ctx, opts)
}

// Get retrieves a single webhook by ID.
func (s *WebhooksService) Get(ctx context.Context, id int) (Webhook, *Response, error) {
	return s.crud.get(ctx, id, nil)
}

// Create creates a new webhook subscription.
func (s *WebhooksService) Create(ctx context.Context, in WebhookInput) (Webhook, *Response, error) {
	return s.crud.create(ctx, in)
}

// BatchCreate creates multiple webhooks in one request.
func (s *WebhooksService) BatchCreate(ctx context.Context, items []WebhookInput) (BatchResult[Webhook], *Response, error) {
	return s.crud.batchCreate(ctx, items)
}

// Replace performs a full PUT replacement of webhook id.
//
// WARNING: Mautic PUT clears omitted fields and creates a new record if id
// does not exist. Prefer [WebhooksService.Update] (PATCH) for partial edits.
func (s *WebhooksService) Replace(ctx context.Context, id int, in WebhookInput) (Webhook, *Response, error) {
	return s.crud.replace(ctx, id, in)
}

// Update applies a partial PATCH update to webhook id.
func (s *WebhooksService) Update(ctx context.Context, id int, in WebhookInput) (Webhook, *Response, error) {
	return s.crud.update(ctx, id, in)
}

// BatchReplace performs a full PUT replacement of multiple webhooks.
func (s *WebhooksService) BatchReplace(ctx context.Context, items []WebhookInput) (BatchResult[Webhook], *Response, error) {
	return s.crud.batchReplace(ctx, items)
}

// BatchUpdate applies partial PATCH updates to multiple webhooks.
func (s *WebhooksService) BatchUpdate(ctx context.Context, items []WebhookInput) (BatchResult[Webhook], *Response, error) {
	return s.crud.batchUpdate(ctx, items)
}

// Delete permanently deletes webhook id. Never retried automatically.
func (s *WebhooksService) Delete(ctx context.Context, id int) (Webhook, *Response, error) {
	return s.crud.delete(ctx, id)
}

// BatchDelete permanently deletes all webhooks listed in ids. Never retried automatically.
func (s *WebhooksService) BatchDelete(ctx context.Context, ids []int) (BatchResult[Webhook], *Response, error) {
	return s.crud.batchDelete(ctx, ids)
}

// Triggers lists all webhook event triggers available in the Mautic instance.
func (s *WebhooksService) Triggers(ctx context.Context) (WebhookTriggersResponse, *Response, error) {
	var out WebhookTriggersResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "hooks", "triggers"},
	}, &out)
	return out, resp, err
}

// Field represents a Mautic custom contact or company field definition.
type Field struct {
	// ID is the field identifier.
	ID FlexInt `json:"id"`
	// Label is the display label.
	Label string `json:"label"`
	// Alias is the unique column alias.
	Alias string `json:"alias"`
	// Type is the field data type (text, email, select, boolean, etc.).
	Type string `json:"type"`
	// Group is the field group (core, social, personal, professional).
	Group string `json:"group"`
	// Object is "lead" (contact) or "company".
	Object string `json:"object"`
	// DefaultValue is the default field value string.
	DefaultValue string `json:"defaultValue"`
	// IsPublished indicates whether the field is published.
	IsPublished bool `json:"isPublished"`
	// IsRequired indicates whether the field is required.
	IsRequired bool `json:"isRequired"`
	// IsPubliclyUpdatable indicates whether tracking pixels can update the field.
	IsPubliclyUpdatable bool `json:"isPubliclyUpdatable"`
	// IsUniqueIdentifier indicates whether the field participates in deduplication.
	IsUniqueIdentifier bool `json:"isUniqueIdentifier"`
	// Order is the field display order.
	Order FlexInt `json:"order"`
	// Properties holds raw type-specific properties (such as select options).
	Properties json.RawMessage `json:"properties"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.
func (f *Field) UnmarshalJSON(data []byte) error {
	type alias Field
	return unmarshalWithExtra(data, (*alias)(f), &f.Extra)
}

// FieldInput holds fields for creating, updating, or replacing a [Field].
type FieldInput struct {
	// ID is used in batch edit payloads to identify the target field.
	ID *int `json:"id,omitempty"`
	// Label sets the field label.
	Label *string `json:"label,omitempty"`
	// Alias sets the field alias.
	Alias *string `json:"alias,omitempty"`
	// Type sets the field data type.
	Type *string `json:"type,omitempty"`
	// Group sets the field group.
	Group *string `json:"group,omitempty"`
	// Object sets the owning object ("lead" or "company").
	Object *string `json:"object,omitempty"`
	// DefaultValue sets the default value.
	DefaultValue *string `json:"defaultValue,omitempty"`
	// IsPublished sets whether the field is published.
	IsPublished *bool `json:"isPublished,omitempty"`
	// IsRequired sets whether the field is required.
	IsRequired *bool `json:"isRequired,omitempty"`
	// IsPubliclyUpdatable sets whether the field is publicly updatable.
	IsPubliclyUpdatable *bool `json:"isPubliclyUpdatable,omitempty"`
	// IsUniqueIdentifier sets whether the field is a unique identifier.
	IsUniqueIdentifier *bool `json:"isUniqueIdentifier,omitempty"`
	// Order sets the display order.
	Order *int `json:"order,omitempty"`
	// Properties sets raw type-specific properties.
	Properties json.RawMessage `json:"properties,omitempty"`
}

// FieldsService provides access to Mautic custom field endpoints for
// [FieldObjectContact] ("contact") and [FieldObjectCompany] ("company").
type FieldsService struct {
	// client is the owning HTTP client.
	client *Client
}

// newFieldsService constructs a [FieldsService] bound to c.
func newFieldsService(c *Client) *FieldsService {
	return &FieldsService{client: c}
}

// crudFor validates object ("contact" or "company") and returns an entityCRUD
// targeting /api/fields/{object}.
func (s *FieldsService) crudFor(object string) (entityCRUD[Field, FieldInput], error) {
	switch object {
	case FieldObjectContact, FieldObjectCompany:
		return entityCRUD[Field, FieldInput]{
			client:      s.client,
			basePath:    []string{"api", "fields", object},
			singularKey: "field",
			pluralKey:   "fields",
			codec:       fieldCodec(),
		}, nil
	default:
		return entityCRUD[Field, FieldInput]{}, fmt.Errorf("mautic: invalid field object %q (want contact or company)", object)
	}
}

// List returns a single page of custom fields for object ("contact" or "company").
func (s *FieldsService) List(ctx context.Context, object string, opts ListOptions) (Page[Field], *Response, error) {
	crud, err := s.crudFor(object)
	if err != nil {
		return Page[Field]{}, nil, err
	}
	return crud.list(ctx, opts)
}

// All returns an iterator over all custom fields for object.
func (s *FieldsService) All(ctx context.Context, object string, opts ListOptions) iter.Seq2[Field, error] {
	crud, err := s.crudFor(object)
	if err != nil {
		return func(yield func(Field, error) bool) {
			yield(Field{}, err)
		}
	}
	return crud.all(ctx, opts)
}

// Get retrieves a single custom field by object and ID.
func (s *FieldsService) Get(ctx context.Context, object string, id int) (Field, *Response, error) {
	crud, err := s.crudFor(object)
	if err != nil {
		return Field{}, nil, err
	}
	return crud.get(ctx, id, nil)
}

// Create creates a new custom field on object.
func (s *FieldsService) Create(ctx context.Context, object string, in FieldInput) (Field, *Response, error) {
	crud, err := s.crudFor(object)
	if err != nil {
		return Field{}, nil, err
	}
	return crud.create(ctx, in)
}

// BatchCreate creates multiple custom fields on object in one request.
func (s *FieldsService) BatchCreate(ctx context.Context, object string, items []FieldInput) (BatchResult[Field], *Response, error) {
	crud, err := s.crudFor(object)
	if err != nil {
		return BatchResult[Field]{}, nil, err
	}
	return crud.batchCreate(ctx, items)
}

// Replace performs a full PUT replacement of custom field id on object.
//
// WARNING: Mautic PUT clears omitted fields and creates a new record if id
// does not exist. Prefer [FieldsService.Update] (PATCH) for partial edits.
func (s *FieldsService) Replace(ctx context.Context, object string, id int, in FieldInput) (Field, *Response, error) {
	crud, err := s.crudFor(object)
	if err != nil {
		return Field{}, nil, err
	}
	return crud.replace(ctx, id, in)
}

// Update applies a partial PATCH update to custom field id on object.
func (s *FieldsService) Update(ctx context.Context, object string, id int, in FieldInput) (Field, *Response, error) {
	crud, err := s.crudFor(object)
	if err != nil {
		return Field{}, nil, err
	}
	return crud.update(ctx, id, in)
}

// BatchReplace performs a full PUT replacement of multiple custom fields on object.
func (s *FieldsService) BatchReplace(ctx context.Context, object string, items []FieldInput) (BatchResult[Field], *Response, error) {
	crud, err := s.crudFor(object)
	if err != nil {
		return BatchResult[Field]{}, nil, err
	}
	return crud.batchReplace(ctx, items)
}

// BatchUpdate applies partial PATCH updates to multiple custom fields on object.
func (s *FieldsService) BatchUpdate(ctx context.Context, object string, items []FieldInput) (BatchResult[Field], *Response, error) {
	crud, err := s.crudFor(object)
	if err != nil {
		return BatchResult[Field]{}, nil, err
	}
	return crud.batchUpdate(ctx, items)
}

// Delete permanently deletes custom field id on object. Never retried automatically.
func (s *FieldsService) Delete(ctx context.Context, object string, id int) (Field, *Response, error) {
	crud, err := s.crudFor(object)
	if err != nil {
		return Field{}, nil, err
	}
	return crud.delete(ctx, id)
}

// BatchDelete permanently deletes custom fields listed in ids on object. Never retried automatically.
func (s *FieldsService) BatchDelete(ctx context.Context, object string, ids []int) (BatchResult[Field], *Response, error) {
	crud, err := s.crudFor(object)
	if err != nil {
		return BatchResult[Field]{}, nil, err
	}
	return crud.batchDelete(ctx, ids)
}

// Note represents a note attached to a Mautic contact.
type Note struct {
	// ID is the note identifier.
	ID FlexInt `json:"id"`
	// Lead holds the owning contact summary.
	Lead *ContactSummary `json:"lead"`
	// Type is the note type (general, email, call, meeting).
	Type string `json:"type"`
	// Text is the note body content.
	Text string `json:"text"`
	// DateTime is the note event timestamp.
	DateTime Timestamp `json:"dateTime"`
	// DateAdded is when the note was created.
	DateAdded Timestamp `json:"dateAdded"`
	// DateModified is when the note was last updated.
	DateModified Timestamp `json:"dateModified"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.
func (n *Note) UnmarshalJSON(data []byte) error {
	type alias Note
	return unmarshalWithExtra(data, (*alias)(n), &n.Extra)
}

// NoteInput holds fields for creating, updating, or replacing a [Note].
type NoteInput struct {
	// ID is used in batch edit payloads to identify the target note.
	ID *int `json:"id,omitempty"`
	// Lead sets the owning contact ID.
	Lead *int `json:"lead,omitempty"`
	// Type sets the note type.
	Type *string `json:"type,omitempty"`
	// Text sets the note body.
	Text *string `json:"text,omitempty"`
	// DateTime sets the note timestamp string.
	DateTime *string `json:"dateTime,omitempty"`
}

// NotesService provides access to Mautic note endpoints.
type NotesService struct {
	// crud implements the 10 standard note routes.
	crud entityCRUD[Note, NoteInput]
}

// newNotesService constructs a [NotesService] bound to c.
func newNotesService(c *Client) *NotesService {
	return &NotesService{
		crud: entityCRUD[Note, NoteInput]{
			client:      c,
			basePath:    []string{"api", "notes"},
			singularKey: "note",
			pluralKey:   "notes",
			codec:       noteCodec(),
		},
	}
}

// List returns a single page of notes matching opts.
func (s *NotesService) List(ctx context.Context, opts ListOptions) (Page[Note], *Response, error) {
	return s.crud.list(ctx, opts)
}

// All returns an iterator over all notes matching opts.
func (s *NotesService) All(ctx context.Context, opts ListOptions) iter.Seq2[Note, error] {
	return s.crud.all(ctx, opts)
}

// Get retrieves a single note by ID.
func (s *NotesService) Get(ctx context.Context, id int) (Note, *Response, error) {
	return s.crud.get(ctx, id, nil)
}

// Create creates a new note.
func (s *NotesService) Create(ctx context.Context, in NoteInput) (Note, *Response, error) {
	return s.crud.create(ctx, in)
}

// BatchCreate creates multiple notes in one request.
func (s *NotesService) BatchCreate(ctx context.Context, items []NoteInput) (BatchResult[Note], *Response, error) {
	return s.crud.batchCreate(ctx, items)
}

// Replace performs a full PUT replacement of note id.
func (s *NotesService) Replace(ctx context.Context, id int, in NoteInput) (Note, *Response, error) {
	return s.crud.replace(ctx, id, in)
}

// Update applies a partial PATCH update to note id.
func (s *NotesService) Update(ctx context.Context, id int, in NoteInput) (Note, *Response, error) {
	return s.crud.update(ctx, id, in)
}

// BatchReplace performs a full PUT replacement of multiple notes.
func (s *NotesService) BatchReplace(ctx context.Context, items []NoteInput) (BatchResult[Note], *Response, error) {
	return s.crud.batchReplace(ctx, items)
}

// BatchUpdate applies partial PATCH updates to multiple notes.
func (s *NotesService) BatchUpdate(ctx context.Context, items []NoteInput) (BatchResult[Note], *Response, error) {
	return s.crud.batchUpdate(ctx, items)
}

// Delete permanently deletes note id. Never retried automatically.
func (s *NotesService) Delete(ctx context.Context, id int) (Note, *Response, error) {
	return s.crud.delete(ctx, id)
}

// BatchDelete permanently deletes all notes listed in ids. Never retried automatically.
func (s *NotesService) BatchDelete(ctx context.Context, ids []int) (BatchResult[Note], *Response, error) {
	return s.crud.batchDelete(ctx, ids)
}

// Stage represents a Mautic lifecycle stage.
type Stage struct {
	// ID is the stage identifier.
	ID FlexInt `json:"id"`
	// Name is the stage name.
	Name string `json:"name"`
	// Description is the stage description.
	Description string `json:"description"`
	// Weight is the numeric priority weight of the stage.
	Weight FlexInt `json:"weight"`
	// IsPublished indicates whether the stage is published.
	IsPublished bool `json:"isPublished"`
	// Category holds the stage category summary, if assigned.
	Category *CategorySummary `json:"category"`
	// DateAdded is when the stage was created.
	DateAdded Timestamp `json:"dateAdded"`
	// DateModified is when the stage was last updated.
	DateModified Timestamp `json:"dateModified"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.
func (s *Stage) UnmarshalJSON(data []byte) error {
	type alias Stage
	return unmarshalWithExtra(data, (*alias)(s), &s.Extra)
}

// StageInput holds fields for creating, updating, or replacing a [Stage].
type StageInput struct {
	// ID is used in batch edit payloads to identify the target stage.
	ID *int `json:"id,omitempty"`
	// Name sets the stage name.
	Name *string `json:"name,omitempty"`
	// Description sets the stage description.
	Description *string `json:"description,omitempty"`
	// Weight sets the stage weight.
	Weight *int `json:"weight,omitempty"`
	// IsPublished sets whether the stage is published.
	IsPublished *bool `json:"isPublished,omitempty"`
	// Category sets the category ID.
	Category *int `json:"category,omitempty"`
}

// StagesService provides access to Mautic lifecycle stage endpoints.
type StagesService struct {
	// crud implements the 10 standard stage routes.
	crud entityCRUD[Stage, StageInput]
	// client is the owning HTTP client for custom stage routes.
	client *Client
}

// newStagesService constructs a [StagesService] bound to c.
func newStagesService(c *Client) *StagesService {
	return &StagesService{
		crud: entityCRUD[Stage, StageInput]{
			client:      c,
			basePath:    []string{"api", "stages"},
			singularKey: "stage",
			pluralKey:   "stages",
			codec:       stageCodec(),
		},
		client: c,
	}
}

// List returns a single page of stages matching opts.
func (s *StagesService) List(ctx context.Context, opts ListOptions) (Page[Stage], *Response, error) {
	return s.crud.list(ctx, opts)
}

// All returns an iterator over all stages matching opts.
func (s *StagesService) All(ctx context.Context, opts ListOptions) iter.Seq2[Stage, error] {
	return s.crud.all(ctx, opts)
}

// Get retrieves a single stage by ID.
func (s *StagesService) Get(ctx context.Context, id int) (Stage, *Response, error) {
	return s.crud.get(ctx, id, nil)
}

// Create creates a new stage.
func (s *StagesService) Create(ctx context.Context, in StageInput) (Stage, *Response, error) {
	return s.crud.create(ctx, in)
}

// BatchCreate creates multiple stages in one request.
func (s *StagesService) BatchCreate(ctx context.Context, items []StageInput) (BatchResult[Stage], *Response, error) {
	return s.crud.batchCreate(ctx, items)
}

// Replace performs a full PUT replacement of stage id.
func (s *StagesService) Replace(ctx context.Context, id int, in StageInput) (Stage, *Response, error) {
	return s.crud.replace(ctx, id, in)
}

// Update applies a partial PATCH update to stage id.
func (s *StagesService) Update(ctx context.Context, id int, in StageInput) (Stage, *Response, error) {
	return s.crud.update(ctx, id, in)
}

// BatchReplace performs a full PUT replacement of multiple stages.
func (s *StagesService) BatchReplace(ctx context.Context, items []StageInput) (BatchResult[Stage], *Response, error) {
	return s.crud.batchReplace(ctx, items)
}

// BatchUpdate applies partial PATCH updates to multiple stages.
func (s *StagesService) BatchUpdate(ctx context.Context, items []StageInput) (BatchResult[Stage], *Response, error) {
	return s.crud.batchUpdate(ctx, items)
}

// Delete permanently deletes stage id. Never retried automatically.
func (s *StagesService) Delete(ctx context.Context, id int) (Stage, *Response, error) {
	return s.crud.delete(ctx, id)
}

// BatchDelete permanently deletes all stages listed in ids. Never retried automatically.
func (s *StagesService) BatchDelete(ctx context.Context, ids []int) (BatchResult[Stage], *Response, error) {
	return s.crud.batchDelete(ctx, ids)
}

// AddContact moves contactID into stage id.
func (s *StagesService) AddContact(ctx context.Context, id, contactID int) (SuccessResponse, *Response, error) {
	idStr, err := formatEntityID(id)
	if err != nil {
		return SuccessResponse{}, nil, err
	}
	cidStr, err := formatEntityID(contactID)
	if err != nil {
		return SuccessResponse{}, nil, err
	}
	var out SuccessResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "stages", idStr, "contact", cidStr, "add"},
	}, &out)
	return out, resp, err
}

// RemoveContact removes contactID from stage id.
func (s *StagesService) RemoveContact(ctx context.Context, id, contactID int) (SuccessResponse, *Response, error) {
	idStr, err := formatEntityID(id)
	if err != nil {
		return SuccessResponse{}, nil, err
	}
	cidStr, err := formatEntityID(contactID)
	if err != nil {
		return SuccessResponse{}, nil, err
	}
	var out SuccessResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "stages", idStr, "contact", cidStr, "remove"},
	}, &out)
	return out, resp, err
}

// Category represents a Mautic category.
type Category struct {
	// ID is the category identifier.
	ID FlexInt `json:"id"`
	// Title is the category title.
	Title string `json:"title"`
	// Alias is the category alias.
	Alias string `json:"alias"`
	// Description is the category description.
	Description string `json:"description"`
	// Color is the hex color code.
	Color string `json:"color"`
	// Bundle is the Mautic bundle name (e.g. "global", "email", "campaign").
	Bundle string `json:"bundle"`
	// IsPublished indicates whether the category is published.
	IsPublished bool `json:"isPublished"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.
func (c *Category) UnmarshalJSON(data []byte) error {
	type alias Category
	return unmarshalWithExtra(data, (*alias)(c), &c.Extra)
}

// CategoryInput holds fields for creating, updating, or replacing a [Category].
type CategoryInput struct {
	// ID is used in batch edit payloads to identify the target category.
	ID *int `json:"id,omitempty"`
	// Title sets the category title.
	Title *string `json:"title,omitempty"`
	// Alias sets the category alias.
	Alias *string `json:"alias,omitempty"`
	// Description sets the category description.
	Description *string `json:"description,omitempty"`
	// Color sets the hex color code.
	Color *string `json:"color,omitempty"`
	// Bundle sets the Mautic bundle name.
	Bundle *string `json:"bundle,omitempty"`
	// IsPublished sets whether the category is published.
	IsPublished *bool `json:"isPublished,omitempty"`
}

// CategoriesService provides access to Mautic category endpoints.
type CategoriesService struct {
	// crud implements the 10 standard category routes.
	crud entityCRUD[Category, CategoryInput]
}

// newCategoriesService constructs a [CategoriesService] bound to c.
func newCategoriesService(c *Client) *CategoriesService {
	return &CategoriesService{
		crud: entityCRUD[Category, CategoryInput]{
			client:      c,
			basePath:    []string{"api", "categories"},
			singularKey: "category",
			pluralKey:   "categories",
			codec:       categoryCodec(),
		},
	}
}

// List returns a single page of categories matching opts.
func (s *CategoriesService) List(ctx context.Context, opts ListOptions) (Page[Category], *Response, error) {
	return s.crud.list(ctx, opts)
}

// All returns an iterator over all categories matching opts.
func (s *CategoriesService) All(ctx context.Context, opts ListOptions) iter.Seq2[Category, error] {
	return s.crud.all(ctx, opts)
}

// Get retrieves a single category by ID.
func (s *CategoriesService) Get(ctx context.Context, id int) (Category, *Response, error) {
	return s.crud.get(ctx, id, nil)
}

// Create creates a new category.
func (s *CategoriesService) Create(ctx context.Context, in CategoryInput) (Category, *Response, error) {
	return s.crud.create(ctx, in)
}

// BatchCreate creates multiple categories in one request.
func (s *CategoriesService) BatchCreate(ctx context.Context, items []CategoryInput) (BatchResult[Category], *Response, error) {
	return s.crud.batchCreate(ctx, items)
}

// Replace performs a full PUT replacement of category id.
func (s *CategoriesService) Replace(ctx context.Context, id int, in CategoryInput) (Category, *Response, error) {
	return s.crud.replace(ctx, id, in)
}

// Update applies a partial PATCH update to category id.
func (s *CategoriesService) Update(ctx context.Context, id int, in CategoryInput) (Category, *Response, error) {
	return s.crud.update(ctx, id, in)
}

// BatchReplace performs a full PUT replacement of multiple categories.
func (s *CategoriesService) BatchReplace(ctx context.Context, items []CategoryInput) (BatchResult[Category], *Response, error) {
	return s.crud.batchReplace(ctx, items)
}

// BatchUpdate applies partial PATCH updates to multiple categories.
func (s *CategoriesService) BatchUpdate(ctx context.Context, items []CategoryInput) (BatchResult[Category], *Response, error) {
	return s.crud.batchUpdate(ctx, items)
}

// Delete permanently deletes category id. Never retried automatically.
func (s *CategoriesService) Delete(ctx context.Context, id int) (Category, *Response, error) {
	return s.crud.delete(ctx, id)
}

// BatchDelete permanently deletes all categories listed in ids. Never retried automatically.
func (s *CategoriesService) BatchDelete(ctx context.Context, ids []int) (BatchResult[Category], *Response, error) {
	return s.crud.batchDelete(ctx, ids)
}

// Project represents a Mautic 7+ project used to group related entities.
type Project struct {
	// ID is the project identifier.
	ID FlexInt `json:"id"`
	// Name is the project name.
	Name string `json:"name"`
	// Description is the project description.
	Description string `json:"description"`
	// Properties holds raw project metadata.
	Properties json.RawMessage `json:"properties"`
	// DateAdded is when the project was created.
	DateAdded Timestamp `json:"dateAdded"`
	// DateModified is when the project was last updated.
	DateModified Timestamp `json:"dateModified"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.
func (p *Project) UnmarshalJSON(data []byte) error {
	type alias Project
	return unmarshalWithExtra(data, (*alias)(p), &p.Extra)
}

// ProjectInput holds fields for creating, updating, or replacing a [Project].
type ProjectInput struct {
	// ID is used in batch edit payloads to identify the target project.
	ID *int `json:"id,omitempty"`
	// Name sets the project name.
	Name *string `json:"name,omitempty"`
	// Description sets the project description.
	Description *string `json:"description,omitempty"`
	// Properties sets raw project metadata.
	Properties json.RawMessage `json:"properties,omitempty"`
}

// ProjectsService provides access to Mautic 7+ project endpoints.
type ProjectsService struct {
	// crud implements the 10 standard project routes.
	crud entityCRUD[Project, ProjectInput]
}

// newProjectsService constructs a [ProjectsService] bound to c.
func newProjectsService(c *Client) *ProjectsService {
	return &ProjectsService{
		crud: entityCRUD[Project, ProjectInput]{
			client:      c,
			basePath:    []string{"api", "projects"},
			singularKey: "project",
			pluralKey:   "projects",
			codec:       projectCodec(),
		},
	}
}

// List returns a single page of projects matching opts.
func (s *ProjectsService) List(ctx context.Context, opts ListOptions) (Page[Project], *Response, error) {
	return s.crud.list(ctx, opts)
}

// All returns an iterator over all projects matching opts.
func (s *ProjectsService) All(ctx context.Context, opts ListOptions) iter.Seq2[Project, error] {
	return s.crud.all(ctx, opts)
}

// Get retrieves a single project by ID.
func (s *ProjectsService) Get(ctx context.Context, id int) (Project, *Response, error) {
	return s.crud.get(ctx, id, nil)
}

// Create creates a new project.
func (s *ProjectsService) Create(ctx context.Context, in ProjectInput) (Project, *Response, error) {
	return s.crud.create(ctx, in)
}

// BatchCreate creates multiple projects in one request.
func (s *ProjectsService) BatchCreate(ctx context.Context, items []ProjectInput) (BatchResult[Project], *Response, error) {
	return s.crud.batchCreate(ctx, items)
}

// Replace performs a full PUT replacement of project id.
func (s *ProjectsService) Replace(ctx context.Context, id int, in ProjectInput) (Project, *Response, error) {
	return s.crud.replace(ctx, id, in)
}

// Update applies a partial PATCH update to project id.
func (s *ProjectsService) Update(ctx context.Context, id int, in ProjectInput) (Project, *Response, error) {
	return s.crud.update(ctx, id, in)
}

// BatchReplace performs a full PUT replacement of multiple projects.
func (s *ProjectsService) BatchReplace(ctx context.Context, items []ProjectInput) (BatchResult[Project], *Response, error) {
	return s.crud.batchReplace(ctx, items)
}

// BatchUpdate applies partial PATCH updates to multiple projects.
func (s *ProjectsService) BatchUpdate(ctx context.Context, items []ProjectInput) (BatchResult[Project], *Response, error) {
	return s.crud.batchUpdate(ctx, items)
}

// Delete permanently deletes project id. Never retried automatically.
func (s *ProjectsService) Delete(ctx context.Context, id int) (Project, *Response, error) {
	return s.crud.delete(ctx, id)
}

// BatchDelete permanently deletes all projects listed in ids. Never retried automatically.
func (s *ProjectsService) BatchDelete(ctx context.Context, ids []int) (BatchResult[Project], *Response, error) {
	return s.crud.batchDelete(ctx, ids)
}
