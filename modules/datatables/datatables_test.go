package datatables_test

import (
	"bytes"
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
	"sync/atomic"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/infra/csv"
	"github.com/promovaweb/go-sdk/modules/datatables"
	"github.com/promovaweb/go-sdk/runtime/events"
)

func testCtx(tenantID, actorID string) context.Context {
	ctx := tenant.MustWithTenant(context.Background(), tenantID)
	if actorID != "" {
		ctx = identity.WithActor(ctx, identity.Actor{
			ID:       actorID,
			Type:     identity.TypeAgent,
			TenantID: tenantID,
		})
	}
	return ctx
}

func TestFailClosedMultiTenantIsolation(t *testing.T) {
	t.Parallel()

	svc := datatables.NewService(datatables.NewMemoryStore())
	bg := context.Background()

	if _, err := svc.CreateTable(bg, datatables.Table{Name: "Leads"}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("expected ErrMissingTenant on CreateTable, got %v", err)
	}
	if _, err := svc.ListTables(bg); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("expected ErrMissingTenant on ListTables, got %v", err)
	}
	if _, err := svc.QueryRows(bg, "tbl_1", datatables.Query{}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("expected ErrMissingTenant on QueryRows, got %v", err)
	}

	ctxA := testCtx("tenant-a", "usr_a")
	ctxB := testCtx("tenant-b", "usr_b")

	tblA, err := svc.CreateTable(ctxA, datatables.Table{
		Slug: "clientes",
		Name: "Clientes A",
		Mode: datatables.ModeStructured,
		Columns: []datatables.Column{
			{Key: "email", Name: "E-mail", Type: datatables.ColumnEmail, Required: true, Unique: true},
		},
	})
	if err != nil {
		t.Fatalf("CreateTable A: %v", err)
	}

	// Mesmo slug em outro tenant é permitido.
	tblB, err := svc.CreateTable(ctxB, datatables.Table{
		Slug: "clientes",
		Name: "Clientes B",
		Mode: datatables.ModeStructured,
		Columns: []datatables.Column{
			{Key: "email", Name: "E-mail", Type: datatables.ColumnEmail, Required: true, Unique: true},
		},
	})
	if err != nil {
		t.Fatalf("CreateTable B with same slug: %v", err)
	}

	rowA, err := svc.InsertRow(ctxA, tblA.ID, map[string]any{"email": "contato@empresa.com"})
	if err != nil {
		t.Fatalf("InsertRow A: %v", err)
	}
	// Mesmo valor unique em outro tenant não conflita.
	if _, err := svc.InsertRow(ctxB, tblB.ID, map[string]any{"email": "contato@empresa.com"}); err != nil {
		t.Fatalf("InsertRow B same email: %v", err)
	}

	// Tenant B não acessa nem exclui recursos do Tenant A.
	if _, err := svc.GetTable(ctxB, tblA.ID); !errors.Is(err, datatables.ErrNotFound) {
		t.Fatalf("expected ErrNotFound cross-tenant GetTable, got %v", err)
	}
	if _, err := svc.GetRow(ctxB, tblA.ID, rowA.ID); !errors.Is(err, datatables.ErrNotFound) {
		t.Fatalf("expected ErrNotFound cross-tenant GetRow, got %v", err)
	}
	if err := svc.DeleteRow(ctxB, tblA.ID, rowA.ID); !errors.Is(err, datatables.ErrNotFound) {
		t.Fatalf("expected ErrNotFound cross-tenant DeleteRow, got %v", err)
	}
	if err := svc.DeleteTable(ctxB, tblA.ID); !errors.Is(err, datatables.ErrNotFound) {
		t.Fatalf("expected ErrNotFound cross-tenant DeleteTable, got %v", err)
	}
}

func TestStructuredModeAllColumnTypesUniquenessAndEvolution(t *testing.T) {
	t.Parallel()

	fixedNow := time.Date(2027, 1, 2, 15, 0, 0, 0, time.UTC)
	svc := datatables.NewService(
		datatables.NewMemoryStore(),
		datatables.WithClock(func() time.Time { return fixedNow }),
	)
	ctx := testCtx("acme", "agent_1")

	// Tabela alvo para testar ColumnRelation.
	companiesTbl, err := svc.CreateTable(ctx, datatables.Table{
		Slug: "companies",
		Name: "Empresas",
		Mode: datatables.ModeStructured,
		Columns: []datatables.Column{
			{Key: "name", Name: "Nome", Type: datatables.ColumnText, Required: true},
		},
	})
	if err != nil {
		t.Fatalf("CreateTable companies: %v", err)
	}
	companyRow, err := svc.InsertRow(ctx, companiesTbl.ID, map[string]any{"name": "Promovaweb"})
	if err != nil {
		t.Fatalf("InsertRow company: %v", err)
	}

	dealsTbl, err := svc.CreateTable(ctx, datatables.Table{
		Slug:        "deals",
		Name:        "Negócios",
		Description: "Pipeline comercial",
		Mode:        datatables.ModeStructured,
		Columns: []datatables.Column{
			{Key: "code", Name: "Código", Type: datatables.ColumnText, Required: true, Unique: true},
			{Key: "notes", Name: "Notas", Type: datatables.ColumnTextarea},
			{Key: "seats", Name: "Assentos", Type: datatables.ColumnInteger, DefaultValue: 1},
			{Key: "discount", Name: "Desconto", Type: datatables.ColumnNumber, DefaultValue: 0.0},
			{Key: "amount_cents", Name: "Valor (centavos)", Type: datatables.ColumnMoneyCents, Required: true},
			{Key: "active", Name: "Ativo", Type: datatables.ColumnBoolean, DefaultValue: true},
			{Key: "close_date", Name: "Fechamento", Type: datatables.ColumnDate},
			{Key: "contacted_at", Name: "Último Contato", Type: datatables.ColumnDatetime},
			{Key: "stage", Name: "Etapa", Type: datatables.ColumnSelect, Options: []string{"lead", "proposal", "won"}, DefaultValue: "lead"},
			{Key: "tags", Name: "Tags", Type: datatables.ColumnMultiSelect, Options: []string{"vip", "inbound", "outbound"}},
			{Key: "owner_email", Name: "E-mail", Type: datatables.ColumnEmail, Required: true},
			{Key: "website", Name: "Website", Type: datatables.ColumnURL},
			{Key: "extra", Name: "Extra JSON", Type: datatables.ColumnJSON},
			{Key: "company_id", Name: "Empresa", Type: datatables.ColumnRelation, RelationTableID: companiesTbl.ID},
		},
	})
	if err != nil {
		t.Fatalf("CreateTable deals: %v", err)
	}

	// Slug duplicado no mesmo tenant falha com ErrAlreadyExists.
	if _, err := svc.CreateTable(ctx, datatables.Table{Slug: "deals", Name: "Duplicada"}); !errors.Is(err, datatables.ErrAlreadyExists) {
		t.Fatalf("expected ErrAlreadyExists for duplicate slug, got %v", err)
	}

	row1, err := svc.InsertRow(ctx, dealsTbl.ID, map[string]any{
		"code":         "DL-001",
		"notes":        "Negócio prioritário\nQ1",
		"discount":     12.5,
		"amount_cents": int64(299900),
		"close_date":   "2027-02-15",
		"contacted_at": "2027-01-02T14:30:00Z",
		"tags":         []string{"vip", "inbound"},
		"owner_email":  "Vendas@Promovaweb.com",
		"website":      "https://promovaweb.com",
		"extra":        map[string]any{"origin": "orkesio", "score": 98},
		"company_id":   companyRow.ID,
	})
	if err != nil {
		t.Fatalf("InsertRow valid deal: %v", err)
	}
	if row1.Data["seats"] != int64(1) || row1.Data["active"] != true || row1.Data["stage"] != "lead" {
		t.Fatalf("defaults not applied properly: %+v", row1.Data)
	}
	if row1.Data["amount_cents"] != int64(299900) {
		t.Fatalf("expected int64 money_cents, got %T (%v)", row1.Data["amount_cents"], row1.Data["amount_cents"])
	}
	if row1.Data["owner_email"] != "vendas@promovaweb.com" {
		t.Fatalf("expected normalized lowercase email, got %v", row1.Data["owner_email"])
	}

	// Violação de unicidade em "code".
	_, err = svc.InsertRow(ctx, dealsTbl.ID, map[string]any{
		"code":         "DL-001",
		"amount_cents": 1000,
		"owner_email":  "outro@promovaweb.com",
	})
	if !errors.Is(err, datatables.ErrUniqueViolation) {
		t.Fatalf("expected ErrUniqueViolation, got %v", err)
	}

	// Validação de coluna desconhecida, select inválido, email inválido, url inválida e relação inexistente.
	invalidCases := []map[string]any{
		{"code": "DL-002", "amount_cents": 100, "owner_email": "a@b.com", "unknown_col": "x"},
		{"code": "DL-002", "amount_cents": 100, "owner_email": "a@b.com", "stage": "invalid_stage"},
		{"code": "DL-002", "amount_cents": 100, "owner_email": "not-an-email"},
		{"code": "DL-002", "amount_cents": 100, "owner_email": "a@b.com", "website": "javascript:alert(1)"},
		{"code": "DL-002", "amount_cents": 100, "owner_email": "a@b.com", "company_id": "row_nonexistent"},
	}
	for i, bad := range invalidCases {
		if _, err := svc.InsertRow(ctx, dealsTbl.ID, bad); !errors.Is(err, datatables.ErrValidation) {
			t.Fatalf("case %d: expected ErrValidation, got %v", i, err)
		}
	}

	// Evolução de colunas: AddColumn com DefaultValue faz backfill nas linhas existentes.
	dealsTbl, err = svc.AddColumn(ctx, dealsTbl.ID, datatables.Column{
		Key:          "priority",
		Name:         "Prioridade",
		Type:         datatables.ColumnSelect,
		Options:      []string{"low", "medium", "high"},
		Required:     true,
		DefaultValue: "medium",
	})
	if err != nil {
		t.Fatalf("AddColumn with default: %v", err)
	}

	reloadedRow, err := svc.GetRow(ctx, dealsTbl.ID, row1.ID)
	if err != nil {
		t.Fatalf("GetRow after AddColumn: %v", err)
	}
	if reloadedRow.Data["priority"] != "medium" {
		t.Fatalf("expected backfilled priority=medium, got %v", reloadedRow.Data["priority"])
	}

	// UpdateColumn (renomeando chave + adicionando opção).
	dealsTbl, err = svc.UpdateColumn(ctx, dealsTbl.ID, "priority", datatables.Column{
		Key:          "deal_priority",
		Name:         "Prioridade Comercial",
		Type:         datatables.ColumnSelect,
		Options:      []string{"low", "medium", "high", "critical"},
		Required:     true,
		DefaultValue: "medium",
	})
	if err != nil {
		t.Fatalf("UpdateColumn: %v", err)
	}
	reloadedRow, _ = svc.GetRow(ctx, dealsTbl.ID, row1.ID)
	if reloadedRow.Data["deal_priority"] != "medium" {
		t.Fatalf("expected migrated key deal_priority=medium, got %+v", reloadedRow.Data)
	}

	// ReorderColumns: coloca deal_priority na frente.
	keys := make([]string, 0, len(dealsTbl.Columns))
	keys = append(keys, "deal_priority")
	for _, c := range dealsTbl.Columns {
		if c.Key != "deal_priority" {
			keys = append(keys, c.Key)
		}
	}
	dealsTbl, err = svc.ReorderColumns(ctx, dealsTbl.ID, keys)
	if err != nil {
		t.Fatalf("ReorderColumns: %v", err)
	}
	if dealsTbl.Columns[0].Key != "deal_priority" || dealsTbl.Columns[0].Position != 0 {
		t.Fatalf("expected deal_priority at position 0, got %+v", dealsTbl.Columns[0])
	}

	// RemoveColumn remove a coluna e limpa a chave nas linhas.
	dealsTbl, err = svc.RemoveColumn(ctx, dealsTbl.ID, "notes")
	if err != nil {
		t.Fatalf("RemoveColumn: %v", err)
	}
	reloadedRow, _ = svc.GetRow(ctx, dealsTbl.ID, row1.ID)
	if _, hasNotes := reloadedRow.Data["notes"]; hasNotes {
		t.Fatalf("expected notes key to be removed from row data: %+v", reloadedRow.Data)
	}

	// ExportTableJSONSchema reflete fielmente todas as colunas estruturadas.
	schema, err := svc.ExportTableJSONSchema(ctx, dealsTbl.ID)
	if err != nil {
		t.Fatalf("ExportTableJSONSchema: %v", err)
	}
	props, ok := schema["properties"].(map[string]any)
	if !ok || props["amount_cents"] == nil || props["deal_priority"] == nil {
		t.Fatalf("unexpected exported JSON schema: %+v", schema)
	}
}

func TestDocumentModeDotNotationMergePatchAndInferColumns(t *testing.T) {
	t.Parallel()

	svc := datatables.NewService(datatables.NewMemoryStore())
	ctx := testCtx("acme", "agent_doc")

	coll, err := svc.CreateTable(ctx, datatables.Table{
		Slug:        "agent-events",
		Name:        "Eventos de Agentes",
		Description: "Coleção JSON de telemetria e contexto",
		Mode:        datatables.ModeDocument,
		JSONSchema: map[string]any{
			"type":     "object",
			"required": []string{"event_type", "customer"},
			"properties": map[string]any{
				"event_type": map[string]any{"type": "string", "minLength": 2},
				"metrics": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"score": map[string]any{"type": "number", "minimum": 0, "maximum": 100},
					},
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("CreateTable document mode: %v", err)
	}

	// Falha no JSONSchema opcional (score > 100).
	_, err = svc.InsertRow(ctx, coll.ID, map[string]any{
		"event_type": "qualified",
		"customer":   map[string]any{"name": "Ana"},
		"metrics":    map[string]any{"score": 150},
	})
	if !errors.Is(err, datatables.ErrValidation) {
		t.Fatalf("expected ErrValidation from JSONSchema maximum=100, got %v", err)
	}

	docs := []map[string]any{
		{
			"event_type": "signup",
			"email":      "ana@cliente.com",
			"website":    "https://cliente.com",
			"active":     true,
			"customer": map[string]any{
				"name": "Ana Costa",
				"tier": "enterprise",
				"address": map[string]any{
					"city":  "São Paulo",
					"state": "SP",
				},
			},
			"metrics":    map[string]any{"score": 92.5, "tokens": 1200},
			"tags":       []string{"ia", "prioritario"},
			"created_on": "2027-01-02",
		},
		{
			"event_type": "upgrade",
			"email":      "bruno@cliente.com",
			"website":    "https://bruno.dev",
			"active":     true,
			"customer": map[string]any{
				"name": "Bruno Lima",
				"tier": "pro",
				"address": map[string]any{
					"city":  "Curitiba",
					"state": "PR",
				},
			},
			"metrics":    map[string]any{"score": 78.0, "tokens": 800},
			"tags":       []string{"self-service"},
			"created_on": "2027-01-03",
		},
		{
			"event_type": "churn_risk",
			"email":      "carla@cliente.com",
			"website":    "https://carla.io",
			"active":     false,
			"customer": map[string]any{
				"name": "Carla Souza",
				"tier": "enterprise",
				"address": map[string]any{
					"city":  "São Paulo",
					"state": "SP",
				},
			},
			"metrics":    map[string]any{"score": 35.0, "tokens": 300, "note": "atraso"},
			"tags":       []string{"retencao"},
			"created_on": "2027-01-04",
		},
	}

	inserted, err := svc.InsertRows(ctx, coll.ID, docs)
	if err != nil {
		t.Fatalf("InsertRows documents: %v", err)
	}
	if len(inserted) != 3 {
		t.Fatalf("expected 3 inserted docs, got %d", len(inserted))
	}

	// Query com filtro composto AND/OR em caminhos dot-notation + ordenação decrescente por metrics.score.
	qr, err := svc.QueryRows(ctx, coll.ID, datatables.Query{
		Filter: &datatables.Filter{
			Logic: datatables.LogicAnd,
			Filters: []datatables.Filter{
				{Field: "customer.address.city", Op: datatables.OpEq, Value: "São Paulo"},
				{
					Logic: datatables.LogicOr,
					Filters: []datatables.Filter{
						{Field: "metrics.score", Op: datatables.OpGte, Value: 90},
						{Field: "event_type", Op: datatables.OpIn, Value: []string{"churn_risk"}},
					},
				},
			},
		},
		Sort: []datatables.SortField{
			{Field: "metrics.score", Desc: true},
		},
	})
	if err != nil {
		t.Fatalf("QueryRows dot-notation: %v", err)
	}
	if qr.Total != 2 || len(qr.Rows) != 2 {
		t.Fatalf("expected 2 rows in São Paulo matching OR filter, got total=%d", qr.Total)
	}
	firstName, _ := datatables.ResolvePath(qr.Rows[0].Data, "customer.name")
	if firstName != "Ana Costa" {
		t.Fatalf("expected Ana Costa first by metrics.score DESC, got %v", firstName)
	}

	// Testa operadores adicionais: starts_with, ends_with, contains, not_in, is_null, not_null, Search e paginação.
	qrOps, err := svc.QueryRows(ctx, coll.ID, datatables.Query{
		Filters: []datatables.Filter{
			{Field: "email", Op: datatables.OpEndsWith, Value: "cliente.com"},
			{Field: "customer.name", Op: datatables.OpStartsWith, Value: "car"},
			{Field: "tags", Op: datatables.OpContains, Value: "retencao"},
			{Field: "event_type", Op: datatables.OpNotIn, Value: []string{"signup"}},
			{Field: "metrics.note", Op: datatables.OpNotNull},
			{Field: "metrics.missing_key", Op: datatables.OpIsNull},
		},
		Search: "curitiba", // Carla é de São Paulo -> Search "curitiba" deve zerar; vamos testar Search "carla"
	})
	if err != nil {
		t.Fatalf("QueryRows operators: %v", err)
	}
	if qrOps.Total != 0 {
		t.Fatalf("expected 0 when search mismatches city, got %d", qrOps.Total)
	}

	qrCarla, err := svc.QueryRows(ctx, coll.ID, datatables.Query{
		Filters: []datatables.Filter{
			{Field: "metrics.note", Op: datatables.OpNotNull},
			{Field: "metrics.missing_key", Op: datatables.OpIsNull},
		},
		Search: "carla",
		Limit:  1,
		Offset: 0,
	})
	if err != nil || qrCarla.Total != 1 || len(qrCarla.Rows) != 1 {
		t.Fatalf("expected 1 row for Carla with not_null/is_null + search, got %+v err=%v", qrCarla, err)
	}

	// JSON Merge Patch (RFC 7396): atualiza subcampo customer.address.city, adiciona campo novo e remove metrics.note com nil.
	patched, err := svc.PatchRow(ctx, coll.ID, inserted[2].ID, map[string]any{
		"customer": map[string]any{
			"address": map[string]any{
				"city": "Campinas",
			},
		},
		"metrics": map[string]any{
			"score": 65.0,
			"note":  nil, // remove chave aninhada conforme RFC 7396
		},
	})
	if err != nil {
		t.Fatalf("PatchRow RFC 7396: %v", err)
	}
	city, _ := datatables.ResolvePath(patched.Data, "customer.address.city")
	state, _ := datatables.ResolvePath(patched.Data, "customer.address.state")
	_, hasNote := datatables.ResolvePath(patched.Data, "metrics.note")
	if city != "Campinas" || state != "SP" || hasNote {
		t.Fatalf("unexpected Merge Patch result: city=%v state=%v hasNote=%v data=%+v", city, state, hasNote, patched.Data)
	}

	// InferColumns sugere tipos adequados a partir dos documentos existentes.
	inferred, err := svc.InferColumns(ctx, coll.ID)
	if err != nil {
		t.Fatalf("InferColumns: %v", err)
	}
	typeByKey := make(map[string]datatables.ColumnType, len(inferred))
	for _, c := range inferred {
		typeByKey[c.Key] = c.Type
	}
	if typeByKey["email"] != datatables.ColumnEmail ||
		typeByKey["website"] != datatables.ColumnURL ||
		typeByKey["active"] != datatables.ColumnBoolean ||
		typeByKey["created_on"] != datatables.ColumnDate ||
		typeByKey["customer"] != datatables.ColumnJSON {
		t.Fatalf("unexpected inferred column types: %+v", typeByKey)
	}
}

func TestUpsertAggregateGroupByCSVAndEvents(t *testing.T) {
	t.Parallel()

	bus := events.NewBus()
	defer bus.Close()

	ctx := testCtx("acme", "agent_ops")
	sub, err := bus.Subscribe(ctx, "datatables.*")
	if err != nil {
		t.Fatalf("bus.Subscribe: %v", err)
	}
	defer sub.Close()

	svc := datatables.NewService(
		datatables.NewMemoryStore(),
		datatables.WithEventBus(bus),
	)

	tbl, err := svc.CreateTable(ctx, datatables.Table{
		Slug: "vendas",
		Name: "Vendas",
		Mode: datatables.ModeStructured,
		Columns: []datatables.Column{
			{Key: "external_id", Name: "ID Externo", Type: datatables.ColumnText, Required: true, Unique: true},
			{Key: "region", Name: "Região", Type: datatables.ColumnSelect, Options: []string{"SUL", "SUDESTE", "NORDESTE"}, Required: true},
			{Key: "amount_cents", Name: "Valor", Type: datatables.ColumnMoneyCents, Required: true},
			{Key: "note", Name: "Observação", Type: datatables.ColumnText},
		},
	})
	if err != nil {
		t.Fatalf("CreateTable vendas: %v", err)
	}

	// UpsertRow cria na 1ª chamada e atualiza na 2ª chamada.
	up1, err := svc.UpsertRow(ctx, tbl.ID, "external_id", map[string]any{
		"external_id":  "ORD-100",
		"region":       "SUDESTE",
		"amount_cents": 15000,
		"note":         "=SUM(A1:A5)", // tentativa de CSV Formula Injection
	})
	if err != nil || !up1.Created {
		t.Fatalf("expected UpsertRow to create ORD-100, got %+v err=%v", up1, err)
	}

	up2, err := svc.UpsertRow(ctx, tbl.ID, "external_id", map[string]any{
		"external_id":  "ORD-100",
		"amount_cents": 20000,
	})
	if err != nil || up2.Created || up2.Row.ID != up1.Row.ID || up2.Row.Data["amount_cents"] != int64(20000) {
		t.Fatalf("expected UpsertRow to update ORD-100 in-place, got %+v err=%v", up2, err)
	}

	// ImportCSV com MatchField (atualiza ORD-100 e cria ORD-101, ORD-102, ORD-103).
	csvInput := "external_id;region;amount_cents;note\n" +
		"ORD-100;SUDESTE;25000;=CMD|' /C calc'!A0\n" +
		"ORD-101;SUDESTE;35000;Renovação anual\n" +
		"ORD-102;SUL;10000;Novo cliente\n" +
		"ORD-103;SUL;30000;Expansão\n"

	impRes, err := svc.ImportCSV(ctx, tbl.ID, strings.NewReader(csvInput), datatables.CSVImportOptions{
		MatchField: "external_id",
	})
	if err != nil {
		t.Fatalf("ImportCSV: %v", err)
	}
	if impRes.Created != 3 || impRes.Updated != 1 || len(impRes.Report.Errors) != 0 {
		t.Fatalf("unexpected CSV import result: %+v", impRes)
	}

	// ExportCSV deve sanitizar células maliciosas iniciadas com '=' via infra/csv.
	var csvOut bytes.Buffer
	if err := svc.ExportCSV(ctx, tbl.ID, &csvOut, datatables.Query{
		Sort: []datatables.SortField{{Field: "external_id"}},
	}); err != nil {
		t.Fatalf("ExportCSV: %v", err)
	}
	exportedCSV := csvOut.String()
	if !strings.Contains(exportedCSV, "'=CMD") {
		t.Fatalf("expected CSV Formula Injection sanitization ('=CMD), got:\n%s", exportedCSV)
	}

	// ExportJSON
	var jsonOut bytes.Buffer
	if err := svc.ExportJSON(ctx, tbl.ID, &jsonOut, datatables.Query{Limit: 2}); err != nil {
		t.Fatalf("ExportJSON: %v", err)
	}
	var exportedDocs []map[string]any
	if err := json.Unmarshal(jsonOut.Bytes(), &exportedDocs); err != nil || len(exportedDocs) != 2 {
		t.Fatalf("unexpected ExportJSON output: %s (err=%v)", jsonOut.String(), err)
	}

	// Aggregate (count, sum, avg, min, max) com GroupBy por "region".
	aggRes, err := svc.Aggregate(ctx, tbl.ID, datatables.AggregateQuery{
		GroupBy: []string{"region"},
		Metrics: []datatables.AggregateMetric{
			{Alias: "qtd", Op: datatables.AggCount},
			{Alias: "total", Op: datatables.AggSum, Field: "amount_cents"},
			{Alias: "media", Op: datatables.AggAvg, Field: "amount_cents"},
			{Alias: "menor", Op: datatables.AggMin, Field: "amount_cents"},
			{Alias: "maior", Op: datatables.AggMax, Field: "amount_cents"},
		},
	})
	if err != nil {
		t.Fatalf("Aggregate: %v", err)
	}
	if aggRes.TotalRows != 4 || len(aggRes.Buckets) != 2 {
		t.Fatalf("expected 4 total rows across 2 regions, got %+v", aggRes)
	}
	for _, b := range aggRes.Buckets {
		switch b.Group["region"] {
		case "SUDESTE":
			if b.Values["total"] != int64(60000) || b.Values["media"] != float64(30000) || b.Values["menor"] != int64(25000) || b.Values["maior"] != int64(35000) {
				t.Fatalf("unexpected SUDESTE bucket metrics: %+v", b.Values)
			}
		case "SUL":
			if b.Values["total"] != int64(40000) || b.Values["media"] != float64(20000) || b.Values["menor"] != int64(10000) || b.Values["maior"] != int64(30000) {
				t.Fatalf("unexpected SUL bucket metrics: %+v", b.Values)
			}
		default:
			t.Fatalf("unexpected region group: %v", b.Group["region"])
		}
	}

	// DeleteRows por filtro (remove região SUL = 2 linhas).
	delCount, err := svc.DeleteRows(ctx, tbl.ID, datatables.Filter{
		Field: "region",
		Op:    datatables.OpEq,
		Value: "SUL",
	})
	if err != nil || delCount != 2 {
		t.Fatalf("expected 2 deleted SUL rows, got %d err=%v", delCount, err)
	}

	// Verifica eventos publicados no runtime/events.Bus.
	seenTopics := map[string]int{}
drainLoop:
	for {
		select {
		case ev := <-sub.Events():
			seenTopics[ev.Topic]++
		default:
			break drainLoop
		}
	}
	for _, expectedTopic := range []string{
		datatables.TopicTableCreated,
		datatables.TopicRowCreated,
		datatables.TopicRowUpdated,
		datatables.TopicRowDeleted,
	} {
		if seenTopics[expectedTopic] == 0 {
			t.Fatalf("expected event topic %q to be published, seen=%+v", expectedTopic, seenTopics)
		}
	}
}

func TestAggregateGroupByNestedJSONPath(t *testing.T) {
	t.Parallel()

	svc := datatables.NewService(datatables.NewMemoryStore())
	ctx := testCtx("acme", "agent_analytics")

	tbl, err := svc.CreateTable(ctx, datatables.Table{
		Slug: "usage",
		Name: "Uso de IA",
		Mode: datatables.ModeDocument,
	})
	if err != nil {
		t.Fatalf("CreateTable: %v", err)
	}

	_, err = svc.InsertRows(ctx, tbl.ID, []map[string]any{
		{"agent": map[string]any{"model": "gemini-pro"}, "cost_usd": 1.5},
		{"agent": map[string]any{"model": "gemini-pro"}, "cost_usd": 2.5},
		{"agent": map[string]any{"model": "gemini-flash"}, "cost_usd": 0.4},
	})
	if err != nil {
		t.Fatalf("InsertRows: %v", err)
	}

	res, err := svc.Aggregate(ctx, tbl.ID, datatables.AggregateQuery{
		Op:      datatables.AggSum,
		Field:   "cost_usd",
		GroupBy: []string{"agent.model"},
	})
	if err != nil {
		t.Fatalf("Aggregate nested GroupBy: %v", err)
	}
	if len(res.Buckets) != 2 {
		t.Fatalf("expected 2 model buckets, got %+v", res.Buckets)
	}
}

func TestConcurrencyRaceSafety(t *testing.T) {
	t.Parallel()

	svc := datatables.NewService(datatables.NewMemoryStore())
	ctx := testCtx("race-tenant", "agent_race")

	tbl, err := svc.CreateTable(ctx, datatables.Table{
		Slug: "concurrent-items",
		Name: "Itens Concorrentes",
		Mode: datatables.ModeStructured,
		Columns: []datatables.Column{
			{Key: "sku", Name: "SKU", Type: datatables.ColumnText, Required: true, Unique: true},
			{Key: "qty", Name: "Quantidade", Type: datatables.ColumnInteger, Required: true},
		},
	})
	if err != nil {
		t.Fatalf("CreateTable: %v", err)
	}

	const workers = 16
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		i := i
		go func() {
			defer wg.Done()
			sku := fmt.Sprintf("SKU-%03d", i%8) // metade colide e testa UpsertRow + QueryRows concorrentes
			_, err := svc.UpsertRow(ctx, tbl.ID, "sku", map[string]any{
				"sku": sku,
				"qty": i * 10,
			})
			if err != nil {
				t.Errorf("UpsertRow worker %d failed: %v", i, err)
				return
			}
			if _, err := svc.QueryRows(ctx, tbl.ID, datatables.Query{Limit: 5}); err != nil {
				t.Errorf("QueryRows worker %d failed: %v", i, err)
			}
			if _, err := svc.Aggregate(ctx, tbl.ID, datatables.AggregateQuery{Op: datatables.AggSum, Field: "qty"}); err != nil {
				t.Errorf("Aggregate worker %d failed: %v", i, err)
			}
		}()
	}
	wg.Wait()

	qr, err := svc.QueryRows(ctx, tbl.ID, datatables.Query{})
	if err != nil {
		t.Fatalf("final QueryRows: %v", err)
	}
	if qr.Total != 8 {
		t.Fatalf("expected exactly 8 unique SKUs after concurrent upserts, got %d", qr.Total)
	}
}

// --- Fake database/sql driver sem CGO para validar SQLStore (? e $1) e WithDialect ---

type fakeDTMemDB struct {
	mu      sync.Mutex
	queries []string
	tables  map[string]fakeDTTableRec // tenant:id -> rec
	columns map[string][]fakeDTColRec // tenant:table_id -> cols
	rows    map[string]fakeDTRowRec   // tenant:table_id:id -> row
}

type fakeDTTableRec struct {
	id, tenantID, slug, name, description, mode, schemaJSON, createdBy, createdAt, updatedAt string
}

type fakeDTColRec struct {
	id, tenantID, tableID, colKey, name, description, colType string
	required, isUnique                                        int64
	optionsJSON, defaultJSON, relationTableID                 string
	position                                                  int64
	createdAt, updatedAt                                      string
}

type fakeDTRowRec struct {
	id, tenantID, tableID, dataJSON, createdBy, updatedBy, createdAt, updatedAt string
}

var (
	fakeDTDriverOnce sync.Once
	fakeDTRegistryMu sync.Mutex
	fakeDTRegistry   = map[string]*fakeDTMemDB{}
	fakeDTSeq        atomic.Uint64
)

type fakeDTDriver struct{}

func (d *fakeDTDriver) Open(name string) (driver.Conn, error) {
	fakeDTRegistryMu.Lock()
	mem, ok := fakeDTRegistry[name]
	fakeDTRegistryMu.Unlock()
	if !ok {
		return nil, errors.New("unknown fake datatables dsn")
	}
	return &fakeDTConn{mem: mem}, nil
}

func openFakeDTDB(t *testing.T) (*sql.DB, *fakeDTMemDB) {
	t.Helper()
	fakeDTDriverOnce.Do(func() {
		sql.Register("fake_datatables_sql", &fakeDTDriver{})
	})
	dsn := fmt.Sprintf("dt_%d", fakeDTSeq.Add(1))
	mem := &fakeDTMemDB{
		tables:  make(map[string]fakeDTTableRec),
		columns: make(map[string][]fakeDTColRec),
		rows:    make(map[string]fakeDTRowRec),
	}
	fakeDTRegistryMu.Lock()
	fakeDTRegistry[dsn] = mem
	fakeDTRegistryMu.Unlock()

	db, err := sql.Open("fake_datatables_sql", dsn)
	if err != nil {
		t.Fatalf("sql.Open fake_datatables_sql: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db, mem
}

type fakeDTConn struct {
	mem *fakeDTMemDB
}

func (c *fakeDTConn) Prepare(string) (driver.Stmt, error) { return nil, errors.New("not implemented") }
func (c *fakeDTConn) Close() error                        { return nil }
func (c *fakeDTConn) Begin() (driver.Tx, error)           { return nil, errors.New("not implemented") }

func asStr(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return fmt.Sprint(v)
}

func asInt64(v any) int64 {
	switch n := v.(type) {
	case int64:
		return n
	case int:
		return int64(n)
	default:
		return 0
	}
}

func (c *fakeDTConn) ExecContext(_ context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	norm := strings.Join(strings.Fields(query), " ")
	c.mem.mu.Lock()
	defer c.mem.mu.Unlock()
	c.mem.queries = append(c.mem.queries, norm)

	switch {
	case strings.HasPrefix(norm, "INSERT INTO dt_tables"):
		rec := fakeDTTableRec{
			id:          asStr(args[0].Value),
			tenantID:    asStr(args[1].Value),
			slug:        asStr(args[2].Value),
			name:        asStr(args[3].Value),
			description: asStr(args[4].Value),
			mode:        asStr(args[5].Value),
			schemaJSON:  asStr(args[6].Value),
			createdBy:   asStr(args[7].Value),
			createdAt:   asStr(args[8].Value),
			updatedAt:   asStr(args[9].Value),
		}
		c.mem.tables[rec.tenantID+":"+rec.id] = rec
		return driver.RowsAffected(1), nil

	case strings.HasPrefix(norm, "UPDATE dt_tables SET"):
		key := asStr(args[6].Value) + ":" + asStr(args[7].Value)
		rec, ok := c.mem.tables[key]
		if !ok {
			return driver.RowsAffected(0), nil
		}
		rec.slug = asStr(args[0].Value)
		rec.name = asStr(args[1].Value)
		rec.description = asStr(args[2].Value)
		rec.mode = asStr(args[3].Value)
		rec.schemaJSON = asStr(args[4].Value)
		rec.updatedAt = asStr(args[5].Value)
		c.mem.tables[key] = rec
		return driver.RowsAffected(1), nil

	case strings.HasPrefix(norm, "DELETE FROM dt_tables"):
		key := asStr(args[0].Value) + ":" + asStr(args[1].Value)
		if _, ok := c.mem.tables[key]; !ok {
			return driver.RowsAffected(0), nil
		}
		delete(c.mem.tables, key)
		return driver.RowsAffected(1), nil

	case strings.HasPrefix(norm, "INSERT INTO dt_columns"):
		col := fakeDTColRec{
			id:              asStr(args[0].Value),
			tenantID:        asStr(args[1].Value),
			tableID:         asStr(args[2].Value),
			colKey:          asStr(args[3].Value),
			name:            asStr(args[4].Value),
			description:     asStr(args[5].Value),
			colType:         asStr(args[6].Value),
			required:        asInt64(args[7].Value),
			isUnique:        asInt64(args[8].Value),
			optionsJSON:     asStr(args[9].Value),
			defaultJSON:     asStr(args[10].Value),
			relationTableID: asStr(args[11].Value),
			position:        asInt64(args[12].Value),
			createdAt:       asStr(args[13].Value),
			updatedAt:       asStr(args[14].Value),
		}
		ck := col.tenantID + ":" + col.tableID
		c.mem.columns[ck] = append(c.mem.columns[ck], col)
		return driver.RowsAffected(1), nil

	case strings.HasPrefix(norm, "DELETE FROM dt_columns"):
		ck := asStr(args[0].Value) + ":" + asStr(args[1].Value)
		delete(c.mem.columns, ck)
		return driver.RowsAffected(1), nil

	case strings.HasPrefix(norm, "INSERT INTO dt_rows"):
		r := fakeDTRowRec{
			id:        asStr(args[0].Value),
			tenantID:  asStr(args[1].Value),
			tableID:   asStr(args[2].Value),
			dataJSON:  asStr(args[3].Value),
			createdBy: asStr(args[4].Value),
			updatedBy: asStr(args[5].Value),
			createdAt: asStr(args[6].Value),
			updatedAt: asStr(args[7].Value),
		}
		c.mem.rows[r.tenantID+":"+r.tableID+":"+r.id] = r
		return driver.RowsAffected(1), nil

	case strings.HasPrefix(norm, "UPDATE dt_rows SET"):
		rk := asStr(args[3].Value) + ":" + asStr(args[4].Value) + ":" + asStr(args[5].Value)
		r, ok := c.mem.rows[rk]
		if !ok {
			return driver.RowsAffected(0), nil
		}
		r.dataJSON = asStr(args[0].Value)
		r.updatedBy = asStr(args[1].Value)
		r.updatedAt = asStr(args[2].Value)
		c.mem.rows[rk] = r
		return driver.RowsAffected(1), nil

	case strings.HasPrefix(norm, "DELETE FROM dt_rows WHERE tenant_id =") && len(args) == 3:
		rk := asStr(args[0].Value) + ":" + asStr(args[1].Value) + ":" + asStr(args[2].Value)
		if _, ok := c.mem.rows[rk]; !ok {
			return driver.RowsAffected(0), nil
		}
		delete(c.mem.rows, rk)
		return driver.RowsAffected(1), nil

	case strings.HasPrefix(norm, "DELETE FROM dt_rows WHERE tenant_id =") && len(args) == 2:
		prefix := asStr(args[0].Value) + ":" + asStr(args[1].Value) + ":"
		var deleted int64
		for k := range c.mem.rows {
			if strings.HasPrefix(k, prefix) {
				delete(c.mem.rows, k)
				deleted++
			}
		}
		return driver.RowsAffected(deleted), nil
	}

	return driver.RowsAffected(0), nil
}

func (c *fakeDTConn) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	norm := strings.Join(strings.Fields(query), " ")
	c.mem.mu.Lock()
	defer c.mem.mu.Unlock()
	c.mem.queries = append(c.mem.queries, norm)

	switch {
	case strings.Contains(norm, "FROM dt_tables"):
		cols := []string{"id", "tenant_id", "slug", "name", "description", "mode", "json_schema_json", "created_by", "created_at", "updated_at"}
		tenantID := asStr(args[0].Value)
		var out [][]driver.Value
		for _, rec := range c.mem.tables {
			if rec.tenantID != tenantID {
				continue
			}
			if strings.Contains(norm, "AND id =") && rec.id != asStr(args[1].Value) {
				continue
			}
			if strings.Contains(norm, "AND slug =") && rec.slug != asStr(args[1].Value) {
				continue
			}
			out = append(out, []driver.Value{
				rec.id, rec.tenantID, rec.slug, rec.name, rec.description,
				rec.mode, rec.schemaJSON, rec.createdBy, rec.createdAt, rec.updatedAt,
			})
		}
		return &fakeDTRows{cols: cols, data: out}, nil

	case strings.Contains(norm, "FROM dt_columns"):
		cols := []string{
			"id", "tenant_id", "table_id", "col_key", "name", "description", "col_type",
			"required", "is_unique", "options_json", "default_value_json", "relation_table_id",
			"position", "created_at", "updated_at",
		}
		ck := asStr(args[0].Value) + ":" + asStr(args[1].Value)
		var out [][]driver.Value
		for _, col := range c.mem.columns[ck] {
			out = append(out, []driver.Value{
				col.id, col.tenantID, col.tableID, col.colKey, col.name, col.description, col.colType,
				col.required, col.isUnique, col.optionsJSON, col.defaultJSON, col.relationTableID,
				col.position, col.createdAt, col.updatedAt,
			})
		}
		return &fakeDTRows{cols: cols, data: out}, nil

	case strings.Contains(norm, "FROM dt_rows"):
		// Simula suporte ou fallback: se contiver expressão nativa json_extract / jsonb / JSON_EXTRACT,
		// retorna todas as linhas da tabela (e o SQLStore ainda valida/refina via ExecuteQuery, ou podemos testar erro para validar fallback automático!).
		if strings.Contains(norm, "FORCE_FALLBACK_TEST") {
			return nil, errors.New("unsupported json function in driver")
		}
		cols := []string{"id", "tenant_id", "table_id", "data_json", "created_by", "updated_by", "created_at", "updated_at"}
		tenantID := asStr(args[0].Value)
		tableID := asStr(args[1].Value)
		var out [][]driver.Value
		for _, r := range c.mem.rows {
			if r.tenantID != tenantID || r.tableID != tableID {
				continue
			}
			if strings.Contains(norm, "AND id =") && len(args) >= 3 && r.id != asStr(args[2].Value) {
				continue
			}
			out = append(out, []driver.Value{
				r.id, r.tenantID, r.tableID, r.dataJSON, r.createdBy, r.updatedBy, r.createdAt, r.updatedAt,
			})
		}
		return &fakeDTRows{cols: cols, data: out}, nil
	}

	return &fakeDTRows{cols: []string{"id"}}, nil
}

type fakeDTRows struct {
	cols []string
	data [][]driver.Value
	idx  int
}

func (r *fakeDTRows) Columns() []string { return r.cols }
func (r *fakeDTRows) Close() error      { return nil }
func (r *fakeDTRows) Next(dest []driver.Value) error {
	if r.idx >= len(r.data) {
		return io.EOF
	}
	copy(dest, r.data[r.idx])
	r.idx++
	return nil
}

func TestMigrationsSQLStorePlaceholdersAndDialects(t *testing.T) {
	t.Parallel()

	// 1. Migrations() fs.FS
	mfs := datatables.Migrations()
	entries, err := fs.ReadDir(mfs, ".")
	if err != nil {
		t.Fatalf("ReadDir migrations: %v", err)
	}
	if len(entries) == 0 || entries[0].Name() != "0001_create_datatables_tables.sql" {
		t.Fatalf("expected 0001_create_datatables_tables.sql, got %+v", entries)
	}
	ddlBytes, err := fs.ReadFile(mfs, "0001_create_datatables_tables.sql")
	if err != nil {
		t.Fatalf("ReadFile migration: %v", err)
	}
	ddl := string(ddlBytes)
	for _, snippet := range []string{
		"CREATE TABLE IF NOT EXISTS dt_tables",
		"CREATE TABLE IF NOT EXISTS dt_columns",
		"CREATE TABLE IF NOT EXISTS dt_rows",
		"tenant_id VARCHAR(128) NOT NULL",
	} {
		if !strings.Contains(ddl, snippet) {
			t.Fatalf("migration DDL missing %q", snippet)
		}
	}

	// 2. ErrNilDB
	if _, err := datatables.NewSQLStore(nil); !errors.Is(err, datatables.ErrNilDB) {
		t.Fatalf("expected ErrNilDB, got %v", err)
	}

	// 3. BuildDialectPushdown para SQLite, Postgres e MySQL
	sampleQ := datatables.Query{
		Filter: &datatables.Filter{
			Field: "customer.city",
			Op:    datatables.OpEq,
			Value: "Recife",
		},
		Search: "vip",
	}
	sqliteWhere, sqliteArgs, ok := datatables.BuildDialectPushdown(datatables.DialectSQLite, sampleQ)
	if !ok || !strings.Contains(sqliteWhere, "json_extract(data_json, '$.customer.city')") || len(sqliteArgs) != 2 {
		t.Fatalf("unexpected SQLite pushdown: where=%q args=%v ok=%v", sqliteWhere, sqliteArgs, ok)
	}
	pgWhere, pgArgs, ok := datatables.BuildDialectPushdown(datatables.DialectPostgres, sampleQ)
	if !ok || !strings.Contains(pgWhere, "data_json::jsonb #>> '{customer,city}'") || len(pgArgs) != 2 {
		t.Fatalf("unexpected Postgres pushdown: where=%q args=%v ok=%v", pgWhere, pgArgs, ok)
	}
	myWhere, myArgs, ok := datatables.BuildDialectPushdown(datatables.DialectMySQL, sampleQ)
	if !ok || !strings.Contains(myWhere, "JSON_UNQUOTE(JSON_EXTRACT(data_json, '$.customer.city'))") || len(myArgs) != 2 {
		t.Fatalf("unexpected MySQL pushdown: where=%q args=%v ok=%v", myWhere, myArgs, ok)
	}

	// 4. SQLStore completo com placeholders '?' (SQLite/MySQL) e '$1' (PostgreSQL) + WithDialect
	for _, tc := range []struct {
		name       string
		storeOpts  []datatables.SQLStoreOption
		dialect    datatables.Dialect
		wantDollar bool
	}{
		{
			name:       "sqlite_question_placeholders",
			dialect:    datatables.DialectSQLite,
			wantDollar: false,
		},
		{
			name:       "postgres_dollar_placeholders",
			storeOpts:  []datatables.SQLStoreOption{datatables.WithPostgresPlaceholders()},
			dialect:    datatables.DialectPostgres,
			wantDollar: true,
		},
		{
			name:       "mysql_dialect",
			storeOpts:  []datatables.SQLStoreOption{datatables.WithStoreDialect(datatables.DialectMySQL)},
			dialect:    datatables.DialectMySQL,
			wantDollar: false,
		},
	} {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			db, mem := openFakeDTDB(t)
			store, err := datatables.NewSQLStore(db, tc.storeOpts...)
			if err != nil {
				t.Fatalf("NewSQLStore: %v", err)
			}
			svc := datatables.NewService(store, datatables.WithDialect(tc.dialect))
			if svc.Dialect() != tc.dialect {
				t.Fatalf("expected service dialect %s, got %s", tc.dialect, svc.Dialect())
			}

			ctx := testCtx("sql-tenant", "usr_sql")
			tbl, err := svc.CreateTable(ctx, datatables.Table{
				Slug: "produtos",
				Name: "Produtos",
				Mode: datatables.ModeStructured,
				Columns: []datatables.Column{
					{Key: "sku", Name: "SKU", Type: datatables.ColumnText, Required: true, Unique: true},
					{Key: "price_cents", Name: "Preço", Type: datatables.ColumnMoneyCents, Required: true},
				},
			})
			if err != nil {
				t.Fatalf("CreateTable on SQLStore: %v", err)
			}

			bySlug, err := svc.GetTableBySlug(ctx, "produtos")
			if err != nil || bySlug.ID != tbl.ID || len(bySlug.Columns) != 2 {
				t.Fatalf("GetTableBySlug failed: %+v err=%v", bySlug, err)
			}

			tables, err := svc.ListTables(ctx)
			if err != nil || len(tables) != 1 {
				t.Fatalf("ListTables failed: %+v err=%v", tables, err)
			}

			r1, err := svc.InsertRow(ctx, tbl.ID, map[string]any{"sku": "P-1", "price_cents": 9900})
			if err != nil {
				t.Fatalf("InsertRow r1: %v", err)
			}
			_, err = svc.InsertRow(ctx, tbl.ID, map[string]any{"sku": "P-2", "price_cents": 19900})
			if err != nil {
				t.Fatalf("InsertRow r2: %v", err)
			}

			updatedRow, err := svc.UpdateRow(ctx, tbl.ID, r1.ID, map[string]any{"sku": "P-1", "price_cents": 12900})
			if err != nil || updatedRow.Data["price_cents"] != int64(12900) {
				t.Fatalf("UpdateRow failed: %+v err=%v", updatedRow, err)
			}

			qr, err := svc.QueryRows(ctx, tbl.ID, datatables.Query{
				Filter: &datatables.Filter{Field: "sku", Op: datatables.OpEq, Value: "P-1"},
			})
			if err != nil || qr.Total != 1 || qr.Rows[0].Data["price_cents"] != int64(12900) {
				t.Fatalf("QueryRows with dialect %s failed: %+v err=%v", tc.dialect, qr, err)
			}

			if err := svc.DeleteRow(ctx, tbl.ID, r1.ID); err != nil {
				t.Fatalf("DeleteRow: %v", err)
			}
			if err := svc.DeleteTable(ctx, tbl.ID); err != nil {
				t.Fatalf("DeleteTable: %v", err)
			}

			mem.mu.Lock()
			defer mem.mu.Unlock()
			if len(mem.queries) == 0 {
				t.Fatal("expected recorded SQL queries")
			}
			firstInsert := mem.queries[1] // [0] é SELECT GetTableBySlug, [1] é INSERT INTO dt_tables
			if tc.wantDollar {
				if !strings.Contains(firstInsert, "$1") || strings.Contains(firstInsert, "?") {
					t.Fatalf("expected PostgreSQL $1 placeholders, got: %s", firstInsert)
				}
			} else {
				if !strings.Contains(firstInsert, "?") || strings.Contains(firstInsert, "$1") {
					t.Fatalf("expected ? placeholders, got: %s", firstInsert)
				}
			}
		})
	}

	// Confere também compatibilidade de csv.WriteOptions explícito.
	_ = csv.WriteOptions{Delimiter: ';', SanitizeFormulas: true}
}

func TestEdgeCasesBatchAtomicityFallbackAndDocumentExports(t *testing.T) {
	t.Parallel()

	svc := datatables.NewService(datatables.NewMemoryStore())
	ctx := testCtx("edge-tenant", "usr_edge")

	// 1. Atomicidade de InsertRows quando há duplicata dentro do próprio lote.
	tbl, err := svc.CreateTable(ctx, datatables.Table{
		Name: "Inventário",
		Mode: datatables.ModeStructured,
		Columns: []datatables.Column{
			{Key: "code", Name: "Code", Type: datatables.ColumnText, Required: true, Unique: true},
			{Key: "stock", Name: "Stock", Type: datatables.ColumnInteger, DefaultValue: 0},
		},
	})
	if err != nil {
		t.Fatalf("CreateTable: %v", err)
	}

	_, err = svc.InsertRows(ctx, tbl.ID, []map[string]any{
		{"code": "A-1", "stock": "10"},
		{"code": "A-1", "stock": "20"},
	})
	if !errors.Is(err, datatables.ErrUniqueViolation) {
		t.Fatalf("expected ErrUniqueViolation on intra-batch duplicate, got %v", err)
	}
	qrEmpty, _ := svc.QueryRows(ctx, tbl.ID, datatables.Query{})
	if qrEmpty.Total != 0 {
		t.Fatalf("expected 0 persisted rows after failed batch, got %d", qrEmpty.Total)
	}

	// Insere linhas válidas e testa AddColumn Required sem DefaultValue falhando quando já há linhas.
	_, err = svc.InsertRows(ctx, tbl.ID, []map[string]any{
		{"code": "A-1", "stock": 5},
		{"code": "A-2", "stock": 15},
		{"code": "A-3", "stock": 25},
	})
	if err != nil {
		t.Fatalf("InsertRows valid: %v", err)
	}
	if _, err := svc.AddColumn(ctx, tbl.ID, datatables.Column{
		Key:      "mandatory_no_default",
		Type:     datatables.ColumnText,
		Required: true,
	}); !errors.Is(err, datatables.ErrValidation) {
		t.Fatalf("expected ErrValidation adding required column without default on populated table, got %v", err)
	}

	// Testa operadores gt, lt, lte, neq e ordenação multi-campo ASC/DESC.
	qrFiltered, err := svc.QueryRows(ctx, tbl.ID, datatables.Query{
		Filters: []datatables.Filter{
			{Field: "stock", Op: datatables.OpGt, Value: 5},
			{Field: "stock", Op: datatables.OpLte, Value: 25},
			{Field: "code", Op: datatables.OpNeq, Value: "A-999"},
		},
		Sort: []datatables.SortField{
			{Field: "stock", Dir: datatables.SortDesc},
			{Field: "code", Dir: datatables.SortAsc},
		},
	})
	if err != nil || qrFiltered.Total != 2 || qrFiltered.Rows[0].Data["code"] != "A-3" {
		t.Fatalf("unexpected gt/lte/neq query result: %+v err=%v", qrFiltered, err)
	}

	qrLt, err := svc.QueryRows(ctx, tbl.ID, datatables.Query{
		Filter: &datatables.Filter{Field: "stock", Op: datatables.OpLt, Value: 15},
	})
	if err != nil || qrLt.Total != 1 || qrLt.Rows[0].Data["code"] != "A-1" {
		t.Fatalf("unexpected lt query result: %+v err=%v", qrLt, err)
	}

	// 2. ModeDocument sem JSONSchema explícito: ExportTableJSONSchema (vazio e inferido), ImportCSV, ExportCSV e UpsertRow por dot-notation.
	docTbl, err := svc.CreateTable(ctx, datatables.Table{
		Slug: "free-docs",
		Name: "Coleção Livre",
		Mode: datatables.ModeDocument,
	})
	if err != nil {
		t.Fatalf("CreateTable free-docs: %v", err)
	}

	emptySchema, err := svc.ExportTableJSONSchema(ctx, docTbl.ID)
	if err != nil || emptySchema["additionalProperties"] != true {
		t.Fatalf("expected open object schema on empty ModeDocument table, got %+v err=%v", emptySchema, err)
	}

	// UpsertRow com dot-notation em ModeDocument ("meta.ext_id") + resolução de array por índice ("items.0.sku").
	upDoc1, err := svc.UpsertRow(ctx, docTbl.ID, "meta.ext_id", map[string]any{
		"meta":  map[string]any{"ext_id": "EXT-1", "source": "webhook"},
		"items": []any{map[string]any{"sku": "BOOK-9"}},
	})
	if err != nil || !upDoc1.Created {
		t.Fatalf("UpsertRow nested create failed: %+v err=%v", upDoc1, err)
	}
	upDoc2, err := svc.UpsertRow(ctx, docTbl.ID, "meta.ext_id", map[string]any{
		"meta":   map[string]any{"ext_id": "EXT-1", "processed": true},
		"status": "ok",
	})
	if err != nil || upDoc2.Created || upDoc2.Row.ID != upDoc1.Row.ID {
		t.Fatalf("UpsertRow nested update failed: %+v err=%v", upDoc2, err)
	}
	sku0, ok := datatables.ResolvePath(upDoc2.Row.Data, "items.0.sku")
	if !ok || sku0 != "BOOK-9" {
		t.Fatalf("expected ResolvePath items.0.sku=BOOK-9, got %v (ok=%v)", sku0, ok)
	}

	inferredSchema, err := svc.ExportTableJSONSchema(ctx, docTbl.ID)
	if err != nil || inferredSchema["properties"] == nil {
		t.Fatalf("expected inferred properties in ExportTableJSONSchema, got %+v err=%v", inferredSchema, err)
	}

	// ImportCSV e ExportCSV em ModeDocument
	_, err = svc.ImportCSV(ctx, docTbl.ID, strings.NewReader("title,category\nGuia Go,engenharia\n"))
	if err != nil {
		t.Fatalf("ImportCSV ModeDocument: %v", err)
	}
	var docCSV bytes.Buffer
	if err := svc.ExportCSV(ctx, docTbl.ID, &docCSV, datatables.Query{}); err != nil || docCSV.Len() == 0 {
		t.Fatalf("ExportCSV ModeDocument failed: len=%d err=%v", docCSV.Len(), err)
	}

	// 3. Fallback automático no SQLStore quando driver falha em função JSON nativa do dialeto.
	db, _ := openFakeDTDB(t)
	sqlStore, err := datatables.NewSQLStore(db, datatables.WithStoreDialect(datatables.DialectSQLite))
	if err != nil {
		t.Fatalf("NewSQLStore: %v", err)
	}
	sqlSvc := datatables.NewService(sqlStore, datatables.WithDialect(datatables.DialectSQLite))
	sqlTbl, err := sqlSvc.CreateTable(ctx, datatables.Table{
		Slug: "fallback-test",
		Name: "Fallback Test",
		Mode: datatables.ModeDocument,
	})
	if err != nil {
		t.Fatalf("CreateTable sqlTbl: %v", err)
	}
	if _, err := sqlSvc.InsertRow(ctx, sqlTbl.ID, map[string]any{"tag": "FORCE_FALLBACK_TEST", "ok": true}); err != nil {
		t.Fatalf("InsertRow sqlTbl: %v", err)
	}
	// Query com valor "FORCE_FALLBACK_TEST" faz o fake driver retornar erro na query com json_extract,
	// testando o fallback transparente para ListRows + ExecuteQuery em Go!
	fbRes, err := sqlSvc.QueryRows(ctx, sqlTbl.ID, datatables.Query{
		Filter: &datatables.Filter{Field: "tag", Op: datatables.OpContains, Value: "FORCE_FALLBACK_TEST"},
	})
	if err != nil || fbRes.Total != 1 {
		t.Fatalf("expected transparent Go fallback on SQL JSON pushdown error, got %+v err=%v", fbRes, err)
	}
}
