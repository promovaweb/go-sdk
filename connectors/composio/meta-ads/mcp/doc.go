// Package metaadsmcp provides a safe Model Context Protocol (MCP) server for
// Meta Ads via Composio, built on github.com/promovaweb/go-sdk/runtime/mcp and
// github.com/promovaweb/go-sdk/connectors/composio/meta-ads.
//
// By default, only a read-only profile is enabled: ad accounts, campaign
// spend and results with currency and date range, paused or errored campaigns,
// ad sets, ads, object details, and activity logs. Every write action requires
// explicit human confirmation with a full preview, new campaigns are created
// strictly in PAUSED status, and every action that spends money (activating
// objects or adjusting budgets) or deletes objects permanently lives in
// isolated groups (spend and permanent_delete) disabled by default.
package metaadsmcp
