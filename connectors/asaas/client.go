package asaas

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Documented Asaas API key prefixes per environment, confirmed in the Asaas
// authentication documentation: production keys start with $aact_prod_ and
// sandbox (homologation) keys start with $aact_hmlg_.
const (
	// productionKeyPrefix prefixes Asaas production API keys.
	productionKeyPrefix = "$aact_prod_"
	// sandboxKeyPrefix prefixes Asaas sandbox API keys.
	sandboxKeyPrefix = "$aact_hmlg_"
)

// Client is a safe-for-concurrent-use HTTP client for the Asaas API.
type Client struct {
	// Customers provides operations on Asaas customer resources.
	Customers *CustomersService
	// Payments provides operations on Asaas payments, lean payments, documents,
	// refunds, and splits.
	Payments *PaymentsService
	// Installments provides operations on Asaas installment plans.
	Installments *InstallmentsService
	// CreditCards provides credit card tokenization and pre-authorization config
	// operations.
	CreditCards *CreditCardsService
	// Subscriptions provides operations on Asaas recurring subscriptions.
	Subscriptions *SubscriptionsService
	// PaymentLinks provides operations on Asaas hosted payment links and images.
	PaymentLinks *PaymentLinksService
	// Checkouts provides operations on Asaas checkout sessions.
	Checkouts *CheckoutsService
	// Pix provides operations for Pix keys, QR codes, transactions, Pix
	// Automático, and Pix Recorrente.
	Pix *PixService
	// Transfers provides bank, Pix, and internal Asaas transfer operations.
	Transfers *TransfersService
	// Bills provides bill payment operations.
	Bills *BillsService
	// Anticipations provides receivable anticipation operations.
	Anticipations *AnticipationsService
	// Finance provides account balance, statistics, and financial statement
	// operations.
	Finance *FinanceService
	// Invoices provides standalone fiscal invoice operations.
	Invoices *InvoicesService
	// FiscalInfo provides fiscal configuration and tax catalog operations.
	FiscalInfo *FiscalInfoService
	// Accounts provides subaccount, access token, and escrow operations.
	Accounts *AccountsService
	// MyAccount provides authenticated account profile, fees, branding,
	// wallets, BC Protege+, and onboarding document operations.
	MyAccount *MyAccountService
	// Webhooks provides webhook configuration management.
	Webhooks *WebhooksService
	// Notifications provides customer notification rule updates.
	Notifications *NotificationsService
	// Dunnings provides payment dunning (negativação) operations.
	Dunnings *DunningsService
	// CreditBureau provides Serasa credit bureau report operations.
	CreditBureau *CreditBureauService
	// Chargebacks provides chargeback listing and dispute submission.
	Chargebacks *ChargebacksService
	// MobileRecharges provides mobile phone recharge operations.
	MobileRecharges *MobileRechargesService
	// Sandbox provides sandbox-only simulation actions.
	Sandbox *SandboxService

	// env is the selected Asaas environment (Production or Sandbox).
	env Environment
	// baseURL is the validated base URL including any path prefix.
	baseURL *url.URL
	// httpClient is a private copy of the HTTP client with safe redirect rules.
	httpClient *http.Client
	// auth applies authentication to each outgoing request attempt.
	auth Authenticator
	// timeout is the per-attempt timeout enforced via request context.
	timeout time.Duration
	// userAgent is sent in the User-Agent header on every request.
	userAgent string
	// headers holds extra static headers sent on every request.
	headers http.Header
	// retry controls automatic retries for transient failures.
	retry RetryPolicy
	// logger receives Debug-level request logs when non-nil.
	logger *slog.Logger
	// maxResponseBytes limits the bytes read from any response body.
	maxResponseBytes int64
	// now supplies the current time for logging and Retry-After calculations.
	now func() time.Time
}

// NewClient constructs a new [Client] configured with opts. It never mutates
// any [*http.Client] supplied via [WithHTTPClient] and never uses
// [http.DefaultClient].
func NewClient(opts ...Option) (*Client, error) {
	cfg := config{
		env:              Production,
		timeout:          defaultTimeout,
		userAgent:        defaultUserAgentPrefix + Version,
		retry:            DefaultRetryPolicy(),
		maxResponseBytes: defaultMaxResponseBytes,
		now:              time.Now,
	}

	for _, opt := range opts {
		if opt == nil {
			return nil, errors.New("asaas: option must not be nil")
		}
		if err := opt(&cfg); err != nil {
			return nil, err
		}
	}

	if cfg.baseURL == nil {
		if err := validateAPIKeyEnvironment(cfg.env, cfg.auth); err != nil {
			return nil, err
		}
		// cfg.env is validated by WithEnvironment and always maps to a fixed HTTPS URL.
		base, _ := parseAndValidateBaseURL(cfg.env.BaseURL())
		cfg.baseURL = base
	}

	var headers http.Header
	if cfg.headers != nil {
		headers = cfg.headers.Clone()
	}

	hc := cloneHTTPClient(cfg.httpClient)
	if cfg.maxConcurrentGETs > 0 {
		// newConcurrencyTransport only fails for non-positive limits.
		tr, _ := newConcurrencyTransport(hc.Transport, cfg.maxConcurrentGETs)
		hc.Transport = tr
	}

	c := &Client{
		env:              cfg.env,
		baseURL:          cfg.baseURL,
		httpClient:       hc,
		auth:             cfg.auth,
		timeout:          cfg.timeout,
		userAgent:        cfg.userAgent,
		headers:          headers,
		retry:            cfg.retry,
		logger:           cfg.logger,
		maxResponseBytes: cfg.maxResponseBytes,
		now:              cfg.now,
	}
	c.Customers = &CustomersService{client: c}
	c.Payments = &PaymentsService{
		Lean:   &LeanPaymentsService{client: c},
		client: c,
	}
	c.Installments = &InstallmentsService{client: c}
	c.CreditCards = &CreditCardsService{client: c}
	c.Subscriptions = &SubscriptionsService{client: c}
	c.PaymentLinks = &PaymentLinksService{client: c}
	c.Checkouts = &CheckoutsService{client: c}
	c.Pix = &PixService{
		Automatic: &PixAutomaticService{client: c},
		Recurring: &PixRecurringService{client: c},
		client:    c,
	}
	c.Transfers = &TransfersService{client: c}
	c.Bills = &BillsService{client: c}
	c.Anticipations = &AnticipationsService{client: c}
	c.Finance = &FinanceService{client: c}
	c.Invoices = &InvoicesService{client: c}
	c.FiscalInfo = &FiscalInfoService{client: c}
	c.Accounts = &AccountsService{client: c}
	c.MyAccount = &MyAccountService{client: c}
	c.Webhooks = &WebhooksService{client: c}
	c.Notifications = &NotificationsService{client: c}
	c.Dunnings = &DunningsService{client: c}
	c.CreditBureau = &CreditBureauService{client: c}
	c.Chargebacks = &ChargebacksService{client: c}
	c.MobileRecharges = &MobileRechargesService{client: c}
	c.Sandbox = &SandboxService{client: c}
	return c, nil
}

// validateAPIKeyEnvironment rejects documented Asaas API key prefixes that
// contradict env when no custom base URL is configured. Keys without a
// recognized prefix pass untouched, and the key value never appears in the
// returned error.
func validateAPIKeyEnvironment(env Environment, auth Authenticator) error {
	ak, ok := auth.(apiKeyAuth)
	if !ok || ak.key.IsZero() {
		return nil
	}
	raw := ak.key.Reveal()
	switch {
	case env == Production && strings.HasPrefix(raw, sandboxKeyPrefix):
		return fmt.Errorf("%w: sandbox API key cannot be used with production environment", ErrEnvironmentMismatch)
	case env == Sandbox && strings.HasPrefix(raw, productionKeyPrefix):
		return fmt.Errorf("%w: production API key cannot be used with sandbox environment", ErrEnvironmentMismatch)
	default:
		return nil
	}
}
