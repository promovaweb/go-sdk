package orkesio

import (
	"errors"
	"net/http"
)

// Sentinel errors returned locally before an HTTP request is sent.
var (
	// ErrMissingBaseURL is returned by [NewClient] when no base URL is configured.
	ErrMissingBaseURL = errors.New("orkesio: base URL is required")
	// ErrMissingToken is returned when an inbox or token-scoped endpoint is called
	// without configuring a token via [WithToken] or ORKESIO_TOKEN.
	ErrMissingToken = errors.New("orkesio: inbox token is required")
	// ErrMissingInboxID is returned when an inbox-scoped endpoint is called
	// without configuring an inbox ID via [WithInboxID] or ORKESIO_INBOX_ID.
	ErrMissingInboxID = errors.New("orkesio: inbox ID is required")
	// ErrMissingAdminToken is returned when an administrative endpoint is called
	// without configuring an admin token via [WithAdminToken] or
	// ORKESIO_ADMIN_TOKEN.
	ErrMissingAdminToken = errors.New("orkesio: admin token is required")
	// ErrOneChangePerRequest is returned locally when an endpoint restricted by
	// WhatsApp to one field per request receives zero or multiple fields.
	ErrOneChangePerRequest = errors.New("orkesio: exactly one field must be set per request")
)

// authMode describes which authentication headers an Orkesio endpoint requires.
type authMode uint8

const (
	// authInbox requires both the "token" and "inboxid" headers.
	authInbox authMode = iota
	// authTokenOnly requires only the "token" header (no "inboxid" required).
	authTokenOnly
	// authAdmin requires only the "admintoken" header and never sends "token" or
	// "inboxid".
	authAdmin
	// authNone sends no authentication headers (public endpoints).
	authNone
)

// applyAuth attaches the appropriate Orkesio authentication headers to req
// according to mode. It never sets Authorization: Bearer and never places
// tokens in the URL query string.
func (c *Client) applyAuth(mode authMode, req *http.Request) error {
	// Always clear auth headers first so no caller-provided or leftover header
	// can leak across modes.
	req.Header.Del("token")
	req.Header.Del("inboxid")
	req.Header.Del("admintoken")
	req.Header.Del("Authorization")

	switch mode {
	case authNone:
		return nil
	case authTokenOnly:
		if c.token.IsZero() {
			return ErrMissingToken
		}
		req.Header.Set("token", c.token.Reveal())
		return nil
	case authAdmin:
		if c.adminToken.IsZero() {
			return ErrMissingAdminToken
		}
		req.Header.Set("admintoken", c.adminToken.Reveal())
		return nil
	default: // authInbox
		if c.token.IsZero() {
			return ErrMissingToken
		}
		if c.inboxID == "" {
			return ErrMissingInboxID
		}
		req.Header.Set("token", c.token.Reveal())
		req.Header.Set("inboxid", c.inboxID)
		return nil
	}
}
