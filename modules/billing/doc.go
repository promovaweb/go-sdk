// Package billing provides a complete headless, multi-tenant financial suite
// for subscriptions, one-time purchases, add-ons, trials, free tiers, allowance
// grants, entitlements, quota enforcement, usage logging, own invoices (with
// print-ready HTML), refunds, coupons, financial audit trails, and polymorphic
// billable subjects (account, user, or mixed models).
//
// All monetary values are represented strictly in int64 cents to avoid floating-
// point rounding errors. All Service operations are fail-closed and require a
// valid tenant in the context via core/tenant.
package billing
