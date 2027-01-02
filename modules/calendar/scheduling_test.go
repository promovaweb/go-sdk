package calendar_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/calendar"
)

func TestService_CalendarCRUDAndValidation(t *testing.T) {
	svc := calendar.NewService(calendar.NewMemoryStore())
	ctx := tenantCtx(t, "acme")
	ctx = identity.WithActor(ctx, identity.Actor{ID: "usr_owner", Type: identity.TypeUser})

	// Fail-closed sem tenant
	if _, err := svc.CreateCalendar(context.Background(), calendar.Calendar{Name: "X"}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("CreateCalendar sem tenant: esperava ErrMissingTenant, obteve %v", err)
	}
	if _, err := svc.GetCalendar(context.Background(), "c1"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("GetCalendar sem tenant: esperava ErrMissingTenant, obteve %v", err)
	}
	if _, err := svc.ListCalendars(context.Background()); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("ListCalendars sem tenant: esperava ErrMissingTenant, obteve %v", err)
	}
	if _, err := svc.UpdateCalendar(context.Background(), calendar.Calendar{ID: "c1", Name: "X"}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("UpdateCalendar sem tenant: esperava ErrMissingTenant, obteve %v", err)
	}
	if err := svc.DeleteCalendar(context.Background(), "c1"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("DeleteCalendar sem tenant: esperava ErrMissingTenant, obteve %v", err)
	}

	// Validações
	if _, err := svc.CreateCalendar(ctx, calendar.Calendar{Name: ""}); !errors.Is(err, calendar.ErrInvalidCalendar) {
		t.Fatalf("esperava ErrInvalidCalendar para nome vazio, obteve %v", err)
	}
	if _, err := svc.CreateCalendar(ctx, calendar.Calendar{Name: "TZ Inválido", Timezone: "Mars/Olympus"}); !errors.Is(err, calendar.ErrInvalidCalendar) {
		t.Fatalf("esperava ErrInvalidCalendar para timezone inválido, obteve %v", err)
	}
	if _, err := svc.CreateCalendar(ctx, calendar.Calendar{
		Name: "Janela Inválida",
		WorkingHours: map[time.Weekday][]calendar.TimeWindow{
			time.Monday: {{Start: "18:00", End: "09:00"}},
		},
	}); !errors.Is(err, calendar.ErrInvalidCalendar) {
		t.Fatalf("esperava ErrInvalidCalendar para janela invertida, obteve %v", err)
	}

	// Criar duas agendas no mesmo tenant
	cal1, err := svc.CreateCalendar(ctx, calendar.Calendar{
		ID:                 "cal_dr_ana",
		Name:               "Dra. Ana",
		Timezone:           "America/Sao_Paulo",
		Color:              "#2563EB",
		DefaultSlotMinutes: 30,
		BufferBefore:       10 * time.Minute,
		BufferAfter:        5 * time.Minute,
		WorkingHours: map[time.Weekday][]calendar.TimeWindow{
			time.Monday: {{Start: "09:00", End: "12:00"}},
		},
	})
	if err != nil {
		t.Fatalf("CreateCalendar cal1: %v", err)
	}
	if cal1.TenantID != "acme" || cal1.OwnerID != "usr_owner" {
		t.Fatalf("esperava TenantID=acme e OwnerID=usr_owner, obteve %+v", cal1)
	}

	cal2, err := svc.CreateCalendar(ctx, calendar.Calendar{
		ID:   "cal_dr_bruno",
		Name: "Dr. Bruno",
	})
	if err != nil {
		t.Fatalf("CreateCalendar cal2: %v", err)
	}
	if cal2.Timezone != "UTC" {
		t.Fatalf("esperava Timezone padrão UTC, obteve %q", cal2.Timezone)
	}

	// Cópia defensiva de WorkingHours
	cal1.WorkingHours[time.Monday][0].Start = "00:00"
	got1, err := svc.GetCalendar(ctx, cal1.ID)
	if err != nil {
		t.Fatalf("GetCalendar cal1: %v", err)
	}
	if got1.WorkingHours[time.Monday][0].Start != "09:00" {
		t.Fatalf("esperava cópia defensiva de WorkingHours, obteve %+v", got1.WorkingHours)
	}

	// ListCalendars
	list, err := svc.ListCalendars(ctx)
	if err != nil {
		t.Fatalf("ListCalendars: %v", err)
	}
	if len(list) != 2 || list[0].ID != "cal_dr_ana" || list[1].ID != "cal_dr_bruno" {
		t.Fatalf("esperava 2 agendas ordenadas, obteve %+v", list)
	}

	// UpdateCalendar
	got1.Name = "Dra. Ana Paula"
	got1.Color = "#10B981"
	updated, err := svc.UpdateCalendar(ctx, got1)
	if err != nil {
		t.Fatalf("UpdateCalendar: %v", err)
	}
	if updated.Name != "Dra. Ana Paula" || updated.Color != "#10B981" {
		t.Fatalf("UpdateCalendar não aplicou alterações: %+v", updated)
	}

	// DeleteCalendar
	if err := svc.DeleteCalendar(ctx, cal2.ID); err != nil {
		t.Fatalf("DeleteCalendar: %v", err)
	}
	if _, err := svc.GetCalendar(ctx, cal2.ID); !errors.Is(err, calendar.ErrCalendarNotFound) {
		t.Fatalf("esperava ErrCalendarNotFound após DeleteCalendar, obteve %v", err)
	}
}

func TestService_RichEventFieldsAndFindByExternalID(t *testing.T) {
	svc := calendar.NewService(calendar.NewMemoryStore())
	ctx := tenantCtx(t, "clinica-alpha")

	start := time.Date(2027, 8, 2, 14, 0, 0, 0, time.UTC)
	end := start.Add(45 * time.Minute)

	ev := calendar.NewEvent("cal_consultas", "Consulta Inicial", start, end)
	ev.Location = "Sala 3"
	ev.MeetingURL = "https://meet.example.com/abc-123"
	ev.PriceCents = 25000
	ev.Currency = "BRL"
	ev.ExternalID = "gcal_evt_9988"
	ev.ExternalSource = "google"
	ev.Participants = []calendar.Participant{
		{Name: "Maria", Email: "maria@example.com", Role: "patient"},
		{Name: "Dr. João", Email: "joao@clinica.com", Role: "host", Status: calendar.ParticipantAccepted},
	}

	created, err := svc.Create(ctx, ev)
	if err != nil {
		t.Fatalf("Create rich event: %v", err)
	}
	if !created.Busy || created.Status != calendar.EventConfirmed {
		t.Fatalf("esperava Busy=true e Status=confirmed, obteve Busy=%v Status=%q", created.Busy, created.Status)
	}
	if created.Participants[0].Status != calendar.ParticipantPending {
		t.Fatalf("esperava status padrão pending para participante, obteve %q", created.Participants[0].Status)
	}
	if created.PriceCents != 25000 || created.Currency != "BRL" || created.MeetingURL != "https://meet.example.com/abc-123" {
		t.Fatalf("campos ricos não preservados: %+v", created)
	}

	// Cópia defensiva de Participants
	created.Participants[0].Email = "evil@hack.com"
	found, err := svc.FindByExternalID(ctx, "cal_consultas", "google", "gcal_evt_9988")
	if err != nil {
		t.Fatalf("FindByExternalID: %v", err)
	}
	if found.ID != created.ID || found.Participants[0].Email != "maria@example.com" {
		t.Fatalf("FindByExternalID retornou evento inesperado: %+v", found)
	}

	// Não encontrado para outra fonte ou outro calendário
	if _, err := svc.FindByExternalID(ctx, "cal_consultas", "outlook", "gcal_evt_9988"); !errors.Is(err, calendar.ErrNotFound) {
		t.Fatalf("esperava ErrNotFound para outra source, obteve %v", err)
	}

	// Fail-closed sem tenant
	if _, err := svc.FindByExternalID(context.Background(), "cal_consultas", "google", "gcal_evt_9988"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("FindByExternalID sem tenant: esperava ErrMissingTenant, obteve %v", err)
	}

	// Validações de campos ricos
	badPrice := calendar.NewEvent("cal_consultas", "Preço negativo", start, end)
	badPrice.PriceCents = -100
	if _, err := svc.Create(ctx, badPrice); !errors.Is(err, calendar.ErrInvalidEvent) {
		t.Fatalf("esperava ErrInvalidEvent para PriceCents < 0, obteve %v", err)
	}

	badStatus := calendar.NewEvent("cal_consultas", "Status inválido", start, end)
	badStatus.Status = calendar.EventStatus("unknown")
	if _, err := svc.Create(ctx, badStatus); !errors.Is(err, calendar.ErrInvalidEvent) {
		t.Fatalf("esperava ErrInvalidEvent para Status inválido, obteve %v", err)
	}
}

func TestService_AvailabilityBlocksAndAvailableSlots(t *testing.T) {
	svc := calendar.NewService(calendar.NewMemoryStore())
	ctx := tenantCtx(t, "clinica-sp")

	loc, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		t.Fatalf("LoadLocation: %v", err)
	}

	// Segunda-feira 2027-08-02 (09:00-12:00 e 14:00-16:00) em America/Sao_Paulo
	// Terça-feira 2027-08-03 (09:00-11:00)
	// Sábado 2027-08-07 sem expediente regular (será liberado via BlockFree)
	cal, err := svc.CreateCalendar(ctx, calendar.Calendar{
		ID:                 "cal_sp",
		Name:               "Agenda SP",
		Timezone:           "America/Sao_Paulo",
		DefaultSlotMinutes: 30,
		BufferBefore:       15 * time.Minute,
		BufferAfter:        15 * time.Minute,
		WorkingHours: map[time.Weekday][]calendar.TimeWindow{
			time.Monday: {
				{Start: "09:00", End: "12:00"},
				{Start: "14:00", End: "16:00"},
			},
			time.Tuesday: {
				{Start: "09:00", End: "11:00"},
			},
		},
	})
	if err != nil {
		t.Fatalf("CreateCalendar: %v", err)
	}

	// Evento Busy recorrente diário 09:30-10:00 (seg e ter).
	// Com BufferBefore=15m e BufferAfter=15m, bloqueia [09:15, 10:15) em ambos os dias!
	evRec := calendar.NewEvent(
		cal.ID,
		"Daily Médica",
		time.Date(2027, 8, 2, 9, 30, 0, 0, loc),
		time.Date(2027, 8, 2, 10, 0, 0, 0, loc),
	)
	evRec.Recurrence = &calendar.Recurrence{
		Frequency: calendar.FreqDaily,
		Interval:  1,
		Count:     2,
	}
	if _, err := svc.Create(ctx, evRec); err != nil {
		t.Fatalf("Create evRec: %v", err)
	}

	// Evento Busy=false (não deve bloquear slots) às 11:00-11:30 na segunda
	evFree := calendar.Event{
		CalendarID: cal.ID,
		Title:      "Lembrete Interno",
		StartsAt:   time.Date(2027, 8, 2, 11, 0, 0, 0, loc),
		EndsAt:     time.Date(2027, 8, 2, 11, 30, 0, 0, loc),
		Busy:       false,
	}
	if _, err := svc.Create(ctx, evFree); err != nil {
		t.Fatalf("Create evFree: %v", err)
	}

	// Evento cancelado (não deve bloquear slots) às 14:00-15:00 na segunda
	evCancelled := calendar.NewEvent(
		cal.ID,
		"Consulta Cancelada",
		time.Date(2027, 8, 2, 14, 0, 0, 0, loc),
		time.Date(2027, 8, 2, 15, 0, 0, 0, loc),
	)
	evCancelled.Status = calendar.EventCancelled
	if _, err := svc.Create(ctx, evCancelled); err != nil {
		t.Fatalf("Create evCancelled: %v", err)
	}

	// BlockBusy bloqueando 14:30-16:00 na segunda
	blkBusy, err := svc.AddBlock(ctx, calendar.AvailabilityBlock{
		CalendarID: cal.ID,
		Kind:       calendar.BlockBusy,
		Start:      time.Date(2027, 8, 2, 14, 30, 0, 0, loc),
		End:        time.Date(2027, 8, 2, 16, 0, 0, 0, loc),
		Reason:     "Reunião administrativa",
	})
	if err != nil {
		t.Fatalf("AddBlock busy: %v", err)
	}

	// BlockFree liberando 10:00-11:00 no sábado 2027-08-07
	blkFree, err := svc.AddBlock(ctx, calendar.AvailabilityBlock{
		CalendarID: cal.ID,
		Kind:       calendar.BlockFree,
		Start:      time.Date(2027, 8, 7, 10, 0, 0, 0, loc),
		End:        time.Date(2027, 8, 7, 11, 0, 0, 0, loc),
		Reason:     "Plantão extra de sábado",
	})
	if err != nil {
		t.Fatalf("AddBlock free: %v", err)
	}

	// ListBlocks
	blocks, err := svc.ListBlocks(ctx, cal.ID, time.Time{}, time.Time{})
	if err != nil {
		t.Fatalf("ListBlocks: %v", err)
	}
	if len(blocks) != 2 {
		t.Fatalf("esperava 2 blocos, obteve %d", len(blocks))
	}

	// 1) Slots da Segunda 2027-08-02 (slotDuration=0 usa DefaultSlotMinutes=30m):
	// Manhã [09:00, 12:00) menos [09:15, 10:15) -> [09:00, 09:15) (cabe 0 slots de 30m) + [10:15, 12:00) -> 10:15, 10:45, 11:15 (3 slots)
	// Tarde [14:00, 16:00) menos [14:30, 16:00) -> [14:00, 14:30) -> 14:00 (1 slot)
	// Total segunda: 4 slots
	monFrom := time.Date(2027, 8, 2, 0, 0, 0, 0, loc)
	monTo := time.Date(2027, 8, 3, 0, 0, 0, 0, loc)
	monSlots, err := svc.AvailableSlots(ctx, cal.ID, monFrom, monTo, 0)
	if err != nil {
		t.Fatalf("AvailableSlots segunda: %v", err)
	}
	wantMon := []string{"10:15", "10:45", "11:15", "14:00"}
	if len(monSlots) != len(wantMon) {
		t.Fatalf("segunda: esperava %d slots (%v), obteve %d: %+v", len(wantMon), wantMon, len(monSlots), monSlots)
	}
	for i, w := range wantMon {
		if got := monSlots[i].Start.Format("15:04"); got != w {
			t.Fatalf("segunda slot %d: esperava %s, obteve %s", i, w, got)
		}
	}

	// 2) Slots da Terça 2027-08-03 (recorrência também bloqueia [09:15, 10:15)):
	// [09:00, 11:00) menos [09:15, 10:15) -> [10:15, 11:00) -> 10:15 (1 slot de 30m)
	tueFrom := time.Date(2027, 8, 3, 0, 0, 0, 0, loc)
	tueTo := time.Date(2027, 8, 4, 0, 0, 0, 0, loc)
	tueSlots, err := svc.AvailableSlots(ctx, cal.ID, tueFrom, tueTo, 30*time.Minute)
	if err != nil {
		t.Fatalf("AvailableSlots terça: %v", err)
	}
	if len(tueSlots) != 1 || tueSlots[0].Start.Format("15:04") != "10:15" {
		t.Fatalf("terça: esperava 1 slot às 10:15, obteve %+v", tueSlots)
	}

	// 3) Slots do Sábado 2027-08-07 (liberado por BlockFree 10:00-11:00 -> 2 slots de 30m)
	satFrom := time.Date(2027, 8, 7, 0, 0, 0, 0, loc)
	satTo := time.Date(2027, 8, 8, 0, 0, 0, 0, loc)
	satSlots, err := svc.AvailableSlots(ctx, cal.ID, satFrom, satTo, 30*time.Minute)
	if err != nil {
		t.Fatalf("AvailableSlots sábado: %v", err)
	}
	if len(satSlots) != 2 || satSlots[0].Start.Format("15:04") != "10:00" || satSlots[1].Start.Format("15:04") != "10:30" {
		t.Fatalf("sábado: esperava slots 10:00 e 10:30, obteve %+v", satSlots)
	}

	// DeleteBlock remove o BlockFree e sábado volta a ter 0 slots
	if err := svc.DeleteBlock(ctx, blkFree.ID); err != nil {
		t.Fatalf("DeleteBlock: %v", err)
	}
	satSlotsAfter, err := svc.AvailableSlots(ctx, cal.ID, satFrom, satTo, 30*time.Minute)
	if err != nil {
		t.Fatalf("AvailableSlots sábado após delete: %v", err)
	}
	if len(satSlotsAfter) != 0 {
		t.Fatalf("esperava 0 slots no sábado após remover BlockFree, obteve %+v", satSlotsAfter)
	}
	_ = blkBusy
}

func TestService_MultiTenantIsolationV2(t *testing.T) {
	svc := calendar.NewService(calendar.NewMemoryStore())
	ctxA := tenantCtx(t, "tenant-a")
	ctxB := tenantCtx(t, "tenant-b")

	calA, err := svc.CreateCalendar(ctxA, calendar.Calendar{
		ID:                 "cal_shared_id",
		Name:               "Agenda A",
		Timezone:           "UTC",
		DefaultSlotMinutes: 60,
		WorkingHours: map[time.Weekday][]calendar.TimeWindow{
			time.Monday: {{Start: "09:00", End: "12:00"}},
		},
	})
	if err != nil {
		t.Fatalf("CreateCalendar A: %v", err)
	}

	blkA, err := svc.AddBlock(ctxA, calendar.AvailabilityBlock{
		ID:         "blk_1",
		CalendarID: calA.ID,
		Kind:       calendar.BlockBusy,
		Start:      time.Date(2027, 8, 2, 10, 0, 0, 0, time.UTC),
		End:        time.Date(2027, 8, 2, 11, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("AddBlock A: %v", err)
	}

	evA := calendar.NewEvent(
		calA.ID,
		"Evento Externo A",
		time.Date(2027, 8, 2, 9, 0, 0, 0, time.UTC),
		time.Date(2027, 8, 2, 10, 0, 0, 0, time.UTC),
	)
	evA.ExternalSource = "google"
	evA.ExternalID = "ext_1"
	if _, err := svc.Create(ctxA, evA); err != nil {
		t.Fatalf("Create A: %v", err)
	}

	// Tenant B não enxerga agenda, bloco, slots ou externalID do Tenant A
	if _, err := svc.GetCalendar(ctxB, calA.ID); !errors.Is(err, calendar.ErrCalendarNotFound) {
		t.Fatalf("Tenant B acessou agenda do Tenant A: %v", err)
	}
	if err := svc.DeleteBlock(ctxB, blkA.ID); !errors.Is(err, calendar.ErrNotFound) {
		t.Fatalf("Tenant B deletou bloco do Tenant A: %v", err)
	}
	if _, err := svc.FindByExternalID(ctxB, calA.ID, "google", "ext_1"); !errors.Is(err, calendar.ErrNotFound) {
		t.Fatalf("Tenant B encontrou evento externo do Tenant A: %v", err)
	}
	if _, err := svc.AvailableSlots(
		ctxB,
		calA.ID,
		time.Date(2027, 8, 2, 0, 0, 0, 0, time.UTC),
		time.Date(2027, 8, 3, 0, 0, 0, 0, time.UTC),
		time.Hour,
	); !errors.Is(err, calendar.ErrCalendarNotFound) {
		t.Fatalf("Tenant B calculou slots da agenda do Tenant A: %v", err)
	}
}

func TestService_ConcurrencyRaceV2(t *testing.T) {
	svc := calendar.NewService(calendar.NewMemoryStore())
	ctx := tenantCtx(t, "race-v2")

	cal, err := svc.CreateCalendar(ctx, calendar.Calendar{
		ID:                 "cal_race",
		Name:               "Agenda Concorrente",
		Timezone:           "UTC",
		DefaultSlotMinutes: 30,
		WorkingHours: map[time.Weekday][]calendar.TimeWindow{
			time.Monday: {{Start: "08:00", End: "18:00"}},
		},
	})
	if err != nil {
		t.Fatalf("CreateCalendar: %v", err)
	}

	base := time.Date(2027, 8, 2, 8, 0, 0, 0, time.UTC)
	const workers = 16
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		i := i
		go func() {
			defer wg.Done()
			ev := calendar.NewEvent(
				cal.ID,
				fmt.Sprintf("Consulta %d", i),
				base.Add(time.Duration(i)*30*time.Minute),
				base.Add(time.Duration(i+1)*30*time.Minute),
			)
			ev.ExternalSource = "sync"
			ev.ExternalID = fmt.Sprintf("ext_%d", i)
			if _, err := svc.Create(ctx, ev); err != nil {
				t.Errorf("Create %d: %v", i, err)
				return
			}
			if _, err := svc.AddBlock(ctx, calendar.AvailabilityBlock{
				CalendarID: cal.ID,
				Kind:       calendar.BlockFree,
				Start:      base.Add(10*time.Hour + time.Duration(i)*15*time.Minute),
				End:        base.Add(10*time.Hour + time.Duration(i+1)*15*time.Minute),
			}); err != nil {
				t.Errorf("AddBlock %d: %v", i, err)
			}
			if _, err := svc.FindByExternalID(ctx, cal.ID, "sync", fmt.Sprintf("ext_%d", i)); err != nil {
				t.Errorf("FindByExternalID %d: %v", i, err)
			}
			if _, err := svc.AvailableSlots(ctx, cal.ID, base, base.Add(12*time.Hour), 30*time.Minute); err != nil {
				t.Errorf("AvailableSlots %d: %v", i, err)
			}
		}()
	}
	wg.Wait()
}
