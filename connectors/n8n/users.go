package n8n

import (
	"context"
	"encoding/json"
	"iter"
	"net/http"
	"net/url"
	"time"
)

// UsersService provides operations on n8n users and instance roles.
type UsersService struct {
	// client is the owning SDK client.
	client *Client
}

// User represents an n8n user account.
type User struct {
	// ID is the unique user identifier.
	ID string `json:"id"`
	// Email is the user email address.
	Email string `json:"email,omitempty"`
	// FirstName is the user's first name.
	FirstName string `json:"firstName,omitempty"`
	// LastName is the user's last name.
	LastName string `json:"lastName,omitempty"`
	// IsPending reports whether the user has not yet accepted their invite.
	IsPending bool `json:"isPending,omitempty"`
	// MFAEnabled reports whether multi-factor authentication is active.
	MFAEnabled bool `json:"mfaEnabled,omitempty"`
	// Role is the user's global role slug (for example, "global:admin").
	Role string `json:"role,omitempty"`
	// CreatedAt is the timestamp when the user was created.
	CreatedAt *time.Time `json:"createdAt,omitempty"`
	// UpdatedAt is the timestamp when the user was last updated.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
	// Extra preserves unknown top-level JSON fields across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes a [User] while preserving unknown fields in Extra.
func (u *User) UnmarshalJSON(data []byte) error {
	type alias User
	return unmarshalWithExtra(data, (*alias)(u), &u.Extra)
}

// MarshalJSON encodes a [User] including any unknown fields in Extra.
func (u User) MarshalJSON() ([]byte, error) {
	type alias User
	return marshalWithExtra(alias(u), u.Extra)
}

// UserListOptions configures [UsersService.List] and [UsersService.All].
type UserListOptions struct {
	// ListOptions configures limit and cursor pagination.
	ListOptions
	// IncludeRole includes the user's role field when true.
	IncludeRole *bool
	// ProjectID filters users belonging to a specific project.
	ProjectID string
}

// toQuery converts UserListOptions into URL query parameters.
func (o UserListOptions) toQuery() url.Values {
	q := o.ListOptions.toQuery()
	if v, ok := formatQueryBool(o.IncludeRole); ok {
		q.Set("includeRole", v)
	}
	if o.ProjectID != "" {
		q.Set("projectId", o.ProjectID)
	}
	return q
}

// UserCreateItem specifies one user to invite in [UsersService.Create].
type UserCreateItem struct {
	// Email is the invitee email address.
	Email string `json:"email"`
	// Role is the global role to assign ("global:admin", "global:member", "global:chatUser", or custom).
	Role string `json:"role,omitempty"`
}

// CreatedUser holds the newly created user details inside [UserCreateResult].
type CreatedUser struct {
	// ID is the unique user identifier.
	ID string `json:"id"`
	// Email is the user email address.
	Email string `json:"email"`
	// Role is the assigned role slug.
	Role string `json:"role"`
	// EmailSent reports whether an invitation email was sent.
	EmailSent bool `json:"emailSent"`
	// InviteAcceptURL is the invitation link (treated as [Secret] because it
	// contains an invitation token).
	InviteAcceptURL Secret `json:"inviteAcceptUrl,omitzero"`
}

// UserCreateResult represents one per-user outcome returned by
// [UsersService.Create].
type UserCreateResult struct {
	// User holds the created user details when creation succeeded.
	User *CreatedUser `json:"user,omitempty"`
	// Error holds an error message if creating this user failed.
	Error string `json:"error,omitempty"`
}

// UserRoleChangeRequest holds parameters for [UsersService.ChangeRole].
type UserRoleChangeRequest struct {
	// NewRoleName is the target global role slug.
	NewRoleName string `json:"newRoleName"`
}

// List returns a single page of users.
func (s *UsersService) List(ctx context.Context, opts UserListOptions) (Page[User], *Response, error) {
	if err := opts.validate(); err != nil {
		return Page[User]{}, nil, err
	}
	var out Page[User]
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"users"}, opts.toQuery(), nil, &out)
	return out, resp, err
}

// All returns an iterator over all users matching opts.
func (s *UsersService) All(ctx context.Context, opts UserListOptions) iter.Seq2[User, error] {
	return paginate(ctx, opts.ListOptions, func(ctx context.Context, lo ListOptions) (Page[User], error) {
		cur := opts
		cur.ListOptions = lo
		page, _, err := s.List(ctx, cur)
		return page, err
	})
}

// Create creates and invites one or more users. Because this may send
// invitation emails to people, it is never retried automatically unless
// [WithIdempotencyKey] is supplied.
func (s *UsersService) Create(ctx context.Context, in []UserCreateItem, opts ...CallOption) ([]UserCreateResult, *Response, error) {
	var out []UserCreateResult
	resp, err := s.client.doAPI(ctx, http.MethodPost, []string{"users"}, nil, in, &out, opts...)
	return out, resp, err
}

// Get retrieves a user by ID or email.
func (s *UsersService) Get(ctx context.Context, userID string, includeRole *bool) (*User, *Response, error) {
	var q url.Values
	if v, ok := formatQueryBool(includeRole); ok {
		q = url.Values{"includeRole": {v}}
	}
	var out User
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"users", userID}, q, nil, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// Delete permanently deletes a user account, optionally transferring owned
// resources to transferID. This operation deletes data and is never retried
// automatically unless [WithIdempotencyKey] is supplied.
func (s *UsersService) Delete(ctx context.Context, userID, transferID string, opts ...CallOption) (*Response, error) {
	var q url.Values
	if transferID != "" {
		q = url.Values{"transferId": {transferID}}
	}
	return s.client.doAPI(ctx, http.MethodDelete, []string{"users", userID}, q, nil, nil, opts...)
}

// ChangeRole changes a user's global role.
func (s *UsersService) ChangeRole(ctx context.Context, userID string, in UserRoleChangeRequest, opts ...CallOption) (*Response, error) {
	return s.client.doAPI(ctx, http.MethodPatch, []string{"users", userID, "role"}, nil, in, nil, opts...)
}
