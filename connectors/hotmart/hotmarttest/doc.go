// Package hotmarttest provides a strict in-memory fake Hotmart API server
// and webhook header helpers for testing code that uses package [hotmart]
// without network access.
//
// Create a [Server] with [NewServer] inside a test; it is closed automatically
// via [testing.TB.Cleanup]. Obtain a configured [*hotmart.Client] with
// [Server.Client], inspect recorded HTTP calls with [Server.Requests], or
// override individual routes with [Server.Handle].
package hotmarttest
