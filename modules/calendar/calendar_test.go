package calendar_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/modules/calendar"
	"github.com/promovaweb/go-sdk/core/tenant"
)

func tenantCtx(t *testing.T, tenantID string) context.Context {
	t.Helper()
	ctx, err := tenant.WithTenant(context.Background(), tenantID)
	if err != nil {
		t.Fatalf("tenant.WithTenant(%q): %v", tenantID, err)
	}
	return ctx
}

func TestService_FailClosedWithoutTenant(t *testing.T) {
	svc := calendar.NewService(calendar.NewMemoryStore())
	ctx := context.Background()
	start := time.Date(2027, 1, 10, 9, 0, 0, 0, time.UTC)
	end := start.Add(time.Hour)

	if _, err := svc.Create(ctx, calendar.Event{
		CalendarID: "primary",
		Title:      "Reunião",
		StartsAt:   start,
		EndsAt:     end,
	}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("Create sem tenant: esperava ErrMissingTenant, obteve %v", err)
	}

	if _, err := svc.Get(ctx, "evt_1"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("Get sem tenant: esperava ErrMissingTenant, obteve %v", err)
	}

	if _, err := svc.Update(ctx, calendar.Event{
		ID:         "evt_1",
		CalendarID: "primary",
		Title:      "Reunião",
		StartsAt:   start,
		EndsAt:     end,
	}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("Update sem tenant: esperava ErrMissingTenant, obteve %v", err)
	}

	if err := svc.Delete(ctx, "evt_1"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("Delete sem tenant: esperava ErrMissingTenant, obteve %v", err)
	}

	if _, err := svc.Range(ctx, "primary", start, end); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("Range sem tenant: esperava ErrMissingTenant, obteve %v", err)
	}

	if _, err := svc.Conflicts(ctx, "primary", start, end, ""); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("Conflicts sem tenant: esperava ErrMissingTenant, obteve %v", err)
	}
}

func TestService_CreateGetUpdateDeleteAndValidation(t *testing.T) {
	svc := calendar.NewService(calendar.NewMemoryStore())
	ctx := tenantCtx(t, "acme")
	ctx = identity.WithActor(ctx, identity.Actor{
		ID:   "usr_42",
		Type: identity.TypeUser,
	})

	start := time.Date(2027, 2, 1, 10, 0, 0, 0, time.UTC)
	end := start.Add(time.Hour)

	// Validação: EndsAt <= StartsAt deve falhar.
	if _, err := svc.Create(ctx, calendar.Event{
		CalendarID: "team",
		Title:      "Inválido",
		StartsAt:   start,
		EndsAt:     start,
	}); !errors.Is(err, calendar.ErrInvalidTimeRange) {
		t.Fatalf("esperava ErrInvalidTimeRange para EndsAt == StartsAt, obteve %v", err)
	}

	if _, err := svc.Create(ctx, calendar.Event{
		CalendarID: "team",
		Title:      "Inválido",
		StartsAt:   end,
		EndsAt:     start,
	}); !errors.Is(err, calendar.ErrInvalidTimeRange) {
		t.Fatalf("esperava ErrInvalidTimeRange para EndsAt < StartsAt, obteve %v", err)
	}

	// Validação: recorrência inválida.
	if _, err := svc.Create(ctx, calendar.Event{
		CalendarID: "team",
		Title:      "Recorrência inválida",
		StartsAt:   start,
		EndsAt:     end,
		Recurrence: &calendar.Recurrence{Frequency: calendar.Frequency("yearly")},
	}); !errors.Is(err, calendar.ErrInvalidRecurrence) {
		t.Fatalf("esperava ErrInvalidRecurrence, obteve %v", err)
	}

	created, err := svc.Create(ctx, calendar.Event{
		CalendarID:  "team",
		Title:       "Daily",
		Description: "Alinhamento diário",
		Location:    "Sala 1",
		StartsAt:    start,
		EndsAt:      end,
		Attendees:   []string{"ana@acme.com"},
		Metadata:    map[string]string{"env": "prod"},
	})
	if err != nil {
		t.Fatalf("Create falhou: %v", err)
	}
	if created.ID == "" {
		t.Fatal("esperava ID gerado")
	}
	if created.TenantID != "acme" {
		t.Fatalf("TenantID: esperava acme, obteve %q", created.TenantID)
	}
	if created.CreatedBy != "usr_42" {
		t.Fatalf("CreatedBy: esperava usr_42, obteve %q", created.CreatedBy)
	}

	// Mutação externa não deve afetar o registro salvo.
	created.Attendees[0] = "hack@evil.com"
	created.Metadata["env"] = "corrupted"

	got, err := svc.Get(ctx, created.ID)
	if err != nil {
		t.Fatalf("Get falhou: %v", err)
	}
	if got.Attendees[0] != "ana@acme.com" || got.Metadata["env"] != "prod" {
		t.Fatalf("esperava cópia defensiva, obteve attendees=%v metadata=%v", got.Attendees, got.Metadata)
	}

	// Update
	got.Title = "Daily Atualizada"
	updated, err := svc.Update(ctx, got)
	if err != nil {
		t.Fatalf("Update falhou: %v", err)
	}
	if updated.Title != "Daily Atualizada" {
		t.Fatalf("esperava título atualizado, obteve %q", updated.Title)
	}

	// Delete
	if err := svc.Delete(ctx, created.ID); err != nil {
		t.Fatalf("Delete falhou: %v", err)
	}
	if _, err := svc.Get(ctx, created.ID); !errors.Is(err, calendar.ErrNotFound) {
		t.Fatalf("esperava ErrNotFound após Delete, obteve %v", err)
	}
}

func TestService_RangeSingleAndRecurring(t *testing.T) {
	svc := calendar.NewService(calendar.NewMemoryStore())
	ctx := tenantCtx(t, "acme")

	// 1) Evento único
	_, err := svc.Create(ctx, calendar.Event{
		ID:         "single",
		CalendarID: "cal1",
		Title:      "Kickoff",
		StartsAt:   time.Date(2027, 3, 2, 14, 0, 0, 0, time.UTC),
		EndsAt:     time.Date(2027, 3, 2, 15, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("Create single: %v", err)
	}

	// 2) Diário com Count = 3 (dias 1, 2, 3)
	_, err = svc.Create(ctx, calendar.Event{
		ID:         "daily",
		CalendarID: "cal1",
		Title:      "Standup",
		StartsAt:   time.Date(2027, 3, 1, 9, 0, 0, 0, time.UTC),
		EndsAt:     time.Date(2027, 3, 1, 9, 30, 0, 0, time.UTC),
		Recurrence: &calendar.Recurrence{
			Frequency: calendar.FreqDaily,
			Interval:  1,
			Count:     3,
		},
	})
	if err != nil {
		t.Fatalf("Create daily: %v", err)
	}

	// 3) Semanal com Until (dias 1 e 8; dia 15 está após Until)
	until := time.Date(2027, 3, 10, 23, 59, 0, 0, time.UTC)
	_, err = svc.Create(ctx, calendar.Event{
		ID:         "weekly",
		CalendarID: "cal1",
		Title:      "Review Semanal",
		StartsAt:   time.Date(2027, 3, 1, 16, 0, 0, 0, time.UTC),
		EndsAt:     time.Date(2027, 3, 1, 17, 0, 0, 0, time.UTC),
		Recurrence: &calendar.Recurrence{
			Frequency: calendar.FreqWeekly,
			Interval:  1,
			Until:     &until,
		},
	})
	if err != nil {
		t.Fatalf("Create weekly: %v", err)
	}

	// 4) Mensal com Count = 2 (Março 5 e Abril 5)
	_, err = svc.Create(ctx, calendar.Event{
		ID:         "monthly",
		CalendarID: "cal1",
		Title:      "Fechamento Mensal",
		StartsAt:   time.Date(2027, 3, 5, 11, 0, 0, 0, time.UTC),
		EndsAt:     time.Date(2027, 3, 5, 12, 0, 0, 0, time.UTC),
		Recurrence: &calendar.Recurrence{
			Frequency: calendar.FreqMonthly,
			Interval:  1,
			Count:     2,
		},
	})
	if err != nil {
		t.Fatalf("Create monthly: %v", err)
	}

	from := time.Date(2027, 3, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2027, 4, 10, 0, 0, 0, 0, time.UTC)

	occs, err := svc.Range(ctx, "cal1", from, to)
	if err != nil {
		t.Fatalf("Range falhou: %v", err)
	}

	// Total esperado: 1 (single) + 3 (daily) + 2 (weekly) + 2 (monthly) = 8
	if len(occs) != 8 {
		t.Fatalf("esperava 8 ocorrências, obteve %d: %+v", len(occs), occs)
	}

	// Verificar ordenação por StartsAt.
	for i := 1; i < len(occs); i++ {
		if occs[i].StartsAt.Before(occs[i-1].StartsAt) {
			t.Fatalf("ocorrências fora de ordem no índice %d: %v < %v", i, occs[i].StartsAt, occs[i-1].StartsAt)
		}
	}
}

func TestService_Conflicts(t *testing.T) {
	svc := calendar.NewService(calendar.NewMemoryStore())
	ctx := tenantCtx(t, "acme")

	_, err := svc.Create(ctx, calendar.Event{
		ID:         "evt_a",
		CalendarID: "sala-1",
		Title:      "Bloco A",
		StartsAt:   time.Date(2027, 5, 10, 10, 0, 0, 0, time.UTC),
		EndsAt:     time.Date(2027, 5, 10, 11, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("Create evt_a: %v", err)
	}

	// Sobreposição parcial (10:30 - 11:30)
	conflicts, err := svc.Conflicts(
		ctx,
		"sala-1",
		time.Date(2027, 5, 10, 10, 30, 0, 0, time.UTC),
		time.Date(2027, 5, 10, 11, 30, 0, 0, time.UTC),
		"",
	)
	if err != nil {
		t.Fatalf("Conflicts falhou: %v", err)
	}
	if len(conflicts) != 1 || conflicts[0].EventID != "evt_a" {
		t.Fatalf("esperava conflito com evt_a, obteve %+v", conflicts)
	}

	// Excluindo o próprio evento (edição)
	conflictsExcluded, err := svc.Conflicts(
		ctx,
		"sala-1",
		time.Date(2027, 5, 10, 10, 30, 0, 0, time.UTC),
		time.Date(2027, 5, 10, 11, 30, 0, 0, time.UTC),
		"evt_a",
	)
	if err != nil {
		t.Fatalf("Conflicts com excludeEventID falhou: %v", err)
	}
	if len(conflictsExcluded) != 0 {
		t.Fatalf("esperava 0 conflitos ao excluir evt_a, obteve %+v", conflictsExcluded)
	}

	// Horário adjacente [11:00, 12:00) não conflita com [10:00, 11:00)
	noConflict, err := svc.Conflicts(
		ctx,
		"sala-1",
		time.Date(2027, 5, 10, 11, 0, 0, 0, time.UTC),
		time.Date(2027, 5, 10, 12, 0, 0, 0, time.UTC),
		"",
	)
	if err != nil {
		t.Fatalf("Conflicts adjacente falhou: %v", err)
	}
	if len(noConflict) != 0 {
		t.Fatalf("esperava 0 conflitos em intervalo adjacente, obteve %+v", noConflict)
	}
}

func TestService_MultiTenantIsolation(t *testing.T) {
	svc := calendar.NewService(calendar.NewMemoryStore())
	ctxA := tenantCtx(t, "tenant-a")
	ctxB := tenantCtx(t, "tenant-b")

	start := time.Date(2027, 6, 1, 9, 0, 0, 0, time.UTC)
	end := start.Add(time.Hour)

	evA, err := svc.Create(ctxA, calendar.Event{
		ID:         "evt_shared_id",
		CalendarID: "main",
		Title:      "Evento Tenant A",
		StartsAt:   start,
		EndsAt:     end,
	})
	if err != nil {
		t.Fatalf("Create tenant A: %v", err)
	}

	// Tenant B não vê o evento do Tenant A.
	if _, err := svc.Get(ctxB, evA.ID); !errors.Is(err, calendar.ErrNotFound) {
		t.Fatalf("Tenant B conseguiu acessar evento do Tenant A: %v", err)
	}
	if err := svc.Delete(ctxB, evA.ID); !errors.Is(err, calendar.ErrNotFound) {
		t.Fatalf("Tenant B conseguiu deletar evento do Tenant A: %v", err)
	}

	// Range e Conflicts do Tenant B não enxergam eventos do Tenant A.
	occsB, err := svc.Range(ctxB, "main", start.Add(-time.Hour), end.Add(time.Hour))
	if err != nil {
		t.Fatalf("Range tenant B: %v", err)
	}
	if len(occsB) != 0 {
		t.Fatalf("esperava 0 ocorrências para tenant B, obteve %d", len(occsB))
	}

	conflictsB, err := svc.Conflicts(ctxB, "main", start, end, "")
	if err != nil {
		t.Fatalf("Conflicts tenant B: %v", err)
	}
	if len(conflictsB) != 0 {
		t.Fatalf("esperava 0 conflitos para tenant B, obteve %d", len(conflictsB))
	}
}

func TestService_ConcurrencyRace(t *testing.T) {
	svc := calendar.NewService(calendar.NewMemoryStore())
	ctx := tenantCtx(t, "concurrent-tenant")

	base := time.Date(2027, 7, 1, 8, 0, 0, 0, time.UTC)
	const workers = 20

	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		i := i
		go func() {
			defer wg.Done()
			start := base.Add(time.Duration(i) * time.Hour)
			end := start.Add(30 * time.Minute)
			ev, err := svc.Create(ctx, calendar.Event{
				ID:         fmt.Sprintf("evt_%d", i),
				CalendarID: "shared",
				Title:      fmt.Sprintf("Evento %d", i),
				StartsAt:   start,
				EndsAt:     end,
			})
			if err != nil {
				t.Errorf("Create %d: %v", i, err)
				return
			}
			if _, err := svc.Get(ctx, ev.ID); err != nil {
				t.Errorf("Get %d: %v", i, err)
			}
			if _, err := svc.Range(ctx, "shared", base, base.Add(24*time.Hour)); err != nil {
				t.Errorf("Range %d: %v", i, err)
			}
			if _, err := svc.Conflicts(ctx, "shared", start, end, ev.ID); err != nil {
				t.Errorf("Conflicts %d: %v", i, err)
			}
		}()
	}
	wg.Wait()
}
