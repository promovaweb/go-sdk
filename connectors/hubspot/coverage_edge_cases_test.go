package hubspot

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// TestAllServicesPropagateServerErrors proves every service method cleanly
// propagates HTTP errors from the HubSpot API.
func TestAllServicesPropagateServerErrors(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"status":"error","category":"INTERNAL_ERROR","message":"boom"}`))
	}))
	defer srv.Close()

	c, err := NewClient(WithBaseURL(srv.URL), WithAccessToken(NewSecret("pat-na1-test")), WithRetry(NoRetry()))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	ctx := context.Background()

	// CRM Objects
	if _, _, err := c.Objects.List(ctx, "contacts", ObjectListParams{}); !errors.Is(err, ErrServer) {
		t.Fatalf("Objects.List = %v", err)
	}
	if _, _, err := c.Objects.Create(ctx, "contacts", CreateObjectParams{}); !errors.Is(err, ErrServer) {
		t.Fatalf("Objects.Create = %v", err)
	}
	if _, _, err := c.Objects.Get(ctx, "contacts", "1", ObjectGetParams{}); !errors.Is(err, ErrServer) {
		t.Fatalf("Objects.Get = %v", err)
	}
	if _, _, err := c.Objects.Update(ctx, "contacts", "1", UpdateObjectParams{}); !errors.Is(err, ErrServer) {
		t.Fatalf("Objects.Update = %v", err)
	}
	if _, err := c.Objects.Archive(ctx, "contacts", "1"); !errors.Is(err, ErrServer) {
		t.Fatalf("Objects.Archive = %v", err)
	}
	if _, _, err := c.Objects.BatchCreate(ctx, "contacts", BatchCreateObjectsParams{Inputs: []BatchCreateObjectInput{{}}}); !errors.Is(err, ErrServer) {
		t.Fatalf("Objects.BatchCreate = %v", err)
	}
	if _, _, err := c.Objects.BatchRead(ctx, "contacts", BatchReadObjectsParams{Inputs: []ObjectIDRef{{ID: "1"}}}); !errors.Is(err, ErrServer) {
		t.Fatalf("Objects.BatchRead = %v", err)
	}
	if _, _, err := c.Objects.BatchUpdate(ctx, "contacts", BatchUpdateObjectsParams{Inputs: []BatchUpdateObjectInput{{ID: "1"}}}); !errors.Is(err, ErrServer) {
		t.Fatalf("Objects.BatchUpdate = %v", err)
	}
	if _, _, err := c.Objects.BatchUpsert(ctx, "contacts", BatchUpsertObjectsParams{Inputs: []BatchUpdateObjectInput{{ID: "1"}}}); !errors.Is(err, ErrServer) {
		t.Fatalf("Objects.BatchUpsert = %v", err)
	}
	if _, err := c.Objects.BatchArchive(ctx, "contacts", BatchArchiveObjectsParams{Inputs: []ObjectIDRef{{ID: "1"}}}); !errors.Is(err, ErrServer) {
		t.Fatalf("Objects.BatchArchive = %v", err)
	}
	if _, _, err := c.Objects.Search(ctx, "contacts", SearchObjectsParams{}); !errors.Is(err, ErrServer) {
		t.Fatalf("Objects.Search = %v", err)
	}
	if _, _, err := c.Objects.Merge(ctx, "contacts", MergeObjectsParams{PrimaryObjectID: "1", ObjectIDToMerge: "2"}); !errors.Is(err, ErrServer) {
		t.Fatalf("Objects.Merge = %v", err)
	}
	if _, err := c.Objects.GDPRDelete(ctx, "contacts", GDPRDeleteParams{ObjectID: "1"}); !errors.Is(err, ErrServer) {
		t.Fatalf("Objects.GDPRDelete = %v", err)
	}

	// Associations
	if _, _, err := c.Associations.List(ctx, "contacts", "1", "companies", ListOptions{}); !errors.Is(err, ErrServer) {
		t.Fatalf("Associations.List = %v", err)
	}
	if _, _, err := c.Associations.CreateDefault(ctx, "contacts", "1", "companies", "2"); !errors.Is(err, ErrServer) {
		t.Fatalf("Associations.CreateDefault = %v", err)
	}
	if _, _, err := c.Associations.Create(ctx, "contacts", "1", "companies", "2", nil); !errors.Is(err, ErrServer) {
		t.Fatalf("Associations.Create = %v", err)
	}
	if _, err := c.Associations.Delete(ctx, "contacts", "1", "companies", "2"); !errors.Is(err, ErrServer) {
		t.Fatalf("Associations.Delete = %v", err)
	}
	if _, _, err := c.Associations.BatchRead(ctx, "contacts", "companies", BatchReadAssociationsParams{Inputs: []BatchReadAssociationInput{{ID: "1"}}}); !errors.Is(err, ErrServer) {
		t.Fatalf("Associations.BatchRead = %v", err)
	}
	if _, _, err := c.Associations.BatchCreate(ctx, "contacts", "companies", BatchCreateAssociationsParams{Inputs: []BatchCreateAssociationInput{{From: ObjectIDRef{ID: "1"}, To: ObjectIDRef{ID: "2"}}}}); !errors.Is(err, ErrServer) {
		t.Fatalf("Associations.BatchCreate = %v", err)
	}
	if _, _, err := c.Associations.BatchArchive(ctx, "contacts", "companies", BatchArchiveAssociationsParams{Inputs: []BatchArchiveAssociationInput{{From: ObjectIDRef{ID: "1"}}}}); !errors.Is(err, ErrServer) {
		t.Fatalf("Associations.BatchArchive = %v", err)
	}
	if _, _, err := c.Associations.ListLabels(ctx, "contacts", "companies"); !errors.Is(err, ErrServer) {
		t.Fatalf("Associations.ListLabels = %v", err)
	}

	// Pipelines
	if _, _, err := c.Pipelines.List(ctx, "deals"); !errors.Is(err, ErrServer) {
		t.Fatalf("Pipelines.List = %v", err)
	}
	if _, _, err := c.Pipelines.Create(ctx, "deals", CreatePipelineParams{}); !errors.Is(err, ErrServer) {
		t.Fatalf("Pipelines.Create = %v", err)
	}
	if _, _, err := c.Pipelines.Get(ctx, "deals", "p1"); !errors.Is(err, ErrServer) {
		t.Fatalf("Pipelines.Get = %v", err)
	}
	if _, _, err := c.Pipelines.Update(ctx, "deals", "p1", UpdatePipelineParams{}); !errors.Is(err, ErrServer) {
		t.Fatalf("Pipelines.Update = %v", err)
	}
	if _, err := c.Pipelines.Delete(ctx, "deals", "p1", DeletePipelineParams{}); !errors.Is(err, ErrServer) {
		t.Fatalf("Pipelines.Delete = %v", err)
	}
	if _, _, err := c.Pipelines.ListStages(ctx, "deals", "p1"); !errors.Is(err, ErrServer) {
		t.Fatalf("Pipelines.ListStages = %v", err)
	}
	if _, _, err := c.Pipelines.CreateStage(ctx, "deals", "p1", CreateStageParams{}); !errors.Is(err, ErrServer) {
		t.Fatalf("Pipelines.CreateStage = %v", err)
	}
	if _, _, err := c.Pipelines.UpdateStage(ctx, "deals", "p1", "s1", UpdateStageParams{}); !errors.Is(err, ErrServer) {
		t.Fatalf("Pipelines.UpdateStage = %v", err)
	}
	if _, err := c.Pipelines.DeleteStage(ctx, "deals", "p1", "s1", DeleteStageParams{}); !errors.Is(err, ErrServer) {
		t.Fatalf("Pipelines.DeleteStage = %v", err)
	}

	// Owners
	if _, _, err := c.Owners.List(ctx, OwnerListParams{}); !errors.Is(err, ErrServer) {
		t.Fatalf("Owners.List = %v", err)
	}
	if _, _, err := c.Owners.Get(ctx, "1", OwnerGetParams{}); !errors.Is(err, ErrServer) {
		t.Fatalf("Owners.Get = %v", err)
	}

	// Properties
	if _, _, err := c.Properties.List(ctx, "contacts", PropertyListParams{}); !errors.Is(err, ErrServer) {
		t.Fatalf("Properties.List = %v", err)
	}
	if _, _, err := c.Properties.Create(ctx, "contacts", CreatePropertyParams{}); !errors.Is(err, ErrServer) {
		t.Fatalf("Properties.Create = %v", err)
	}
	if _, _, err := c.Properties.Get(ctx, "contacts", "email", PropertyGetParams{}); !errors.Is(err, ErrServer) {
		t.Fatalf("Properties.Get = %v", err)
	}
	if _, _, err := c.Properties.Update(ctx, "contacts", "email", UpdatePropertyParams{}); !errors.Is(err, ErrServer) {
		t.Fatalf("Properties.Update = %v", err)
	}
	if _, err := c.Properties.Delete(ctx, "contacts", "email"); !errors.Is(err, ErrServer) {
		t.Fatalf("Properties.Delete = %v", err)
	}

	// Files
	if _, _, err := c.Files.Upload(ctx, UploadFileParams{Reader: strings.NewReader("hi"), FileName: "a.txt"}); !errors.Is(err, ErrServer) {
		t.Fatalf("Files.Upload = %v", err)
	}
	if _, _, err := c.Files.Search(ctx, FileSearchParams{}); !errors.Is(err, ErrServer) {
		t.Fatalf("Files.Search = %v", err)
	}
	if _, _, err := c.Files.Get(ctx, "1", FileGetParams{}); !errors.Is(err, ErrServer) {
		t.Fatalf("Files.Get = %v", err)
	}
	if _, _, err := c.Files.Update(ctx, "1", UpdateFileParams{}); !errors.Is(err, ErrServer) {
		t.Fatalf("Files.Update = %v", err)
	}
	if _, err := c.Files.Delete(ctx, "1"); !errors.Is(err, ErrServer) {
		t.Fatalf("Files.Delete = %v", err)
	}
	if _, _, err := c.Files.GetSignedURL(ctx, "1", SignedURLParams{}); !errors.Is(err, ErrServer) {
		t.Fatalf("Files.GetSignedURL = %v", err)
	}

	// OAuth
	if _, _, err := c.OAuth.ExchangeToken(ctx, ExchangeTokenParams{ClientID: "c", ClientSecret: NewSecret("s"), Code: NewSecret("code")}); !errors.Is(err, ErrServer) {
		t.Fatalf("OAuth.ExchangeToken = %v", err)
	}
	if _, _, err := c.OAuth.RefreshToken(ctx, RefreshTokenParams{ClientID: "c", ClientSecret: NewSecret("s"), RefreshToken: NewSecret("r")}); !errors.Is(err, ErrServer) {
		t.Fatalf("OAuth.RefreshToken = %v", err)
	}
	if _, _, err := c.OAuth.GetRefreshTokenInfo(ctx, NewSecret("tok123456")); !errors.Is(err, ErrServer) {
		t.Fatalf("OAuth.GetRefreshTokenInfo = %v", err)
	}

	// Webhooks
	if _, _, err := c.Webhooks.GetSettings(ctx, "1"); !errors.Is(err, ErrServer) {
		t.Fatalf("Webhooks.GetSettings = %v", err)
	}
	if _, _, err := c.Webhooks.UpdateSettings(ctx, "1", UpdateWebhookSettingsParams{}); !errors.Is(err, ErrServer) {
		t.Fatalf("Webhooks.UpdateSettings = %v", err)
	}
	if _, _, err := c.Webhooks.ListSubscriptions(ctx, "1"); !errors.Is(err, ErrServer) {
		t.Fatalf("Webhooks.ListSubscriptions = %v", err)
	}
	if _, _, err := c.Webhooks.CreateSubscription(ctx, "1", CreateWebhookSubscriptionParams{}); !errors.Is(err, ErrServer) {
		t.Fatalf("Webhooks.CreateSubscription = %v", err)
	}
	if _, _, err := c.Webhooks.UpdateSubscription(ctx, "1", "2", UpdateWebhookSubscriptionParams{}); !errors.Is(err, ErrServer) {
		t.Fatalf("Webhooks.UpdateSubscription = %v", err)
	}
	if _, err := c.Webhooks.DeleteSubscription(ctx, "1", "2"); !errors.Is(err, ErrServer) {
		t.Fatalf("Webhooks.DeleteSubscription = %v", err)
	}
}

// TestSearchAllAndEdgeCases covers SearchAll pagination branches,
// Files.Upload edge responses, OAuth2 store/error branches, RateLimit ms
// headers, and helper edge cases.
func TestSearchAllAndEdgeCases(t *testing.T) {
	t.Parallel()

	// 1. SearchAll branches: error, early stop, repeated cursor, next page, total > MaxSearchResults.
	pageNum := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/crm/v3/objects/contacts/search":
			pageNum++
			switch pageNum {
			case 1:
				_, _ = w.Write([]byte(`{"total":2,"results":[{"id":"1"}],"paging":{"next":{"after":"c1"}}}`))
			case 2:
				_, _ = w.Write([]byte(`{"total":2,"results":[{"id":"2"}],"paging":{"next":{"after":"c1"}}}`))
			default:
				w.WriteHeader(http.StatusInternalServerError)
			}
		case "/crm/v3/objects/deals/search":
			w.WriteHeader(http.StatusInternalServerError)
		case "/crm/v3/objects/tickets/search":
			_, _ = w.Write([]byte(`{"total":2,"results":[{"id":"1"},{"id":"2"}]}`))
		case "/files/v3/files":
			switch r.Header.Get("X-Mode") {
			case "empty":
				w.WriteHeader(http.StatusOK)
			case "badjson":
				_, _ = w.Write([]byte(`{broken`))
			case "toolarge":
				_, _ = w.Write([]byte(strings.Repeat("x", 128)))
			default:
				_, _ = w.Write([]byte(`{"id":"1"}`))
			}
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	c, cErr := NewClient(
		WithBaseURL(srv.URL),
		WithAccessToken(NewSecret("pat-na1-test")),
		WithHeader("X-Custom", "1"),
		WithMaxResponseBytes(256),
		WithRetry(NoRetry()),
	)
	if cErr != nil {
		t.Fatalf("NewClient: %v", cErr)
	}
	ctx := context.Background()

	// SearchAll repeated cursor + initial After.
	var repErr error
	for _, err := range c.Contacts.SearchAll(ctx, SearchObjectsParams{After: "start"}) {
		if err != nil {
			repErr = err
		}
	}
	if repErr == nil || !strings.Contains(repErr.Error(), "repeated") {
		t.Fatalf("expected repeated cursor error, got %v", repErr)
	}

	// SearchAll fetch error.
	var fetchErr error
	for _, err := range c.Deals.SearchAll(ctx, SearchObjectsParams{}) {
		fetchErr = err
	}
	if !errors.Is(fetchErr, ErrServer) {
		t.Fatalf("expected ErrServer, got %v", fetchErr)
	}

	// SearchAll early stop.
	count := 0
	for _, err := range c.Tickets.SearchAll(ctx, SearchObjectsParams{}) {
		if err != nil {
			t.Fatalf("unexpected err: %v", err)
		}
		count++
		break
	}
	if count != 1 {
		t.Fatalf("count = %d, want 1", count)
	}

	// Files.Upload edge cases: nil ctx, auth error, empty/badjson/toolarge responses.
	var nilCtx context.Context
	if _, _, uErr := c.Files.Upload(nilCtx, UploadFileParams{}); uErr == nil {
		t.Fatal("expected nil ctx error")
	}

	badAuthClient, _ := NewClient(WithBaseURL(srv.URL), WithAuth(AuthenticatorFunc(func(_ context.Context, _ *http.Request) error {
		return errors.New("auth failed")
	})))
	if _, _, aErr := badAuthClient.Files.Upload(ctx, UploadFileParams{Reader: strings.NewReader("x"), FileName: "a.txt"}); aErr == nil {
		t.Fatal("expected auth error on upload")
	}

	for _, mode := range []string{"empty", "badjson", "toolarge"} {
		mc, _ := NewClient(WithBaseURL(srv.URL), WithHeader("X-Mode", mode), WithMaxResponseBytes(64))
		if _, _, mErr := mc.Files.Upload(ctx, UploadFileParams{Reader: strings.NewReader("x"), FileName: "a.txt"}); !errors.Is(mErr, ErrWriteResponseUnreadable) {
			t.Fatalf("Upload mode=%s err = %v, want ErrWriteResponseUnreadable", mode, mErr)
		}
	}

	// writeMultipartUpload error propagation on a failing writer.
	fw := &failWriter{}
	mw := multipart.NewWriter(fw)
	idle := newIdleWatchdog(time.Hour, func() {})
	idle.Stop()
	idle.Touch()
	if err := writeMultipartUpload(mw, UploadFileParams{FolderID: "1", FolderPath: "/p", FileName: "a.txt", CharsetHunch: "UTF-8", Reader: strings.NewReader("abc")}, "text/plain", []byte(`{}`), idle); err == nil {
		t.Fatal("expected writeMultipartUpload error on failing writer")
	}

	// Options WithAccessToken empty error.
	if _, err := NewClient(WithAccessToken(Secret{})); err == nil {
		t.Fatal("expected empty access token error")
	}

	// RateLimit X-HubSpot-RateLimit-Interval-Milliseconds header.
	hsHdr := make(http.Header)
	hsHdr.Set("X-HubSpot-RateLimit-Max", "100")
	hsHdr.Set("X-HubSpot-RateLimit-Remaining", "90")
	hsHdr.Set("X-HubSpot-RateLimit-Interval-Milliseconds", "10000")
	rl := parseRateLimit(hsHdr)
	if !rl.Present || rl.Limit != 100 || rl.Remaining != 90 || rl.Reset != 10*time.Second {
		t.Fatalf("HubSpot rate limit = %+v", rl)
	}
	badMsHdr := make(http.Header)
	badMsHdr.Set("X-HubSpot-RateLimit-Interval-Milliseconds", "bad")
	rlBad := parseRateLimit(badMsHdr)
	if rlBad.Present {
		t.Fatalf("invalid ms header should not set Present: %+v", rlBad)
	}

	// PartialBatchError with NumErrors == 0 falls back to len(Errors).
	pe := &PartialBatchError{StatusCode: 207, Errors: []BatchError{{Message: "failed item"}}}
	if !strings.Contains(pe.Error(), "(1 errors)") {
		t.Fatalf("PartialBatchError.Error() = %q", pe.Error())
	}

	// collectSecretFields with Secret inside struct and slice.
	type holder struct {
		Tok    Secret
		Ptr    *string
		Slice  []Secret
		Hidden string
	}
	secVals, _ := extractBodyRedactionValues(holder{Tok: NewSecret("secret-in-body-123"), Slice: []Secret{NewSecret("slice-sec-456")}})
	if len(secVals) != 2 || secVals[0] != "secret-in-body-123" || secVals[1] != "slice-sec-456" {
		t.Fatalf("extractBodyRedactionValues = %v", secVals)
	}

	// MemoryTokenStore canceled context + RefreshTokenSource store errors.
	canceledCtx, cancel := context.WithCancel(ctx)
	cancel()
	ms := NewMemoryTokenStore(Token{})
	if _, err := ms.Load(canceledCtx); err == nil {
		t.Fatal("expected Load canceled error")
	}
	if err := ms.Save(canceledCtx, Token{}); err == nil {
		t.Fatal("expected Save canceled error")
	}

	// Store returning a valid token avoids hitting HTTP endpoint.
	validStore := NewMemoryTokenStore(Token{
		AccessToken: NewSecret("stored-valid-access-123"),
		Expiry:      time.Now().Add(time.Hour),
	})
	tsStored, err := NewRefreshTokenSource(RefreshTokenConfig{
		ClientID:     "cid",
		ClientSecret: NewSecret("csec-123456"),
		Store:        validStore,
	})
	if err != nil {
		t.Fatalf("NewRefreshTokenSource(validStore): %v", err)
	}
	gotStored, err := tsStored.Token(ctx)
	if err != nil || gotStored.AccessToken.Reveal() != "stored-valid-access-123" {
		t.Fatalf("stored token = %+v, %v", gotStored, err)
	}

	// Store returning empty token and no refresh token fails clearly.
	emptyStore := NewMemoryTokenStore(Token{})
	tsEmpty, _ := NewRefreshTokenSource(RefreshTokenConfig{
		ClientID:     "cid",
		ClientSecret: NewSecret("csec-123456"),
		Store:        emptyStore,
	})
	if _, err := tsEmpty.Token(ctx); err == nil {
		t.Fatal("expected empty refresh token error")
	}

	// Store Load error and Save error.
	tsLoadErr, _ := NewRefreshTokenSource(RefreshTokenConfig{
		ClientID:     "cid",
		ClientSecret: NewSecret("csec-123456"),
		Store:        errTokenStore{loadErr: errors.New("load boom")},
	})
	if _, err := tsLoadErr.Token(ctx); err == nil {
		t.Fatal("expected load error")
	}

	tokSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/ok":
			_, _ = w.Write([]byte(`{"access_token":"ok-tok-123","expires_in":0}`))
		case "/missing":
			_, _ = w.Write([]byte(`{"token_type":"bearer"}`))
		case "/badjson":
			_, _ = w.Write([]byte(`{bad`))
		case "/large":
			_, _ = w.Write([]byte(strings.Repeat("a", 128)))
		}
	}))
	defer tokSrv.Close()

	tsSaveErr, _ := NewRefreshTokenSource(RefreshTokenConfig{
		TokenURL:     tokSrv.URL + "/ok",
		ClientID:     "cid",
		ClientSecret: NewSecret("csec-123456"),
		RefreshToken: NewSecret("ref-123456"),
		Store:        errTokenStore{saveErr: errors.New("save boom")},
	})
	if _, err := tsSaveErr.Token(ctx); err == nil {
		t.Fatal("expected save error")
	}

	for _, path := range []string{"/missing", "/badjson", "/large"} {
		tsBad, _ := NewRefreshTokenSource(RefreshTokenConfig{
			TokenURL:         tokSrv.URL + path,
			ClientID:         "cid",
			ClientSecret:     NewSecret("csec-123456"),
			RefreshToken:     NewSecret("ref-123456"),
			MaxResponseBytes: 64,
		})
		if _, err := tsBad.Token(ctx); err == nil {
			t.Fatalf("expected error for token path %s", path)
		}
	}

	// Token with zero Expiry is valid forever.
	tsNoExp, _ := NewRefreshTokenSource(RefreshTokenConfig{
		TokenURL:     tokSrv.URL + "/ok",
		ClientID:     "cid",
		ClientSecret: NewSecret("csec-123456"),
		RefreshToken: NewSecret("ref-123456"),
	})
	if tok, err := tsNoExp.Token(ctx); err != nil || tok.AccessToken.Reveal() != "ok-tok-123" {
		t.Fatalf("tsNoExp.Token = %+v, %v", tok, err)
	}
	if tok, err := tsNoExp.Token(ctx); err != nil || tok.AccessToken.Reveal() != "ok-tok-123" {
		t.Fatalf("tsNoExp cached Token = %+v, %v", tok, err)
	}

	// Decimal invalid JSON string decode branch (direct UnmarshalJSON call).
	var dec Decimal
	if err := dec.UnmarshalJSON([]byte(`"`)); err == nil {
		t.Fatal("expected invalid JSON string error")
	}

	// Associations.BatchArchive HTTP 200 without errors.
	srv200 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/crm/v4/associations/contacts/companies/batch/archive":
			_, _ = w.Write([]byte(`{"status":"COMPLETE","results":[]}`))
		case "/crm/v3/objects/contacts/search":
			if r.Header.Get("X-Mode") == "no-next" {
				_, _ = w.Write([]byte(`{"total":5,"results":[{"id":"1"},{"id":"2"}]}`))
				return
			}
			_, _ = w.Write([]byte(`{"total":5,"results":[{"id":"1"},{"id":"2"}],"paging":{"next":{"after":"non-numeric"}}}`))
		case "/crm/v3/objects/contacts/err-corr":
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"status":"error","correlationId":"corr-from-body","message":"bad"}`))
		}
	}))
	defer srv200.Close()

	c200, _ := NewClient(WithBaseURL(srv200.URL), WithRetry(NoRetry()))
	if _, _, err := c200.Associations.BatchArchive(ctx, "contacts", "companies", BatchArchiveAssociationsParams{Inputs: []BatchArchiveAssociationInput{{From: ObjectIDRef{ID: "1"}}}}); err != nil {
		t.Fatalf("BatchArchive 200 error = %v", err)
	}

	// Empty batch Inputs must fail locally before making any HTTP call.
	var httpCalls int
	noCallSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		httpCalls++
		w.WriteHeader(http.StatusOK)
	}))
	defer noCallSrv.Close()
	cNoCall, _ := NewClient(WithBaseURL(noCallSrv.URL), WithRetry(NoRetry()))
	for name, err := range map[string]error{
		"Objects.BatchCreate":  func() error { _, _, e := cNoCall.Contacts.BatchCreate(ctx, BatchCreateObjectsParams{}); return e }(),
		"Objects.BatchRead":    func() error { _, _, e := cNoCall.Contacts.BatchRead(ctx, BatchReadObjectsParams{}); return e }(),
		"Objects.BatchUpdate":  func() error { _, _, e := cNoCall.Contacts.BatchUpdate(ctx, BatchUpdateObjectsParams{}); return e }(),
		"Objects.BatchUpsert":  func() error { _, _, e := cNoCall.Contacts.BatchUpsert(ctx, BatchUpsertObjectsParams{}); return e }(),
		"Objects.BatchArchive": func() error { _, e := cNoCall.Contacts.BatchArchive(ctx, BatchArchiveObjectsParams{}); return e }(),
		"Associations.BatchRead": func() error {
			_, _, e := cNoCall.Associations.BatchRead(ctx, "contacts", "companies", BatchReadAssociationsParams{})
			return e
		}(),
		"Associations.BatchCreate": func() error {
			_, _, e := cNoCall.Associations.BatchCreate(ctx, "contacts", "companies", BatchCreateAssociationsParams{})
			return e
		}(),
		"Associations.BatchArchive": func() error {
			_, _, e := cNoCall.Associations.BatchArchive(ctx, "contacts", "companies", BatchArchiveAssociationsParams{})
			return e
		}(),
	} {
		if err == nil || !strings.Contains(err.Error(), "batch inputs must not be empty") {
			t.Fatalf("%s empty inputs err = %v, want empty inputs error", name, err)
		}
	}
	if httpCalls != 0 {
		t.Fatalf("empty batch calls hit server %d times, want 0", httpCalls)
	}

	// searchAllWithLimit hitting limit with next=="" and with non-numeric next.
	var capErr1 error
	for _, err := range c200.Objects.searchAllWithLimit(ctx, "contacts", SearchObjectsParams{}, 2) {
		if err != nil {
			capErr1 = err
		}
	}
	if !errors.Is(capErr1, ErrSearchLimitReached) {
		t.Fatalf("capErr1 = %v, want ErrSearchLimitReached", capErr1)
	}
	cNoNext, _ := NewClient(WithBaseURL(srv200.URL), WithHeader("X-Mode", "no-next"), WithRetry(NoRetry()))
	var capErr2 error
	for _, err := range cNoNext.Objects.searchAllWithLimit(ctx, "contacts", SearchObjectsParams{}, 2) {
		if err != nil {
			capErr2 = err
		}
	}
	if !errors.Is(capErr2, ErrSearchLimitReached) {
		t.Fatalf("capErr2 = %v, want ErrSearchLimitReached", capErr2)
	}

	// CorrelationID fallback into respMeta.RequestID when header is absent.
	if _, resp, err := c200.Contacts.Get(ctx, "err-corr", ObjectGetParams{}); err == nil || resp.RequestID != "corr-from-body" {
		t.Fatalf("expected RequestID=corr-from-body, got resp=%+v err=%v", resp, err)
	}

	// isWriteOperation(readOnlyPost) + extractRequestID(nil).
	if isWriteOperation(requestOptions{method: http.MethodPost, readOnlyPost: true}) {
		t.Fatal("readOnlyPost must not be treated as write")
	}
	if extractRequestID(nil) != "" {
		t.Fatal("extractRequestID(nil) must be empty")
	}

	// collectSecretFields deep recursion guard & unexported field.
	type deep struct {
		Next   *deep
		hidden string
	}
	d1 := &deep{hidden: "x"}
	d1.Next = d1
	_, _ = extractBodyRedactionValues(d1)

	// unmarshalWithExtra error branch.
	var badObj Object
	if err := json.Unmarshal([]byte(`{"id":123}`), &badObj); err == nil {
		t.Fatal("expected unmarshal error on numeric Object.id")
	}

	// writeMultipartUpload failing at each write step via limitFailWriter.
	for limit := 0; limit <= 700; limit += 10 {
		lfw := &limitFailWriter{limit: limit}
		mw2 := multipart.NewWriter(lfw)
		_ = writeMultipartUpload(mw2, UploadFileParams{
			FolderID:     "1",
			FolderPath:   "/p",
			FileName:     "a.txt",
			CharsetHunch: "UTF-8",
			Reader:       strings.NewReader("body"),
		}, "text/plain", []byte(`{"access":"PRIVATE"}`), idle)
	}
	// idleWatchdog.fire() after Stop() is a no-op.
	idle.fire()

	// oauth2.go: canceled ctx before Token(), canceled ctx while waiting on in-flight refresh, and transport error.
	gate := make(chan struct{})
	started := make(chan struct{})
	tsWait, _ := NewRefreshTokenSource(RefreshTokenConfig{
		TokenURL:     "https://127.0.0.1:1/oauth/v1/token",
		ClientID:     "cid",
		ClientSecret: NewSecret("csec-123456"),
		RefreshToken: NewSecret("ref-123456"),
		HTTPClient: &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
			close(started)
			<-gate
			return nil, errors.New("dial failed")
		})},
	})
	if _, err := tsWait.Token(canceledCtx); err == nil {
		t.Fatal("expected canceled ctx error")
	}
	waitCtx, cancelWait := context.WithCancel(ctx)
	waitDone := make(chan error, 1)
	go func() {
		_, err := tsWait.Token(waitCtx)
		waitDone <- err
	}()
	<-started
	cancelWait()
	if err := <-waitDone; !errors.Is(err, context.Canceled) {
		t.Fatalf("in-flight wait cancel = %v, want context.Canceled", err)
	}
	close(gate)

	tsNetErr, _ := NewRefreshTokenSource(RefreshTokenConfig{
		TokenURL:     "https://127.0.0.1:1/oauth/v1/token",
		ClientID:     "cid",
		ClientSecret: NewSecret("csec-123456"),
		RefreshToken: NewSecret("ref-123456"),
		HTTPClient: &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
			return nil, errors.New("dial failed")
		})},
	})
	if _, err := tsNetErr.Token(ctx); err == nil {
		t.Fatal("expected transport error")
	}

	// ratelimit.go empty & overflow + versions.go validateVersionToken("").
	if _, ok := parseDeltaSeconds(""); ok {
		t.Fatal("parseDeltaSeconds(\"\") must return false")
	}
	if d, ok := parseDeltaSeconds("99999999999"); !ok || d <= 0 {
		t.Fatalf("parseDeltaSeconds overflow = (%v, %v)", d, ok)
	}
	if err := validateVersionToken(""); err == nil {
		t.Fatal("expected error for empty version token")
	}

	// webhook.go remaining validation branches using canonicalized http.Header.Set.
	sec := NewSecret("wh-secret-123")
	mkHdr := func(k, v string, kv ...string) http.Header {
		h := make(http.Header)
		h.Set(k, v)
		for i := 0; i+1 < len(kv); i += 2 {
			h.Set(kv[i], kv[i+1])
		}
		return h
	}
	if err := VerifyWebhookSignatureV3(http.MethodPost, "", []byte("[]"), mkHdr(WebhookSignatureV3Header, "a", WebhookTimestampHeader, "1"), sec); !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("empty URI v3 = %v", err)
	}
	if err := VerifyWebhookSignatureV3(http.MethodPost, "https://a.test", []byte("[]"), mkHdr(WebhookSignatureV3Header, "a"), sec); !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("missing ts v3 = %v", err)
	}
	if err := VerifyWebhookSignatureV3(http.MethodPost, "https://a.test", []byte("[]"), mkHdr(WebhookSignatureV3Header, "a", WebhookTimestampHeader, "-1"), sec); !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("negative ts v3 = %v", err)
	}
	if err := VerifyWebhookSignatureV3(http.MethodPost, "https://a.test", []byte("[]"), mkHdr(WebhookSignatureV3Header, "YWJj", WebhookTimestampHeader, "1700000000000"), sec, WithWebhookClock(func() time.Time { return time.UnixMilli(1700000000000) })); !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("short sig v3 = %v", err)
	}
	if err := VerifyWebhookSignatureV2(http.MethodPost, "", []byte("[]"), mkHdr(WebhookSignatureV2Header, "aa"), sec); !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("empty URI v2 = %v", err)
	}
	if err := VerifyWebhookSignatureV2(http.MethodPost, "https://a.test", []byte("[]"), mkHdr(WebhookSignatureV2Header, "aabb"), sec); !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("short hex v2 = %v", err)
	}
	if _, err := ParseWebhookEvents(http.MethodPost, "https://a.test", []byte("[]"), http.Header{}, sec); !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("ParseWebhookEvents invalid sig = %v", err)
	}
}

// limitFailWriter succeeds for limit bytes then returns io.ErrClosedPipe.
type limitFailWriter struct {
	// limit is the byte budget before writes fail.
	limit int
	// written counts bytes accepted so far.
	written int
}

// Write fails once written exceeds limit.
func (w *limitFailWriter) Write(p []byte) (int, error) {
	if w.written+len(p) > w.limit {
		return 0, io.ErrClosedPipe
	}
	w.written += len(p)
	return len(p), nil
}

// failWriter always returns an I/O error on Write.
type failWriter struct{}

// Write returns io.ErrClosedPipe.
func (*failWriter) Write([]byte) (int, error) {
	return 0, io.ErrClosedPipe
}

// errTokenStore injects Load/Save errors for testing TokenStore failure paths.
type errTokenStore struct {
	// loadErr is returned by Load.
	loadErr error
	// saveErr is returned by Save.
	saveErr error
}

// Load returns loadErr if set.
func (s errTokenStore) Load(context.Context) (Token, error) {
	return Token{}, s.loadErr
}

// Save returns saveErr if set.
func (s errTokenStore) Save(context.Context, Token) error {
	return s.saveErr
}
