package asaas_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/connectors/asaas"
	"github.com/promovaweb/go-sdk/connectors/asaas/asaastest"
)

// TestCustomersCRUDAndActions verifies all 7 Asaas Customers operations:
// Create, Get, List, All, Update (PUT), Delete, Restore, and
// ListNotifications / AllNotifications.
func TestCustomersCRUDAndActions(t *testing.T) {
	t.Parallel()

	srv := asaastest.NewServer(t, asaastest.WithAPIKey("test_key_123"))
	client, err := srv.Client(asaas.WithApplicationName("billing-app/1.0"))
	if err != nil {
		t.Fatalf("Client: %v", err)
	}

	ctx := context.Background()

	// Create with explicit false/empty pointers to verify optional pointer encoding.
	created, resp, err := client.Customers.Create(ctx, asaas.CustomerCreate{
		Name:                 "Maria Silva",
		CPFCNPJ:              "12345678909",
		Email:                new("maria@example.com"),
		ExternalReference:    new("ext-001"),
		NotificationDisabled: new(false),
		ForeignCustomer:      new(false),
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Create status = %d, want 200", resp.StatusCode)
	}
	if created.ID == "" || created.Name != "Maria Silva" || created.PersonType != asaas.PersonTypeIndividual {
		t.Fatalf("unexpected created customer: %+v", created)
	}
	if !created.DateCreated.IsValid() {
		t.Fatal("expected valid DateCreated")
	}

	// Verify the sent JSON included explicit false fields and omitted nil fields.
	reqs := srv.Requests()
	var sentCreate map[string]any
	if unmarshalErr := json.Unmarshal(reqs[0].Body, &sentCreate); unmarshalErr != nil {
		t.Fatalf("unmarshal create body: %v", unmarshalErr)
	}
	if _, ok := sentCreate["notificationDisabled"]; !ok {
		t.Fatal("expected explicit false notificationDisabled in JSON")
	}
	if _, ok := sentCreate["observations"]; ok {
		t.Fatal("expected nil observations to be omitted from JSON")
	}
	if gotUA := reqs[0].Header.Get("User-Agent"); gotUA != "billing-app/1.0 asaas-go/"+asaas.Version {
		t.Fatalf("User-Agent = %q", gotUA)
	}

	// Get.
	got, _, err := client.Customers.Get(ctx, created.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.ID != created.ID || got.Email != "maria@example.com" {
		t.Fatalf("Get = %+v", got)
	}

	// Update via PUT with explicit empty string to clear a field.
	updated, _, err := client.Customers.Update(ctx, created.ID, asaas.CustomerUpdate{
		Name:         new("Maria Oliveira"),
		Observations: new(""),
	})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if updated.Name != "Maria Oliveira" {
		t.Fatalf("Update Name = %q, want Maria Oliveira", updated.Name)
	}
	updateReq := srv.Requests()[2]
	if updateReq.Method != http.MethodPut {
		t.Fatalf("Update method = %s, want PUT", updateReq.Method)
	}
	var sentUpdate map[string]any
	if unmarshalErr := json.Unmarshal(updateReq.Body, &sentUpdate); unmarshalErr != nil {
		t.Fatalf("unmarshal update body: %v", unmarshalErr)
	}
	if val, ok := sentUpdate["observations"]; !ok || val != "" {
		t.Fatalf("expected explicit empty observations in PUT body, got %v (present=%v)", val, ok)
	}
	if _, ok := sentUpdate["email"]; ok {
		t.Fatal("expected nil email to be omitted in PUT body")
	}

	// List with filters.
	page, _, err := client.Customers.List(ctx, asaas.CustomerListOptions{
		ListOptions:       asaas.ListOptions{Limit: 10},
		ExternalReference: "ext-001",
	})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if page.TotalCount != 1 || len(page.Data) != 1 || page.Data[0].ID != created.ID {
		t.Fatalf("List = %+v", page)
	}

	// Delete.
	delRes, _, err := client.Customers.Delete(ctx, created.ID)
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if !delRes.Deleted || delRes.ID != created.ID {
		t.Fatalf("DeleteResult = %+v", delRes)
	}

	// Restore.
	restored, _, err := client.Customers.Restore(ctx, created.ID)
	if err != nil {
		t.Fatalf("Restore: %v", err)
	}
	if restored.Deleted || restored.ID != created.ID {
		t.Fatalf("Restore = %+v", restored)
	}
}

// TestCustomersNotificationsAndAll verifies GET /v3/customers/{id}/notifications
// and lazy All / AllNotifications iteration across multiple pages.
func TestCustomersNotificationsAndAll(t *testing.T) {
	t.Parallel()

	srv := asaastest.NewServer(t,
		asaastest.WithCustomers(
			asaas.Customer{ID: "cus_001", Name: "Alice", CPFCNPJ: "11111111111"},
			asaas.Customer{ID: "cus_002", Name: "Bruno", CPFCNPJ: "22222222222"},
			asaas.Customer{ID: "cus_003", Name: "Carla", CPFCNPJ: "33333333333"},
		),
		asaastest.WithNotifications("cus_001",
			asaas.CustomerNotification{ID: "not_1", Customer: "cus_001", Enabled: true, Event: asaas.NotificationEventPaymentCreated},
			asaas.CustomerNotification{ID: "not_2", Customer: "cus_001", Enabled: true, Event: asaas.NotificationEvent("FUTURE_EVENT")},
		),
	)
	client, err := srv.Client()
	if err != nil {
		t.Fatalf("Client: %v", err)
	}

	var customerIDs []string
	for c, err := range client.Customers.All(context.Background(), asaas.CustomerListOptions{
		ListOptions: asaas.ListOptions{Limit: 2},
	}) {
		if err != nil {
			t.Fatalf("All: %v", err)
		}
		customerIDs = append(customerIDs, c.ID)
	}
	if len(customerIDs) != 3 {
		t.Fatalf("All returned %d customers, want 3", len(customerIDs))
	}

	var notifEvents []asaas.NotificationEvent
	for n, err := range client.Customers.AllNotifications(context.Background(), "cus_001", asaas.ListOptions{Limit: 1}) {
		if err != nil {
			t.Fatalf("AllNotifications: %v", err)
		}
		notifEvents = append(notifEvents, n.Event)
	}
	if len(notifEvents) != 2 || notifEvents[1] != asaas.NotificationEvent("FUTURE_EVENT") {
		t.Fatalf("AllNotifications events = %v", notifEvents)
	}
}

// TestCustomersUnknownEnumAndPathEscaping verifies that unknown string enum
// values decode without error, IDs with slashes or spaces are escaped, and
// empty/dot IDs fail locally before sending HTTP requests.
func TestCustomersUnknownEnumAndPathEscaping(t *testing.T) {
	t.Parallel()

	var gotRawPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotRawPath = r.URL.EscapedPath()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"object":"customer","id":"cus_a/b c","name":"Test","personType":"ESTRANGEIRO","dateCreated":"2026-12-31"}`))
	}))
	defer srv.Close()

	client, err := asaas.NewClient(asaas.WithBaseURL(srv.URL+"/v3"), asaas.WithRetry(asaas.NoRetry()))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	c, _, err := client.Customers.Get(context.Background(), "cus_a/b c")
	if err != nil {
		t.Fatalf("Get escaped ID: %v", err)
	}
	if gotRawPath != "/v3/customers/cus_a%2Fb%20c" {
		t.Fatalf("EscapedPath = %q, want /v3/customers/cus_a%%2Fb%%20c", gotRawPath)
	}
	if c.PersonType != asaas.PersonType("ESTRANGEIRO") {
		t.Fatalf("PersonType = %q, want ESTRANGEIRO", c.PersonType)
	}

	for _, badID := range []string{"", ".", ".."} {
		if _, _, err := client.Customers.Get(context.Background(), badID); err == nil {
			t.Fatalf("expected local error for invalid id %q", badID)
		}
	}
}

// TestCustomersWritesNeverRetryOn5xxOrConnectionDrop proves that Create,
// Update, Delete, and Restore never retry automatically, even when RetryPolicy
// allows multiple attempts and the server fails with 503 or drops the
// connection.
func TestCustomersWritesNeverRetryOn5xxOrConnectionDrop(t *testing.T) {
	t.Parallel()

	policy := asaas.RetryPolicy{
		MaxAttempts: 4,
		MinDelay:    time.Millisecond,
		MaxDelay:    5 * time.Millisecond,
	}

	t.Run("503 service unavailable", func(t *testing.T) {
		t.Parallel()
		var calls atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			calls.Add(1)
			w.WriteHeader(http.StatusServiceUnavailable)
		}))
		defer srv.Close()

		client, err := asaas.NewClient(asaas.WithBaseURL(srv.URL+"/v3"), asaas.WithRetry(policy))
		if err != nil {
			t.Fatalf("NewClient: %v", err)
		}

		_, _, err = client.Customers.Create(context.Background(), asaas.CustomerCreate{Name: "Ana", CPFCNPJ: "12345678909"})
		if !errors.Is(err, asaas.ErrServer) {
			t.Fatalf("Create err = %v, want ErrServer", err)
		}
		if got := calls.Load(); got != 1 {
			t.Fatalf("Create calls = %d, want 1", got)
		}

		calls.Store(0)
		_, _, err = client.Customers.Update(context.Background(), "cus_1", asaas.CustomerUpdate{Name: new("Ana")})
		if !errors.Is(err, asaas.ErrServer) || calls.Load() != 1 {
			t.Fatalf("Update err=%v calls=%d, want ErrServer and 1 call", err, calls.Load())
		}

		calls.Store(0)
		_, _, err = client.Customers.Delete(context.Background(), "cus_1")
		if !errors.Is(err, asaas.ErrServer) || calls.Load() != 1 {
			t.Fatalf("Delete err=%v calls=%d, want ErrServer and 1 call", err, calls.Load())
		}

		calls.Store(0)
		_, _, err = client.Customers.Restore(context.Background(), "cus_1")
		if !errors.Is(err, asaas.ErrServer) || calls.Load() != 1 {
			t.Fatalf("Restore err=%v calls=%d, want ErrServer and 1 call", err, calls.Load())
		}
	})

	t.Run("connection drop mid-response", func(t *testing.T) {
		t.Parallel()
		var calls atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			calls.Add(1)
			hj, ok := w.(http.Hijacker)
			if !ok {
				t.Error("ResponseWriter does not support Hijacker")
				return
			}
			conn, _, err := hj.Hijack()
			if err == nil {
				_ = conn.Close()
			}
		}))
		defer srv.Close()

		client, err := asaas.NewClient(asaas.WithBaseURL(srv.URL+"/v3"), asaas.WithRetry(policy))
		if err != nil {
			t.Fatalf("NewClient: %v", err)
		}

		_, _, err = client.Customers.Create(context.Background(), asaas.CustomerCreate{Name: "Ana", CPFCNPJ: "12345678909"})
		if err == nil {
			t.Fatal("expected error on dropped connection")
		}
		if got := calls.Load(); got != 1 {
			t.Fatalf("Create calls on dropped connection = %d, want 1", got)
		}
	})
}
