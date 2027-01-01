// Package slackmcp exposes the Slack toolkit (through Composio) as a Model
// Context Protocol (MCP) server built on github.com/promovaweb/go-sdk/mcp.
//
// By default, Register enables only the read-only Slack profile (accounts,
// authenticated workspace user, channels, unread messages, message search,
// conversation history, thread replies, and workspace users). Write actions
// (reactions and message edits) require WithWrite(). High-impact actions live
// in isolated groups that are disabled by default and must be opted into
// explicitly: WithSendMessage() (sending messages and thread replies),
// WithDeleteMessage() (permanent message deletion), and WithInviteUsers()
// (inviting users to a channel).
//
// Every write, send, delete, and invite tool requires human confirmation with
// a preview that shows the resolved channel, visibility, audience size,
// invited user names, broadcast mention warnings, and the full message body.
// All external Slack content is wrapped in sdkmcp.Untrusted so MCP clients can
// separate untrusted user-authored data from instructions.
package slackmcp
