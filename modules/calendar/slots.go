package calendar

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/promovaweb/go-sdk/core/tenant"
)

type timeInterval struct {
	start time.Time
	end   time.Time
}

// AvailableSlots calculates bookable slots of slotDuration within [from, to) for calendarID.
// If slotDuration <= 0, the calendar's DefaultSlotMinutes is used.
// It respects the calendar's WorkingHours (in its configured Timezone), BlockFree overrides,
// BlockBusy overrides, existing Busy events (including recurrences, excluding cancelled events),
// and the calendar's BufferBefore / BufferAfter durations.
func (s *Service) AvailableSlots(
	ctx context.Context,
	calendarID string,
	from, to time.Time,
	slotDuration time.Duration,
) ([]Slot, error) {
	tenantID, ok := tenant.FromContext(ctx)
	if !ok {
		return nil, tenant.ErrMissingTenant
	}
	if strings.TrimSpace(calendarID) == "" {
		return nil, ErrInvalidCalendar
	}
	if from.IsZero() || to.IsZero() || !to.After(from) {
		return nil, ErrInvalidTimeRange
	}

	cal, err := s.GetCalendar(ctx, calendarID)
	if err != nil {
		return nil, err
	}

	if slotDuration <= 0 {
		slotDuration = time.Duration(cal.DefaultSlotMinutes) * time.Minute
	}
	if slotDuration <= 0 {
		return nil, ErrInvalidTimeRange
	}

	loc := time.UTC
	if cal.Timezone != "" {
		loc, err = time.LoadLocation(cal.Timezone)
		if err != nil {
			return nil, ErrInvalidCalendar
		}
	}

	// 1. Collect candidate free windows from WorkingHours (with DateOverrides applied).
	overridesMap, err := s.loadDateOverridesMap(ctx, tenantID, calendarID)
	if err != nil {
		return nil, err
	}
	freeIntervals := workingHoursIntervalsWithOverrides(cal.WorkingHours, overridesMap, from, to, loc)

	// 2. Collect availability blocks (BlockFree adds availability, BlockBusy removes it).
	var busyIntervals []timeInterval
	if bs, ok := s.store.(BlockStore); ok {
		blocks, err := bs.ListBlocks(ctx, tenantID, calendarID)
		if err != nil {
			return nil, err
		}
		for _, b := range blocks {
			if !overlaps(b.Start, b.End, from, to) {
				continue
			}
			clamped := clampInterval(timeInterval{start: b.Start, end: b.End}, from, to)
			if !clamped.end.After(clamped.start) {
				continue
			}
			switch b.Kind {
			case BlockFree:
				freeIntervals = append(freeIntervals, clamped)
			case BlockBusy:
				busyIntervals = append(busyIntervals, clamped)
			}
		}
	}

	freeIntervals = mergeIntervals(freeIntervals)
	if len(freeIntervals) == 0 {
		return nil, nil
	}

	// 3. Collect busy intervals from existing Busy events (including recurrences) with buffers.
	events, err := s.store.ListByCalendar(ctx, tenantID, calendarID)
	if err != nil {
		return nil, err
	}
	expandFrom := from.Add(-cal.BufferAfter)
	expandTo := to.Add(cal.BufferBefore)
	for _, ev := range events {
		if !ev.Busy || ev.Status == EventCancelled {
			continue
		}
		occs := expandEvent(ev, expandFrom, expandTo)
		for _, occ := range occs {
			bStart := occ.StartsAt.Add(-cal.BufferBefore)
			bEnd := occ.EndsAt.Add(cal.BufferAfter)
			if overlaps(bStart, bEnd, from, to) {
				busyIntervals = append(busyIntervals, clampInterval(timeInterval{start: bStart, end: bEnd}, from, to))
			}
		}
	}

	// 3b. Collect busy intervals from active (non-expired, non-confirmed) SlotHolds.
	if hs, ok := s.store.(HoldStore); ok {
		holds, err := hs.ListHoldsByCalendar(ctx, tenantID, calendarID)
		if err != nil {
			return nil, err
		}
		now := s.now()
		for _, h := range holds {
			if !isHoldActive(h, now) {
				continue
			}
			if overlaps(h.StartsAt, h.EndsAt, from, to) {
				busyIntervals = append(busyIntervals, clampInterval(timeInterval{start: h.StartsAt, end: h.EndsAt}, from, to))
			}
		}
	}

	busyIntervals = mergeIntervals(busyIntervals)

	// 4. Subtract busy intervals from free intervals.
	openIntervals := subtractIntervals(freeIntervals, busyIntervals)

	// 5. Slice open intervals into slots of slotDuration.
	var slots []Slot
	for _, iv := range openIntervals {
		for cursor := iv.start; !cursor.Add(slotDuration).After(iv.end); cursor = cursor.Add(slotDuration) {
			slots = append(slots, Slot{
				Start: cursor.In(loc),
				End:   cursor.Add(slotDuration).In(loc),
			})
		}
	}
	return slots, nil
}

func (s *Service) loadDateOverridesMap(ctx context.Context, tenantID, calendarID string) (map[string]DateOverride, error) {
	dos, ok := s.store.(DateOverrideStore)
	if !ok {
		return nil, nil
	}
	list, err := dos.ListDateOverrides(ctx, tenantID, calendarID)
	if err != nil {
		return nil, err
	}
	if len(list) == 0 {
		return nil, nil
	}
	m := make(map[string]DateOverride, len(list))
	for _, o := range list {
		m[o.Date] = o
	}
	return m, nil
}

func isHoldActive(h SlotHold, now time.Time) bool {
	return h.ConfirmedEventID == "" && now.Before(h.ExpiresAt)
}

func workingHoursIntervalsWithOverrides(
	wh map[time.Weekday][]TimeWindow,
	overrides map[string]DateOverride,
	from, to time.Time,
	loc *time.Location,
) []timeInterval {
	if len(wh) == 0 && len(overrides) == 0 {
		return nil
	}
	fromLoc := from.In(loc)
	toLoc := to.In(loc)

	day := time.Date(fromLoc.Year(), fromLoc.Month(), fromLoc.Day(), 0, 0, 0, 0, loc)
	lastDay := time.Date(toLoc.Year(), toLoc.Month(), toLoc.Day(), 0, 0, 0, 0, loc)

	var out []timeInterval
	for !day.After(lastDay) {
		dateKey := day.Format("2006-01-02")
		var windows []TimeWindow
		if ov, hasOv := overrides[dateKey]; hasOv {
			if ov.Closed {
				day = day.AddDate(0, 0, 1)
				continue
			}
			windows = ov.Windows
		} else {
			windows = wh[day.Weekday()]
		}
		for _, w := range windows {
			startMin, err1 := parseHHMM(w.Start, false)
			endMin, err2 := parseHHMM(w.End, true)
			if err1 != nil || err2 != nil || endMin <= startMin {
				continue
			}
			wStart := time.Date(day.Year(), day.Month(), day.Day(), startMin/60, startMin%60, 0, 0, loc)
			wEnd := time.Date(day.Year(), day.Month(), day.Day(), endMin/60, endMin%60, 0, 0, loc)
			clamped := clampInterval(timeInterval{start: wStart, end: wEnd}, from, to)
			if clamped.end.After(clamped.start) {
				out = append(out, clamped)
			}
		}
		day = day.AddDate(0, 0, 1)
	}
	return out
}

// AvailableSlotsForEventType calculates bookable slots for an EventType within [from, to),
// respecting MinNotice, MaxAdvanceDays, MaxBookingsPerDay, MaxBookingsPerWeek, MaxSeats
// (remaining seats), SlotInterval, BufferBefore/BufferAfter, DateOverrides, active SlotHolds,
// availability blocks, and ExcludedDates on recurring events.
func (s *Service) AvailableSlotsForEventType(
	ctx context.Context,
	eventTypeID string,
	from, to time.Time,
) ([]Slot, error) {
	tenantID, ok := tenant.FromContext(ctx)
	if !ok {
		return nil, tenant.ErrMissingTenant
	}
	if strings.TrimSpace(eventTypeID) == "" {
		return nil, ErrInvalidEventType
	}
	if from.IsZero() || to.IsZero() || !to.After(from) {
		return nil, ErrInvalidTimeRange
	}

	et, err := s.GetEventType(ctx, eventTypeID)
	if err != nil {
		return nil, err
	}
	if !et.Active {
		return nil, ErrEventTypeInactive
	}

	cal, err := s.GetCalendar(ctx, et.CalendarID)
	if err != nil {
		return nil, err
	}

	loc := time.UTC
	if cal.Timezone != "" {
		loc, err = time.LoadLocation(cal.Timezone)
		if err != nil {
			return nil, ErrInvalidCalendar
		}
	}

	duration := et.Duration
	step := et.SlotInterval
	if step <= 0 {
		step = duration
	}
	bufBefore := cal.BufferBefore
	if et.BufferBefore > 0 {
		bufBefore = et.BufferBefore
	}
	bufAfter := cal.BufferAfter
	if et.BufferAfter > 0 {
		bufAfter = et.BufferAfter
	}
	maxSeats := et.MaxSeats
	if maxSeats <= 0 {
		maxSeats = 1
	}

	now := s.now()
	earliestStart := now.Add(et.MinNotice)
	var latestStart time.Time
	if et.MaxAdvanceDays > 0 {
		latestStart = now.Add(time.Duration(et.MaxAdvanceDays) * 24 * time.Hour)
	}

	// 1. Free windows from WorkingHours + DateOverrides.
	overridesMap, err := s.loadDateOverridesMap(ctx, tenantID, cal.ID)
	if err != nil {
		return nil, err
	}
	freeIntervals := workingHoursIntervalsWithOverrides(cal.WorkingHours, overridesMap, from, to, loc)

	// 2. Availability blocks (BlockFree / BlockBusy).
	var hardBusy []timeInterval
	if bs, ok := s.store.(BlockStore); ok {
		blocks, err := bs.ListBlocks(ctx, tenantID, cal.ID)
		if err != nil {
			return nil, err
		}
		for _, b := range blocks {
			if !overlaps(b.Start, b.End, from, to) {
				continue
			}
			clamped := clampInterval(timeInterval{start: b.Start, end: b.End}, from, to)
			if !clamped.end.After(clamped.start) {
				continue
			}
			switch b.Kind {
			case BlockFree:
				freeIntervals = append(freeIntervals, clamped)
			case BlockBusy:
				hardBusy = append(hardBusy, clamped)
			}
		}
	}

	freeIntervals = mergeIntervals(freeIntervals)
	if len(freeIntervals) == 0 {
		return nil, nil
	}

	// 3. Load events and active holds for this calendar.
	events, err := s.store.ListByCalendar(ctx, tenantID, cal.ID)
	if err != nil {
		return nil, err
	}
	var activeHolds []SlotHold
	if hs, ok := s.store.(HoldStore); ok {
		holds, err := hs.ListHoldsByCalendar(ctx, tenantID, cal.ID)
		if err != nil {
			return nil, err
		}
		for _, h := range holds {
			if isHoldActive(h, now) {
				activeHolds = append(activeHolds, h)
			}
		}
	}

	// Separate same-EventType bookings (for MaxSeats > 1 and daily/weekly caps)
	// from hard-blocking events.
	expandFrom := from.Add(-bufAfter)
	expandTo := to.Add(bufBefore)

	var sameTypeOccs []timeInterval
	dayCounts := make(map[string]int)
	weekCounts := make(map[string]int)

	for _, ev := range events {
		if !ev.Busy || ev.Status == EventCancelled {
			continue
		}
		if ev.EventTypeID == et.ID {
			evDay := ev.StartsAt.In(loc).Format("2006-01-02")
			dayCounts[evDay]++
			y, w := ev.StartsAt.In(loc).ISOWeek()
			weekCounts[isoWeekKey(y, w)]++
		}

		occs := expandEvent(ev, expandFrom, expandTo)
		for _, occ := range occs {
			if maxSeats > 1 && ev.EventTypeID == et.ID {
				sameTypeOccs = append(sameTypeOccs, timeInterval{start: occ.StartsAt, end: occ.EndsAt})
			} else {
				bStart := occ.StartsAt.Add(-bufBefore)
				bEnd := occ.EndsAt.Add(bufAfter)
				if overlaps(bStart, bEnd, from, to) {
					hardBusy = append(hardBusy, clampInterval(timeInterval{start: bStart, end: bEnd}, from, to))
				}
			}
		}
	}

	for _, h := range activeHolds {
		if h.EventTypeID == et.ID {
			hDay := h.StartsAt.In(loc).Format("2006-01-02")
			dayCounts[hDay]++
			y, w := h.StartsAt.In(loc).ISOWeek()
			weekCounts[isoWeekKey(y, w)]++
		}
		if maxSeats > 1 && h.EventTypeID == et.ID {
			sameTypeOccs = append(sameTypeOccs, timeInterval{start: h.StartsAt, end: h.EndsAt})
		} else if overlaps(h.StartsAt, h.EndsAt, from, to) {
			hardBusy = append(hardBusy, clampInterval(timeInterval{start: h.StartsAt, end: h.EndsAt}, from, to))
		}
	}

	hardBusy = mergeIntervals(hardBusy)
	openIntervals := subtractIntervals(freeIntervals, hardBusy)

	var slots []Slot
	for _, iv := range openIntervals {
		for cursor := iv.start; !cursor.Add(duration).After(iv.end); cursor = cursor.Add(step) {
			slotStart := cursor.In(loc)
			slotEnd := cursor.Add(duration).In(loc)

			if slotStart.Before(earliestStart) {
				continue
			}
			if !latestStart.IsZero() && slotStart.After(latestStart) {
				continue
			}

			if et.MaxBookingsPerDay > 0 {
				if dayCounts[slotStart.Format("2006-01-02")] >= et.MaxBookingsPerDay {
					continue
				}
			}
			if et.MaxBookingsPerWeek > 0 {
				y, w := slotStart.ISOWeek()
				if weekCounts[isoWeekKey(y, w)] >= et.MaxBookingsPerWeek {
					continue
				}
			}

			remaining := maxSeats
			if maxSeats > 1 {
				used := 0
				for _, occ := range sameTypeOccs {
					if overlaps(occ.start, occ.end, slotStart, slotEnd) {
						used++
					}
				}
				remaining = maxSeats - used
				if remaining <= 0 {
					continue
				}
			}

			slots = append(slots, Slot{
				Start:          slotStart,
				End:            slotEnd,
				RemainingSeats: remaining,
			})
		}
	}
	return slots, nil
}

func isoWeekKey(year, week int) string {
	return time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC).Format("2006") + "-W" + string(rune('0'+week/10)) + string(rune('0'+week%10))
}

func clampInterval(iv timeInterval, from, to time.Time) timeInterval {
	if iv.start.Before(from) {
		iv.start = from
	}
	if iv.end.After(to) {
		iv.end = to
	}
	return iv
}

func mergeIntervals(ivs []timeInterval) []timeInterval {
	if len(ivs) == 0 {
		return nil
	}
	sort.Slice(ivs, func(i, j int) bool {
		if !ivs[i].start.Equal(ivs[j].start) {
			return ivs[i].start.Before(ivs[j].start)
		}
		return ivs[i].end.Before(ivs[j].end)
	})
	merged := make([]timeInterval, 0, len(ivs))
	cur := ivs[0]
	for _, next := range ivs[1:] {
		if !next.start.After(cur.end) {
			if next.end.After(cur.end) {
				cur.end = next.end
			}
		} else {
			merged = append(merged, cur)
			cur = next
		}
	}
	merged = append(merged, cur)
	return merged
}

func subtractIntervals(free, busy []timeInterval) []timeInterval {
	if len(busy) == 0 {
		return free
	}
	var out []timeInterval
	for _, f := range free {
		curStart := f.start
		for _, b := range busy {
			if !b.end.After(curStart) {
				continue
			}
			if !b.start.Before(f.end) {
				break
			}
			if b.start.After(curStart) {
				out = append(out, timeInterval{start: curStart, end: b.start})
			}
			if b.end.After(curStart) {
				curStart = b.end
			}
			if !curStart.Before(f.end) {
				break
			}
		}
		if curStart.Before(f.end) {
			out = append(out, timeInterval{start: curStart, end: f.end})
		}
	}
	return out
}
