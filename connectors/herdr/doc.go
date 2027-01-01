// Package herdrcore provides a Go SDK for herdr-core (hc), the
// local terminal runtime for coding agents.
//
// The client communicates with a running herdr-core instance over JSON-RPC 2.0
// using either a local Unix domain socket or stdin/stdout via `hc connect`
// (including remote cores over SSH such as `ssh host hc connect`). Connecting
// never starts a stopped core unless [WithAutoStart] is explicitly enabled for
// local `hc connect`.
//
// Every exported method takes a [context.Context] as its first argument, uses
// typed input and response structures, distinguishes absent optional fields
// from zero values, and accepts unknown fields returned by newer herdr-core
// versions. State-changing operations are never retried automatically; if a
// connection drops mid-write, the SDK returns [ErrUnknownOutcome].
//
// On Windows, herdr-core uses named pipes rather than Unix sockets. Because
// this SDK depends only on the Go standard library, direct socket dialing
// returns [ErrUnsupportedPlatform] on Windows; use [WithHCConnect] or
// [WithSSH] instead.
package herdrcore
