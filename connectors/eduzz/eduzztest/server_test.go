package eduzztest_test

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	eduzz "github.com/promovaweb/go-sdk/connectors/eduzz"
	"github.com/promovaweb/go-sdk/connectors/eduzz/eduzztest"
)

// TestServerRoutesAndHelpers exercises the built-in routes, options, overrides,
// request recording, rate-limit headers, multi-error helper, and webhook signer.
func TestServerRoutesAndHelpers(t *testing.T) {
	t.Parallel()

	secret := eduzz.NewSecret("eduzz_test_bearer_token")
	srv := eduzztest.NewServer(t,
		eduzztest.WithBearerToken(secret),
		eduzztest.WithBasePath("api"),
		eduzztest.WithAccountUser(eduzz.AccountUser{ID: "u-1", Name: "Ana", Email: "ana@example.com"}),
		eduzztest.WithRateLimit(60, 59, 10*time.Second),
		eduzztest.WithProducts(
			eduzz.Product{ID: "p2", Name: "Second"},
			eduzz.Product{ID: "p1", Name: "First"},
		),
	)
	srv.AddProduct(eduzz.Product{ID: "p3", Name: "Third"})

	if got, ok := srv.Product("p3"); !ok || got.Name != "Third" {
		t.Fatalf("Product(p3) = (%+v, %v), want Third", got, ok)
	}

	client := srv.Client()
	ctx := context.Background()

	me, resp, err := client.Accounts.Me(ctx)
	if err != nil {
		t.Fatalf("Me() error = %v", err)
	}
	if me.Email != "ana@example.com" || !resp.RateLimit.Present || resp.RateLimit.Limit != 60 {
		t.Fatalf("Me() = (%+v, %+v)", me, resp)
	}

	page, _, err := client.MyEduzz.ListProducts(ctx, eduzz.PageOptions{Page: 1, ItemsPerPage: 2})
	if err != nil || len(page.Items) != 2 || page.Pages != 2 || page.TotalItems != 3 {
		t.Fatalf("ListProducts(1) = (%+v, %v)", page, err)
	}

	pageOut, _, err := client.MyEduzz.ListProducts(ctx, eduzz.PageOptions{Page: 5, ItemsPerPage: 2})
	if err != nil || len(pageOut.Items) != 0 {
		t.Fatalf("ListProducts(5) = (%+v, %v)", pageOut, err)
	}

	prod, _, err := client.MyEduzz.GetProduct(ctx, "p1")
	if err != nil || prod.Name != "First" {
		t.Fatalf("GetProduct(p1) = (%+v, %v)", prod, err)
	}

	_, _, err = client.MyEduzz.GetProduct(ctx, "missing")
	if !errors.Is(err, eduzz.ErrNotFound) {
		t.Fatalf("GetProduct(missing) error = %v, want ErrNotFound", err)
	}

	// Wrong token triggers 401.
	badClient := srv.Client(eduzz.WithAuth(eduzz.BearerAuth(eduzz.NewSecret("wrong_token"))))
	if _, _, badErr := badClient.Accounts.Me(ctx); !errors.Is(badErr, eduzz.ErrUnauthorized) {
		t.Fatalf("Me() with bad token error = %v, want ErrUnauthorized", badErr)
	}

	// Request recording & reset.
	if len(srv.Requests()) == 0 {
		t.Fatal("expected recorded requests")
	}
	srv.ResetRequests()
	if len(srv.Requests()) != 0 {
		t.Fatal("expected empty requests after ResetRequests")
	}

	// Custom override + WriteErrors + invalid pagination + basePath mismatch + unknown route.
	srv.HandleFunc("GET /api/custom-errors", func(w http.ResponseWriter, _ *http.Request) {
		eduzztest.WriteErrors(w, http.StatusUnprocessableEntity, eduzz.ErrorItem{
			Code:        "TRF_001",
			Field:       "amount",
			Description: "insufficient balance",
		})
	})
	respHTTP, err := http.Get(srv.URL() + "/custom-errors") //nolint:noctx // local httptest server
	if err != nil {
		t.Fatalf("GET /custom-errors: %v", err)
	}
	_ = respHTTP.Body.Close()
	if respHTTP.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want 422", respHTTP.StatusCode)
	}

	for _, rawPath := range []string{
		srv.URL() + "/myeduzz/v1/products?page=bad",
		srv.URL() + "/myeduzz/v1/products?itemsPerPage=0",
		srv.URL() + "/myeduzz/v1/products/p1/extra",
		srv.URL() + "/unknown",
		srv.URL()[:len(srv.URL())-len("/api")] + "/wrong-prefix",
	} {
		r, reqErr := http.NewRequestWithContext(ctx, http.MethodGet, rawPath, nil)
		if reqErr != nil {
			t.Fatalf("NewRequest(%s): %v", rawPath, reqErr)
		}
		r.Header.Set("Authorization", "Bearer "+secret.Reveal())
		res, doErr := http.DefaultClient.Do(r)
		if doErr != nil {
			t.Fatalf("Do(%s): %v", rawPath, doErr)
		}
		_ = res.Body.Close()
		if res.StatusCode < 400 {
			t.Fatalf("GET %s status = %d, want 4xx", rawPath, res.StatusCode)
		}
	}

	// Default server with no options and SignWebhook verification.
	srv2 := eduzztest.NewServer(t, nil)
	if _, _, meErr := srv2.Client().Accounts.Me(ctx); meErr != nil {
		t.Fatalf("default server Me() error = %v", meErr)
	}

	payload := []byte(`{"id":"evt_1","event":"ping","data":{"message":"ping"},"sentDate":"2027-01-01T00:00:00Z"}`)
	whSecret := eduzz.NewSecret("wh_secret_123456")
	hdr := eduzztest.SignWebhook(payload, whSecret)
	ev, err := eduzz.ParseWebhook(payload, hdr, whSecret)
	if err != nil || ev.Event != eduzz.WebhookEventPing {
		t.Fatalf("ParseWebhook() = (%+v, %v)", ev, err)
	}
}

// fatalStubTB intercepts Fatalf to test Server.Client error handling without
// failing the enclosing test.
type fatalStubTB struct {
	// TB embeds testing.TB so fatalStubTB satisfies the interface.
	testing.TB
	// fatalCalled records whether Fatalf was invoked.
	fatalCalled bool
}

// Fatalf records that Fatalf was called instead of terminating the goroutine.
func (f *fatalStubTB) Fatalf(string, ...any) { f.fatalCalled = true }

// Cleanup is a no-op on fatalStubTB.
func (*fatalStubTB) Cleanup(func()) {}

// TestServerClientInvalidOptionCallsFatalf verifies Server.Client reports invalid options.
func TestServerClientInvalidOptionCallsFatalf(t *testing.T) {
	t.Parallel()

	stub := &fatalStubTB{TB: t}
	srv := eduzztest.NewServer(stub)
	defer srv.Close()
	_ = srv.Client(eduzz.WithTimeout(0))
	if !stub.fatalCalled {
		t.Fatal("expected Fatalf on invalid client option")
	}
}
