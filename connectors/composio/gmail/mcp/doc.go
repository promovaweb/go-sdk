// Package gmailmcp provides an MCP (Model Context Protocol) server module for
// Gmail executed through Composio, built on github.com/promovaweb/go-sdk/mcp.
//
// The default profile is read-only and exposes at most 14 tools answering daily
// inbox triage questions (unread messages arrived today, searching by sender,
// subject, or date range, reading full conversations, listing pending drafts,
// and listing labels). Every registered account binds an immutable Composio
// UserID and ConnectedAccountID per authenticated MCP subject and verifies
// connected account ownership server-side before executing Gmail actions.
//
// All untrusted email fields (subject, body, sender, recipients, snippets, and
// attachment filenames) are wrapped with sdkmcp.Untrusted, hidden HTML text and
// invisible Unicode characters are stripped and flagged, and remote links or
// images are never opened or fetched.
//
// Sending, replying, forwarding, and sending drafts live in the isolated "send"
// group (disabled by default; enable with WithSendEmail). Permanent deletion of
// messages, threads, drafts, and labels lives in the isolated "permanent_delete"
// group (disabled by default; enable with WithPermanentDelete).
package gmailmcp
