// Package mauticmcp provides an isolated Model Context Protocol (MCP) server
// for Mautic REST API v1 built on top of github.com/promovaweb/go-sdk/runtime/mcp
// and github.com/promovaweb/go-sdk/connectors/mautic.
//
// By default, the server operates in a fail-closed read-only profile: only
// read-only tools are registered and exposed. Write mutations are opt-in via
// [WithEnableWriteTools].
package mauticmcp
