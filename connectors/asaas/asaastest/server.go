package asaastest

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/connectors/asaas"
)

// RecordedRequest stores a snapshot of an HTTP request received by [Server].
type RecordedRequest struct {
	// Method is the HTTP method sent by the client.
	Method string
	// Path is the request URL path.
	Path string
	// RawQuery is the encoded query string sent by the client.
	RawQuery string
	// Header is a cloned copy of the incoming HTTP headers.
	Header http.Header
	// Body is a copy of the raw request body bytes.
	Body []byte
}

// Option configures a fake [Server] constructed by [NewServer].
type Option func(*Server)

// WithCustomers seeds the fake server's in-memory customer store with initial
// records.
func WithCustomers(customers ...asaas.Customer) Option {
	return func(s *Server) {
		for _, c := range customers {
			if c.Object == "" {
				c.Object = "customer"
			}
			s.customers[c.ID] = c
		}
	}
}

// WithNotifications seeds the fake server's in-memory customer notification
// store for customerID.
func WithNotifications(customerID string, notifications ...asaas.CustomerNotification) Option {
	return func(s *Server) {
		copied := make([]asaas.CustomerNotification, len(notifications))
		copy(copied, notifications)
		s.notifications[customerID] = copied
	}
}

// WithPayments seeds the fake server's in-memory payment store with initial
// records.
func WithPayments(payments ...asaas.Payment) Option {
	return func(s *Server) {
		for _, p := range payments {
			if p.Object == "" {
				p.Object = "payment"
			}
			s.payments[p.ID] = p
		}
	}
}

// WithSubscriptions seeds the fake server's in-memory subscription store.
func WithSubscriptions(subs ...asaas.Subscription) Option {
	return func(s *Server) {
		for _, sub := range subs {
			if sub.Object == "" {
				sub.Object = "subscription"
			}
			s.subscriptions[sub.ID] = sub
		}
	}
}

// WithTransfers seeds the fake server's in-memory transfer store.
func WithTransfers(transfers ...asaas.Transfer) Option {
	return func(s *Server) {
		for _, tr := range transfers {
			if tr.Object == "" {
				tr.Object = "transfer"
			}
			s.transfers[tr.ID] = tr
		}
	}
}

// WithAPIKey configures the fake server to require the given access_token
// header on every request, returning 401 Unauthorized when missing or wrong.
func WithAPIKey(key string) Option {
	return func(s *Server) {
		s.apiKey = key
	}
}

// WithRateLimit configures default RateLimit-* headers emitted on every
// response served by [Server].
func WithRateLimit(rl asaas.RateLimit) Option {
	return func(s *Server) {
		rl.Present = true
		s.rateLimit = rl
	}
}

// WriteRateLimitHeaders writes RateLimit-Limit, RateLimit-Remaining, and
// RateLimit-Reset (in seconds) onto w.Header().
func WriteRateLimitHeaders(w http.ResponseWriter, rl asaas.RateLimit) {
	if rl.Limit > 0 {
		w.Header().Set("RateLimit-Limit", strconv.Itoa(rl.Limit))
	}
	if rl.Remaining >= 0 {
		w.Header().Set("RateLimit-Remaining", strconv.Itoa(rl.Remaining))
	}
	if rl.Reset > 0 {
		w.Header().Set("RateLimit-Reset", strconv.FormatInt(int64(rl.Reset/time.Second), 10))
	}
}

// WriteErrors writes a JSON multi-error response payload in the Asaas
// {"errors":[...]} format with statusCode.
func WriteErrors(w http.ResponseWriter, statusCode int, items ...asaas.ErrorItem) {
	type wireItem struct {
		// Code is the error code.
		Code string `json:"code,omitempty"`
		// Description is the error description.
		Description string `json:"description,omitempty"`
		// Field is the optional input field associated with the error.
		Field string `json:"field,omitempty"`
	}
	wire := make([]wireItem, len(items))
	for i, it := range items {
		wire[i] = wireItem{Code: it.Code, Description: it.Description, Field: it.Field}
	}
	writeJSON(w, statusCode, map[string]any{"errors": wire})
}

// Server is an in-memory fake Asaas API server backed by [httptest.Server].
// It is safe for concurrent use and automatically closes via t.Cleanup.
type Server struct {
	// httpServer is the underlying local httptest HTTP server.
	httpServer *httptest.Server
	// mu guards customers, notifications, nextID, requests, and custom handlers.
	mu sync.Mutex
	// apiKey is an optional expected access_token header value.
	apiKey string
	// rateLimit holds optional default RateLimit-* headers emitted on responses.
	rateLimit asaas.RateLimit
	// customers holds the in-memory customer records keyed by ID.
	customers map[string]asaas.Customer
	// payments holds the in-memory payment records keyed by ID.
	payments map[string]asaas.Payment
	// subscriptions holds the in-memory subscription records keyed by ID.
	subscriptions map[string]asaas.Subscription
	// transfers holds the in-memory transfer records keyed by ID.
	transfers map[string]asaas.Transfer
	// notifications holds in-memory notification rules keyed by customer ID.
	notifications map[string][]asaas.CustomerNotification
	// nextID generates unique resource IDs for Create requests.
	nextID int
	// requests records every incoming request in arrival order.
	requests []RecordedRequest
	// customMux routes custom handlers registered via [Server.Handle].
	customMux *http.ServeMux
	// hasCustom reports whether at least one custom handler was registered.
	hasCustom bool
}

// NewServer starts a local fake Asaas API server at /v3 and registers
// t.Cleanup to shut it down when the test finishes.
func NewServer(t testing.TB, opts ...Option) *Server {
	t.Helper()
	s := &Server{
		customers:     make(map[string]asaas.Customer),
		payments:      make(map[string]asaas.Payment),
		subscriptions: make(map[string]asaas.Subscription),
		transfers:     make(map[string]asaas.Transfer),
		notifications: make(map[string][]asaas.CustomerNotification),
		customMux:     http.NewServeMux(),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	s.httpServer = httptest.NewServer(http.HandlerFunc(s.serveHTTP))
	t.Cleanup(s.httpServer.Close)
	return s
}

// URL returns the base URL of the fake server including the /v3 prefix.
func (s *Server) URL() string {
	return s.httpServer.URL + "/v3"
}

// Client constructs an [*asaas.Client] pointed at this fake server with
// retries disabled by default so tests stay fast and deterministic. Callers
// may override any option via opts.
func (s *Server) Client(opts ...asaas.Option) (*asaas.Client, error) {
	baseOpts := []asaas.Option{
		asaas.WithBaseURL(s.URL()),
		asaas.WithRetry(asaas.NoRetry()),
	}
	if s.apiKey != "" {
		baseOpts = append(baseOpts, asaas.WithAuth(asaas.APIKeyAuth(asaas.NewSecret(s.apiKey))))
	}
	baseOpts = append(baseOpts, opts...)
	return asaas.NewClient(baseOpts...)
}

// Handle registers a custom [http.Handler] for pattern on the fake server,
// taking precedence over the default in-memory routes.
func (s *Server) Handle(pattern string, handler http.Handler) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.customMux.Handle(pattern, handler)
	s.hasCustom = true
}

// Requests returns a deep copy of all requests received by the fake server so
// far.
func (s *Server) Requests() []RecordedRequest {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]RecordedRequest, len(s.requests))
	for i, r := range s.requests {
		bodyCopy := make([]byte, len(r.Body))
		copy(bodyCopy, r.Body)
		out[i] = RecordedRequest{
			Method:   r.Method,
			Path:     r.Path,
			RawQuery: r.RawQuery,
			Header:   r.Header.Clone(),
			Body:     bodyCopy,
		}
	}
	return out
}

// serveHTTP records the incoming request, enforces optional API key checks,
// and dispatches to custom handlers or built-in Asaas routes.
func (s *Server) serveHTTP(w http.ResponseWriter, r *http.Request) {
	bodyBytes, _ := io.ReadAll(r.Body)
	r.Body = io.NopCloser(strings.NewReader(string(bodyBytes)))

	s.mu.Lock()
	s.requests = append(s.requests, RecordedRequest{
		Method:   r.Method,
		Path:     r.URL.Path,
		RawQuery: r.URL.RawQuery,
		Header:   r.Header.Clone(),
		Body:     bodyBytes,
	})
	hasCustom := s.hasCustom
	apiKey := s.apiKey
	rl := s.rateLimit
	s.mu.Unlock()

	if rl.Present {
		WriteRateLimitHeaders(w, rl)
	}

	if hasCustom {
		h, pattern := s.customMux.Handler(r)
		if pattern != "" {
			h.ServeHTTP(w, r)
			return
		}
	}

	if apiKey != "" && r.Header.Get(asaas.AccessTokenHeader) != apiKey {
		writeAsaasError(w, http.StatusUnauthorized, "invalid_access_token", "A chave de API fornecida é inválida")
		return
	}

	if r.Method == http.MethodGet && len(bodyBytes) > 0 {
		writeAsaasError(w, http.StatusForbidden, "forbidden", "GET requests must not include a body")
		return
	}

	path := strings.TrimPrefix(r.URL.Path, "/v3")
	switch {
	case path == "/customers":
		s.handleCustomersCollection(w, r, bodyBytes)
	case strings.HasPrefix(path, "/customers/"):
		s.handleCustomerItem(w, r, strings.TrimPrefix(path, "/customers/"), bodyBytes)
	case path == "/payments" || path == "/payments/":
		s.handlePaymentsCollection(w, r, bodyBytes)
	case strings.HasPrefix(path, "/payments/"):
		s.handlePaymentItem(w, r, strings.TrimPrefix(path, "/payments/"), bodyBytes)
	case path == "/subscriptions" || path == "/subscriptions/":
		s.handleSubscriptionsCollection(w, r, bodyBytes)
	case strings.HasPrefix(path, "/subscriptions/"):
		s.handleSubscriptionItem(w, r, strings.TrimPrefix(path, "/subscriptions/"), bodyBytes)
	case path == "/transfers" || path == "/transfers/":
		s.handleTransfersCollection(w, r, bodyBytes)
	case strings.HasPrefix(path, "/transfers/"):
		s.handleTransferItem(w, r, strings.TrimPrefix(path, "/transfers/"))
	default:
		writeAsaasError(w, http.StatusNotFound, "not_found", "resource not found")
	}
}

// handleCustomersCollection serves GET /v3/customers and POST /v3/customers.
func (s *Server) handleCustomersCollection(w http.ResponseWriter, r *http.Request, body []byte) {
	switch r.Method {
	case http.MethodGet:
		s.handleListCustomers(w, r.URL.Query())
	case http.MethodPost:
		s.handleCreateCustomer(w, body)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

// handleListCustomers serves GET /v3/customers with offset/limit pagination
// and filters.
func (s *Server) handleListCustomers(w http.ResponseWriter, q url.Values) {
	limit := 10
	if raw := q.Get("limit"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 || n > asaas.MaxListLimit {
			writeAsaasError(w, http.StatusBadRequest, "invalid_limit", "limit must be between 1 and 100")
			return
		}
		limit = n
	}
	offset := 0
	if raw := q.Get("offset"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 0 {
			writeAsaasError(w, http.StatusBadRequest, "invalid_offset", "offset must be non-negative")
			return
		}
		offset = n
	}

	s.mu.Lock()
	ids := make([]string, 0, len(s.customers))
	for id := range s.customers {
		ids = append(ids, id)
	}
	sort.Strings(ids)

	filtered := make([]asaas.Customer, 0, len(ids))
	for _, id := range ids {
		c := s.customers[id]
		if c.Deleted {
			continue
		}
		if name := q.Get("name"); name != "" && !strings.Contains(strings.ToLower(c.Name), strings.ToLower(name)) {
			continue
		}
		if email := q.Get("email"); email != "" && c.Email != email {
			continue
		}
		if cpf := q.Get("cpfCnpj"); cpf != "" && c.CPFCNPJ != cpf {
			continue
		}
		if ref := q.Get("externalReference"); ref != "" && c.ExternalReference != ref {
			continue
		}
		filtered = append(filtered, c)
	}
	s.mu.Unlock()

	total := len(filtered)
	start := min(offset, total)
	end := min(start+limit, total)
	page := asaas.Page[asaas.Customer]{
		Object:     "list",
		HasMore:    end < total,
		TotalCount: total,
		Limit:      limit,
		Offset:     offset,
		Data:       filtered[start:end],
	}
	writeJSON(w, http.StatusOK, page)
}

// handleCreateCustomer serves POST /v3/customers.
func (s *Server) handleCreateCustomer(w http.ResponseWriter, body []byte) {
	var in asaas.CustomerCreate
	if err := json.Unmarshal(body, &in); err != nil {
		writeAsaasError(w, http.StatusBadRequest, "invalid_json", "invalid JSON payload")
		return
	}
	if strings.TrimSpace(in.Name) == "" {
		writeAsaasError(w, http.StatusBadRequest, "invalid_name", "O campo name deve ser informado")
		return
	}
	if strings.TrimSpace(in.CPFCNPJ) == "" {
		writeAsaasError(w, http.StatusBadRequest, "invalid_cpfCnpj", "O campo cpfCnpj deve ser informado")
		return
	}

	s.mu.Lock()
	var id string
	for {
		s.nextID++
		id = fmt.Sprintf("cus_%012d", s.nextID)
		if _, exists := s.customers[id]; !exists {
			break
		}
	}
	personType := asaas.PersonTypeIndividual
	if len(in.CPFCNPJ) > 11 {
		personType = asaas.PersonTypeCompany
	}
	c := asaas.Customer{
		Object:      "customer",
		ID:          id,
		DateCreated: asaas.DateFromTime(time.Now().UTC()),
		Name:        in.Name,
		CPFCNPJ:     in.CPFCNPJ,
		PersonType:  personType,
	}
	applyCreateOptionalFields(&c, in)
	s.customers[id] = c
	s.mu.Unlock()

	writeJSON(w, http.StatusOK, c)
}

// handleCustomerItem serves routes beneath /v3/customers/{id}.
func (s *Server) handleCustomerItem(w http.ResponseWriter, r *http.Request, rest string, body []byte) {
	switch {
	case strings.HasSuffix(rest, "/restore"):
		id := strings.TrimSuffix(rest, "/restore")
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		s.handleRestoreCustomer(w, id)
	case strings.HasSuffix(rest, "/notifications"):
		id := strings.TrimSuffix(rest, "/notifications")
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		s.handleListNotifications(w, id, r.URL.Query())
	default:
		id := rest
		switch r.Method {
		case http.MethodGet:
			s.handleGetCustomer(w, id)
		case http.MethodPut:
			s.handleUpdateCustomer(w, id, body)
		case http.MethodDelete:
			s.handleDeleteCustomer(w, id)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	}
}

// handleGetCustomer serves GET /v3/customers/{id}.
func (s *Server) handleGetCustomer(w http.ResponseWriter, id string) {
	s.mu.Lock()
	c, ok := s.customers[id]
	s.mu.Unlock()
	if !ok {
		writeAsaasError(w, http.StatusNotFound, "not_found", "customer not found")
		return
	}
	writeJSON(w, http.StatusOK, c)
}

// handleUpdateCustomer serves PUT /v3/customers/{id}.
func (s *Server) handleUpdateCustomer(w http.ResponseWriter, id string, body []byte) {
	var in asaas.CustomerUpdate
	if err := json.Unmarshal(body, &in); err != nil {
		writeAsaasError(w, http.StatusBadRequest, "invalid_json", "invalid JSON payload")
		return
	}

	s.mu.Lock()
	c, ok := s.customers[id]
	if !ok {
		s.mu.Unlock()
		writeAsaasError(w, http.StatusNotFound, "not_found", "customer not found")
		return
	}
	applyUpdateFields(&c, in)
	s.customers[id] = c
	s.mu.Unlock()

	writeJSON(w, http.StatusOK, c)
}

// handleDeleteCustomer serves DELETE /v3/customers/{id}.
func (s *Server) handleDeleteCustomer(w http.ResponseWriter, id string) {
	s.mu.Lock()
	c, ok := s.customers[id]
	if !ok {
		s.mu.Unlock()
		writeAsaasError(w, http.StatusNotFound, "not_found", "customer not found")
		return
	}
	c.Deleted = true
	s.customers[id] = c
	s.mu.Unlock()

	writeJSON(w, http.StatusOK, asaas.CustomerDeleteResult{ID: id, Deleted: true})
}

// handleRestoreCustomer serves POST /v3/customers/{id}/restore.
func (s *Server) handleRestoreCustomer(w http.ResponseWriter, id string) {
	s.mu.Lock()
	c, ok := s.customers[id]
	if !ok {
		s.mu.Unlock()
		writeAsaasError(w, http.StatusNotFound, "not_found", "customer not found")
		return
	}
	c.Deleted = false
	s.customers[id] = c
	s.mu.Unlock()

	writeJSON(w, http.StatusOK, c)
}

// handleListNotifications serves GET /v3/customers/{id}/notifications.
func (s *Server) handleListNotifications(w http.ResponseWriter, id string, q url.Values) {
	limit, offset, ok := parsePaginationParams(w, q)
	if !ok {
		return
	}

	s.mu.Lock()
	if _, ok := s.customers[id]; !ok {
		s.mu.Unlock()
		writeAsaasError(w, http.StatusNotFound, "not_found", "customer not found")
		return
	}
	list := s.notifications[id]
	s.mu.Unlock()

	total := len(list)
	start := min(offset, total)
	end := min(start+limit, total)
	page := asaas.Page[asaas.CustomerNotification]{
		Object:     "list",
		HasMore:    end < total,
		TotalCount: total,
		Limit:      limit,
		Offset:     offset,
		Data:       list[start:end],
	}
	writeJSON(w, http.StatusOK, page)
}

// applyCreateOptionalFields copies non-nil optional fields from in onto c.
func applyCreateOptionalFields(c *asaas.Customer, in asaas.CustomerCreate) {
	if in.Email != nil {
		c.Email = *in.Email
	}
	if in.Phone != nil {
		c.Phone = *in.Phone
	}
	if in.MobilePhone != nil {
		c.MobilePhone = *in.MobilePhone
	}
	if in.Address != nil {
		c.Address = *in.Address
	}
	if in.AddressNumber != nil {
		c.AddressNumber = *in.AddressNumber
	}
	if in.Complement != nil {
		c.Complement = *in.Complement
	}
	if in.Province != nil {
		c.Province = *in.Province
	}
	if in.PostalCode != nil {
		c.PostalCode = *in.PostalCode
	}
	if in.ExternalReference != nil {
		c.ExternalReference = *in.ExternalReference
	}
	if in.NotificationDisabled != nil {
		c.NotificationDisabled = *in.NotificationDisabled
	}
	if in.AdditionalEmails != nil {
		c.AdditionalEmails = *in.AdditionalEmails
	}
	if in.Observations != nil {
		c.Observations = *in.Observations
	}
	if in.ForeignCustomer != nil {
		c.ForeignCustomer = *in.ForeignCustomer
	}
}

// applyUpdateFields copies non-nil fields from in onto c.
func applyUpdateFields(c *asaas.Customer, in asaas.CustomerUpdate) {
	if in.Name != nil {
		c.Name = *in.Name
	}
	if in.CPFCNPJ != nil {
		c.CPFCNPJ = *in.CPFCNPJ
	}
	if in.Email != nil {
		c.Email = *in.Email
	}
	if in.Phone != nil {
		c.Phone = *in.Phone
	}
	if in.MobilePhone != nil {
		c.MobilePhone = *in.MobilePhone
	}
	if in.Address != nil {
		c.Address = *in.Address
	}
	if in.AddressNumber != nil {
		c.AddressNumber = *in.AddressNumber
	}
	if in.Complement != nil {
		c.Complement = *in.Complement
	}
	if in.Province != nil {
		c.Province = *in.Province
	}
	if in.PostalCode != nil {
		c.PostalCode = *in.PostalCode
	}
	if in.ExternalReference != nil {
		c.ExternalReference = *in.ExternalReference
	}
	if in.NotificationDisabled != nil {
		c.NotificationDisabled = *in.NotificationDisabled
	}
	if in.AdditionalEmails != nil {
		c.AdditionalEmails = *in.AdditionalEmails
	}
	if in.Observations != nil {
		c.Observations = *in.Observations
	}
	if in.ForeignCustomer != nil {
		c.ForeignCustomer = *in.ForeignCustomer
	}
}

// writeJSON encodes v as JSON with statusCode.
func writeJSON(w http.ResponseWriter, statusCode int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(v)
}

// writeAsaasError writes a standard Asaas errors[] JSON response.
func writeAsaasError(w http.ResponseWriter, statusCode int, code, description string) {
	writeJSON(w, statusCode, map[string]any{
		"errors": []map[string]string{
			{"code": code, "description": description},
		},
	})
}

// handlePaymentsCollection serves GET /v3/payments and POST /v3/payments.
func (s *Server) handlePaymentsCollection(w http.ResponseWriter, r *http.Request, body []byte) {
	switch r.Method {
	case http.MethodGet:
		s.handleListPayments(w, r.URL.Query())
	case http.MethodPost:
		s.handleCreatePayment(w, body)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

// handleListPayments serves GET /v3/payments with offset/limit pagination and
// basic filters (customer, status, billingType, externalReference).
func (s *Server) handleListPayments(w http.ResponseWriter, q url.Values) {
	limit := 10
	if raw := q.Get("limit"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 || n > asaas.MaxListLimit {
			writeAsaasError(w, http.StatusBadRequest, "invalid_limit", "limit must be between 1 and 100")
			return
		}
		limit = n
	}
	offset := 0
	if raw := q.Get("offset"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 0 {
			writeAsaasError(w, http.StatusBadRequest, "invalid_offset", "offset must be non-negative")
			return
		}
		offset = n
	}

	s.mu.Lock()
	ids := make([]string, 0, len(s.payments))
	for id := range s.payments {
		ids = append(ids, id)
	}
	sort.Strings(ids)

	filtered := make([]asaas.Payment, 0, len(ids))
	for _, id := range ids {
		p := s.payments[id]
		if p.Deleted {
			continue
		}
		if cust := q.Get("customer"); cust != "" && p.Customer != cust {
			continue
		}
		if st := q.Get("status"); st != "" && string(p.Status) != st {
			continue
		}
		if bt := q.Get("billingType"); bt != "" && string(p.BillingType) != bt {
			continue
		}
		if ref := q.Get("externalReference"); ref != "" && p.ExternalReference != ref {
			continue
		}
		filtered = append(filtered, p)
	}
	s.mu.Unlock()

	total := len(filtered)
	start := min(offset, total)
	end := min(start+limit, total)
	writeJSON(w, http.StatusOK, asaas.Page[asaas.Payment]{
		Object:     "list",
		HasMore:    end < total,
		TotalCount: total,
		Limit:      limit,
		Offset:     offset,
		Data:       filtered[start:end],
	})
}

// handleCreatePayment serves POST /v3/payments.
func (s *Server) handleCreatePayment(w http.ResponseWriter, body []byte) {
	var in asaas.PaymentCreate
	if err := json.Unmarshal(body, &in); err != nil {
		writeAsaasError(w, http.StatusBadRequest, "invalid_json", "invalid JSON payload")
		return
	}
	if strings.TrimSpace(in.Customer) == "" {
		writeAsaasError(w, http.StatusBadRequest, "invalid_customer", "O campo customer deve ser informado")
		return
	}
	if !isValidBillingType(in.BillingType) {
		writeAsaasError(w, http.StatusBadRequest, "invalid_billingType", "O campo billingType informado é inválido")
		return
	}
	if in.Value.Minor() <= 0 {
		writeAsaasError(w, http.StatusBadRequest, "invalid_value", "O campo value deve ser maior que zero")
		return
	}
	if !in.DueDate.IsValid() {
		writeAsaasError(w, http.StatusBadRequest, "invalid_dueDate", "O campo dueDate deve ser informado")
		return
	}

	s.mu.Lock()
	var id string
	for {
		s.nextID++
		id = fmt.Sprintf("pay_%012d", s.nextID)
		if _, exists := s.payments[id]; !exists {
			break
		}
	}
	netVal := in.Value
	p := asaas.Payment{
		Object:          "payment",
		ID:              id,
		DateCreated:     asaas.DateFromTime(time.Now().UTC()),
		Customer:        in.Customer,
		BillingType:     in.BillingType,
		Value:           in.Value,
		NetValue:        &netVal,
		Status:          asaas.PaymentStatusPending,
		DueDate:         in.DueDate,
		OriginalDueDate: in.DueDate,
		Discount:        in.Discount,
		Fine:            in.Fine,
		Interest:        in.Interest,
	}
	if in.Description != nil {
		p.Description = *in.Description
	}
	if in.ExternalReference != nil {
		p.ExternalReference = *in.ExternalReference
	}
	if in.PostalService != nil {
		p.PostalService = *in.PostalService
	}
	s.payments[id] = p
	s.mu.Unlock()

	writeJSON(w, http.StatusOK, p)
}

// handlePaymentItem serves routes beneath /v3/payments/{id}.
func (s *Server) handlePaymentItem(w http.ResponseWriter, r *http.Request, rest string, body []byte) {
	switch {
	case strings.HasSuffix(rest, "/receiveInCash"):
		id := strings.TrimSuffix(rest, "/receiveInCash")
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		s.handleReceivePaymentInCash(w, id, body)
	case strings.HasSuffix(rest, "/refund"):
		id := strings.TrimSuffix(rest, "/refund")
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		s.handleRefundPayment(w, id, body)
	default:
		id := rest
		switch r.Method {
		case http.MethodGet:
			s.handleGetPayment(w, id)
		case http.MethodDelete:
			s.handleDeletePayment(w, id)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	}
}

// handleGetPayment serves GET /v3/payments/{id}.
func (s *Server) handleGetPayment(w http.ResponseWriter, id string) {
	s.mu.Lock()
	p, ok := s.payments[id]
	s.mu.Unlock()
	if !ok {
		writeAsaasError(w, http.StatusNotFound, "not_found", "payment not found")
		return
	}
	writeJSON(w, http.StatusOK, p)
}

// handleDeletePayment serves DELETE /v3/payments/{id}.
func (s *Server) handleDeletePayment(w http.ResponseWriter, id string) {
	s.mu.Lock()
	p, ok := s.payments[id]
	if !ok {
		s.mu.Unlock()
		writeAsaasError(w, http.StatusNotFound, "not_found", "payment not found")
		return
	}
	p.Deleted = true
	s.payments[id] = p
	s.mu.Unlock()
	writeJSON(w, http.StatusOK, asaas.PaymentDeleteResult{ID: id, Deleted: true})
}

// handleReceivePaymentInCash serves POST /v3/payments/{id}/receiveInCash.
func (s *Server) handleReceivePaymentInCash(w http.ResponseWriter, id string, body []byte) {
	var in asaas.PaymentReceiveInCash
	if len(body) > 0 {
		if err := json.Unmarshal(body, &in); err != nil {
			writeAsaasError(w, http.StatusBadRequest, "invalid_json", "invalid JSON payload")
			return
		}
	}
	s.mu.Lock()
	p, ok := s.payments[id]
	if !ok {
		s.mu.Unlock()
		writeAsaasError(w, http.StatusNotFound, "not_found", "payment not found")
		return
	}
	p.Status = asaas.PaymentStatusReceivedInCash
	if in.PaymentDate != nil && in.PaymentDate.IsValid() {
		p.PaymentDate = *in.PaymentDate
	} else {
		p.PaymentDate = asaas.DateFromTime(time.Now().UTC())
	}
	if in.Value != nil {
		if in.Value.Minor() <= 0 {
			s.mu.Unlock()
			writeAsaasError(w, http.StatusBadRequest, "invalid_value", "O campo value deve ser maior que zero")
			return
		}
		p.Value = *in.Value
	}
	s.payments[id] = p
	s.mu.Unlock()
	writeJSON(w, http.StatusOK, p)
}

// handleRefundPayment serves POST /v3/payments/{id}/refund.
func (s *Server) handleRefundPayment(w http.ResponseWriter, id string, body []byte) {
	var in asaas.PaymentRefundRequest
	if len(body) > 0 {
		if err := json.Unmarshal(body, &in); err != nil {
			writeAsaasError(w, http.StatusBadRequest, "invalid_json", "invalid JSON payload")
			return
		}
	}
	s.mu.Lock()
	p, ok := s.payments[id]
	if !ok {
		s.mu.Unlock()
		writeAsaasError(w, http.StatusNotFound, "not_found", "payment not found")
		return
	}
	refVal := p.Value
	if in.Value != nil {
		if in.Value.Minor() <= 0 {
			s.mu.Unlock()
			writeAsaasError(w, http.StatusBadRequest, "invalid_value", "O valor do estorno deve ser maior que zero")
			return
		}
		if in.Value.Minor() > p.Value.Minor() {
			s.mu.Unlock()
			writeAsaasError(w, http.StatusBadRequest, "invalid_value", "O valor do estorno excede o valor da cobrança")
			return
		}
		refVal = *in.Value
	}
	desc := ""
	if in.Description != nil {
		desc = *in.Description
	}
	p.Status = asaas.PaymentStatusRefunded
	p.Refunds = append(p.Refunds, asaas.PaymentRefund{
		DateCreated: time.Now().UTC().Format("2006-01-02 15:04:05"),
		Status:      asaas.RefundStatusDone,
		Value:       &refVal,
		Description: desc,
	})
	s.payments[id] = p
	s.mu.Unlock()
	writeJSON(w, http.StatusOK, p)
}

// handleSubscriptionsCollection serves GET/POST /v3/subscriptions.
func (s *Server) handleSubscriptionsCollection(w http.ResponseWriter, r *http.Request, body []byte) {
	switch r.Method {
	case http.MethodGet:
		s.handleListSubscriptions(w, r.URL.Query())
	case http.MethodPost:
		s.handleCreateSubscription(w, body)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

// handleListSubscriptions serves GET /v3/subscriptions.
func (s *Server) handleListSubscriptions(w http.ResponseWriter, q url.Values) {
	limit, offset, ok := parsePaginationParams(w, q)
	if !ok {
		return
	}
	s.mu.Lock()
	ids := make([]string, 0, len(s.subscriptions))
	for id := range s.subscriptions {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	filtered := make([]asaas.Subscription, 0, len(ids))
	for _, id := range ids {
		sub := s.subscriptions[id]
		if sub.Deleted {
			continue
		}
		if cust := q.Get("customer"); cust != "" && sub.Customer != cust {
			continue
		}
		if st := q.Get("status"); st != "" && string(sub.Status) != st {
			continue
		}
		filtered = append(filtered, sub)
	}
	s.mu.Unlock()
	total := len(filtered)
	start := min(offset, total)
	end := min(start+limit, total)
	writeJSON(w, http.StatusOK, asaas.Page[asaas.Subscription]{
		Object:     "list",
		HasMore:    end < total,
		TotalCount: total,
		Limit:      limit,
		Offset:     offset,
		Data:       filtered[start:end],
	})
}

// handleCreateSubscription serves POST /v3/subscriptions.
func (s *Server) handleCreateSubscription(w http.ResponseWriter, body []byte) {
	var in asaas.SubscriptionCreate
	if err := json.Unmarshal(body, &in); err != nil {
		writeAsaasError(w, http.StatusBadRequest, "invalid_json", "invalid JSON payload")
		return
	}
	if strings.TrimSpace(in.Customer) == "" {
		writeAsaasError(w, http.StatusBadRequest, "invalid_customer", "O campo customer deve ser informado")
		return
	}
	if !isValidBillingType(in.BillingType) {
		writeAsaasError(w, http.StatusBadRequest, "invalid_billingType", "O campo billingType informado é inválido")
		return
	}
	if in.Value.Minor() <= 0 {
		writeAsaasError(w, http.StatusBadRequest, "invalid_value", "O campo value deve ser maior que zero")
		return
	}
	if !in.NextDueDate.IsValid() {
		writeAsaasError(w, http.StatusBadRequest, "invalid_nextDueDate", "O campo nextDueDate deve ser informado")
		return
	}
	if strings.TrimSpace(string(in.Cycle)) == "" {
		writeAsaasError(w, http.StatusBadRequest, "invalid_cycle", "O campo cycle deve ser informado")
		return
	}
	s.mu.Lock()
	s.nextID++
	id := fmt.Sprintf("sub_%012d", s.nextID)
	sub := asaas.Subscription{
		Object:      "subscription",
		ID:          id,
		DateCreated: asaas.DateFromTime(time.Now().UTC()),
		Customer:    in.Customer,
		BillingType: in.BillingType,
		Value:       in.Value,
		NextDueDate: in.NextDueDate,
		Cycle:       in.Cycle,
		Status:      asaas.SubscriptionStatusActive,
	}
	if in.Description != nil {
		sub.Description = *in.Description
	}
	if in.ExternalReference != nil {
		sub.ExternalReference = *in.ExternalReference
	}
	s.subscriptions[id] = sub
	s.mu.Unlock()
	writeJSON(w, http.StatusOK, sub)
}

// handleSubscriptionItem serves GET/PUT/DELETE /v3/subscriptions/{id}.
func (s *Server) handleSubscriptionItem(w http.ResponseWriter, r *http.Request, id string, body []byte) {
	switch r.Method {
	case http.MethodGet:
		s.mu.Lock()
		sub, ok := s.subscriptions[id]
		s.mu.Unlock()
		if !ok {
			writeAsaasError(w, http.StatusNotFound, "not_found", "subscription not found")
			return
		}
		writeJSON(w, http.StatusOK, sub)
	case http.MethodPut:
		var in asaas.SubscriptionUpdate
		if err := json.Unmarshal(body, &in); err != nil {
			writeAsaasError(w, http.StatusBadRequest, "invalid_json", "invalid JSON payload")
			return
		}
		s.mu.Lock()
		sub, ok := s.subscriptions[id]
		if !ok {
			s.mu.Unlock()
			writeAsaasError(w, http.StatusNotFound, "not_found", "subscription not found")
			return
		}
		if in.Status != nil {
			sub.Status = *in.Status
		}
		if in.Description != nil {
			sub.Description = *in.Description
		}
		s.subscriptions[id] = sub
		s.mu.Unlock()
		writeJSON(w, http.StatusOK, sub)
	case http.MethodDelete:
		s.mu.Lock()
		sub, ok := s.subscriptions[id]
		if !ok {
			s.mu.Unlock()
			writeAsaasError(w, http.StatusNotFound, "not_found", "subscription not found")
			return
		}
		sub.Deleted = true
		s.subscriptions[id] = sub
		s.mu.Unlock()
		writeJSON(w, http.StatusOK, asaas.SubscriptionDeleteResult{ID: id, Deleted: true})
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

// handleTransfersCollection serves GET/POST /v3/transfers.
func (s *Server) handleTransfersCollection(w http.ResponseWriter, r *http.Request, body []byte) {
	switch r.Method {
	case http.MethodGet:
		limit, offset, ok := parsePaginationParams(w, r.URL.Query())
		if !ok {
			return
		}
		s.mu.Lock()
		ids := make([]string, 0, len(s.transfers))
		for id := range s.transfers {
			ids = append(ids, id)
		}
		sort.Strings(ids)
		list := make([]asaas.Transfer, 0, len(ids))
		for _, id := range ids {
			list = append(list, s.transfers[id])
		}
		s.mu.Unlock()
		total := len(list)
		start := min(offset, total)
		end := min(start+limit, total)
		writeJSON(w, http.StatusOK, asaas.Page[asaas.Transfer]{
			Object:     "list",
			HasMore:    end < total,
			TotalCount: total,
			Limit:      limit,
			Offset:     offset,
			Data:       list[start:end],
		})
	case http.MethodPost:
		var raw struct {
			// Value is the transfer amount.
			Value asaas.Money `json:"value"`
			// WalletID is set on internal transfers.
			WalletID string `json:"walletId"`
			// PixAddressKey is set on external Pix transfers.
			PixAddressKey string `json:"pixAddressKey"`
			// BankAccount is set on external bank transfers.
			BankAccount json.RawMessage `json:"bankAccount"`
			// ExternalReference is the caller's external identifier.
			ExternalReference string `json:"externalReference"`
		}
		if err := json.Unmarshal(body, &raw); err != nil {
			writeAsaasError(w, http.StatusBadRequest, "invalid_json", "invalid JSON payload")
			return
		}
		if raw.Value.Minor() <= 0 {
			writeAsaasError(w, http.StatusBadRequest, "invalid_value", "O campo value deve ser maior que zero")
			return
		}
		isInternalRoute := strings.HasSuffix(r.URL.Path, "/transfers/")
		if isInternalRoute {
			if strings.TrimSpace(raw.WalletID) == "" {
				writeAsaasError(w, http.StatusBadRequest, "invalid_walletId", "O campo walletId deve ser informado")
				return
			}
		} else {
			hasBank := len(raw.BankAccount) > 0 && string(raw.BankAccount) != "null"
			if strings.TrimSpace(raw.PixAddressKey) == "" && !hasBank && strings.TrimSpace(raw.WalletID) == "" {
				writeAsaasError(w, http.StatusBadRequest, "invalid_destination", "Informe bankAccount ou pixAddressKey")
				return
			}
		}
		s.mu.Lock()
		s.nextID++
		id := fmt.Sprintf("tr_%012d", s.nextID)
		opType := asaas.TransferTypePix
		if raw.WalletID != "" {
			opType = asaas.TransferTypeInternal
		}
		netVal := raw.Value
		tr := asaas.Transfer{
			Object:            "transfer",
			ID:                id,
			DateCreated:       asaas.DateFromTime(time.Now().UTC()),
			Value:             raw.Value,
			NetValue:          &netVal,
			Status:            asaas.TransferStatusPending,
			OperationType:     opType,
			WalletID:          raw.WalletID,
			ExternalReference: raw.ExternalReference,
		}
		s.transfers[id] = tr
		s.mu.Unlock()
		writeJSON(w, http.StatusOK, tr)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

// handleTransferItem serves GET /v3/transfers/{id} and DELETE /v3/transfers/{id}/cancel.
func (s *Server) handleTransferItem(w http.ResponseWriter, r *http.Request, rest string) {
	if strings.HasSuffix(rest, "/cancel") {
		if r.Method != http.MethodDelete {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		id := strings.TrimSuffix(rest, "/cancel")
		s.mu.Lock()
		tr, ok := s.transfers[id]
		if !ok {
			s.mu.Unlock()
			writeAsaasError(w, http.StatusNotFound, "not_found", "transfer not found")
			return
		}
		tr.Status = asaas.TransferStatusCancelled
		s.transfers[id] = tr
		s.mu.Unlock()
		writeJSON(w, http.StatusOK, tr)
		return
	}
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	s.mu.Lock()
	tr, ok := s.transfers[rest]
	s.mu.Unlock()
	if !ok {
		writeAsaasError(w, http.StatusNotFound, "not_found", "transfer not found")
		return
	}
	writeJSON(w, http.StatusOK, tr)
}

// parsePaginationParams validates limit (1..100) and offset (>=0) query
// parameters, writing an Asaas 400 error response on failure.
func parsePaginationParams(w http.ResponseWriter, q url.Values) (int, int, bool) {
	limit := 10
	if raw := q.Get("limit"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 || n > asaas.MaxListLimit {
			writeAsaasError(w, http.StatusBadRequest, "invalid_limit", "limit must be between 1 and 100")
			return 0, 0, false
		}
		limit = n
	}
	offset := 0
	if raw := q.Get("offset"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 0 {
			writeAsaasError(w, http.StatusBadRequest, "invalid_offset", "offset must be non-negative")
			return 0, 0, false
		}
		offset = n
	}
	return limit, offset, true
}

// isValidBillingType reports whether bt is one of the documented Asaas
// billing types accepted on creation.
func isValidBillingType(bt asaas.BillingType) bool {
	switch bt {
	case asaas.BillingTypeUndefined,
		asaas.BillingTypeBoleto,
		asaas.BillingTypeCreditCard,
		asaas.BillingTypeDebitCard,
		asaas.BillingTypePix,
		asaas.BillingTypeTransfer,
		asaas.BillingTypeDeposit:
		return true
	default:
		return false
	}
}
