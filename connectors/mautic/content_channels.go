package mautic

import (
	"context"
	"encoding/json"
	"iter"
	"net/http"
)

// Asset represents a Mautic trackable downloadable asset.
type Asset struct {
	// ID is the asset identifier.
	ID FlexInt `json:"id"`
	// Title is the asset title.
	Title string `json:"title"`
	// Alias is the URL alias.
	Alias string `json:"alias"`
	// Description is the asset description.
	Description string `json:"description"`
	// StorageLocation is "local" or "remote".
	StorageLocation string `json:"storageLocation"`
	// Path is the local file path.
	Path string `json:"path"`
	// RemotePath is the remote file URL.
	RemotePath string `json:"remotePath"`
	// OriginalFileName is the uploaded filename.
	OriginalFileName string `json:"originalFileName"`
	// MIME is the asset MIME type.
	MIME string `json:"mime"`
	// Size is the file size in bytes.
	Size FlexInt `json:"size"`
	// DownloadCount is the total download count.
	DownloadCount FlexInt `json:"downloadCount"`
	// UniqueDownloadCount is the unique download count.
	UniqueDownloadCount FlexInt `json:"uniqueDownloadCount"`
	// DownloadURL is the public tracked download URL.
	DownloadURL string `json:"downloadUrl"`
	// IsPublished indicates whether the asset is published.
	IsPublished bool `json:"isPublished"`
	// Category holds the asset category summary, if assigned.
	Category *CategorySummary `json:"category"`
	// DateAdded is when the asset was created.
	DateAdded Timestamp `json:"dateAdded"`
	// DateModified is when the asset was last updated.
	DateModified Timestamp `json:"dateModified"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.
func (a *Asset) UnmarshalJSON(data []byte) error {
	type alias Asset
	return unmarshalWithExtra(data, (*alias)(a), &a.Extra)
}

// AssetInput holds fields for creating, updating, or replacing an [Asset].
type AssetInput struct {
	// ID is used in batch edit payloads to identify the target asset.
	ID *int `json:"id,omitempty"`
	// Title sets the asset title.
	Title *string `json:"title,omitempty"`
	// Alias sets the asset alias.
	Alias *string `json:"alias,omitempty"`
	// Description sets the asset description.
	Description *string `json:"description,omitempty"`
	// StorageLocation sets "local" or "remote".
	StorageLocation *string `json:"storageLocation,omitempty"`
	// File sets the filename previously uploaded to the assets directory.
	File *string `json:"file,omitempty"`
	// RemotePath sets the remote file URL.
	RemotePath *string `json:"remotePath,omitempty"`
	// IsPublished sets whether the asset is published.
	IsPublished *bool `json:"isPublished,omitempty"`
	// Category sets the category ID.
	Category *int `json:"category,omitempty"`
}

// AssetsService provides access to Mautic asset endpoints.
type AssetsService struct {
	// crud implements the 10 standard asset routes.
	crud entityCRUD[Asset, AssetInput]
}

// newAssetsService constructs an [AssetsService] bound to c.
func newAssetsService(c *Client) *AssetsService {
	return &AssetsService{
		crud: entityCRUD[Asset, AssetInput]{
			client:      c,
			basePath:    []string{"api", "assets"},
			singularKey: "asset",
			pluralKey:   "assets",
			codec:       assetCodec(),
		},
	}
}

// List returns a single page of assets matching opts.
func (s *AssetsService) List(ctx context.Context, opts ListOptions) (Page[Asset], *Response, error) {
	return s.crud.list(ctx, opts)
}

// All returns an iterator over all assets matching opts.
func (s *AssetsService) All(ctx context.Context, opts ListOptions) iter.Seq2[Asset, error] {
	return s.crud.all(ctx, opts)
}

// Get retrieves a single asset by ID.
func (s *AssetsService) Get(ctx context.Context, id int) (Asset, *Response, error) {
	return s.crud.get(ctx, id, nil)
}

// Create creates a new asset.
func (s *AssetsService) Create(ctx context.Context, in AssetInput) (Asset, *Response, error) {
	return s.crud.create(ctx, in)
}

// BatchCreate creates multiple assets in one request.
func (s *AssetsService) BatchCreate(ctx context.Context, items []AssetInput) (BatchResult[Asset], *Response, error) {
	return s.crud.batchCreate(ctx, items)
}

// Replace performs a full PUT replacement of asset id.
func (s *AssetsService) Replace(ctx context.Context, id int, in AssetInput) (Asset, *Response, error) {
	return s.crud.replace(ctx, id, in)
}

// Update applies a partial PATCH update to asset id.
func (s *AssetsService) Update(ctx context.Context, id int, in AssetInput) (Asset, *Response, error) {
	return s.crud.update(ctx, id, in)
}

// BatchReplace performs a full PUT replacement of multiple assets.
func (s *AssetsService) BatchReplace(ctx context.Context, items []AssetInput) (BatchResult[Asset], *Response, error) {
	return s.crud.batchReplace(ctx, items)
}

// BatchUpdate applies partial PATCH updates to multiple assets.
func (s *AssetsService) BatchUpdate(ctx context.Context, items []AssetInput) (BatchResult[Asset], *Response, error) {
	return s.crud.batchUpdate(ctx, items)
}

// Delete permanently deletes asset id. Never retried automatically.
func (s *AssetsService) Delete(ctx context.Context, id int) (Asset, *Response, error) {
	return s.crud.delete(ctx, id)
}

// BatchDelete permanently deletes all assets listed in ids. Never retried automatically.
func (s *AssetsService) BatchDelete(ctx context.Context, ids []int) (BatchResult[Asset], *Response, error) {
	return s.crud.batchDelete(ctx, ids)
}

// LandingPage represents a Mautic landing page.
type LandingPage struct {
	// ID is the page identifier.
	ID FlexInt `json:"id"`
	// Title is the page title.
	Title string `json:"title"`
	// Alias is the URL slug.
	Alias string `json:"alias"`
	// CustomHTML is the page HTML body.
	CustomHTML string `json:"customHtml"`
	// Template is the theme template name.
	Template string `json:"template"`
	// Language is the locale code.
	Language string `json:"language"`
	// IsPublished indicates whether the page is published.
	IsPublished bool `json:"isPublished"`
	// Hits is the total page view count.
	Hits FlexInt `json:"hits"`
	// UniqueHits is the unique visitor view count.
	UniqueHits FlexInt `json:"uniqueHits"`
	// Category holds the asset category summary, if assigned.
	Category *CategorySummary `json:"category"`
	// DateAdded is when the page was created.
	DateAdded Timestamp `json:"dateAdded"`
	// DateModified is when the page was last updated.
	DateModified Timestamp `json:"dateModified"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.
func (p *LandingPage) UnmarshalJSON(data []byte) error {
	type alias LandingPage
	return unmarshalWithExtra(data, (*alias)(p), &p.Extra)
}

// LandingPageInput holds fields for creating, updating, or replacing a [LandingPage].
type LandingPageInput struct {
	// ID is used in batch edit payloads to identify the target page.
	ID *int `json:"id,omitempty"`
	// Title sets the page title.
	Title *string `json:"title,omitempty"`
	// Alias sets the URL slug.
	Alias *string `json:"alias,omitempty"`
	// CustomHTML sets the HTML content.
	CustomHTML *string `json:"customHtml,omitempty"`
	// Template sets the theme template name.
	Template *string `json:"template,omitempty"`
	// Language sets the locale code.
	Language *string `json:"language,omitempty"`
	// IsPublished sets whether the page is published.
	IsPublished *bool `json:"isPublished,omitempty"`
	// Category sets the category ID.
	Category *int `json:"category,omitempty"`
}

// PagesService provides access to Mautic landing page endpoints.
type PagesService struct {
	// crud implements the 10 standard page routes.
	crud entityCRUD[LandingPage, LandingPageInput]
}

// newPagesService constructs a [PagesService] bound to c.
func newPagesService(c *Client) *PagesService {
	return &PagesService{
		crud: entityCRUD[LandingPage, LandingPageInput]{
			client:      c,
			basePath:    []string{"api", "pages"},
			singularKey: "page",
			pluralKey:   "pages",
			codec:       landingPageCodec(),
		},
	}
}

// List returns a single page of landing pages matching opts.
func (s *PagesService) List(ctx context.Context, opts ListOptions) (Page[LandingPage], *Response, error) {
	return s.crud.list(ctx, opts)
}

// All returns an iterator over all landing pages matching opts.
func (s *PagesService) All(ctx context.Context, opts ListOptions) iter.Seq2[LandingPage, error] {
	return s.crud.all(ctx, opts)
}

// Get retrieves a single landing page by ID.
func (s *PagesService) Get(ctx context.Context, id int) (LandingPage, *Response, error) {
	return s.crud.get(ctx, id, nil)
}

// Create creates a new landing page.
func (s *PagesService) Create(ctx context.Context, in LandingPageInput) (LandingPage, *Response, error) {
	return s.crud.create(ctx, in)
}

// BatchCreate creates multiple landing pages in one request.
func (s *PagesService) BatchCreate(ctx context.Context, items []LandingPageInput) (BatchResult[LandingPage], *Response, error) {
	return s.crud.batchCreate(ctx, items)
}

// Replace performs a full PUT replacement of landing page id.
func (s *PagesService) Replace(ctx context.Context, id int, in LandingPageInput) (LandingPage, *Response, error) {
	return s.crud.replace(ctx, id, in)
}

// Update applies a partial PATCH update to landing page id.
func (s *PagesService) Update(ctx context.Context, id int, in LandingPageInput) (LandingPage, *Response, error) {
	return s.crud.update(ctx, id, in)
}

// BatchReplace performs a full PUT replacement of multiple landing pages.
func (s *PagesService) BatchReplace(ctx context.Context, items []LandingPageInput) (BatchResult[LandingPage], *Response, error) {
	return s.crud.batchReplace(ctx, items)
}

// BatchUpdate applies partial PATCH updates to multiple landing pages.
func (s *PagesService) BatchUpdate(ctx context.Context, items []LandingPageInput) (BatchResult[LandingPage], *Response, error) {
	return s.crud.batchUpdate(ctx, items)
}

// Delete permanently deletes landing page id. Never retried automatically.
func (s *PagesService) Delete(ctx context.Context, id int) (LandingPage, *Response, error) {
	return s.crud.delete(ctx, id)
}

// BatchDelete permanently deletes all landing pages listed in ids. Never retried automatically.
func (s *PagesService) BatchDelete(ctx context.Context, ids []int) (BatchResult[LandingPage], *Response, error) {
	return s.crud.batchDelete(ctx, ids)
}

// DynamicContent represents a Mautic Dynamic Web Content (DWC) item.
type DynamicContent struct {
	// ID is the dynamic content identifier.
	ID FlexInt `json:"id"`
	// Name is the dynamic content name.
	Name string `json:"name"`
	// Description is the description.
	Description string `json:"description"`
	// SlotName is the HTML slot identifier.
	SlotName string `json:"slotName"`
	// Content is the HTML content rendered in the slot.
	Content string `json:"content"`
	// IsCampaignBased indicates whether delivery is driven by a campaign.
	IsCampaignBased bool `json:"isCampaignBased"`
	// IsPublished indicates whether the item is published.
	IsPublished bool `json:"isPublished"`
	// Filters holds the dynamic content filter rules.
	Filters ListMap[FilterRule] `json:"filters"`
	// Category holds the asset category summary, if assigned.
	Category *CategorySummary `json:"category"`
	// DateAdded is when the item was created.
	DateAdded Timestamp `json:"dateAdded"`
	// DateModified is when the item was last updated.
	DateModified Timestamp `json:"dateModified"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.
func (d *DynamicContent) UnmarshalJSON(data []byte) error {
	type alias DynamicContent
	return unmarshalWithExtra(data, (*alias)(d), &d.Extra)
}

// DynamicContentInput holds fields for creating, updating, or replacing a [DynamicContent].
type DynamicContentInput struct {
	// ID is used in batch edit payloads to identify the target item.
	ID *int `json:"id,omitempty"`
	// Name sets the item name.
	Name *string `json:"name,omitempty"`
	// Description sets the description.
	Description *string `json:"description,omitempty"`
	// SlotName sets the slot name.
	SlotName *string `json:"slotName,omitempty"`
	// Content sets the HTML content.
	Content *string `json:"content,omitempty"`
	// IsCampaignBased sets whether it is campaign-based.
	IsCampaignBased *bool `json:"isCampaignBased,omitempty"`
	// IsPublished sets whether it is published.
	IsPublished *bool `json:"isPublished,omitempty"`
	// Filters sets the filter rules.
	Filters []FilterRule `json:"filters,omitempty"`
	// Category sets the category ID.
	Category *int `json:"category,omitempty"`
}

// DynamicContentsService provides access to Mautic dynamic content endpoints.
type DynamicContentsService struct {
	// crud implements the 10 standard dynamic content routes.
	crud entityCRUD[DynamicContent, DynamicContentInput]
}

// newDynamicContentsService constructs a [DynamicContentsService] bound to c.
func newDynamicContentsService(c *Client) *DynamicContentsService {
	return &DynamicContentsService{
		crud: entityCRUD[DynamicContent, DynamicContentInput]{
			client:      c,
			basePath:    []string{"api", "dynamiccontents"},
			singularKey: "dynamicContent",
			pluralKey:   "dynamicContents",
			codec:       dynamicContentCodec(),
		},
	}
}

// List returns a single page of dynamic content items matching opts.
func (s *DynamicContentsService) List(ctx context.Context, opts ListOptions) (Page[DynamicContent], *Response, error) {
	return s.crud.list(ctx, opts)
}

// All returns an iterator over all dynamic content items matching opts.
func (s *DynamicContentsService) All(ctx context.Context, opts ListOptions) iter.Seq2[DynamicContent, error] {
	return s.crud.all(ctx, opts)
}

// Get retrieves a single dynamic content item by ID.
func (s *DynamicContentsService) Get(ctx context.Context, id int) (DynamicContent, *Response, error) {
	return s.crud.get(ctx, id, nil)
}

// Create creates a new dynamic content item.
func (s *DynamicContentsService) Create(ctx context.Context, in DynamicContentInput) (DynamicContent, *Response, error) {
	return s.crud.create(ctx, in)
}

// BatchCreate creates multiple dynamic content items in one request.
func (s *DynamicContentsService) BatchCreate(ctx context.Context, items []DynamicContentInput) (BatchResult[DynamicContent], *Response, error) {
	return s.crud.batchCreate(ctx, items)
}

// Replace performs a full PUT replacement of dynamic content id.
func (s *DynamicContentsService) Replace(ctx context.Context, id int, in DynamicContentInput) (DynamicContent, *Response, error) {
	return s.crud.replace(ctx, id, in)
}

// Update applies a partial PATCH update to dynamic content id.
func (s *DynamicContentsService) Update(ctx context.Context, id int, in DynamicContentInput) (DynamicContent, *Response, error) {
	return s.crud.update(ctx, id, in)
}

// BatchReplace performs a full PUT replacement of multiple dynamic content items.
func (s *DynamicContentsService) BatchReplace(ctx context.Context, items []DynamicContentInput) (BatchResult[DynamicContent], *Response, error) {
	return s.crud.batchReplace(ctx, items)
}

// BatchUpdate applies partial PATCH updates to multiple dynamic content items.
func (s *DynamicContentsService) BatchUpdate(ctx context.Context, items []DynamicContentInput) (BatchResult[DynamicContent], *Response, error) {
	return s.crud.batchUpdate(ctx, items)
}

// Delete permanently deletes dynamic content id. Never retried automatically.
func (s *DynamicContentsService) Delete(ctx context.Context, id int) (DynamicContent, *Response, error) {
	return s.crud.delete(ctx, id)
}

// BatchDelete permanently deletes all dynamic content items listed in ids. Never retried automatically.
func (s *DynamicContentsService) BatchDelete(ctx context.Context, ids []int) (BatchResult[DynamicContent], *Response, error) {
	return s.crud.batchDelete(ctx, ids)
}

// SMS represents a Mautic SMS message template.
type SMS struct {
	// ID is the SMS identifier.
	ID FlexInt `json:"id"`
	// Name is the internal SMS name.
	Name string `json:"name"`
	// Description is the SMS description.
	Description string `json:"description"`
	// Message is the SMS text body.
	Message string `json:"message"`
	// SMSType is "template" or "list".
	SMSType string `json:"smsType"`
	// Language is the locale code.
	Language string `json:"language"`
	// IsPublished indicates whether the SMS is published.
	IsPublished bool `json:"isPublished"`
	// SentCount is the number of SMS messages sent.
	SentCount FlexInt `json:"sentCount"`
	// Category holds the asset category summary, if assigned.
	Category *CategorySummary `json:"category"`
	// DateAdded is when the SMS was created.
	DateAdded Timestamp `json:"dateAdded"`
	// DateModified is when the SMS was last updated.
	DateModified Timestamp `json:"dateModified"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.
func (s *SMS) UnmarshalJSON(data []byte) error {
	type alias SMS
	return unmarshalWithExtra(data, (*alias)(s), &s.Extra)
}

// SMSInput holds fields for creating, updating, or replacing an [SMS].
type SMSInput struct {
	// ID is used in batch edit payloads to identify the target SMS.
	ID *int `json:"id,omitempty"`
	// Name sets the SMS name.
	Name *string `json:"name,omitempty"`
	// Description sets the SMS description.
	Description *string `json:"description,omitempty"`
	// Message sets the SMS text body.
	Message *string `json:"message,omitempty"`
	// SMSType sets "template" or "list".
	SMSType *string `json:"smsType,omitempty"`
	// Language sets the locale code.
	Language *string `json:"language,omitempty"`
	// IsPublished sets whether the SMS is published.
	IsPublished *bool `json:"isPublished,omitempty"`
	// Category sets the category ID.
	Category *int `json:"category,omitempty"`
}

// SMSSendResponse holds the response from sending an SMS to a contact.
type SMSSendResponse struct {
	// Success reports whether the SMS was dispatched.
	Success bool `json:"success"`
	// Status holds the provider status text.
	Status string `json:"status"`
	// Result holds raw provider delivery details.
	Result json.RawMessage `json:"result"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.
func (r *SMSSendResponse) UnmarshalJSON(data []byte) error {
	type alias SMSSendResponse
	return unmarshalWithExtra(data, (*alias)(r), &r.Extra)
}

// SMSesService provides access to Mautic SMS endpoints.
type SMSesService struct {
	// crud implements the 10 standard SMS routes.
	crud entityCRUD[SMS, SMSInput]
	// client is the owning HTTP client for custom SMS routes.
	client *Client
}

// newSMSesService constructs an [SMSesService] bound to c.
func newSMSesService(c *Client) *SMSesService {
	return &SMSesService{
		crud: entityCRUD[SMS, SMSInput]{
			client:      c,
			basePath:    []string{"api", "smses"},
			singularKey: "sms",
			pluralKey:   "smses",
			codec:       smsCodec(),
		},
		client: c,
	}
}

// List returns a single page of SMS messages matching opts.
func (s *SMSesService) List(ctx context.Context, opts ListOptions) (Page[SMS], *Response, error) {
	return s.crud.list(ctx, opts)
}

// All returns an iterator over all SMS messages matching opts.
func (s *SMSesService) All(ctx context.Context, opts ListOptions) iter.Seq2[SMS, error] {
	return s.crud.all(ctx, opts)
}

// Get retrieves a single SMS message by ID.
func (s *SMSesService) Get(ctx context.Context, id int) (SMS, *Response, error) {
	return s.crud.get(ctx, id, nil)
}

// Create creates a new SMS message.
func (s *SMSesService) Create(ctx context.Context, in SMSInput) (SMS, *Response, error) {
	return s.crud.create(ctx, in)
}

// BatchCreate creates multiple SMS messages in one request.
func (s *SMSesService) BatchCreate(ctx context.Context, items []SMSInput) (BatchResult[SMS], *Response, error) {
	return s.crud.batchCreate(ctx, items)
}

// Replace performs a full PUT replacement of SMS id.
func (s *SMSesService) Replace(ctx context.Context, id int, in SMSInput) (SMS, *Response, error) {
	return s.crud.replace(ctx, id, in)
}

// Update applies a partial PATCH update to SMS id.
func (s *SMSesService) Update(ctx context.Context, id int, in SMSInput) (SMS, *Response, error) {
	return s.crud.update(ctx, id, in)
}

// BatchReplace performs a full PUT replacement of multiple SMS messages.
func (s *SMSesService) BatchReplace(ctx context.Context, items []SMSInput) (BatchResult[SMS], *Response, error) {
	return s.crud.batchReplace(ctx, items)
}

// BatchUpdate applies partial PATCH updates to multiple SMS messages.
func (s *SMSesService) BatchUpdate(ctx context.Context, items []SMSInput) (BatchResult[SMS], *Response, error) {
	return s.crud.batchUpdate(ctx, items)
}

// Delete permanently deletes SMS id. Never retried automatically.
func (s *SMSesService) Delete(ctx context.Context, id int) (SMS, *Response, error) {
	return s.crud.delete(ctx, id)
}

// BatchDelete permanently deletes all SMS messages listed in ids. Never retried automatically.
func (s *SMSesService) BatchDelete(ctx context.Context, ids []int) (BatchResult[SMS], *Response, error) {
	return s.crud.batchDelete(ctx, ids)
}

// SendToContact sends SMS id to contactID via GET /api/smses/{id}/contact/{contactId}/send.
//
// WARNING: Despite using HTTP GET in Mautic's REST API v1, this endpoint sends
// a real SMS message to a person. It NEVER retries automatically, NEVER follows
// HTTP redirects, and returns [*AcceptedWriteError] (matching
// [ErrAcceptedWriteResponse]) if a 2xx response cannot be read or decoded.
func (s *SMSesService) SendToContact(ctx context.Context, id, contactID int) (SMSSendResponse, *Response, error) {
	idStr, err := formatEntityID(id)
	if err != nil {
		return SMSSendResponse{}, nil, err
	}
	cidStr, err := formatEntityID(contactID)
	if err != nil {
		return SMSSendResponse{}, nil, err
	}
	var out SMSSendResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "smses", idStr, "contact", cidStr, "send"},
		sideEffect:   true,
	}, &out)
	return out, resp, err
}

// MarketingMessage represents a Mautic multi-channel marketing message.
type MarketingMessage struct {
	// ID is the marketing message identifier.
	ID FlexInt `json:"id"`
	// Name is the message name.
	Name string `json:"name"`
	// Description is the message description.
	Description string `json:"description"`
	// IsPublished indicates whether the message is published.
	IsPublished bool `json:"isPublished"`
	// Channels holds the channel bindings for this marketing message.
	Channels ListMap[MarketingMessageChannel] `json:"channels"`
	// Category holds the asset category summary, if assigned.
	Category *CategorySummary `json:"category"`
	// DateAdded is when the message was created.
	DateAdded Timestamp `json:"dateAdded"`
	// DateModified is when the message was last updated.
	DateModified Timestamp `json:"dateModified"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.
func (m *MarketingMessage) UnmarshalJSON(data []byte) error {
	type alias MarketingMessage
	return unmarshalWithExtra(data, (*alias)(m), &m.Extra)
}

// MarketingMessageInput holds fields for creating, updating, or replacing a [MarketingMessage].
type MarketingMessageInput struct {
	// ID is used in batch edit payloads to identify the target message.
	ID *int `json:"id,omitempty"`
	// Name sets the message name.
	Name *string `json:"name,omitempty"`
	// Description sets the description.
	Description *string `json:"description,omitempty"`
	// IsPublished sets whether the message is published.
	IsPublished *bool `json:"isPublished,omitempty"`
	// Channels sets the channel bindings for this marketing message.
	Channels []MarketingMessageChannel `json:"channels,omitempty"`
	// Category sets the category ID.
	Category *int `json:"category,omitempty"`
}

// MessagesService provides access to Mautic marketing message endpoints.
type MessagesService struct {
	// crud implements the 10 standard marketing message routes.
	crud entityCRUD[MarketingMessage, MarketingMessageInput]
}

// newMessagesService constructs a [MessagesService] bound to c.
func newMessagesService(c *Client) *MessagesService {
	return &MessagesService{
		crud: entityCRUD[MarketingMessage, MarketingMessageInput]{
			client:      c,
			basePath:    []string{"api", "messages"},
			singularKey: "message",
			pluralKey:   "messages",
			codec:       marketingMessageCodec(),
		},
	}
}

// List returns a single page of marketing messages matching opts.
func (s *MessagesService) List(ctx context.Context, opts ListOptions) (Page[MarketingMessage], *Response, error) {
	return s.crud.list(ctx, opts)
}

// All returns an iterator over all marketing messages matching opts.
func (s *MessagesService) All(ctx context.Context, opts ListOptions) iter.Seq2[MarketingMessage, error] {
	return s.crud.all(ctx, opts)
}

// Get retrieves a single marketing message by ID.
func (s *MessagesService) Get(ctx context.Context, id int) (MarketingMessage, *Response, error) {
	return s.crud.get(ctx, id, nil)
}

// Create creates a new marketing message.
func (s *MessagesService) Create(ctx context.Context, in MarketingMessageInput) (MarketingMessage, *Response, error) {
	return s.crud.create(ctx, in)
}

// BatchCreate creates multiple marketing messages in one request.
func (s *MessagesService) BatchCreate(ctx context.Context, items []MarketingMessageInput) (BatchResult[MarketingMessage], *Response, error) {
	return s.crud.batchCreate(ctx, items)
}

// Replace performs a full PUT replacement of marketing message id.
func (s *MessagesService) Replace(ctx context.Context, id int, in MarketingMessageInput) (MarketingMessage, *Response, error) {
	return s.crud.replace(ctx, id, in)
}

// Update applies a partial PATCH update to marketing message id.
func (s *MessagesService) Update(ctx context.Context, id int, in MarketingMessageInput) (MarketingMessage, *Response, error) {
	return s.crud.update(ctx, id, in)
}

// BatchReplace performs a full PUT replacement of multiple marketing messages.
func (s *MessagesService) BatchReplace(ctx context.Context, items []MarketingMessageInput) (BatchResult[MarketingMessage], *Response, error) {
	return s.crud.batchReplace(ctx, items)
}

// BatchUpdate applies partial PATCH updates to multiple marketing messages.
func (s *MessagesService) BatchUpdate(ctx context.Context, items []MarketingMessageInput) (BatchResult[MarketingMessage], *Response, error) {
	return s.crud.batchUpdate(ctx, items)
}

// Delete permanently deletes marketing message id. Never retried automatically.
func (s *MessagesService) Delete(ctx context.Context, id int) (MarketingMessage, *Response, error) {
	return s.crud.delete(ctx, id)
}

// BatchDelete permanently deletes all marketing messages listed in ids. Never retried automatically.
func (s *MessagesService) BatchDelete(ctx context.Context, ids []int) (BatchResult[MarketingMessage], *Response, error) {
	return s.crud.batchDelete(ctx, ids)
}

// Notification represents a Mautic web or mobile push notification.
type Notification struct {
	// ID is the notification identifier.
	ID FlexInt `json:"id"`
	// Name is the internal name.
	Name string `json:"name"`
	// Heading is the notification headline.
	Heading string `json:"heading"`
	// Message is the notification body text.
	Message string `json:"message"`
	// URL is the click-through URL.
	URL string `json:"url"`
	// Button is the optional action button label.
	Button string `json:"button"`
	// NotificationType is "template" or "list".
	NotificationType string `json:"notificationType"`
	// IsPublished indicates whether the notification is published.
	IsPublished bool `json:"isPublished"`
	// SentCount is the number of notifications sent.
	SentCount FlexInt `json:"sentCount"`
	// ReadCount is the number of notifications read.
	ReadCount FlexInt `json:"readCount"`
	// Category holds the asset category summary, if assigned.
	Category *CategorySummary `json:"category"`
	// DateAdded is when the notification was created.
	DateAdded Timestamp `json:"dateAdded"`
	// DateModified is when the notification was last updated.
	DateModified Timestamp `json:"dateModified"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.
func (n *Notification) UnmarshalJSON(data []byte) error {
	type alias Notification
	return unmarshalWithExtra(data, (*alias)(n), &n.Extra)
}

// NotificationInput holds fields for creating, updating, or replacing a [Notification].
type NotificationInput struct {
	// ID is used in batch edit payloads to identify the target notification.
	ID *int `json:"id,omitempty"`
	// Name sets the internal name.
	Name *string `json:"name,omitempty"`
	// Heading sets the headline.
	Heading *string `json:"heading,omitempty"`
	// Message sets the body text.
	Message *string `json:"message,omitempty"`
	// URL sets the click-through URL.
	URL *string `json:"url,omitempty"`
	// Button sets the action button label.
	Button *string `json:"button,omitempty"`
	// NotificationType sets "template" or "list".
	NotificationType *string `json:"notificationType,omitempty"`
	// IsPublished sets whether the notification is published.
	IsPublished *bool `json:"isPublished,omitempty"`
	// Category sets the category ID.
	Category *int `json:"category,omitempty"`
}

// NotificationsService provides access to Mautic push notification endpoints.
type NotificationsService struct {
	// crud implements the 10 standard notification routes.
	crud entityCRUD[Notification, NotificationInput]
}

// newNotificationsService constructs a [NotificationsService] bound to c.
func newNotificationsService(c *Client) *NotificationsService {
	return &NotificationsService{
		crud: entityCRUD[Notification, NotificationInput]{
			client:      c,
			basePath:    []string{"api", "notifications"},
			singularKey: "notification",
			pluralKey:   "notifications",
			codec:       notificationCodec(),
		},
	}
}

// List returns a single page of notifications matching opts.
func (s *NotificationsService) List(ctx context.Context, opts ListOptions) (Page[Notification], *Response, error) {
	return s.crud.list(ctx, opts)
}

// All returns an iterator over all notifications matching opts.
func (s *NotificationsService) All(ctx context.Context, opts ListOptions) iter.Seq2[Notification, error] {
	return s.crud.all(ctx, opts)
}

// Get retrieves a single notification by ID.
func (s *NotificationsService) Get(ctx context.Context, id int) (Notification, *Response, error) {
	return s.crud.get(ctx, id, nil)
}

// Create creates a new notification.
func (s *NotificationsService) Create(ctx context.Context, in NotificationInput) (Notification, *Response, error) {
	return s.crud.create(ctx, in)
}

// BatchCreate creates multiple notifications in one request.
func (s *NotificationsService) BatchCreate(ctx context.Context, items []NotificationInput) (BatchResult[Notification], *Response, error) {
	return s.crud.batchCreate(ctx, items)
}

// Replace performs a full PUT replacement of notification id.
func (s *NotificationsService) Replace(ctx context.Context, id int, in NotificationInput) (Notification, *Response, error) {
	return s.crud.replace(ctx, id, in)
}

// Update applies a partial PATCH update to notification id.
func (s *NotificationsService) Update(ctx context.Context, id int, in NotificationInput) (Notification, *Response, error) {
	return s.crud.update(ctx, id, in)
}

// BatchReplace performs a full PUT replacement of multiple notifications.
func (s *NotificationsService) BatchReplace(ctx context.Context, items []NotificationInput) (BatchResult[Notification], *Response, error) {
	return s.crud.batchReplace(ctx, items)
}

// BatchUpdate applies partial PATCH updates to multiple notifications.
func (s *NotificationsService) BatchUpdate(ctx context.Context, items []NotificationInput) (BatchResult[Notification], *Response, error) {
	return s.crud.batchUpdate(ctx, items)
}

// Delete permanently deletes notification id. Never retried automatically.
func (s *NotificationsService) Delete(ctx context.Context, id int) (Notification, *Response, error) {
	return s.crud.delete(ctx, id)
}

// BatchDelete permanently deletes all notifications listed in ids. Never retried automatically.
func (s *NotificationsService) BatchDelete(ctx context.Context, ids []int) (BatchResult[Notification], *Response, error) {
	return s.crud.batchDelete(ctx, ids)
}

// FocusItem represents a Mautic Focus widget (bar, modal, notification, or full page).
type FocusItem struct {
	// ID is the focus item identifier.
	ID FlexInt `json:"id"`
	// Name is the focus item name.
	Name string `json:"name"`
	// Description is the description.
	Description string `json:"description"`
	// Type is the focus action type ("form", "notice", "link").
	Type string `json:"type"`
	// Style is the visual style ("bar", "modal", "notification", "page").
	Style string `json:"style"`
	// Website is the target website URL.
	Website string `json:"website"`
	// IsPublished indicates whether the focus item is published.
	IsPublished bool `json:"isPublished"`
	// Properties holds raw JSON visual and behavior configuration.
	Properties json.RawMessage `json:"properties"`
	// Category holds the asset category summary, if assigned.
	Category *CategorySummary `json:"category"`
	// DateAdded is when the focus item was created.
	DateAdded Timestamp `json:"dateAdded"`
	// DateModified is when the focus item was last updated.
	DateModified Timestamp `json:"dateModified"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.
func (f *FocusItem) UnmarshalJSON(data []byte) error {
	type alias FocusItem
	return unmarshalWithExtra(data, (*alias)(f), &f.Extra)
}

// FocusItemInput holds fields for creating, updating, or replacing a [FocusItem].
type FocusItemInput struct {
	// ID is used in batch edit payloads to identify the target focus item.
	ID *int `json:"id,omitempty"`
	// Name sets the focus item name.
	Name *string `json:"name,omitempty"`
	// Description sets the description.
	Description *string `json:"description,omitempty"`
	// Type sets the focus action type.
	Type *string `json:"type,omitempty"`
	// Style sets the visual style.
	Style *string `json:"style,omitempty"`
	// Website sets the target website URL.
	Website *string `json:"website,omitempty"`
	// IsPublished sets whether the item is published.
	IsPublished *bool `json:"isPublished,omitempty"`
	// Properties sets raw JSON properties.
	Properties json.RawMessage `json:"properties,omitempty"`
	// Category sets the category ID.
	Category *int `json:"category,omitempty"`
}

// FocusJSResponse holds the generated embeddable JavaScript snippet for a [FocusItem].
type FocusJSResponse struct {
	// JS is the generated JavaScript embed code.
	JS string `json:"js"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.
func (r *FocusJSResponse) UnmarshalJSON(data []byte) error {
	type alias FocusJSResponse
	return unmarshalWithExtra(data, (*alias)(r), &r.Extra)
}

// FocusService provides access to Mautic Focus plugin endpoints.
type FocusService struct {
	// crud implements the 10 standard focus routes.
	crud entityCRUD[FocusItem, FocusItemInput]
	// client is the owning HTTP client for custom focus routes.
	client *Client
}

// newFocusService constructs a [FocusService] bound to c.
func newFocusService(c *Client) *FocusService {
	return &FocusService{
		crud: entityCRUD[FocusItem, FocusItemInput]{
			client:      c,
			basePath:    []string{"api", "focus"},
			singularKey: "focus",
			pluralKey:   "focus",
			codec:       focusItemCodec(),
		},
		client: c,
	}
}

// List returns a single page of focus items matching opts.
func (s *FocusService) List(ctx context.Context, opts ListOptions) (Page[FocusItem], *Response, error) {
	return s.crud.list(ctx, opts)
}

// All returns an iterator over all focus items matching opts.
func (s *FocusService) All(ctx context.Context, opts ListOptions) iter.Seq2[FocusItem, error] {
	return s.crud.all(ctx, opts)
}

// Get retrieves a single focus item by ID.
func (s *FocusService) Get(ctx context.Context, id int) (FocusItem, *Response, error) {
	return s.crud.get(ctx, id, nil)
}

// Create creates a new focus item.
func (s *FocusService) Create(ctx context.Context, in FocusItemInput) (FocusItem, *Response, error) {
	return s.crud.create(ctx, in)
}

// BatchCreate creates multiple focus items in one request.
func (s *FocusService) BatchCreate(ctx context.Context, items []FocusItemInput) (BatchResult[FocusItem], *Response, error) {
	return s.crud.batchCreate(ctx, items)
}

// Replace performs a full PUT replacement of focus item id.
func (s *FocusService) Replace(ctx context.Context, id int, in FocusItemInput) (FocusItem, *Response, error) {
	return s.crud.replace(ctx, id, in)
}

// Update applies a partial PATCH update to focus item id.
func (s *FocusService) Update(ctx context.Context, id int, in FocusItemInput) (FocusItem, *Response, error) {
	return s.crud.update(ctx, id, in)
}

// BatchReplace performs a full PUT replacement of multiple focus items.
func (s *FocusService) BatchReplace(ctx context.Context, items []FocusItemInput) (BatchResult[FocusItem], *Response, error) {
	return s.crud.batchReplace(ctx, items)
}

// BatchUpdate applies partial PATCH updates to multiple focus items.
func (s *FocusService) BatchUpdate(ctx context.Context, items []FocusItemInput) (BatchResult[FocusItem], *Response, error) {
	return s.crud.batchUpdate(ctx, items)
}

// Delete permanently deletes focus item id. Never retried automatically.
func (s *FocusService) Delete(ctx context.Context, id int) (FocusItem, *Response, error) {
	return s.crud.delete(ctx, id)
}

// BatchDelete permanently deletes all focus items listed in ids. Never retried automatically.
func (s *FocusService) BatchDelete(ctx context.Context, ids []int) (BatchResult[FocusItem], *Response, error) {
	return s.crud.batchDelete(ctx, ids)
}

// GenerateJS generates the embeddable JavaScript snippet for focus item id.
func (s *FocusService) GenerateJS(ctx context.Context, id int) (FocusJSResponse, *Response, error) {
	idStr, err := formatEntityID(id)
	if err != nil {
		return FocusJSResponse{}, nil, err
	}
	var out FocusJSResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "focus", idStr, "js"},
	}, &out)
	return out, resp, err
}

// Tweet represents a Mautic social tweet resource.
type Tweet struct {
	// ID is the tweet identifier.
	ID FlexInt `json:"id"`
	// Name is the internal name.
	Name string `json:"name"`
	// Description is the description.
	Description string `json:"description"`
	// Text is the tweet text content.
	Text string `json:"text"`
	// IsPublished indicates whether the tweet is published.
	IsPublished bool `json:"isPublished"`
	// SentCount is the number of times sent.
	SentCount FlexInt `json:"sentCount"`
	// Category holds the asset category summary, if assigned.
	Category *CategorySummary `json:"category"`
	// DateAdded is when the tweet was created.
	DateAdded Timestamp `json:"dateAdded"`
	// DateModified is when the tweet was last updated.
	DateModified Timestamp `json:"dateModified"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.
func (t *Tweet) UnmarshalJSON(data []byte) error {
	type alias Tweet
	return unmarshalWithExtra(data, (*alias)(t), &t.Extra)
}

// TweetInput holds fields for creating, updating, or replacing a [Tweet].
type TweetInput struct {
	// ID is used in batch edit payloads to identify the target tweet.
	ID *int `json:"id,omitempty"`
	// Name sets the internal name.
	Name *string `json:"name,omitempty"`
	// Description sets the description.
	Description *string `json:"description,omitempty"`
	// Text sets the tweet text body.
	Text *string `json:"text,omitempty"`
	// IsPublished sets whether the tweet is published.
	IsPublished *bool `json:"isPublished,omitempty"`
	// Category sets the category ID.
	Category *int `json:"category,omitempty"`
}

// TweetsService provides access to Mautic social tweet endpoints.
type TweetsService struct {
	// crud implements the 10 standard tweet routes.
	crud entityCRUD[Tweet, TweetInput]
}

// newTweetsService constructs a [TweetsService] bound to c.
func newTweetsService(c *Client) *TweetsService {
	return &TweetsService{
		crud: entityCRUD[Tweet, TweetInput]{
			client:      c,
			basePath:    []string{"api", "tweets"},
			singularKey: "tweet",
			pluralKey:   "tweets",
			codec:       tweetCodec(),
		},
	}
}

// List returns a single page of tweets matching opts.
func (s *TweetsService) List(ctx context.Context, opts ListOptions) (Page[Tweet], *Response, error) {
	return s.crud.list(ctx, opts)
}

// All returns an iterator over all tweets matching opts.
func (s *TweetsService) All(ctx context.Context, opts ListOptions) iter.Seq2[Tweet, error] {
	return s.crud.all(ctx, opts)
}

// Get retrieves a single tweet by ID.
func (s *TweetsService) Get(ctx context.Context, id int) (Tweet, *Response, error) {
	return s.crud.get(ctx, id, nil)
}

// Create creates a new tweet.
func (s *TweetsService) Create(ctx context.Context, in TweetInput) (Tweet, *Response, error) {
	return s.crud.create(ctx, in)
}

// BatchCreate creates multiple tweets in one request.
func (s *TweetsService) BatchCreate(ctx context.Context, items []TweetInput) (BatchResult[Tweet], *Response, error) {
	return s.crud.batchCreate(ctx, items)
}

// Replace performs a full PUT replacement of tweet id.
func (s *TweetsService) Replace(ctx context.Context, id int, in TweetInput) (Tweet, *Response, error) {
	return s.crud.replace(ctx, id, in)
}

// Update applies a partial PATCH update to tweet id.
func (s *TweetsService) Update(ctx context.Context, id int, in TweetInput) (Tweet, *Response, error) {
	return s.crud.update(ctx, id, in)
}

// BatchReplace performs a full PUT replacement of multiple tweets.
func (s *TweetsService) BatchReplace(ctx context.Context, items []TweetInput) (BatchResult[Tweet], *Response, error) {
	return s.crud.batchReplace(ctx, items)
}

// BatchUpdate applies partial PATCH updates to multiple tweets.
func (s *TweetsService) BatchUpdate(ctx context.Context, items []TweetInput) (BatchResult[Tweet], *Response, error) {
	return s.crud.batchUpdate(ctx, items)
}

// Delete permanently deletes tweet id. Never retried automatically.
func (s *TweetsService) Delete(ctx context.Context, id int) (Tweet, *Response, error) {
	return s.crud.delete(ctx, id)
}

// BatchDelete permanently deletes all tweets listed in ids. Never retried automatically.
func (s *TweetsService) BatchDelete(ctx context.Context, ids []int) (BatchResult[Tweet], *Response, error) {
	return s.crud.batchDelete(ctx, ids)
}

// Device represents a tracked device belonging to a Mautic contact.
type Device struct {
	// ID is the device identifier.
	ID FlexInt `json:"id"`
	// Device is the device category (desktop, smartphone, tablet, etc.).
	Device string `json:"device"`
	// DeviceOSName is the operating system name.
	DeviceOSName string `json:"deviceOsName"`
	// DeviceOSShortName is the abbreviated OS name.
	DeviceOSShortName string `json:"deviceOsShortName"`
	// DeviceOSVersion is the OS version string.
	DeviceOSVersion string `json:"deviceOsVersion"`
	// DeviceOSPlatform is the OS architecture/platform.
	DeviceOSPlatform string `json:"deviceOsPlatform"`
	// DeviceBrand is the hardware manufacturer.
	DeviceBrand string `json:"deviceBrand"`
	// DeviceModel is the hardware model name.
	DeviceModel string `json:"deviceModel"`
	// DateAdded is when the device was first tracked.
	DateAdded Timestamp `json:"dateAdded"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.
func (d *Device) UnmarshalJSON(data []byte) error {
	type alias Device
	return unmarshalWithExtra(data, (*alias)(d), &d.Extra)
}

// DeviceInput holds fields for creating, updating, or replacing a [Device].
type DeviceInput struct {
	// ID is used in batch edit payloads to identify the target device.
	ID *int `json:"id,omitempty"`
	// Lead sets the owning contact ID.
	Lead *int `json:"lead,omitempty"`
	// Device sets the device category.
	Device *string `json:"device,omitempty"`
	// DeviceOSName sets the OS name.
	DeviceOSName *string `json:"deviceOsName,omitempty"`
	// DeviceBrand sets the hardware brand.
	DeviceBrand *string `json:"deviceBrand,omitempty"`
	// DeviceModel sets the hardware model.
	DeviceModel *string `json:"deviceModel,omitempty"`
}

// DevicesService provides access to Mautic tracked device endpoints.
type DevicesService struct {
	// crud implements the 10 standard device routes.
	crud entityCRUD[Device, DeviceInput]
}

// newDevicesService constructs a [DevicesService] bound to c.
func newDevicesService(c *Client) *DevicesService {
	return &DevicesService{
		crud: entityCRUD[Device, DeviceInput]{
			client:      c,
			basePath:    []string{"api", "devices"},
			singularKey: "device",
			pluralKey:   "devices",
			codec:       deviceCodec(),
		},
	}
}

// List returns a single page of devices matching opts.
func (s *DevicesService) List(ctx context.Context, opts ListOptions) (Page[Device], *Response, error) {
	return s.crud.list(ctx, opts)
}

// All returns an iterator over all devices matching opts.
func (s *DevicesService) All(ctx context.Context, opts ListOptions) iter.Seq2[Device, error] {
	return s.crud.all(ctx, opts)
}

// Get retrieves a single device by ID.
func (s *DevicesService) Get(ctx context.Context, id int) (Device, *Response, error) {
	return s.crud.get(ctx, id, nil)
}

// Create creates a new device.
func (s *DevicesService) Create(ctx context.Context, in DeviceInput) (Device, *Response, error) {
	return s.crud.create(ctx, in)
}

// BatchCreate creates multiple devices in one request.
func (s *DevicesService) BatchCreate(ctx context.Context, items []DeviceInput) (BatchResult[Device], *Response, error) {
	return s.crud.batchCreate(ctx, items)
}

// Replace performs a full PUT replacement of device id.
func (s *DevicesService) Replace(ctx context.Context, id int, in DeviceInput) (Device, *Response, error) {
	return s.crud.replace(ctx, id, in)
}

// Update applies a partial PATCH update to device id.
func (s *DevicesService) Update(ctx context.Context, id int, in DeviceInput) (Device, *Response, error) {
	return s.crud.update(ctx, id, in)
}

// BatchReplace performs a full PUT replacement of multiple devices.
func (s *DevicesService) BatchReplace(ctx context.Context, items []DeviceInput) (BatchResult[Device], *Response, error) {
	return s.crud.batchReplace(ctx, items)
}

// BatchUpdate applies partial PATCH updates to multiple devices.
func (s *DevicesService) BatchUpdate(ctx context.Context, items []DeviceInput) (BatchResult[Device], *Response, error) {
	return s.crud.batchUpdate(ctx, items)
}

// Delete permanently deletes device id. Never retried automatically.
func (s *DevicesService) Delete(ctx context.Context, id int) (Device, *Response, error) {
	return s.crud.delete(ctx, id)
}

// BatchDelete permanently deletes all devices listed in ids. Never retried automatically.
func (s *DevicesService) BatchDelete(ctx context.Context, ids []int) (BatchResult[Device], *Response, error) {
	return s.crud.batchDelete(ctx, ids)
}
