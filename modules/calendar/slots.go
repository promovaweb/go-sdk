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

	// 1. Collect candidate free windows from WorkingHours.
	freeIntervals := workingHoursIntervals(cal.WorkingHours, from, to, loc)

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

func workingHoursIntervals(wh map[time.Weekday][]TimeWindow, from, to time.Time, loc *time.Location) []timeInterval {
	if len(wh) == 0 {
		return nil
	}
	fromLoc := from.In(loc)
	toLoc := to.In(loc)

	day := time.Date(fromLoc.Year(), fromLoc.Month(), fromLoc.Day(), 0, 0, 0, 0, loc)
	lastDay := time.Date(toLoc.Year(), toLoc.Month(), toLoc.Day(), 0, 0, 0, 0, loc)

	var out []timeInterval
	for !day.After(lastDay) {
		windows := wh[day.Weekday()]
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
