// Package brevotest provides an in-memory fake Brevo API v3 server and webhook
// authentication helpers for testing code that uses package [brevo] without
// network access or sending real messages.
//
// Create a [Server] with [NewServer] inside a test; it is closed automatically
// via [testing.TB.Cleanup]. Obtain a configured [*brevo.Client] with
// [Server.Client], inspect recorded HTTP calls with [Server.Requests], or
// override individual routes with [Server.Handle].
package brevotest
