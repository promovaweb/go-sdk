// Package sysservice provides a pure standard-library installer and lifecycle
// manager for native operating system services on Linux (systemd) and macOS
// (launchd).
//
// Applications and CLIs can describe a service with [ServiceSpec], render safe
// native unit or plist manifests with [RenderSystemdUnit] and
// [RenderLaunchdPlist], and manage installation, startup, shutdown, restart,
// and status inspection through [Manager].
//
// All OS commands are executed through the [CommandRunner] interface without
// invoking a shell (`sh -c`). Use [FakeRunner] for deterministic offline tests
// that never touch the host operating system.
package sysservice
