package composio

import (
	"context"
	"errors"
	"net/http"
)

// AuthService exposes Composio Platform API v3.1 endpoints for Auth.
type AuthService struct {
	// client is the parent HTTP client.
	client *Client
}

// RevokeAPIKey calls POST /api/v3.1/api_key_revocation.
//
// This operation mutates server state or executes external actions and is
// never retried automatically. If it returns [ErrWriteResponseUnreadable],
// verify the resulting state before retrying.
func (s *AuthService) RevokeAPIKey(ctx context.Context, in RevokeAPIKeyRequest) (RevokeAPIKeyResponse, *Response, error) {
	var out RevokeAPIKeyResponse
	if len(in.APIKeys) == 0 {
		return out, nil, errors.New("composio: api_keys batch must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v3.1", "api_key_revocation"},
		auth:         authNone,
		body:         in,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// SessionInfo calls GET /api/v3.1/auth/session/info.
func (s *AuthService) SessionInfo(ctx context.Context) (SessionInfoResponse, *Response, error) {
	var out SessionInfoResponse
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v3.1", "auth", "session", "info"},
		auth:         authUserAPIKey,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// KeyringTransferKeys calls GET /api/v3.1/keyring/transfer_keys.
func (s *AuthService) KeyringTransferKeys(ctx context.Context) (KeyringTransferKeysResponse, *Response, error) {
	var out KeyringTransferKeysResponse
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v3.1", "keyring", "transfer_keys"},
		auth:         authAPIKey,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}
