// Package orkesiochat provides the official Orkesio channel provider,
// idempotent inbox syncer, webhook handler, and real-time SSE bridge for
// github.com/promovaweb/go-sdk/modules/chat.
//
// All HTTP operations target the Orkesio API (*.orkesio.dev) using inbox
// authentication headers ("token" and "inboxid") via connectors/orkesio.
package orkesiochat
