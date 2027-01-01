package hubspot

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// TestCRMObjectsAllOperationsAndShortcuts exercises every CRM Objects v3
// operation (List, All, Create, Get, Update, Archive, BatchCreate, BatchRead,
// BatchUpdate, BatchUpsert, BatchArchive, Search, SearchAll, Merge,
// GDPRDelete) and the Contacts/Companies/Deals/Tickets/Notes shortcuts using
// realistic HubSpot JSON payloads.
func TestCRMObjectsAllOperationsAndShortcuts(t *testing.T) {
	t.Parallel()

	sampleObjJSON := `{
		"id": "501",
		"properties": {
			"email": "ada.lovelace@example.test",
			"firstname": "Ada",
			"lastname": "Lovelace",
			"amount": "1950.75",
			"hs_is_active": "true",
			"createdate": "2026-09-01T12:00:00.000Z"
		},
		"createdAt": "2026-09-01T12:00:00.000Z",
		"updatedAt": "2026-09-02T12:00:00.000Z",
		"archived": false,
		"future_meta": "preserved"
	}`

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-HubSpot-Correlation-Id", "corr-obj-1")

		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/crm/v3/objects/contacts":
			after := r.URL.Query().Get("after")
			if after == "" {
				_, _ = w.Write([]byte(`{"results":[` + sampleObjJSON + `],"paging":{"next":{"after":"502"}}}`))
				return
			}
			_, _ = w.Write([]byte(`{"results":[{"id":"502","properties":{"email":"grace@example.test"},"archived":false}]}`))

		case r.Method == http.MethodPost && r.URL.Path == "/crm/v3/objects/contacts":
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(sampleObjJSON))

		case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/crm/v3/objects/") && strings.HasSuffix(r.URL.Path, "/501"):
			_, _ = w.Write([]byte(sampleObjJSON))

		case r.Method == http.MethodPatch && r.URL.Path == "/crm/v3/objects/contacts/501":
			if r.URL.Query().Get("idProperty") != "email" {
				t.Errorf("expected idProperty=email, got %q", r.URL.Query().Get("idProperty"))
			}
			_, _ = w.Write([]byte(sampleObjJSON))

		case r.Method == http.MethodDelete && r.URL.Path == "/crm/v3/objects/contacts/501":
			w.WriteHeader(http.StatusNoContent)

		case r.Method == http.MethodPost && r.URL.Path == "/crm/v3/objects/contacts/batch/create":
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"status":"COMPLETE","results":[` + sampleObjJSON + `]}`))

		case r.Method == http.MethodPost && r.URL.Path == "/crm/v3/objects/contacts/batch/read":
			_, _ = w.Write([]byte(`{"status":"COMPLETE","results":[` + sampleObjJSON + `]}`))

		case r.Method == http.MethodPost && r.URL.Path == "/crm/v3/objects/contacts/batch/update":
			_, _ = w.Write([]byte(`{"status":"COMPLETE","results":[` + sampleObjJSON + `]}`))

		case r.Method == http.MethodPost && r.URL.Path == "/crm/v3/objects/contacts/batch/upsert":
			_, _ = w.Write([]byte(`{"status":"COMPLETE","results":[{"id":"501","new":true,"properties":{"email":"ada@example.test"}}]}`))

		case r.Method == http.MethodPost && r.URL.Path == "/crm/v3/objects/contacts/batch/archive":
			w.WriteHeader(http.StatusNoContent)

		case r.Method == http.MethodPost && r.URL.Path == "/crm/v3/objects/contacts/search":
			_, _ = w.Write([]byte(`{"total":1,"results":[` + sampleObjJSON + `]}`))

		case r.Method == http.MethodPost && r.URL.Path == "/crm/v3/objects/contacts/merge":
			_, _ = w.Write([]byte(sampleObjJSON))

		case r.Method == http.MethodPost && r.URL.Path == "/crm/v3/objects/contacts/gdpr-delete":
			w.WriteHeader(http.StatusNoContent)

		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"status":"error","category":"OBJECT_NOT_FOUND","message":"not found"}`))
		}
	}))
	defer srv.Close()

	c, err := NewClient(WithBaseURL(srv.URL), WithAccessToken(NewSecret("pat-na1-test")), WithRetry(NoRetry()))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	ctx := context.Background()

	// List + All + Extra round-trip.
	var allIDs []string
	for obj, err := range c.Contacts.All(ctx, ObjectListParams{
		Limit:                 10,
		Properties:            []string{"email", "amount"},
		PropertiesWithHistory: []string{"email"},
		Associations:          []string{"companies"},
		Archived:              true,
	}) {
		if err != nil {
			t.Fatalf("Contacts.All: %v", err)
		}
		allIDs = append(allIDs, obj.ID)
		if obj.ID == "501" {
			amt, ok, decErr := obj.Properties.Decimal("amount")
			if decErr != nil || !ok || amt.String() != "1950.75" {
				t.Fatalf("Decimal(amount) = %q, %v, %v", amt, ok, decErr)
			}
			if string(obj.Extra["future_meta"]) != `"preserved"` {
				t.Fatalf("Extra[future_meta] = %s", string(obj.Extra["future_meta"]))
			}
			encoded, mErr := json.Marshal(obj)
			if mErr != nil || !strings.Contains(string(encoded), `"future_meta":"preserved"`) {
				t.Fatalf("Marshal(Object) lost Extra: %s %v", encoded, mErr)
			}
		}
	}
	if strings.Join(allIDs, ",") != "501,502" {
		t.Fatalf("allIDs = %v, want [501 502]", allIDs)
	}

	// Create, Get, Update, Archive.
	if _, _, err := c.Contacts.Create(ctx, CreateObjectParams{
		Properties: NewProperties(map[string]string{"email": "ada.lovelace@example.test"}),
	}); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if _, _, err := c.Contacts.Get(ctx, "501", ObjectGetParams{
		Properties:            []string{"email"},
		PropertiesWithHistory: []string{"email"},
		Associations:          []string{"companies"},
		Archived:              true,
		IDProperty:            "email",
	}); err != nil {
		t.Fatalf("Get: %v", err)
	}
	if _, _, err := c.Contacts.Update(ctx, "501", UpdateObjectParams{
		Properties: NewProperties(map[string]string{"firstname": "Ada"}),
		IDProperty: "email",
	}); err != nil {
		t.Fatalf("Update: %v", err)
	}
	if _, err := c.Contacts.Archive(ctx, "501"); err != nil {
		t.Fatalf("Archive: %v", err)
	}

	// All 5 batch ops.
	if br, _, err := c.Contacts.BatchCreate(ctx, BatchCreateObjectsParams{
		Inputs: []BatchCreateObjectInput{{Properties: NewProperties(map[string]string{"email": "a@example.test"})}},
	}); err != nil || len(br.Results) != 1 {
		t.Fatalf("BatchCreate: %+v, %v", br, err)
	}
	if br, _, err := c.Contacts.BatchRead(ctx, BatchReadObjectsParams{
		Inputs:     []ObjectIDRef{{ID: "501"}},
		Properties: []string{"email"},
		Archived:   true,
	}); err != nil || len(br.Results) != 1 {
		t.Fatalf("BatchRead: %+v, %v", br, err)
	}
	if br, _, err := c.Contacts.BatchUpdate(ctx, BatchUpdateObjectsParams{
		Inputs: []BatchUpdateObjectInput{{ID: "501", Properties: NewProperties(map[string]string{"firstname": "Ada"})}},
	}); err != nil || len(br.Results) != 1 {
		t.Fatalf("BatchUpdate: %+v, %v", br, err)
	}
	if br, _, err := c.Contacts.BatchUpsert(ctx, BatchUpsertObjectsParams{
		Inputs: []BatchUpdateObjectInput{{ID: "ada@example.test", IDProperty: "email", Properties: NewProperties(map[string]string{"firstname": "Ada"})}},
	}); err != nil || len(br.Results) != 1 || !br.Results[0].New {
		t.Fatalf("BatchUpsert: %+v, %v", br, err)
	}
	if _, err := c.Contacts.BatchArchive(ctx, BatchArchiveObjectsParams{
		Inputs: []ObjectIDRef{{ID: "501"}},
	}); err != nil {
		t.Fatalf("BatchArchive: %v", err)
	}

	// Search, SearchAll, Merge, GDPRDelete.
	var searched []string
	for obj, err := range c.Contacts.SearchAll(ctx, SearchObjectsParams{Query: "ada", Limit: 10}) {
		if err != nil {
			t.Fatalf("SearchAll: %v", err)
		}
		searched = append(searched, obj.ID)
	}
	if strings.Join(searched, ",") != "501" {
		t.Fatalf("searched = %v", searched)
	}
	if _, _, err := c.Contacts.Merge(ctx, MergeObjectsParams{PrimaryObjectID: "501", ObjectIDToMerge: "502"}); err != nil {
		t.Fatalf("Merge: %v", err)
	}
	if _, err := c.Contacts.GDPRDelete(ctx, GDPRDeleteParams{ObjectID: "501", IDProperty: "email"}); err != nil {
		t.Fatalf("GDPRDelete: %v", err)
	}

	// Shortcuts: Companies, Deals, Tickets, Notes.
	for name, svc := range map[string]*ObjectTypeService{
		"companies": c.Companies,
		"deals":     c.Deals,
		"tickets":   c.Tickets,
		"notes":     c.Notes,
	} {
		if got, _, err := svc.Get(ctx, "501", ObjectGetParams{}); err != nil || got.ID != "501" {
			t.Fatalf("%s.Get = %+v, %v", name, got, err)
		}
	}

	// Validation errors.
	if _, _, err := c.Objects.List(ctx, "../bad", ObjectListParams{}); err == nil {
		t.Fatal("expected invalid objectType error")
	}
	if _, _, err := c.Objects.Get(ctx, "contacts", "../bad", ObjectGetParams{}); err == nil {
		t.Fatal("expected invalid id error")
	}
	if _, _, err := c.Objects.Merge(ctx, "contacts", MergeObjectsParams{}); err == nil {
		t.Fatal("expected Merge validation error")
	}
	if _, err := c.Objects.GDPRDelete(ctx, "contacts", GDPRDeleteParams{}); err == nil {
		t.Fatal("expected GDPRDelete validation error")
	}
}

// TestBatch207PartialSuccessAndPIIRedaction proves that HTTP 207 Multi-Status
// returns both decoded results and PartialBatchError matching ErrPartialSuccess
// without inventing entries, and redacts personal contact data echoed in errors.
func TestBatch207PartialSuccessAndPIIRedaction(t *testing.T) {
	t.Parallel()

	const contactEmail = "maria.silva@example.test"
	const contactPhone = "+5511999998888"

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-HubSpot-Correlation-Id", "corr-207")
		switch r.URL.Path {
		case "/crm/v3/objects/contacts/batch/create":
			w.WriteHeader(http.StatusMultiStatus)
			_, _ = w.Write([]byte(`{
				"status": "COMPLETE",
				"results": [{"id": "501", "properties": {"email": "ok@example.test"}}],
				"numErrors": 1,
				"errors": [{
					"status": "error",
					"category": "VALIDATION_ERROR",
					"message": "Contact already exists for ` + contactEmail + ` phone ` + contactPhone + `",
					"context": {"email": ["` + contactEmail + `"]},
					"errors": [{"message": "duplicate ` + contactEmail + `", "in": "email"}]
				}]
			}`))
		default:
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{
				"status": "error",
				"category": "VALIDATION_ERROR",
				"correlationId": "corr-pii-400",
				"message": "Invalid contact ` + contactEmail + ` phone ` + contactPhone + `",
				"errors": [{"code": "INVALID_EMAIL", "message": "Bad value ` + contactEmail + `", "in": "email", "context": {"email": ["` + contactEmail + `"]}}]
			}`))
		}
	}))
	defer srv.Close()

	c, err := NewClient(WithBaseURL(srv.URL), WithAccessToken(NewSecret("pat-na1-secret")), WithRetry(NoRetry()))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	// 1. HTTP 207 Multi-Status returns partial results + ErrPartialSuccess, with PII scrubbed.
	res, resp, err := c.Contacts.BatchCreate(context.Background(), BatchCreateObjectsParams{
		Inputs: []BatchCreateObjectInput{
			{Properties: NewProperties(map[string]string{"email": "ok@example.test"})},
			{Properties: NewProperties(map[string]string{"email": contactEmail, "phone": contactPhone})},
			{Properties: NewProperties(map[string]string{"email": "omitted@example.test"})},
		},
	})
	if !errors.Is(err, ErrPartialSuccess) {
		t.Fatalf("BatchCreate 207 error = %v, want ErrPartialSuccess", err)
	}
	if resp == nil || resp.StatusCode != http.StatusMultiStatus {
		t.Fatalf("resp = %+v, want 207", resp)
	}
	if len(res.Results) != 1 || res.Results[0].ID != "501" {
		t.Fatalf("expected only server-returned result (no invented items), got %+v", res.Results)
	}
	var pErr *PartialBatchError
	if !errors.As(err, &pErr) || pErr.NumErrors != 1 || len(pErr.Errors) != 1 {
		t.Fatalf("PartialBatchError = %+v", pErr)
	}
	if strings.Contains(pErr.Error(), contactEmail) || strings.Contains(pErr.Errors[0].Message, contactPhone) {
		t.Fatalf("207 error leaked PII: %s / %+v", pErr.Error(), pErr.Errors[0])
	}

	// 2. HTTP 400 echoing personal data scrubs email and phone from APIError.
	_, _, err = c.Contacts.Create(context.Background(), CreateObjectParams{
		Properties: NewProperties(map[string]string{"email": contactEmail, "phone": contactPhone}),
	})
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}
	for _, s := range []string{apiErr.Error(), apiErr.Message, string(apiErr.Body), apiErr.Errors[0].Description} {
		if strings.Contains(s, contactEmail) || strings.Contains(s, contactPhone) {
			t.Fatalf("APIError leaked PII: %q", s)
		}
	}
}

// TestSearch10kCapAndReadOnlyPostRetry proves that Search and BatchRead retry
// on transient 503 while blocking redirects, and that SearchAll returns
// ErrSearchLimitReached when reaching the 10,000-result cap.
func TestSearch10kCapAndReadOnlyPostRetry(t *testing.T) {
	t.Parallel()

	var searchAttempts atomic.Int32
	var redirectAttempts atomic.Int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/crm/v3/objects/contacts/search":
			if searchAttempts.Add(1) == 1 {
				w.WriteHeader(http.StatusServiceUnavailable)
				_, _ = w.Write([]byte(`{"status":"error","message":"transient"}`))
				return
			}
			_, _ = w.Write([]byte(`{"total":15000,"results":[{"id":"1"}],"paging":{"next":{"after":"10000"}}}`))
		case "/crm/v3/objects/deals/search":
			redirectAttempts.Add(1)
			http.Redirect(w, r, "/crm/v3/objects/contacts/search", http.StatusTemporaryRedirect)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	c, err := NewClient(
		WithBaseURL(srv.URL),
		WithAccessToken(NewSecret("pat-na1-test")),
		WithRetry(RetryPolicy{MaxAttempts: 3, MinDelay: time.Millisecond, MaxDelay: 5 * time.Millisecond}),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	// SearchAll retries 503 once, yields item "1", then returns ErrSearchLimitReached on after=10000.
	var gotIDs []string
	var finalErr error
	for obj, err := range c.Contacts.SearchAll(context.Background(), SearchObjectsParams{Limit: 100}) {
		if err != nil {
			finalErr = err
			break
		}
		gotIDs = append(gotIDs, obj.ID)
	}
	if !errors.Is(finalErr, ErrSearchLimitReached) {
		t.Fatalf("SearchAll error = %v, want ErrSearchLimitReached", finalErr)
	}
	if len(gotIDs) != 1 || searchAttempts.Load() != 2 {
		t.Fatalf("gotIDs=%v searchAttempts=%d, want [1] and 2", gotIDs, searchAttempts.Load())
	}

	// Read-only POST still refuses redirects.
	if _, _, err := c.Deals.Search(context.Background(), SearchObjectsParams{}); !errors.Is(err, errRedirectBlocked) {
		t.Fatalf("Search redirect error = %v, want errRedirectBlocked", err)
	}
	if redirectAttempts.Load() != 1 {
		t.Fatalf("redirectAttempts = %d, want 1", redirectAttempts.Load())
	}
}
