package google

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/calendar"
)

// SyncOption configures a Syncer instance.
type SyncOption func(*Syncer)

// WithRemoteCalendarID sets the default remote Google Calendar identifier used
// by PushEvent and when remoteCalendarID is empty (default "primary").
func WithRemoteCalendarID(remoteCalendarID string) SyncOption {
	return func(s *Syncer) {
		if strings.TrimSpace(remoteCalendarID) != "" {
			s.remoteCalendarID = strings.TrimSpace(remoteCalendarID)
		}
	}
}

// WithSource overrides the ExternalSource tag written on synchronized events
// (default "google").
func WithSource(source string) SyncOption {
	return func(s *Syncer) {
		if strings.TrimSpace(source) != "" {
			s.source = strings.TrimSpace(source)
		}
	}
}

// SyncReport summarizes the outcome of a PullRange or bidirectional Sync run.
type SyncReport struct {
	CreatedLocal  int
	UpdatedLocal  int
	CreatedRemote int
	UpdatedRemote int
	Errors        []error
}

// Syncer synchronizes events between a multi-tenant modules/calendar Service
// and Google Calendar via a RemoteClient. All operations are fail-closed on
// tenant context.
type Syncer struct {
	calSvc           *calendar.Service
	remote           RemoteClient
	remoteCalendarID string
	source           string
}

// NewSyncer creates a new Syncer coordinating calSvc and remote.
func NewSyncer(calSvc *calendar.Service, remote RemoteClient, opts ...SyncOption) *Syncer {
	s := &Syncer{
		calSvc:           calSvc,
		remote:           remote,
		remoteCalendarID: DefaultRemoteCalendarID,
		source:           ExternalSource,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	return s
}

// PushEvent pushes a single local event to Google Calendar. If the event does
// not yet have an ExternalID for this source, it creates a new remote event;
// otherwise it updates the existing remote event idempotently. After pushing,
// ExternalSource and ExternalID are persisted on the local event.
func (s *Syncer) PushEvent(ctx context.Context, calendarID, eventID string) (calendar.Event, error) {
	return s.PushEventTo(ctx, calendarID, s.remoteCalendarID, eventID)
}

// PushEventTo pushes a single local event to the specified remoteCalendarID.
func (s *Syncer) PushEventTo(ctx context.Context, calendarID, remoteCalendarID, eventID string) (calendar.Event, error) {
	if _, ok := tenant.FromContext(ctx); !ok {
		return calendar.Event{}, tenant.ErrMissingTenant
	}
	if s == nil || s.calSvc == nil || s.remote == nil {
		return calendar.Event{}, ErrInvalidSyncer
	}
	if strings.TrimSpace(calendarID) == "" {
		return calendar.Event{}, ErrInvalidCalendarID
	}
	if strings.TrimSpace(eventID) == "" {
		return calendar.Event{}, ErrInvalidEventID
	}

	ev, err := s.calSvc.Get(ctx, eventID)
	if err != nil {
		return calendar.Event{}, err
	}
	if ev.CalendarID != calendarID {
		return calendar.Event{}, calendar.ErrNotFound
	}

	remoteCalID := normalizeRemoteCalendarID(remoteCalendarID)
	if remoteCalendarID == "" {
		remoteCalID = s.remoteCalendarID
	}

	updated, _, err := s.pushLoadedEvent(ctx, remoteCalID, ev)
	return updated, err
}

// PullRange imports or updates Google Calendar events overlapping [from, to)
// into calendarID. Idempotency is guaranteed via FindByExternalID using
// ExternalSource ("google") and the remote event ID.
func (s *Syncer) PullRange(ctx context.Context, calendarID, remoteCalendarID string, from, to time.Time) (SyncReport, error) {
	report, _, err := s.pullRangeWithIDs(ctx, calendarID, remoteCalendarID, from, to)
	return report, err
}

// Sync performs bidirectional synchronization for [from, to):
//  1. Pulls remote events into calendarID (creating or updating local events).
//  2. Pushes local events in [from, to) that were not just pulled in step 1
//     (creating new remote events or updating existing ones).
func (s *Syncer) Sync(ctx context.Context, calendarID, remoteCalendarID string, from, to time.Time) (SyncReport, error) {
	report, pulledLocalIDs, err := s.pullRangeWithIDs(ctx, calendarID, remoteCalendarID, from, to)
	if err != nil {
		return report, err
	}

	remoteCalID := remoteCalendarID
	if strings.TrimSpace(remoteCalID) == "" {
		remoteCalID = s.remoteCalendarID
	}

	occurrences, err := s.calSvc.Range(ctx, calendarID, from, to)
	if err != nil {
		return report, err
	}

	seenEvents := make(map[string]struct{}, len(occurrences))
	for _, occ := range occurrences {
		if _, dup := seenEvents[occ.EventID]; dup {
			continue
		}
		seenEvents[occ.EventID] = struct{}{}

		if _, justPulled := pulledLocalIDs[occ.EventID]; justPulled {
			continue
		}

		ev, err := s.calSvc.Get(ctx, occ.EventID)
		if err != nil {
			report.Errors = append(report.Errors, fmt.Errorf("load local event %q: %w", occ.EventID, err))
			continue
		}

		_, created, err := s.pushLoadedEvent(ctx, remoteCalID, ev)
		if err != nil {
			report.Errors = append(report.Errors, fmt.Errorf("push local event %q: %w", ev.ID, err))
			continue
		}
		if created {
			report.CreatedRemote++
		} else {
			report.UpdatedRemote++
		}
	}

	return report, nil
}

func (s *Syncer) pullRangeWithIDs(ctx context.Context, calendarID, remoteCalendarID string, from, to time.Time) (SyncReport, map[string]struct{}, error) {
	var report SyncReport
	if _, ok := tenant.FromContext(ctx); !ok {
		return report, nil, tenant.ErrMissingTenant
	}
	if s == nil || s.calSvc == nil || s.remote == nil {
		return report, nil, ErrInvalidSyncer
	}
	if strings.TrimSpace(calendarID) == "" {
		return report, nil, ErrInvalidCalendarID
	}
	if from.IsZero() || to.IsZero() || !to.After(from) {
		return report, nil, ErrInvalidTimeRange
	}

	remoteCalID := remoteCalendarID
	if strings.TrimSpace(remoteCalID) == "" {
		remoteCalID = s.remoteCalendarID
	}

	remoteEvents, err := s.remote.ListEvents(ctx, remoteCalID, from, to)
	if err != nil {
		return report, nil, err
	}

	pulledLocalIDs := make(map[string]struct{}, len(remoteEvents))
	for _, rev := range remoteEvents {
		if strings.TrimSpace(rev.ID) == "" {
			report.Errors = append(report.Errors, errors.New("google sync: skipped remote event without id"))
			continue
		}
		if rev.StartsAt.IsZero() || rev.EndsAt.IsZero() || !rev.EndsAt.After(rev.StartsAt) {
			report.Errors = append(report.Errors, fmt.Errorf("google sync: remote event %q has invalid time range", rev.ID))
			continue
		}

		existing, err := s.calSvc.FindByExternalID(ctx, calendarID, s.source, rev.ID)
		if err != nil && !errors.Is(err, calendar.ErrNotFound) {
			report.Errors = append(report.Errors, fmt.Errorf("google sync: lookup remote event %q: %w", rev.ID, err))
			continue
		}

		if errors.Is(err, calendar.ErrNotFound) {
			localEv := remoteToLocalEvent(calendarID, s.source, rev)
			created, createErr := s.calSvc.Create(ctx, localEv)
			if createErr != nil {
				report.Errors = append(report.Errors, fmt.Errorf("google sync: create local event for %q: %w", rev.ID, createErr))
				continue
			}
			pulledLocalIDs[created.ID] = struct{}{}
			report.CreatedLocal++
			continue
		}

		merged := mergeRemoteIntoLocal(*existing, s.source, rev)
		updated, updateErr := s.calSvc.Update(ctx, merged)
		if updateErr != nil {
			report.Errors = append(report.Errors, fmt.Errorf("google sync: update local event %q: %w", existing.ID, updateErr))
			continue
		}
		pulledLocalIDs[updated.ID] = struct{}{}
		report.UpdatedLocal++
	}

	return report, pulledLocalIDs, nil
}

func (s *Syncer) pushLoadedEvent(ctx context.Context, remoteCalendarID string, ev calendar.Event) (calendar.Event, bool, error) {
	remoteEv := localToRemoteEvent(ev)

	var res RemoteEvent
	var err error
	created := false

	if ev.ExternalSource == s.source && strings.TrimSpace(ev.ExternalID) != "" {
		remoteEv.ID = ev.ExternalID
		res, err = s.remote.UpdateEvent(ctx, remoteCalendarID, remoteEv)
	} else {
		created = true
		res, err = s.remote.CreateEvent(ctx, remoteCalendarID, remoteEv)
	}
	if err != nil {
		return calendar.Event{}, false, err
	}

	ev.ExternalSource = s.source
	if strings.TrimSpace(res.ID) != "" {
		ev.ExternalID = res.ID
	}
	if strings.TrimSpace(res.MeetingURL) != "" && strings.TrimSpace(ev.MeetingURL) == "" {
		ev.MeetingURL = res.MeetingURL
	}

	saved, err := s.calSvc.Update(ctx, ev)
	if err != nil {
		return calendar.Event{}, created, err
	}
	return saved, created, nil
}

func localToRemoteEvent(ev calendar.Event) RemoteEvent {
	status := ev.Status
	if status == "" {
		status = calendar.EventConfirmed
	}
	return RemoteEvent{
		ID:           ev.ExternalID,
		Title:        ev.Title,
		Description:  ev.Description,
		Location:     ev.Location,
		MeetingURL:   ev.MeetingURL,
		StartsAt:     ev.StartsAt,
		EndsAt:       ev.EndsAt,
		AllDay:       ev.AllDay,
		Attendees:    slices.Clone(ev.Attendees),
		Participants: slices.Clone(ev.Participants),
		Status:       status,
		Busy:         ev.Busy,
	}
}

func remoteToLocalEvent(calendarID, source string, rev RemoteEvent) calendar.Event {
	title := strings.TrimSpace(rev.Title)
	if title == "" {
		title = "(Sem título)"
	}
	status := rev.Status
	if status == "" || !status.IsValid() {
		status = calendar.EventConfirmed
	}
	ev := calendar.NewEvent(calendarID, title, rev.StartsAt, rev.EndsAt)
	ev.Description = rev.Description
	ev.Location = rev.Location
	ev.MeetingURL = rev.MeetingURL
	ev.AllDay = rev.AllDay
	ev.Attendees = slices.Clone(rev.Attendees)
	ev.Participants = slices.Clone(rev.Participants)
	ev.Status = status
	ev.Busy = rev.Busy
	ev.ExternalSource = source
	ev.ExternalID = rev.ID
	return ev
}

func mergeRemoteIntoLocal(local calendar.Event, source string, rev RemoteEvent) calendar.Event {
	ev := local.Clone()
	if title := strings.TrimSpace(rev.Title); title != "" {
		ev.Title = title
	}
	ev.Description = rev.Description
	ev.Location = rev.Location
	ev.MeetingURL = rev.MeetingURL
	ev.StartsAt = rev.StartsAt
	ev.EndsAt = rev.EndsAt
	ev.AllDay = rev.AllDay
	ev.Attendees = slices.Clone(rev.Attendees)
	ev.Participants = slices.Clone(rev.Participants)
	if rev.Status != "" && rev.Status.IsValid() {
		ev.Status = rev.Status
	}
	ev.Busy = rev.Busy
	ev.ExternalSource = source
	ev.ExternalID = rev.ID
	return ev
}
