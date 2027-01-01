package hubspottest

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	hubspot "github.com/promovaweb/go-sdk/connectors/hubspot"
)

// TestServerObjectsCRUDAndRecording verifies built-in CRM object CRUD and request recording.
func TestServerObjectsCRUDAndRecording(t *testing.T) {
	t.Parallel()

	fixedNow := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	srv := NewServer(t,
		WithAccessToken(hubspot.NewSecret("pat-na1-secret-123")),
		WithClock(func() time.Time { return fixedNow }),
		WithRateLimit(100, 99, 10*time.Second),
	)
	srv.AddObject("contacts", hubspot.Object{
		ID:         "10",
		Properties: hubspot.NewProperties(map[string]string{"email": "ada@example.test"}),
	})
	srv.AddObject("contacts", hubspot.Object{
		ID:         "20",
		Properties: hubspot.NewProperties(map[string]string{"email": "grace@example.test"}),
	})

	client := srv.Client()

	created, resp, err := client.Contacts.Create(context.Background(), hubspot.CreateObjectParams{
		Properties: hubspot.NewProperties(map[string]string{"email": "linus@example.test"}),
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if resp.StatusCode != http.StatusCreated || !resp.RateLimit.Present || resp.RateLimit.Limit != 100 {
		t.Fatalf("unexpected response metadata: %+v", resp)
	}
	if _, ok := srv.Object("contacts", created.ID); !ok {
		t.Fatalf("created object %q missing from fake store", created.ID)
	}

	got, _, err := client.Contacts.Get(context.Background(), created.ID, hubspot.ObjectGetParams{})
	if err != nil || got.ID != created.ID {
		t.Fatalf("Get() = %+v, %v", got, err)
	}

	updated, _, err := client.Contacts.Update(context.Background(), created.ID, hubspot.UpdateObjectParams{
		Properties: hubspot.NewProperties(map[string]string{"firstname": "Linus"}),
	})
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if name, _ := updated.Properties.String("firstname"); name != "Linus" {
		t.Fatalf("firstname = %q, want Linus", name)
	}

	// List pagination across seeded + created contacts.
	page1, _, err := client.Contacts.List(context.Background(), hubspot.ObjectListParams{Limit: 2})
	if err != nil || len(page1.Results) != 2 || page1.NextCursor() == "" {
		t.Fatalf("List page 1 = %+v, %v", page1, err)
	}
	page2, _, err := client.Contacts.List(context.Background(), hubspot.ObjectListParams{Limit: 2, After: page1.NextCursor()})
	if err != nil || len(page2.Results) != 1 || page2.NextCursor() != "" {
		t.Fatalf("List page 2 = %+v, %v", page2, err)
	}

	if _, err := client.Contacts.Archive(context.Background(), created.ID); err != nil {
		t.Fatalf("Archive() error = %v", err)
	}
	if _, err := client.Contacts.Archive(context.Background(), created.ID); !errors.Is(err, hubspot.ErrNotFound) {
		t.Fatalf("second Archive() error = %v, want ErrNotFound", err)
	}

	reqs := srv.Requests()
	if len(reqs) != 7 {
		t.Fatalf("len(Requests) = %d, want 7", len(reqs))
	}
	srv.ResetRequests()
	if len(srv.Requests()) != 0 {
		t.Fatalf("ResetRequests did not clear requests")
	}
}

// TestServerOverridesAuthAndValidationErrors verifies overrides, auth checks, and strict validation.
func TestServerOverridesAuthAndValidationErrors(t *testing.T) {
	t.Parallel()

	srv := NewServer(t, WithAccessToken(hubspot.NewSecret("pat-na1-valid-token")), nil)

	// Wrong token returns 401.
	badClient, bcErr := hubspot.NewClient(
		hubspot.WithBaseURL(srv.URL()),
		hubspot.WithAccessToken(hubspot.NewSecret("pat-na1-wrong-token")),
		hubspot.WithRetry(hubspot.NoRetry()),
	)
	if bcErr != nil {
		t.Fatalf("NewClient() error = %v", bcErr)
	}
	if _, _, gErr := badClient.Contacts.Get(context.Background(), "1", hubspot.ObjectGetParams{}); !errors.Is(gErr, hubspot.ErrUnauthorized) {
		t.Fatalf("wrong token error = %v, want ErrUnauthorized", gErr)
	}

	// Custom override takes precedence.
	srv.HandleFunc("GET /crm/v3/owners", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"results": []any{}})
	})
	client := srv.Client()
	if owners, _, lErr := client.Owners.List(context.Background(), hubspot.OwnerListParams{}); lErr != nil || len(owners.Results) != 0 {
		t.Fatalf("Owners.List() = %+v, %v", owners, lErr)
	}

	// Invalid limit rejected by strict fake server.
	if _, _, lErr := client.Contacts.List(context.Background(), hubspot.ObjectListParams{Limit: 101}); !errors.Is(lErr, hubspot.ErrBadRequest) {
		t.Fatalf("limit=101 error = %v, want ErrBadRequest", lErr)
	}

	// Not found routes and methods.
	for _, tc := range []struct {
		method string
		path   string
		body   string
		want   int
	}{
		{http.MethodGet, "/unknown", "", http.StatusNotFound},
		{http.MethodGet, "/crm/v3/objects/contacts/1/extra", "", http.StatusNotFound},
		{http.MethodPut, "/crm/v3/objects/contacts", "{}", http.StatusMethodNotAllowed},
		{http.MethodPost, "/crm/v3/objects/contacts/1", "{}", http.StatusMethodNotAllowed},
		{http.MethodPost, "/crm/v3/objects/contacts", "{invalid", http.StatusBadRequest},
		{http.MethodPatch, "/crm/v3/objects/contacts/1", "{invalid", http.StatusBadRequest},
		{http.MethodPatch, "/crm/v3/objects/contacts/999", `{"properties":{}}`, http.StatusNotFound},
		{http.MethodGet, "/crm/v3/objects/contacts/999", "", http.StatusNotFound},
	} {
		req, err := http.NewRequestWithContext(context.Background(), tc.method, srv.URL()+tc.path, bytes.NewBufferString(tc.body))
		if err != nil {
			t.Fatalf("NewRequest: %v", err)
		}
		req.Header.Set("Authorization", "Bearer pat-na1-valid-token")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("%s %s: %v", tc.method, tc.path, err)
		}
		_ = resp.Body.Close()
		if resp.StatusCode != tc.want {
			t.Fatalf("%s %s status = %d, want %d", tc.method, tc.path, resp.StatusCode, tc.want)
		}
	}

	// Update object that initially had nil Properties map.
	srv.AddObject("contacts", hubspot.Object{ID: "77"})
	if _, _, err := client.Contacts.Update(context.Background(), "77", hubspot.UpdateObjectParams{
		Properties: hubspot.NewProperties(map[string]string{"email": "nilprops@example.test"}),
	}); err != nil {
		t.Fatalf("Update nil props object error = %v", err)
	}

	// Test ID collision loop in handleCreateObject.
	srv.AddObject("deals", hubspot.Object{ID: "1"})
	srv.AddObject("deals", hubspot.Object{ID: "2"})
	createdDeal, _, err := client.Deals.Create(context.Background(), hubspot.CreateObjectParams{
		Properties: hubspot.NewProperties(map[string]string{"dealname": "Collision"}),
	})
	if err != nil || createdDeal.ID == "1" || createdDeal.ID == "2" {
		t.Fatalf("Create deal collision = %+v, %v", createdDeal, err)
	}

	// Test read body error branch directly via httptest.ResponseRecorder.
	rec := httptest.NewRecorder()
	badReq := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/crm/v3/objects/contacts", errReader{})
	srv.serveHTTP(rec, badReq)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("bad body status = %d, want 400", rec.Code)
	}
	if cloneValues(nil) != nil {
		t.Fatal("cloneValues(nil) must return nil")
	}
	var e hubSpotErrorPayload
	if err := json.Unmarshal(rec.Body.Bytes(), &e); err != nil || e.Category != "VALIDATION_ERROR" {
		t.Fatalf("unexpected error payload: %s", rec.Body.String())
	}
}

// TestSignWebhookV3AndV2 verifies v3 and v2 webhook signature helpers.
func TestSignWebhookV3AndV2(t *testing.T) {
	t.Parallel()

	secret := hubspot.NewSecret("client-secret-test-value")
	payload := []byte(`[{"eventId":1,"subscriptionId":2,"portalId":3,"occurredAt":1700000000000,"subscriptionType":"contact.creation","attemptNumber":0,"objectId":501}]`)
	uri := "https://example.test/webhooks/hubspot?foo=a%3Ab"
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)

	h3 := SignWebhookV3(http.MethodPost, uri, payload, secret, now)
	events, err := hubspot.ParseWebhookEvents(http.MethodPost, uri, payload, h3, secret, hubspot.WithWebhookClock(func() time.Time { return now }))
	if err != nil || len(events) != 1 || events[0].ObjectID != 501 {
		t.Fatalf("ParseWebhookEvents() = %+v, %v", events, err)
	}

	// Zero time uses time.Now().
	h3Now := SignWebhookV3(http.MethodPost, uri, payload, secret, time.Time{})
	if err := hubspot.VerifyWebhookSignatureV3(http.MethodPost, uri, payload, h3Now, secret); err != nil {
		t.Fatalf("VerifyWebhookSignatureV3(now) error = %v", err)
	}

	// Legacy v2 signature.
	h2 := SignWebhookV2(http.MethodPost, uri, payload, secret)
	if err := hubspot.VerifyWebhookSignatureV2(http.MethodPost, uri, payload, h2, secret); err != nil {
		t.Fatalf("VerifyWebhookSignatureV2() error = %v", err)
	}
}

// TestServerClientDefaultTokenAndBadOption verifies default token setup and Fatalf on bad options.
func TestServerClientDefaultTokenAndBadOption(t *testing.T) {
	t.Parallel()

	srv := NewServer(t)
	if srv.Client() == nil {
		t.Fatal("Client() returned nil")
	}

	// Verify helper handles nil rate limit values gracefully.
	rec := httptest.NewRecorder()
	WriteRateLimitHeaders(rec, -1, -1, -1)
	if len(rec.Header()) != 0 {
		t.Fatalf("expected no headers for negative values, got %v", rec.Header())
	}

	// Verify cloneValues copies values.
	orig := url.Values{"k": {"v"}}
	cp := cloneValues(orig)
	cp.Set("k", "changed")
	if orig.Get("k") != "v" {
		t.Fatal("cloneValues did not deep copy")
	}

	// Verify Server.Client calls Fatalf on invalid option using a spy TB.
	spy := &fatalTB{TB: t}
	spySrv := NewServer(spy)
	func() {
		defer func() { _ = recover() }()
		_ = spySrv.Client(hubspot.WithTimeout(-1))
	}()
	if !spy.failed {
		t.Fatal("expected Server.Client to call Fatalf on invalid option")
	}

	// Trigger handleCreateObject on an object type with no seeded objects yet.
	c := srv.Client()
	if created, _, err := c.Companies.Create(context.Background(), hubspot.CreateObjectParams{
		Properties: hubspot.NewProperties(map[string]string{"name": "Acme"}),
	}); err != nil || created.ID == "" {
		t.Fatalf("Companies.Create() = %+v, %v", created, err)
	}
}

// fatalTB intercepts Fatalf calls to test helper failure paths deterministically.
type fatalTB struct {
	// TB embeds the underlying test helper.
	testing.TB
	// failed records whether Fatalf was called.
	failed bool
}

// Fatalf records failure and panics to halt execution like testing.T.Fatalf.
func (f *fatalTB) Fatalf(string, ...any) {
	f.failed = true
	panic("fatalTB")
}

// errReader always returns an I/O error to test body read error handling.
type errReader struct{}

// Read returns io.ErrUnexpectedEOF.
func (errReader) Read([]byte) (int, error) {
	return 0, io.ErrUnexpectedEOF
}
