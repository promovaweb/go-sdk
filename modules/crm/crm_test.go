package crm

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"io/fs"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/runtime/events"
)

func testCtx(t *testing.T, tenantID, userID string) context.Context {
	t.Helper()
	ctx, err := tenant.WithTenant(context.Background(), tenantID)
	if err != nil {
		t.Fatalf("tenant.WithTenant: %v", err)
	}
	if userID != "" {
		ctx = identity.WithActor(ctx, identity.Actor{ID: userID, Type: identity.TypeUser})
	}
	return ctx
}

func TestCompanyAndContacts(t *testing.T) {
	svc := NewService(NewMemoryStore())
	ctx := testCtx(t, "acme", "usr_1")

	comp, err := svc.CreateCompany(ctx, Company{
		Name:      "Promovaweb",
		LegalName: "Promovaweb Tecnologia LTDA",
		TaxID:     "12.345.678/0001-90",
		Domain:    "promovaweb.com",
		Industry:  "SaaS",
		Size:      "11-50",
		CustomFields: map[string]any{
			"tier": "enterprise",
		},
	})
	if err != nil {
		t.Fatalf("CreateCompany: %v", err)
	}
	if comp.OwnerID != "usr_1" {
		t.Fatalf("expected owner usr_1, got %q", comp.OwnerID)
	}

	comp, err = svc.LinkContact(ctx, comp.ID, "cnt_1")
	if err != nil {
		t.Fatalf("LinkContact: %v", err)
	}
	// Idempotent duplicate link
	comp, err = svc.LinkContact(ctx, comp.ID, "cnt_1")
	if err != nil {
		t.Fatalf("LinkContact duplicate: %v", err)
	}
	if len(comp.ContactIDs) != 1 || comp.ContactIDs[0] != "cnt_1" {
		t.Fatalf("unexpected ContactIDs: %#v", comp.ContactIDs)
	}

	comp.Industry = "Software"
	updated, err := svc.UpdateCompany(ctx, comp)
	if err != nil {
		t.Fatalf("UpdateCompany: %v", err)
	}
	if updated.Industry != "Software" {
		t.Fatalf("expected Software, got %q", updated.Industry)
	}

	list, err := svc.ListCompanies(ctx, CompanyFilter{Query: "promovaweb"})
	if err != nil || len(list) != 1 {
		t.Fatalf("ListCompanies: len=%d err=%v", len(list), err)
	}
}

func TestPipelinesStagesDealsAndTransitions(t *testing.T) {
	now := time.Date(2027, 1, 10, 10, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }

	bus := events.NewBus()
	defer bus.Close()

	svc := NewService(NewMemoryStore(), WithEventBus(bus), WithClock(clock))
	ctx := testCtx(t, "acme", "rep_1")

	salesPip, err := svc.CreatePipeline(ctx, Pipeline{Name: "Vendas", Currency: "BRL", IsDefault: true})
	if err != nil {
		t.Fatalf("CreatePipeline sales: %v", err)
	}
	sQual, err := svc.AddStage(ctx, Stage{PipelineID: salesPip.ID, Name: "Qualificação", Probability: 20, Kind: StageOpen, RottenDays: 5, Position: 1})
	if err != nil {
		t.Fatalf("AddStage qual: %v", err)
	}
	sProp, err := svc.AddStage(ctx, Stage{PipelineID: salesPip.ID, Name: "Proposta", Probability: 60, Kind: StageOpen, RottenDays: 7, Position: 2})
	if err != nil {
		t.Fatalf("AddStage prop: %v", err)
	}
	sWon, err := svc.AddStage(ctx, Stage{PipelineID: salesPip.ID, Name: "Ganho", Probability: 100, Kind: StageWon, Position: 3})
	if err != nil {
		t.Fatalf("AddStage won: %v", err)
	}

	onbPip, err := svc.CreatePipeline(ctx, Pipeline{Name: "Onboarding", Currency: "BRL"})
	if err != nil {
		t.Fatalf("CreatePipeline onboarding: %v", err)
	}
	sKickoff, err := svc.AddStage(ctx, Stage{PipelineID: onbPip.ID, Name: "Kickoff", Probability: 100, Kind: StageOpen, Position: 1})
	if err != nil {
		t.Fatalf("AddStage kickoff: %v", err)
	}

	pips, err := svc.ListPipelines(ctx)
	if err != nil || len(pips) != 2 {
		t.Fatalf("ListPipelines: len=%d err=%v", len(pips), err)
	}

	deal, err := svc.CreateDeal(ctx, Deal{
		PipelineID:  salesPip.ID,
		StageID:     sQual.ID,
		Title:       "Licença Enterprise",
		CompanyID:   "cmp_1",
		ContactID:   "cnt_1",
		ValueCents:  500000, // R$ 5.000,00
		UTMSource:   "google",
		UTMMedium:   "cpc",
		UTMCampaign: "q1",
	})
	if err != nil {
		t.Fatalf("CreateDeal: %v", err)
	}

	// Link chat conversation
	deal, err = svc.LinkConversation(ctx, deal.ID, "conv_whatsapp_99")
	if err != nil {
		t.Fatalf("LinkConversation: %v", err)
	}
	if len(deal.ConversationIDs) != 1 || deal.ConversationIDs[0] != "conv_whatsapp_99" {
		t.Fatalf("unexpected ConversationIDs: %#v", deal.ConversationIDs)
	}

	// Advance clock by 48h and move stage
	now = now.Add(48 * time.Hour)
	deal, tr, err := svc.MoveStage(ctx, deal.ID, sProp.ID)
	if err != nil {
		t.Fatalf("MoveStage: %v", err)
	}
	if tr.DurationInPreviousStage != 48*time.Hour {
		t.Fatalf("expected 48h duration, got %v", tr.DurationInPreviousStage)
	}

	// Mark won -> moves to StageWon automatically
	now = now.Add(24 * time.Hour)
	deal, err = svc.MarkWon(ctx, deal.ID)
	if err != nil {
		t.Fatalf("MarkWon: %v", err)
	}
	if deal.StageID != sWon.ID || deal.WonAt == nil {
		t.Fatalf("expected deal in won stage with WonAt set: %+v", deal)
	}

	// Clone won Sales deal into Onboarding pipeline
	onbDeal, err := svc.CloneToPipeline(ctx, deal.ID, onbPip.ID, sKickoff.ID)
	if err != nil {
		t.Fatalf("CloneToPipeline: %v", err)
	}
	if onbDeal.ID == deal.ID || onbDeal.PipelineID != onbPip.ID || onbDeal.WonAt != nil {
		t.Fatalf("unexpected cloned deal: %+v", onbDeal)
	}

	// Move cloned deal back to sales pipeline via MoveToPipeline
	movedDeal, moveTr, err := svc.MoveToPipeline(ctx, onbDeal.ID, salesPip.ID, sQual.ID)
	if err != nil {
		t.Fatalf("MoveToPipeline: %v", err)
	}
	if movedDeal.PipelineID != salesPip.ID || moveTr.FromPipelineID != onbPip.ID || moveTr.ToPipelineID != salesPip.ID {
		t.Fatalf("unexpected MoveToPipeline result: deal=%+v tr=%+v", movedDeal, moveTr)
	}

	transitions, err := svc.ListStageTransitions(ctx, deal.ID)
	if err != nil || len(transitions) != 2 {
		t.Fatalf("expected 2 transitions for original deal, got %d (err=%v)", len(transitions), err)
	}
}

func TestRottenDeals(t *testing.T) {
	now := time.Date(2027, 2, 1, 9, 0, 0, 0, time.UTC)
	svc := NewService(NewMemoryStore(), WithClock(func() time.Time { return now }))
	ctx := testCtx(t, "acme", "rep_1")

	pip, _ := svc.CreatePipeline(ctx, Pipeline{Name: "Vendas"})
	st, _ := svc.AddStage(ctx, Stage{PipelineID: pip.ID, Name: "Contato", Probability: 10, Kind: StageOpen, RottenDays: 3, Position: 1})

	d1, _ := svc.CreateDeal(ctx, Deal{PipelineID: pip.ID, StageID: st.ID, Title: "Deal Antigo", ValueCents: 100000})

	// Advance 4 days -> d1 is rotten
	now = now.Add(4 * 24 * time.Hour)
	_, _ = svc.CreateDeal(ctx, Deal{PipelineID: pip.ID, StageID: st.ID, Title: "Deal Novo", ValueCents: 200000})

	rotten, err := svc.ListRottenDeals(ctx, pip.ID)
	if err != nil {
		t.Fatalf("ListRottenDeals: %v", err)
	}
	if len(rotten) != 1 || rotten[0].ID != d1.ID {
		t.Fatalf("expected only d1 rotten, got %+v", rotten)
	}
}

func TestProposalLifecycleAndHTML(t *testing.T) {
	now := time.Date(2027, 3, 15, 12, 0, 0, 0, time.UTC)
	svc := NewService(NewMemoryStore(), WithClock(func() time.Time { return now }))
	ctx := testCtx(t, "acme", "rep_1")

	comp, _ := svc.CreateCompany(ctx, Company{Name: "Cliente Alpha", LegalName: "Alpha S.A.", TaxID: "99.888.777/0001-66"})
	pip, _ := svc.CreatePipeline(ctx, Pipeline{Name: "Vendas"})
	st, _ := svc.AddStage(ctx, Stage{PipelineID: pip.ID, Name: "Proposta", Probability: 50, Kind: StageOpen, Position: 1})
	deal, _ := svc.CreateDeal(ctx, Deal{PipelineID: pip.ID, StageID: st.ID, Title: "Projeto Alpha", CompanyID: comp.ID, ValueCents: 100000})

	validUntil := now.Add(15 * 24 * time.Hour)
	prop, err := svc.CreateProposal(ctx, Proposal{
		DealID:        deal.ID,
		DiscountCents: 5000, // R$ 50,00
		ValidUntil:    &validUntil,
		Notes:         "Pagamento em 30 dias.",
		Items: []ProposalItem{
			{Description: "Setup Inicial", Quantity: 1, UnitPriceCents: 150000},
			{Description: "Licença Mensal", Quantity: 3, UnitPriceCents: 50000, DiscountCents: 10000},
		},
	})
	if err != nil {
		t.Fatalf("CreateProposal: %v", err)
	}
	if prop.Number != "PROP-2027-00001" {
		t.Fatalf("expected PROP-2027-00001, got %q", prop.Number)
	}
	// Item 1: 150000, Item 2: 150000 - 10000 = 140000 -> Subtotal = 290000, Total = 285000
	if prop.SubtotalCents != 290000 || prop.TotalCents != 285000 {
		t.Fatalf("unexpected totals: subtotal=%d total=%d", prop.SubtotalCents, prop.TotalCents)
	}

	prop, err = svc.SendProposal(ctx, prop.ID)
	if err != nil || prop.Status != ProposalSent {
		t.Fatalf("SendProposal: status=%s err=%v", prop.Status, err)
	}

	prop, err = svc.RecordProposalView(ctx, prop.ID)
	if err != nil || prop.Status != ProposalViewed || prop.ViewedAt == nil {
		t.Fatalf("RecordProposalView: status=%s err=%v", prop.Status, err)
	}

	prop, err = svc.AcceptProposal(ctx, prop.ID, "diretor@alpha.com")
	if err != nil || prop.Status != ProposalAccepted || prop.AcceptedAt == nil {
		t.Fatalf("AcceptProposal: status=%s err=%v", prop.Status, err)
	}

	// Verify deal value updated
	updatedDeal, err := svc.GetDeal(ctx, deal.ID)
	if err != nil || updatedDeal.ValueCents != 285000 {
		t.Fatalf("expected deal value 285000 after proposal accept, got %d (err=%v)", updatedDeal.ValueCents, err)
	}

	// Render HTML for infra/pdf
	htmlOut, err := RenderProposalHTML(prop, &comp, "Promovaweb")
	if err != nil {
		t.Fatalf("RenderProposalHTML: %v", err)
	}
	for _, want := range []string{"@page", "PROP-2027-00001", "Cliente Alpha", "R$ 2850,00", "Setup Inicial"} {
		if !strings.Contains(htmlOut, want) {
			t.Fatalf("expected HTML to contain %q", want)
		}
	}

	// Create second proposal and reject it
	prop2, err := svc.CreateProposal(ctx, Proposal{
		DealID: deal.ID,
		Items:  []ProposalItem{{Description: "Extra", Quantity: 1, UnitPriceCents: 10000}},
	})
	if err != nil || prop2.Number != "PROP-2027-00002" || prop2.Version != 2 {
		t.Fatalf("CreateProposal v2: num=%s ver=%d err=%v", prop2.Number, prop2.Version, err)
	}
	prop2, err = svc.RejectProposal(ctx, prop2.ID, "Fora do orçamento")
	if err != nil || prop2.Status != ProposalRejected {
		t.Fatalf("RejectProposal: status=%s err=%v", prop2.Status, err)
	}
}

func TestActivitiesAndTimeline360(t *testing.T) {
	now := time.Date(2027, 4, 1, 14, 0, 0, 0, time.UTC)
	svc := NewService(NewMemoryStore(), WithClock(func() time.Time { return now }))
	ctx := testCtx(t, "acme", "rep_1")

	comp, _ := svc.CreateCompany(ctx, Company{Name: "Beta Corp"})
	comp, _ = svc.LinkContact(ctx, comp.ID, "cnt_beta")
	pip, _ := svc.CreatePipeline(ctx, Pipeline{Name: "Vendas"})
	st, _ := svc.AddStage(ctx, Stage{PipelineID: pip.ID, Name: "Lead", Probability: 10, Kind: StageOpen, Position: 1})
	deal, _ := svc.CreateDeal(ctx, Deal{PipelineID: pip.ID, StageID: st.ID, Title: "Deal Beta", CompanyID: comp.ID, ContactID: "cnt_beta", ValueCents: 50000})
	_, _ = svc.LinkConversation(ctx, deal.ID, "conv_123")

	act, err := svc.CreateActivity(ctx, Activity{
		Kind:      ActivityCall,
		DealID:    deal.ID,
		ContactID: "cnt_beta",
		CompanyID: comp.ID,
		Subject:   "Ligação de discovery",
	})
	if err != nil {
		t.Fatalf("CreateActivity: %v", err)
	}
	act, err = svc.CompleteActivity(ctx, act.ID)
	if err != nil || act.CompletedAt == nil {
		t.Fatalf("CompleteActivity: err=%v", err)
	}

	// Custom timeline event linked to contact and conversation
	_, err = svc.RecordEvent(ctx, TimelineEvent{
		SubjectType:    SubjectContact,
		SubjectID:      "cnt_beta",
		ConversationID: "conv_123",
		Kind:           "whatsapp.message",
		Channel:        "whatsapp",
		Title:          "Mensagem recebida no WhatsApp",
		Body:           "Podemos agendar amanhã?",
	})
	if err != nil {
		t.Fatalf("RecordEvent: %v", err)
	}

	// Unified 360 timeline by CompanyID should include deal events + contact events
	unified, err := svc.GetTimeline(ctx, TimelineFilter{CompanyID: comp.ID})
	if err != nil {
		t.Fatalf("GetTimeline unified: %v", err)
	}
	if len(unified) < 4 {
		t.Fatalf("expected at least 4 unified timeline events for company, got %d", len(unified))
	}

	// Filtered by ConversationID and Kind
	filtered, err := svc.GetTimeline(ctx, TimelineFilter{
		CompanyID:      comp.ID,
		ConversationID: "conv_123",
		Kind:           "whatsapp.message",
	})
	if err != nil || len(filtered) != 1 || filtered[0].Channel != "whatsapp" {
		t.Fatalf("expected 1 filtered whatsapp event, got %+v (err=%v)", filtered, err)
	}
}

func TestForecastAndPipelineAnalytics(t *testing.T) {
	now := time.Date(2027, 5, 1, 10, 0, 0, 0, time.UTC)
	svc := NewService(NewMemoryStore(), WithClock(func() time.Time { return now }))
	ctx := testCtx(t, "acme", "rep_1")

	pip, _ := svc.CreatePipeline(ctx, Pipeline{Name: "Vendas"})
	s1, _ := svc.AddStage(ctx, Stage{PipelineID: pip.ID, Name: "Qualificação", Probability: 20, Kind: StageOpen, RottenDays: 2, Position: 1})
	s2, _ := svc.AddStage(ctx, Stage{PipelineID: pip.ID, Name: "Negociação", Probability: 80, Kind: StageOpen, RottenDays: 5, Position: 2})
	_, _ = svc.AddStage(ctx, Stage{PipelineID: pip.ID, Name: "Ganho", Probability: 100, Kind: StageWon, Position: 3})
	_, _ = svc.AddStage(ctx, Stage{PipelineID: pip.ID, Name: "Perdido", Probability: 0, Kind: StageLost, Position: 4})

	// Open deal 1: 100_000 * 20% = 20_000
	_, _ = svc.CreateDeal(ctx, Deal{PipelineID: pip.ID, StageID: s1.ID, Title: "D1", OwnerID: "rep_1", ValueCents: 100000})
	// Open deal 2: 200_000 * 80% = 160_000
	_, _ = svc.CreateDeal(ctx, Deal{PipelineID: pip.ID, StageID: s2.ID, Title: "D2", OwnerID: "rep_2", ValueCents: 200000})
	// Deal 3 -> Won after 48h
	d3, _ := svc.CreateDeal(ctx, Deal{PipelineID: pip.ID, StageID: s2.ID, Title: "D3", OwnerID: "rep_1", ValueCents: 300000})
	// Deal 4 -> Lost
	d4, _ := svc.CreateDeal(ctx, Deal{PipelineID: pip.ID, StageID: s1.ID, Title: "D4", OwnerID: "rep_2", ValueCents: 50000})

	now = now.Add(48 * time.Hour) // 2 days -> D1 is rotten!
	_, _ = svc.MarkWon(ctx, d3.ID)
	_, _ = svc.MarkLost(ctx, d4.ID, "Preço")

	fc, err := svc.GetForecast(ctx, pip.ID)
	if err != nil {
		t.Fatalf("GetForecast: %v", err)
	}
	if fc.TotalOpenCount != 2 || fc.TotalOpenCents != 300000 || fc.WeightedCents != 180000 {
		t.Fatalf("unexpected open forecast: %+v", fc)
	}
	if fc.WonCount != 1 || fc.WonCents != 300000 || fc.LostCount != 1 || fc.LostCents != 50000 {
		t.Fatalf("unexpected closed forecast: %+v", fc)
	}
	if fc.AvgDealCents != 300000 || fc.AvgSalesCycle != 48*time.Hour {
		t.Fatalf("unexpected avg metrics: %+v", fc)
	}

	an, err := svc.GetPipelineAnalytics(ctx, pip.ID)
	if err != nil {
		t.Fatalf("GetPipelineAnalytics: %v", err)
	}
	if an.RottenDealsCount != 1 || len(an.ByStage) != 4 || len(an.ByOwner) != 2 {
		t.Fatalf("unexpected analytics: %+v", an)
	}
}

func TestMigrationsFS(t *testing.T) {
	mfs := Migrations()
	entries, err := fs.ReadDir(mfs, ".")
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	if len(entries) == 0 {
		t.Fatal("expected at least one migration file")
	}
	data, err := fs.ReadFile(mfs, "0001_create_crm_tables.sql")
	if err != nil {
		t.Fatalf("ReadFile migration: %v", err)
	}
	if !strings.Contains(string(data), "CREATE TABLE IF NOT EXISTS crm_deals") {
		t.Fatal("migration missing crm_deals table")
	}
}

func TestFailClosedAndMultiTenantIsolation(t *testing.T) {
	svc := NewService(NewMemoryStore())

	// Missing tenant must fail closed
	if _, err := svc.CreateCompany(context.Background(), Company{Name: "NoTenant"}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("expected ErrMissingTenant, got %v", err)
	}

	ctxA := testCtx(t, "tenant-a", "u1")
	ctxB := testCtx(t, "tenant-b", "u2")

	compA, err := svc.CreateCompany(ctxA, Company{Name: "Empresa A"})
	if err != nil {
		t.Fatalf("CreateCompany A: %v", err)
	}

	// Tenant B cannot see Tenant A's company
	if _, err := svc.GetCompany(ctxB, compA.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound across tenants, got %v", err)
	}
}

func TestConcurrencyRace(t *testing.T) {
	svc := NewService(NewMemoryStore())
	ctx := testCtx(t, "acme", "rep_1")

	pip, _ := svc.CreatePipeline(ctx, Pipeline{Name: "Vendas"})
	st, _ := svc.AddStage(ctx, Stage{PipelineID: pip.ID, Name: "Lead", Probability: 25, Kind: StageOpen, Position: 1})

	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			d, err := svc.CreateDeal(ctx, Deal{PipelineID: pip.ID, StageID: st.ID, Title: "Concurrent Deal", ValueCents: 10000})
			if err != nil {
				t.Errorf("CreateDeal: %v", err)
				return
			}
			_, _ = svc.CreateProposal(ctx, Proposal{
				DealID: d.ID,
				Items:  []ProposalItem{{Description: "Item", Quantity: 1, UnitPriceCents: 10000}},
			})
			_, _ = svc.GetForecast(ctx, pip.ID)
		}()
	}
	wg.Wait()

	props, err := svc.ListProposals(ctx, "")
	if err != nil || len(props) != 20 {
		t.Fatalf("expected 20 proposals, got %d (err=%v)", len(props), err)
	}
}

// --- Offline SQLStore test using minimal in-process database/sql/driver stub ---

type stubDriver struct{}

func (stubDriver) Open(string) (driver.Conn, error) { return &stubConn{}, nil }

type stubConn struct{}

func (c *stubConn) Prepare(string) (driver.Stmt, error) { return nil, errors.New("not implemented") }
func (c *stubConn) Close() error                        { return nil }
func (c *stubConn) Begin() (driver.Tx, error)           { return nil, errors.New("not implemented") }
func (c *stubConn) ExecContext(_ context.Context, _ string, _ []driver.NamedValue) (driver.Result, error) {
	return driver.RowsAffected(1), nil
}
func (c *stubConn) QueryContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Rows, error) {
	if strings.Contains(query, "COUNT(*)") {
		return &stubRows{cols: []string{"count"}, data: [][]driver.Value{{int64(0)}}}, nil
	}
	return &stubRows{cols: []string{"id"}}, nil
}

type stubRows struct {
	cols []string
	data [][]driver.Value
	idx  int
}

func (r *stubRows) Columns() []string { return r.cols }
func (r *stubRows) Close() error      { return nil }
func (r *stubRows) Next(dest []driver.Value) error {
	if r.idx >= len(r.data) {
		return errors.New("EOF")
	}
	copy(dest, r.data[r.idx])
	r.idx++
	return nil
}

var registerStubOnce sync.Once

func TestSQLStoreConstructionAndRebind(t *testing.T) {
	if _, err := NewSQLStore(nil); !errors.Is(err, ErrNilDB) {
		t.Fatalf("expected ErrNilDB, got %v", err)
	}

	registerStubOnce.Do(func() {
		sql.Register("crm_stub_driver", stubDriver{})
	})
	db, err := sql.Open("crm_stub_driver", "")
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	defer db.Close()

	st, err := NewSQLStore(db, WithPostgresPlaceholders(true))
	if err != nil {
		t.Fatalf("NewSQLStore: %v", err)
	}
	got := st.rebind("SELECT * FROM crm_deals WHERE tenant_id = ? AND id = ?")
	if got != "SELECT * FROM crm_deals WHERE tenant_id = $1 AND id = $2" {
		t.Fatalf("unexpected rebind: %q", got)
	}

	ctx := context.Background()
	if err := st.SaveCompany(ctx, Company{ID: "cmp_1", TenantID: "acme", Name: "Acme", CreatedAt: time.Now(), UpdatedAt: time.Now()}); err != nil {
		t.Fatalf("SQLStore.SaveCompany: %v", err)
	}
	num, err := st.NextProposalNumber(ctx, "acme", 2027)
	if err != nil || num != "PROP-2027-00001" {
		t.Fatalf("SQLStore.NextProposalNumber: num=%q err=%v", num, err)
	}
}
