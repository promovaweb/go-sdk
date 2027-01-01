// Package mautic provides a Go client for the Mautic REST API v1
// (compatible with Mautic 5, 6, and 7).
//
// # Client Construction
//
// Mautic is self-hosted, so a base URL is always required via [WithBaseURL] or
// the MAUTIC_BASE_URL environment variable. Subpaths (for example,
// "https://example.com/mautic") are preserved, and a trailing "/api" segment
// is normalized automatically. Plain HTTP is rejected unless the host is
// loopback or [WithAllowInsecureHTTP] is explicitly enabled.
//
//	client, err := mautic.NewClient(
//		mautic.WithBaseURL("https://mautic.example.com"),
//		mautic.WithAuth(mautic.BasicAuth("api-user", mautic.NewSecret(password))),
//	)
//	if err != nil {
//		return err
//	}
//
// A [Client] is safe for concurrent use by multiple goroutines. Never mutate
// options after constructing the client.
//
// # Authentication
//
// Use [BasicAuth], [BearerAuth], or [TokenAuth] with [ClientCredentials] or
// [RefreshTokenSource]. Credentials are wrapped in [Secret] so they are never
// leaked in errors, logs, JSON, or formatted output, and credentials are never
// sent in URL query strings or forwarded across redirects.
//
// # Errors and Side-Effect Safety
//
// Non-2xx responses return [*APIError], which parses Mautic v1 plural errors,
// OAuth 2.0 errors, and legacy singular or RFC 7807 payloads. Write requests
// (POST, PUT, PATCH, DELETE) and [SMSesService.SendToContact] (which uses GET
// with a side effect) never retry automatically, never follow redirects, and
// return [*AcceptedWriteError] (matching [ErrAcceptedWriteResponse]) if a 2xx
// response body cannot be read or decoded.
package mautic
