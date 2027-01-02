package contacts_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/infra/csv"
	"github.com/promovaweb/go-sdk/modules/contacts"
)

func tenantCtx(t *testing.T, id string) context.Context {
	t.Helper()
	ctx, err := tenant.WithTenant(context.Background(), id)
	if err != nil {
		t.Fatalf("tenant.WithTenant(%q): %v", id, err)
	}
	return ctx
}

func TestCRUDAndListFilters(t *testing.T) {
	now := time.Date(2026, 5, 10, 12, 0, 0, 0, time.UTC)
	seq := 0
	svc := contacts.NewService(
		contacts.NewMemoryStore(),
		contacts.WithClock(func() time.Time {
			now = now.Add(time.Minute)
			return now
		}),
		contacts.WithIDGenerator(func() string {
			seq++
			return fmt.Sprintf("cnt-%d", seq)
		}),
	)

	ctx := tenantCtx(t, "acme")
	ctxWithActor := identity.WithActor(ctx, identity.Actor{ID: "usr-owner-1", TenantID: "acme"})

	c1, err := svc.Create(ctxWithActor, contacts.Contact{
		Name:         "Ana Silva",
		Email:        "  Ana@Acme.COM ",
		Phone:        " +55 (11) 99999-1111 ",
		Handle:       "AnaSilva",
		Company:      "Acme Corp",
		Role:         "CTO",
		Tags:         []string{"vip", "cliente", "VIP"},
		CustomFields: map[string]string{"origem": "evento"},
		Notes:        "Contato principal",
	})
	if err != nil {
		t.Fatalf("Create c1: %v", err)
	}
	if c1.ID != "cnt-1" || c1.TenantID != "acme" {
		t.Fatalf("unexpected ID/TenantID: %+v", c1)
	}
	if c1.Email != "ana@acme.com" {
		t.Fatalf("expected normalized email, got %q", c1.Email)
	}
	if c1.Phone != "+5511999991111" {
		t.Fatalf("expected normalized phone, got %q", c1.Phone)
	}
	if c1.Handle != "@anasilva" {
		t.Fatalf("expected normalized handle, got %q", c1.Handle)
	}
	if c1.OwnerID != "usr-owner-1" {
		t.Fatalf("expected OwnerID from identity actor, got %q", c1.OwnerID)
	}
	if len(c1.Tags) != 2 {
		t.Fatalf("expected deduplicated tags, got %v", c1.Tags)
	}

	// Mutating returned clone must not affect stored state.
	c1.Tags[0] = "mutated"
	c1.CustomFields["origem"] = "mutated"
	got, err := svc.Get(ctx, c1.ID)
	if err != nil {
		t.Fatalf("Get c1: %v", err)
	}
	if got.Tags[0] != "vip" || got.CustomFields["origem"] != "evento" {
		t.Fatalf("store was mutated via returned struct: %+v", got)
	}

	// Create second contact
	c2, err := svc.Create(ctx, contacts.Contact{
		Name:    "Bruno Costa",
		Email:   "bruno@beta.io",
		Phone:   "11 98888-2222",
		Company: "Beta Labs",
		OwnerID: "usr-owner-2",
		Tags:    []string{"lead"},
	})
	if err != nil {
		t.Fatalf("Create c2: %v", err)
	}

	// Update
	got.Role = "VP Engenharia"
	updated, err := svc.Update(ctx, got)
	if err != nil {
		t.Fatalf("Update c1: %v", err)
	}
	if updated.Role != "VP Engenharia" || !updated.CreatedAt.Equal(c1.CreatedAt) || !updated.UpdatedAt.After(c1.UpdatedAt) {
		t.Fatalf("unexpected updated contact: %+v", updated)
	}

	// List by Query (company)
	byCompany, err := svc.List(ctx, contacts.Filter{Query: "beta"})
	if err != nil || len(byCompany) != 1 || byCompany[0].ID != c2.ID {
		t.Fatalf("List by company failed: len=%d err=%v", len(byCompany), err)
	}

	// List by OwnerID
	byOwner, err := svc.List(ctx, contacts.Filter{OwnerID: "usr-owner-1"})
	if err != nil || len(byOwner) != 1 || byOwner[0].ID != c1.ID {
		t.Fatalf("List by OwnerID failed: len=%d err=%v", len(byOwner), err)
	}

	// List by Tag (case-insensitive)
	byTag, err := svc.List(ctx, contacts.Filter{Tag: "CLIENTE"})
	if err != nil || len(byTag) != 1 || byTag[0].ID != c1.ID {
		t.Fatalf("List by Tag failed: len=%d err=%v", len(byTag), err)
	}

	// List with Offset & Limit
	page, err := svc.List(ctx, contacts.Filter{Offset: 1, Limit: 1})
	if err != nil || len(page) != 1 || page[0].ID != c2.ID {
		t.Fatalf("List pagination failed: %+v err=%v", page, err)
	}

	// Delete
	if err := svc.Delete(ctx, c2.ID); err != nil {
		t.Fatalf("Delete c2: %v", err)
	}
	if _, err := svc.Get(ctx, c2.ID); !errors.Is(err, contacts.ErrNotFound) {
		t.Fatalf("expected ErrNotFound after delete, got %v", err)
	}
}

func TestFailClosedWithoutTenant(t *testing.T) {
	svc := contacts.NewService(nil)
	ctx := context.Background()

	if _, err := svc.Create(ctx, contacts.Contact{Name: "Sem Tenant"}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("Create: expected ErrMissingTenant, got %v", err)
	}
	if _, err := svc.Get(ctx, "cnt-1"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("Get: expected ErrMissingTenant, got %v", err)
	}
	if _, err := svc.FindByEmail(ctx, "a@b.com"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("FindByEmail: expected ErrMissingTenant, got %v", err)
	}
	if _, err := svc.FindByPhone(ctx, "+5511999990000"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("FindByPhone: expected ErrMissingTenant, got %v", err)
	}
	if _, err := svc.FindByHandle(ctx, "@ana"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("FindByHandle: expected ErrMissingTenant, got %v", err)
	}
	if _, err := svc.Update(ctx, contacts.Contact{ID: "cnt-1", Name: "X"}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("Update: expected ErrMissingTenant, got %v", err)
	}
	if err := svc.Delete(ctx, "cnt-1"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("Delete: expected ErrMissingTenant, got %v", err)
	}
	if _, err := svc.List(ctx, contacts.Filter{}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("List: expected ErrMissingTenant, got %v", err)
	}
	if _, _, err := svc.UpsertByEmail(ctx, contacts.Contact{Email: "a@b.com"}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("UpsertByEmail: expected ErrMissingTenant, got %v", err)
	}
	if _, _, err := svc.UpsertByPhone(ctx, contacts.Contact{Phone: "11999990000"}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("UpsertByPhone: expected ErrMissingTenant, got %v", err)
	}
	if _, err := svc.Merge(ctx, "a", "b"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("Merge: expected ErrMissingTenant, got %v", err)
	}
	if _, err := svc.ImportCSV(ctx, strings.NewReader("name\nAna\n"), contacts.ImportOptions{}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("ImportCSV: expected ErrMissingTenant, got %v", err)
	}
	var buf bytes.Buffer
	if err := svc.ExportCSV(ctx, &buf, contacts.Filter{}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("ExportCSV: expected ErrMissingTenant, got %v", err)
	}
}

func TestMultiTenantIsolation(t *testing.T) {
	svc := contacts.NewService(contacts.NewMemoryStore())
	ctxA := tenantCtx(t, "tenant-a")
	ctxB := tenantCtx(t, "tenant-b")

	cA, err := svc.Create(ctxA, contacts.Contact{
		Name:   "Carla",
		Email:  "carla@shared.com",
		Phone:  "+5511999998888",
		Handle: "@carla",
	})
	if err != nil {
		t.Fatalf("Create tenant A: %v", err)
	}

	// Same email and phone allowed in tenant B
	cB, err := svc.Create(ctxB, contacts.Contact{
		Name:   "Carla B",
		Email:  "carla@shared.com",
		Phone:  "+5511999998888",
		Handle: "@carla",
	})
	if err != nil {
		t.Fatalf("Create tenant B: %v", err)
	}

	// Tenant B cannot read or delete Tenant A's contact
	if _, err := svc.Get(ctxB, cA.ID); !errors.Is(err, contacts.ErrNotFound) {
		t.Fatalf("expected ErrNotFound across tenants, got %v", err)
	}
	if err := svc.Delete(ctxB, cA.ID); !errors.Is(err, contacts.ErrNotFound) {
		t.Fatalf("expected ErrNotFound on cross-tenant delete, got %v", err)
	}

	listA, _ := svc.List(ctxA, contacts.Filter{})
	listB, _ := svc.List(ctxB, contacts.Filter{})
	if len(listA) != 1 || listA[0].ID != cA.ID || len(listB) != 1 || listB[0].ID != cB.ID {
		t.Fatalf("tenant isolation broken: A=%v B=%v", listA, listB)
	}
}

func TestNormalizationAndDeduplication(t *testing.T) {
	svc := contacts.NewService(contacts.NewMemoryStore())
	ctx := tenantCtx(t, "acme")

	// UpsertByEmail creates first, then updates on second call
	c1, created, err := svc.UpsertByEmail(ctx, contacts.Contact{
		Name:  "Diego",
		Email: "  DIEGO@Acme.com ",
		Tags:  []string{"inbound"},
	})
	if err != nil || !created {
		t.Fatalf("UpsertByEmail create: created=%v err=%v", created, err)
	}

	c2, created, err := svc.UpsertByEmail(ctx, contacts.Contact{
		Email:   "diego@acme.com",
		Company: "Acme",
		Handle:  "DiegoDev",
		Tags:    []string{"sql"},
	})
	if err != nil || created {
		t.Fatalf("UpsertByEmail update: created=%v err=%v", created, err)
	}
	if c2.ID != c1.ID || c2.Name != "Diego" || c2.Company != "Acme" || len(c2.Tags) != 2 {
		t.Fatalf("unexpected upserted contact: %+v", c2)
	}

	// FindByEmail & FindByHandle
	foundByEmail, err := svc.FindByEmail(ctx, "DIEGO@ACME.COM")
	if err != nil || foundByEmail.ID != c1.ID {
		t.Fatalf("FindByEmail failed: %+v err=%v", foundByEmail, err)
	}
	foundByHandle, err := svc.FindByHandle(ctx, "@diegodev")
	if err != nil || foundByHandle.ID != c1.ID {
		t.Fatalf("FindByHandle failed: %+v err=%v", foundByHandle, err)
	}

	// Duplicate email on Create fails
	if _, err := svc.Create(ctx, contacts.Contact{Name: "Outro", Email: "diego@acme.com"}); !errors.Is(err, contacts.ErrDuplicateEmail) {
		t.Fatalf("expected ErrDuplicateEmail, got %v", err)
	}

	// UpsertByPhone
	p1, created, err := svc.UpsertByPhone(ctx, contacts.Contact{
		Name:  "Elena",
		Phone: "+55 (21) 97777-3333",
	})
	if err != nil || !created {
		t.Fatalf("UpsertByPhone create: created=%v err=%v", created, err)
	}
	p2, created, err := svc.UpsertByPhone(ctx, contacts.Contact{
		Phone: "+5521977773333",
		Role:  "Diretora",
	})
	if err != nil || created || p2.ID != p1.ID || p2.Role != "Diretora" {
		t.Fatalf("UpsertByPhone update failed: %+v created=%v err=%v", p2, created, err)
	}

	foundByPhone, err := svc.FindByPhone(ctx, "+55 21 97777-3333")
	if err != nil || foundByPhone.ID != p1.ID {
		t.Fatalf("FindByPhone failed: %+v err=%v", foundByPhone, err)
	}
}

func TestMergeContacts(t *testing.T) {
	svc := contacts.NewService(contacts.NewMemoryStore())
	ctx := tenantCtx(t, "acme")

	primary, err := svc.Create(ctx, contacts.Contact{
		Name:         "Fernanda",
		Email:        "fernanda@acme.com",
		Tags:         []string{"vip"},
		CustomFields: map[string]string{"plano": "enterprise"},
		Notes:        "Nota 1",
	})
	if err != nil {
		t.Fatalf("Create primary: %v", err)
	}

	duplicate, err := svc.Create(ctx, contacts.Contact{
		Name:         "Fernanda Duplicada",
		Phone:        "+5511966665555",
		Handle:       "@fernanda",
		Company:      "Acme",
		Tags:         []string{"vip", "webinar"},
		CustomFields: map[string]string{"plano": "starter", "origem": "webinar"},
		Notes:        "Nota 2",
	})
	if err != nil {
		t.Fatalf("Create duplicate: %v", err)
	}

	if _, err := svc.Merge(ctx, primary.ID, primary.ID); !errors.Is(err, contacts.ErrSameContact) {
		t.Fatalf("expected ErrSameContact, got %v", err)
	}

	merged, err := svc.Merge(ctx, primary.ID, duplicate.ID)
	if err != nil {
		t.Fatalf("Merge: %v", err)
	}

	if merged.Name != "Fernanda" || merged.Email != "fernanda@acme.com" {
		t.Fatalf("primary fields should take precedence: %+v", merged)
	}
	if merged.Phone != "+5511966665555" || merged.Handle != "@fernanda" || merged.Company != "Acme" {
		t.Fatalf("missing fields should be inherited from duplicate: %+v", merged)
	}
	if len(merged.Tags) != 2 {
		t.Fatalf("expected merged deduplicated tags, got %v", merged.Tags)
	}
	if merged.CustomFields["plano"] != "enterprise" || merged.CustomFields["origem"] != "webinar" {
		t.Fatalf("unexpected merged custom fields: %v", merged.CustomFields)
	}
	if merged.Notes != "Nota 1\nNota 2" {
		t.Fatalf("unexpected merged notes: %q", merged.Notes)
	}
	if _, err := svc.Get(ctx, duplicate.ID); !errors.Is(err, contacts.ErrNotFound) {
		t.Fatalf("duplicate should be removed after merge, got %v", err)
	}
}

func TestImportCSVWithSemicolonAndBOM(t *testing.T) {
	svc := contacts.NewService(contacts.NewMemoryStore())
	ctx := tenantCtx(t, "acme")

	// Pre-existing contact to verify update counter via deduplication
	if _, err := svc.Create(ctx, contacts.Contact{
		Name:  "Gabriel Antigo",
		Email: "gabriel@acme.com",
	}); err != nil {
		t.Fatalf("Create seed: %v", err)
	}

	// UTF-8 BOM + semicolon delimiter + PT-BR headers + custom field + invalid row
	payload := "\xef\xbb\xbfnome;email;telefone;empresa;tags;origem\n" +
		"Gabriel Novo;GABRIEL@acme.com;+55 (11) 91111-2222;Acme;vip|cliente;indicacao\n" +
		"Helena;helena@acme.com;+55 21 92222-3333;Beta;lead;site\n" +
		"Invalido;email-invalido;;;tag;\n"

	res, err := svc.ImportCSV(ctx, strings.NewReader(payload), contacts.ImportOptions{
		DefaultTags: []string{"import-2026"},
	})
	if err != nil {
		t.Fatalf("ImportCSV: %v", err)
	}

	if res.Report.TotalRows != 3 || res.Report.Imported != 2 || res.Report.Skipped != 1 || len(res.Report.Errors) != 1 {
		t.Fatalf("unexpected import report: %+v", res.Report)
	}
	if res.Created != 1 || res.Updated != 1 {
		t.Fatalf("expected Created=1 Updated=1, got Created=%d Updated=%d", res.Created, res.Updated)
	}

	gabriel, err := svc.FindByEmail(ctx, "gabriel@acme.com")
	if err != nil {
		t.Fatalf("FindByEmail gabriel: %v", err)
	}
	if gabriel.Name != "Gabriel Novo" || gabriel.Phone != "+5511911112222" || gabriel.CustomFields["origem"] != "indicacao" {
		t.Fatalf("unexpected updated gabriel: %+v", gabriel)
	}

	helena, err := svc.FindByEmail(ctx, "helena@acme.com")
	if err != nil {
		t.Fatalf("FindByEmail helena: %v", err)
	}
	if helena.Company != "Beta" || len(helena.Tags) != 2 {
		t.Fatalf("unexpected created helena: %+v", helena)
	}
}

func TestExportCSVWithFormulaInjectionProtection(t *testing.T) {
	svc := contacts.NewService(contacts.NewMemoryStore())
	ctx := tenantCtx(t, "acme")

	_, err := svc.Create(ctx, contacts.Contact{
		Name:    "=cmd|' /C calc'!A0",
		Email:   "seguro@acme.com",
		Phone:   "+5511999990000",
		Handle:  "@alvo",
		Company: "-MaliciousCorp",
		Notes:   "+SUM(A1:A2)",
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	var buf bytes.Buffer
	if err := svc.ExportCSV(ctx, &buf, contacts.Filter{}); err != nil {
		t.Fatalf("ExportCSV: %v", err)
	}

	out := buf.String()
	for _, want := range []string{
		"'=cmd|' /C calc'!A0",
		"'+5511999990000",
		"'@alvo",
		"'-MaliciousCorp",
		"'+SUM(A1:A2)",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("expected sanitized formula %q in CSV output:\n%s", want, out)
		}
	}

	// Also verify custom WriteOptions (e.g., semicolon + BOM)
	var excelBuf bytes.Buffer
	err = svc.ExportCSV(ctx, &excelBuf, contacts.Filter{}, csv.WriteOptions{
		Delimiter:        ';',
		IncludeBOM:       true,
		SanitizeFormulas: true,
	})
	if err != nil {
		t.Fatalf("ExportCSV excel opts: %v", err)
	}
	if !bytes.HasPrefix(excelBuf.Bytes(), []byte{0xEF, 0xBB, 0xBF}) {
		t.Fatalf("expected UTF-8 BOM prefix")
	}
	if !strings.Contains(excelBuf.String(), "id;name;email;") {
		t.Fatalf("expected semicolon header, got:\n%s", excelBuf.String())
	}
}

func TestConcurrencyRace(t *testing.T) {
	svc := contacts.NewService(contacts.NewMemoryStore())
	ctx := tenantCtx(t, "acme")

	const workers = 20
	var wg sync.WaitGroup
	wg.Add(workers)

	for i := range workers {
		go func(idx int) {
			defer wg.Done()
			email := fmt.Sprintf("user%d@acme.com", idx)
			c, err := svc.Create(ctx, contacts.Contact{
				Name:  fmt.Sprintf("User %d", idx),
				Email: email,
				Phone: fmt.Sprintf("+551190000%04d", idx),
				Tags:  []string{"batch"},
			})
			if err != nil {
				t.Errorf("Create %d: %v", idx, err)
				return
			}
			if _, err := svc.FindByEmail(ctx, email); err != nil {
				t.Errorf("FindByEmail %d: %v", idx, err)
			}
			c.Notes = "updated"
			if _, err := svc.Update(ctx, c); err != nil {
				t.Errorf("Update %d: %v", idx, err)
			}
			if _, err := svc.List(ctx, contacts.Filter{Tag: "batch"}); err != nil {
				t.Errorf("List %d: %v", idx, err)
			}
		}(i)
	}

	wg.Wait()

	all, err := svc.List(ctx, contacts.Filter{})
	if err != nil {
		t.Fatalf("final List: %v", err)
	}
	if len(all) != workers {
		t.Fatalf("expected %d contacts, got %d", workers, len(all))
	}
}
