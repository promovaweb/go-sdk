package n8n

import (
	"context"
	"iter"
	"net/http"
)

// TagsService provides CRUD operations on n8n tags.
type TagsService struct {
	// client is the owning SDK client.
	client *Client
}

// List returns a single page of tags.
func (s *TagsService) List(ctx context.Context, opts ListOptions) (Page[Tag], *Response, error) {
	if err := opts.validate(); err != nil {
		return Page[Tag]{}, nil, err
	}
	var out Page[Tag]
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"tags"}, opts.toQuery(), nil, &out)
	return out, resp, err
}

// All returns an iterator over all tags.
func (s *TagsService) All(ctx context.Context, opts ListOptions) iter.Seq2[Tag, error] {
	return paginate(ctx, opts, func(ctx context.Context, lo ListOptions) (Page[Tag], error) {
		page, _, err := s.List(ctx, lo)
		return page, err
	})
}

// tagWritePayload holds only the writable fields accepted by POST /tags and
// PUT /tags/{tagId} (excluding readOnly id, createdAt, updatedAt, and Extra).
type tagWritePayload struct {
	// Name is the tag display name.
	Name string `json:"name"`
}

// Create creates a new tag. Read-only fields and Extra on in are omitted.
func (s *TagsService) Create(ctx context.Context, in Tag, opts ...CallOption) (*Tag, *Response, error) {
	var out Tag
	resp, err := s.client.doAPI(ctx, http.MethodPost, []string{"tags"}, nil, tagWritePayload{Name: in.Name}, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// Get retrieves a tag by ID.
func (s *TagsService) Get(ctx context.Context, tagID string) (*Tag, *Response, error) {
	var out Tag
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"tags", tagID}, nil, nil, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// Update renames an existing tag. Read-only fields and Extra on in are omitted.
func (s *TagsService) Update(ctx context.Context, tagID string, in Tag, opts ...CallOption) (*Tag, *Response, error) {
	var out Tag
	resp, err := s.client.doAPI(ctx, http.MethodPut, []string{"tags", tagID}, nil, tagWritePayload{Name: in.Name}, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// Delete permanently deletes a tag. This operation deletes data and is never
// retried automatically unless [WithIdempotencyKey] is supplied.
func (s *TagsService) Delete(ctx context.Context, tagID string, opts ...CallOption) (*Tag, *Response, error) {
	var out Tag
	resp, err := s.client.doAPI(ctx, http.MethodDelete, []string{"tags", tagID}, nil, nil, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}
