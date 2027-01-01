// Command morning-summary lists all events across accessible calendars for the
// current day using GOOGLECALENDAR_EVENTS_LIST_ALL_CALENDARS.
package main

import (
	"context"
	"fmt"
	"os"
	"time"

	calendar "github.com/promovaweb/go-sdk/connectors/composio/google-calendar"
)

// main prints all events scheduled for today across accessible calendars.
func main() {
	cal, err := calendar.NewClientFromEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	tz := os.Getenv("GOOGLECALENDAR_TIMEZONE")
	if tz == "" {
		tz = "America/Sao_Paulo"
	}
	loc, err := time.LoadLocation(tz)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	now := time.Now().In(loc)
	dayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	dayEnd := dayStart.Add(24 * time.Hour)
	single := true

	res, _, err := cal.ListEventsAllCalendars(context.Background(), calendar.ListEventsAllCalendarsParams{
		TimeMin:      dayStart.Format(time.RFC3339),
		TimeMax:      dayEnd.Format(time.RFC3339),
		SingleEvents: &single,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Printf("log_id=%s data=%s\n", res.LogID, string(res.Data))
}
