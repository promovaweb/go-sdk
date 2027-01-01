// Package calendar provides a typed Go client for the Google
// Calendar toolkit tools executed through Composio
// (https://github.com/promovaweb/go-sdk/connectors/composio).
//
// Start quickly from environment variables with [NewClientFromEnv], or share an
// existing [*composio.Client] across multiple toolkits with [NewClient].
//
// Alongside the direct tool methods, the package provides four high-level
// shortcuts: [Client.CreateMeeting], [Client.UpcomingEvents],
// [Client.FreeSlots], and [Client.RescheduleEvent]. Write operations are never
// retried automatically, and upstream Google Calendar API failures are wrapped
// in [*ProviderError] (matching [ErrProviderAPI] and [composio.ErrProviderError]).
package calendar
