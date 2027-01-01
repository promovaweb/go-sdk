// Command batch-reschedule moves one or more events to a new afternoon slot in
// a single GOOGLECALENDAR_BATCH_EVENTS call. Requires COMPOSIO_CONFIRM_WRITE=yes.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	calendar "github.com/promovaweb/go-sdk/connectors/composio/google-calendar"
)

// main reschedules the configured event IDs in a single batch call.
func main() {
	if os.Getenv("COMPOSIO_CONFIRM_WRITE") != "yes" {
		fmt.Fprintln(os.Stderr, "defina COMPOSIO_CONFIRM_WRITE=yes para executar o reagendamento em lote")
		os.Exit(1)
	}

	rawIDs := strings.TrimSpace(os.Getenv("GOOGLECALENDAR_EVENT_IDS"))
	if rawIDs == "" {
		fmt.Fprintln(os.Stderr, "defina GOOGLECALENDAR_EVENT_IDS com IDs separados por vírgula")
		os.Exit(1)
	}

	cal, err := calendar.NewClientFromEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	calendarID := os.Getenv("GOOGLECALENDAR_CALENDAR_ID")
	if calendarID == "" {
		calendarID = "primary"
	}

	baseStart := time.Now().UTC().Add(24 * time.Hour).Truncate(time.Hour)
	var ops []json.RawMessage
	for i, part := range strings.Split(rawIDs, ",") {
		eventID := strings.TrimSpace(part)
		if eventID == "" {
			continue
		}
		start := baseStart.Add(time.Duration(i) * time.Hour)
		end := start.Add(45 * time.Minute)
		op, marshalErr := json.Marshal(map[string]any{
			"operation":   "patch",
			"calendar_id": calendarID,
			"event_id":    eventID,
			"body": map[string]any{
				"start": map[string]string{"dateTime": start.Format(time.RFC3339)},
				"end":   map[string]string{"dateTime": end.Format(time.RFC3339)},
			},
		})
		if marshalErr != nil {
			fmt.Fprintln(os.Stderr, marshalErr)
			os.Exit(1)
		}
		ops = append(ops, op)
	}

	res, _, err := cal.BatchEvents(context.Background(), calendar.BatchEventsParams{
		Operations: ops,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Printf("log_id=%s data=%s\n", res.LogID, string(res.Data))
}
