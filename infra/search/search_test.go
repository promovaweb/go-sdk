package search

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/runtime/events"
)

func TestNormalizePTBRAndTokenize(t *testing.T) {
	input := "Configuração de Integração: São Paulo, Ação & Cobrança #2027!"
	got := NormalizeText(input)
	want := "configuracao de integracao sao paulo acao cobranca 2027"
	if got != want {
		t.Fatalf("NormalizeText(%q) = %q, want %q", input, got, want)
	}

	ctx := tenant.MustWithTenant(context.Background(), "acme")
	svc := NewService(NewMemoryIndex())

	_, err := svc.IndexDocument(ctx, Document{
		EntityType: "knowledge",
		EntityID:   "kb_1",
		Title:      "Autenticação e Autorização em Produção",
		Body:       "Documentação oficial sobre revisão de permissões e exceções.",
		Tags:       []string{"segurança", "operação"},
	})
	if err != nil {
		t.Fatalf("IndexDocument: %v", err)
	}

	// Query without accents must match accented document and vice-versa.
	for _, q := range []string{"autenticacao", "AUTORIZACAO", "seguranca", "permissoes", "Revisão"} {
		res, err := svc.Search(ctx, Query{Text: q})
		if err != nil {
			t.Fatalf("Search(%q): %v", q, err)
		}
		if res.Total != 1 || len(res.Hits) != 1 || res.Hits[0].Document.EntityID != "kb_1" {
			t.Fatalf("Search(%q) expected 1 hit kb_1, got %+v", q, res)
		}
	}
}

func TestBM25FieldWeightRankingTitleOverTagsOverBody(t *testing.T) {
	ctx := tenant.MustWithTenant(context.Background(), "acme")
	now := time.Date(2027, 1, 2, 12, 0, 0, 0, time.UTC)
	svc := NewService(NewMemoryIndex(), WithClock(func() time.Time { return now }))

	docs := []Document{
		{
			ID:         "doc_body",
			EntityType: "article",
			EntityID:   "a_body",
			Title:      "Manual Geral do Sistema",
			Tags:       []string{"guia", "operacao"},
			Body:       "Como configurar faturamento recorrente no painel administrativo.",
		},
		{
			ID:         "doc_tags",
			EntityType: "article",
			EntityID:   "a_tags",
			Title:      "Manual Geral do Sistema",
			Tags:       []string{"faturamento", "operacao"},
			Body:       "Como configurar cobrancas mensais no painel administrativo.",
		},
		{
			ID:         "doc_title",
			EntityType: "article",
			EntityID:   "a_title",
			Title:      "Faturamento Empresarial",
			Tags:       []string{"guia", "operacao"},
			Body:       "Como configurar cobrancas mensais no painel administrativo.",
		},
	}
	if err := svc.IndexBatch(ctx, docs); err != nil {
		t.Fatalf("IndexBatch: %v", err)
	}

	res, err := svc.Search(ctx, Query{Text: "faturamento"})
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(res.Hits) != 3 {
		t.Fatalf("expected 3 hits, got %d", len(res.Hits))
	}
	if res.Hits[0].Document.ID != "doc_title" {
		t.Fatalf("expected Title match first, got %s (score=%.4f)", res.Hits[0].Document.ID, res.Hits[0].Score)
	}
	if res.Hits[1].Document.ID != "doc_tags" {
		t.Fatalf("expected Tags match second, got %s (score=%.4f)", res.Hits[1].Document.ID, res.Hits[1].Score)
	}
	if res.Hits[2].Document.ID != "doc_body" {
		t.Fatalf("expected Body match third, got %s (score=%.4f)", res.Hits[2].Document.ID, res.Hits[2].Score)
	}
	if !(res.Hits[0].Score > res.Hits[1].Score && res.Hits[1].Score > res.Hits[2].Score) {
		t.Fatalf("expected strictly descending scores Title > Tags > Body, got %.4f, %.4f, %.4f",
			res.Hits[0].Score, res.Hits[1].Score, res.Hits[2].Score)
	}
}

func TestPrefixAutocompleteAndFuzzyLevenshtein(t *testing.T) {
	ctx := tenant.MustWithTenant(context.Background(), "acme")
	svc := NewService(NewMemoryIndex())

	_, err := svc.IndexDocument(ctx, Document{
		EntityType: "deal",
		EntityID:   "deal_42",
		Title:      "Implantação Plataforma Kubernetes",
		Body:       "Proposta comercial para migração de infraestrutura crítica.",
		Tags:       []string{"enterprise", "devops"},
	})
	if err != nil {
		t.Fatalf("IndexDocument: %v", err)
	}

	// Prefix / autocomplete (Ctrl+K while user is typing "kuber" or "implan")
	prefixRes, err := svc.Search(ctx, Query{Text: "implan kuber"})
	if err != nil {
		t.Fatalf("Search prefix: %v", err)
	}
	if prefixRes.Total != 1 {
		t.Fatalf("expected 1 prefix autocomplete hit, got %d", prefixRes.Total)
	}

	// Typo ("kubernetis" -> 1 substitution vs "kubernetes", length >= 5)
	// With Fuzzy: false -> 0 hits
	strictRes, err := svc.Search(ctx, Query{Text: "kubernetis", Fuzzy: false})
	if err != nil {
		t.Fatalf("Search strict: %v", err)
	}
	if strictRes.Total != 0 {
		t.Fatalf("expected 0 hits when Fuzzy=false, got %d", strictRes.Total)
	}

	// With Fuzzy: true -> 1 hit
	fuzzyRes, err := svc.Search(ctx, Query{Text: "kubernetis", Fuzzy: true, Highlight: true})
	if err != nil {
		t.Fatalf("Search fuzzy: %v", err)
	}
	if fuzzyRes.Total != 1 {
		t.Fatalf("expected 1 hit when Fuzzy=true, got %d", fuzzyRes.Total)
	}
	if !strings.Contains(fuzzyRes.Hits[0].TitleHighlight, "<mark>Kubernetes</mark>") {
		t.Fatalf("expected fuzzy highlight on Kubernetes, got %q", fuzzyRes.Hits[0].TitleHighlight)
	}

	// Short term (< 5 chars) must NOT trigger fuzzy false-positive ("bola" vs "bota")
	_, _ = svc.IndexDocument(ctx, Document{
		EntityType: "product",
		EntityID:   "p_1",
		Title:      "Bota de Segurança",
	})
	shortFuzzy, err := svc.Search(ctx, Query{Text: "bola", Fuzzy: true})
	if err != nil {
		t.Fatalf("Search short fuzzy: %v", err)
	}
	if shortFuzzy.Total != 0 {
		t.Fatalf("expected 0 hits for 4-char fuzzy mismatch 'bola' vs 'bota', got %d", shortFuzzy.Total)
	}
}

func TestHighlightAntiXSS(t *testing.T) {
	ctx := tenant.MustWithTenant(context.Background(), "acme")
	svc := NewService(NewMemoryIndex())

	maliciousTitle := `Alerta <script>alert("xss")</script> & Cobrança <img src=x onerror=alert(1)>`
	maliciousBody := `Payload malicioso <script>window.location='https://evil.invalid'</script> com fatura vencida e <b onclick="steal()">link</b>.`

	_, err := svc.IndexDocument(ctx, Document{
		EntityType: "ticket",
		EntityID:   "tkt_xss",
		Title:      maliciousTitle,
		Body:       maliciousBody,
	})
	if err != nil {
		t.Fatalf("IndexDocument: %v", err)
	}

	res, err := svc.Search(ctx, Query{
		Text:      "cobranca fatura",
		Highlight: true,
	})
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(res.Hits) != 1 {
		t.Fatalf("expected 1 hit, got %d", len(res.Hits))
	}

	hit := res.Hits[0]
	for _, field := range []string{hit.TitleHighlight, hit.SnippetHighlight} {
		if strings.Contains(field, "<script>") || strings.Contains(field, "</script>") {
			t.Fatalf("XSS vulnerability: unescaped <script> found in %q", field)
		}
		if strings.Contains(field, "<img") || strings.Contains(field, "<b ") {
			t.Fatalf("XSS vulnerability: unescaped HTML tag found in %q", field)
		}
		if !strings.Contains(field, "&lt;script&gt;") {
			t.Fatalf("expected escaped &lt;script&gt; in %q", field)
		}
	}
	if !strings.Contains(hit.TitleHighlight, "<mark>Cobrança</mark>") {
		t.Fatalf("expected <mark>Cobrança</mark> preserving accents in %q", hit.TitleHighlight)
	}
	if !strings.Contains(hit.SnippetHighlight, "<mark>fatura</mark>") {
		t.Fatalf("expected <mark>fatura</mark> in %q", hit.SnippetHighlight)
	}
}

func TestFacetsEntityFilterTagsAndPagination(t *testing.T) {
	ctx := tenant.MustWithTenant(context.Background(), "acme")
	svc := NewService(NewMemoryIndex())

	seed := []Document{
		{EntityType: "deal", EntityID: "d1", Title: "Contrato Anual Cloud", Tags: []string{"vip", "2027"}},
		{EntityType: "deal", EntityID: "d2", Title: "Contrato Mensal Cloud", Tags: []string{"2027"}},
		{EntityType: "ticket", EntityID: "t1", Title: "Dúvida sobre Contrato Cloud", Tags: []string{"vip", "suporte"}},
		{EntityType: "contact", EntityID: "c1", Title: "Diretor Cloud Enterprise", Tags: []string{"vip"}},
		{EntityType: "task", EntityID: "k1", Title: "Revisar Servidor Cloud", Tags: []string{"interno"}},
	}
	if err := svc.IndexBatch(ctx, seed); err != nil {
		t.Fatalf("IndexBatch: %v", err)
	}

	resAll, err := svc.Search(ctx, Query{
		Text:   "cloud",
		Limit:  2,
		Offset: 0,
	})
	if err != nil {
		t.Fatalf("Search all: %v", err)
	}
	if resAll.Total != 5 {
		t.Fatalf("expected Total=5, got %d", resAll.Total)
	}
	if len(resAll.Hits) != 2 {
		t.Fatalf("expected page size 2, got %d", len(resAll.Hits))
	}
	if resAll.Facets["deal"] != 2 || resAll.Facets["ticket"] != 1 || resAll.Facets["contact"] != 1 || resAll.Facets["task"] != 1 {
		t.Fatalf("unexpected facets: %+v", resAll.Facets)
	}

	// Filter by Tag "vip" and EntityTypes ["deal", "ticket"]
	resFiltered, err := svc.Search(ctx, Query{
		Text:        "cloud",
		EntityTypes: []string{"deal", "ticket"},
		Tags:        []string{"VIP"},
	})
	if err != nil {
		t.Fatalf("Search filtered: %v", err)
	}
	if resFiltered.Total != 2 {
		t.Fatalf("expected 2 filtered hits, got %d", resFiltered.Total)
	}
	if resFiltered.Facets["deal"] != 1 || resFiltered.Facets["ticket"] != 1 || resFiltered.Facets["contact"] != 0 {
		t.Fatalf("unexpected filtered facets: %+v", resFiltered.Facets)
	}
}

func TestAllowedRolesAndAccessFilterFailClosed(t *testing.T) {
	baseCtx := tenant.MustWithTenant(context.Background(), "acme")

	svc := NewService(NewMemoryIndex(), WithAccessFilter(func(_ context.Context, actor *identity.Actor, doc Document) bool {
		if dept := doc.Metadata["department"]; dept != "" {
			if actor == nil || actor.Metadata["department"] != dept {
				return false
			}
		}
		return true
	}))

	docs := []Document{
		{
			EntityType: "knowledge",
			EntityID:   "kb_public",
			Title:      "Política Geral de Férias",
			Visibility: VisibilityPublic,
		},
		{
			EntityType:   "knowledge",
			EntityID:     "kb_finance",
			Title:        "Política de Férias Diretoria Financeira",
			AllowedRoles: []string{"finance_manager", "cfo"},
		},
		{
			EntityType:   "knowledge",
			EntityID:     "kb_board",
			Title:        "Política de Férias Conselho",
			AllowedRoles: []string{"cfo"},
			Metadata:     map[string]string{"department": "board"},
		},
	}
	if err := svc.IndexBatch(baseCtx, docs); err != nil {
		t.Fatalf("IndexBatch: %v", err)
	}

	// 1. Regular user without finance roles sees only kb_public
	userCtx := identity.WithActor(baseCtx, identity.Actor{
		ID:    "u_1",
		Type:  identity.TypeUser,
		Roles: []string{"member"},
	})
	resUser, err := svc.Search(userCtx, Query{Text: "ferias"})
	if err != nil {
		t.Fatalf("Search user: %v", err)
	}
	if resUser.Total != 1 || resUser.Hits[0].Document.EntityID != "kb_public" {
		t.Fatalf("regular user must only see kb_public, got %+v", resUser.Hits)
	}
	if resUser.Facets["knowledge"] != 1 {
		t.Fatalf("facets must not leak restricted documents, got %+v", resUser.Facets)
	}

	// 2. CFO without department=board sees kb_public + kb_finance, blocked from kb_board by AccessFilter
	cfoNoBoardCtx := identity.WithActor(baseCtx, identity.Actor{
		ID:       "u_2",
		Type:     identity.TypeUser,
		Roles:    []string{"cfo"},
		Metadata: map[string]string{"department": "finance"},
	})
	resCFO1, err := svc.Search(cfoNoBoardCtx, Query{Text: "ferias"})
	if err != nil {
		t.Fatalf("Search cfo1: %v", err)
	}
	if resCFO1.Total != 2 {
		t.Fatalf("expected 2 hits for CFO outside board dept, got %d", resCFO1.Total)
	}

	// 3. CFO with department=board sees all 3 documents
	cfoBoardCtx := identity.WithActor(baseCtx, identity.Actor{
		ID:       "u_3",
		Type:     identity.TypeUser,
		Roles:    []string{"cfo"},
		Metadata: map[string]string{"department": "board"},
	})
	resCFO2, err := svc.Search(cfoBoardCtx, Query{Text: "ferias"})
	if err != nil {
		t.Fatalf("Search cfo2: %v", err)
	}
	if resCFO2.Total != 3 {
		t.Fatalf("expected 3 hits for board CFO, got %d", resCFO2.Total)
	}
}

func TestEventIndexerAutoSyncWithRuntimeEventsBus(t *testing.T) {
	bus := events.NewBus()
	defer bus.Close()

	svc := NewService(NewMemoryIndex())
	indexer := NewEventIndexer(svc)
	defer indexer.Close()

	type dealPayload struct {
		ID    string   `json:"id"`
		Title string   `json:"title"`
		Notes string   `json:"notes"`
		Tags  []string `json:"tags"`
	}

	indexer.RegisterEventMapper("crm.deal.*", func(_ context.Context, ev events.Event) (EventAction, error) {
		var p dealPayload
		if err := json.Unmarshal(ev.Payload, &p); err != nil {
			return IgnoreAction(), err
		}
		if ev.Topic == "crm.deal.deleted" {
			return DeleteEntityAction("deal", p.ID), nil
		}
		return UpsertAction(Document{
			EntityType: "deal",
			EntityID:   p.ID,
			Title:      p.Title,
			Body:       p.Notes,
			Tags:       p.Tags,
		}), nil
	})

	if err := indexer.Attach(bus, "acme", "globex"); err != nil {
		t.Fatalf("Attach: %v", err)
	}

	ctxAcme := tenant.MustWithTenant(context.Background(), "acme")
	ctxGlobex := tenant.MustWithTenant(context.Background(), "globex")

	// 1. Publish deal creation event in acme
	_, err := bus.Publish(ctxAcme, "crm.deal.created", dealPayload{
		ID:    "deal_100",
		Title: "Expansão Plataforma SaaS",
		Notes: "Cliente solicitou migração multi-região.",
		Tags:  []string{"saas", "prioridade"},
	})
	if err != nil {
		t.Fatalf("Publish created: %v", err)
	}

	waitForSearchTotal(t, svc, ctxAcme, "expansao", 1)

	// Verify tenant isolation on auto-indexed events
	globexRes, err := svc.Search(ctxGlobex, Query{Text: "expansao"})
	if err != nil {
		t.Fatalf("Search globex: %v", err)
	}
	if globexRes.Total != 0 {
		t.Fatalf("expected 0 hits in globex, got %d", globexRes.Total)
	}

	// 2. Publish deal update event in acme
	_, err = bus.Publish(ctxAcme, "crm.deal.updated", dealPayload{
		ID:    "deal_100",
		Title: "Expansão Plataforma Enterprise Renovada",
		Notes: "Contrato assinado para 36 meses.",
		Tags:  []string{"enterprise"},
	})
	if err != nil {
		t.Fatalf("Publish updated: %v", err)
	}

	waitForSearchTotal(t, svc, ctxAcme, "renovada", 1)

	// 3. Publish deal deletion event in acme
	_, err = bus.Publish(ctxAcme, "crm.deal.deleted", dealPayload{ID: "deal_100"})
	if err != nil {
		t.Fatalf("Publish deleted: %v", err)
	}

	waitForSearchTotal(t, svc, ctxAcme, "renovada", 0)
}

func waitForSearchTotal(t *testing.T, svc *Service, ctx context.Context, text string, wantTotal int) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		res, err := svc.Search(ctx, Query{Text: text})
		if err == nil && res.Total == wantTotal {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	res, err := svc.Search(ctx, Query{Text: text})
	t.Fatalf("timed out waiting for Search(%q).Total == %d (last total=%d, err=%v)", text, wantTotal, res.Total, err)
}

func TestMigrationsFSAndSQLIndexBothPlaceholders(t *testing.T) {
	entries, err := fs.ReadDir(Migrations(), ".")
	if err != nil {
		t.Fatalf("ReadDir(Migrations()): %v", err)
	}
	if len(entries) == 0 || entries[0].Name() != "0001_create_search_tables.sql" {
		t.Fatalf("unexpected migration entries: %+v", entries)
	}
	ddl, err := fs.ReadFile(Migrations(), "0001_create_search_tables.sql")
	if err != nil {
		t.Fatalf("ReadFile migration: %v", err)
	}
	if !strings.Contains(string(ddl), "CREATE TABLE IF NOT EXISTS search_documents") {
		t.Fatalf("migration missing search_documents DDL: %s", string(ddl))
	}
	if !strings.Contains(string(ddl), "(tenant_id, entity_type, entity_id)") {
		t.Fatalf("migration missing composite index (tenant_id, entity_type, entity_id)")
	}

	if _, err := NewSQLIndex(nil); !errors.Is(err, ErrNilDB) {
		t.Fatalf("expected ErrNilDB, got %v", err)
	}

	for _, tc := range []struct {
		name           string
		opts           []SQLOption
		wantDialect    SQLDialect
		wantMarker     string
		forbidMarker   string
	}{
		{
			name:         "sqlite_question_placeholders",
			opts:         []SQLOption{WithDialect(DialectSQLite)},
			wantDialect:  DialectSQLite,
			wantMarker:   "?",
			forbidMarker: "$1",
		},
		{
			name:         "postgres_dollar_placeholders",
			opts:         []SQLOption{WithPostgresPlaceholders()},
			wantDialect:  DialectPostgres,
			wantMarker:   "$1",
			forbidMarker: "?",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, mem := openFakeSearchSQLDB(t)
			defer db.Close()

			sqlIdx, err := NewSQLIndex(db, tc.opts...)
			if err != nil {
				t.Fatalf("NewSQLIndex: %v", err)
			}
			if sqlIdx.Dialect() != tc.wantDialect {
				t.Fatalf("Dialect() = %q, want %q", sqlIdx.Dialect(), tc.wantDialect)
			}

			svc := NewService(sqlIdx)
			ctxA := tenant.MustWithTenant(context.Background(), "acme")
			ctxB := tenant.MustWithTenant(context.Background(), "other")

			doc, err := svc.IndexDocument(ctxA, Document{
				EntityType:   "ticket",
				EntityID:     "t_99",
				Title:        "Integração Webhook Pagamento <script>evil()</script>",
				Body:         "Falha na sincronização automática de cobranças PIX.",
				Tags:         []string{"pix", "webhook"},
				Metadata:     map[string]string{"priority": "high"},
				AllowedRoles: []string{"support"},
			})
			if err != nil {
				t.Fatalf("IndexDocument SQL: %v", err)
			}

			// Update existing entity via Upsert
			_, err = svc.IndexDocument(ctxA, Document{
				EntityType:   "ticket",
				EntityID:     "t_99",
				Title:        "Integração Webhook Pagamento <script>evil()</script> Corrigida",
				Body:         "Sincronização automática de cobranças PIX restabelecida.",
				Tags:         []string{"pix", "webhook"},
				Metadata:     map[string]string{"priority": "high"},
				AllowedRoles: []string{"support"},
			})
			if err != nil {
				t.Fatalf("IndexDocument SQL update: %v", err)
			}

			actorCtx := identity.WithActor(ctxA, identity.Actor{
				ID:    "agent_1",
				Type:  identity.TypeUser,
				Roles: []string{"support"},
			})

			res, err := svc.Search(actorCtx, Query{
				Text:      "integracao cobrancas",
				Highlight: true,
			})
			if err != nil {
				t.Fatalf("Search SQL: %v", err)
			}
			if res.Total != 1 || len(res.Hits) != 1 {
				t.Fatalf("expected 1 SQL hit, got %+v", res)
			}
			if strings.Contains(res.Hits[0].TitleHighlight, "<script>") {
				t.Fatalf("expected escaped script tag in SQL highlight: %q", res.Hits[0].TitleHighlight)
			}
			if res.Hits[0].Document.Metadata["priority"] != "high" {
				t.Fatalf("expected metadata roundtrip, got %+v", res.Hits[0].Document.Metadata)
			}

			// Other tenant sees nothing
			otherRes, err := svc.Search(ctxB, Query{Text: "integracao"})
			if err != nil {
				t.Fatalf("Search other tenant: %v", err)
			}
			if otherRes.Total != 0 {
				t.Fatalf("expected 0 hits for other tenant, got %d", otherRes.Total)
			}

			// Verify recorded SQL queries used expected placeholder format
			queries := mem.recordedQueries()
			if len(queries) == 0 {
				t.Fatal("expected recorded SQL queries")
			}
			for _, q := range queries {
				if !strings.Contains(q, tc.wantMarker) {
					t.Fatalf("expected placeholder %q in query %q", tc.wantMarker, q)
				}
				if strings.Contains(q, tc.forbidMarker) {
					t.Fatalf("unexpected placeholder %q in query %q", tc.forbidMarker, q)
				}
			}

			// Delete by ID & verify ErrNotFound on second delete
			if err := svc.Delete(ctxA, doc.ID); err != nil {
				t.Fatalf("Delete SQL: %v", err)
			}
			if err := svc.Delete(ctxA, doc.ID); !errors.Is(err, ErrNotFound) {
				t.Fatalf("expected ErrNotFound on second delete, got %v", err)
			}
		})
	}
}

func TestTenantIsolationFailClosedAndValidation(t *testing.T) {
	svc := NewService(NewMemoryIndex())

	// Missing tenant must fail closed on every method
	bg := context.Background()
	if _, err := svc.IndexDocument(bg, Document{EntityType: "task", EntityID: "1", Title: "X"}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("IndexDocument without tenant: got %v, want ErrMissingTenant", err)
	}
	if _, err := svc.Search(bg, Query{Text: "x"}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("Search without tenant: got %v, want ErrMissingTenant", err)
	}
	if err := svc.Delete(bg, "task:1"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("Delete without tenant: got %v, want ErrMissingTenant", err)
	}
	if err := svc.DeleteByEntity(bg, "task", "1"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("DeleteByEntity without tenant: got %v, want ErrMissingTenant", err)
	}

	ctxA := tenant.MustWithTenant(bg, "tenant-a")
	ctxB := tenant.MustWithTenant(bg, "tenant-b")

	// Cross-tenant spoofing in Document.TenantID must fail closed
	if _, err := svc.IndexDocument(ctxA, Document{
		TenantID:   "tenant-b",
		EntityType: "task",
		EntityID:   "1",
		Title:      "Spoof",
	}); !errors.Is(err, ErrInvalidDocument) {
		t.Fatalf("expected ErrInvalidDocument on mismatched doc.TenantID, got %v", err)
	}

	docA, err := svc.IndexDocument(ctxA, Document{
		EntityType: "task",
		EntityID:   "1",
		Title:      "Segredo Corporativo Exclusivo",
	})
	if err != nil {
		t.Fatalf("IndexDocument tenant-a: %v", err)
	}

	// Tenant B cannot search or delete Tenant A's document
	resB, err := svc.Search(ctxB, Query{Text: "segredo"})
	if err != nil {
		t.Fatalf("Search tenant-b: %v", err)
	}
	if resB.Total != 0 {
		t.Fatalf("tenant-b must see 0 results, got %d", resB.Total)
	}
	if err := svc.Delete(ctxB, docA.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound deleting cross-tenant document, got %v", err)
	}
}

func TestConcurrencyRaceSafety(t *testing.T) {
	svc := NewService(NewMemoryIndex())
	ctxA := tenant.MustWithTenant(context.Background(), "tenant-a")
	ctxB := tenant.MustWithTenant(context.Background(), "tenant-b")

	var wg sync.WaitGroup
	for i := 0; i < 24; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			ctx := ctxA
			if n%2 == 1 {
				ctx = ctxB
			}
			entityID := fmt.Sprintf("item_%d", n%8)
			_, err := svc.IndexDocument(ctx, Document{
				EntityType: "deal",
				EntityID:   entityID,
				Title:      fmt.Sprintf("Proposta Comercial Automação #%d", n),
				Body:       "Implementação concorrente com busca BM25 e isolamento multi-tenant.",
				Tags:       []string{"automacao", "go"},
			})
			if err != nil {
				t.Errorf("IndexDocument: %v", err)
				return
			}
			if _, err := svc.Search(ctx, Query{
				Text:      "proposta automacao",
				Highlight: true,
				Fuzzy:     true,
			}); err != nil {
				t.Errorf("Search: %v", err)
			}
			if n%5 == 0 {
				_ = svc.DeleteByEntity(ctx, "deal", entityID)
			}
		}(i)
	}
	wg.Wait()
}

// --- Pure-stdlib in-memory database/sql/driver for offline SQLIndex validation ---

var (
	fakeSearchSQLOnce sync.Once
	fakeSearchSQLMu   sync.Mutex
	fakeSearchSQLDBs  = make(map[string]*fakeSearchMemDB)
)

type fakeSearchRow struct {
	id, tenantID, entityType, entityID string
	title, body                        string
	tagsJSON, metaJSON, rolesJSON      string
	visibility, normText               string
	updatedAt                          time.Time
}

type fakeSearchMemDB struct {
	mu      sync.Mutex
	queries []string
	rows    map[string]fakeSearchRow // key: tenantID + "|" + id
}

func (m *fakeSearchMemDB) recordedQueries() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	cp := make([]string, len(m.queries))
	copy(cp, m.queries)
	return cp
}

func openFakeSearchSQLDB(t *testing.T) (*sql.DB, *fakeSearchMemDB) {
	t.Helper()
	fakeSearchSQLOnce.Do(func() {
		sql.Register("fake_search_sql_0102", &fakeSearchDriver{})
	})
	dsn := fmt.Sprintf("%s_%d", t.Name(), time.Now().UnixNano())
	mem := &fakeSearchMemDB{
		rows: make(map[string]fakeSearchRow),
	}
	fakeSearchSQLMu.Lock()
	fakeSearchSQLDBs[dsn] = mem
	fakeSearchSQLMu.Unlock()

	t.Cleanup(func() {
		fakeSearchSQLMu.Lock()
		delete(fakeSearchSQLDBs, dsn)
		fakeSearchSQLMu.Unlock()
	})

	db, err := sql.Open("fake_search_sql_0102", dsn)
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	return db, mem
}

type fakeSearchDriver struct{}

func (d *fakeSearchDriver) Open(name string) (driver.Conn, error) {
	fakeSearchSQLMu.Lock()
	mem, ok := fakeSearchSQLDBs[name]
	fakeSearchSQLMu.Unlock()
	if !ok {
		return nil, errors.New("fake_search_sql_0102: unknown dsn")
	}
	return &fakeSearchConn{mem: mem}, nil
}

type fakeSearchConn struct {
	mem *fakeSearchMemDB
}

func (c *fakeSearchConn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("not implemented")
}
func (c *fakeSearchConn) Close() error              { return nil }
func (c *fakeSearchConn) Begin() (driver.Tx, error) { return nil, errors.New("not implemented") }

func (c *fakeSearchConn) ExecContext(_ context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	q := strings.Join(strings.Fields(query), " ")
	c.mem.mu.Lock()
	defer c.mem.mu.Unlock()
	c.mem.queries = append(c.mem.queries, q)

	switch {
	case strings.HasPrefix(q, "DELETE FROM search_documents") && strings.Contains(q, "OR (entity_type"):
		tenantID := args[0].Value.(string)
		id := args[1].Value.(string)
		entityType := args[2].Value.(string)
		entityID := args[3].Value.(string)
		var removed int64
		for k, r := range c.mem.rows {
			if r.tenantID == tenantID && (r.id == id || (r.entityType == entityType && r.entityID == entityID)) {
				delete(c.mem.rows, k)
				removed++
			}
		}
		return driver.RowsAffected(removed), nil

	case strings.HasPrefix(q, "DELETE FROM search_documents") && strings.Contains(q, "entity_type"):
		tenantID := args[0].Value.(string)
		entityType := args[1].Value.(string)
		entityID := args[2].Value.(string)
		var removed int64
		for k, r := range c.mem.rows {
			if r.tenantID == tenantID && r.entityType == entityType && r.entityID == entityID {
				delete(c.mem.rows, k)
				removed++
			}
		}
		return driver.RowsAffected(removed), nil

	case strings.HasPrefix(q, "DELETE FROM search_documents"):
		tenantID := args[0].Value.(string)
		id := args[1].Value.(string)
		key := tenantID + "|" + id
		if _, ok := c.mem.rows[key]; !ok {
			return driver.RowsAffected(0), nil
		}
		delete(c.mem.rows, key)
		return driver.RowsAffected(1), nil

	case strings.HasPrefix(q, "INSERT INTO search_documents"):
		r := fakeSearchRow{
			id:         args[0].Value.(string),
			tenantID:   args[1].Value.(string),
			entityType: args[2].Value.(string),
			entityID:   args[3].Value.(string),
			title:      args[4].Value.(string),
			body:       args[5].Value.(string),
			tagsJSON:   args[6].Value.(string),
			metaJSON:   args[7].Value.(string),
			rolesJSON:  args[8].Value.(string),
			visibility: args[9].Value.(string),
			normText:   args[10].Value.(string),
			updatedAt:  args[11].Value.(time.Time),
		}
		c.mem.rows[r.tenantID+"|"+r.id] = r
		return driver.RowsAffected(1), nil
	}

	return driver.RowsAffected(0), fmt.Errorf("unexpected SQL exec: %s", q)
}

func (c *fakeSearchConn) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	q := strings.Join(strings.Fields(query), " ")
	c.mem.mu.Lock()
	defer c.mem.mu.Unlock()
	c.mem.queries = append(c.mem.queries, q)

	tenantID := args[0].Value.(string)
	var likePatterns []string
	for i := 1; i < len(args); i++ {
		if s, ok := args[i].Value.(string); ok {
			likePatterns = append(likePatterns, strings.Trim(s, "%"))
		}
	}

	var data [][]driver.Value
	for _, r := range c.mem.rows {
		if r.tenantID != tenantID {
			continue
		}
		matchedAll := true
		for _, pat := range likePatterns {
			if !strings.Contains(r.normText, pat) {
				matchedAll = false
				break
			}
		}
		if !matchedAll {
			continue
		}
		data = append(data, []driver.Value{
			r.id, r.tenantID, r.entityType, r.entityID,
			r.title, r.body, r.tagsJSON, r.metaJSON,
			r.rolesJSON, r.visibility, r.updatedAt,
		})
	}

	return &fakeSearchRows{
		cols: []string{
			"id", "tenant_id", "entity_type", "entity_id",
			"title", "body", "tags_json", "metadata_json",
			"allowed_roles_json", "visibility", "updated_at",
		},
		data: data,
	}, nil
}

type fakeSearchRows struct {
	cols []string
	data [][]driver.Value
	idx  int
}

func (r *fakeSearchRows) Columns() []string { return r.cols }
func (r *fakeSearchRows) Close() error      { return nil }
func (r *fakeSearchRows) Next(dest []driver.Value) error {
	if r.idx >= len(r.data) {
		return io.EOF
	}
	copy(dest, r.data[r.idx])
	r.idx++
	return nil
}
