package asaas

import (
	"context"
	"errors"
	"iter"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// ChargeType identifies whether a payment link or checkout creates one-off,
// installment, or recurring charges.
type ChargeType string

// Known [ChargeType] values accepted and returned by the Asaas API.
const (
	// ChargeTypeDetached creates a single payment.
	ChargeTypeDetached ChargeType = "DETACHED"
	// ChargeTypeRecurrent creates a recurring subscription.
	ChargeTypeRecurrent ChargeType = "RECURRENT"
	// ChargeTypeInstallment creates an installment plan.
	ChargeTypeInstallment ChargeType = "INSTALLMENT"
)

// PaymentLink represents a hosted Asaas payment link resource.
type PaymentLink struct {
	// ID is the unique payment link identifier.
	ID string `json:"id"`
	// Name is the public title of the payment link.
	Name string `json:"name"`
	// Value is the optional fixed amount in BRL (nil when open-value).
	Value *Money `json:"value"`
	// Active reports whether the link accepts payments.
	Active bool `json:"active"`
	// ChargeType is the type of charge created by this link.
	ChargeType ChargeType `json:"chargeType"`
	// URL is the public checkout URL for the link.
	URL string `json:"url"`
	// BillingType is the allowed payment method.
	BillingType BillingType `json:"billingType"`
	// SubscriptionCycle is the billing cycle when ChargeType is RECURRENT.
	SubscriptionCycle SubscriptionCycle `json:"subscriptionCycle"`
	// Description is the link description shown to buyers.
	Description string `json:"description"`
	// EndDate is the optional expiration date (YYYY-MM-DD).
	EndDate Date `json:"endDate"`
	// Deleted reports whether the link was soft-deleted.
	Deleted bool `json:"deleted"`
	// ViewCount is how many times the link has been viewed.
	ViewCount int `json:"viewCount"`
	// MaxInstallmentCount is the maximum allowed installments.
	MaxInstallmentCount *int `json:"maxInstallmentCount"`
	// DueDateLimitDays is business days until boleto due date.
	DueDateLimitDays *int `json:"dueDateLimitDays"`
	// NotificationEnabled reports whether customer notifications are active.
	NotificationEnabled bool `json:"notificationEnabled"`
	// IsAddressRequired reports whether buyer address is mandatory.
	IsAddressRequired bool `json:"isAddressRequired"`
	// ExternalReference is the caller's external identifier.
	ExternalReference string `json:"externalReference"`
}

// resourceID implements [hasResourceID].
func (p *PaymentLink) resourceID() string { return p.ID }

// PaymentLinkCreate holds parameters for creating a payment link
// (POST /v3/paymentLinks).
type PaymentLinkCreate struct {
	// Name is the public title of the link (required).
	Name string `json:"name"`
	// Description is the optional description.
	Description *string `json:"description,omitempty"`
	// EndDate sets the optional expiration date (YYYY-MM-DD).
	EndDate *Date `json:"endDate,omitempty"`
	// Value sets a fixed BRL amount (omit for buyer-defined value).
	Value *Money `json:"value,omitempty"`
	// BillingType selects the allowed payment method (required).
	BillingType BillingType `json:"billingType"`
	// ChargeType selects detached, installment, or recurrent (required).
	ChargeType ChargeType `json:"chargeType"`
	// DueDateLimitDays sets business days for boleto expiration.
	DueDateLimitDays *int `json:"dueDateLimitDays,omitempty"`
	// SubscriptionCycle sets the recurrence cycle for RECURRENT links.
	SubscriptionCycle *SubscriptionCycle `json:"subscriptionCycle,omitempty"`
	// MaxInstallmentCount limits parcel count for INSTALLMENT links.
	MaxInstallmentCount *int `json:"maxInstallmentCount,omitempty"`
	// ExternalReference is the caller's external identifier.
	ExternalReference *string `json:"externalReference,omitempty"`
	// NotificationEnabled toggles customer notifications.
	NotificationEnabled *bool `json:"notificationEnabled,omitempty"`
	// Callback configures post-payment redirect behavior.
	Callback *PaymentCallback `json:"callback,omitempty"`
	// IsAddressRequired requires buyer address when true.
	IsAddressRequired *bool `json:"isAddressRequired,omitempty"`
	// Limit caps how many times the link can be paid.
	Limit *int `json:"limit,omitempty"`
}

// validate checks required fields on [PaymentLinkCreate].
func (in PaymentLinkCreate) validate() error {
	if strings.TrimSpace(in.Name) == "" {
		return errors.New("asaas: payment link create requires name")
	}
	if strings.TrimSpace(string(in.BillingType)) == "" {
		return errors.New("asaas: payment link create requires billingType")
	}
	if strings.TrimSpace(string(in.ChargeType)) == "" {
		return errors.New("asaas: payment link create requires chargeType")
	}
	return nil
}

// PaymentLinkUpdate holds fields to modify on an existing payment link
// (PUT /v3/paymentLinks/{id}).
type PaymentLinkUpdate struct {
	// Name replaces the title when non-nil.
	Name *string `json:"name,omitempty"`
	// Description replaces the description when non-nil.
	Description *string `json:"description,omitempty"`
	// EndDate replaces the expiration date when non-nil.
	EndDate *Date `json:"endDate,omitempty"`
	// Value replaces the fixed BRL amount when non-nil.
	Value *Money `json:"value,omitempty"`
	// Active activates or deactivates the link when non-nil.
	Active *bool `json:"active,omitempty"`
	// BillingType replaces the billing type when non-nil.
	BillingType *BillingType `json:"billingType,omitempty"`
	// ChargeType replaces the charge type when non-nil.
	ChargeType *ChargeType `json:"chargeType,omitempty"`
	// DueDateLimitDays replaces due date limit days when non-nil.
	DueDateLimitDays *int `json:"dueDateLimitDays,omitempty"`
	// SubscriptionCycle replaces the recurrence cycle when non-nil.
	SubscriptionCycle *SubscriptionCycle `json:"subscriptionCycle,omitempty"`
	// MaxInstallmentCount replaces max installments when non-nil.
	MaxInstallmentCount *int `json:"maxInstallmentCount,omitempty"`
	// ExternalReference replaces the external reference when non-nil.
	ExternalReference *string `json:"externalReference,omitempty"`
	// NotificationEnabled toggles customer notifications when non-nil.
	NotificationEnabled *bool `json:"notificationEnabled,omitempty"`
	// Callback updates post-payment redirect settings when non-nil.
	Callback *PaymentCallback `json:"callback,omitempty"`
	// Limit updates maximum payment count when non-nil.
	Limit *int `json:"limit,omitempty"`
}

// PaymentLinkDeleteResult holds confirmation returned when deleting a payment
// link or an attached image.
type PaymentLinkDeleteResult struct {
	// ID is the unique identifier of the deleted resource.
	ID string `json:"id"`
	// Deleted reports whether the resource was removed.
	Deleted bool `json:"deleted"`
}

// PaymentLinkListOptions configures pagination and filters for listing payment
// links (GET /v3/paymentLinks).
type PaymentLinkListOptions struct {
	// ListOptions holds pagination parameters.
	ListOptions
	// Active filters by active status when non-nil.
	Active *bool
	// IncludeDeleted includes soft-deleted links when true.
	IncludeDeleted *bool
	// Name filters by payment link name.
	Name string
	// ExternalReference filters by external reference.
	ExternalReference string
}

// toQuery validates pagination bounds and encodes o into URL query parameters.
func (o PaymentLinkListOptions) toQuery() (url.Values, error) {
	q, err := o.ListOptions.toQuery()
	if err != nil {
		return nil, err
	}
	if o.Active != nil {
		q.Set("active", strconv.FormatBool(*o.Active))
	}
	if o.IncludeDeleted != nil {
		q.Set("includeDeleted", strconv.FormatBool(*o.IncludeDeleted))
	}
	setIfNonEmpty(q, "name", o.Name)
	setIfNonEmpty(q, "externalReference", o.ExternalReference)
	return q, nil
}

// PaymentLinkImageFile holds stored file metadata for a [PaymentLinkImage].
type PaymentLinkImageFile struct {
	// OriginalName is the uploaded original filename.
	OriginalName string `json:"originalName"`
	// Size is the file size in bytes.
	Size int64 `json:"size"`
	// Extension is the file extension.
	Extension string `json:"extension"`
	// PreviewURL is the URL to preview the image.
	PreviewURL string `json:"previewUrl"`
	// DownloadURL is the URL to download the image.
	DownloadURL string `json:"downloadUrl"`
}

// PaymentLinkImage represents an image attached to a payment link.
type PaymentLinkImage struct {
	// ID is the unique image identifier.
	ID string `json:"id"`
	// Main reports whether this is the primary display image.
	Main bool `json:"main"`
	// Image holds stored image file metadata.
	Image *PaymentLinkImageFile `json:"image"`
}

// resourceID implements [hasResourceID].
func (i *PaymentLinkImage) resourceID() string { return i.ID }

// PaymentLinkImageUpload holds parameters for uploading an image to a payment
// link (POST /v3/paymentLinks/{id}/images).
type PaymentLinkImageUpload struct {
	// Main marks the uploaded image as primary when true.
	Main bool
	// Image is the streaming file source to upload (required).
	Image UploadFile
}

// PaymentLinksService provides operations on Asaas payment links and their
// images (/v3/paymentLinks). It is safe for concurrent use.
type PaymentLinksService struct {
	// client is the parent [Client] used to execute HTTP requests.
	client *Client
}

// Get retrieves a single [PaymentLink] by id (GET /v3/paymentLinks/{id}).
func (s *PaymentLinksService) Get(ctx context.Context, id string) (PaymentLink, *Response, error) {
	var out PaymentLink
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"paymentLinks", id},
	}, &out)
	if err != nil {
		return PaymentLink{}, resp, err
	}
	return out, resp, nil
}

// List retrieves a [Page] of [PaymentLink] resources (GET /v3/paymentLinks).
func (s *PaymentLinksService) List(ctx context.Context, opts PaymentLinkListOptions) (Page[PaymentLink], *Response, error) {
	query, err := opts.toQuery()
	if err != nil {
		return Page[PaymentLink]{}, nil, err
	}
	var out Page[PaymentLink]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"paymentLinks"},
		query:        query,
	}, &out)
	if err != nil {
		return Page[PaymentLink]{}, resp, err
	}
	return out, resp, nil
}

// All returns a lazy [iter.Seq2] iterator over all [PaymentLink] resources
// matching opts.
func (s *PaymentLinksService) All(ctx context.Context, opts PaymentLinkListOptions) iter.Seq2[PaymentLink, error] {
	return paginate(ctx, opts.ListOptions, func(ctx context.Context, pageOpts ListOptions) (Page[PaymentLink], error) {
		cur := opts
		cur.ListOptions = pageOpts
		page, _, err := s.List(ctx, cur)
		return page, err
	})
}

// Create creates a new payment link (POST /v3/paymentLinks). Create is never
// retried automatically.
func (s *PaymentLinksService) Create(ctx context.Context, in PaymentLinkCreate) (PaymentLink, *Response, error) {
	if err := in.validate(); err != nil {
		return PaymentLink{}, nil, err
	}
	var out PaymentLink
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"paymentLinks"},
		body:         in,
	}, &out)
	if err != nil {
		return PaymentLink{}, resp, err
	}
	return out, resp, nil
}

// Update modifies an existing payment link (PUT /v3/paymentLinks/{id}). It is
// never retried automatically.
func (s *PaymentLinksService) Update(ctx context.Context, id string, in PaymentLinkUpdate) (PaymentLink, *Response, error) {
	var out PaymentLink
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"paymentLinks", id},
		body:         in,
	}, &out)
	if err != nil {
		return PaymentLink{}, resp, err
	}
	return out, resp, nil
}

// Delete removes a payment link (DELETE /v3/paymentLinks/{id}). It is never
// retried automatically.
func (s *PaymentLinksService) Delete(ctx context.Context, id string) (PaymentLinkDeleteResult, *Response, error) {
	var out PaymentLinkDeleteResult
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"paymentLinks", id},
	}, &out)
	if err != nil {
		return PaymentLinkDeleteResult{}, resp, err
	}
	return out, resp, nil
}

// Restore restores a removed payment link (POST /v3/paymentLinks/{id}/restore).
// It is never retried automatically.
func (s *PaymentLinksService) Restore(ctx context.Context, id string) (PaymentLink, *Response, error) {
	var out PaymentLink
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"paymentLinks", id, "restore"},
		body:         struct{}{},
	}, &out)
	if err != nil {
		return PaymentLink{}, resp, err
	}
	return out, resp, nil
}

// ListImages retrieves all images attached to payment link id
// (GET /v3/paymentLinks/{id}/images).
func (s *PaymentLinksService) ListImages(ctx context.Context, id string) (Page[PaymentLinkImage], *Response, error) {
	var out Page[PaymentLinkImage]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"paymentLinks", id, "images"},
	}, &out)
	if err != nil {
		return Page[PaymentLinkImage]{}, resp, err
	}
	return out, resp, nil
}

// UploadImage streams an image file as multipart/form-data and attaches it to
// payment link id (POST /v3/paymentLinks/{id}/images). It is never retried
// automatically.
func (s *PaymentLinksService) UploadImage(ctx context.Context, id string, in PaymentLinkImageUpload) (PaymentLinkImage, *Response, error) {
	file := in.Image
	file.FieldName = "image"
	form := uploadForm{
		fields: []uploadField{
			{name: "main", value: strconv.FormatBool(in.Main)},
		},
		files: []UploadFile{file},
	}
	var out PaymentLinkImage
	resp, err := s.client.doMultipart(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"paymentLinks", id, "images"},
	}, form, &out)
	if err != nil {
		return PaymentLinkImage{}, resp, err
	}
	return out, resp, nil
}

// GetImage retrieves a single image attached to a payment link
// (GET /v3/paymentLinks/{paymentLinkId}/images/{imageId}).
func (s *PaymentLinksService) GetImage(ctx context.Context, paymentLinkID, imageID string) (PaymentLinkImage, *Response, error) {
	var out PaymentLinkImage
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"paymentLinks", paymentLinkID, "images", imageID},
	}, &out)
	if err != nil {
		return PaymentLinkImage{}, resp, err
	}
	return out, resp, nil
}

// DeleteImage removes an image from a payment link
// (DELETE /v3/paymentLinks/{paymentLinkId}/images/{imageId}). It is never
// retried automatically.
func (s *PaymentLinksService) DeleteImage(ctx context.Context, paymentLinkID, imageID string) (PaymentLinkDeleteResult, *Response, error) {
	var out PaymentLinkDeleteResult
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"paymentLinks", paymentLinkID, "images", imageID},
	}, &out)
	if err != nil {
		return PaymentLinkDeleteResult{}, resp, err
	}
	return out, resp, nil
}

// SetMainImage marks imageID as the primary image of paymentLinkID
// (PUT /v3/paymentLinks/{paymentLinkId}/images/{imageId}/setAsMain). It is
// never retried automatically.
func (s *PaymentLinksService) SetMainImage(ctx context.Context, paymentLinkID, imageID string) (PaymentLinkImage, *Response, error) {
	var out PaymentLinkImage
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"paymentLinks", paymentLinkID, "images", imageID, "setAsMain"},
		body:         struct{}{},
	}, &out)
	if err != nil {
		return PaymentLinkImage{}, resp, err
	}
	return out, resp, nil
}
