// Package chat implements a headless, multi-tenant omnichannel chat and
// customer-support engine (WhatsApp, Instagram, Web, and custom channels).
//
// The SDK manages inboxes, conversations, messages, internal notes, contact
// synchronization hooks, real-time Server-Sent Events (via runtime/events),
// and a pluggable Provider contract, leaving UI concerns to the caller.
//
// Every Service operation is fail-closed and requires a valid tenant in the
// request context via core/tenant.
package chat
