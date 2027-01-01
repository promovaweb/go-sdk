// Package todoisttest provides an in-memory fake Todoist API server and webhook
// signing helpers for testing code that uses package [todoist] without network
// access.
//
// Create a [Server] with [NewServer] inside a test; it is closed automatically
// via [testing.TB.Cleanup]. Obtain a configured [*todoist.Client] with
// [Server.Client], inspect recorded HTTP calls with [Server.Requests], or
// override individual routes with [Server.Handle].
package todoisttest
