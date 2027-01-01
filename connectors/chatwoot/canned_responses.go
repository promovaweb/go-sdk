package chatwoot

import (
	"context"
	"encoding/json"
	"net/http"
)

// CannedResponsesService handles Application API canned response endpoints
// (/api/v1/accounts/{account_id}/canned_responses).
type CannedResponsesService struct {
	// transport executes authenticated Application API HTTP requests.
	transport *transport
}

// CannedResponseFile represents a file attachment on a [CannedResponse].
type CannedResponseFile struct {
	// Filename is the original file name.
	Filename string `json:"filename,omitempty"`
	// ContentType is the MIME content type of the file.
	ContentType string `json:"content_type,omitempty"`
	// ByteSize is the file size in bytes.
	ByteSize int64 `json:"byte_size,omitempty"`
	// SignedID is the ActiveStorage signed blob identifier.
	SignedID string `json:"signed_id,omitempty"`
	// FileURL is the downloadable URL for the file.
	FileURL string `json:"file_url,omitempty"`
}

// CannedResponse represents a reusable reply shortcut in Chatwoot.
type CannedResponse struct {
	// ID is the canned response identifier.
	ID int64 `json:"id"`
	// AccountID is the owning account identifier.
	AccountID int64 `json:"account_id,omitempty"`
	// ShortCode is the shortcut keyword typed by agents.
	ShortCode string `json:"short_code"`
	// Content is the expanded message text.
	Content string `json:"content"`
	// Visibility controls who can use the canned response (for example, "shared" or "personal").
	Visibility string `json:"visibility,omitempty"`
	// Files holds metadata for files attached to the canned response.
	Files []CannedResponseFile `json:"files,omitempty"`
	// CreatedAt is when the canned response was created.
	CreatedAt Timestamp `json:"created_at,omitzero"`
	// UpdatedAt is when the canned response was last updated.
	UpdatedAt Timestamp `json:"updated_at,omitzero"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [CannedResponse] fields and preserves unknown JSON keys in Extra.
func (c *CannedResponse) UnmarshalJSON(data []byte) error {
	type alias CannedResponse
	return unmarshalWithExtra(data, (*alias)(c), &c.Extra)
}

// MarshalJSON encodes known [CannedResponse] fields merged with unknown fields preserved in Extra.
func (c CannedResponse) MarshalJSON() ([]byte, error) {
	type alias CannedResponse
	return marshalWithExtra(alias(c), c.Extra)
}

// CannedResponseCreate holds input fields for [CannedResponsesService.Create].
type CannedResponseCreate struct {
	// ShortCode is the shortcut trigger keyword.
	ShortCode string `json:"short_code"`
	// Content is the expanded message content.
	Content string `json:"content"`
	// Visibility sets who can use the canned response.
	Visibility *string `json:"visibility,omitempty"`
	// Files lists signed IDs of uploaded files to attach (up to 15).
	Files []string `json:"files,omitempty"`
}

// CannedResponseUpdate holds partial update fields for [CannedResponsesService.Update].
type CannedResponseUpdate struct {
	// ShortCode updates the shortcut trigger keyword.
	ShortCode *string `json:"short_code,omitempty"`
	// Content updates the expanded message content.
	Content *string `json:"content,omitempty"`
	// Visibility updates who can use the canned response.
	Visibility *string `json:"visibility,omitempty"`
	// Files replaces the list of attached file signed IDs.
	Files []string `json:"files,omitempty"`
}

// List lists all canned responses in accountID
// (GET /api/v1/accounts/{account_id}/canned_responses).
func (s *CannedResponsesService) List(ctx context.Context, accountID int64) ([]CannedResponse, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return nil, nil, err
	}
	var out []CannedResponse
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "canned_responses"},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// Create creates a canned response in accountID
// (POST /api/v1/accounts/{account_id}/canned_responses).
// This write operation is never retried automatically on failure.
func (s *CannedResponsesService) Create(ctx context.Context, accountID int64, in CannedResponseCreate) (CannedResponse, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return CannedResponse{}, nil, err
	}
	var out CannedResponse
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "canned_responses"},
		body:         in,
	}, &out)
	if err != nil {
		return CannedResponse{}, resp, err
	}
	return out, resp, nil
}

// Update modifies cannedResponseID
// (PATCH /api/v1/accounts/{account_id}/canned_responses/{id}).
// This write operation is never retried automatically on failure.
func (s *CannedResponsesService) Update(ctx context.Context, accountID, cannedResponseID int64, in CannedResponseUpdate) (CannedResponse, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return CannedResponse{}, nil, err
	}
	idSeg, err := formatID("canned_response_id", cannedResponseID)
	if err != nil {
		return CannedResponse{}, nil, err
	}
	var out CannedResponse
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "canned_responses", idSeg},
		body:         in,
	}, &out)
	if err != nil {
		return CannedResponse{}, resp, err
	}
	return out, resp, nil
}

// Delete removes cannedResponseID
// (DELETE /api/v1/accounts/{account_id}/canned_responses/{id}).
// WARNING: This destructive operation deletes the canned response and is never
// retried automatically on failure.
func (s *CannedResponsesService) Delete(ctx context.Context, accountID, cannedResponseID int64) (*Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return nil, err
	}
	idSeg, err := formatID("canned_response_id", cannedResponseID)
	if err != nil {
		return nil, err
	}
	return s.transport.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "canned_responses", idSeg},
	}, nil)
}
