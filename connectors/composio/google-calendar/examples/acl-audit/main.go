// Command acl-audit lists access control rules (ACLs) for a Google Calendar
// using GOOGLECALENDAR_ACL_LIST to review who has access.
package main

import (
	"context"
	"fmt"
	"os"

	calendar "github.com/promovaweb/go-sdk/connectors/composio/google-calendar"
)

// main lists access control rules for the configured calendar.
func main() {
	cal, err := calendar.NewClientFromEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	calendarID := os.Getenv("GOOGLECALENDAR_CALENDAR_ID")
	if calendarID == "" {
		calendarID = "primary"
	}

	res, _, err := cal.ListACLs(context.Background(), calendar.ListACLsParams{
		CalendarID: calendarID,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Printf("log_id=%s data=%s\n", res.LogID, string(res.Data))
}
