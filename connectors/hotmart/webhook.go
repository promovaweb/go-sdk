package hotmart

import (
	"bytes"
	"crypto/hmac"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

// DefaultWebhookHeader is the HTTP header carrying Hotmart's shared webhook
// token (Hottok).
const DefaultWebhookHeader = "X-HOTMART-HOTTOK"

// DefaultMaxWebhookBytes is the default maximum size accepted for webhook
// payloads (1 MiB).
const DefaultMaxWebhookBytes int64 = 1 << 20

// ErrInvalidWebhookToken is returned by [VerifyWebhook], [ParseWebhook], and
// [ParseWebhookRequest] when the X-HOTMART-HOTTOK header is missing or does
// not match the configured secret token.
var ErrInvalidWebhookToken = errors.New("hotmart: invalid webhook token")

// ErrWebhookPayloadTooLarge is returned when a webhook payload exceeds the
// configured maximum size.
var ErrWebhookPayloadTooLarge = errors.New("hotmart: webhook payload too large")

// WebhookEventType identifies a Hotmart Webhook v2.0.0 event. Unknown event
// names are preserved as-is so new events never break decoding.
type WebhookEventType string

// Documented Hotmart Webhook v2.0.0 event types (16 events).
const (
	// EventPurchaseApproved is emitted when a purchase is approved.
	EventPurchaseApproved WebhookEventType = "PURCHASE_APPROVED"
	// EventPurchaseBilletPrinted is emitted when a bank slip (boleto) is printed.
	EventPurchaseBilletPrinted WebhookEventType = "PURCHASE_BILLET_PRINTED"
	// EventPurchaseCanceled is emitted when a purchase is canceled.
	EventPurchaseCanceled WebhookEventType = "PURCHASE_CANCELED"
	// EventPurchaseChargeback is emitted when a chargeback occurs.
	EventPurchaseChargeback WebhookEventType = "PURCHASE_CHARGEBACK"
	// EventPurchaseComplete is emitted when a purchase reaches completion.
	EventPurchaseComplete WebhookEventType = "PURCHASE_COMPLETE"
	// EventPurchaseDelayed is emitted when a payment is delayed.
	EventPurchaseDelayed WebhookEventType = "PURCHASE_DELAYED"
	// EventPurchaseExpired is emitted when a payment expires.
	EventPurchaseExpired WebhookEventType = "PURCHASE_EXPIRED"
	// EventPurchaseProtest is emitted when a payment is protested.
	EventPurchaseProtest WebhookEventType = "PURCHASE_PROTEST"
	// EventPurchaseRefunded is emitted when a purchase is refunded.
	EventPurchaseRefunded WebhookEventType = "PURCHASE_REFUNDED"
	// EventSubscriptionCancellation is emitted when a subscription is canceled.
	EventSubscriptionCancellation WebhookEventType = "SUBSCRIPTION_CANCELLATION"
	// EventSwitchPlan is emitted when a subscriber switches plans.
	EventSwitchPlan WebhookEventType = "SWITCH_PLAN"
	// EventUpdateSubscriptionChargeDate is emitted when a subscription charge
	// day is updated.
	EventUpdateSubscriptionChargeDate WebhookEventType = "UPDATE_SUBSCRIPTION_CHARGE_DATE"
	// EventCartAbandonment is emitted when a buyer abandons checkout.
	EventCartAbandonment WebhookEventType = "PURCHASE_OUT_OF_SHOPPING_CART"
	// EventClubFirstAccess is emitted on a student's first access to Hotmart Club.
	EventClubFirstAccess WebhookEventType = "CLUB_FIRST_ACCESS"
	// EventClubModuleCompleted is emitted when a student completes a Club module.
	EventClubModuleCompleted WebhookEventType = "CLUB_MODULE_COMPLETED"
	// EventOrderFulfillment is emitted with logistics data for physical products.
	EventOrderFulfillment WebhookEventType = "ORDER_FULFILLMENT"
)

// WebhookEvent represents a verified Hotmart Webhook v2.0.0 envelope.
//
// IMPORTANT: Hotmart does NOT cryptographically sign the webhook body (there
// is no HMAC over the payload). Verification validates only the shared Hottok
// header (X-HOTMART-HOTTOK) in constant time. Consumers should deduplicate
// deliveries using [WebhookEvent.ID] (UUID v4).
type WebhookEvent struct {
	// ID is the unique UUID v4 event delivery identifier for deduplication.
	ID string `json:"id"`
	// CreationDate is when Hotmart created the event (Unix ms).
	CreationDate EpochMillis `json:"creation_date"`
	// Event is the Hotmart Webhook v2.0.0 event type.
	Event WebhookEventType `json:"event"`
	// Version is the webhook schema version (for example, "2.0.0").
	Version string `json:"version"`
	// Data holds the raw JSON payload for the event, preserved for both known
	// and unknown event types.
	Data json.RawMessage `json:"data"`
}

// WebhookMoney represents a monetary amount in Hotmart Webhook v2.0.0 payloads,
// where the currency field is named "currency_value" (unlike REST's
// "currency_code").
type WebhookMoney struct {
	// Value is the exact decimal amount (never float64).
	Value Decimal `json:"value"`
	// CurrencyValue is the ISO 4217 currency code.
	CurrencyValue string `json:"currency_value"`
}

// WebhookProduct identifies a product in a webhook payload.
type WebhookProduct struct {
	// ID is the numeric product ID.
	ID int64 `json:"id"`
	// UCode is the unique product UCode.
	UCode string `json:"ucode"`
	// Name is the product name.
	Name string `json:"name"`
	// WarrantyDate is the optional RFC 3339 warranty date string.
	WarrantyDate string `json:"warranty_date,omitempty"`
}

// WebhookBuyer identifies the buyer in a webhook payload.
type WebhookBuyer struct {
	// Email is the buyer's email address.
	Email string `json:"email"`
	// Name is the buyer's full name.
	Name string `json:"name"`
	// Document is the buyer's document number, if present.
	Document string `json:"document,omitempty"`
	// CheckoutPhone is the buyer's phone number, if present.
	CheckoutPhone string `json:"checkout_phone,omitempty"`
}

// WebhookPurchase holds purchase details inside PURCHASE_* webhook payloads.
type WebhookPurchase struct {
	// Transaction is the Hotmart transaction code.
	Transaction string `json:"transaction"`
	// Status is the transaction status.
	Status TransactionStatus `json:"status"`
	// OrderDate is when the order was created (Unix ms).
	OrderDate EpochMillis `json:"order_date"`
	// ApprovedDate is when the payment was approved (Unix ms).
	ApprovedDate EpochMillis `json:"approved_date"`
	// Price is the purchase price.
	Price WebhookMoney `json:"price"`
	// FullPrice is the full price before discounts, if present.
	FullPrice WebhookMoney `json:"full_price"`
}

// WebhookPurchaseData is the typed payload for all 9 PURCHASE_* events.
type WebhookPurchaseData struct {
	// Product identifies the purchased product.
	Product WebhookProduct `json:"product"`
	// Buyer holds buyer details.
	Buyer WebhookBuyer `json:"buyer"`
	// Purchase holds transaction and price details.
	Purchase WebhookPurchase `json:"purchase"`
}

// WebhookSubscriber identifies a subscriber in subscription webhook payloads.
type WebhookSubscriber struct {
	// Code is the unique subscriber code.
	Code string `json:"code"`
	// Name is the subscriber's name.
	Name string `json:"name"`
	// Email is the subscriber's email address.
	Email string `json:"email"`
}

// WebhookSubscriptionPlan identifies a plan in subscription webhook payloads.
type WebhookSubscriptionPlan struct {
	// ID is the numeric plan ID.
	ID int64 `json:"id"`
	// Name is the plan name.
	Name string `json:"name"`
	// OfferKey is the plan offer key, if present.
	OfferKey string `json:"offer_key,omitempty"`
}

// WebhookSubscription holds subscription metadata inside webhook payloads.
type WebhookSubscription struct {
	// ID is the numeric subscription ID.
	ID int64 `json:"id"`
	// Status is the subscription status (Webhook spelling, e.g. CANCELED_BY_VENDOR).
	Status SubscriptionStatus `json:"status"`
	// Plan holds the subscribed plan details.
	Plan WebhookSubscriptionPlan `json:"plan"`
	// DateNextCharge is the next billing timestamp (Unix ms), if present.
	DateNextCharge EpochMillis `json:"date_next_charge"`
}

// WebhookSubscriptionCancellationData is the typed payload for
// [EventSubscriptionCancellation].
type WebhookSubscriptionCancellationData struct {
	// CancellationDate is when the subscription was canceled (Unix ms).
	CancellationDate EpochMillis `json:"cancellation_date"`
	// Product identifies the subscribed product.
	Product WebhookProduct `json:"product"`
	// Subscriber holds subscriber details.
	Subscriber WebhookSubscriber `json:"subscriber"`
	// Subscription holds subscription details.
	Subscription WebhookSubscription `json:"subscription"`
}

// WebhookSwitchPlanData is the typed payload for [EventSwitchPlan].
type WebhookSwitchPlanData struct {
	// SwitchPlanDate is when the plan switch occurred (Unix ms).
	SwitchPlanDate EpochMillis `json:"switch_plan_date"`
	// Subscription holds subscription details.
	Subscription WebhookSubscription `json:"subscription"`
	// Plans lists the previous and new plans.
	Plans []WebhookSubscriptionPlan `json:"plans"`
}

// WebhookUpdateChargeDateData is the typed payload for
// [EventUpdateSubscriptionChargeDate].
type WebhookUpdateChargeDateData struct {
	// Subscriber holds subscriber details.
	Subscriber WebhookSubscriber `json:"subscriber"`
	// Subscription holds updated subscription charge date details.
	Subscription WebhookSubscription `json:"subscription"`
}

// WebhookCartAbandonmentData is the typed payload for [EventCartAbandonment].
type WebhookCartAbandonmentData struct {
	// Affiliate holds optional affiliate info as raw JSON because the official
	// cart abandonment webhook docs do not specify a fixed schema for all
	// affiliate fields:
	// https://developers.hotmart.com/docs/pt-BR/2.0.0/webhook/cart-abandonment-webhook/
	Affiliate json.RawMessage `json:"affiliate,omitempty"`
	// Product identifies the product left in the cart.
	Product WebhookProduct `json:"product"`
	// Buyer holds buyer details captured before abandonment.
	Buyer WebhookBuyer `json:"buyer"`
	// Offer identifies the checkout offer.
	Offer SaleOffer `json:"offer"`
}

// WebhookClubFirstAccessData is the typed payload for [EventClubFirstAccess].
type WebhookClubFirstAccessData struct {
	// Product identifies the Club product.
	Product WebhookProduct `json:"product"`
	// User identifies the student.
	User WebhookBuyer `json:"user"`
}

// WebhookClubModuleCompletedData is the typed payload for
// [EventClubModuleCompleted].
type WebhookClubModuleCompletedData struct {
	// Product identifies the Club product.
	Product WebhookProduct `json:"product"`
	// User identifies the student.
	User WebhookBuyer `json:"user"`
	// Module identifies the completed module.
	Module ClubModule `json:"module"`
}

// WebhookOrderFulfillmentData is the typed payload for [EventOrderFulfillment].
type WebhookOrderFulfillmentData struct {
	// Transaction is the Hotmart transaction code.
	Transaction string `json:"transaction"`
	// Product identifies the physical product.
	Product WebhookProduct `json:"product"`
	// Buyer holds buyer details.
	Buyer WebhookBuyer `json:"buyer"`
	// Price holds the order monetary amount.
	Price WebhookMoney `json:"price"`
	// Shipping preserves logistics/shipping details as raw JSON because the
	// official order fulfillment webhook payload varies by fulfillment partner
	// and carrier:
	// https://developers.hotmart.com/docs/pt-BR/2.0.0/webhook/order-fulfillment-webhook/
	Shipping json.RawMessage `json:"shipping,omitempty"`
}

// PurchaseData decodes [WebhookEvent.Data] into [WebhookPurchaseData].
func (e WebhookEvent) PurchaseData() (WebhookPurchaseData, error) {
	return decodeWebhookData[WebhookPurchaseData](e.Data)
}

// SubscriptionCancellationData decodes [WebhookEvent.Data] into
// [WebhookSubscriptionCancellationData].
func (e WebhookEvent) SubscriptionCancellationData() (WebhookSubscriptionCancellationData, error) {
	return decodeWebhookData[WebhookSubscriptionCancellationData](e.Data)
}

// SwitchPlanData decodes [WebhookEvent.Data] into [WebhookSwitchPlanData].
func (e WebhookEvent) SwitchPlanData() (WebhookSwitchPlanData, error) {
	return decodeWebhookData[WebhookSwitchPlanData](e.Data)
}

// UpdateChargeDateData decodes [WebhookEvent.Data] into
// [WebhookUpdateChargeDateData].
func (e WebhookEvent) UpdateChargeDateData() (WebhookUpdateChargeDateData, error) {
	return decodeWebhookData[WebhookUpdateChargeDateData](e.Data)
}

// CartAbandonmentData decodes [WebhookEvent.Data] into
// [WebhookCartAbandonmentData].
func (e WebhookEvent) CartAbandonmentData() (WebhookCartAbandonmentData, error) {
	return decodeWebhookData[WebhookCartAbandonmentData](e.Data)
}

// ClubFirstAccessData decodes [WebhookEvent.Data] into
// [WebhookClubFirstAccessData].
func (e WebhookEvent) ClubFirstAccessData() (WebhookClubFirstAccessData, error) {
	return decodeWebhookData[WebhookClubFirstAccessData](e.Data)
}

// ClubModuleCompletedData decodes [WebhookEvent.Data] into
// [WebhookClubModuleCompletedData].
func (e WebhookEvent) ClubModuleCompletedData() (WebhookClubModuleCompletedData, error) {
	return decodeWebhookData[WebhookClubModuleCompletedData](e.Data)
}

// OrderFulfillmentData decodes [WebhookEvent.Data] into
// [WebhookOrderFulfillmentData].
func (e WebhookEvent) OrderFulfillmentData() (WebhookOrderFulfillmentData, error) {
	return decodeWebhookData[WebhookOrderFulfillmentData](e.Data)
}

// decodeWebhookData decodes raw into T, returning an error if raw is empty or
// invalid JSON.
func decodeWebhookData[T any](raw json.RawMessage) (T, error) {
	var out T
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return out, errors.New("hotmart: webhook event data is empty")
	}
	if err := decodeJSON(bytes.NewReader(trimmed), &out); err != nil {
		return out, fmt.Errorf("hotmart: decode webhook data: %w", err)
	}
	return out, nil
}

// webhookConfig holds optional settings for [VerifyWebhook], [ParseWebhook],
// and [ParseWebhookRequest].
type webhookConfig struct {
	// headerName is the HTTP header containing the Hottok token.
	headerName string
	// maxBytes caps the accepted webhook payload size.
	maxBytes int64
}

// WebhookOption configures [VerifyWebhook], [ParseWebhook], and
// [ParseWebhookRequest].
type WebhookOption func(*webhookConfig)

// WithWebhookHeader overrides the HTTP header name inspected for the Hottok
// token (default [DefaultWebhookHeader], "X-HOTMART-HOTTOK").
func WithWebhookHeader(name string) WebhookOption {
	return func(c *webhookConfig) {
		if strings.TrimSpace(name) != "" {
			c.headerName = name
		}
	}
}

// WithWebhookMaxBytes overrides the maximum accepted webhook body size
// (default [DefaultMaxWebhookBytes], 1 MiB). Non-positive values are ignored.
func WithWebhookMaxBytes(n int64) WebhookOption {
	return func(c *webhookConfig) {
		if n > 0 {
			c.maxBytes = n
		}
	}
}

// buildWebhookConfig assembles the effective webhook verification settings.
func buildWebhookConfig(opts []WebhookOption) webhookConfig {
	cfg := webhookConfig{
		headerName: DefaultWebhookHeader,
		maxBytes:   DefaultMaxWebhookBytes,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	return cfg
}

// VerifyWebhook validates the X-HOTMART-HOTTOK header against hottok using
// constant-time comparison.
//
// IMPORTANT: Hotmart webhooks do NOT sign the request body. This function
// verifies only that the caller sent the expected shared Hottok token.
func VerifyWebhook(header http.Header, hottok Secret, opts ...WebhookOption) error {
	if hottok.IsZero() {
		return fmt.Errorf("%w: empty hottok", ErrInvalidWebhookToken)
	}
	if header == nil {
		return fmt.Errorf("%w: missing header", ErrInvalidWebhookToken)
	}
	cfg := buildWebhookConfig(opts)
	got := strings.TrimSpace(header.Get(cfg.headerName))
	if got == "" {
		return fmt.Errorf("%w: missing %s header", ErrInvalidWebhookToken, cfg.headerName)
	}
	if !hmac.Equal([]byte(got), []byte(hottok.Reveal())) {
		return ErrInvalidWebhookToken
	}
	return nil
}

// ParseWebhook verifies the X-HOTMART-HOTTOK header with [VerifyWebhook],
// enforces the payload size limit, and decodes payload into a [WebhookEvent].
func ParseWebhook(payload []byte, header http.Header, hottok Secret, opts ...WebhookOption) (WebhookEvent, error) {
	if err := VerifyWebhook(header, hottok, opts...); err != nil {
		return WebhookEvent{}, err
	}
	cfg := buildWebhookConfig(opts)
	if int64(len(payload)) > cfg.maxBytes {
		return WebhookEvent{}, ErrWebhookPayloadTooLarge
	}
	var ev WebhookEvent
	if err := decodeJSON(bytes.NewReader(payload), &ev); err != nil {
		return WebhookEvent{}, fmt.Errorf("hotmart: decode webhook event: %w", err)
	}
	return ev, nil
}

// ParseWebhookRequest verifies X-HOTMART-HOTTOK on r, reads at most maxBytes
// from r.Body, and decodes the payload into a [WebhookEvent].
func ParseWebhookRequest(r *http.Request, hottok Secret, opts ...WebhookOption) (WebhookEvent, error) {
	if r == nil {
		return WebhookEvent{}, errors.New("hotmart: webhook request must not be nil")
	}
	if err := VerifyWebhook(r.Header, hottok, opts...); err != nil {
		return WebhookEvent{}, err
	}
	if r.Body == nil {
		return WebhookEvent{}, errors.New("hotmart: webhook request body is nil")
	}
	cfg := buildWebhookConfig(opts)
	body, err := readLimitedBody(r.Body, cfg.maxBytes)
	if err != nil {
		if errors.Is(err, ErrResponseTooLarge) {
			return WebhookEvent{}, ErrWebhookPayloadTooLarge
		}
		return WebhookEvent{}, err
	}
	var ev WebhookEvent
	if err := decodeJSON(bytes.NewReader(body), &ev); err != nil {
		return WebhookEvent{}, fmt.Errorf("hotmart: decode webhook event: %w", err)
	}
	return ev, nil
}
