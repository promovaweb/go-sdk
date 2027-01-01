// Package instagrammcp exposes an MCP server for Instagram via Composio built on
// github.com/promovaweb/go-sdk/mcp.
//
// The default profile is strictly read-only and answers day-to-day Instagram
// questions (profile and publishing quota, recent posts, post and account
// insights, unanswered comments, and comment replies). All user-generated text
// from Instagram is wrapped in sdkmcp.Untrusted to reduce prompt injection risk.
//
// Comment visibility moderation lives in the optional "write" group. Public
// publishing (photo, reel/story video, carousel) is isolated behind WithPublish
// and enforces a server-configured media URL host allowlist via
// WithAllowedMediaHosts. Public comment replies are isolated behind
// WithCommentReply, and permanent comment deletion is isolated behind
// WithPermanentDelete.
package instagrammcp
