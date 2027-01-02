// Package tickets provides a fail-closed, multi-tenant support ticket and
// helpdesk system using only the Go standard library and internal go-sdk
// packages.
//
// Features include sequential per-tenant ticket numbering (TKT-00001),
// dynamic SLA policies resolved per plan/account/priority, SLA clock pausing
// while waiting on customers, warning and breach detection with escalation,
// public replies vs. internal notes, attachments, internal triage metadata
// hidden from PublicView, optional AIResponder integration (direct reply or
// internal draft), CSAT collection, operational metrics, embedded SQL
// migrations, and both in-memory and *sql.DB persistence.
package tickets
