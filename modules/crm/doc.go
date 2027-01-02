// Package crm provides a fail-closed, multi-tenant headless commercial CRM suite
// built exclusively on the Go standard library and internal go-sdk packages.
//
// It covers companies, pipelines and stages (with rotten deal tracking), deals
// (with linked chat ConversationIDs, stage transitions, pipeline moves and
// cloning), commercial proposals with HTML rendering ready for infra/pdf,
// commercial activities, a customizable 360-degree timeline, and int64-based
// sales forecasting and pipeline analytics.
//
// All monetary values are represented exclusively in int64 cents.
package crm
