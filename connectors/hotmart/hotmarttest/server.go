package hotmarttest

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"

	hotmart "github.com/promovaweb/go-sdk/connectors/hotmart"
)

// Default credentials accepted by [NewServer] when no custom credentials are
// provided.
const (
	// DefaultClientID is the default OAuth 2.0 client_id accepted by [Server].
	DefaultClientID = "test-client-id"
	// DefaultClientSecret is the default OAuth 2.0 client_secret accepted by [Server].
	DefaultClientSecret = "test-client-secret"
	// DefaultAccessToken is the default Bearer access token issued by [Server].
	DefaultAccessToken = "test-access-token"
)

// RecordedRequest captures a single HTTP request received by [Server].
type RecordedRequest struct {
	// Method is the HTTP request method.
	Method string
	// Path is the decoded URL path.
	Path string
	// Query is a copy of the parsed URL query parameters.
	Query url.Values
	// Header is a copy of the incoming HTTP headers.
	Header http.Header
	// Body is a copy of the raw request body bytes.
	Body []byte
}

// Option configures a [Server] created by [NewServer].
type Option func(*Server)

// WithAccessToken overrides the expected Bearer access token on [Server].
func WithAccessToken(token string) Option {
	return func(s *Server) {
		s.accessToken = token
	}
}

// WithCredentials overrides the OAuth 2.0 client_id and client_secret accepted
// by the fake token endpoint.
func WithCredentials(clientID, clientSecret string) Option {
	return func(s *Server) {
		s.clientID = clientID
		s.clientSecret = clientSecret
	}
}

// Server is a strict in-memory fake Hotmart Developers API server backed by
// [httptest.Server]. It enforces authentication, validates HTTP methods,
// paths, and JSON bodies (rejecting unknown fields), and supports per-route
// overrides via [Server.Handle].
type Server struct {
	// srv is the underlying httptest server.
	srv *httptest.Server
	// clientID is the expected OAuth 2.0 client_id.
	clientID string
	// clientSecret is the expected OAuth 2.0 client_secret.
	clientSecret string
	// accessToken is the issued and accepted Bearer access token.
	accessToken string

	// mu guards overrides and requests.
	mu sync.Mutex
	// overrides maps "METHOD /path" keys to custom handlers.
	overrides map[string]http.HandlerFunc
	// requests stores all received HTTP requests in arrival order.
	requests []RecordedRequest
}

// NewServer starts a strict fake Hotmart API server and registers [Server.Close]
// with tb.Cleanup when tb is non-nil.
func NewServer(tb testing.TB, opts ...Option) *Server {
	s := &Server{
		clientID:     DefaultClientID,
		clientSecret: DefaultClientSecret,
		accessToken:  DefaultAccessToken,
		overrides:    make(map[string]http.HandlerFunc),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	s.srv = httptest.NewServer(http.HandlerFunc(s.serveHTTP))
	if tb != nil {
		tb.Cleanup(s.Close)
	}
	return s
}

// Close shuts down the underlying [httptest.Server].
func (s *Server) Close() {
	s.srv.Close()
}

// URL returns the base URL of the fake server (for example, "http://127.0.0.1:12345").
func (s *Server) URL() string {
	return s.srv.URL
}

// TokenURL returns the fake OAuth 2.0 token endpoint URL.
func (s *Server) TokenURL() string {
	return s.srv.URL + "/security/oauth/token"
}

// Client returns a [*hotmart.Client] preconfigured to talk to s using OAuth 2.0
// [hotmart.ClientCredentials] and no automatic retries. Extra opts may override
// any setting.
func (s *Server) Client(opts ...hotmart.Option) *hotmart.Client {
	src, err := hotmart.ClientCredentials(hotmart.ClientCredentialsConfig{
		TokenURL:     s.TokenURL(),
		ClientID:     s.clientID,
		ClientSecret: hotmart.NewSecret(s.clientSecret),
	})
	if err != nil {
		panic(err)
	}
	base := []hotmart.Option{
		hotmart.WithBaseURL(s.URL()),
		hotmart.WithAuth(hotmart.TokenAuth(src)),
		hotmart.WithRetry(hotmart.NoRetry()),
	}
	base = append(base, opts...)
	c, err := hotmart.NewClient(base...)
	if err != nil {
		panic(err)
	}
	return c
}

// Handle registers a custom handler for the exact method and path (for example,
// "GET", "/user/api/v1/me"). Passing nil removes any override.
func (s *Server) Handle(method, path string, h http.HandlerFunc) {
	key := strings.ToUpper(method) + " " + path
	s.mu.Lock()
	defer s.mu.Unlock()
	if h == nil {
		delete(s.overrides, key)
		return
	}
	s.overrides[key] = h
}

// Requests returns a copy of all HTTP requests received by s so far.
func (s *Server) Requests() []RecordedRequest {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]RecordedRequest, len(s.requests))
	copy(out, s.requests)
	return out
}

// ResetRequests clears the recorded request history.
func (s *Server) ResetRequests() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.requests = nil
}

// serveHTTP records the request, checks route overrides, enforces auth, and
// dispatches to strict Hotmart route handlers.
func (s *Server) serveHTTP(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	r.Body = io.NopCloser(bytes.NewReader(body))

	rec := RecordedRequest{
		Method: r.Method,
		Path:   r.URL.Path,
		Query:  r.URL.Query(),
		Header: r.Header.Clone(),
		Body:   append([]byte(nil), body...),
	}
	s.mu.Lock()
	s.requests = append(s.requests, rec)
	override := s.overrides[r.Method+" "+r.URL.Path]
	s.mu.Unlock()

	if override != nil {
		override(w, r)
		return
	}

	if r.URL.Path == "/security/oauth/token" {
		s.handleOAuthToken(w, r)
		return
	}

	if !s.checkBearer(w, r) {
		return
	}

	s.dispatchAPI(w, r, body)
}

// handleOAuthToken validates Hotmart's OAuth 2.0 client_credentials request
// format (POST, Authorization: Basic, grant_type/client_id/client_secret query
// params, Content-Type: application/json).
func (s *Server) handleOAuthToken(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeHotmartError(w, http.StatusMethodNotAllowed, "method_not_allowed", "POST required")
		return
	}
	q := r.URL.Query()
	expectedBasic := "Basic " + base64.StdEncoding.EncodeToString([]byte(s.clientID+":"+s.clientSecret))
	if r.Header.Get("Authorization") != expectedBasic ||
		q.Get("grant_type") != "client_credentials" ||
		q.Get("client_id") != s.clientID ||
		q.Get("client_secret") != s.clientSecret {
		writeHotmartError(w, http.StatusUnauthorized, "unauthorized_client", "invalid client credentials")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"access_token": s.accessToken,
		"token_type":   "bearer",
		"expires_in":   172799,
		"scope":        "read write",
		"jti":          "fake-jti-1",
	})
}

// checkBearer validates the Authorization: Bearer <token> header.
func (s *Server) checkBearer(w http.ResponseWriter, r *http.Request) bool {
	if r.Header.Get("Authorization") != "Bearer "+s.accessToken {
		writeHotmartError(w, http.StatusUnauthorized, "unauthorized", "Full authentication is required to access this resource.")
		return false
	}
	return true
}

// dispatchAPI routes authenticated API requests with strict method, path,
// required query parameter, and strict JSON body validation.
func (s *Server) dispatchAPI(w http.ResponseWriter, r *http.Request, body []byte) {
	p := r.URL.Path
	m := r.Method

	switch {
	// --- User & Accounts ---
	case m == http.MethodGet && p == "/user/api/v1/me":
		writeJSON(w, http.StatusOK, hotmart.UserProfile{
			ID: 1, UCode: "usr-1", Name: "Ada Lovelace", Email: "ada@example.com", Locale: "pt_BR", Timezone: "America/Sao_Paulo",
		})
		return
	case m == http.MethodPost && p == "/accounts/api/v1/info":
		var req hotmart.AccountInfoGraphQLRequest
		if !decodeStrictBody(w, body, &req) {
			return
		}
		writeJSON(w, http.StatusOK, hotmart.AccountInfoGraphQLResponse{
			Data: json.RawMessage(`{"account":{"ucode":"acc-1"}}`),
		})
		return

	// --- Sales ---
	case m == http.MethodGet && p == "/payments/api/v1/sales/history":
		writeJSON(w, http.StatusOK, hotmart.Page[hotmart.SalesHistoryItem]{
			Items:    []hotmart.SalesHistoryItem{{Purchase: hotmart.SalePurchase{Transaction: "HP123", Status: hotmart.TransactionStatusApproved}}},
			PageInfo: hotmart.PageInfo{TotalResults: 1, ResultsPerPage: 1},
		})
		return
	case m == http.MethodGet && p == "/payments/api/v1/sales/summary":
		writeJSON(w, http.StatusOK, hotmart.Page[hotmart.SalesSummaryItem]{
			Items:    []hotmart.SalesSummaryItem{{TotalItems: 1, TotalValue: hotmart.Money{Value: "100.00", CurrencyCode: "BRL"}}},
			PageInfo: hotmart.PageInfo{TotalResults: 1, ResultsPerPage: 1},
		})
		return
	case m == http.MethodGet && p == "/payments/api/v1/sales/users":
		writeJSON(w, http.StatusOK, hotmart.Page[hotmart.SalesUsersItem]{
			Items:    []hotmart.SalesUsersItem{{Transaction: "HP123"}},
			PageInfo: hotmart.PageInfo{TotalResults: 1, ResultsPerPage: 1},
		})
		return
	case m == http.MethodGet && p == "/payments/api/v1/sales/commissions":
		writeJSON(w, http.StatusOK, hotmart.Page[hotmart.SalesCommissionsItem]{
			Items:    []hotmart.SalesCommissionsItem{{Transaction: "HP123"}},
			PageInfo: hotmart.PageInfo{TotalResults: 1, ResultsPerPage: 1},
		})
		return
	case m == http.MethodGet && p == "/payments/api/v1/sales/price/details":
		writeJSON(w, http.StatusOK, hotmart.Page[hotmart.SalesPriceDetailsItem]{
			Items:    []hotmart.SalesPriceDetailsItem{{Transaction: "HP123", Total: hotmart.Money{Value: "100.00", CurrencyCode: "BRL"}}},
			PageInfo: hotmart.PageInfo{TotalResults: 1, ResultsPerPage: 1},
		})
		return
	case m == http.MethodPut && strings.HasPrefix(p, "/payments/api/v1/sales/") && strings.HasSuffix(p, "/refund"):
		tx := strings.TrimSuffix(strings.TrimPrefix(p, "/payments/api/v1/sales/"), "/refund")
		writeJSON(w, http.StatusOK, hotmart.RefundResponse{Transaction: tx, Status: hotmart.TransactionStatusRefunded})
		return
	case m == http.MethodPut && strings.HasPrefix(p, "/payments/api/v1/sales/") && strings.HasSuffix(p, "/billet"):
		tx := strings.TrimSuffix(strings.TrimPrefix(p, "/payments/api/v1/sales/"), "/billet")
		if len(bytes.TrimSpace(body)) > 0 {
			var req hotmart.GenerateBilletRequest
			if !decodeStrictBody(w, body, &req) {
				return
			}
		}
		writeJSON(w, http.StatusOK, hotmart.GenerateBilletResponse{Transaction: tx, BilletURL: "https://hotmart.example/billet/" + tx, BilletBarcode: "12345"})
		return

	// --- Subscriptions ---
	case m == http.MethodGet && p == "/payments/api/v1/subscriptions":
		writeJSON(w, http.StatusOK, hotmart.Page[hotmart.SubscriptionItem]{
			Items:    []hotmart.SubscriptionItem{{SubscriberCode: "SUB1", Status: hotmart.SubscriptionStatusActive}},
			PageInfo: hotmart.PageInfo{TotalResults: 1, ResultsPerPage: 1},
		})
		return
	case m == http.MethodGet && p == "/payments/api/v1/subscriptions/summary":
		writeJSON(w, http.StatusOK, hotmart.Page[hotmart.SubscriptionSummaryItem]{
			Items:    []hotmart.SubscriptionSummaryItem{{SubscriberCode: "SUB1", Status: hotmart.SubscriptionStatusActive}},
			PageInfo: hotmart.PageInfo{TotalResults: 1, ResultsPerPage: 1},
		})
		return
	case m == http.MethodGet && p == "/payments/api/v1/subscriptions/transactions":
		writeJSON(w, http.StatusOK, hotmart.Page[hotmart.SubscriptionTransactionItem]{
			Items:    []hotmart.SubscriptionTransactionItem{{Transaction: "HP123", SubscriberCode: "SUB1"}},
			PageInfo: hotmart.PageInfo{TotalResults: 1, ResultsPerPage: 1},
		})
		return
	case m == http.MethodGet && p == "/payments/api/v1/subscriptions/switch-plan/plans":
		if r.URL.Query().Get("product_id") == "" || r.URL.Query().Get("subscriber_code") == "" {
			writeHotmartError(w, http.StatusBadRequest, "invalid_parameter", "product_id and subscriber_code are required")
			return
		}
		writeJSON(w, http.StatusOK, hotmart.SwitchPlanListResponse{
			Plans: []hotmart.SwitchPlanOption{{Name: "Pro", OfferKey: "off-pro", Price: hotmart.Money{Value: "99.90", CurrencyCode: "BRL"}}},
		})
		return
	case m == http.MethodPost && p == "/payments/api/v1/subscriptions/switch-plan":
		var req hotmart.SwitchPlanRequest
		if !decodeStrictBody(w, body, &req) {
			return
		}
		writeJSON(w, http.StatusOK, hotmart.SwitchPlanResponse{SubscriberCode: req.SubscriberCode, OfferKey: req.OfferKey, Status: hotmart.SubscriptionStatusActive})
		return
	case m == http.MethodPost && p == "/payments/api/v1/subscriptions/cancel":
		var req hotmart.CancelSubscriptionsBatchRequest
		if !decodeStrictBody(w, body, &req) {
			return
		}
		writeJSON(w, http.StatusOK, hotmart.SubscriptionBatchResponse{
			SuccessSubscriptions: []hotmart.SubscriptionBatchSuccess{{SubscriberCode: req.SubscriberCodes[0], Status: hotmart.SubscriptionStatusCancelledBySeller}},
		})
		return
	case m == http.MethodPost && p == "/payments/api/v1/subscriptions/reactivate":
		var req hotmart.ReactivateSubscriptionsBatchRequest
		if !decodeStrictBody(w, body, &req) {
			return
		}
		writeJSON(w, http.StatusOK, hotmart.SubscriptionBatchResponse{
			SuccessSubscriptions: []hotmart.SubscriptionBatchSuccess{{SubscriberCode: req.SubscriberCodes[0], Status: hotmart.SubscriptionStatusActive}},
		})
		return
	case m == http.MethodGet && strings.HasPrefix(p, "/payments/api/v1/subscriptions/") && strings.HasSuffix(p, "/purchases"):
		writeJSON(w, http.StatusOK, []hotmart.SubscriptionPurchase{{Transaction: "HP123", Status: hotmart.TransactionStatusApproved}})
		return
	case m == http.MethodPost && strings.HasPrefix(p, "/payments/api/v1/subscriptions/") && strings.HasSuffix(p, "/cancel"):
		sub := strings.TrimSuffix(strings.TrimPrefix(p, "/payments/api/v1/subscriptions/"), "/cancel")
		var req hotmart.CancelSubscriptionRequest
		if !decodeStrictBody(w, body, &req) {
			return
		}
		writeJSON(w, http.StatusOK, hotmart.SubscriptionStatusResponse{SubscriberCode: sub, Status: hotmart.SubscriptionStatusCancelledBySeller})
		return
	case m == http.MethodPost && strings.HasPrefix(p, "/payments/api/v1/subscriptions/") && strings.HasSuffix(p, "/reactivate"):
		sub := strings.TrimSuffix(strings.TrimPrefix(p, "/payments/api/v1/subscriptions/"), "/reactivate")
		var req hotmart.ReactivateSubscriptionRequest
		if !decodeStrictBody(w, body, &req) {
			return
		}
		writeJSON(w, http.StatusOK, hotmart.SubscriptionStatusResponse{SubscriberCode: sub, Status: hotmart.SubscriptionStatusActive})
		return
	case m == http.MethodPatch && strings.HasPrefix(p, "/payments/api/v1/subscriptions/"):
		sub := strings.TrimPrefix(p, "/payments/api/v1/subscriptions/")
		var req hotmart.ChangeDueDayRequest
		if !decodeStrictBody(w, body, &req) {
			return
		}
		writeJSON(w, http.StatusOK, hotmart.ChangeDueDayResponse{SubscriberCode: sub, DueDay: req.DueDay})
		return

	// --- Negotiate ---
	case m == http.MethodPost && p == "/payments/api/v1/installments/negotiate":
		var req hotmart.NegotiateRequest
		if !decodeStrictBody(w, body, &req) {
			return
		}
		writeJSON(w, http.StatusOK, hotmart.NegotiateResponse{Transaction: "HP-NEG-1", PaymentType: req.PaymentType, Amount: hotmart.Money{Value: "50.00", CurrencyCode: "BRL"}})
		return

	// --- Payment Links ---
	case m == http.MethodGet && p == "/payments/api/v1/link":
		writeJSON(w, http.StatusOK, hotmart.Page[hotmart.PaymentLink]{
			Items:    []hotmart.PaymentLink{{UCode: "pl-1", Name: "Link 1", Status: "ACTIVE"}},
			PageInfo: hotmart.PageInfo{TotalResults: 1, ResultsPerPage: 1},
		})
		return
	case m == http.MethodPost && p == "/payments/api/v1/link":
		var req hotmart.CreatePaymentLinkRequest
		if !decodeStrictBody(w, body, &req) {
			return
		}
		writeJSON(w, http.StatusOK, hotmart.PaymentLink{UCode: "pl-new", Name: req.Name, Price: req.Price, Status: "ACTIVE"})
		return
	case m == http.MethodPost && p == "/payments/api/v1/link/token/charge/value":
		var req struct {
			PaymentToken string        `json:"payment_token"`
			ProductID    int64         `json:"product_id"`
			Price        hotmart.Money `json:"price"`
			Installments *int          `json:"installments"`
			BuyerEmail   string        `json:"buyer_email"`
		}
		if !decodeStrictBody(w, body, &req) {
			return
		}
		writeJSON(w, http.StatusOK, hotmart.TokenChargeResponse{Transaction: "HP-CHG-1", Status: hotmart.TransactionStatusApproved, Price: req.Price})
		return
	case m == http.MethodPost && p == "/payments/api/v1/link/token/charge/offer":
		var req struct {
			PaymentToken string `json:"payment_token"`
			OfferCode    string `json:"offer_code"`
			Installments *int   `json:"installments"`
			BuyerEmail   string `json:"buyer_email"`
		}
		if !decodeStrictBody(w, body, &req) {
			return
		}
		writeJSON(w, http.StatusOK, hotmart.TokenChargeResponse{Transaction: "HP-CHG-2", Status: hotmart.TransactionStatusApproved})
		return
	case m == http.MethodPost && strings.HasPrefix(p, "/payments/api/v1/link/") && strings.HasSuffix(p, "/offer"):
		var req hotmart.CreatePaymentLinkOfferRequest
		if !decodeStrictBody(w, body, &req) {
			return
		}
		writeJSON(w, http.StatusOK, hotmart.PaymentLinkOfferResponse{OfferCode: "off-1", Name: req.Name, Price: req.Price})
		return
	case m == http.MethodPost && strings.HasPrefix(p, "/payments/api/v1/link/") && strings.HasSuffix(p, "/plan"):
		var req hotmart.CreatePaymentLinkPlanRequest
		if !decodeStrictBody(w, body, &req) {
			return
		}
		writeJSON(w, http.StatusOK, hotmart.PaymentLinkPlanResponse{PlanCode: "pln-1", Name: req.Name, Periodicity: req.Periodicity, Price: req.Price})
		return

	// --- Products & Coupons ---
	case m == http.MethodGet && p == "/products/api/v1/products":
		writeJSON(w, http.StatusOK, hotmart.Page[hotmart.Product]{
			Items:    []hotmart.Product{{ID: 101, UCode: "prod-1", Name: "Go Course", Status: hotmart.ProductStatusActive}},
			PageInfo: hotmart.PageInfo{TotalResults: 1, ResultsPerPage: 1},
		})
		return
	case m == http.MethodGet && strings.HasPrefix(p, "/products/api/v1/products/") && strings.HasSuffix(p, "/offers"):
		writeJSON(w, http.StatusOK, hotmart.Page[hotmart.ProductOffer]{
			Items:    []hotmart.ProductOffer{{Code: "off-1", Name: "Main", Price: hotmart.Money{Value: "197.00", CurrencyCode: "BRL"}}},
			PageInfo: hotmart.PageInfo{TotalResults: 1, ResultsPerPage: 1},
		})
		return
	case m == http.MethodGet && strings.HasPrefix(p, "/products/api/v1/products/") && strings.HasSuffix(p, "/plans"):
		writeJSON(w, http.StatusOK, hotmart.Page[hotmart.ProductPlan]{
			Items:    []hotmart.ProductPlan{{Code: "pln-1", Name: "Monthly", Price: hotmart.Money{Value: "49.90", CurrencyCode: "BRL"}}},
			PageInfo: hotmart.PageInfo{TotalResults: 1, ResultsPerPage: 1},
		})
		return
	case m == http.MethodPut && strings.HasPrefix(p, "/products/api/v1/product/configuration/"):
		var req hotmart.ProductConfigurationRequest
		if !decodeStrictBody(w, body, &req) {
			return
		}
		writeJSON(w, http.StatusOK, hotmart.ProductConfigurationResponse{ProductID: 101, BlockTransactionalEmails: *req.BlockTransactionalEmails})
		return
	case m == http.MethodPost && strings.HasPrefix(p, "/products/api/v1/product/") && strings.HasSuffix(p, "/coupon"):
		var req hotmart.CreateCouponRequest
		if !decodeStrictBody(w, body, &req) {
			return
		}
		writeJSON(w, http.StatusOK, hotmart.Coupon{ID: 77, CouponCode: req.Code, Discount: req.Discount, Active: true, Status: "VALID"})
		return
	case m == http.MethodGet && strings.HasPrefix(p, "/products/api/v1/coupon/product/"):
		writeJSON(w, http.StatusOK, hotmart.Page[hotmart.Coupon]{
			Items:    []hotmart.Coupon{{ID: 77, CouponCode: "SAVE20", Discount: "0.20", Active: true}},
			PageInfo: hotmart.PageInfo{TotalResults: 1, ResultsPerPage: 1},
		})
		return
	case m == http.MethodDelete && strings.HasPrefix(p, "/products/api/v1/coupon/"):
		w.WriteHeader(http.StatusNoContent)
		return

	// --- Club ---
	case m == http.MethodGet && p == "/club/api/v1/modules":
		if r.URL.Query().Get("subdomain") == "" {
			writeHotmartError(w, http.StatusBadRequest, "invalid_parameter", "subdomain is required")
			return
		}
		writeJSON(w, http.StatusOK, []hotmart.ClubModule{{ModuleID: "mod-1", Name: "Intro", Sequence: 1}})
		return
	case m == http.MethodGet && strings.HasPrefix(p, "/club/api/v2/modules/") && strings.HasSuffix(p, "/pages"):
		if r.URL.Query().Get("subdomain") == "" || r.URL.Query().Get("product_id") == "" {
			writeHotmartError(w, http.StatusBadRequest, "invalid_parameter", "subdomain and product_id are required")
			return
		}
		writeJSON(w, http.StatusOK, []hotmart.ClubPageV2{{PageID: "pg-1", Name: "Lesson 1", Published: true}})
		return
	case m == http.MethodGet && strings.HasPrefix(p, "/club/api/v1/modules/") && strings.HasSuffix(p, "/pages"):
		if r.URL.Query().Get("subdomain") == "" {
			writeHotmartError(w, http.StatusBadRequest, "invalid_parameter", "subdomain is required")
			return
		}
		writeJSON(w, http.StatusOK, []hotmart.ClubPageV1{{PageID: "pg-1", Name: "Lesson 1", Published: true}})
		return
	case m == http.MethodGet && p == "/club/api/v1/users":
		if r.URL.Query().Get("subdomain") == "" {
			writeHotmartError(w, http.StatusBadRequest, "invalid_parameter", "subdomain is required")
			return
		}
		writeJSON(w, http.StatusOK, hotmart.Page[hotmart.ClubUser]{
			Items:    []hotmart.ClubUser{{UserID: "u-1", Name: "Ada", Email: "ada@example.com"}},
			PageInfo: hotmart.PageInfo{TotalResults: 1, ResultsPerPage: 1},
		})
		return
	case m == http.MethodGet && strings.HasPrefix(p, "/club/api/v1/users/") && strings.HasSuffix(p, "/lessons"):
		if r.URL.Query().Get("subdomain") == "" {
			writeHotmartError(w, http.StatusBadRequest, "invalid_parameter", "subdomain is required")
			return
		}
		writeJSON(w, http.StatusOK, hotmart.ClubUserLessonsResponse{
			Lessons: []hotmart.ClubLessonProgress{{PageID: "pg-1", PageName: "Lesson 1", IsCompleted: true}},
		})
		return

	// --- Tickets ---
	case m == http.MethodGet && strings.HasPrefix(p, "/events/api/v1/") && strings.HasSuffix(p, "/info"):
		writeJSON(w, http.StatusOK, hotmart.EventInfo{ID: 55, Name: "Conf 2027", Location: "Online"})
		return
	case m == http.MethodGet && strings.HasPrefix(p, "/events/api/v1/") && strings.HasSuffix(p, "/participants"):
		writeJSON(w, http.StatusOK, hotmart.Page[hotmart.EventParticipant]{
			Items:    []hotmart.EventParticipant{{ETicket: "TK-1", ParticipantName: "Ada"}},
			PageInfo: hotmart.PageInfo{TotalResults: 1, ResultsPerPage: 1},
		})
		return

	// --- Physical Products & Shipments ---
	case m == http.MethodPost && p == "/physicalproducts/api/v1/product":
		var req hotmart.PhysicalProductV1Request
		if !decodeStrictBody(w, body, &req) {
			return
		}
		writeJSON(w, http.StatusOK, hotmart.PhysicalProductResponse{ProductUCode: "pp-1", ProductID: 501, Name: req.Name, Status: "ACTIVE"})
		return
	case m == http.MethodPost && p == "/physicalproducts/api/v2/product":
		var req hotmart.PhysicalProductV2Request
		if !decodeStrictBody(w, body, &req) {
			return
		}
		writeJSON(w, http.StatusOK, hotmart.PhysicalProductResponse{ProductUCode: "pp-2", ProductID: 502, Name: req.Name, Status: "ACTIVE"})
		return
	case m == http.MethodPost && p == "/physicalproducts/api/v1/batch/product":
		var req hotmart.PhysicalProductBatchRequest
		if !decodeStrictBody(w, body, &req) {
			return
		}
		writeJSON(w, http.StatusOK, hotmart.PhysicalProductBatchResponse{
			Succeeded: []hotmart.PhysicalProductBatchItem{{ProductUCode: "pp-b1", Status: "CREATED"}},
		})
		return
	case m == http.MethodPut && strings.HasPrefix(p, "/physicalproducts/api/v1/product/") && strings.HasSuffix(p, "/status"):
		ucode := strings.TrimSuffix(strings.TrimPrefix(p, "/physicalproducts/api/v1/product/"), "/status")
		var req hotmart.PhysicalProductStatusRequest
		if !decodeStrictBody(w, body, &req) {
			return
		}
		writeJSON(w, http.StatusOK, hotmart.PhysicalProductStatusResponse{ProductUCode: ucode, Status: req.Status})
		return
	case m == http.MethodPatch && strings.HasPrefix(p, "/physicalproducts/api/v1/product/") && strings.HasSuffix(p, "/variants"):
		ucode := strings.TrimSuffix(strings.TrimPrefix(p, "/physicalproducts/api/v1/product/"), "/variants")
		var req hotmart.PhysicalProductVariantsRequest
		if !decodeStrictBody(w, body, &req) {
			return
		}
		writeJSON(w, http.StatusOK, hotmart.PhysicalProductResponse{ProductUCode: ucode, Status: "ACTIVE"})
		return
	case m == http.MethodPut && strings.HasPrefix(p, "/physicalproducts/api/v1/product/"):
		ucode := strings.TrimPrefix(p, "/physicalproducts/api/v1/product/")
		var req hotmart.PhysicalProductUpdateRequest
		if !decodeStrictBody(w, body, &req) {
			return
		}
		writeJSON(w, http.StatusOK, hotmart.PhysicalProductResponse{ProductUCode: ucode, Status: "ACTIVE"})
		return
	case m == http.MethodPost && p == "/physicalproducts/api/v1/credentials":
		var req struct {
			ClientID     string `json:"client_id"`
			ClientSecret string `json:"client_secret"`
			TokenURL     string `json:"token_url"`
		}
		if !decodeStrictBody(w, body, &req) {
			return
		}
		writeJSON(w, http.StatusOK, hotmart.PartnerCredentialResponse{ClientID: req.ClientID, Status: "ACTIVE"})
		return
	case m == http.MethodPut && strings.HasPrefix(p, "/physicalproducts/api/v1/credentials/"):
		cid := strings.TrimPrefix(p, "/physicalproducts/api/v1/credentials/")
		var req struct {
			ClientID     string `json:"client_id"`
			ClientSecret string `json:"client_secret"`
			TokenURL     string `json:"token_url"`
		}
		if !decodeStrictBody(w, body, &req) {
			return
		}
		writeJSON(w, http.StatusOK, hotmart.PartnerCredentialResponse{ClientID: cid, Status: "UPDATED"})
		return
	case m == http.MethodDelete && strings.HasPrefix(p, "/physicalproducts/api/v1/credentials/"):
		w.WriteHeader(http.StatusNoContent)
		return
	case m == http.MethodPost && p == "/physicalproducts/api/v1/webhook":
		var req struct {
			URL    string   `json:"url"`
			Events []string `json:"events"`
			Hottok string   `json:"hottok"`
		}
		if !decodeStrictBody(w, body, &req) {
			return
		}
		writeJSON(w, http.StatusOK, hotmart.PhysicalWebhookResponse{WebhookID: "wh-1", URL: req.URL, Status: "ACTIVE"})
		return
	case m == http.MethodPut && strings.HasPrefix(p, "/physicalproducts/api/v1/webhook/"):
		wid := strings.TrimPrefix(p, "/physicalproducts/api/v1/webhook/")
		var req struct {
			URL    string   `json:"url"`
			Events []string `json:"events"`
			Hottok string   `json:"hottok"`
		}
		if !decodeStrictBody(w, body, &req) {
			return
		}
		writeJSON(w, http.StatusOK, hotmart.PhysicalWebhookResponse{WebhookID: wid, URL: req.URL, Status: "UPDATED"})
		return
	case m == http.MethodDelete && strings.HasPrefix(p, "/physicalproducts/api/v1/webhook/"):
		w.WriteHeader(http.StatusNoContent)
		return
	case m == http.MethodPost && p == "/physicalproducts/api/v1/shipments/status":
		var req hotmart.ShipmentStatusRequest
		if !decodeStrictBody(w, body, &req) {
			return
		}
		writeJSON(w, http.StatusOK, hotmart.ShipmentStatusResponse{Transaction: req.Transaction, Status: req.Status})
		return
	case m == http.MethodPost && p == "/physicalproducts/api/v1/shipments/tracking":
		var req hotmart.ShipmentTrackingRequest
		if !decodeStrictBody(w, body, &req) {
			return
		}
		writeJSON(w, http.StatusOK, hotmart.ShipmentTrackingResponse{Transaction: req.Transaction, TrackingCode: req.TrackingCode, Status: "RECORDED"})
		return

	default:
		writeHotmartError(w, http.StatusNotFound, "not_found", "undocumented route: "+m+" "+p)
	}
}

// decodeStrictBody decodes body into dst using DisallowUnknownFields so any
// undocumented JSON field sent by a client is rejected with HTTP 400.
func decodeStrictBody(w http.ResponseWriter, body []byte, dst any) bool {
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		writeHotmartError(w, http.StatusBadRequest, "invalid_parameter", err.Error())
		return false
	}
	return true
}

// writeJSON encodes v as JSON with the given HTTP status code.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// writeHotmartError writes a Hotmart-formatted JSON error response.
func writeHotmartError(w http.ResponseWriter, status int, code, desc string) {
	writeJSON(w, status, map[string]string{
		"error":             code,
		"error_description": desc,
		"error_uri":         "https://developers.hotmart.com/docs/pt-BR/start/http-response-codes/",
	})
}
