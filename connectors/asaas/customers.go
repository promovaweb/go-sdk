package asaas

import (
	"context"
	"errors"
	"iter"
	"net/http"
	"net/url"
	"strings"
)

// PersonType identifies whether an Asaas customer is an individual or a
// company. It is a typed string so new values returned by the API decode
// without error.
type PersonType string

// Known [PersonType] values returned by the Asaas API.
const (
	// PersonTypeIndividual represents a Brazilian individual (CPF).
	PersonTypeIndividual PersonType = "FISICA"
	// PersonTypeCompany represents a Brazilian legal entity (CNPJ).
	PersonTypeCompany PersonType = "JURIDICA"
)

// NotificationEvent identifies the billing event that triggers a customer
// notification. It is a typed string so new values returned by the API decode
// without error.
type NotificationEvent string

// Known [NotificationEvent] values returned by the Asaas API.
const (
	// NotificationEventPaymentCreated fires when a new charge is created.
	NotificationEventPaymentCreated NotificationEvent = "PAYMENT_CREATED"
	// NotificationEventPaymentUpdated fires when a charge is updated.
	NotificationEventPaymentUpdated NotificationEvent = "PAYMENT_UPDATED"
	// NotificationEventPaymentReceived fires when a charge is paid.
	NotificationEventPaymentReceived NotificationEvent = "PAYMENT_RECEIVED"
	// NotificationEventPaymentOverdue fires when a charge becomes overdue.
	NotificationEventPaymentOverdue NotificationEvent = "PAYMENT_OVERDUE"
	// NotificationEventPaymentDueDateWarning fires before a charge due date.
	NotificationEventPaymentDueDateWarning NotificationEvent = "PAYMENT_DUEDATE_WARNING"
	// NotificationEventSendLinhaDigitavel sends the boleto digitable line.
	NotificationEventSendLinhaDigitavel NotificationEvent = "SEND_LINHA_DIGITAVEL"
)

// Customer represents an Asaas customer resource returned by the API.
type Customer struct {
	// Object is the Asaas resource type ("customer").
	Object string `json:"object"`
	// ID is the unique Asaas identifier for the customer (e.g. "cus_000005401844").
	ID string `json:"id"`
	// DateCreated is the calendar date when the customer was created (YYYY-MM-DD).
	DateCreated Date `json:"dateCreated"`
	// Name is the customer's full or legal name.
	Name string `json:"name"`
	// Email is the customer's primary email address.
	Email string `json:"email"`
	// Phone is the customer's landline phone number.
	Phone string `json:"phone"`
	// MobilePhone is the customer's mobile phone number.
	MobilePhone string `json:"mobilePhone"`
	// Address is the street address of the customer.
	Address string `json:"address"`
	// AddressNumber is the street number of the customer's address.
	AddressNumber string `json:"addressNumber"`
	// Complement is the optional address complement.
	Complement string `json:"complement"`
	// Province is the neighborhood or district of the customer's address.
	Province string `json:"province"`
	// PostalCode is the postal code (CEP) of the customer's address.
	PostalCode string `json:"postalCode"`
	// CPFCNPJ is the customer's CPF or CNPJ document number.
	CPFCNPJ string `json:"cpfCnpj"`
	// PersonType indicates whether the customer is an individual or company.
	PersonType PersonType `json:"personType"`
	// Deleted reports whether the customer has been soft-deleted.
	Deleted bool `json:"deleted"`
	// AdditionalEmails holds extra notification emails separated by commas.
	AdditionalEmails string `json:"additionalEmails"`
	// ExternalReference is the caller's external identifier for the customer.
	ExternalReference string `json:"externalReference"`
	// NotificationDisabled reports whether billing notifications are disabled.
	NotificationDisabled bool `json:"notificationDisabled"`
	// Observations holds free-form notes about the customer.
	Observations string `json:"observations"`
	// ForeignCustomer reports whether the payer is located outside Brazil.
	ForeignCustomer bool `json:"foreignCustomer"`
	// City is the Asaas internal numeric city identifier.
	City int `json:"city"`
	// CityName is the city name of the customer's address.
	CityName string `json:"cityName"`
	// State is the two-letter state abbreviation (UF).
	State string `json:"state"`
	// Country is the country name of the customer.
	Country string `json:"country"`
}

// resourceID implements [hasResourceID] so 2xx responses missing an id return
// [*ResponseDecodeError].
func (c *Customer) resourceID() string { return c.ID }

// CustomerCreate holds the parameters for creating a new [Customer].
// Optional fields use pointers so callers can distinguish an omitted field
// (nil) from an explicit zero or empty value (e.g. new(false) or new("")).
type CustomerCreate struct {
	// Name is the customer's full or legal name (required).
	Name string `json:"name"`
	// CPFCNPJ is the customer's CPF or CNPJ document number (required).
	CPFCNPJ string `json:"cpfCnpj"`
	// Email is the customer's primary email address.
	Email *string `json:"email,omitempty"`
	// Phone is the customer's landline phone number.
	Phone *string `json:"phone,omitempty"`
	// MobilePhone is the customer's mobile phone number.
	MobilePhone *string `json:"mobilePhone,omitempty"`
	// Address is the street address of the customer.
	Address *string `json:"address,omitempty"`
	// AddressNumber is the street number of the customer's address.
	AddressNumber *string `json:"addressNumber,omitempty"`
	// Complement is the address complement (up to 255 characters).
	Complement *string `json:"complement,omitempty"`
	// Province is the neighborhood or district of the customer's address.
	Province *string `json:"province,omitempty"`
	// PostalCode is the postal code (CEP) of the customer's address.
	PostalCode *string `json:"postalCode,omitempty"`
	// ExternalReference is the caller's external identifier for the customer.
	ExternalReference *string `json:"externalReference,omitempty"`
	// NotificationDisabled disables billing notifications when set to true.
	NotificationDisabled *bool `json:"notificationDisabled,omitempty"`
	// AdditionalEmails holds extra notification emails separated by commas.
	AdditionalEmails *string `json:"additionalEmails,omitempty"`
	// MunicipalInscription is the customer's municipal tax registration.
	MunicipalInscription *string `json:"municipalInscription,omitempty"`
	// StateInscription is the customer's state tax registration.
	StateInscription *string `json:"stateInscription,omitempty"`
	// Observations holds free-form notes about the customer.
	Observations *string `json:"observations,omitempty"`
	// GroupName associates the customer with a single group by name.
	GroupName *string `json:"groupName,omitempty"`
	// GroupNames associates the customer with up to 20 groups by name.
	GroupNames []string `json:"groupNames,omitempty"`
	// Company is the company name associated with the customer.
	Company *string `json:"company,omitempty"`
	// ForeignCustomer marks the payer as located outside Brazil when true.
	ForeignCustomer *bool `json:"foreignCustomer,omitempty"`
}

// CustomerUpdate holds the fields to modify on an existing [Customer].
// Pointer fields distinguish omitted fields (nil) from explicit zero or empty
// values (e.g. new("") or new(false)).
type CustomerUpdate struct {
	// Name replaces the customer's full or legal name when non-nil.
	Name *string `json:"name,omitempty"`
	// CPFCNPJ replaces the customer's CPF or CNPJ when non-nil.
	CPFCNPJ *string `json:"cpfCnpj,omitempty"`
	// Email replaces the customer's primary email address when non-nil.
	Email *string `json:"email,omitempty"`
	// Phone replaces the customer's landline phone number when non-nil.
	Phone *string `json:"phone,omitempty"`
	// MobilePhone replaces the customer's mobile phone number when non-nil.
	MobilePhone *string `json:"mobilePhone,omitempty"`
	// Address replaces the street address when non-nil.
	Address *string `json:"address,omitempty"`
	// AddressNumber replaces the street number when non-nil.
	AddressNumber *string `json:"addressNumber,omitempty"`
	// Complement replaces the address complement when non-nil.
	Complement *string `json:"complement,omitempty"`
	// Province replaces the neighborhood or district when non-nil.
	Province *string `json:"province,omitempty"`
	// PostalCode replaces the postal code (CEP) when non-nil.
	PostalCode *string `json:"postalCode,omitempty"`
	// ExternalReference replaces the caller's external identifier when non-nil.
	ExternalReference *string `json:"externalReference,omitempty"`
	// NotificationDisabled toggles billing notifications when non-nil.
	NotificationDisabled *bool `json:"notificationDisabled,omitempty"`
	// AdditionalEmails replaces comma-separated extra emails when non-nil.
	AdditionalEmails *string `json:"additionalEmails,omitempty"`
	// MunicipalInscription replaces the municipal tax registration when non-nil.
	MunicipalInscription *string `json:"municipalInscription,omitempty"`
	// StateInscription replaces the state tax registration when non-nil.
	StateInscription *string `json:"stateInscription,omitempty"`
	// Observations replaces free-form notes when non-nil.
	Observations *string `json:"observations,omitempty"`
	// GroupName replaces the single group association when non-nil.
	GroupName *string `json:"groupName,omitempty"`
	// GroupNames replaces the list of group associations when non-nil.
	GroupNames []string `json:"groupNames,omitempty"`
	// Company replaces the associated company name when non-nil.
	Company *string `json:"company,omitempty"`
	// ForeignCustomer updates the foreign payer flag when non-nil.
	ForeignCustomer *bool `json:"foreignCustomer,omitempty"`
}

// CustomerDeleteResult holds the API confirmation returned when deleting a
// [Customer].
type CustomerDeleteResult struct {
	// ID is the unique identifier of the deleted customer.
	ID string `json:"id"`
	// Deleted reports whether the customer was removed.
	Deleted bool `json:"deleted"`
}

// CustomerNotification represents a notification preference configured for an
// Asaas [Customer].
type CustomerNotification struct {
	// Object is the Asaas resource type ("notification").
	Object string `json:"object"`
	// ID is the unique identifier of the notification rule.
	ID string `json:"id"`
	// Customer is the identifier of the owning customer.
	Customer string `json:"customer"`
	// Enabled reports whether this notification rule is active.
	Enabled bool `json:"enabled"`
	// EmailEnabledForProvider reports whether provider email is enabled.
	EmailEnabledForProvider bool `json:"emailEnabledForProvider"`
	// SMSEnabledForProvider reports whether provider SMS is enabled.
	SMSEnabledForProvider bool `json:"smsEnabledForProvider"`
	// EmailEnabledForCustomer reports whether customer email is enabled.
	EmailEnabledForCustomer bool `json:"emailEnabledForCustomer"`
	// SMSEnabledForCustomer reports whether customer SMS is enabled.
	SMSEnabledForCustomer bool `json:"smsEnabledForCustomer"`
	// PhoneCallEnabledForCustomer reports whether customer voice call is enabled.
	PhoneCallEnabledForCustomer bool `json:"phoneCallEnabledForCustomer"`
	// WhatsAppEnabledForCustomer reports whether customer WhatsApp is enabled.
	WhatsAppEnabledForCustomer bool `json:"whatsappEnabledForCustomer"`
	// Event is the billing event that triggers this notification.
	Event NotificationEvent `json:"event"`
	// ScheduleOffset is the number of days relative to the due date for
	// scheduled events (0, 1, 5, 7, 10, 15, or 30).
	ScheduleOffset int `json:"scheduleOffset"`
	// Deleted reports whether this notification rule was removed.
	Deleted bool `json:"deleted"`
}

// CustomerListOptions configures pagination and filters for listing customers.
type CustomerListOptions struct {
	// ListOptions holds pagination parameters (Limit, Offset, MaxPages).
	ListOptions
	// Name filters customers by name.
	Name string
	// Email filters customers by email address.
	Email string
	// CPFCNPJ filters customers by CPF or CNPJ.
	CPFCNPJ string
	// GroupName filters customers belonging to the named group.
	GroupName string
	// ExternalReference filters customers by external system identifier.
	ExternalReference string
}

// toQuery validates pagination bounds and encodes o into URL query parameters.
func (o CustomerListOptions) toQuery() (url.Values, error) {
	q, err := o.ListOptions.toQuery()
	if err != nil {
		return nil, err
	}
	if o.Name != "" {
		q.Set("name", o.Name)
	}
	if o.Email != "" {
		q.Set("email", o.Email)
	}
	if o.CPFCNPJ != "" {
		q.Set("cpfCnpj", o.CPFCNPJ)
	}
	if o.GroupName != "" {
		q.Set("groupName", o.GroupName)
	}
	if o.ExternalReference != "" {
		q.Set("externalReference", o.ExternalReference)
	}
	return q, nil
}

// CustomersService provides methods for managing Asaas customers. It is safe
// for concurrent use.
type CustomersService struct {
	// client is the parent [Client] used to execute HTTP requests.
	client *Client
}

// Get retrieves a single [Customer] by id (GET /v3/customers/{id}).
func (s *CustomersService) Get(ctx context.Context, id string) (Customer, *Response, error) {
	var out Customer
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"customers", id},
	}, &out)
	if err != nil {
		return Customer{}, resp, err
	}
	return out, resp, nil
}

// List retrieves a single [Page] of [Customer] resources matching opts
// (GET /v3/customers).
func (s *CustomersService) List(ctx context.Context, opts CustomerListOptions) (Page[Customer], *Response, error) {
	query, err := opts.toQuery()
	if err != nil {
		return Page[Customer]{}, nil, err
	}
	var out Page[Customer]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"customers"},
		query:        query,
	}, &out)
	if err != nil {
		return Page[Customer]{}, resp, err
	}
	return out, resp, nil
}

// All returns a lazy [iter.Seq2] iterator over all [Customer] resources
// matching opts.
func (s *CustomersService) All(ctx context.Context, opts CustomerListOptions) iter.Seq2[Customer, error] {
	return paginate(ctx, opts.ListOptions, func(ctx context.Context, pageOpts ListOptions) (Page[Customer], error) {
		cur := opts
		cur.ListOptions = pageOpts
		page, _, err := s.List(ctx, cur)
		return page, err
	})
}

// Create registers a new [Customer] (POST /v3/customers). Because the Asaas API
// allows duplicate customers and has no idempotency key, Create is never
// retried automatically on network or 5xx errors.
func (s *CustomersService) Create(ctx context.Context, in CustomerCreate) (Customer, *Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return Customer{}, nil, errors.New("asaas: customer create requires name")
	}
	if strings.TrimSpace(in.CPFCNPJ) == "" {
		return Customer{}, nil, errors.New("asaas: customer create requires cpfCnpj")
	}
	var out Customer
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"customers"},
		body:         in,
	}, &out)
	if err != nil {
		return Customer{}, resp, err
	}
	return out, resp, nil
}

// Update modifies an existing [Customer] by id (PUT /v3/customers/{id}).
// Update is never retried automatically.
func (s *CustomersService) Update(ctx context.Context, id string, in CustomerUpdate) (Customer, *Response, error) {
	var out Customer
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"customers", id},
		body:         in,
	}, &out)
	if err != nil {
		return Customer{}, resp, err
	}
	return out, resp, nil
}

// Delete removes an existing [Customer] by id (DELETE /v3/customers/{id}).
// Delete is never retried automatically.
func (s *CustomersService) Delete(ctx context.Context, id string) (CustomerDeleteResult, *Response, error) {
	var out CustomerDeleteResult
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"customers", id},
	}, &out)
	if err != nil {
		return CustomerDeleteResult{}, resp, err
	}
	return out, resp, nil
}

// Restore restores a previously removed [Customer] by id
// (POST /v3/customers/{id}/restore). Restore is never retried automatically.
func (s *CustomersService) Restore(ctx context.Context, id string) (Customer, *Response, error) {
	var out Customer
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"customers", id, "restore"},
		body:         struct{}{},
	}, &out)
	if err != nil {
		return Customer{}, resp, err
	}
	return out, resp, nil
}

// ListNotifications retrieves a single [Page] of [CustomerNotification] rules
// configured for customer id (GET /v3/customers/{id}/notifications).
func (s *CustomersService) ListNotifications(ctx context.Context, id string, opts ListOptions) (Page[CustomerNotification], *Response, error) {
	query, err := opts.toQuery()
	if err != nil {
		return Page[CustomerNotification]{}, nil, err
	}
	var out Page[CustomerNotification]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"customers", id, "notifications"},
		query:        query,
	}, &out)
	if err != nil {
		return Page[CustomerNotification]{}, resp, err
	}
	return out, resp, nil
}

// AllNotifications returns a lazy [iter.Seq2] iterator over all
// [CustomerNotification] rules configured for customer id.
func (s *CustomersService) AllNotifications(ctx context.Context, id string, opts ListOptions) iter.Seq2[CustomerNotification, error] {
	return paginate(ctx, opts, func(ctx context.Context, pageOpts ListOptions) (Page[CustomerNotification], error) {
		page, _, err := s.ListNotifications(ctx, id, pageOpts)
		return page, err
	})
}
