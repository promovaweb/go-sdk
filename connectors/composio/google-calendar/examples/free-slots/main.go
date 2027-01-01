// Command free-slots queries the next 7 days of availability and prints up to
// three free time windows of at least 30 minutes.
package main

import (
	"context"
	"fmt"
	"os"
	"time"

	calendar "github.com/promovaweb/go-sdk/connectors/composio/google-calendar"
)

// main prints up to three free time windows for the next seven days.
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
	now := time.Now().UTC()
	res, err := cal.FreeSlots(context.Background(), calendar.FreeSlotsRequest{
		From:        now,
		Until:       now.Add(7 * 24 * time.Hour),
		TimeZone:    tz,
		MinDuration: 30 * time.Minute,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	limit := min(3, len(res.Slots))
	fmt.Printf("log_id=%s janelas=%d (exibindo %d)\n", res.LogID, len(res.Slots), limit)
	for i := range limit {
		slot := res.Slots[i]
		fmt.Printf("%d. %s -> %s (%s)\n", i+1, slot.Start.Format(time.RFC3339), slot.End.Format(time.RFC3339), slot.Duration)
	}
}
