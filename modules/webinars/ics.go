package webinars

import (
	"fmt"
	"strings"
	"time"
)

// ExportICS gera um arquivo iCalendar (RFC 5545) em stdlib pura para o webinar informado.
func ExportICS(w Webinar) string {
	var b strings.Builder

	dtStamp := w.UpdatedAt
	if dtStamp.IsZero() {
		dtStamp = w.CreatedAt
	}
	if dtStamp.IsZero() {
		dtStamp = time.Now().UTC()
	}

	dtStart := w.StartsAt.UTC()
	dtEnd := w.EndsAt.UTC()
	if dtEnd.IsZero() || !dtEnd.After(dtStart) {
		dtEnd = dtStart.Add(time.Hour)
	}

	uid := w.ID
	if uid == "" {
		uid = w.Slug
	}
	if uid == "" {
		uid = "webinar"
	}

	location := w.LiveURL
	if location == "" {
		location = w.RegistrationURL
	}

	b.WriteString("BEGIN:VCALENDAR\r\n")
	b.WriteString("VERSION:2.0\r\n")
	b.WriteString("PRODID:-//Promovaweb//go-sdk webinars//PT\r\n")
	b.WriteString("CALSCALE:GREGORIAN\r\n")
	b.WriteString("METHOD:PUBLISH\r\n")
	b.WriteString("BEGIN:VEVENT\r\n")
	fmt.Fprintf(&b, "UID:%s@webinars.promovaweb.local\r\n", escapeICS(uid))
	fmt.Fprintf(&b, "DTSTAMP:%s\r\n", formatICSTime(dtStamp.UTC()))
	fmt.Fprintf(&b, "DTSTART:%s\r\n", formatICSTime(dtStart))
	fmt.Fprintf(&b, "DTEND:%s\r\n", formatICSTime(dtEnd))
	fmt.Fprintf(&b, "SUMMARY:%s\r\n", escapeICS(w.Title))
	if w.Description != "" {
		fmt.Fprintf(&b, "DESCRIPTION:%s\r\n", escapeICS(w.Description))
	}
	if location != "" {
		fmt.Fprintf(&b, "LOCATION:%s\r\n", escapeICS(location))
		fmt.Fprintf(&b, "URL:%s\r\n", escapeICS(location))
	}
	if w.Status == StatusCanceled {
		b.WriteString("STATUS:CANCELLED\r\n")
	} else {
		b.WriteString("STATUS:CONFIRMED\r\n")
	}
	b.WriteString("END:VEVENT\r\n")
	b.WriteString("END:VCALENDAR\r\n")

	return b.String()
}

func formatICSTime(t time.Time) string {
	return t.UTC().Format("20060102T150405Z")
}

func escapeICS(s string) string {
	r := strings.NewReplacer(
		"\\", "\\\\",
		";", "\\;",
		",", "\\,",
		"\r\n", "\\n",
		"\n", "\\n",
		"\r", "\\n",
	)
	return r.Replace(s)
}
