package customfields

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

func testCtx(tenantID, actorID string) context.Context {
	ctx := tenant.MustWithTenant(context.Background(), tenantID)
	if actorID != "" {
		ctx = identity.WithActor(ctx, identity.Actor{
			ID:       actorID,
			Type:     identity.TypeUser,
			TenantID: tenantID,
		})
	}
	return ctx
}

func ptrFloat(v float64) *float64 { return &v }
func ptrString(v string) *string  { return &v }
func ptrBool(v bool) *bool        { return &v }
func ptrInt(v int) *int           { return &v }

func TestAllFieldTypesAndValidations(t *testing.T) {
	t.Parallel()

	now := time.Date(2027, 1, 2, 15, 0, 0, 0, time.UTC)
	svc := NewService(NewMemoryStore(), WithClock(func() time.Time { return now }))
	ctx := testCtx("acme", "usr_1")

	defs := []CreateDefinitionInput{
		{
			EntityType: "lead",
			Key:        "company_name",
			Label:      "Empresa",
			Group:      "geral",
			Position:   1,
			Type:       FieldTypeText,
			Validation: ValidationRules{Required: true, MinLen: 2, MaxLen: 50},
		},
		{
			EntityType: "lead",
			Key:        "notes",
			Label:      "Observações",
			Group:      "geral",
			Position:   2,
			Type:       FieldTypeTextarea,
			Validation: ValidationRules{MaxLen: 500},
		},
		{
			EntityType: "lead",
			Key:        "employees",
			Label:      "Funcionários",
			Position:   3,
			Type:       FieldTypeInteger,
			Validation: ValidationRules{Min: ptrFloat(1), Max: ptrFloat(100000)},
		},
		{
			EntityType: "lead",
			Key:        "score",
			Label:      "Pontuação",
			Position:   4,
			Type:       FieldTypeNumber,
			Validation: ValidationRules{Min: ptrFloat(0), Max: ptrFloat(100)},
		},
		{
			EntityType: "lead",
			Key:        "annual_revenue_cents",
			Label:      "Receita Anual (centavos)",
			Position:   5,
			Type:       FieldTypeMoneyCents,
			Validation: ValidationRules{Min: ptrFloat(0)},
		},
		{
			EntityType:   "lead",
			Key:          "vip",
			Label:        "Cliente VIP",
			Position:     6,
			Type:         FieldTypeBoolean,
			DefaultValue: false,
		},
		{
			EntityType: "lead",
			Key:        "renewal_date",
			Label:      "Data de Renovação",
			Position:   7,
			Type:       FieldTypeDate,
		},
		{
			EntityType: "lead",
			Key:        "last_touch_at",
			Label:      "Último Contato",
			Position:   8,
			Type:       FieldTypeDateTime,
		},
		{
			EntityType: "lead",
			Key:        "segment",
			Label:      "Segmento",
			Position:   9,
			Type:       FieldTypeSelect,
			Validation: ValidationRules{
				Options: []SelectOption{
					{Value: "saas", Label: "SaaS", Color: "#2563EB"},
					{Value: "ecommerce", Label: "E-commerce", Color: "#16A34A"},
					{Value: "agency", Label: "Agência", Color: "#9333EA"},
				},
			},
		},
		{
			EntityType: "lead",
			Key:        "channels",
			Label:      "Canais",
			Position:   10,
			Type:       FieldTypeMultiSelect,
			Validation: ValidationRules{
				MinLen: 1,
				MaxLen: 2,
				Options: []SelectOption{
					{Value: "whatsapp", Label: "WhatsApp"},
					{Value: "email", Label: "E-mail"},
					{Value: "phone", Label: "Telefone"},
				},
			},
		},
		{
			EntityType: "lead",
			Key:        "billing_email",
			Label:      "E-mail Financeiro",
			Position:   11,
			Type:       FieldTypeEmail,
		},
		{
			EntityType: "lead",
			Key:        "website_url",
			Label:      "Site",
			Position:   12,
			Type:       FieldTypeURL,
		},
		{
			EntityType: "lead",
			Key:        "whatsapp_phone",
			Label:      "WhatsApp",
			Position:   13,
			Type:       FieldTypePhone,
		},
		{
			EntityType: "lead",
			Key:        "utm_payload",
			Label:      "UTMs",
			Position:   14,
			Type:       FieldTypeJSON,
		},
		{
			EntityType: "lead",
			Key:        "account_owner_id",
			Label:      "Conta Principal",
			Position:   15,
			Type:       FieldTypeRelation,
			Validation: ValidationRules{RelationEntityType: "account"},
		},
		{
			EntityType: "lead",
			Key:        "cnpj_code",
			Label:      "CNPJ",
			Position:   16,
			Type:       FieldTypeText,
			Validation: ValidationRules{Regex: `^[0-9]{14}$`},
		},
	}

	for _, d := range defs {
		if _, err := svc.CreateDefinition(ctx, d); err != nil {
			t.Fatalf("CreateDefinition(%s): %v", d.Key, err)
		}
	}

	// Duplicate key on same (tenant, entity_type) must return ErrAlreadyExists.
	if _, err := svc.CreateDefinition(ctx, defs[0]); !errors.Is(err, ErrAlreadyExists) {
		t.Fatalf("expected ErrAlreadyExists on duplicate key, got %v", err)
	}

	saved, err := svc.SetValues(ctx, "lead", "lead_1", map[string]any{
		"company_name":         "Promovaweb Tecnologia",
		"notes":                "Cliente estratégico",
		"employees":            45,
		"score":                92.5,
		"annual_revenue_cents": int64(125000000), // R$ 1.250.000,00 em centavos int64
		"renewal_date":         "2027-08-15",
		"last_touch_at":        "2027-01-02T14:30:00Z",
		"segment":              "saas",
		"channels":             []string{"whatsapp", "email"},
		"billing_email":        "financeiro@promovaweb.com",
		"website_url":          "https://promovaweb.com",
		"whatsapp_phone":       "+55 11 99999-8888",
		"utm_payload":          map[string]any{"source": "orkesio", "campaign": "q1"},
		"account_owner_id":     "acc_900",
		"cnpj_code":            "12345678000199",
	})
	if err != nil {
		t.Fatalf("SetValues valid payload failed: %v", err)
	}

	// Verify money_cents is strictly int64 and default value was applied to vip.
	rev, ok := saved["annual_revenue_cents"].(int64)
	if !ok || rev != 125000000 {
		t.Fatalf("expected int64(125000000) for money_cents, got %T (%v)", saved["annual_revenue_cents"], saved["annual_revenue_cents"])
	}
	if vip, ok := saved["vip"].(bool); !ok || vip != false {
		t.Fatalf("expected default vip=false, got %T (%v)", saved["vip"], saved["vip"])
	}

	// Test invalid cases across types and constraints.
	invalidPatches := []struct {
		name  string
		patch map[string]any
	}{
		{"missing required clear", map[string]any{"company_name": nil}},
		{"min_len violation", map[string]any{"company_name": "A"}},
		{"max_len violation", map[string]any{"company_name": strings.Repeat("X", 60)}},
		{"regex violation", map[string]any{"cnpj_code": "123-abc"}},
		{"fractional money_cents", map[string]any{"annual_revenue_cents": 19.99}},
		{"negative money_cents below min", map[string]any{"annual_revenue_cents": int64(-100)}},
		{"integer above max", map[string]any{"employees": 999999}},
		{"number below min", map[string]any{"score": -1.5}},
		{"invalid email", map[string]any{"billing_email": "invalido@sem-dominio"}},
		{"invalid url scheme", map[string]any{"website_url": "ftp://promovaweb.com"}},
		{"invalid phone", map[string]any{"whatsapp_phone": "abc"}},
		{"invalid date", map[string]any{"renewal_date": "2027-02-30"}},
		{"invalid datetime", map[string]any{"last_touch_at": "02/01/2027 14:00"}},
		{"invalid select option", map[string]any{"segment": "fintech"}},
		{"invalid multi_select option", map[string]any{"channels": []string{"whatsapp", "fax"}}},
		{"multi_select max_len exceeded", map[string]any{"channels": []string{"whatsapp", "email", "phone"}}},
		{"unknown field", map[string]any{"non_existent": "val"}},
	}

	for _, tc := range invalidPatches {
		if _, err := svc.PatchValues(ctx, "lead", "lead_1", tc.patch); !errors.Is(err, ErrValidation) {
			t.Fatalf("case %q: expected ErrValidation, got %v", tc.name, err)
		}
	}
}

func TestUniqueReadOnlyAndInternalOnlyProjection(t *testing.T) {
	t.Parallel()

	svc := NewService(NewMemoryStore())
	ctx := testCtx("acme", "usr_admin")

	// Unique field (CPF/external_code)
	_, err := svc.CreateDefinition(ctx, CreateDefinitionInput{
		EntityType: "contact",
		Key:        "document_number",
		Label:      "Documento",
		Type:       FieldTypeText,
		Validation: ValidationRules{Required: true, Unique: true},
	})
	if err != nil {
		t.Fatalf("CreateDefinition document_number: %v", err)
	}

	// InternalOnly field (margin / internal risk note)
	_, err = svc.CreateDefinition(ctx, CreateDefinitionInput{
		EntityType:   "contact",
		Key:          "internal_cost_cents",
		Label:        "Custo Interno",
		Type:         FieldTypeMoneyCents,
		InternalOnly: true,
	})
	if err != nil {
		t.Fatalf("CreateDefinition internal_cost_cents: %v", err)
	}

	// Writable initially, then switched to ReadOnly via UpdateDefinition
	roDef, err := svc.CreateDefinition(ctx, CreateDefinitionInput{
		EntityType: "contact",
		Key:        "origin_system_id",
		Label:      "ID Legado",
		Type:       FieldTypeText,
		ReadOnly:   false,
	})
	if err != nil {
		t.Fatalf("CreateDefinition origin_system_id: %v", err)
	}

	_, err = svc.SetValues(ctx, "contact", "cnt_1", map[string]any{
		"document_number":     "11122233344",
		"internal_cost_cents": int64(4500),
		"origin_system_id":    "LEG-001",
	})
	if err != nil {
		t.Fatalf("SetValues cnt_1: %v", err)
	}

	// Lock origin_system_id as ReadOnly
	_, err = svc.UpdateDefinition(ctx, roDef.ID, UpdateDefinitionInput{
		ReadOnly: ptrBool(true),
		Label:    ptrString("ID Legado Imutável"),
		Position: ptrInt(99),
	})
	if err != nil {
		t.Fatalf("UpdateDefinition ReadOnly: %v", err)
	}

	// Attempting to mutate ReadOnly field fails with ErrReadOnly
	if _, err := svc.PatchValues(ctx, "contact", "cnt_1", map[string]any{
		"origin_system_id": "LEG-999",
	}); !errors.Is(err, ErrReadOnly) {
		t.Fatalf("expected ErrReadOnly on PatchValues, got %v", err)
	}

	// Updating cnt_1 with its own unique value succeeds
	if _, err := svc.PatchValues(ctx, "contact", "cnt_1", map[string]any{
		"document_number": "11122233344",
	}); err != nil {
		t.Fatalf("expected self-update of unique value to succeed, got %v", err)
	}

	// Setting same unique value on cnt_2 fails with ErrUniqueViolation
	if _, err := svc.SetValues(ctx, "contact", "cnt_2", map[string]any{
		"document_number": "11122233344",
	}); !errors.Is(err, ErrUniqueViolation) {
		t.Fatalf("expected ErrUniqueViolation on cnt_2, got %v", err)
	}

	// GetValues returns InternalOnly; GetPublicValues omits InternalOnly
	fullVals, err := svc.GetValues(ctx, "contact", "cnt_1")
	if err != nil {
		t.Fatalf("GetValues: %v", err)
	}
	if _, hasInternal := fullVals["internal_cost_cents"]; !hasInternal {
		t.Fatalf("GetValues must include internal_cost_cents: %+v", fullVals)
	}

	pubVals, err := svc.GetPublicValues(ctx, "contact", "cnt_1")
	if err != nil {
		t.Fatalf("GetPublicValues: %v", err)
	}
	if _, hasInternal := pubVals["internal_cost_cents"]; hasInternal {
		t.Fatalf("GetPublicValues must omit InternalOnly field: %+v", pubVals)
	}
	if pubVals["document_number"] != "11122233344" || pubVals["origin_system_id"] != "LEG-001" {
		t.Fatalf("unexpected public values: %+v", pubVals)
	}
}

func TestFindEntityIDsCompoundQueriesAndPagination(t *testing.T) {
	t.Parallel()

	svc := NewService(NewMemoryStore())
	ctx := testCtx("acme", "usr_1")

	defs := []CreateDefinitionInput{
		{
			EntityType: "deal",
			Key:        "stage",
			Label:      "Etapa",
			Type:       FieldTypeSelect,
			Validation: ValidationRules{
				Options: []SelectOption{
					{Value: "discovery", Label: "Descoberta"},
					{Value: "proposal", Label: "Proposta"},
					{Value: "won", Label: "Ganho"},
				},
			},
		},
		{
			EntityType: "deal",
			Key:        "mrr_cents",
			Label:      "MRR",
			Type:       FieldTypeMoneyCents,
		},
		{
			EntityType: "deal",
			Key:        "summary",
			Label:      "Resumo",
			Type:       FieldTypeText,
		},
		{
			EntityType: "deal",
			Key:        "discount_reason",
			Label:      "Motivo Desconto",
			Type:       FieldTypeText,
		},
	}
	for _, d := range defs {
		if _, err := svc.CreateDefinition(ctx, d); err != nil {
			t.Fatalf("CreateDefinition: %v", err)
		}
	}

	seed := map[string]map[string]any{
		"deal_1": {"stage": "discovery", "mrr_cents": int64(50000), "summary": "Plano Starter Mensal"},
		"deal_2": {"stage": "proposal", "mrr_cents": int64(250000), "summary": "Enterprise Cloud Anual", "discount_reason": "Parceria estratégica"},
		"deal_3": {"stage": "won", "mrr_cents": int64(500000), "summary": "Enterprise Multi-Unidade", "discount_reason": "Contrato 24 meses"},
		"deal_4": {"stage": "proposal", "mrr_cents": int64(90000), "summary": "Upgrade Pro"},
	}
	for id, vals := range seed {
		if _, err := svc.SetValues(ctx, "deal", id, vals); err != nil {
			t.Fatalf("SetValues(%s): %v", id, err)
		}
	}

	// 1. AND: stage IN (proposal, won) AND mrr_cents >= 200000 AND summary CONTAINS "enterprise"
	ids, err := svc.FindEntityIDs(ctx, "deal", QueryFilter{
		Logic: LogicAnd,
		Clauses: []FilterClause{
			{FieldKey: "stage", Op: OpIn, Value: []string{"proposal", "won"}},
			{FieldKey: "mrr_cents", Op: OpGte, Value: int64(200000)},
			{FieldKey: "summary", Op: OpContains, Value: "enterprise"},
		},
	})
	if err != nil {
		t.Fatalf("FindEntityIDs AND: %v", err)
	}
	if strings.Join(ids, ",") != "deal_2,deal_3" {
		t.Fatalf("expected [deal_2, deal_3], got %v", ids)
	}

	// 2. OR: stage == "won" OR mrr_cents < 60000
	orIDs, err := svc.FindEntityIDs(ctx, "deal", QueryFilter{
		Logic: LogicOr,
		Clauses: []FilterClause{
			{FieldKey: "stage", Op: OpEq, Value: "won"},
			{FieldKey: "mrr_cents", Op: OpLt, Value: int64(60000)},
		},
	})
	if err != nil {
		t.Fatalf("FindEntityIDs OR: %v", err)
	}
	if strings.Join(orIDs, ",") != "deal_1,deal_3" {
		t.Fatalf("expected [deal_1, deal_3], got %v", orIDs)
	}

	// 3. is_null / not_null + neq + gt + lte
	nullIDs, err := svc.FindEntityIDs(ctx, "deal", QueryFilter{
		Logic: LogicAnd,
		Clauses: []FilterClause{
			{FieldKey: "discount_reason", Op: OpIsNull},
			{FieldKey: "stage", Op: OpNeq, Value: "discovery"},
		},
	})
	if err != nil || strings.Join(nullIDs, ",") != "deal_4" {
		t.Fatalf("expected [deal_4] for is_null+neq, got %v (err=%v)", nullIDs, err)
	}

	notNullIDs, err := svc.FindEntityIDs(ctx, "deal", QueryFilter{
		Clauses: []FilterClause{
			{FieldKey: "discount_reason", Op: OpNotNull},
			{FieldKey: "mrr_cents", Op: OpGt, Value: int64(100000)},
			{FieldKey: "mrr_cents", Op: OpLte, Value: int64(500000)},
		},
		Limit:  1,
		Offset: 1,
	})
	if err != nil || strings.Join(notNullIDs, ",") != "deal_3" {
		t.Fatalf("expected paginated [deal_3], got %v (err=%v)", notNullIDs, err)
	}
}

func TestExportJSONSchemaAndArchiveAndEvents(t *testing.T) {
	t.Parallel()

	bus := events.NewBus()
	defer bus.Close()

	ctx := testCtx("acme", "usr_7")
	sub, err := bus.Subscribe(ctx, "customfields.*")
	if err != nil {
		t.Fatalf("Subscribe: %v", err)
	}
	defer sub.Close()

	svc := NewService(NewMemoryStore(), WithEventBus(bus))

	d1, err := svc.CreateDefinition(ctx, CreateDefinitionInput{
		EntityType:  "ticket",
		Key:         "severity",
		Label:       "Severidade",
		Description: "Nível de impacto no cliente",
		Group:       "triagem",
		Position:    1,
		Type:        FieldTypeSelect,
		Searchable:  true,
		Validation: ValidationRules{
			Required: true,
			Options: []SelectOption{
				{Value: "p1", Label: "Crítico", Color: "#DC2626"},
				{Value: "p2", Label: "Alto", Color: "#F59E0B"},
			},
		},
	})
	if err != nil {
		t.Fatalf("CreateDefinition d1: %v", err)
	}

	d2, err := svc.CreateDefinition(ctx, CreateDefinitionInput{
		EntityType:   "ticket",
		Key:          "sla_penalty_cents",
		Label:        "Multa SLA",
		Position:     2,
		Type:         FieldTypeMoneyCents,
		InternalOnly: true,
		Validation:   ValidationRules{Min: ptrFloat(0)},
	})
	if err != nil {
		t.Fatalf("CreateDefinition d2: %v", err)
	}

	schema, err := svc.ExportJSONSchema(ctx, "ticket")
	if err != nil {
		t.Fatalf("ExportJSONSchema: %v", err)
	}
	if _, err := json.Marshal(schema); err != nil {
		t.Fatalf("json.Marshal(schema): %v", err)
	}
	if schema["$schema"] != "https://json-schema.org/draft/2020-12/schema" {
		t.Fatalf("unexpected $schema: %v", schema["$schema"])
	}
	props, ok := schema["properties"].(map[string]any)
	if !ok || len(props) != 2 {
		t.Fatalf("expected 2 properties in schema, got %+v", schema["properties"])
	}
	sevProp := props["severity"].(map[string]any)
	if sevProp["type"] != "string" {
		t.Fatalf("expected severity type=string, got %v", sevProp["type"])
	}
	reqList, ok := schema["required"].([]string)
	if !ok || len(reqList) != 1 || reqList[0] != "severity" {
		t.Fatalf("expected required=[severity], got %v", schema["required"])
	}

	// Public schema omits InternalOnly
	pubSchema, err := svc.ExportPublicJSONSchema(ctx, "ticket")
	if err != nil {
		t.Fatalf("ExportPublicJSONSchema: %v", err)
	}
	pubProps := pubSchema["properties"].(map[string]any)
	if _, hasInternal := pubProps["sla_penalty_cents"]; hasInternal {
		t.Fatalf("ExportPublicJSONSchema must omit InternalOnly fields")
	}

	// Archive d2 and verify it disappears from active definitions & schema
	archived, err := svc.ArchiveDefinition(ctx, d2.ID)
	if err != nil || archived.Active || archived.ArchivedAt == nil {
		t.Fatalf("ArchiveDefinition failed: %+v err=%v", archived, err)
	}
	activeDefs, err := svc.ListDefinitions(ctx, ListDefinitionsFilter{EntityType: "ticket"})
	if err != nil || len(activeDefs) != 1 || activeDefs[0].ID != d1.ID {
		t.Fatalf("expected only d1 active, got %+v err=%v", activeDefs, err)
	}

	// SetValues and DeleteByEntity
	if _, err := svc.SetValues(ctx, "ticket", "tkt_1", map[string]any{"severity": "p1"}); err != nil {
		t.Fatalf("SetValues: %v", err)
	}
	if err := svc.DeleteByEntity(ctx, "ticket", "tkt_1"); err != nil {
		t.Fatalf("DeleteByEntity: %v", err)
	}
	valsAfterDel, err := svc.GetValues(ctx, "ticket", "tkt_1")
	if err != nil || len(valsAfterDel) != 0 {
		t.Fatalf("expected empty values after DeleteByEntity, got %+v err=%v", valsAfterDel, err)
	}

	// Verify runtime/events received lifecycle events
	expectedTopics := []string{
		EventDefinitionCreated,
		EventDefinitionCreated,
		EventDefinitionArchived,
		EventValuesUpdated,
		EventValuesDeleted,
	}
	for _, want := range expectedTopics {
		select {
		case ev := <-sub.Events():
			if ev.Topic != want {
				t.Fatalf("expected event topic %s, got %s", want, ev.Topic)
			}
		case <-time.After(time.Second):
			t.Fatalf("timeout waiting for event %s", want)
		}
	}
}

func TestTenantIsolationFailClosedAndConcurrency(t *testing.T) {
	t.Parallel()

	svc := NewService(NewMemoryStore())
	bg := context.Background()

	if _, err := svc.CreateDefinition(bg, CreateDefinitionInput{EntityType: "lead", Key: "k", Label: "K", Type: FieldTypeText}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("expected ErrMissingTenant on CreateDefinition, got %v", err)
	}
	if _, err := svc.SetValues(bg, "lead", "1", nil); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("expected ErrMissingTenant on SetValues, got %v", err)
	}
	if _, err := svc.GetValues(bg, "lead", "1"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("expected ErrMissingTenant on GetValues, got %v", err)
	}
	if _, err := svc.GetPublicValues(bg, "lead", "1"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("expected ErrMissingTenant on GetPublicValues, got %v", err)
	}
	if _, err := svc.FindEntityIDs(bg, "lead", QueryFilter{}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("expected ErrMissingTenant on FindEntityIDs, got %v", err)
	}
	if _, err := svc.ExportJSONSchema(bg, "lead"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("expected ErrMissingTenant on ExportJSONSchema, got %v", err)
	}

	ctxA := testCtx("tenant-a", "usr_a")
	ctxB := testCtx("tenant-b", "usr_b")

	defA, err := svc.CreateDefinition(ctxA, CreateDefinitionInput{
		EntityType: "lead",
		Key:        "tax_id",
		Label:      "CNPJ",
		Type:       FieldTypeText,
		Validation: ValidationRules{Unique: true},
	})
	if err != nil {
		t.Fatalf("CreateDefinition tenant-a: %v", err)
	}
	_, err = svc.CreateDefinition(ctxB, CreateDefinitionInput{
		EntityType: "lead",
		Key:        "tax_id",
		Label:      "CNPJ",
		Type:       FieldTypeText,
		Validation: ValidationRules{Unique: true},
	})
	if err != nil {
		t.Fatalf("CreateDefinition tenant-b: %v", err)
	}

	if _, err := svc.GetDefinition(ctxB, defA.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("tenant-b should not read tenant-a definition, got %v", err)
	}

	// Same unique value across different tenants is completely isolated and allowed
	if _, err := svc.SetValues(ctxA, "lead", "l1", map[string]any{"tax_id": "999"}); err != nil {
		t.Fatalf("SetValues tenant-a: %v", err)
	}
	if _, err := svc.SetValues(ctxB, "lead", "l1", map[string]any{"tax_id": "999"}); err != nil {
		t.Fatalf("SetValues tenant-b with same unique value should succeed: %v", err)
	}

	// Concurrent writes under -race enforcing Unique constraint atomically
	var wg sync.WaitGroup
	var mu sync.Mutex
	var successCount, uniqueErrCount int
	for i := 0; i < 25; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			entID := fmt.Sprintf("race_lead_%d", idx)
			_, err := svc.SetValues(ctxA, "lead", entID, map[string]any{"tax_id": "SHARED-UNIQUE"})
			mu.Lock()
			if err == nil {
				successCount++
			} else if errors.Is(err, ErrUniqueViolation) {
				uniqueErrCount++
			} else {
				t.Errorf("unexpected error in race writer: %v", err)
			}
			mu.Unlock()

			_, _ = svc.GetValues(ctxA, "lead", entID)
			_, _ = svc.FindEntityIDs(ctxA, "lead", QueryFilter{
				Clauses: []FilterClause{{FieldKey: "tax_id", Op: OpEq, Value: "SHARED-UNIQUE"}},
			})
			_, _ = svc.ExportJSONSchema(ctxA, "lead")
		}(i)
	}
	wg.Wait()

	if successCount != 1 || uniqueErrCount != 24 {
		t.Fatalf("expected exactly 1 unique winner and 24 ErrUniqueViolation, got success=%d uniqueErr=%d", successCount, uniqueErrCount)
	}
}

// --- Fake SQL driver (zero CGO) to verify SQLStore queries with '?' and '$1' ---

var (
	registerDriverOnce sync.Once
	globalFakeDriver   = &recordingSQLDriver{}
)

type recordingSQLDriver struct {
	mu      sync.Mutex
	queries []string
}

func (d *recordingSQLDriver) reset() {
	d.mu.Lock()
	d.queries = nil
	d.mu.Unlock()
}

func (d *recordingSQLDriver) recorded() []string {
	d.mu.Lock()
	defer d.mu.Unlock()
	cp := make([]string, len(d.queries))
	copy(cp, d.queries)
	return cp
}

func (d *recordingSQLDriver) Open(string) (driver.Conn, error) {
	return &recordingConn{d: d}, nil
}

type recordingConn struct {
	d *recordingSQLDriver
}

func (c *recordingConn) Prepare(string) (driver.Stmt, error) { return nil, errors.New("not used") }
func (c *recordingConn) Close() error                        { return nil }
func (c *recordingConn) Begin() (driver.Tx, error)           { return nil, errors.New("not used") }

func (c *recordingConn) ExecContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Result, error) {
	c.d.mu.Lock()
	c.d.queries = append(c.d.queries, query)
	c.d.mu.Unlock()
	return driver.RowsAffected(1), nil
}

func (c *recordingConn) QueryContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Rows, error) {
	c.d.mu.Lock()
	c.d.queries = append(c.d.queries, query)
	c.d.mu.Unlock()

	now := time.Date(2027, 1, 2, 12, 0, 0, 0, time.UTC)
	switch {
	case strings.Contains(query, "SELECT COUNT(1) FROM custom_field_values"):
		return &staticRows{
			cols: []string{"count"},
			rows: [][]driver.Value{{int64(0)}},
		}, nil
	case strings.Contains(query, "FROM custom_field_definitions"):
		return &staticRows{
			cols: []string{
				"id", "tenant_id", "entity_type", "field_key", "label", "description",
				"field_group", "position", "field_type", "validation_json", "default_value_json",
				"searchable", "read_only", "internal_only", "active", "archived_at", "created_at", "updated_at",
			},
			rows: [][]driver.Value{{
				"cfd_1", "acme", "lead", "budget_cents", "Orçamento", "",
				"comercial", int64(1), "money_cents", `{"required":true}`, nil,
				true, false, false, true, nil, now, now,
			}},
		}, nil
	case strings.Contains(query, "SELECT DISTINCT base.entity_id FROM custom_field_values"):
		return &staticRows{
			cols: []string{"entity_id"},
			rows: [][]driver.Value{{"lead_10"}, {"lead_20"}},
		}, nil
	case strings.Contains(query, "FROM custom_field_values"):
		return &staticRows{
			cols: []string{
				"tenant_id", "entity_type", "entity_id", "field_key", "field_type",
				"value_json", "value_text", "value_number", "value_int", "value_bool",
				"updated_by", "updated_at",
			},
			rows: [][]driver.Value{{
				"acme", "lead", "lead_10", "budget_cents", "money_cents",
				"150000", "150000", float64(150000), int64(150000), nil,
				"usr_1", now,
			}},
		}, nil
	default:
		return &staticRows{cols: []string{"id"}}, nil
	}
}

type staticRows struct {
	cols []string
	rows [][]driver.Value
	idx  int
}

func (r *staticRows) Columns() []string { return r.cols }
func (r *staticRows) Close() error      { return nil }
func (r *staticRows) Next(dest []driver.Value) error {
	if r.idx >= len(r.rows) {
		return io.EOF
	}
	copy(dest, r.rows[r.idx])
	r.idx++
	return nil
}

func TestMigrationsAndSQLStorePlaceholders(t *testing.T) {
	entries, err := fs.ReadDir(Migrations(), ".")
	if err != nil {
		t.Fatalf("ReadDir Migrations: %v", err)
	}
	if len(entries) != 1 || entries[0].Name() != "0001_create_customfields_tables.sql" {
		t.Fatalf("unexpected migration files: %+v", entries)
	}
	ddlBytes, err := fs.ReadFile(Migrations(), "0001_create_customfields_tables.sql")
	if err != nil {
		t.Fatalf("ReadFile migration: %v", err)
	}
	ddl := string(ddlBytes)
	for _, token := range []string{
		"CREATE TABLE IF NOT EXISTS custom_field_definitions",
		"CREATE TABLE IF NOT EXISTS custom_field_values",
		"tenant_id TEXT NOT NULL",
		"UNIQUE (tenant_id, entity_type, field_key)",
	} {
		if !strings.Contains(ddl, token) {
			t.Fatalf("migration DDL missing expected clause %q", token)
		}
	}

	if _, err := NewSQLStore(nil); !errors.Is(err, ErrNilDB) {
		t.Fatalf("expected ErrNilDB, got %v", err)
	}

	registerDriverOnce.Do(func() {
		sql.Register("customfields_fake_sql", globalFakeDriver)
	})
	db, err := sql.Open("customfields_fake_sql", "")
	if err != nil {
		t.Fatalf("sql.Open fake: %v", err)
	}
	defer db.Close()

	// 1. Default '?' placeholders (SQLite/MySQL/D1)
	globalFakeDriver.reset()
	sqliteStore, err := NewSQLStore(db)
	if err != nil {
		t.Fatalf("NewSQLStore default: %v", err)
	}
	svcSQLite := NewService(sqliteStore)
	ctx := testCtx("acme", "usr_1")

	if _, err := svcSQLite.CreateDefinition(ctx, CreateDefinitionInput{
		EntityType: "lead",
		Key:        "budget_cents",
		Label:      "Orçamento",
		Type:       FieldTypeMoneyCents,
	}); err != nil {
		t.Fatalf("SQLStore CreateDefinition (?): %v", err)
	}
	if _, err := svcSQLite.SetValues(ctx, "lead", "lead_10", map[string]any{
		"budget_cents": int64(150000),
	}); err != nil {
		t.Fatalf("SQLStore SetValues (?): %v", err)
	}
	vals, err := svcSQLite.GetValues(ctx, "lead", "lead_10")
	if err != nil || vals["budget_cents"] != int64(150000) {
		t.Fatalf("SQLStore GetValues (?): vals=%+v err=%v", vals, err)
	}
	ids, err := svcSQLite.FindEntityIDs(ctx, "lead", QueryFilter{
		Logic: LogicAnd,
		Clauses: []FilterClause{
			{FieldKey: "budget_cents", Op: OpGte, Value: int64(100000)},
			{FieldKey: "stage", Op: OpIn, Value: []string{"proposal", "won"}},
		},
		Limit:  10,
		Offset: 0,
	})
	if err != nil || len(ids) != 2 {
		t.Fatalf("SQLStore FindEntityIDs (?): ids=%v err=%v", ids, err)
	}

	for _, q := range globalFakeDriver.recorded() {
		if strings.Contains(q, "$1") {
			t.Fatalf("default SQLStore must use '?' placeholders, got query: %s", q)
		}
	}

	// 2. PostgreSQL '$1, $2, ...' placeholders
	globalFakeDriver.reset()
	pgStore, err := NewSQLStore(db, WithPostgresPlaceholders())
	if err != nil {
		t.Fatalf("NewSQLStore postgres: %v", err)
	}
	svcPG := NewService(pgStore)

	if _, err := svcPG.CreateDefinition(ctx, CreateDefinitionInput{
		EntityType: "lead",
		Key:        "budget_cents",
		Label:      "Orçamento",
		Type:       FieldTypeMoneyCents,
	}); err != nil {
		t.Fatalf("SQLStore CreateDefinition ($1): %v", err)
	}
	if _, err := svcPG.FindEntityIDs(ctx, "lead", QueryFilter{
		Logic: LogicOr,
		Clauses: []FilterClause{
			{FieldKey: "budget_cents", Op: OpGt, Value: int64(50000)},
			{FieldKey: "notes", Op: OpContains, Value: "vip"},
			{FieldKey: "legacy_id", Op: OpIsNull},
		},
		Limit:  5,
		Offset: 2,
	}); err != nil {
		t.Fatalf("SQLStore FindEntityIDs ($1): %v", err)
	}

	pgQueries := globalFakeDriver.recorded()
	if len(pgQueries) == 0 {
		t.Fatal("expected recorded PostgreSQL queries")
	}
	for _, q := range pgQueries {
		if strings.Contains(q, "?") {
			t.Fatalf("postgres SQLStore must replace all '?' placeholders, got query: %s", q)
		}
		if !strings.Contains(q, "$1") {
			t.Fatalf("postgres SQLStore query missing '$1': %s", q)
		}
	}
}

func TestSQLStoreExtendedOperationsAndSchemaAllTypes(t *testing.T) {
	registerDriverOnce.Do(func() {
		sql.Register("customfields_fake_sql", globalFakeDriver)
	})
	db, err := sql.Open("customfields_fake_sql", "")
	if err != nil {
		t.Fatalf("sql.Open fake: %v", err)
	}
	defer db.Close()

	pgStore, err := NewSQLStore(db, WithPostgresPlaceholders())
	if err != nil {
		t.Fatalf("NewSQLStore: %v", err)
	}
	svc := NewService(pgStore)
	ctx := testCtx("acme", "usr_99")

	if _, err := pgStore.GetDefinition(ctx, "acme", "cfd_1"); err != nil {
		t.Fatalf("SQLStore GetDefinition: %v", err)
	}
	if _, err := pgStore.GetDefinitionByKey(ctx, "acme", "lead", "budget_cents"); err != nil {
		t.Fatalf("SQLStore GetDefinitionByKey: %v", err)
	}
	if _, err := svc.UpdateDefinition(ctx, "cfd_1", UpdateDefinitionInput{
		Label:              ptrString("Orçamento Atualizado"),
		Description:        ptrString("Valor em centavos"),
		Group:              ptrString("financeiro"),
		Position:           ptrInt(5),
		Searchable:         ptrBool(true),
		InternalOnly:       ptrBool(false),
		Active:             ptrBool(true),
		DefaultValue:       int64(10000),
		UpdateDefaultValue: true,
	}); err != nil {
		t.Fatalf("SQLStore UpdateDefinition: %v", err)
	}
	if _, err := svc.PatchValues(ctx, "lead", "lead_10", map[string]any{
		"budget_cents": int64(250000),
	}); err != nil {
		t.Fatalf("SQLStore PatchValues: %v", err)
	}
	if _, err := svc.ArchiveDefinition(ctx, "cfd_1"); err != nil {
		t.Fatalf("SQLStore ArchiveDefinition: %v", err)
	}
	if err := svc.DeleteByEntity(ctx, "lead", "lead_10"); err != nil {
		t.Fatalf("SQLStore DeleteByEntity: %v", err)
	}

	// Test all SQL filter operators and value types
	_, err = svc.FindEntityIDs(ctx, "lead", QueryFilter{
		Logic: LogicAnd,
		Clauses: []FilterClause{
			{FieldKey: "active_flag", Op: OpEq, Value: true},
			{FieldKey: "stage", Op: OpNeq, Value: "lost"},
			{FieldKey: "score", Op: OpLte, Value: 99.5},
			{FieldKey: "rank", Op: OpLt, Value: 10},
			{FieldKey: "codes", Op: OpIn, Value: []int64{10, 20}},
			{FieldKey: "weights", Op: OpIn, Value: []float64{1.5, 2.5}},
			{FieldKey: "tiers", Op: OpIn, Value: []int{1, 2}},
			{FieldKey: "mixed", Op: OpIn, Value: []any{"a", "b"}},
			{FieldKey: "owner", Op: OpNotNull},
		},
	})
	if err != nil {
		t.Fatalf("SQLStore FindEntityIDs all ops: %v", err)
	}

	// ExportJSONSchema across every FieldType on MemoryStore
	memSvc := NewService(NewMemoryStore())
	allTypes := []struct {
		key  string
		ft   FieldType
		opts []SelectOption
		rel  string
	}{
		{"f_text", FieldTypeText, nil, ""},
		{"f_textarea", FieldTypeTextarea, nil, ""},
		{"f_int", FieldTypeInteger, nil, ""},
		{"f_num", FieldTypeNumber, nil, ""},
		{"f_money", FieldTypeMoneyCents, nil, ""},
		{"f_bool", FieldTypeBoolean, nil, ""},
		{"f_date", FieldTypeDate, nil, ""},
		{"f_dt", FieldTypeDateTime, nil, ""},
		{"f_sel", FieldTypeSelect, []SelectOption{{Value: "a", Label: "A"}}, ""},
		{"f_msel", FieldTypeMultiSelect, []SelectOption{{Value: "a", Label: "A"}, {Value: "b", Label: "B"}}, ""},
		{"f_email", FieldTypeEmail, nil, ""},
		{"f_url", FieldTypeURL, nil, ""},
		{"f_phone", FieldTypePhone, nil, ""},
		{"f_json", FieldTypeJSON, nil, ""},
		{"f_rel", FieldTypeRelation, nil, "company"},
	}
	for i, item := range allTypes {
		_, err := memSvc.CreateDefinition(ctx, CreateDefinitionInput{
			EntityType: "webinar",
			Key:        item.key,
			Label:      item.key,
			Position:   i + 1,
			Type:       item.ft,
			ReadOnly:   i == 0,
			Validation: ValidationRules{
				Options:            item.opts,
				RelationEntityType: item.rel,
			},
		})
		if err != nil {
			t.Fatalf("CreateDefinition(%s): %v", item.key, err)
		}
	}

	fullSchema, err := memSvc.ExportJSONSchema(ctx, "webinar")
	if err != nil {
		t.Fatalf("ExportJSONSchema all types: %v", err)
	}
	props := fullSchema["properties"].(map[string]any)
	if len(props) != len(allTypes) {
		t.Fatalf("expected %d schema properties, got %d", len(allTypes), len(props))
	}

	// Test MemoryStore GetDefinitionByKey and coerce helpers
	if def, err := memSvc.store.GetDefinitionByKey(ctx, "acme", "webinar", "f_money"); err != nil || def.Type != FieldTypeMoneyCents {
		t.Fatalf("MemoryStore GetDefinitionByKey failed: %+v err=%v", def, err)
	}
	nowTime := time.Date(2027, 5, 1, 10, 0, 0, 0, time.UTC)
	if _, err := memSvc.PatchValues(ctx, "webinar", "web_1", map[string]any{
		"f_int":   json.Number("42"),
		"f_num":   json.Number("3.14"),
		"f_money": uint32(5000),
		"f_dt":    nowTime,
		"f_msel":  []any{"a", "b"},
		"f_json":  json.RawMessage(`{"speaker":"Luiz","tracks":["go","ai"]}`),
	}); err != nil {
		t.Fatalf("PatchValues coercions failed: %v", err)
	}
	if _, err := memSvc.PatchValues(ctx, "webinar", "web_1", map[string]any{
		"f_num": nil,
	}); err != nil {
		t.Fatalf("PatchValues clear optional field failed: %v", err)
	}
}
