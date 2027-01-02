package google

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	gcal "github.com/promovaweb/go-sdk/connectors/composio/google-calendar"
	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/calendar"
)

// FakeRemoteClient is a thread-safe in-memory RemoteClient for offline tests.
type FakeRemoteClient struct {
	mu          sync.RWMutex
	nextID      int
	events      map[string]map[string]RemoteEvent // remoteCalendarID -> eventID -> RemoteEvent
	createCalls int
	updateCalls int
	deleteCalls int
	listCalls   int
}

func NewFakeRemoteClient() *FakeRemoteClient {
	return &FakeRemoteClient{
		events: make(map[string]map[string]RemoteEvent),
	}
}

func (f *FakeRemoteClient) Seed(remoteCalendarID string, ev RemoteEvent) {
	f.mu.Lock()
	defer f.mu.Unlock()
	cal, ok := f.events[remoteCalendarID]
	if !ok {
		cal = make(map[string]RemoteEvent)
		f.events[remoteCalendarID] = cal
	}
	cal[ev.ID] = ev
}

func (f *FakeRemoteClient) CreateEvent(_ context.Context, remoteCalendarID string, ev RemoteEvent) (RemoteEvent, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.createCalls++
	f.nextID++
	if ev.ID == "" {
		ev.ID = fmt.Sprintf("gcal_%d", f.nextID)
	}
	if ev.MeetingURL == "" {
		ev.MeetingURL = "https://meet.google.com/fake-" + ev.ID
	}
	cal, ok := f.events[remoteCalendarID]
	if !ok {
		cal = make(map[string]RemoteEvent)
		f.events[remoteCalendarID] = cal
	}
	cal[ev.ID] = ev
	return ev, nil
}

func (f *FakeRemoteClient) UpdateEvent(_ context.Context, remoteCalendarID string, ev RemoteEvent) (RemoteEvent, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.updateCalls++
	cal, ok := f.events[remoteCalendarID]
	if !ok {
		return RemoteEvent{}, errors.New("remote calendar not found")
	}
	if _, exists := cal[ev.ID]; !exists {
		return RemoteEvent{}, errors.New("remote event not found")
	}
	cal[ev.ID] = ev
	return ev, nil
}

func (f *FakeRemoteClient) DeleteEvent(_ context.Context, remoteCalendarID, remoteEventID string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.deleteCalls++
	if cal, ok := f.events[remoteCalendarID]; ok {
		delete(cal, remoteEventID)
	}
	return nil
}

func (f *FakeRemoteClient) ListEvents(_ context.Context, remoteCalendarID string, from, to time.Time) ([]RemoteEvent, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.listCalls++
	cal, ok := f.events[remoteCalendarID]
	if !ok {
		return nil, nil
	}
	var out []RemoteEvent
	for _, ev := range cal {
		if ev.StartsAt.Before(to) && ev.EndsAt.After(from) {
			out = append(out, ev)
		}
	}
	return out, nil
}

func (f *FakeRemoteClient) Count(remoteCalendarID string) int {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return len(f.events[remoteCalendarID])
}

func tenantCtx(t *testing.T, id string) context.Context {
	t.Helper()
	ctx, err := tenant.WithTenant(context.Background(), id)
	if err != nil {
		t.Fatalf("tenant.WithTenant(%q): %v", id, err)
	}
	return ctx
}

func TestPushEvent_CreateAndIdempotentUpdate(t *testing.T) {
	ctx := tenantCtx(t, "tenant-a")
	calSvc := calendar.NewService(calendar.NewMemoryStore())
	fake := NewFakeRemoteClient()
	syncer := NewSyncer(calSvc, fake, WithRemoteCalendarID("primary"))

	start := time.Date(2027, 8, 10, 14, 0, 0, 0, time.UTC)
	ev := calendar.NewEvent("cal-1", "Consulta Inicial", start, start.Add(time.Hour))
	ev.Description = "Primeira avaliação"
	ev.Location = "Sala 2"
	ev.Participants = []calendar.Participant{
		{Name: "Maria", Email: "maria@example.com", Role: "patient", Status: calendar.ParticipantAccepted},
	}

	created, err := calSvc.Create(ctx, ev)
	if err != nil {
		t.Fatalf("Create local event: %v", err)
	}

	// First push creates the remote event and persists ExternalSource + ExternalID.
	pushed, err := syncer.PushEvent(ctx, "cal-1", created.ID)
	if err != nil {
		t.Fatalf("PushEvent (create): %v", err)
	}
	if pushed.ExternalSource != ExternalSource {
		t.Fatalf("ExternalSource = %q, want %q", pushed.ExternalSource, ExternalSource)
	}
	if pushed.ExternalID == "" {
		t.Fatal("expected non-empty ExternalID after PushEvent")
	}
	if pushed.MeetingURL == "" {
		t.Fatal("expected MeetingURL populated from remote create")
	}
	if fake.createCalls != 1 || fake.updateCalls != 0 {
		t.Fatalf("calls = (create:%d, update:%d), want (1, 0)", fake.createCalls, fake.updateCalls)
	}

	// Update local title and push again -> must update remote event, not create a duplicate.
	pushed.Title = "Consulta Inicial (Remarcada)"
	if _, err := calSvc.Update(ctx, pushed); err != nil {
		t.Fatalf("Update local event: %v", err)
	}

	pushed2, err := syncer.PushEvent(ctx, "cal-1", created.ID)
	if err != nil {
		t.Fatalf("PushEvent (update): %v", err)
	}
	if pushed2.ExternalID != pushed.ExternalID {
		t.Fatalf("ExternalID changed from %q to %q", pushed.ExternalID, pushed2.ExternalID)
	}
	if fake.createCalls != 1 || fake.updateCalls != 1 {
		t.Fatalf("calls = (create:%d, update:%d), want (1, 1)", fake.createCalls, fake.updateCalls)
	}
	if fake.Count("primary") != 1 {
		t.Fatalf("remote event count = %d, want 1", fake.Count("primary"))
	}
}

func TestPullRange_CreateAndUpdateWithoutDuplicates(t *testing.T) {
	ctx := tenantCtx(t, "tenant-a")
	calSvc := calendar.NewService(calendar.NewMemoryStore())
	fake := NewFakeRemoteClient()
	syncer := NewSyncer(calSvc, fake)

	base := time.Date(2027, 8, 12, 10, 0, 0, 0, time.UTC)
	fake.Seed("primary", RemoteEvent{
		ID:          "ext_100",
		Title:       "Reunião de Alinhamento",
		Description: "Pauta trimestral",
		Location:    "Online",
		MeetingURL:  "https://meet.google.com/abc-defg-hij",
		StartsAt:    base,
		EndsAt:      base.Add(45 * time.Minute),
		Attendees:   []string{"ana@example.com"},
		Participants: []calendar.Participant{
			{Name: "Ana", Email: "ana@example.com", Role: "attendee", Status: calendar.ParticipantAccepted},
		},
		Status: calendar.EventTentative,
		Busy:   true,
	})

	from := base.Add(-time.Hour)
	to := base.Add(4 * time.Hour)

	// First pull creates the local event.
	rep1, err := syncer.PullRange(ctx, "cal-1", "primary", from, to)
	if err != nil {
		t.Fatalf("PullRange #1: %v", err)
	}
	if rep1.CreatedLocal != 1 || rep1.UpdatedLocal != 0 || len(rep1.Errors) != 0 {
		t.Fatalf("unexpected report #1: %+v", rep1)
	}

	found, err := calSvc.FindByExternalID(ctx, "cal-1", ExternalSource, "ext_100")
	if err != nil {
		t.Fatalf("FindByExternalID: %v", err)
	}
	if found.Title != "Reunião de Alinhamento" || found.Description != "Pauta trimestral" {
		t.Fatalf("unexpected title/description: %+v", found)
	}
	if found.MeetingURL != "https://meet.google.com/abc-defg-hij" {
		t.Fatalf("MeetingURL = %q", found.MeetingURL)
	}
	if found.Status != calendar.EventTentative {
		t.Fatalf("Status = %q, want tentative", found.Status)
	}
	if len(found.Participants) != 1 || found.Participants[0].Email != "ana@example.com" {
		t.Fatalf("unexpected participants: %+v", found.Participants)
	}

	// Modify remote event and pull again -> must update existing local event without duplicating.
	fake.Seed("primary", RemoteEvent{
		ID:          "ext_100",
		Title:       "Reunião de Alinhamento (Confirmada)",
		Description: "Pauta atualizada",
		MeetingURL:  "https://meet.google.com/abc-defg-hij",
		StartsAt:    base,
		EndsAt:      base.Add(time.Hour),
		Status:      calendar.EventConfirmed,
		Busy:        true,
	})

	rep2, err := syncer.PullRange(ctx, "cal-1", "primary", from, to)
	if err != nil {
		t.Fatalf("PullRange #2: %v", err)
	}
	if rep2.CreatedLocal != 0 || rep2.UpdatedLocal != 1 || len(rep2.Errors) != 0 {
		t.Fatalf("unexpected report #2: %+v", rep2)
	}

	occs, err := calSvc.Range(ctx, "cal-1", from, to)
	if err != nil {
		t.Fatalf("Range: %v", err)
	}
	if len(occs) != 1 {
		t.Fatalf("expected 1 local event without duplicates, got %d", len(occs))
	}
	updated, err := calSvc.Get(ctx, found.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if updated.Title != "Reunião de Alinhamento (Confirmada)" || updated.Status != calendar.EventConfirmed {
		t.Fatalf("local event not updated: %+v", updated)
	}
}

func TestSync_Bidirectional(t *testing.T) {
	ctx := tenantCtx(t, "tenant-a")
	calSvc := calendar.NewService(calendar.NewMemoryStore())
	fake := NewFakeRemoteClient()
	syncer := NewSyncer(calSvc, fake)

	day := time.Date(2027, 8, 15, 0, 0, 0, 0, time.UTC)
	from := day
	to := day.Add(24 * time.Hour)

	// 1. Seed one remote-only event.
	fake.Seed("primary", RemoteEvent{
		ID:       "remote_only_1",
		Title:    "Evento Remoto",
		StartsAt: day.Add(9 * time.Hour),
		EndsAt:   day.Add(10 * time.Hour),
		Status:   calendar.EventConfirmed,
		Busy:     true,
	})

	// 2. Create one local-only event.
	localOnly, err := calSvc.Create(ctx, calendar.NewEvent("cal-1", "Evento Local", day.Add(14*time.Hour), day.Add(15*time.Hour)))
	if err != nil {
		t.Fatalf("Create localOnly: %v", err)
	}

	// 3. Run bidirectional Sync.
	rep, err := syncer.Sync(ctx, "cal-1", "primary", from, to)
	if err != nil {
		t.Fatalf("Sync: %v", err)
	}
	if rep.CreatedLocal != 1 || rep.UpdatedLocal != 0 || rep.CreatedRemote != 1 || rep.UpdatedRemote != 0 || len(rep.Errors) != 0 {
		t.Fatalf("unexpected sync report: %+v", rep)
	}

	// Verify localOnly now has ExternalSource and ExternalID.
	reloaded, err := calSvc.Get(ctx, localOnly.ID)
	if err != nil {
		t.Fatalf("Get localOnly: %v", err)
	}
	if reloaded.ExternalSource != ExternalSource || reloaded.ExternalID == "" {
		t.Fatalf("expected external link on localOnly, got source=%q id=%q", reloaded.ExternalSource, reloaded.ExternalID)
	}

	// Verify both calendars now have 2 events.
	if fake.Count("primary") != 2 {
		t.Fatalf("remote count = %d, want 2", fake.Count("primary"))
	}
	occs, err := calSvc.Range(ctx, "cal-1", from, to)
	if err != nil {
		t.Fatalf("Range: %v", err)
	}
	if len(occs) != 2 {
		t.Fatalf("local count = %d, want 2", len(occs))
	}
}

func TestMultiTenantIsolation_FailClosed(t *testing.T) {
	calSvc := calendar.NewService(calendar.NewMemoryStore())
	fake := NewFakeRemoteClient()
	syncer := NewSyncer(calSvc, fake)

	from := time.Date(2027, 8, 20, 0, 0, 0, 0, time.UTC)
	to := from.Add(24 * time.Hour)

	// Without tenant in context, all operations must fail closed with tenant.ErrMissingTenant.
	if _, err := syncer.PushEvent(context.Background(), "cal-1", "evt-1"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("PushEvent without tenant = %v, want ErrMissingTenant", err)
	}
	if _, err := syncer.PullRange(context.Background(), "cal-1", "primary", from, to); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("PullRange without tenant = %v, want ErrMissingTenant", err)
	}
	if _, err := syncer.Sync(context.Background(), "cal-1", "primary", from, to); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("Sync without tenant = %v, want ErrMissingTenant", err)
	}

	// Tenant A creates and pushes an event; Tenant B must not be able to push or see it.
	ctxA := tenantCtx(t, "tenant-a")
	ctxB := tenantCtx(t, "tenant-b")

	evA, err := calSvc.Create(ctxA, calendar.NewEvent("cal-1", "Secreto A", from.Add(time.Hour), from.Add(2*time.Hour)))
	if err != nil {
		t.Fatalf("Create A: %v", err)
	}
	if _, err := syncer.PushEvent(ctxB, "cal-1", evA.ID); !errors.Is(err, calendar.ErrNotFound) {
		t.Fatalf("Tenant B PushEvent of Tenant A event = %v, want calendar.ErrNotFound", err)
	}
}

func TestSyncer_ConcurrentRace(t *testing.T) {
	calSvc := calendar.NewService(calendar.NewMemoryStore())
	fake := NewFakeRemoteClient()
	syncer := NewSyncer(calSvc, fake)

	day := time.Date(2027, 9, 1, 0, 0, 0, 0, time.UTC)
	from := day
	to := day.Add(24 * time.Hour)

	const workers = 8
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := range workers {
		go func(idx int) {
			defer wg.Done()
			ctx := tenantCtx(t, fmt.Sprintf("tenant-%d", idx))
			ev := calendar.NewEvent("cal-1", fmt.Sprintf("Evento %d", idx), day.Add(time.Duration(idx+1)*time.Hour), day.Add(time.Duration(idx+2)*time.Hour))
			created, err := calSvc.Create(ctx, ev)
			if err != nil {
				t.Errorf("Create(%d): %v", idx, err)
				return
			}
			if _, err := syncer.PushEvent(ctx, "cal-1", created.ID); err != nil {
				t.Errorf("PushEvent(%d): %v", idx, err)
				return
			}
			if _, err := syncer.PullRange(ctx, "cal-1", "primary", from, to); err != nil {
				t.Errorf("PullRange(%d): %v", idx, err)
				return
			}
		}(i)
	}
	wg.Wait()
}

type fakeComposioExecutor struct {
	lastCreate gcal.CreateEventParams
	lastUpdate gcal.UpdateEventParams
	lastDelete gcal.DeleteEventParams
	listPages  int
}

func (f *fakeComposioExecutor) CreateEvent(_ context.Context, in gcal.CreateEventParams) (gcal.ToolResult, error) {
	f.lastCreate = in
	raw := json.RawMessage(`{
		"response_data": {
			"id": "gcal_created_1",
			"summary": "Demo Comercial",
			"description": "Apresentação do produto",
			"hangoutLink": "https://meet.google.com/xyz-1234-abc",
			"status": "confirmed",
			"start": {"dateTime": "2027-08-25T15:00:00Z"},
			"end": {"dateTime": "2027-08-25T16:00:00Z"}
		}
	}`)
	return gcal.ToolResult{LogID: "log_1", Data: raw}, nil
}

func (f *fakeComposioExecutor) UpdateEvent(_ context.Context, in gcal.UpdateEventParams) (gcal.ToolResult, error) {
	f.lastUpdate = in
	raw := json.RawMessage(`{
		"id": "gcal_created_1",
		"summary": "Demo Comercial Atualizada",
		"status": "confirmed",
		"start": {"dateTime": "2027-08-25T15:00:00Z"},
		"end": {"dateTime": "2027-08-25T16:00:00Z"}
	}`)
	return gcal.ToolResult{LogID: "log_2", Data: raw}, nil
}

func (f *fakeComposioExecutor) DeleteEvent(_ context.Context, in gcal.DeleteEventParams) (gcal.ToolResult, error) {
	f.lastDelete = in
	return gcal.ToolResult{LogID: "log_3", Data: json.RawMessage(`{}`)}, nil
}

func (f *fakeComposioExecutor) ListEvents(_ context.Context, in gcal.ListEventsParams) (gcal.ToolResult, error) {
	f.listPages++
	if in.PageToken == "" {
		raw := json.RawMessage(`{
			"nextPageToken": "page_2",
			"items": [
				{
					"id": "gcal_ev_1",
					"summary": "Daily",
					"description": "Alinhamento rápido",
					"location": "Meet",
					"status": "confirmed",
					"transparency": "opaque",
					"conferenceData": {
						"entryPoints": [{"entryPointType": "video", "uri": "https://meet.google.com/daily-room"}]
					},
					"start": {"dateTime": "2027-08-25T10:00:00Z"},
					"end": {"dateTime": "2027-08-25T10:30:00Z"},
					"attendees": [
						{"email": "joao@example.com", "displayName": "João", "responseStatus": "accepted", "organizer": true},
						{"email": "bia@example.com", "displayName": "Bia", "responseStatus": "declined"}
					]
				}
			]
		}`)
		return gcal.ToolResult{LogID: "log_4", Data: raw}, nil
	}
	raw := json.RawMessage(`{
		"items": [
			{
				"id": "gcal_ev_2",
				"summary": "Feriado",
				"status": "tentative",
				"transparency": "transparent",
				"start": {"date": "2027-08-26"},
				"end": {"date": "2027-08-27"}
			}
		]
	}`)
	return gcal.ToolResult{LogID: "log_5", Data: raw}, nil
}

func TestComposioAdapter_MappingAndPagination(t *testing.T) {
	if _, err := NewComposioAdapter(nil); !errors.Is(err, ErrInvalidClient) {
		t.Fatalf("NewComposioAdapter(nil) = %v, want ErrInvalidClient", err)
	}

	exec := &fakeComposioExecutor{}
	adapter := newComposioAdapter(exec,
		WithAdapterTimezone("UTC"),
		WithCreateMeetingRoom(true),
		WithSendUpdates("all"),
	)

	ctx := context.Background()
	start := time.Date(2027, 8, 25, 15, 0, 0, 0, time.UTC)

	created, err := adapter.CreateEvent(ctx, "primary", RemoteEvent{
		Title:       "Demo Comercial",
		Description: "Apresentação do produto",
		StartsAt:    start,
		EndsAt:      start.Add(time.Hour),
		Attendees:   []string{"cliente@example.com"},
		Busy:        true,
	})
	if err != nil {
		t.Fatalf("CreateEvent: %v", err)
	}
	if created.ID != "gcal_created_1" || created.MeetingURL != "https://meet.google.com/xyz-1234-abc" {
		t.Fatalf("unexpected created event: %+v", created)
	}
	if exec.lastCreate.SendUpdates != "all" || exec.lastCreate.Transparency != "opaque" {
		t.Fatalf("unexpected create params: %+v", exec.lastCreate)
	}

	updated, err := adapter.UpdateEvent(ctx, "primary", RemoteEvent{
		ID:       created.ID,
		Title:    "Demo Comercial Atualizada",
		StartsAt: start,
		EndsAt:   start.Add(time.Hour),
		Busy:     true,
	})
	if err != nil {
		t.Fatalf("UpdateEvent: %v", err)
	}
	if updated.Title != "Demo Comercial Atualizada" || exec.lastUpdate.EventID != "gcal_created_1" {
		t.Fatalf("unexpected update result/params: %+v / %+v", updated, exec.lastUpdate)
	}

	if err := adapter.DeleteEvent(ctx, "primary", created.ID); err != nil {
		t.Fatalf("DeleteEvent: %v", err)
	}
	if exec.lastDelete.EventID != "gcal_created_1" {
		t.Fatalf("unexpected delete params: %+v", exec.lastDelete)
	}

	listed, err := adapter.ListEvents(ctx, "primary", start.Add(-12*time.Hour), start.Add(48*time.Hour))
	if err != nil {
		t.Fatalf("ListEvents: %v", err)
	}
	if exec.listPages != 2 || len(listed) != 2 {
		t.Fatalf("expected 2 pages and 2 events, got pages=%d len=%d", exec.listPages, len(listed))
	}
	if listed[0].MeetingURL != "https://meet.google.com/daily-room" || len(listed[0].Participants) != 2 {
		t.Fatalf("unexpected first listed event: %+v", listed[0])
	}
	if listed[0].Participants[0].Role != "organizer" || listed[0].Participants[1].Status != calendar.ParticipantDeclined {
		t.Fatalf("unexpected participant mapping: %+v", listed[0].Participants)
	}
	if !listed[1].AllDay || listed[1].Busy || listed[1].Status != calendar.EventTentative {
		t.Fatalf("unexpected all-day event mapping: %+v", listed[1])
	}
}
