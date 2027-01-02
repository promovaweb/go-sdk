// Package sdkmcp provides the core framework for building Model Context
// Protocol (MCP) servers from Go SDKs.
//
// Servers built with sdkmcp enforce mandatory tool annotations, start in
// read-only mode by default, check permissions both when listing and when
// calling tools, require confirmation for dangerous actions (via MCP
// Elicitation when supported by the client or a short single-use preview token
// fallback), cap response sizes with truncation notices, return actionable
// errors, and emit sanitized usage events without arguments or credentials.
//
// The root package supports the STDIO transport directly and has no dependency
// on HTTP servers or SQLite. HTTP transport and SQLite storage live in separate
// packages so STDIO-only binaries stay minimal.
package sdkmcp
