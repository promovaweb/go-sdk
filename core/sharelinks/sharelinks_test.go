package sharelinks_test

import (
	"context"
	"errors"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/sharelinks"
	"github.com/promovaweb/go-sdk/core/tenant"
)

func testCtx(tenantID, actorID string) context.Context {
	ctx := tenant.MustWithTenant(context.Background(), tenantID)
	if actorID != "" {
		ctx = identity.WithActor(ctx, identity.Actor{ID: actorID})
	}
	return ctx
}

func TestCreateAndResolve(t *testing.T) {
	store := sharelinks.NewMemoryStore()
	svc := sharelinks.NewService(store)

	ctx := testCtx("acme", "user_1")
	link, token, err := svc.Create(ctx, sharelinks.CreateInput{
		ResourceType: "proposal",
		ResourceID:   "prop_123",
		Scope:        sharelinks.ScopeRead,
		Metadata:     map[string]string{"campaign": "q1"},
	})
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	if token == "" {
		t.Fatal("expected non-empty plain token")
	}
	if link.TokenHash == token {
		t.Fatal("token hash must not equal plain token")
	}
	if link.CreatedBy != "user_1" {
		t.Fatalf("expected CreatedBy=user_1, got %q", link.CreatedBy)
	}

	resolved, err := svc.Resolve(context.Background(), token, sharelinks.ResolveInput{
		IP:        "127.0.0.1",
		UserAgent: "test-agent",
	})
	if err != nil {
		t.Fatalf("Resolve failed: %v", err)
	}
	if resolved.ViewCount != 1 {
		t.Fatalf("expected ViewCount=1, got %d", resolved.ViewCount)
	}

	logs, err := svc.ListAccessLogs(ctx, link.ID)
	if err != nil {
		t.Fatalf("ListAccessLogs failed: %v", err)
	}
	if len(logs) != 1 || !logs[0].Allowed || logs[0].Reason != "ok" {
		t.Fatalf("unexpected access logs: %+v", logs)
	}
}

func TestPasswordProtection(t *testing.T) {
	svc := sharelinks.NewService(sharelinks.NewMemoryStore())
	ctx := testCtx("acme", "user_1")

	link, token, err := svc.Create(ctx, sharelinks.CreateInput{
		ResourceType: "invoice",
		ResourceID:   "inv_1",
		Scope:        sharelinks.ScopeDownload,
		Password:     "segredo-123",
	})
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	if _, err := svc.Resolve(context.Background(), token, sharelinks.ResolveInput{}); !errors.Is(err, sharelinks.ErrPasswordRequired) {
		t.Fatalf("expected ErrPasswordRequired, got %v", err)
	}
	if _, err := svc.Resolve(context.Background(), token, sharelinks.ResolveInput{Password: "errada"}); !errors.Is(err, sharelinks.ErrInvalidPassword) {
		t.Fatalf("expected ErrInvalidPassword, got %v", err)
	}
	resolved, err := svc.Resolve(context.Background(), token, sharelinks.ResolveInput{Password: "segredo-123"})
	if err != nil {
		t.Fatalf("expected valid resolve, got %v", err)
	}
	if resolved.ID != link.ID || resolved.ViewCount != 1 {
		t.Fatalf("unexpected resolved link: %+v", resolved)
	}

	logs, err := svc.ListAccessLogs(ctx, link.ID)
	if err != nil {
		t.Fatalf("ListAccessLogs failed: %v", err)
	}
	if len(logs) != 3 {
		t.Fatalf("expected 3 access logs, got %d", len(logs))
	}
}

func TestMaxViewsAndConcurrency(t *testing.T) {
	svc := sharelinks.NewService(sharelinks.NewMemoryStore())
	ctx := testCtx("acme", "user_1")

	_, token, err := svc.Create(ctx, sharelinks.CreateInput{
		ResourceType: "report",
		ResourceID:   "rep_9",
		Scope:        sharelinks.ScopeRead,
		MaxViews:     3,
	})
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	var wg sync.WaitGroup
	var mu sync.Mutex
	var allowed, blocked int
	for range 10 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := svc.Resolve(context.Background(), token, sharelinks.ResolveInput{IP: "10.0.0.1"})
			mu.Lock()
			defer mu.Unlock()
			if err == nil {
				allowed++
			} else if errors.Is(err, sharelinks.ErrMaxViewsReached) {
				blocked++
			}
		}()
	}
	wg.Wait()

	if allowed != 3 || blocked != 7 {
		t.Fatalf("expected allowed=3 blocked=7, got allowed=%d blocked=%d", allowed, blocked)
	}
}

func TestExpirationRevocationAndPrune(t *testing.T) {
	now := time.Date(2027, 1, 2, 12, 0, 0, 0, time.UTC)
	svc := sharelinks.NewService(
		sharelinks.NewMemoryStore(),
		sharelinks.WithClock(func() time.Time { return now }),
	)
	ctx := testCtx("acme", "user_1")

	exp := now.Add(time.Hour)
	expLink, expToken, err := svc.Create(ctx, sharelinks.CreateInput{
		ResourceType: "form",
		ResourceID:   "frm_1",
		Scope:        sharelinks.ScopeAccept,
		ExpiresAt:    &exp,
	})
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	revLink, revToken, err := svc.Create(ctx, sharelinks.CreateInput{
		ResourceType: "form",
		ResourceID:   "frm_1",
		Scope:        sharelinks.ScopeRead,
	})
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	if err := svc.Revoke(ctx, revLink.ID); err != nil {
		t.Fatalf("Revoke failed: %v", err)
	}
	if _, err := svc.Resolve(context.Background(), revToken, sharelinks.ResolveInput{}); !errors.Is(err, sharelinks.ErrRevoked) {
		t.Fatalf("expected ErrRevoked, got %v", err)
	}

	now = now.Add(2 * time.Hour)
	if _, err := svc.Resolve(context.Background(), expToken, sharelinks.ResolveInput{}); !errors.Is(err, sharelinks.ErrExpired) {
		t.Fatalf("expected ErrExpired, got %v", err)
	}

	pruned, err := svc.PruneExpired(ctx)
	if err != nil {
		t.Fatalf("PruneExpired failed: %v", err)
	}
	if pruned != 1 {
		t.Fatalf("expected pruned=1, got %d", pruned)
	}
	list, err := svc.ListByResource(ctx, "form", "frm_1")
	if err != nil {
		t.Fatalf("ListByResource failed: %v", err)
	}
	if len(list) != 1 || list[0].ID == expLink.ID {
		t.Fatalf("unexpected remaining links: %+v", list)
	}
}

func TestMultiTenantIsolation(t *testing.T) {
	svc := sharelinks.NewService(sharelinks.NewMemoryStore())

	if _, _, err := svc.Create(context.Background(), sharelinks.CreateInput{
		ResourceType: "proposal",
		ResourceID:   "prop_1",
		Scope:        sharelinks.ScopeRead,
	}); err == nil {
		t.Fatal("expected error without tenant in context")
	}

	ctxA := testCtx("tenant_a", "user_a")
	ctxB := testCtx("tenant_b", "user_b")

	linkA, _, err := svc.Create(ctxA, sharelinks.CreateInput{
		ResourceType: "proposal",
		ResourceID:   "prop_1",
		Scope:        sharelinks.ScopeRead,
	})
	if err != nil {
		t.Fatalf("Create tenant_a failed: %v", err)
	}

	if err := svc.Revoke(ctxB, linkA.ID); !errors.Is(err, sharelinks.ErrNotFound) {
		t.Fatalf("expected ErrNotFound revoking across tenants, got %v", err)
	}
	listB, err := svc.ListByResource(ctxB, "proposal", "prop_1")
	if err != nil {
		t.Fatalf("ListByResource tenant_b failed: %v", err)
	}
	if len(listB) != 0 {
		t.Fatalf("expected 0 links for tenant_b, got %d", len(listB))
	}
}

func TestHTTPMiddlewareRequireShareLink(t *testing.T) {
	svc := sharelinks.NewService(sharelinks.NewMemoryStore())
	ctx := testCtx("acme", "user_1")

	_, token, err := svc.Create(ctx, sharelinks.CreateInput{
		ResourceType: "proposal",
		ResourceID:   "prop_77",
		Scope:        sharelinks.ScopeRead,
		Password:     "ok123",
	})
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		link, ok := sharelinks.ShareLinkFromContext(r.Context())
		if !ok || link.ResourceID != "prop_77" {
			t.Fatalf("missing or wrong ShareLink in context: ok=%v link=%+v", ok, link)
		}
		w.WriteHeader(http.StatusOK)
	})

	handler := sharelinks.RequireShareLink(svc, sharelinks.ScopeRead, nil)(next)

	req := httptest.NewRequest(http.MethodGet, "/share?token="+token, nil)
	req.Header.Set("X-Share-Password", "ok123")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	// Wrong scope must return 403.
	handlerWrite := sharelinks.RequireShareLink(svc, sharelinks.ScopeAccept, nil)(next)
	req2 := httptest.NewRequest(http.MethodGet, "/share?token="+token, nil)
	req2.Header.Set("X-Share-Password", "ok123")
	rec2 := httptest.NewRecorder()
	handlerWrite.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", rec2.Code)
	}
}

func TestMigrationsAndSQLStoreNilDB(t *testing.T) {
	mfs := sharelinks.Migrations()
	entries, err := fs.ReadDir(mfs, ".")
	if err != nil {
		t.Fatalf("ReadDir migrations failed: %v", err)
	}
	if len(entries) == 0 || entries[0].Name() != "0001_create_sharelinks_tables.sql" {
		t.Fatalf("unexpected migrations: %+v", entries)
	}

	if _, err := sharelinks.NewSQLStore(nil); !errors.Is(err, sharelinks.ErrNilDB) {
		t.Fatalf("expected ErrNilDB, got %v", err)
	}
	if _, err := sharelinks.NewSQLStore(nil, sharelinks.WithPostgresPlaceholders()); !errors.Is(err, sharelinks.ErrNilDB) {
		t.Fatalf("expected ErrNilDB with postgres option, got %v", err)
	}
}
