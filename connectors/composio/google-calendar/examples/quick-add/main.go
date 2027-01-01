// Command quick-add creates a Google Calendar event from a natural-language
// sentence using GOOGLECALENDAR_QUICK_ADD. Requires COMPOSIO_CONFIRM_WRITE=yes.
package main

import (
	"context"
	"fmt"
	"os"

	calendar "github.com/promovaweb/go-sdk/connectors/composio/google-calendar"
)

// main creates a calendar event from a natural-language sentence.
func main() {
	if os.Getenv("COMPOSIO_CONFIRM_WRITE") != "yes" {
		fmt.Fprintln(os.Stderr, "defina COMPOSIO_CONFIRM_WRITE=yes para criar um evento na agenda")
		os.Exit(1)
	}

	cal, err := calendar.NewClientFromEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	text := os.Getenv("GOOGLECALENDAR_QUICK_ADD_TEXT")
	if text == "" {
		text = "Reunião de alinhamento amanhã às 15h"
	}
	calendarID := os.Getenv("GOOGLECALENDAR_CALENDAR_ID")
	if calendarID == "" {
		calendarID = "primary"
	}

	res, _, err := cal.QuickAddEvent(context.Background(), calendar.QuickAddEventParams{
		CalendarID: calendarID,
		Text:       text,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Printf("log_id=%s data=%s\n", res.LogID, string(res.Data))
}
