package companycontext

import (
	"context"
	"database/sql"
	"errors"
	"io/fs"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/runtime/events"
)

func TestFailClosedMultiTenant(t *testing.T) {
	svc := NewService(NewMemoryStore())
	bg := context.Background()

	if _, err := svc.GetProfile(bg); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("expected ErrMissingTenant, got %v", err)
	}
	if _, err := svc.SaveProfile(bg, CompanyProfile{Name: "Acme"}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("expected ErrMissingTenant on SaveProfile, got %v", err)
	}
	if _, _, err := svc.ResolveOwner(bg, "boleto"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("expected ErrMissingTenant on ResolveOwner, got %v", err)
	}
	if _, err := svc.BuildAgentContext(bg, ContextOptions{}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("expected ErrMissingTenant on BuildAgentContext, got %v", err)
	}

	ctxA := tenant.MustWithTenant(bg, "tenant-a")
	ctxB := tenant.MustWithTenant(bg, "tenant-b")

	if _, err := svc.SaveProfile(ctxA, CompanyProfile{Name: "Empresa A"}); err != nil {
		t.Fatalf("SaveProfile A failed: %v", err)
	}
	if _, err := svc.GetProfile(ctxB); !errors.Is(err, ErrNotFound) {
		t.Fatalf("tenant B should not see tenant A profile, got %v", err)
	}

	pol, err := svc.SavePolicy(ctxA, BusinessPolicy{
		Category:        PolicyPagamento,
		Title:           "PIX",
		ContentMarkdown: "Aceitamos PIX imediato.",
		Active:          true,
	})
	if err != nil {
		t.Fatalf("SavePolicy A failed: %v", err)
	}
	if _, err := svc.GetPolicy(ctxB, pol.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("tenant B should not see tenant A policy, got %v", err)
	}
	if err := svc.DeletePolicy(ctxB, pol.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("tenant B should not delete tenant A policy, got %v", err)
	}
}

func TestProfileAndPolicies(t *testing.T) {
	now := time.Date(2027, 1, 2, 12, 0, 0, 0, time.UTC)
	bus := events.NewBus()
	ctx := identity.WithActor(tenant.MustWithTenant(context.Background(), "acme"), identity.Actor{ID: "usr_1"})
	sub, err := bus.Subscribe(ctx, "companycontext.*")
	if err != nil {
		t.Fatalf("Subscribe failed: %v", err)
	}
	defer sub.Close()

	svc := NewService(NewMemoryStore(), WithClock(func() time.Time { return now }), WithEventBus(bus))

	if _, err := svc.SaveProfile(ctx, CompanyProfile{}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput for empty profile name, got %v", err)
	}

	p, err := svc.SaveProfile(ctx, CompanyProfile{
		Name:                 "Acme Cloud",
		LegalName:            "Acme Cloud Ltda",
		Segment:              "SaaS",
		ToneOfVoice:          "clara e acolhedora",
		WritingRules:         []string{"Use frases curtas.", "Seja direto."},
		ForbiddenClaims:      []string{"Nunca prometa SLA de 100%."},
		BusinessHoursSummary: "Seg a Sex, 9h às 18h",
	})
	if err != nil {
		t.Fatalf("SaveProfile failed: %v", err)
	}
	if !p.UpdatedAt.Equal(now) {
		t.Fatalf("expected UpdatedAt %v, got %v", now, p.UpdatedAt)
	}

	p1, err := svc.SavePolicy(ctx, BusinessPolicy{
		Category:        PolicyPagamento,
		Title:           "Reembolso",
		ContentMarkdown: "Até 7 dias após a compra.",
		Priority:        10,
		Active:          true,
		Tags:            []string{"cdc", "pix"},
	})
	if err != nil {
		t.Fatalf("SavePolicy p1 failed: %v", err)
	}
	_, err = svc.SavePolicy(ctx, BusinessPolicy{
		Category:        PolicySuporte,
		Title:           "Rascunho antigo",
		ContentMarkdown: "Inativo.",
		Priority:        99,
		Active:          false,
	})
	if err != nil {
		t.Fatalf("SavePolicy inactive failed: %v", err)
	}

	list, err := svc.ListPolicies(ctx, PolicyPagamento, true)
	if err != nil {
		t.Fatalf("ListPolicies failed: %v", err)
	}
	if len(list) != 1 || list[0].ID != p1.ID {
		t.Fatalf("unexpected policies list: %+v", list)
	}

	if err := svc.DeletePolicy(ctx, p1.ID); err != nil {
		t.Fatalf("DeletePolicy failed: %v", err)
	}
	if _, err := svc.GetPolicy(ctx, p1.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound after delete, got %v", err)
	}

	var emitted []string
	for i := 0; i < 3; i++ {
		select {
		case ev := <-sub.Events():
			emitted = append(emitted, ev.Topic)
		default:
		}
	}
	if len(emitted) < 3 {
		t.Fatalf("expected >= 3 emitted events, got %v", emitted)
	}
}

func TestResolveOwner(t *testing.T) {
	svc := NewService(NewMemoryStore())
	ctx := tenant.MustWithTenant(context.Background(), "acme")

	_, err := svc.SaveOwnershipRule(ctx, OwnershipRule{
		Topic:     "Financeiro",
		Keywords:  []string{"boleto", "nota fiscal", "fatura"},
		OwnerType: OwnerTeam,
		OwnerID:   "team_fin",
		OwnerName: "Time Financeiro",
		Priority:  5,
		Active:    true,
	})
	if err != nil {
		t.Fatalf("SaveOwnershipRule fin failed: %v", err)
	}
	_, err = svc.SaveOwnershipRule(ctx, OwnershipRule{
		Topic:     "Cobrança Enterprise",
		Keywords:  []string{"fatura", "contrato"},
		OwnerType: OwnerUser,
		OwnerID:   "usr_maria",
		OwnerName: "Maria",
		Priority:  20,
		Active:    true,
	})
	if err != nil {
		t.Fatalf("SaveOwnershipRule ent failed: %v", err)
	}
	_, err = svc.SaveOwnershipRule(ctx, OwnershipRule{
		Topic:     "Inativo",
		Keywords:  []string{"boleto", "fatura", "urgente"},
		OwnerType: OwnerAgent,
		OwnerID:   "agt_old",
		OwnerName: "Antigo",
		Priority:  100,
		Active:    false,
	})
	if err != nil {
		t.Fatalf("SaveOwnershipRule inactive failed: %v", err)
	}

	// Empate em 1 keyword ("fatura") -> vence maior prioridade (Maria).
	owner, ok, err := svc.ResolveOwner(ctx, "Preciso da segunda via da fatura")
	if err != nil || !ok {
		t.Fatalf("expected owner match, ok=%v err=%v", ok, err)
	}
	if owner.OwnerID != "usr_maria" {
		t.Fatalf("expected usr_maria by priority, got %s", owner.OwnerID)
	}

	// Mais keywords ("boleto" + "nota fiscal") -> vence Financeiro.
	owner, ok, err = svc.ResolveOwner(ctx, "Emitam nota fiscal e reenviem o boleto")
	if err != nil || !ok {
		t.Fatalf("expected owner match, ok=%v err=%v", ok, err)
	}
	if owner.OwnerID != "team_fin" {
		t.Fatalf("expected team_fin by keyword score, got %s", owner.OwnerID)
	}

	if _, ok, err := svc.ResolveOwner(ctx, "assunto sem regra"); err != nil || ok {
		t.Fatalf("expected no match, ok=%v err=%v", ok, err)
	}
}

func TestStandardRepliesAndRender(t *testing.T) {
	svc := NewService(NewMemoryStore())
	ctx := tenant.MustWithTenant(context.Background(), "acme")

	_, err := svc.SaveStandardReply(ctx, StandardReply{
		Slug:         "boas-vindas",
		Category:     PolicySuporte,
		Title:        "Boas-vindas",
		TemplateBody: "Olá, {{nome}}! Seu protocolo é {{protocolo}}.",
		Channel:      ChannelWhatsApp,
		Tags:         []string{"onboarding"},
	})
	if err != nil {
		t.Fatalf("SaveStandardReply failed: %v", err)
	}

	rendered, err := svc.RenderStandardReply(ctx, "boas-vindas", map[string]string{"nome": "Luiz"})
	if err != nil {
		t.Fatalf("RenderStandardReply failed: %v", err)
	}
	if rendered != "Olá, Luiz! Seu protocolo é {{protocolo}}." {
		t.Fatalf("unexpected rendered reply: %q", rendered)
	}

	list, err := svc.ListStandardReplies(ctx, ChannelWhatsApp, PolicySuporte)
	if err != nil || len(list) != 1 {
		t.Fatalf("expected 1 reply, got len=%d err=%v", len(list), err)
	}
}

func TestBuildAgentContextAndTruncation(t *testing.T) {
	svc := NewService(NewMemoryStore())
	ctx := tenant.MustWithTenant(context.Background(), "acme")

	_, _ = svc.SaveProfile(ctx, CompanyProfile{
		Name:            "Acme",
		ToneOfVoice:     "direta e cordial",
		WritingRules:    []string{"Evite jargões."},
		ForbiddenClaims: []string{"Não garanta aprovação bancária."},
	})
	_, _ = svc.SavePolicy(ctx, BusinessPolicy{
		Category:        PolicyEntrega,
		Title:           "Prazo",
		ContentMarkdown: "Entrega digital imediata após confirmação.",
		Active:          true,
	})
	_, _ = svc.SaveOwnershipRule(ctx, OwnershipRule{
		Topic:     "Suporte Técnico",
		Keywords:  []string{"erro", "bug"},
		OwnerType: OwnerTeam,
		OwnerID:   "eng",
		OwnerName: "Engenharia",
		Active:    true,
	})

	full, err := svc.BuildAgentContext(ctx, ContextOptions{
		Channel:          ChannelWhatsApp,
		Categories:       []PolicyCategory{PolicyEntrega},
		IncludeOwnership: true,
	})
	if err != nil {
		t.Fatalf("BuildAgentContext failed: %v", err)
	}
	for _, want := range []string{"Acme", "direta e cordial", "Prazo", "Engenharia"} {
		if !strings.Contains(full, want) {
			t.Fatalf("expected context to contain %q, got:\n%s", want, full)
		}
	}

	truncated, err := svc.BuildAgentContext(ctx, ContextOptions{
		IncludeOwnership: true,
		MaxChars:         40,
	})
	if err != nil {
		t.Fatalf("BuildAgentContext truncated failed: %v", err)
	}
	if utf8.RuneCountInString(truncated) > 40 {
		t.Fatalf("expected <= 40 runes, got %d", utf8.RuneCountInString(truncated))
	}
}

func TestMigrationsAndSQLStoreRebind(t *testing.T) {
	fsys := Migrations()
	raw, err := fs.ReadFile(fsys, "0001_create_companycontext_tables.sql")
	if err != nil {
		t.Fatalf("expected migration file, got %v", err)
	}
	sqlText := string(raw)
	for _, table := range []string{
		"company_profiles",
		"company_policies",
		"company_ownership_rules",
		"company_standard_replies",
	} {
		if !strings.Contains(sqlText, table) {
			t.Fatalf("migration missing table %q", table)
		}
	}

	if _, err := NewSQLStore(nil); !errors.Is(err, ErrNilDB) {
		t.Fatalf("expected ErrNilDB, got %v", err)
	}

	dummy := &sql.DB{}
	qStore, err := NewSQLStore(dummy)
	if err != nil {
		t.Fatalf("NewSQLStore failed: %v", err)
	}
	pgStore, err := NewSQLStore(dummy, WithPostgresPlaceholders())
	if err != nil {
		t.Fatalf("NewSQLStore pg failed: %v", err)
	}

	sample := "SELECT * FROM company_policies WHERE tenant_id = ? AND id = ?"
	if got := qStore.rebind(sample); got != sample {
		t.Fatalf("expected unchanged placeholders, got %q", got)
	}
	wantPG := "SELECT * FROM company_policies WHERE tenant_id = $1 AND id = $2"
	if got := pgStore.rebind(sample); got != wantPG {
		t.Fatalf("expected %q, got %q", wantPG, got)
	}
}

func TestConcurrencyRace(t *testing.T) {
	svc := NewService(NewMemoryStore())
	ctx := tenant.MustWithTenant(context.Background(), "acme")

	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			_, _ = svc.SaveProfile(ctx, CompanyProfile{Name: "Acme"})
			_, _ = svc.SavePolicy(ctx, BusinessPolicy{
				ID:              "pol_shared",
				Category:        PolicySuporte,
				Title:           "SLA",
				ContentMarkdown: "Resposta em até 1 dia útil.",
				Priority:        n,
				Active:          true,
			})
			_, _ = svc.SaveOwnershipRule(ctx, OwnershipRule{
				ID:        "own_shared",
				Topic:     "Suporte",
				Keywords:  []string{"ajuda"},
				OwnerType: OwnerTeam,
				OwnerID:   "sup",
				OwnerName: "Suporte",
				Active:    true,
			})
			_, _, _ = svc.ResolveOwner(ctx, "preciso de ajuda")
			_, _ = svc.BuildAgentContext(ctx, ContextOptions{IncludeOwnership: true, MaxChars: 120})
		}(i)
	}
	wg.Wait()
}
