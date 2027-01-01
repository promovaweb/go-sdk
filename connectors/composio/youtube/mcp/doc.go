// Package youtubemcp provides an MCP (Model Context Protocol) server module
// for YouTube executed through Composio, built on
// github.com/promovaweb/go-sdk/mcp.
//
// The default profile is read-only and exposes at most 14 tools covering daily
// channel operations (accounts, channels, channel statistics, channel videos,
// video details, search, playlists, playlist items, comment threads, comment
// replies, analytics, and caption tracks). Every registered account binds an
// immutable Composio UserID and ConnectedAccountID per authenticated MCP
// subject and verifies connected account ownership and toolkit server-side
// before executing YouTube actions.
//
// All untrusted YouTube content (titles, descriptions, channel names, comment
// authors and text, playlist metadata, and caption track names) is wrapped
// with sdkmcp.Untrusted, and live stream ingestion keys or RTMP(S) URLs are
// redacted and never exposed.
//
// Video privacy/publication changes, public comments, and permanent deletions
// live in isolated groups disabled by default (enable with WithPublish,
// WithComments, and WithDelete).
package youtubemcp
