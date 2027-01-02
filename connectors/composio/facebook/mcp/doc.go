// Package facebookmcp provides a Model Context Protocol (MCP) server module
// for Facebook Pages executed through Composio, built on
// github.com/promovaweb/go-sdk/runtime/mcp and
// github.com/promovaweb/go-sdk/connectors/composio/facebook.
//
// The default profile is strictly read-only and covers daily Page inspection
// (registered accounts, connected user, managed Pages, Page details, Page
// posts, single post inspection, scheduled posts, comments, Page and post
// insights, and Messenger conversations and messages).
//
// Every registered account binds an immutable Composio UserID and
// ConnectedAccountID per authenticated MCP subject and verifies connected
// account ownership and the facebook toolkit server-side before executing any
// Facebook action.
//
// All external Facebook text fields (Page names, post messages, comments,
// Messenger messages, author names, and URLs) are stripped of invisible
// Unicode runes, masked for sensitive tokens (including Meta Page access
// tokens), and wrapped with sdkmcp.Untrusted.
package facebookmcp
