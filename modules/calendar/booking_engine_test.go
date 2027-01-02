package calendar_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/modules/calendar"
	"github.com/promovaweb/go-sdk/runtime/events"
)

type stubMeetingProvider struct {
	prefix string
}

func (p stubMeetingProvider) CreateMeetingLink(_ context.Context, ev calendar.Event) (string, error) {
	return p.prefix + "/" + ev.ID, nil
}

func TestBookingEngine_EventTypeRulesAndSeats(t *testing.T) {
	now := time.Date(2027, 8, 2, 8, 0, 0, 0, time.UTC) // Monday 08:00 UTC
	svc := calendar.NewService(calendar.NewMemoryStore(), calendar.WithClock(func() time.Time { return now }))
	ctx := tenantCtx(t, "studio-fit")

	cal, err := svc.CreateCalendar(ctx, calendar.Calendar{
		ID:       "cal_aulas",
		Name:     "Estúdio Principal",
		Timezone: "UTC",
		WorkingHours: map[time.Weekday][]calendar.TimeWindow{
			time.Monday:    {{Start: "09:00", End: "12:00"}},
			time.Tuesday:   {{Start: "09:00", End: "12:00"}},
			time.Wednesday: {{Start: "09:00", End: "12:00"}},
		},
	})
	if err != nil {
		t.Fatalf("CreateCalendar: %v", err)
	}

	// EventType: MinNotice=2h (so Mon 09:00 blocked, Mon 10:00 allowed),
	// MaxAdvanceDays=1 (so Tue allowed up to 08:00? Wait: 24h from Mon 08:00 = Tue 08:00, so MaxAdvanceDays=2 allows Tue),
	// MaxBookingsPerDay=2, MaxSeats=3.
	et, err := svc.CreateEventType(ctx, calendar.EventType{
		ID:                "et_pilates",
		CalendarID:        cal.ID,
		Slug:              "pilates-grupo",
		Name:              "Pilates em Grupo",
		Duration:          time.Hour,
		SlotInterval:      time.Hour,
		MinNotice:         2 * time.Hour,
		MaxAdvanceDays:    2,
		MaxBookingsPerDay: 2,
		MaxSeats:          3,
		PriceCents:        8000,
		Currency:          "BRL",
		Active:            true,
	})
	if err != nil {
		t.Fatalf("CreateEventType: %v", err)
	}

	bySlug, err := svc.GetEventTypeBySlug(ctx, "pilates-grupo")
	if err != nil || bySlug.ID != et.ID {
		t.Fatalf("GetEventTypeBySlug: got %+v err=%v", bySlug, err)
	}

	list, err := svc.ListEventTypes(ctx, cal.ID)
	if err != nil || len(list) != 1 {
		t.Fatalf("ListEventTypes: got %d err=%v", len(list), err)
	}

	// Range covers Mon, Tue, Wed.
	// Mon 09:00 violates MinNotice (now=08:00 + 2h = 10:00).
	// Wed 09:00 violates MaxAdvanceDays=2 (now + 48h = Wed 08:00).
	from := time.Date(2027, 8, 2, 0, 0, 0, 0, time.UTC)
	to := time.Date(2027, 8, 5, 0, 0, 0, 0, time.UTC)
	slots, err := svc.AvailableSlotsForEventType(ctx, et.ID, from, to)
	if err != nil {
		t.Fatalf("AvailableSlotsForEventType: %v", err)
	}
	// Expected: Mon 10:00, Mon 11:00, Tue 09:00, Tue 10:00, Tue 11:00 -> 5 slots, each with 3 remaining seats.
	if len(slots) != 5 {
		t.Fatalf("esperava 5 slots, obteve %d: %+v", len(slots), slots)
	}
	for _, sl := range slots {
		if sl.RemainingSeats != 3 {
			t.Fatalf("esperava 3 vagas, obteve %d em %v", sl.RemainingSeats, sl.Start)
		}
	}

	// Book 1 seat on Mon 10:00 -> remaining seats becomes 2.
	mon10 := time.Date(2027, 8, 2, 10, 0, 0, 0, time.UTC)
	if _, err := svc.Book(ctx, calendar.BookInput{
		EventTypeID: et.ID,
		StartsAt:    mon10,
	}); err != nil {
		t.Fatalf("Book seat 1: %v", err)
	}

	slotsAfter1, err := svc.AvailableSlotsForEventType(ctx, et.ID, from, from.Add(24*time.Hour))
	if err != nil {
		t.Fatalf("AvailableSlotsForEventType after 1: %v", err)
	}
	if len(slotsAfter1) != 2 || slotsAfter1[0].RemainingSeats != 2 || slotsAfter1[1].RemainingSeats != 3 {
		t.Fatalf("esperava Mon 10:00 (2 vagas) e 11:00 (3 vagas), obteve %+v", slotsAfter1)
	}

	// Book 2nd seat on Mon 10:00 -> reaches MaxBookingsPerDay=2 for Monday!
	if _, err := svc.Book(ctx, calendar.BookInput{
		EventTypeID: et.ID,
		StartsAt:    mon10,
	}); err != nil {
		t.Fatalf("Book seat 2: %v", err)
	}

	slotsMonFull, err := svc.AvailableSlotsForEventType(ctx, et.ID, from, from.Add(24*time.Hour))
	if err != nil {
		t.Fatalf("AvailableSlotsForEventType Mon full: %v", err)
	}
	if len(slotsMonFull) != 0 {
		t.Fatalf("esperava 0 slots na segunda após MaxBookingsPerDay=2, obteve %+v", slotsMonFull)
	}

	// Attempting a 3rd booking on Monday must fail with ErrBookingLimitReached.
	if _, err := svc.Book(ctx, calendar.BookInput{
		EventTypeID: et.ID,
		StartsAt:    mon10,
	}); !errors.Is(err, calendar.ErrBookingLimitReached) {
		t.Fatalf("esperava ErrBookingLimitReached, obteve %v", err)
	}

	// Update and Delete EventType
	et.Name = "Pilates Atualizado"
	updated, err := svc.UpdateEventType(ctx, et)
	if err != nil || updated.Name != "Pilates Atualizado" {
		t.Fatalf("UpdateEventType: got %+v err=%v", updated, err)
	}
	if err := svc.DeleteEventType(ctx, et.ID); err != nil {
		t.Fatalf("DeleteEventType: %v", err)
	}
	if _, err := svc.GetEventType(ctx, et.ID); !errors.Is(err, calendar.ErrEventTypeNotFound) {
		t.Fatalf("esperava ErrEventTypeNotFound, obteve %v", err)
	}
}

func TestBookingEngine_HoldExpirationAndConfirm(t *testing.T) {
	now := time.Date(2027, 8, 2, 9, 0, 0, 0, time.UTC)
	svc := calendar.NewService(
		calendar.NewMemoryStore(),
		calendar.WithClock(func() time.Time { return now }),
		calendar.WithMeetingLinkProvider(stubMeetingProvider{prefix: "https://meet.local"}),
	)
	ctx := tenantCtx(t, "clinica-hold")

	_, err := svc.CreateCalendar(ctx, calendar.Calendar{
		ID:       "cal_1",
		Name:     "Consultório 1",
		Timezone: "UTC",
		WorkingHours: map[time.Weekday][]calendar.TimeWindow{
			time.Monday: {{Start: "10:00", End: "12:00"}},
		},
	})
	if err != nil {
		t.Fatalf("CreateCalendar: %v", err)
	}

	slotStart := time.Date(2027, 8, 2, 10, 0, 0, 0, time.UTC)
	slotEnd := slotStart.Add(30 * time.Minute)

	// 1. Hold slot for 10 minutes
	hold1, err := svc.HoldSlot(ctx, calendar.HoldSlotInput{
		CalendarID: "cal_1",
		HeldBy:     "cliente_a",
		StartsAt:   slotStart,
		EndsAt:     slotEnd,
		TTL:        10 * time.Minute,
	})
	if err != nil {
		t.Fatalf("HoldSlot 1: %v", err)
	}

	// Second hold on same slot must fail while hold1 is active
	if _, err := svc.HoldSlot(ctx, calendar.HoldSlotInput{
		CalendarID: "cal_1",
		HeldBy:     "cliente_b",
		StartsAt:   slotStart,
		EndsAt:     slotEnd,
		TTL:        10 * time.Minute,
	}); !errors.Is(err, calendar.ErrSlotUnavailable) {
		t.Fatalf("esperava ErrSlotUnavailable durante hold ativo, obteve %v", err)
	}

	// Advance clock past TTL -> hold1 expires
	now = now.Add(11 * time.Minute)
	if _, err := svc.ConfirmHold(ctx, hold1.ID, calendar.BookInput{Title: "Tarde demais"}); !errors.Is(err, calendar.ErrHoldExpired) {
		t.Fatalf("esperava ErrHoldExpired, obteve %v", err)
	}

	// Now cliente_b can hold and confirm
	hold2, err := svc.HoldSlot(ctx, calendar.HoldSlotInput{
		CalendarID: "cal_1",
		HeldBy:     "cliente_b",
		StartsAt:   slotStart,
		EndsAt:     slotEnd,
		TTL:        15 * time.Minute,
	})
	if err != nil {
		t.Fatalf("HoldSlot 2 após expiração: %v", err)
	}

	ev, err := svc.ConfirmHold(ctx, hold2.ID, calendar.BookInput{
		Title: "Consulta Confirmada",
	})
	if err != nil {
		t.Fatalf("ConfirmHold: %v", err)
	}
	if !strings.HasPrefix(ev.MeetingURL, "https://meet.local/") {
		t.Fatalf("esperava MeetingURL gerada pelo provider, obteve %q", ev.MeetingURL)
	}

	// Confirming twice must fail
	if _, err := svc.ConfirmHold(ctx, hold2.ID, calendar.BookInput{Title: "Duplicado"}); !errors.Is(err, calendar.ErrHoldAlreadyConfirmed) {
		t.Fatalf("esperava ErrHoldAlreadyConfirmed, obteve %v", err)
	}
}

func TestBookingEngine_LifecycleRescheduleCancelAttendanceAndReminders(t *testing.T) {
	now := time.Date(2027, 8, 2, 8, 0, 0, 0, time.UTC)
	bus := events.NewBus()
	defer bus.Close()

	svc := calendar.NewService(
		calendar.NewMemoryStore(),
		calendar.WithClock(func() time.Time { return now }),
		calendar.WithEventBus(bus),
		calendar.WithMeetingLinkProvider(stubMeetingProvider{prefix: "https://video.example"}),
	)
	ctx := tenantCtx(t, "tenant-life")

	sub, err := bus.Subscribe(ctx, "calendar.*")
	if err != nil {
		t.Fatalf("Subscribe: %v", err)
	}
	defer sub.Close()

	_, err = svc.CreateCalendar(ctx, calendar.Calendar{
		ID:       "cal_main",
		Name:     "Principal",
		Timezone: "UTC",
	})
	if err != nil {
		t.Fatalf("CreateCalendar: %v", err)
	}

	et, err := svc.CreateEventType(ctx, calendar.EventType{
		ID:                    "et_consult",
		CalendarID:            "cal_main",
		Slug:                  "consulta",
		Name:                  "Consulta 30m",
		Duration:              30 * time.Minute,
		CancellationMinNotice: 2 * time.Hour,
		DefaultReminders: []calendar.ReminderRule{
			{Offset: time.Hour, Channel: "whatsapp"},
		},
		Active: true,
	})
	if err != nil {
		t.Fatalf("CreateEventType: %v", err)
	}

	start := time.Date(2027, 8, 2, 12, 0, 0, 0, time.UTC)
	ev, err := svc.Book(ctx, calendar.BookInput{
		EventTypeID: et.ID,
		StartsAt:    start,
	})
	if err != nil {
		t.Fatalf("Book: %v", err)
	}
	if ev.AttendanceStatus != calendar.AttendancePending {
		t.Fatalf("esperava AttendancePending, obteve %q", ev.AttendanceStatus)
	}

	// Reschedule while still > 2h before start (now=08:00, start=12:00)
	newStart := start.Add(2 * time.Hour)
	rescheduled, err := svc.Reschedule(ctx, ev.ID, newStart, newStart.Add(30*time.Minute), "Pedido do cliente")
	if err != nil {
		t.Fatalf("Reschedule: %v", err)
	}
	if rescheduled.RescheduledFrom == nil || !rescheduled.RescheduledFrom.Equal(start) {
		t.Fatalf("esperava RescheduledFrom=%v, obteve %v", start, rescheduled.RescheduledFrom)
	}

	// MarkAttended and MarkNoShow
	attended, err := svc.MarkAttended(ctx, ev.ID)
	if err != nil || attended.AttendanceStatus != calendar.AttendanceAttended {
		t.Fatalf("MarkAttended: got %+v err=%v", attended, err)
	}
	noShow, err := svc.MarkNoShow(ctx, ev.ID)
	if err != nil || noShow.AttendanceStatus != calendar.AttendanceNoShow {
		t.Fatalf("MarkNoShow: got %+v err=%v", noShow, err)
	}

	// Advance clock to 13:00 (1h before newStart=14:00) -> Cancel must fail due to CancellationMinNotice=2h
	now = time.Date(2027, 8, 2, 13, 0, 0, 0, time.UTC)
	if _, err := svc.Cancel(ctx, ev.ID, "Em cima da hora"); !errors.Is(err, calendar.ErrCancellationNotice) {
		t.Fatalf("esperava ErrCancellationNotice, obteve %v", err)
	}

	// Reminder was scheduled for original start - 1h = 11:00 -> now=13:00 so it is due!
	due, err := svc.ProcessDueReminders(ctx)
	if err != nil || len(due) != 1 || due[0].SentAt == nil {
		t.Fatalf("ProcessDueReminders: got %+v err=%v", due, err)
	}
	// Idempotent second call returns 0
	due2, err := svc.ProcessDueReminders(ctx)
	if err != nil || len(due2) != 0 {
		t.Fatalf("ProcessDueReminders idempotente: esperava 0, obteve %d err=%v", len(due2), err)
	}

	// Rewind clock to 09:00 so Cancel succeeds
	now = time.Date(2027, 8, 2, 9, 0, 0, 0, time.UTC)
	canceled, err := svc.Cancel(ctx, ev.ID, "Cliente remarcou")
	if err != nil || canceled.Status != calendar.EventCanceled {
		t.Fatalf("Cancel: got %+v err=%v", canceled, err)
	}

	// Verify 4 events published on runtime/events.Bus
	wantTopics := []string{
		calendar.TopicBookingCreated,
		calendar.TopicBookingRescheduled,
		calendar.TopicReminderDue,
		calendar.TopicBookingCanceled,
	}
	for _, want := range wantTopics {
		select {
		case got := <-sub.Events():
			if got.Topic != want {
				t.Fatalf("topic: esperava %q, obteve %q", want, got.Topic)
			}
		case <-time.After(time.Second):
			t.Fatalf("timeout aguardando evento %q no Bus", want)
		}
	}
}

func TestBookingEngine_TeamSchedulingRoundRobinAndCollective(t *testing.T) {
	svc := calendar.NewService(calendar.NewMemoryStore())
	ctx := tenantCtx(t, "equipe-vendas")

	wh := map[time.Weekday][]calendar.TimeWindow{
		time.Monday: {{Start: "09:00", End: "12:00"}},
	}
	for _, id := range []string{"cal_ana", "cal_bruno"} {
		if _, err := svc.CreateCalendar(ctx, calendar.Calendar{
			ID:           id,
			Name:         id,
			Timezone:     "UTC",
			WorkingHours: wh,
		}); err != nil {
			t.Fatalf("CreateCalendar %s: %v", id, err)
		}
	}

	// Ana is busy 09:00-10:00 (load=1), Bruno is completely free (load=0).
	mon09 := time.Date(2027, 8, 2, 9, 0, 0, 0, time.UTC)
	mon10 := time.Date(2027, 8, 2, 10, 0, 0, 0, time.UTC)
	if _, err := svc.Create(ctx, calendar.NewEvent("cal_ana", "Existente", mon09, mon10)); err != nil {
		t.Fatalf("Create Ana busy: %v", err)
	}

	from := time.Date(2027, 8, 2, 0, 0, 0, 0, time.UTC)
	to := from.Add(24 * time.Hour)

	// RoundRobin: union -> 09:00 (only Bruno), 10:00 (Ana+Bruno), 11:00 (Ana+Bruno)
	rrSlots, err := svc.AvailableTeamSlots(ctx, []string{"cal_ana", "cal_bruno"}, calendar.TeamModeRoundRobin, from, to, time.Hour)
	if err != nil {
		t.Fatalf("AvailableTeamSlots RR: %v", err)
	}
	if len(rrSlots) != 3 || len(rrSlots[0].AvailableCalendarIDs) != 1 || rrSlots[0].AvailableCalendarIDs[0] != "cal_bruno" {
		t.Fatalf("RR slots inesperados: %+v", rrSlots)
	}

	// Collective: intersection -> 10:00 and 11:00 only
	colSlots, err := svc.AvailableTeamSlots(ctx, []string{"cal_ana", "cal_bruno"}, calendar.TeamModeCollective, from, to, time.Hour)
	if err != nil {
		t.Fatalf("AvailableTeamSlots Collective: %v", err)
	}
	if len(colSlots) != 2 || colSlots[0].Start.Hour() != 10 {
		t.Fatalf("Collective slots inesperados: %+v", colSlots)
	}

	// BookTeam RoundRobin at 10:00 -> must pick cal_bruno (load 0 < load 1)
	rrEv, err := svc.BookTeam(ctx, calendar.BookTeamInput{
		CalendarIDs: []string{"cal_ana", "cal_bruno"},
		Mode:        calendar.TeamModeRoundRobin,
		Title:       "Demo Comercial",
		StartsAt:    mon10,
		EndsAt:      mon10.Add(time.Hour),
	})
	if err != nil {
		t.Fatalf("BookTeam RR: %v", err)
	}
	if rrEv.CalendarID != "cal_bruno" {
		t.Fatalf("esperava cal_bruno por menor carga, obteve %q", rrEv.CalendarID)
	}

	// BookTeam Collective at 11:00 -> books both calendars atomically
	mon11 := time.Date(2027, 8, 2, 11, 0, 0, 0, time.UTC)
	colEv, err := svc.BookTeam(ctx, calendar.BookTeamInput{
		CalendarIDs: []string{"cal_ana", "cal_bruno"},
		Mode:        calendar.TeamModeCollective,
		Title:       "Alinhamento Conjunto",
		StartsAt:    mon11,
		EndsAt:      mon11.Add(time.Hour),
	})
	if err != nil {
		t.Fatalf("BookTeam Collective: %v", err)
	}
	if colEv.Metadata["team_group_id"] == "" {
		t.Fatal("esperava team_group_id no metadata")
	}

	// Attempting Collective at 09:00 must fail (Ana is busy)
	if _, err := svc.BookTeam(ctx, calendar.BookTeamInput{
		CalendarIDs: []string{"cal_ana", "cal_bruno"},
		Mode:        calendar.TeamModeCollective,
		Title:       "Impossível",
		StartsAt:    mon09,
		EndsAt:      mon10,
	}); !errors.Is(err, calendar.ErrSlotUnavailable) {
		t.Fatalf("esperava ErrSlotUnavailable para Collective com um ocupado, obteve %v", err)
	}
}

func TestBookingEngine_DateOverridesAndExcludedDates(t *testing.T) {
	svc := calendar.NewService(calendar.NewMemoryStore())
	ctx := tenantCtx(t, "tenant-ov")

	cal, err := svc.CreateCalendar(ctx, calendar.Calendar{
		ID:                 "cal_ov",
		Name:               "Agenda Overrides",
		Timezone:           "UTC",
		DefaultSlotMinutes: 60,
		WorkingHours: map[time.Weekday][]calendar.TimeWindow{
			time.Monday:  {{Start: "09:00", End: "12:00"}},
			time.Tuesday: {{Start: "09:00", End: "12:00"}},
		},
	})
	if err != nil {
		t.Fatalf("CreateCalendar: %v", err)
	}

	// Monday 2027-08-02 closed (holiday)
	if _, err := svc.SetDateOverride(ctx, calendar.DateOverride{
		CalendarID: cal.ID,
		Date:       "2027-08-02",
		Closed:     true,
		Reason:     "Feriado",
	}); err != nil {
		t.Fatalf("SetDateOverride closed: %v", err)
	}

	// Tuesday 2027-08-03 reduced hours 10:00-11:00
	if _, err := svc.SetDateOverride(ctx, calendar.DateOverride{
		CalendarID: cal.ID,
		Date:       "2027-08-03",
		Windows:    []calendar.TimeWindow{{Start: "10:00", End: "11:00"}},
		Reason:     "Horário reduzido",
	}); err != nil {
		t.Fatalf("SetDateOverride reduced: %v", err)
	}

	from := time.Date(2027, 8, 2, 0, 0, 0, 0, time.UTC)
	to := time.Date(2027, 8, 4, 0, 0, 0, 0, time.UTC)
	slots, err := svc.AvailableSlots(ctx, cal.ID, from, to, time.Hour)
	if err != nil {
		t.Fatalf("AvailableSlots: %v", err)
	}
	if len(slots) != 1 || slots[0].Start.Format("2006-01-02 15:04") != "2027-08-03 10:00" {
		t.Fatalf("esperava apenas 2027-08-03 10:00, obteve %+v", slots)
	}

	// Recurring daily event on 2027-08-02, 03, 04 with 2027-08-03 excluded
	recEv, err := svc.Create(ctx, calendar.Event{
		ID:         "ev_rec",
		CalendarID: cal.ID,
		Title:      "Daily",
		StartsAt:   time.Date(2027, 8, 2, 10, 0, 0, 0, time.UTC),
		EndsAt:     time.Date(2027, 8, 2, 11, 0, 0, 0, time.UTC),
		Busy:       true,
		Recurrence: &calendar.Recurrence{
			Frequency: calendar.FreqDaily,
			Interval:  1,
			Count:     3,
		},
	})
	if err != nil {
		t.Fatalf("Create recurring: %v", err)
	}

	if err := svc.ExcludeOccurrence(ctx, recEv.ID, "2027-08-03"); err != nil {
		t.Fatalf("ExcludeOccurrence: %v", err)
	}

	occs, err := svc.Range(ctx, cal.ID, from, time.Date(2027, 8, 5, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("Range: %v", err)
	}
	if len(occs) != 2 {
		t.Fatalf("esperava 2 ocorrências após excluir 2027-08-03, obteve %d: %+v", len(occs), occs)
	}
	// Tuesday 10:00 must still be available because 2027-08-03 was excluded!
	slotsAfterEx, err := svc.AvailableSlots(ctx, cal.ID, from, to, time.Hour)
	if err != nil || len(slotsAfterEx) != 1 {
		t.Fatalf("esperava slot de terça livre após ExcludeOccurrence, obteve %+v err=%v", slotsAfterEx, err)
	}
}

func TestBookingEngine_ExportICS(t *testing.T) {
	start := time.Date(2027, 8, 2, 14, 0, 0, 0, time.UTC)
	ev := calendar.NewEvent("cal_1", "Reunião, Q3; Alinhamento", start, start.Add(time.Hour))
	ev.ID = "evt_ics_1"
	ev.Description = "Pauta:\nItem 1; Item 2"
	ev.Location = "Sala 1, Prédio A"
	ev.MeetingURL = "https://meet.example.com/q3"
	ev.Recurrence = &calendar.Recurrence{
		Frequency:     calendar.FreqWeekly,
		Interval:      2,
		Count:         4,
		ExcludedDates: []string{"2027-08-16"},
	}

	ics := calendar.ExportEventICS(ev)
	checks := []string{
		"BEGIN:VCALENDAR\r\n",
		"BEGIN:VEVENT\r\n",
		"UID:evt_ics_1\r\n",
		"DTSTART:20270802T140000Z\r\n",
		"DTEND:20270802T150000Z\r\n",
		"SUMMARY:Reunião\\, Q3\\; Alinhamento\r\n",
		"DESCRIPTION:Pauta:\\nItem 1\\; Item 2\r\n",
		"LOCATION:Sala 1\\, Prédio A\r\n",
		"URL:https://meet.example.com/q3\r\n",
		"RRULE:FREQ=WEEKLY;INTERVAL=2;COUNT=4\r\n",
		"EXDATE:20270816T140000Z\r\n",
		"END:VEVENT\r\n",
		"END:VCALENDAR\r\n",
	}
	for _, want := range checks {
		if !strings.Contains(ics, want) {
			t.Errorf("ICS não contém %q:\n%s", want, ics)
		}
	}

	calICS := calendar.ExportCalendarICS(calendar.Calendar{
		Name:     "Agenda Principal",
		Timezone: "America/Sao_Paulo",
	}, []calendar.Event{ev})
	if !strings.Contains(calICS, "X-WR-CALNAME:Agenda Principal\r\n") || !strings.Contains(calICS, "X-WR-TIMEZONE:America/Sao_Paulo\r\n") {
		t.Fatalf("ExportCalendarICS sem metadados esperados:\n%s", calICS)
	}
}

func TestBookingEngine_ConcurrencyAtomicBookRace(t *testing.T) {
	svc := calendar.NewService(calendar.NewMemoryStore())
	ctx := tenantCtx(t, "tenant-race")

	if _, err := svc.CreateCalendar(ctx, calendar.Calendar{
		ID:       "cal_race",
		Name:     "Concorrente",
		Timezone: "UTC",
	}); err != nil {
		t.Fatalf("CreateCalendar: %v", err)
	}

	start := time.Date(2027, 8, 2, 10, 0, 0, 0, time.UTC)
	end := start.Add(30 * time.Minute)

	const workers = 20
	var successes atomic.Int32
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		i := i
		go func() {
			defer wg.Done()
			_, err := svc.Book(ctx, calendar.BookInput{
				CalendarID: "cal_race",
				Title:      fmt.Sprintf("Booking %d", i),
				StartsAt:   start,
				EndsAt:     end,
			})
			if err == nil {
				successes.Add(1)
			}
		}()
	}
	wg.Wait()

	if got := successes.Load(); got != 1 {
		t.Fatalf("esperava exatamente 1 booking bem-sucedido sob concorrência, obteve %d", got)
	}
}
