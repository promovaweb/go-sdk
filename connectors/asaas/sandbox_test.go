//go:build sandbox

package asaas_test

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	asaas "github.com/promovaweb/go-sdk/connectors/asaas"
)

// Sandbox test environment variable names and shared constants.
const (
	// sandboxAPIKeyEnv holds the API key used exclusively by optional sandbox
	// integration tests.
	sandboxAPIKeyEnv = "ASAAS_SANDBOX_API_KEY" //nolint:gosec // environment variable name, not a credential
	// sandboxBaseURLEnv is checked to ensure no caller redirects sandbox tests
	// away from the official sandbox base URL.
	sandboxBaseURLEnv = "ASAAS_BASE_URL"
	// sandboxEnvironmentEnv is checked to ensure no caller points sandbox tests
	// at production.
	sandboxEnvironmentEnv = "ASAAS_ENVIRONMENT"
	// sandboxCleanupTimeout caps each cleanup DELETE call against the sandbox.
	sandboxCleanupTimeout = 15 * time.Second
	// sandboxRefundRetryBudget caps retries when Asaas sandbox asks to retry a
	// rejected refund request shortly after payment confirmation.
	sandboxRefundRetryBudget = 20 * time.Second
	// sandboxRefundRetryInterval is the pause between refund retry attempts.
	sandboxRefundRetryInterval = 2 * time.Second
	// sandboxGroupTimeout caps each sandbox test group so it completes within 60s.
	sandboxGroupTimeout = 58 * time.Second
	// sandboxCleanupAttempts is the maximum number of DELETE attempts on 5xx or
	// timeout during t.Cleanup.
	sandboxCleanupAttempts = 3
	// sandboxTestRef tags every resource created by sandbox tests.
	sandboxTestRef = "sdk-go-sandbox-test"
	// sandboxTestDesc describes resources created by sandbox tests.
	sandboxTestDesc = "Automated sandbox test from asaas-sdk-go"
	// sandboxTestCPF is a synthetic valid CPF used for test customers.
	sandboxTestCPF = "24971563792"
	// sandboxMinimalPNGBase64 is a valid 1x1 transparent PNG used for image uploads.
	sandboxMinimalPNGBase64 = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNkYAAAAAYAAjCB0C8AAAAASUVORK5CYII="
)

// validateSandboxTarget refuses any environment or base URL override that does
// not match [asaas.Sandbox]. Error messages never echo raw values.
func validateSandboxTarget(envVal, baseURLVal string) error {
	if trimmed := strings.TrimSpace(envVal); trimmed != "" {
		env, err := asaas.ParseEnvironment(trimmed)
		if err != nil || env != asaas.Sandbox {
			return fmt.Errorf("refusing to run sandbox tests: %s must be %q", sandboxEnvironmentEnv, asaas.Sandbox)
		}
	}
	if trimmed := strings.TrimSpace(baseURLVal); trimmed != "" {
		want := strings.TrimRight(asaas.Sandbox.BaseURL(), "/")
		got := strings.TrimRight(trimmed, "/")
		if !strings.EqualFold(got, want) {
			return fmt.Errorf("refusing to run sandbox tests: %s must match %s", sandboxBaseURLEnv, asaas.Sandbox.BaseURL())
		}
	}
	return nil
}

// newSandboxClient validates sandbox guards and builds an [*asaas.Client] locked
// to [asaas.Sandbox]. It skips the test when ASAAS_SANDBOX_API_KEY is unset and
// never prints credentials.
func newSandboxClient(t *testing.T) *asaas.Client {
	t.Helper()

	if err := validateSandboxTarget(os.Getenv(sandboxEnvironmentEnv), os.Getenv(sandboxBaseURLEnv)); err != nil {
		t.Fatal(err)
	}

	rawKey := strings.TrimSpace(os.Getenv(sandboxAPIKeyEnv))
	if rawKey == "" {
		t.Skipf("skipping sandbox test: %s is not set", sandboxAPIKeyEnv)
	}

	client, err := asaas.NewClient(
		asaas.WithEnvironment(asaas.Sandbox),
		asaas.WithAuth(asaas.APIKeyAuth(asaas.NewSecret(rawKey))),
		asaas.WithTimeout(15*time.Second),
		asaas.WithMaxConcurrentGETs(asaas.DefaultMaxConcurrentGETs),
	)
	if err != nil {
		t.Fatalf("NewClient(sandbox) error = %v", err)
	}
	return client
}

// isInsufficientPermission reports whether err is an HTTP 403 Asaas API error
// indicating the sandbox API key does not have permission for the endpoint.
func isInsufficientPermission(err error) bool {
	var apiErr *asaas.APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusForbidden {
		return false
	}
	if strings.EqualFold(apiErr.Code, "insufficient_permission") {
		return true
	}
	for _, item := range apiErr.Errors {
		if strings.EqualFold(item.Code, "insufficient_permission") {
			return true
		}
	}
	return false
}

// sandboxErrSummary formats err for test logs using non-sensitive metadata and
// the masked [*asaas.APIError.Error] description so failures are self-explanatory
// without exposing credentials or card numbers.
func sandboxErrSummary(err error) string {
	var apiErr *asaas.APIError
	if errors.As(err, &apiErr) {
		code := apiErr.Code
		if code == "" && len(apiErr.Errors) > 0 {
			code = apiErr.Errors[0].Code
		}
		return fmt.Sprintf("status=%d code=%s request_id=%s detail=%s", apiErr.StatusCode, code, apiErr.RequestID, apiErr.Error())
	}
	var decodeErr *asaas.ResponseDecodeError
	if errors.As(err, &decodeErr) {
		return decodeErr.Error()
	}
	return err.Error()
}

// isSandboxTransientError reports whether err is a sandbox-side timeout or
// HTTP 5xx server error. It never matches HTTP 4xx errors or decode errors.
func isSandboxTransientError(err error) bool {
	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return true
	}
	var apiErr *asaas.APIError
	return errors.As(err, &apiErr) && apiErr.StatusCode >= http.StatusInternalServerError
}

// checkSandboxErr skips the current test or subtest on HTTP 403
// insufficient_permission or transient sandbox timeout/5xx errors, and reports
// any other error (including 4xx and decode errors) with t.Errorf. It returns
// true when err is nil.
func checkSandboxErr(t *testing.T, op string, err error) bool {
	t.Helper()
	if err == nil {
		return true
	}
	if isInsufficientPermission(err) {
		t.Skipf("sandbox key lacks permission for %s (403 insufficient_permission)", op)
	}
	if isSandboxTransientError(err) {
		t.Skipf("sandbox transient error (timeout/5xx) on %s: %s", op, sandboxErrSummary(err))
	}
	t.Errorf("%s failed: %s", op, sandboxErrSummary(err))
	return false
}

// cleanupSandboxDelete retries a test-owned resource DELETE up to 3 times when
// the sandbox returns 5xx or times out. HTTP 404 is treated as already deleted.
func cleanupSandboxDelete(t *testing.T, ctx context.Context, op string, fn func(context.Context) error) {
	t.Helper()
	var lastErr error
	for attempt := 1; attempt <= sandboxCleanupAttempts; attempt++ {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.WithoutCancel(ctx), sandboxCleanupTimeout)
		err := fn(cleanupCtx)
		cleanupCancel()
		if err == nil || errors.Is(err, asaas.ErrNotFound) {
			return
		}
		lastErr = err
		if !isSandboxTransientError(err) {
			break
		}
	}
	t.Errorf("cleanup %s failed: %s", op, sandboxErrSummary(lastErr))
}

// isTransientRefundNotReady reports whether err is the Asaas HTTP 400
// invalid_action response asking the caller to try refunding again shortly.
// Because a 400 response rejected the request without refunding, retrying is
// safe.
func isTransientRefundNotReady(err error) bool {
	var apiErr *asaas.APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusBadRequest {
		return false
	}
	return apiErr.HasCode("invalid_action") && strings.Contains(apiErr.Error(), "Tente novamente em alguns instantes")
}

// retrySandboxRefund runs a refund call and, only when Asaas rejects it with
// HTTP 400 "Tente novamente em alguns instantes", retries for up to 20s before
// skipping with the masked reason.
func retrySandboxRefund(t *testing.T, ctx context.Context, op string, fn func() error) {
	t.Helper()
	deadline := time.Now().Add(sandboxRefundRetryBudget)
	for {
		err := fn()
		if err == nil {
			return
		}
		if !isTransientRefundNotReady(err) {
			checkSandboxErr(t, op, err)
			return
		}
		if time.Now().After(deadline) {
			t.Skipf("%s still temporarily unavailable after %s: %s", op, sandboxRefundRetryBudget, sandboxErrSummary(err))
		}
		timer := time.NewTimer(sandboxRefundRetryInterval)
		select {
		case <-ctx.Done():
			timer.Stop()
			t.Skipf("%s context ended while waiting for refund availability: %s", op, sandboxErrSummary(err))
		case <-timer.C:
		}
	}
}

// createSandboxCustomer creates a synthetic test customer with notifications
// disabled and complete fictional contact/address data, registering t.Cleanup
// to delete it even on failure.
func createSandboxCustomer(t *testing.T, ctx context.Context, client *asaas.Client) (string, bool) {
	t.Helper()
	notificationDisabled := true
	ref := sandboxTestRef
	email := "sandbox-test@example.com"
	address := "Av. Paulista"
	addressNumber := "1000"
	province := "Bela Vista"
	postalCode := "01310100"
	customer, _, err := client.Customers.Create(ctx, asaas.CustomerCreate{
		Name:                 "SDK Go Sandbox Test Customer",
		CPFCNPJ:              sandboxTestCPF,
		Email:                &email,
		Address:              &address,
		AddressNumber:        &addressNumber,
		Province:             &province,
		PostalCode:           &postalCode,
		NotificationDisabled: &notificationDisabled,
		ExternalReference:    &ref,
	})
	if !checkSandboxErr(t, "Customers.Create", err) {
		return "", false
	}
	customerID := customer.ID
	t.Cleanup(func() {
		cleanupSandboxDelete(t, ctx, "Customers.Delete", func(cleanupCtx context.Context) error {
			del, _, delErr := client.Customers.Delete(cleanupCtx, customerID)
			if delErr != nil {
				return delErr
			}
			if !del.Deleted {
				return errors.New("returned deleted=false")
			}
			return nil
		})
	})
	return customerID, true
}

// sandboxDueDate returns a future [asaas.Date] offset by days from today.
func sandboxDueDate(t *testing.T, days int) asaas.Date {
	t.Helper()
	due := time.Now().AddDate(0, 0, days)
	d, err := asaas.NewDate(due.Year(), due.Month(), due.Day())
	if err != nil {
		t.Fatalf("NewDate error = %v", err)
	}
	return d
}

// sandboxMoney returns a BRL [asaas.Money] amount from integer cents.
func sandboxMoney(t *testing.T, cents int64) asaas.Money {
	t.Helper()
	m, err := asaas.NewMoney(cents, asaas.BRL)
	if err != nil {
		t.Fatalf("NewMoney(%d) error = %v", cents, err)
	}
	return m
}

// sandboxMinimalPNGBytes returns a valid 1x1 PNG image for upload tests.
func sandboxMinimalPNGBytes(t *testing.T) []byte {
	t.Helper()
	raw, err := base64.StdEncoding.DecodeString(sandboxMinimalPNGBase64)
	if err != nil {
		t.Fatalf("decode minimal png: %v", err)
	}
	return raw
}

// sandboxTestCreditCard returns the Visa test credit card published in the
// official Asaas sandbox documentation.
func sandboxTestCreditCard() asaas.CreditCard {
	return asaas.CreditCard{
		HolderName:  "SDK GO TESTE",
		Number:      "4539656048392220",
		ExpiryMonth: "12",
		ExpiryYear:  "2030",
		CCV:         "123",
	}
}

// sandboxTestHolderInfo returns synthetic cardholder information for Asaas
// sandbox credit card tests.
func sandboxTestHolderInfo() asaas.CreditCardHolderInfo {
	return asaas.CreditCardHolderInfo{
		Name:          "SDK Go Sandbox Test",
		Email:         "sandbox-test@example.com",
		CPFCNPJ:       sandboxTestCPF,
		PostalCode:    "01001000",
		AddressNumber: "100",
		Phone:         "1130000000",
	}
}

// TestSandboxRejectsNonSandboxTarget proves that sandbox tests refuse
// production or custom URLs before any network request can occur.
func TestSandboxRejectsNonSandboxTarget(t *testing.T) {
	t.Parallel()

	sandboxURL := asaas.Sandbox.BaseURL()
	cases := []struct {
		name    string
		envVal  string
		baseURL string
		wantErr bool
	}{
		{name: "empty_overrides_allowed"},
		{name: "explicit_sandbox_env", envVal: "sandbox"},
		{name: "explicit_sandbox_url", baseURL: sandboxURL},
		{name: "explicit_sandbox_url_trailing_slash", baseURL: sandboxURL + "/"},
		{name: "production_env_rejected", envVal: "production", wantErr: true},
		{name: "unknown_env_rejected", envVal: "staging", wantErr: true},
		{name: "production_url_rejected", baseURL: asaas.Production.BaseURL(), wantErr: true},
		{name: "custom_url_rejected", baseURL: "https://other.example/v1", wantErr: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := validateSandboxTarget(tc.envVal, tc.baseURL)
			if tc.wantErr && err == nil {
				t.Fatalf("validateSandboxTarget(%q, %q) = nil, want error", tc.envVal, tc.baseURL)
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("validateSandboxTarget(%q, %q) error = %v, want nil", tc.envVal, tc.baseURL, err)
			}
			if err != nil && tc.baseURL != "" && strings.Contains(err.Error(), "other.example") {
				t.Fatalf("error leaked raw base URL: %v", err)
			}
		})
	}
}

// TestSandboxSmoke runs a read-only smoke check against the real Asaas sandbox
// when ASAAS_SANDBOX_API_KEY is set, and skips cleanly otherwise.
func TestSandboxSmoke(t *testing.T) {
	client := newSandboxClient(t)

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	_, resp, err := client.Customers.List(ctx, asaas.CustomerListOptions{
		ListOptions: asaas.ListOptions{Limit: 1},
	})
	if !checkSandboxErr(t, "Customers.List", err) {
		return
	}
	if resp.StatusCode != http.StatusOK {
		t.Errorf("sandbox Customers.List status = %d, want 200", resp.StatusCode)
	}
}

// TestSandboxRead exercises read-only endpoints across sandbox services. Each
// endpoint runs in its own subtest so a 403 insufficient_permission response
// skips only that endpoint while real failures report with t.Errorf.
func TestSandboxRead(t *testing.T) {
	client := newSandboxClient(t)

	ctx, cancel := context.WithTimeout(t.Context(), sandboxGroupTimeout)
	defer cancel()

	limit := asaas.ListOptions{Limit: 3}
	checks := []struct {
		name string
		run  func() error
	}{
		{
			name: "Customers.List",
			run: func() error {
				_, _, err := client.Customers.List(ctx, asaas.CustomerListOptions{ListOptions: limit})
				return err
			},
		},
		{
			name: "Payments.List",
			run: func() error {
				_, _, err := client.Payments.List(ctx, asaas.PaymentListOptions{ListOptions: limit})
				return err
			},
		},
		{
			name: "Payments.Limits",
			run: func() error {
				_, _, err := client.Payments.Limits(ctx)
				return err
			},
		},
		{
			name: "Installments.List",
			run: func() error {
				_, _, err := client.Installments.List(ctx, limit)
				return err
			},
		},
		{
			name: "Subscriptions.List",
			run: func() error {
				_, _, err := client.Subscriptions.List(ctx, asaas.SubscriptionListOptions{ListOptions: limit})
				return err
			},
		},
		{
			name: "PaymentLinks.List",
			run: func() error {
				_, _, err := client.PaymentLinks.List(ctx, asaas.PaymentLinkListOptions{ListOptions: limit})
				return err
			},
		},
		{
			name: "Transfers.List",
			run: func() error {
				_, _, err := client.Transfers.List(ctx, asaas.TransferListOptions{})
				return err
			},
		},
		{
			name: "Finance.Balance",
			run: func() error {
				_, _, err := client.Finance.Balance(ctx)
				return err
			},
		},
		{
			name: "Finance.ListTransactions",
			run: func() error {
				_, _, err := client.Finance.ListTransactions(ctx, asaas.FinancialTransactionListOptions{})
				return err
			},
		},
		{
			name: "Finance.PaymentStatistics",
			run: func() error {
				_, _, err := client.Finance.PaymentStatistics(ctx, asaas.PaymentStatisticsOptions{})
				return err
			},
		},
		{
			name: "Accounts.List",
			run: func() error {
				_, _, err := client.Accounts.List(ctx, asaas.AccountListOptions{ListOptions: limit})
				return err
			},
		},
		{
			name: "Webhooks.List",
			run: func() error {
				_, _, err := client.Webhooks.List(ctx, limit)
				return err
			},
		},
		{
			name: "MyAccount.GetStatus",
			run: func() error {
				_, _, err := client.MyAccount.GetStatus(ctx)
				return err
			},
		},
		{
			name: "MyAccount.GetFees",
			run: func() error {
				_, _, err := client.MyAccount.GetFees(ctx)
				return err
			},
		},
		{
			name: "MyAccount.GetAccountNumber",
			run: func() error {
				_, _, err := client.MyAccount.GetAccountNumber(ctx)
				return err
			},
		},
		{
			name: "MyAccount.GetCommercialInfo",
			run: func() error {
				_, _, err := client.MyAccount.GetCommercialInfo(ctx)
				return err
			},
		},
		{
			name: "MyAccount.ListWallets",
			run: func() error {
				_, _, err := client.MyAccount.ListWallets(ctx)
				return err
			},
		},
		{
			name: "MyAccount.ListDocuments",
			run: func() error {
				_, _, err := client.MyAccount.ListDocuments(ctx)
				return err
			},
		},
	}

	for _, tc := range checks {
		t.Run(tc.name, func(t *testing.T) {
			checkSandboxErr(t, tc.name, tc.run())
		})
	}
}
