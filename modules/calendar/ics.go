package calendar

import (
	"fmt"
	"strings"
	"time"
)

const (
	icsUTCLayout  = "20060102T150405Z"
	icsDateLayout = "20060102"
)

// ExportEventICS exports a single Event as an RFC 5545 iCalendar (.ics) document.
func ExportEventICS(ev Event) string {
	var b strings.Builder
	b.WriteString("BEGIN:VCALENDAR\r\n")
	b.WriteString("VERSION:2.0\r\n")
	b.WriteString("PRODID:-//Promovaweb//go-sdk calendar//EN\r\n")
	b.WriteString("CALSCALE:GREGORIAN\r\n")
	writeVEvent(&b, ev)
	b.WriteString("END:VCALENDAR\r\n")
	return b.String()
}

// ExportCalendarICS exports a Calendar and its Events as an RFC 5545 iCalendar (.ics) document.
func ExportCalendarICS(cal Calendar, events []Event) string {
	var b strings.Builder
	b.WriteString("BEGIN:VCALENDAR\r\n")
	b.WriteString("VERSION:2.0\r\n")
	b.WriteString("PRODID:-//Promovaweb//go-sdk calendar//EN\r\n")
	b.WriteString("CALSCALE:GREGORIAN\r\n")
	if strings.TrimSpace(cal.Name) != "" {
		b.WriteString("X-WR-CALNAME:" + escapeICSText(cal.Name) + "\r\n")
	}
	if strings.TrimSpace(cal.Timezone) != "" {
		b.WriteString("X-WR-TIMEZONE:" + escapeICSText(cal.Timezone) + "\r\n")
	}
	for _, ev := range events {
		writeVEvent(&b, ev)
	}
	b.WriteString("END:VCALENDAR\r\n")
	return b.String()
}

func writeVEvent(b *strings.Builder, ev Event) {
	b.WriteString("BEGIN:VEVENT\r\n")
	uid := ev.ID
	if strings.TrimSpace(uid) == "" {
		uid = fmt.Sprintf("%d@calendar.local", ev.StartsAt.UTC().UnixNano())
	}
	b.WriteString("UID:" + escapeICSText(uid) + "\r\n")
	b.WriteString("DTSTAMP:" + ev.StartsAt.UTC().Format(icsUTCLayout) + "\r\n")

	if ev.AllDay {
		b.WriteString("DTSTART;VALUE=DATE:" + ev.StartsAt.UTC().Format(icsDateLayout) + "\r\n")
		b.WriteString("DTEND;VALUE=DATE:" + ev.EndsAt.UTC().Format(icsDateLayout) + "\r\n")
	} else {
		b.WriteString("DTSTART:" + ev.StartsAt.UTC().Format(icsUTCLayout) + "\r\n")
		b.WriteString("DTEND:" + ev.EndsAt.UTC().Format(icsUTCLayout) + "\r\n")
	}

	b.WriteString("SUMMARY:" + escapeICSText(ev.Title) + "\r\n")
	if ev.Description != "" {
		b.WriteString("DESCRIPTION:" + escapeICSText(ev.Description) + "\r\n")
	}
	if ev.Location != "" {
		b.WriteString("LOCATION:" + escapeICSText(ev.Location) + "\r\n")
	}
	if ev.MeetingURL != "" {
		b.WriteString("URL:" + ev.MeetingURL + "\r\n")
	}

	switch ev.Status {
	case EventCancelled:
		b.WriteString("STATUS:CANCELLED\r\n")
	case EventTentative:
		b.WriteString("STATUS:TENTATIVE\r\n")
	default:
		b.WriteString("STATUS:CONFIRMED\r\n")
	}

	if ev.Recurrence != nil && ev.Recurrence.Frequency != "" && ev.Recurrence.Frequency != FreqNone {
		if rrule := formatRRULE(ev.Recurrence); rrule != "" {
			b.WriteString("RRULE:" + rrule + "\r\n")
		}
		if len(ev.Recurrence.ExcludedDates) > 0 {
			exdates := formatEXDATE(ev.StartsAt, ev.AllDay, ev.Recurrence.ExcludedDates)
			if exdates != "" {
				if ev.AllDay {
					b.WriteString("EXDATE;VALUE=DATE:" + exdates + "\r\n")
				} else {
					b.WriteString("EXDATE:" + exdates + "\r\n")
				}
			}
		}
	}

	b.WriteString("END:VEVENT\r\n")
}

func formatRRULE(r *Recurrence) string {
	var freq string
	switch r.Frequency {
	case FreqDaily:
		freq = "DAILY"
	case FreqWeekly:
		freq = "WEEKLY"
	case FreqMonthly:
		freq = "MONTHLY"
	default:
		return ""
	}
	parts := []string{"FREQ=" + freq}
	if r.Interval > 1 {
		parts = append(parts, fmt.Sprintf("INTERVAL=%d", r.Interval))
	}
	if r.Count > 0 {
		parts = append(parts, fmt.Sprintf("COUNT=%d", r.Count))
	}
	if r.Until != nil {
		parts = append(parts, "UNTIL="+r.Until.UTC().Format(icsUTCLayout))
	}
	return strings.Join(parts, ";")
}

func formatEXDATE(baseStart time.Time, allDay bool, excluded []string) string {
	baseUTC := baseStart.UTC()
	out := make([]string, 0, len(excluded))
	for _, d := range excluded {
		parsed, err := time.Parse("2006-01-02", d)
		if err != nil {
			continue
		}
		if allDay {
			out = append(out, parsed.Format(icsDateLayout))
		} else {
			ex := time.Date(parsed.Year(), parsed.Month(), parsed.Day(),
				baseUTC.Hour(), baseUTC.Minute(), baseUTC.Second(), 0, time.UTC)
			out = append(out, ex.Format(icsUTCLayout))
		}
	}
	return strings.Join(out, ",")
}

// escapeICSText escapes characters per RFC 5545 Section 3.3.11.
func escapeICSText(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, "\r\n", "\\n")
	s = strings.ReplaceAll(s, "\n", "\\n")
	s = strings.ReplaceAll(s, ";", "\\;")
	s = strings.ReplaceAll(s, ",", "\\,")
	return s
}
