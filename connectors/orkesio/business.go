package orkesio

import (
	"context"
	"encoding/json"
	"fmt"
	"iter"
	"net/http"
	"net/url"
)

// BusinessService manages WhatsApp Business profiles, categories, catalog
// products (with prices in [Millies]), and catalog collections.
type BusinessService struct {
	// client is the parent HTTP client.
	client *Client
}

// BusinessCategory represents a WhatsApp Business category.
type BusinessCategory struct {
	// ID is the category identifier.
	ID string `json:"id,omitempty"`
	// Name is the category display name.
	Name string `json:"name,omitempty"`
}

// BusinessHoursDay describes opening hours for one day of the week.
type BusinessHoursDay struct {
	// Day is the abbreviated English weekday ("mon" through "sun").
	Day string `json:"day,omitempty"`
	// Mode is "specific_hours", "open_24h", "appointment_only", or a raw WhatsApp mode.
	Mode string `json:"mode,omitempty"`
	// OpenTime is the opening time in HH:MM format when Mode is "specific_hours".
	OpenTime string `json:"open_time,omitempty"`
	// CloseTime is the closing time in HH:MM format when Mode is "specific_hours".
	CloseTime string `json:"close_time,omitempty"`
}

// BusinessHours describes the opening hours schedule of a [BusinessProfile].
type BusinessHours struct {
	// Timezone is the IANA timezone identifier for the schedule.
	Timezone string `json:"timezone,omitempty"`
	// Days lists the per-day opening hours entries.
	Days []BusinessHoursDay `json:"days,omitempty"`
}

// BusinessProfile represents a WhatsApp Business profile.
type BusinessProfile struct {
	// ID is the business profile identifier.
	ID string `json:"id,omitempty"`
	// Description is the business description.
	Description string `json:"description,omitempty"`
	// Address is the physical business address.
	Address string `json:"address,omitempty"`
	// Email is the business contact email.
	Email string `json:"email,omitempty"`
	// Websites lists business website URLs.
	Websites []string `json:"websites,omitempty"`
	// Categories holds the assigned WhatsApp Business categories.
	Categories []BusinessCategory `json:"categories,omitempty"`
	// BusinessHours holds business opening hours metadata.
	BusinessHours *BusinessHours `json:"business_hours,omitempty"`
	// Options holds extra key-value business profile options.
	Options map[string]string `json:"options,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [BusinessProfile] fields and preserves unknown JSON keys in Extra.
func (b *BusinessProfile) UnmarshalJSON(data []byte) error {
	type alias BusinessProfile
	return unmarshalWithExtra(data, (*alias)(b), &b.Extra)
}

// MarshalJSON encodes known [BusinessProfile] fields merged with unknown fields preserved in Extra.
func (b BusinessProfile) MarshalJSON() ([]byte, error) {
	type alias BusinessProfile
	return marshalWithExtra(alias(b), b.Extra)
}

// BusinessProfileUpdateParams configures [BusinessService.UpdateProfile]
// (PATCH /business-profiles/me).
//
// Orkesio enforces one_change_per_request on PATCH /business-profiles/me:
// exactly ONE field (Description, Address, or Email) may be set per call.
// Setting zero or multiple fields fails locally with [ErrOneChangePerRequest].
type BusinessProfileUpdateParams struct {
	// Description updates the business description when non-nil.
	Description *string `json:"description,omitempty"`
	// Address updates the business address when non-nil.
	Address *string `json:"address,omitempty"`
	// Email updates the business email when non-nil.
	Email *string `json:"email,omitempty"`
}

// validate enforces that exactly one mutable field is set in p.
func (p BusinessProfileUpdateParams) validate() error {
	set := 0
	if p.Description != nil {
		set++
	}
	if p.Address != nil {
		set++
	}
	if p.Email != nil {
		set++
	}
	if set != 1 {
		return fmt.Errorf("%w: PATCH /business-profiles/me got %d fields", ErrOneChangePerRequest, set)
	}
	return nil
}

// BusinessAddress holds an importer physical address on [BusinessComplianceInfo].
type BusinessAddress struct {
	// Street1 is the primary street address line.
	Street1 string `json:"street1,omitempty"`
	// Street2 is the secondary street address line.
	Street2 string `json:"street2,omitempty"`
	// City is the city name.
	City string `json:"city,omitempty"`
	// Region is the state or province.
	Region string `json:"region,omitempty"`
	// PostalCode is the postal/ZIP code.
	PostalCode string `json:"postal_code,omitempty"`
	// CountryCode is the ISO country code.
	CountryCode string `json:"country_code,omitempty"`
}

// BusinessComplianceInfo holds regulatory compliance metadata for a
// [CatalogProduct].
type BusinessComplianceInfo struct {
	// CountryCodeOrigin is the ISO country code of origin.
	CountryCodeOrigin string `json:"country_code_origin,omitempty"`
	// ImporterName is the registered importer name.
	ImporterName string `json:"importer_name,omitempty"`
	// ImporterAddress is the physical address of the importer.
	ImporterAddress *BusinessAddress `json:"importer_address,omitempty"`
}

// CatalogSalePrice holds promotional pricing metadata on [CatalogProduct].
type CatalogSalePrice struct {
	// Price is the promotional price in thousandths of the currency unit.
	Price *Millies `json:"price,omitempty"`
	// StartDate is the promotion start date string.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the promotion end date string.
	EndDate string `json:"end_date,omitempty"`
}

// CatalogProductImage describes one image attached to a [CatalogProduct].
type CatalogProductImage struct {
	// ID is the image identifier on WhatsApp.
	ID string `json:"id,omitempty"`
	// OriginalImageURL is the full-size image URL.
	OriginalImageURL string `json:"original_image_url,omitempty"`
	// RequestImageURL is the resized thumbnail image URL.
	RequestImageURL string `json:"request_image_url,omitempty"`
}

// CatalogProductVideo describes one video attached to a [CatalogProduct].
type CatalogProductVideo struct {
	// ID is the video identifier on WhatsApp.
	ID string `json:"id,omitempty"`
	// OriginalVideoURL is the video URL.
	OriginalVideoURL string `json:"original_video_url,omitempty"`
	// ThumbnailURL is the video thumbnail URL.
	ThumbnailURL string `json:"thumbnail_url,omitempty"`
}

// CatalogProductMedia holds images and videos attached to a [CatalogProduct].
type CatalogProductMedia struct {
	// Images lists the product images.
	Images []CatalogProductImage `json:"images,omitempty"`
	// Videos lists the product videos.
	Videos []CatalogProductVideo `json:"videos,omitempty"`
}

// CatalogProductStatusInfo holds WhatsApp review status metadata for a product.
type CatalogProductStatusInfo struct {
	// Status is the WhatsApp review status string.
	Status string `json:"status,omitempty"`
	// CanAppeal reports whether the merchant can appeal a rejection.
	CanAppeal bool `json:"can_appeal,omitempty"`
}

// CatalogVariantListingDetails holds price summary strings for product variants.
type CatalogVariantListingDetails struct {
	// Description is the variant listing description, when provided.
	Description string `json:"description,omitempty"`
	// LowestPrice is the lowest variant price string.
	LowestPrice string `json:"lowest_price,omitempty"`
	// MultiPrice indicates multiple variant pricing when present.
	MultiPrice string `json:"multi_price,omitempty"`
}

// CatalogVariantProperty represents one variant attribute (for example, Color=Blue).
type CatalogVariantProperty struct {
	// Name is the variant dimension name.
	Name string `json:"name,omitempty"`
	// Value is the variant option value for this product.
	Value string `json:"value,omitempty"`
}

// CatalogProductVariantInfo holds variant metadata for a [CatalogProduct].
type CatalogProductVariantInfo struct {
	// ListingDetails holds variant listing price summaries.
	ListingDetails *CatalogVariantListingDetails `json:"listing_details,omitempty"`
	// Availability holds free-form availability metadata returned by WhatsApp.
	Availability map[string]any `json:"availability,omitempty"`
	// Types holds free-form variant type descriptors returned by WhatsApp.
	Types []map[string]any `json:"types,omitempty"`
	// VariantProperties lists the concrete variant attributes for this product.
	VariantProperties []CatalogVariantProperty `json:"variant_properties,omitempty"`
}

// CatalogProduct represents a WhatsApp Business catalog product. Prices are
// represented in [Millies] (thousandths of the currency unit, serialized as a
// digit string, without float64).
type CatalogProduct struct {
	// ID is the product identifier in the WhatsApp catalog.
	ID string `json:"id"`
	// RetailerID is the merchant SKU, when set.
	RetailerID string `json:"retailer_id,omitempty"`
	// BelongsTo identifies the owning catalog account.
	BelongsTo string `json:"belongs_to,omitempty"`
	// Name is the product name.
	Name string `json:"name"`
	// Description is the product description.
	Description string `json:"description,omitempty"`
	// Price is the product price in thousandths of the currency unit.
	Price *Millies `json:"price,omitempty"`
	// SalePrice holds promotional pricing metadata returned by WhatsApp.
	SalePrice *CatalogSalePrice `json:"sale_price,omitempty"`
	// Currency is the ISO 4217 currency code (for example, "BRL").
	Currency string `json:"currency,omitempty"`
	// URL is the merchant product page URL.
	URL string `json:"url,omitempty"`
	// ShimmedURL is the WhatsApp-redirected product URL.
	ShimmedURL string `json:"shimmed_url,omitempty"`
	// IsHidden reports whether the product is hidden from customers.
	IsHidden bool `json:"is_hidden,omitempty"`
	// IsSanctioned reports whether WhatsApp flagged the product.
	IsSanctioned bool `json:"is_sanctioned,omitempty"`
	// MaxAvailable is the maximum orderable quantity, when specified.
	MaxAvailable *int `json:"max_available,omitempty"`
	// ProductAvailability is the stock availability string.
	ProductAvailability string `json:"product_availability,omitempty"`
	// ComplianceCategory is the regulatory compliance category.
	ComplianceCategory string `json:"compliance_category,omitempty"`
	// ComplianceInfo holds regulatory compliance metadata.
	ComplianceInfo *BusinessComplianceInfo `json:"compliance_info,omitempty"`
	// Media holds product image and video metadata.
	Media *CatalogProductMedia `json:"media,omitempty"`
	// StatusInfo holds WhatsApp review status metadata.
	StatusInfo *CatalogProductStatusInfo `json:"status_info,omitempty"`
	// VariantInfo holds product variant metadata.
	VariantInfo *CatalogProductVariantInfo `json:"variant_info,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [CatalogProduct] fields and preserves unknown JSON keys in Extra.
func (c *CatalogProduct) UnmarshalJSON(data []byte) error {
	type alias CatalogProduct
	return unmarshalWithExtra(data, (*alias)(c), &c.Extra)
}

// MarshalJSON encodes known [CatalogProduct] fields merged with unknown fields preserved in Extra.
func (c CatalogProduct) MarshalJSON() ([]byte, error) {
	type alias CatalogProduct
	return marshalWithExtra(alias(c), c.Extra)
}

// CatalogProductsListParams configures [BusinessService.ListProducts] and
// [BusinessService.AllProducts].
type CatalogProductsListParams struct {
	// ListOptions configures cursor pagination (WhatsApp controls page size).
	ListOptions
	// ChatID optionally reads another business account's catalog.
	ChatID string
}

// CatalogProductCreateParams configures [BusinessService.CreateProduct].
type CatalogProductCreateParams struct {
	// Name is the product name (required).
	Name string `json:"name"`
	// Description is the product description.
	Description string `json:"description,omitempty"`
	// Currency is the ISO 4217 currency code (required when Price is set).
	Currency string `json:"currency,omitempty"`
	// Price is the product price in thousandths of the currency unit.
	Price *Millies `json:"price,omitempty"`
	// SalePrice is the optional promotional price in thousandths.
	SalePrice *Millies `json:"sale_price,omitempty"`
	// URL is the HTTPS product link on the merchant site.
	URL string `json:"url,omitempty"`
	// RetailerID is the merchant SKU.
	RetailerID string `json:"retailer_id,omitempty"`
	// IsHidden creates the product hidden when true.
	IsHidden *bool `json:"is_hidden,omitempty"`
	// ImageURLs lists 1 to 10 public image URLs.
	ImageURLs []string `json:"image_urls,omitempty"`
	// VideoURLs lists public video URLs for the product.
	VideoURLs []string `json:"video_urls,omitempty"`
	// ImageData supplies a base64-encoded product image.
	ImageData string `json:"image_data,omitempty"`
	// ImageURL supplies a single public product image URL.
	ImageURL string `json:"image_url,omitempty"`
	// ComplianceCategory sets the regulatory compliance category.
	ComplianceCategory string `json:"compliance_category,omitempty"`
	// ComplianceInfo sets regulatory compliance metadata.
	ComplianceInfo *BusinessComplianceInfo `json:"compliance_info,omitempty"`
	// Width sets the image width in pixels when uploading ImageData.
	Width *int `json:"width,omitempty"`
	// Height sets the image height in pixels when uploading ImageData.
	Height *int `json:"height,omitempty"`
}

// CatalogProductUpdateParams configures [BusinessService.UpdateProduct]
// (PATCH /catalog/products).
type CatalogProductUpdateParams struct {
	// ProductID identifies the product to edit (sent in the JSON body).
	ProductID string `json:"product_id"`
	// Name updates the product name when non-nil.
	Name *string `json:"name,omitempty"`
	// Description updates the product description when non-nil.
	Description *string `json:"description,omitempty"`
	// Currency updates the ISO 4217 currency code when non-nil.
	Currency *string `json:"currency,omitempty"`
	// Price updates the product price in thousandths when non-nil.
	Price *Millies `json:"price,omitempty"`
	// SalePrice updates the promotional price in thousandths when non-nil.
	SalePrice *Millies `json:"sale_price,omitempty"`
	// URL updates the product URL when non-nil.
	URL *string `json:"url,omitempty"`
	// RetailerID updates the merchant SKU when non-nil.
	RetailerID *string `json:"retailer_id,omitempty"`
	// IsHidden hides or shows the product when non-nil.
	IsHidden *bool `json:"is_hidden,omitempty"`
	// ImageURLs replaces product images when non-nil.
	ImageURLs []string `json:"image_urls,omitempty"`
	// VideoURLs replaces product videos when non-nil.
	VideoURLs []string `json:"video_urls,omitempty"`
	// ImageData replaces product image with base64 data when non-nil.
	ImageData *string `json:"image_data,omitempty"`
	// ImageURL replaces product image with a single URL when non-nil.
	ImageURL *string `json:"image_url,omitempty"`
	// ComplianceCategory updates regulatory compliance category when non-nil.
	ComplianceCategory *string `json:"compliance_category,omitempty"`
	// ComplianceInfo updates regulatory compliance metadata when non-nil.
	ComplianceInfo *BusinessComplianceInfo `json:"compliance_info,omitempty"`
	// Width sets the image width in pixels when non-nil.
	Width *int `json:"width,omitempty"`
	// Height sets the image height in pixels when non-nil.
	Height *int `json:"height,omitempty"`
}

// CatalogCollectionStatusInfo holds WhatsApp review status metadata for a
// [CatalogCollection].
type CatalogCollectionStatusInfo struct {
	// Status is the review status string.
	Status string `json:"status,omitempty"`
	// CanAppeal reports whether the merchant can appeal a rejection.
	CanAppeal bool `json:"can_appeal,omitempty"`
	// CommerceURL is the commerce review URL, when provided.
	CommerceURL string `json:"commerce_url,omitempty"`
	// RejectReason explains why the collection was rejected, when applicable.
	RejectReason string `json:"reject_reason,omitempty"`
}

// CatalogCollection represents a WhatsApp Business catalog collection.
type CatalogCollection struct {
	// ID is the collection identifier.
	ID string `json:"id"`
	// Name is the collection display name.
	Name string `json:"name,omitempty"`
	// ReviewStatus holds the collection review status.
	ReviewStatus string `json:"review_status,omitempty"`
	// StatusInfo holds WhatsApp collection review status metadata.
	StatusInfo *CatalogCollectionStatusInfo `json:"status_info,omitempty"`
	// Products holds the catalog products in the collection.
	Products []CatalogProduct `json:"products,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [CatalogCollection] fields and preserves unknown JSON keys in Extra.
func (c *CatalogCollection) UnmarshalJSON(data []byte) error {
	type alias CatalogCollection
	return unmarshalWithExtra(data, (*alias)(c), &c.Extra)
}

// MarshalJSON encodes known [CatalogCollection] fields merged with unknown fields preserved in Extra.
func (c CatalogCollection) MarshalJSON() ([]byte, error) {
	type alias CatalogCollection
	return marshalWithExtra(alias(c), c.Extra)
}

// CatalogCollectionCreateParams configures [BusinessService.CreateCollection].
type CatalogCollectionCreateParams struct {
	// Name is the collection name.
	Name string `json:"name"`
	// ProductIDs lists product IDs to include in the collection.
	ProductIDs []string `json:"product_ids"`
}

// CatalogCollectionUpdateParams configures [BusinessService.UpdateCollection]
// (PATCH /catalog/collections).
type CatalogCollectionUpdateParams struct {
	// CollectionID identifies the collection to edit (sent in the JSON body).
	CollectionID string `json:"collection_id"`
	// Name updates the collection name when non-nil.
	Name *string `json:"name,omitempty"`
	// AddProductIDs lists product IDs to add.
	AddProductIDs []string `json:"add_product_ids,omitempty"`
	// RemoveProductIDs lists product IDs to remove.
	RemoveProductIDs []string `json:"remove_product_ids,omitempty"`
}

// businessCategoriesResponse models GET /business-categories.
type businessCategoriesResponse struct {
	// Categories holds available WhatsApp Business categories.
	Categories []BusinessCategory `json:"categories"`
}

// catalogProductsResponse models GET /catalog/products.
type catalogProductsResponse struct {
	// Products holds the returned page of catalog products.
	Products []CatalogProduct `json:"products"`
	// NextCursor is the opaque cursor for the next page.
	NextCursor string `json:"next_cursor,omitempty"`
}

// catalogCollectionsResponse models GET /catalog/collections.
type catalogCollectionsResponse struct {
	// Collections holds the returned page of catalog collections.
	Collections []CatalogCollection `json:"collections"`
	// NextCursor is the opaque cursor for the next page.
	NextCursor string `json:"next_cursor,omitempty"`
}

// GetProfile returns the WhatsApp Business profile for chatID
// (GET /business-profiles/{chat_id}).
func (s *BusinessService) GetProfile(ctx context.Context, chatID string) (BusinessProfile, *Response, error) {
	var out BusinessProfile
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"business-profiles", chatID},
		auth:         authInbox,
	}, &out)
	return out, resp, err
}

// UpdateProfile updates a single field of the inbox's WhatsApp Business profile
// (PATCH /business-profiles/me). Setting zero or more than one field fails
// locally with [ErrOneChangePerRequest] before any HTTP call. This operation is
// never retried automatically.
func (s *BusinessService) UpdateProfile(ctx context.Context, params BusinessProfileUpdateParams) (BusinessProfile, *Response, error) {
	if err := params.validate(); err != nil {
		return BusinessProfile{}, nil, err
	}
	var out BusinessProfile
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"business-profiles", "me"},
		body:         params,
		auth:         authInbox,
	}, &out)
	return out, resp, err
}

// ListCategories returns all WhatsApp Business categories
// (GET /business-categories).
func (s *BusinessService) ListCategories(ctx context.Context) ([]BusinessCategory, *Response, error) {
	var out businessCategoriesResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"business-categories"},
		auth:         authInbox,
	}, &out)
	return out.Categories, resp, err
}

// ListProducts returns a cursor-paginated page of catalog products
// (GET /catalog/products).
func (s *BusinessService) ListProducts(ctx context.Context, params CatalogProductsListParams) (Page[CatalogProduct], *Response, error) {
	q := params.toQuery()
	if params.ChatID != "" {
		q.Set("chat_id", params.ChatID)
	}
	var raw catalogProductsResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"catalog", "products"},
		query:        q,
		auth:         authInbox,
	}, &raw)
	return Page[CatalogProduct]{Items: raw.Products, NextCursor: raw.NextCursor}, resp, err
}

// AllProducts returns an iterator over all catalog products matching params.
func (s *BusinessService) AllProducts(ctx context.Context, params CatalogProductsListParams) iter.Seq2[CatalogProduct, error] {
	return paginate(ctx, params.ListOptions, func(ctx context.Context, lo ListOptions) (Page[CatalogProduct], error) {
		p := params
		p.ListOptions = lo
		page, _, err := s.ListProducts(ctx, p)
		return page, err
	})
}

// CreateProduct creates a new catalog product (POST /catalog/products).
// This operation is never retried automatically.
func (s *BusinessService) CreateProduct(ctx context.Context, params CatalogProductCreateParams) (CatalogProduct, *Response, error) {
	var out CatalogProduct
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"catalog", "products"},
		body:         params,
		auth:         authInbox,
	}, &out)
	return out, resp, err
}

// UpdateProduct updates a catalog product (PATCH /catalog/products). The
// product_id is sent in the JSON body. This operation is never retried
// automatically.
func (s *BusinessService) UpdateProduct(ctx context.Context, params CatalogProductUpdateParams) (CatalogProduct, *Response, error) {
	var out CatalogProduct
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"catalog", "products"},
		body:         params,
		auth:         authInbox,
	}, &out)
	return out, resp, err
}

// GetProduct returns a single catalog product (GET /catalog/products/{product_id}).
func (s *BusinessService) GetProduct(ctx context.Context, productID, chatID string) (CatalogProduct, *Response, error) {
	q := url.Values{}
	if chatID != "" {
		q.Set("chat_id", chatID)
	}
	var out CatalogProduct
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"catalog", "products", productID},
		query:        q,
		auth:         authInbox,
	}, &out)
	return out, resp, err
}

// DeleteProduct permanently deletes a catalog product
// (DELETE /catalog/products/{product_id}). Warning: deletes the product from
// the WhatsApp catalog and is never retried automatically.
func (s *BusinessService) DeleteProduct(ctx context.Context, productID string) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"catalog", "products", productID},
		auth:         authInbox,
	}, nil)
}

// ListCollections returns a cursor-paginated page of catalog collections
// (GET /catalog/collections).
func (s *BusinessService) ListCollections(ctx context.Context, opts ListOptions) (Page[CatalogCollection], *Response, error) {
	var raw catalogCollectionsResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"catalog", "collections"},
		query:        opts.toQuery(),
		auth:         authInbox,
	}, &raw)
	return Page[CatalogCollection]{Items: raw.Collections, NextCursor: raw.NextCursor}, resp, err
}

// AllCollections returns an iterator over all catalog collections.
func (s *BusinessService) AllCollections(ctx context.Context, opts ListOptions) iter.Seq2[CatalogCollection, error] {
	return paginate(ctx, opts, func(ctx context.Context, lo ListOptions) (Page[CatalogCollection], error) {
		page, _, err := s.ListCollections(ctx, lo)
		return page, err
	})
}

// CreateCollection creates a new catalog collection (POST /catalog/collections).
// This operation is never retried automatically.
func (s *BusinessService) CreateCollection(ctx context.Context, params CatalogCollectionCreateParams) (CatalogCollection, *Response, error) {
	var out CatalogCollection
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"catalog", "collections"},
		body:         params,
		auth:         authInbox,
	}, &out)
	return out, resp, err
}

// UpdateCollection updates a catalog collection (PATCH /catalog/collections).
// The collection_id is sent in the JSON body. This operation is never retried
// automatically.
func (s *BusinessService) UpdateCollection(ctx context.Context, params CatalogCollectionUpdateParams) (CatalogCollection, *Response, error) {
	var out CatalogCollection
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"catalog", "collections"},
		body:         params,
		auth:         authInbox,
	}, &out)
	return out, resp, err
}

// DeleteCollection permanently deletes a catalog collection
// (DELETE /catalog/collections/{collection_id}). Warning: deletes the
// collection and is never retried automatically.
func (s *BusinessService) DeleteCollection(ctx context.Context, collectionID string) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"catalog", "collections", collectionID},
		auth:         authInbox,
	}, nil)
}
