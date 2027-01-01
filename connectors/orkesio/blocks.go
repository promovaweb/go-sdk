package orkesio

import (
	"context"
	"net/http"
)

// BlocksService manages blocked contacts on the WhatsApp account.
type BlocksService struct {
	// client is the parent HTTP client.
	client *Client
}

// BlockContactParams configures [BlocksService.Block].
type BlockContactParams struct {
	// ContactID is the phone number or JID of the contact to block.
	ContactID string `json:"contact_id"`
}

// blocksListResponse models the wire response of /blocks routes.
type blocksListResponse struct {
	// Blocks holds the list of blocked contact identifiers.
	Blocks []string `json:"blocks"`
}

// List returns all blocked contacts (GET /blocks).
func (s *BlocksService) List(ctx context.Context) ([]string, *Response, error) {
	var out blocksListResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"blocks"},
		auth:         authInbox,
	}, &out)
	return out.Blocks, resp, err
}

// Block blocks a contact (PUT /blocks). This operation is never retried
// automatically.
func (s *BlocksService) Block(ctx context.Context, params BlockContactParams) ([]string, *Response, error) {
	var out blocksListResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"blocks"},
		body:         params,
		auth:         authInbox,
	}, &out)
	return out.Blocks, resp, err
}

// Unblock unblocks a contact (DELETE /blocks/{contact_id}). This operation is
// never retried automatically.
func (s *BlocksService) Unblock(ctx context.Context, contactID string) ([]string, *Response, error) {
	var out blocksListResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"blocks", contactID},
		auth:         authInbox,
	}, &out)
	return out.Blocks, resp, err
}
