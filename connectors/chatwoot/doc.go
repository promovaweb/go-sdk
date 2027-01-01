// Package chatwoot provides a zero-dependency Go client for the
// Chatwoot Application, Client, and Platform REST APIs, designed primarily for
// self-hosted Chatwoot instances.
//
// Three isolated client types prevent credentials from crossing API surfaces:
//
//   - [Client] targets the Application API (/api/v1 and /api/v2) using a User
//     API token or an Agent Bot token.
//   - [PlatformClient] targets the Platform API (/platform/api/v1) using a
//     Super Admin Platform App token.
//   - [PublicClient] targets the Client API (/public/api/v1) using
//     inbox_identifier and contact_identifier path parameters without any
//     credential header.
//
// The Chatwoot base URL is always explicitly supplied via [WithBaseURL] or
// CHATWOOT_BASE_URL. Use [WithBearerToken] for Chatwoot v4.19.0+ or
// [WithAPIKey] for legacy self-hosted instances expecting api_access_token.
//
// Write requests (POST, PUT, PATCH, DELETE) never retry automatically and never
// follow HTTP redirects, preventing duplicate messages or unintended deletions.
package chatwoot
