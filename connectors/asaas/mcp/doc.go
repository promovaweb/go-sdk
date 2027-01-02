// Package asaasmcp provides a ready-to-run Model Context Protocol (MCP) server
// module for the Asaas v3 API built on top of github.com/promovaweb/go-sdk/runtime/mcp
// and github.com/promovaweb/go-sdk/connectors/asaas.
//
// By default, the server starts in read-only mode with a lean business profile,
// sandbox-only account registration, masked personal document numbers in list
// responses, and explicit opt-in gates for production accounts (WithProduction)
// and outbound money movement (WithMoneyOut).
package asaasmcp
