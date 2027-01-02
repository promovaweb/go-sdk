package prompts_test

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/ai/prompts"
	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
)

func TestVersioningPublishRollbackArchive(t *testing.T) {
	store := prompts.NewMemoryStore()
	fixed := time.Date(2027, 1, 2, 12, 0, 0, 0, time.UTC)
	svc := prompts.NewService(store, prompts.WithClock(func() time.Time { return fixed }))

	ctx := tenant.MustWithTenant(context.Background(), "acme")
	ctx = identity.WithActor(ctx, identity.Actor{ID: "usr_1", Type: "user"})

	tpl, err := svc.CreateTemplate(ctx, prompts.PromptTemplate{
		Slug: "atendimento",
		Name: "Atendimento",
		Tags: []string{"suporte"},
	})
	if err != nil {
		t.Fatalf("CreateTemplate: %v", err)
	}

	v1, err := svc.CreateVersion(ctx, tpl.ID, prompts.PromptVersion{
		Body: "Olá {{nome}}, bem-vindo à {{ empresa }}!",
		Variables: []prompts.VariableSpec{
			{Name: "nome", Required: true},
			{Name: "empresa", DefaultValue: "Acme"},
		},
		Changelog: "versão inicial",
	})
	if err != nil {
		t.Fatalf("CreateVersion v1: %v", err)
	}
	if v1.Version != 1 || v1.Status != prompts.StatusDraft || v1.CreatedBy != "usr_1" {
		t.Fatalf("unexpected v1: %+v", v1)
	}

	// Render sem versão publicada deve falhar.
	if _, err := svc.Render(ctx, "atendimento", map[string]string{"nome": "Ana"}, ""); !errors.Is(err, prompts.ErrNoPublishedVersion) {
		t.Fatalf("expected ErrNoPublishedVersion, got %v", err)
	}

	if _, err := svc.PublishVersion(ctx, tpl.ID, 1); err != nil {
		t.Fatalf("PublishVersion v1: %v", err)
	}

	// Variável obrigatória ausente.
	if _, err := svc.Render(ctx, "atendimento", map[string]string{}, ""); !errors.Is(err, prompts.ErrMissingVariable) {
		t.Fatalf("expected ErrMissingVariable, got %v", err)
	}

	// Render com default.
	res, err := svc.Render(ctx, "atendimento", map[string]string{"nome": "Ana"}, "")
	if err != nil {
		t.Fatalf("Render v1: %v", err)
	}
	if res.Version != 1 || res.Rendered != "Olá Ana, bem-vindo à Acme!" {
		t.Fatalf("unexpected render v1: %+v", res)
	}

	v2, err := svc.CreateVersion(ctx, tpl.ID, prompts.PromptVersion{
		Body: "Oi {{nome}}, aqui é o suporte v2.",
		Variables: []prompts.VariableSpec{
			{Name: "nome", Required: true},
		},
	})
	if err != nil {
		t.Fatalf("CreateVersion v2: %v", err)
	}
	if v2.Version != 2 {
		t.Fatalf("expected version 2, got %d", v2.Version)
	}
	if _, err := svc.PublishVersion(ctx, tpl.ID, 2); err != nil {
		t.Fatalf("PublishVersion v2: %v", err)
	}

	// Rollback para v1.
	if _, err := svc.RollbackVersion(ctx, tpl.ID, 1); err != nil {
		t.Fatalf("RollbackVersion v1: %v", err)
	}
	res, err = svc.Render(ctx, "atendimento", map[string]string{"nome": "Ana"}, "")
	if err != nil {
		t.Fatalf("Render after rollback: %v", err)
	}
	if res.Version != 1 {
		t.Fatalf("expected version 1 after rollback, got %d", res.Version)
	}

	// Archive v2.
	archived, err := svc.ArchiveVersion(ctx, tpl.ID, 2)
	if err != nil {
		t.Fatalf("ArchiveVersion v2: %v", err)
	}
	if archived.Status != prompts.StatusArchived {
		t.Fatalf("expected archived status, got %s", archived.Status)
	}
}

func TestDeterministicABExperiment(t *testing.T) {
	svc := prompts.NewService(prompts.NewMemoryStore())
	ctx := tenant.MustWithTenant(context.Background(), "acme")

	tpl, err := svc.CreateTemplate(ctx, prompts.PromptTemplate{
		Slug: "vendas",
		Name: "Vendas",
	})
	if err != nil {
		t.Fatalf("CreateTemplate: %v", err)
	}
	if _, err := svc.CreateVersion(ctx, tpl.ID, prompts.PromptVersion{Body: "Versão A"}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.PublishVersion(ctx, tpl.ID, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateVersion(ctx, tpl.ID, prompts.PromptVersion{Body: "Versão B"}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.PublishVersion(ctx, tpl.ID, 2); err != nil {
		t.Fatal(err)
	}

	exp, err := svc.SaveExperiment(ctx, prompts.Experiment{
		ID:         "exp_1",
		TemplateID: tpl.ID,
		Name:       "Teste AB",
		Active:     true,
		Variants: []prompts.ExperimentVariant{
			{Version: 1, Weight: 50, Label: "control"},
			{Version: 2, Weight: 50, Label: "canary"},
		},
	})
	if err != nil {
		t.Fatalf("SaveExperiment: %v", err)
	}

	first, err := svc.Render(ctx, "vendas", nil, "session-abc-123")
	if err != nil {
		t.Fatalf("Render first: %v", err)
	}
	for i := 0; i < 10; i++ {
		again, err := svc.Render(ctx, "vendas", nil, "session-abc-123")
		if err != nil {
			t.Fatalf("Render again: %v", err)
		}
		if again.Version != first.Version || again.VariantLabel != first.VariantLabel || again.ExperimentID != exp.ID {
			t.Fatalf("non-deterministic AB result: first=%+v again=%+v", first, again)
		}
	}

	if err := svc.DeleteExperiment(ctx, exp.ID); err != nil {
		t.Fatalf("DeleteExperiment: %v", err)
	}
}

func TestPlaybooksAndComposeSystemPrompt(t *testing.T) {
	svc := prompts.NewService(prompts.NewMemoryStore())
	ctx := tenant.MustWithTenant(context.Background(), "acme")

	tpl, err := svc.CreateTemplate(ctx, prompts.PromptTemplate{
		Slug: "suporte",
		Name: "Suporte",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateVersion(ctx, tpl.ID, prompts.PromptVersion{
		Body: "Você é o assistente de suporte da {{marca}}.",
		Variables: []prompts.VariableSpec{
			{Name: "marca", Required: true},
		},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.PublishVersion(ctx, tpl.ID, 1); err != nil {
		t.Fatal(err)
	}

	_, err = svc.SavePlaybook(ctx, prompts.Playbook{
		Slug:     "reembolso",
		Name:     "Reembolso de Pedido",
		Triggers: []string{"reembolso", "devolução"},
		Tags:     []string{"financeiro"},
		Active:   true,
		Steps: []prompts.PlaybookStep{
			{Order: 2, Title: "Confirmar prazo", Instruction: "Verifique se está em até 7 dias."},
			{Order: 1, Title: "Consultar pedido", Instruction: "Busque o ID do pedido.", ToolHint: "orders.get"},
		},
		EscalationRules: []string{"Acima de R$ 1.000, escalar para supervisor."},
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = svc.SavePlaybook(ctx, prompts.Playbook{
		Slug:     "inativo",
		Name:     "Reembolso Antigo",
		Triggers: []string{"reembolso"},
		Active:   false,
	})
	if err != nil {
		t.Fatal(err)
	}

	matched, err := svc.MatchPlaybooks(ctx, "quero reembolso", []string{"financeiro"}, 3)
	if err != nil {
		t.Fatalf("MatchPlaybooks: %v", err)
	}
	if len(matched) != 1 || matched[0].Slug != "reembolso" {
		t.Fatalf("unexpected matched playbooks: %+v", matched)
	}

	persona, err := svc.SavePersona(ctx, prompts.Persona{
		Slug:             "clara",
		Name:             "Clara",
		Voice:            "Acolhedora e objetiva",
		Language:         "pt-BR",
		Tone:             "profissional",
		Guidelines:       []string{"Responda de forma clara."},
		ForbiddenPhrases: []string{"não sei", "culpa sua"},
		ChannelRules: map[string]prompts.ChannelRule{
			"whatsapp": {Channel: "whatsapp", MaxChars: 400, Tone: "curto e direto", FormatHints: []string{"Use parágrafos curtos."}},
			"email":    {Channel: "email", MaxChars: 2000, Tone: "formal e completo"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	resWA, err := svc.ComposeSystemPrompt(ctx, "suporte", persona.ID, "whatsapp", map[string]string{"marca": "Promovaweb"}, "s1", matched)
	if err != nil {
		t.Fatalf("ComposeSystemPrompt whatsapp: %v", err)
	}
	for _, want := range []string{"Promovaweb", "Clara", "curto e direto", "400", "não sei", "Consultar pedido", "orders.get", "supervisor"} {
		if !strings.Contains(resWA.Rendered, want) {
			t.Fatalf("whatsapp system prompt missing %q:\n%s", want, resWA.Rendered)
		}
	}

	resEmail, err := svc.ComposeSystemPrompt(ctx, "suporte", persona.ID, "email", map[string]string{"marca": "Promovaweb"}, "s1", nil)
	if err != nil {
		t.Fatalf("ComposeSystemPrompt email: %v", err)
	}
	if !strings.Contains(resEmail.Rendered, "formal e completo") || !strings.Contains(resEmail.Rendered, "2000") {
		t.Fatalf("email system prompt missing channel rules:\n%s", resEmail.Rendered)
	}
}

func TestMultiTenantFailClosedAndIsolation(t *testing.T) {
	svc := prompts.NewService(prompts.NewMemoryStore())

	if _, err := svc.ListTemplates(context.Background()); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("expected ErrMissingTenant, got %v", err)
	}

	ctxA := tenant.MustWithTenant(context.Background(), "tenant-a")
	ctxB := tenant.MustWithTenant(context.Background(), "tenant-b")

	tplA, err := svc.CreateTemplate(ctxA, prompts.PromptTemplate{Slug: "shared-slug", Name: "A"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.GetTemplate(ctxB, tplA.ID); !errors.Is(err, prompts.ErrNotFound) {
		t.Fatalf("tenant B should not read tenant A template, got %v", err)
	}
	if _, err := svc.CreateTemplate(ctxB, prompts.PromptTemplate{Slug: "shared-slug", Name: "B"}); err != nil {
		t.Fatalf("tenant B should be able to reuse slug: %v", err)
	}
}

func TestMigrationsFS(t *testing.T) {
	fsys := prompts.Migrations()
	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		t.Fatalf("ReadDir migrations: %v", err)
	}
	if len(entries) == 0 {
		t.Fatal("expected at least one migration file")
	}
	data, err := fs.ReadFile(fsys, "0001_create_prompts_tables.sql")
	if err != nil {
		t.Fatalf("ReadFile migration: %v", err)
	}
	sqlText := string(data)
	for _, table := range []string{"ai_prompt_templates", "ai_prompt_versions", "ai_prompt_experiments", "ai_playbooks", "ai_personas"} {
		if !strings.Contains(sqlText, table) {
			t.Fatalf("migration missing table %s", table)
		}
	}
}

func TestSQLStorePlaceholdersAndNilDB(t *testing.T) {
	if _, err := prompts.NewSQLStore(nil); !errors.Is(err, prompts.ErrNilDB) {
		t.Fatalf("expected ErrNilDB, got %v", err)
	}

	rec := &recordingDriver{}
	db := sql.OpenDB(&recordingConnector{drv: rec})
	defer db.Close()

	storeSQLite, err := prompts.NewSQLStore(db)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	ctx := context.Background()
	if err := storeSQLite.CreateTemplate(ctx, prompts.PromptTemplate{
		ID: "t1", TenantID: "acme", Slug: "s1", Name: "N1", CreatedAt: now, UpdatedAt: now,
	}); err != nil {
		t.Fatalf("sqlite CreateTemplate: %v", err)
	}
	if !strings.Contains(rec.lastQuery(), "?") || strings.Contains(rec.lastQuery(), "$1") {
		t.Fatalf("expected ? placeholders, got: %s", rec.lastQuery())
	}

	storePG, err := prompts.NewSQLStore(db, prompts.WithPostgresPlaceholders())
	if err != nil {
		t.Fatal(err)
	}
	if err := storePG.CreateTemplate(ctx, prompts.PromptTemplate{
		ID: "t2", TenantID: "acme", Slug: "s2", Name: "N2", CreatedAt: now, UpdatedAt: now,
	}); err != nil {
		t.Fatalf("postgres CreateTemplate: %v", err)
	}
	if !strings.Contains(rec.lastQuery(), "$1") || strings.Contains(rec.lastQuery(), "?") {
		t.Fatalf("expected $1 placeholders, got: %s", rec.lastQuery())
	}
}

func TestConcurrencyRace(t *testing.T) {
	svc := prompts.NewService(prompts.NewMemoryStore())
	ctx := tenant.MustWithTenant(context.Background(), "acme")

	tpl, err := svc.CreateTemplate(ctx, prompts.PromptTemplate{Slug: "conc", Name: "Conc"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateVersion(ctx, tpl.ID, prompts.PromptVersion{Body: "Hi {{u}}", Variables: []prompts.VariableSpec{{Name: "u", Required: true}}}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.PublishVersion(ctx, tpl.ID, 1); err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			user := fmt.Sprintf("u%d", id)
			if _, err := svc.Render(ctx, "conc", map[string]string{"u": user}, user); err != nil {
				t.Errorf("Render(%s): %v", user, err)
			}
			_, _ = svc.SavePlaybook(ctx, prompts.Playbook{
				ID:       fmt.Sprintf("pb_%d", id),
				Slug:     fmt.Sprintf("pb-%d", id),
				Name:     "PB",
				Triggers: []string{"ajuda"},
				Active:   true,
			})
			_, _ = svc.MatchPlaybooks(ctx, "ajuda", nil, 5)
		}(i)
	}
	wg.Wait()
}

// Driver mínimo em memória apenas para validar placeholders e ExecContext do SQLStore.
type recordingDriver struct {
	mu      sync.Mutex
	queries []string
}

func (d *recordingDriver) lastQuery() string {
	d.mu.Lock()
	defer d.mu.Unlock()
	if len(d.queries) == 0 {
		return ""
	}
	return d.queries[len(d.queries)-1]
}

func (d *recordingDriver) record(q string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.queries = append(d.queries, q)
}

type recordingConnector struct{ drv *recordingDriver }

func (c *recordingConnector) Connect(context.Context) (driver.Conn, error) {
	return &recordingConn{drv: c.drv}, nil
}
func (c *recordingConnector) Driver() driver.Driver { return nil }

type recordingConn struct{ drv *recordingDriver }

func (c *recordingConn) Prepare(string) (driver.Stmt, error) { return nil, errors.New("not implemented") }
func (c *recordingConn) Close() error                        { return nil }
func (c *recordingConn) Begin() (driver.Tx, error)           { return nil, errors.New("not implemented") }
func (c *recordingConn) ExecContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Result, error) {
	c.drv.record(query)
	return driver.RowsAffected(1), nil
}
func (c *recordingConn) QueryContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Rows, error) {
	c.drv.record(query)
	return &emptyRows{}, nil
}

type emptyRows struct{}

func (r *emptyRows) Columns() []string         { return nil }
func (r *emptyRows) Close() error              { return nil }
func (r *emptyRows) Next([]driver.Value) error { return io.EOF }
