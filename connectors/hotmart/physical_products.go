package hotmart

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
)

// PhysicalProductsService provides partner-authorized operations on Hotmart
// physical products, variants, partner credentials, physical webhooks, and
// shipment logistics.
type PhysicalProductsService struct {
	// client is the parent Hotmart API client.
	client *Client
}

// PhysicalDimensions specifies the package dimensions of a physical product in
// centimeters using exact decimals.
type PhysicalDimensions struct {
	// HeightCM is the package height in centimeters.
	HeightCM Decimal `json:"height_cm,omitempty"`
	// WidthCM is the package width in centimeters.
	WidthCM Decimal `json:"width_cm,omitempty"`
	// LengthCM is the package length in centimeters.
	LengthCM Decimal `json:"length_cm,omitempty"`
}

// PhysicalProductV1Request configures [PhysicalProductsService.CreateV1].
type PhysicalProductV1Request struct {
	// Name is the product name.
	Name string `json:"name"`
	// Description is an optional product description.
	Description string `json:"description,omitempty"`
	// Category is an optional product category.
	Category string `json:"category,omitempty"`
	// SKU is an optional stock keeping unit identifier.
	SKU string `json:"sku,omitempty"`
	// Price is the product monetary price.
	Price Money `json:"price"`
	// WeightGrams is the optional product weight in grams.
	WeightGrams *int `json:"weight_grams,omitempty"`
	// Dimensions holds optional package dimensions.
	Dimensions *PhysicalDimensions `json:"dimensions,omitempty"`
}

// PhysicalProductVariant describes a SKU variant of a physical product.
type PhysicalProductVariant struct {
	// SKU is the variant stock keeping unit.
	SKU string `json:"sku"`
	// Name is the variant display name.
	Name string `json:"name"`
	// Price is the variant monetary price.
	Price Money `json:"price"`
	// Stock is the available stock count.
	Stock *int `json:"stock,omitempty"`
	// Attributes preserves free-form variant attributes as raw JSON because
	// attribute keys and values are product-defined and open-ended:
	// https://developers.hotmart.com/docs/pt-BR/v2/physical-product/pp-product-create/
	Attributes json.RawMessage `json:"attributes,omitempty"`
}

// PhysicalProductV2Request configures [PhysicalProductsService.CreateV2].
type PhysicalProductV2Request struct {
	// Name is the product name.
	Name string `json:"name"`
	// Description is an optional product description.
	Description string `json:"description,omitempty"`
	// Category is an optional product category.
	Category string `json:"category,omitempty"`
	// Variants lists the SKU variants of the physical product.
	Variants []PhysicalProductVariant `json:"variants"`
}

// MarshalJSON encodes [PhysicalProductV2Request] ensuring required array fields
// marshal as [] instead of null without mutating the caller's value.
func (r PhysicalProductV2Request) MarshalJSON() ([]byte, error) {
	type alias PhysicalProductV2Request
	r.Variants = nonNilSlice(r.Variants)
	return json.Marshal(alias(r))
}

// PhysicalProductBatchRequest configures [PhysicalProductsService.CreateBatch].
type PhysicalProductBatchRequest struct {
	// Products lists the physical products to create in batch.
	Products []PhysicalProductV2Request `json:"products"`
}

// MarshalJSON encodes [PhysicalProductBatchRequest] ensuring required array
// fields marshal as [] instead of null without mutating the caller's value.
func (r PhysicalProductBatchRequest) MarshalJSON() ([]byte, error) {
	type alias PhysicalProductBatchRequest
	r.Products = nonNilSlice(r.Products)
	return json.Marshal(alias(r))
}

// PhysicalProductBatchItem represents a single per-item outcome in
// [PhysicalProductBatchResponse].
type PhysicalProductBatchItem struct {
	// ProductUCode is the created product UCode on success.
	ProductUCode string `json:"product_ucode"`
	// SKU is the item SKU.
	SKU string `json:"sku"`
	// Status is the item outcome status.
	Status string `json:"status"`
	// Error holds the failure reason when the item failed.
	Error string `json:"error"`
}

// PhysicalProductBatchResponse separates per-item successes and failures for
// [PhysicalProductsService.CreateBatch].
type PhysicalProductBatchResponse struct {
	// Succeeded lists items created successfully.
	Succeeded []PhysicalProductBatchItem `json:"succeeded"`
	// Failed lists items that failed with per-item errors.
	Failed []PhysicalProductBatchItem `json:"failed"`
}

// PhysicalProductUpdateRequest configures [PhysicalProductsService.Update].
type PhysicalProductUpdateRequest struct {
	// Name optionally updates the product name.
	Name *string `json:"name,omitempty"`
	// Description optionally updates the product description.
	Description *string `json:"description,omitempty"`
	// Category optionally updates the product category.
	Category *string `json:"category,omitempty"`
	// Price optionally updates the product price.
	Price *Money `json:"price,omitempty"`
}

// PhysicalProductResponse represents a physical product resource returned by
// create and update endpoints.
type PhysicalProductResponse struct {
	// ProductUCode is the unique physical product UCode.
	ProductUCode string `json:"product_ucode"`
	// ProductID is the numeric product ID.
	ProductID int64 `json:"product_id"`
	// Name is the product name.
	Name string `json:"name"`
	// Status is the product status.
	Status string `json:"status"`
}

// PhysicalProductStatusRequest configures
// [PhysicalProductsService.UpdateStatus].
type PhysicalProductStatusRequest struct {
	// Status is the new sales status (for example, ACTIVE, PAUSED).
	Status string `json:"status"`
}

// PhysicalProductStatusResponse represents the updated physical product status.
type PhysicalProductStatusResponse struct {
	// ProductUCode is the physical product UCode.
	ProductUCode string `json:"product_ucode"`
	// Status is the updated sales status.
	Status string `json:"status"`
}

// PhysicalProductVariantsRequest configures
// [PhysicalProductsService.UpdateVariants].
type PhysicalProductVariantsRequest struct {
	// Variants lists the variants to update.
	Variants []PhysicalProductVariant `json:"variants"`
}

// MarshalJSON encodes [PhysicalProductVariantsRequest] ensuring required array
// fields marshal as [] instead of null without mutating the caller's value.
func (r PhysicalProductVariantsRequest) MarshalJSON() ([]byte, error) {
	type alias PhysicalProductVariantsRequest
	r.Variants = nonNilSlice(r.Variants)
	return json.Marshal(alias(r))
}

// PartnerCredentialRequest configures partner credential creation and updates.
// ClientSecret is kept in [Secret] and serialized explicitly only in the
// outgoing JSON request body.
type PartnerCredentialRequest struct {
	// ClientID is the partner OAuth client ID.
	ClientID string `json:"client_id"`
	// ClientSecret is the partner OAuth client secret wrapped in [Secret].
	ClientSecret Secret `json:"-"`
	// TokenURL is the optional partner OAuth token URL.
	TokenURL string `json:"token_url,omitempty"`
}

// partnerCredentialWire is the internal wire struct used to marshal
// [PartnerCredentialRequest] without exposing [Secret] in normal serialization.
type partnerCredentialWire struct {
	// ClientID is the partner OAuth client ID.
	ClientID string `json:"client_id"`
	// ClientSecret is the revealed client secret for the outgoing request body.
	ClientSecret string `json:"client_secret"`
	// TokenURL is the optional partner OAuth token URL.
	TokenURL string `json:"token_url,omitempty"`
}

// PartnerCredentialResponse represents a registered partner credential.
type PartnerCredentialResponse struct {
	// ClientID is the partner client ID.
	ClientID string `json:"client_id"`
	// Status is the credential status.
	Status string `json:"status"`
}

// PhysicalWebhookRequest configures physical product webhook creation and
// updates. Hottok is kept in [Secret] and never exposed by [fmt] or JSON
// marshaling of the struct itself.
type PhysicalWebhookRequest struct {
	// URL is the HTTPS destination URL for webhook deliveries.
	URL string `json:"url"`
	// Events lists the subscribed event names.
	Events []string `json:"events"`
	// Hottok is the optional verification token wrapped in [Secret].
	Hottok Secret `json:"-"`
}

// MarshalJSON encodes [PhysicalWebhookRequest] ensuring required array fields
// marshal as [] instead of null without mutating the caller's value.
func (r PhysicalWebhookRequest) MarshalJSON() ([]byte, error) {
	type alias PhysicalWebhookRequest
	r.Events = nonNilSlice(r.Events)
	return json.Marshal(alias(r))
}

// physicalWebhookWire is the internal wire struct used to marshal
// [PhysicalWebhookRequest] for the outgoing API request.
type physicalWebhookWire struct {
	// URL is the webhook destination URL.
	URL string `json:"url"`
	// Events lists the subscribed event names.
	Events []string `json:"events"`
	// Hottok is the revealed optional verification token.
	Hottok string `json:"hottok,omitempty"`
}

// MarshalJSON encodes physicalWebhookWire ensuring required array fields
// marshal as [] instead of null without mutating the caller's value.
func (w physicalWebhookWire) MarshalJSON() ([]byte, error) {
	type alias physicalWebhookWire
	w.Events = nonNilSlice(w.Events)
	return json.Marshal(alias(w))
}

// PhysicalWebhookResponse represents a registered physical product webhook.
type PhysicalWebhookResponse struct {
	// WebhookID is the unique webhook identifier.
	WebhookID string `json:"webhook_id"`
	// URL is the webhook destination URL.
	URL string `json:"url"`
	// Events lists the subscribed event names.
	Events []string `json:"events"`
	// Status is the webhook status.
	Status string `json:"status"`
}

// ShipmentStatusRequest configures
// [PhysicalProductsService.UpdateShipmentStatus].
type ShipmentStatusRequest struct {
	// Transaction is the Hotmart transaction code.
	Transaction string `json:"transaction"`
	// Status is the new shipment logistics status.
	Status string `json:"status"`
	// OccurredAt is the optional status transition timestamp (Unix ms).
	OccurredAt *EpochMillis `json:"occurred_at,omitempty"`
	// Description is an optional human-readable status note.
	Description string `json:"description,omitempty"`
}

// ShipmentStatusResponse represents the recorded shipment status.
type ShipmentStatusResponse struct {
	// Transaction is the Hotmart transaction code.
	Transaction string `json:"transaction"`
	// Status is the recorded logistics status.
	Status string `json:"status"`
}

// ShipmentTrackingEvent represents a single carrier tracking checkpoint.
type ShipmentTrackingEvent struct {
	// Status is the tracking event status.
	Status string `json:"status"`
	// Description is the event description.
	Description string `json:"description,omitempty"`
	// Location is the checkpoint location.
	Location string `json:"location,omitempty"`
	// OccurredAt is when the event occurred (Unix ms).
	OccurredAt *EpochMillis `json:"occurred_at,omitempty"`
}

// ShipmentTrackingRequest configures
// [PhysicalProductsService.SendShipmentTracking].
type ShipmentTrackingRequest struct {
	// Transaction is the Hotmart transaction code.
	Transaction string `json:"transaction"`
	// Carrier is the optional shipping carrier name.
	Carrier string `json:"carrier,omitempty"`
	// TrackingCode is the shipment tracking number.
	TrackingCode string `json:"tracking_code"`
	// TrackingURL is the optional carrier tracking URL.
	TrackingURL string `json:"tracking_url,omitempty"`
	// Events lists carrier tracking checkpoints.
	Events []ShipmentTrackingEvent `json:"events,omitempty"`
}

// ShipmentTrackingResponse represents the recorded shipment tracking update.
type ShipmentTrackingResponse struct {
	// Transaction is the Hotmart transaction code.
	Transaction string `json:"transaction"`
	// TrackingCode is the shipment tracking number.
	TrackingCode string `json:"tracking_code"`
	// Status is the tracking update status.
	Status string `json:"status"`
}

// CreateV1 creates a physical product via POST /physicalproducts/api/v1/product.
// Restricted to authorized Hotmart partners. Never retries automatically.
func (s *PhysicalProductsService) CreateV1(ctx context.Context, req PhysicalProductV1Request) (PhysicalProductResponse, *Response, error) {
	if err := requireNonEmpty("name", req.Name); err != nil {
		return PhysicalProductResponse{}, nil, err
	}
	if req.Price.Value.IsZero() {
		return PhysicalProductResponse{}, nil, errors.New("hotmart: price.value is required")
	}
	var out PhysicalProductResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"physicalproducts", "api", "v1", "product"},
		body:         req,
	}, &out)
	if err != nil {
		return PhysicalProductResponse{}, resp, err
	}
	return out, resp, nil
}

// CreateV2 creates a physical product with variants via
// POST /physicalproducts/api/v2/product. Restricted to authorized Hotmart
// partners. Never retries automatically.
func (s *PhysicalProductsService) CreateV2(ctx context.Context, req PhysicalProductV2Request) (PhysicalProductResponse, *Response, error) {
	if err := requireNonEmpty("name", req.Name); err != nil {
		return PhysicalProductResponse{}, nil, err
	}
	if len(req.Variants) == 0 {
		return PhysicalProductResponse{}, nil, errors.New("hotmart: variants must not be empty")
	}
	var out PhysicalProductResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"physicalproducts", "api", "v2", "product"},
		body:         req,
	}, &out)
	if err != nil {
		return PhysicalProductResponse{}, resp, err
	}
	return out, resp, nil
}

// CreateBatch creates physical products in batch via
// POST /physicalproducts/api/v1/batch/product, returning per-item successes
// and failures. Never retries automatically.
func (s *PhysicalProductsService) CreateBatch(ctx context.Context, req PhysicalProductBatchRequest) (PhysicalProductBatchResponse, *Response, error) {
	if len(req.Products) == 0 {
		return PhysicalProductBatchResponse{}, nil, errors.New("hotmart: products list must not be empty")
	}
	var out PhysicalProductBatchResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"physicalproducts", "api", "v1", "batch", "product"},
		body:         req,
	}, &out)
	if err != nil {
		return PhysicalProductBatchResponse{}, resp, err
	}
	return out, resp, nil
}

// Update updates a physical product via
// PUT /physicalproducts/api/v1/product/{product_ucode}. Never retries
// automatically.
func (s *PhysicalProductsService) Update(ctx context.Context, productUCode string, req PhysicalProductUpdateRequest) (PhysicalProductResponse, *Response, error) {
	if err := validatePathSegment(productUCode); err != nil {
		return PhysicalProductResponse{}, nil, err
	}
	var out PhysicalProductResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"physicalproducts", "api", "v1", "product", productUCode},
		body:         req,
	}, &out)
	if err != nil {
		return PhysicalProductResponse{}, resp, err
	}
	return out, resp, nil
}

// UpdateStatus updates the sales status of a physical product via
// PUT /physicalproducts/api/v1/product/{product_ucode}/status. Never retries
// automatically.
func (s *PhysicalProductsService) UpdateStatus(ctx context.Context, productUCode string, req PhysicalProductStatusRequest) (PhysicalProductStatusResponse, *Response, error) {
	if err := validatePathSegment(productUCode); err != nil {
		return PhysicalProductStatusResponse{}, nil, err
	}
	if err := requireNonEmpty("status", req.Status); err != nil {
		return PhysicalProductStatusResponse{}, nil, err
	}
	var out PhysicalProductStatusResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"physicalproducts", "api", "v1", "product", productUCode, "status"},
		body:         req,
	}, &out)
	if err != nil {
		return PhysicalProductStatusResponse{}, resp, err
	}
	return out, resp, nil
}

// UpdateVariants updates variants of a physical product via
// PATCH /physicalproducts/api/v1/product/{product_ucode}/variants. Never
// retries automatically.
func (s *PhysicalProductsService) UpdateVariants(ctx context.Context, productUCode string, req PhysicalProductVariantsRequest) (PhysicalProductResponse, *Response, error) {
	if err := validatePathSegment(productUCode); err != nil {
		return PhysicalProductResponse{}, nil, err
	}
	if req.Variants == nil {
		return PhysicalProductResponse{}, nil, errors.New("hotmart: variants must not be nil; pass an empty slice if intentional")
	}
	var out PhysicalProductResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"physicalproducts", "api", "v1", "product", productUCode, "variants"},
		body:         req,
	}, &out)
	if err != nil {
		return PhysicalProductResponse{}, resp, err
	}
	return out, resp, nil
}

// CreateCredential registers a partner credential via
// POST /physicalproducts/api/v1/credentials. Never retries automatically.
func (s *PhysicalProductsService) CreateCredential(ctx context.Context, req PartnerCredentialRequest) (PartnerCredentialResponse, *Response, error) {
	if err := requireNonEmpty("client_id", req.ClientID); err != nil {
		return PartnerCredentialResponse{}, nil, err
	}
	if req.ClientSecret.IsZero() {
		return PartnerCredentialResponse{}, nil, errors.New("hotmart: client_secret is required")
	}
	sec := req.ClientSecret.Reveal()
	wire := partnerCredentialWire{
		ClientID:     req.ClientID,
		ClientSecret: sec,
		TokenURL:     req.TokenURL,
	}
	var out PartnerCredentialResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:        http.MethodPost,
		pathSegments:  []string{"physicalproducts", "api", "v1", "credentials"},
		body:          wire,
		redactSecrets: []string{sec},
	}, &out)
	if err != nil {
		return PartnerCredentialResponse{}, resp, err
	}
	return out, resp, nil
}

// UpdateCredential updates a partner credential via
// PUT /physicalproducts/api/v1/credentials/{client_id}. Never retries
// automatically.
func (s *PhysicalProductsService) UpdateCredential(ctx context.Context, clientID string, req PartnerCredentialRequest) (PartnerCredentialResponse, *Response, error) {
	if err := validatePathSegment(clientID); err != nil {
		return PartnerCredentialResponse{}, nil, err
	}
	if err := requireNonEmpty("client_id", req.ClientID); err != nil {
		return PartnerCredentialResponse{}, nil, err
	}
	if req.ClientSecret.IsZero() {
		return PartnerCredentialResponse{}, nil, errors.New("hotmart: client_secret is required")
	}
	sec := req.ClientSecret.Reveal()
	wire := partnerCredentialWire{
		ClientID:     req.ClientID,
		ClientSecret: sec,
		TokenURL:     req.TokenURL,
	}
	var out PartnerCredentialResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:        http.MethodPut,
		pathSegments:  []string{"physicalproducts", "api", "v1", "credentials", clientID},
		body:          wire,
		redactSecrets: []string{sec},
	}, &out)
	if err != nil {
		return PartnerCredentialResponse{}, resp, err
	}
	return out, resp, nil
}

// DeleteCredential deletes a partner credential via
// DELETE /physicalproducts/api/v1/credentials/{client_id}.
//
// WARNING: This operation deletes credentials. It never retries automatically
// and never follows HTTP redirects.
func (s *PhysicalProductsService) DeleteCredential(ctx context.Context, clientID string) (*Response, error) {
	if err := validatePathSegment(clientID); err != nil {
		return nil, err
	}
	return s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"physicalproducts", "api", "v1", "credentials", clientID},
	}, nil)
}

// CreateWebhook registers a physical product webhook via
// POST /physicalproducts/api/v1/webhook. Never retries automatically.
func (s *PhysicalProductsService) CreateWebhook(ctx context.Context, req PhysicalWebhookRequest) (PhysicalWebhookResponse, *Response, error) {
	if err := requireNonEmpty("url", req.URL); err != nil {
		return PhysicalWebhookResponse{}, nil, err
	}
	if len(req.Events) == 0 {
		return PhysicalWebhookResponse{}, nil, errors.New("hotmart: events must not be empty")
	}
	ht := req.Hottok.Reveal()
	wire := physicalWebhookWire{
		URL:    req.URL,
		Events: req.Events,
		Hottok: ht,
	}
	var out PhysicalWebhookResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:        http.MethodPost,
		pathSegments:  []string{"physicalproducts", "api", "v1", "webhook"},
		body:          wire,
		redactSecrets: []string{ht},
	}, &out)
	if err != nil {
		return PhysicalWebhookResponse{}, resp, err
	}
	return out, resp, nil
}

// UpdateWebhook updates a physical product webhook via
// PUT /physicalproducts/api/v1/webhook/{webhook_id}. Never retries
// automatically.
func (s *PhysicalProductsService) UpdateWebhook(ctx context.Context, webhookID string, req PhysicalWebhookRequest) (PhysicalWebhookResponse, *Response, error) {
	if err := validatePathSegment(webhookID); err != nil {
		return PhysicalWebhookResponse{}, nil, err
	}
	if err := requireNonEmpty("url", req.URL); err != nil {
		return PhysicalWebhookResponse{}, nil, err
	}
	if req.Events == nil {
		return PhysicalWebhookResponse{}, nil, errors.New("hotmart: events must not be nil; pass an empty slice if intentional")
	}
	ht := req.Hottok.Reveal()
	wire := physicalWebhookWire{
		URL:    req.URL,
		Events: nonNilSlice(req.Events),
		Hottok: ht,
	}
	var out PhysicalWebhookResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:        http.MethodPut,
		pathSegments:  []string{"physicalproducts", "api", "v1", "webhook", webhookID},
		body:          wire,
		redactSecrets: []string{ht},
	}, &out)
	if err != nil {
		return PhysicalWebhookResponse{}, resp, err
	}
	return out, resp, nil
}

// DeleteWebhook deletes a physical product webhook via
// DELETE /physicalproducts/api/v1/webhook/{webhook_id}.
//
// WARNING: This operation deletes a webhook configuration. It never retries
// automatically and never follows HTTP redirects.
func (s *PhysicalProductsService) DeleteWebhook(ctx context.Context, webhookID string) (*Response, error) {
	if err := validatePathSegment(webhookID); err != nil {
		return nil, err
	}
	return s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"physicalproducts", "api", "v1", "webhook", webhookID},
	}, nil)
}

// UpdateShipmentStatus sends a new shipment logistics status via
// POST /physicalproducts/api/v1/shipments/status. Never retries automatically.
func (s *PhysicalProductsService) UpdateShipmentStatus(ctx context.Context, req ShipmentStatusRequest) (ShipmentStatusResponse, *Response, error) {
	if err := requireNonEmpty("transaction", req.Transaction); err != nil {
		return ShipmentStatusResponse{}, nil, err
	}
	if err := requireNonEmpty("status", req.Status); err != nil {
		return ShipmentStatusResponse{}, nil, err
	}
	if req.OccurredAt != nil {
		if err := validateFilterMillis("occurred_at", *req.OccurredAt); err != nil {
			return ShipmentStatusResponse{}, nil, err
		}
	}
	var out ShipmentStatusResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"physicalproducts", "api", "v1", "shipments", "status"},
		body:         req,
	}, &out)
	if err != nil {
		return ShipmentStatusResponse{}, resp, err
	}
	return out, resp, nil
}

// SendShipmentTracking sends shipment tracking events via
// POST /physicalproducts/api/v1/shipments/tracking. Never retries
// automatically.
func (s *PhysicalProductsService) SendShipmentTracking(ctx context.Context, req ShipmentTrackingRequest) (ShipmentTrackingResponse, *Response, error) {
	if err := requireNonEmpty("transaction", req.Transaction); err != nil {
		return ShipmentTrackingResponse{}, nil, err
	}
	if err := requireNonEmpty("tracking_code", req.TrackingCode); err != nil {
		return ShipmentTrackingResponse{}, nil, err
	}
	for _, ev := range req.Events {
		if ev.OccurredAt != nil {
			if err := validateFilterMillis("occurred_at", *ev.OccurredAt); err != nil {
				return ShipmentTrackingResponse{}, nil, err
			}
		}
	}
	var out ShipmentTrackingResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"physicalproducts", "api", "v1", "shipments", "tracking"},
		body:         req,
	}, &out)
	if err != nil {
		return ShipmentTrackingResponse{}, resp, err
	}
	return out, resp, nil
}
