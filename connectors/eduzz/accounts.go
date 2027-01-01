package eduzz

import (
	"context"
	"encoding/json"
	"net/http"
)

// AccountsService provides access to authenticated account endpoints under
// /accounts/v1.
type AccountsService struct {
	// client is the owning Eduzz API client.
	client *Client
}

// AccountUser represents the authenticated Eduzz user returned by
// GET /accounts/v1/me.
type AccountUser struct {
	// ID is the user UUID.
	ID string `json:"id"`
	// Name is the user's full name.
	Name string `json:"name"`
	// Email is the user's email address.
	Email string `json:"email"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// Me returns the profile of the currently authenticated Eduzz user
// (GET /accounts/v1/me).
func (s *AccountsService) Me(ctx context.Context) (AccountUser, *Response, error) {
	var out AccountUser
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"accounts", "v1", "me"},
	}, &out)
	if err != nil {
		return AccountUser{}, resp, err
	}
	return out, resp, nil
}
