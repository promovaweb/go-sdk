package hotmart

import (
	"context"
	"encoding/json"
	"net/http"
)

// UserService provides operations on the authenticated Hotmart user profile.
type UserService struct {
	// client is the parent Hotmart API client.
	client *Client
}

// UserProfile represents the authenticated Hotmart user returned by
// [UserService.Me].
type UserProfile struct {
	// ID is the numeric user ID.
	ID int64 `json:"id"`
	// UCode is the unique Hotmart user identifier.
	UCode string `json:"ucode"`
	// Name is the user's full name.
	Name string `json:"name"`
	// Email is the user's email address.
	Email string `json:"email"`
	// Locale is the user's locale.
	Locale string `json:"locale"`
	// Timezone is the user's timezone identifier.
	Timezone string `json:"timezone"`
	// PictureURL is the profile avatar URL, if available.
	PictureURL string `json:"picture_url"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [UserProfile] fields and preserves unknown JSON keys in Extra.
func (u *UserProfile) UnmarshalJSON(data []byte) error {
	type alias UserProfile
	return unmarshalWithExtra(data, (*alias)(u), &u.Extra)
}

// MarshalJSON encodes known [UserProfile] fields merged with unknown fields preserved in Extra.
func (u UserProfile) MarshalJSON() ([]byte, error) {
	type alias UserProfile
	return marshalWithExtra(alias(u), u.Extra)
}

// Me retrieves the authenticated user's profile via GET /user/api/v1/me.
func (s *UserService) Me(ctx context.Context) (UserProfile, *Response, error) {
	var out UserProfile
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"user", "api", "v1", "me"},
	}, &out)
	if err != nil {
		return UserProfile{}, resp, err
	}
	return out, resp, nil
}

// AccountsService provides GraphQL account queries via POST /accounts/api/v1/info.
type AccountsService struct {
	// client is the parent Hotmart API client.
	client *Client
}

// AccountInfoGraphQLRequest holds a GraphQL query and optional variables for
// [AccountsService.Info].
type AccountInfoGraphQLRequest struct {
	// Query is the GraphQL query document.
	Query string `json:"query"`
	// Variables holds optional GraphQL variables.
	Variables map[string]any `json:"variables,omitempty"`
}

// AccountInfoGraphQLResponse holds the raw GraphQL data and errors returned by
// POST /accounts/api/v1/info. Both fields are kept as raw JSON because the
// response shape depends dynamically on the caller's GraphQL selection set:
// https://developers.hotmart.com/docs/pt-BR/v1/account/get-account-info/
type AccountInfoGraphQLResponse struct {
	// Data holds the raw JSON GraphQL response data object, whose fields vary
	// with the submitted GraphQL query.
	Data json.RawMessage `json:"data,omitempty"`
	// Errors holds any GraphQL errors returned alongside the response.
	Errors []json.RawMessage `json:"errors,omitempty"`
}

// Info executes a GraphQL account query via POST /accounts/api/v1/info.
//
// Because this endpoint uses POST, it does not retry automatically and never
// follows HTTP redirects.
func (s *AccountsService) Info(ctx context.Context, req AccountInfoGraphQLRequest) (AccountInfoGraphQLResponse, *Response, error) {
	if err := requireNonEmpty("query", req.Query); err != nil {
		return AccountInfoGraphQLResponse{}, nil, err
	}
	var out AccountInfoGraphQLResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"accounts", "api", "v1", "info"},
		body:         req,
	}, &out)
	if err != nil {
		return AccountInfoGraphQLResponse{}, resp, err
	}
	return out, resp, nil
}
