// Package calendarmcp provides a Model Context Protocol (MCP) server module
// for Google Calendar via Composio, built on github.com/promovaweb/go-sdk/runtime/mcp
// and github.com/promovaweb/go-sdk/connectors/composio/google-calendar.
//
// The default profile is strictly read-only (9 tools): accounts, calendars,
// today's and this week's events with conflict detection, event search, event
// details, free slots, pending invitations, and recurring event instances.
//
// Creating, updating, cancelling, and responding to events live in the isolated
// "events_write" group ([WithEventWrite]), disabled by default and requiring
// explicit human confirmation showing every attendee, timezone, recurrence,
// notification policy, and whether the action affects one occurrence or the
// entire series. Deleting or clearing calendars is permanently excluded.
package calendarmcp
