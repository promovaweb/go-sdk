package eduzz

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
)

// SafeVideoService provides access to SafeVideo media endpoints under
// /safevideo/v1.
type SafeVideoService struct {
	// client is the owning Eduzz API client.
	client *Client
}

// SafeVideoSource describes the original uploaded file of a [SafeVideoMedia].
type SafeVideoSource struct {
	// Filename is the uploaded file name.
	Filename string `json:"filename"`
	// Size is the file size in bytes.
	Size int64 `json:"size"`
	// Width is the video width in pixels.
	Width int `json:"width"`
	// Height is the video height in pixels.
	Height int `json:"height"`
}

// SafeVideoResolution describes one encoded video resolution.
type SafeVideoResolution struct {
	// Width is the output width in pixels.
	Width int `json:"width"`
	// Height is the output height in pixels.
	Height int `json:"height"`
}

// SafeVideoEncoded describes one encoded rendition of a [SafeVideoMedia].
type SafeVideoEncoded struct {
	// Format is the container or streaming format.
	Format string `json:"format"`
	// Codec is the video codec.
	Codec string `json:"codec"`
	// Size is the encoded size in bytes.
	Size int64 `json:"size"`
	// Resolutions lists the available output resolutions.
	Resolutions []SafeVideoResolution `json:"resolutions"`
}

// SafeVideoMedia is the central SafeVideo media type returned by ListMedias
// and GetMedia.
type SafeVideoMedia struct {
	// ID is the media identifier.
	ID string `json:"id"`
	// Key is the media UUID key.
	Key string `json:"key"`
	// UserID is the owning user identifier (returned by GetMedia).
	UserID string `json:"userId,omitempty"`
	// UserEmail is the owning user email (returned by GetMedia).
	UserEmail string `json:"userEmail,omitempty"`
	// Title is the media title.
	Title string `json:"title"`
	// Filename is the original filename (returned by GetMedia).
	Filename string `json:"filename,omitempty"`
	// Status is the encoding/processing status.
	Status string `json:"status"`
	// Duration is the media duration in seconds.
	Duration int `json:"duration"`
	// Order is the display order (returned by GetMedia).
	Order int `json:"order,omitempty"`
	// Tags lists media tags (returned by GetMedia).
	Tags []string `json:"tags,omitempty"`
	// Storage identifies the storage backend (returned by GetMedia).
	Storage string `json:"storage,omitempty"`
	// DeletedAt is the deletion timestamp, if soft-deleted.
	DeletedAt string `json:"deletedAt,omitempty"`
	// Description is the media description (returned by GetMedia).
	Description string `json:"description,omitempty"`
	// CreatedAt is when the media was created.
	CreatedAt string `json:"createdAt"`
	// UpdatedAt is when the media was last updated.
	UpdatedAt string `json:"updatedAt"`
	// Thumbnail is the thumbnail image URL (returned by ListMedias).
	Thumbnail string `json:"thumbnail,omitempty"`
	// Source holds original upload metadata (returned by GetMedia).
	Source *SafeVideoSource `json:"source,omitzero"`
	// Encoded lists encoded renditions (returned by GetMedia).
	Encoded []SafeVideoEncoded `json:"encoded,omitempty"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// ListSafeVideoMediasOptions filters GET /safevideo/v1/medias.
type ListSafeVideoMediasOptions struct {
	// ID filters by media ID.
	ID string
	// Title filters by media title.
	Title string
	// Type filters by media type.
	Type string
}

// toQuery encodes opts into URL query parameters.
func (o ListSafeVideoMediasOptions) toQuery() url.Values {
	q := url.Values{}
	if o.ID != "" {
		q.Set("id", o.ID)
	}
	if o.Title != "" {
		q.Set("title", o.Title)
	}
	if o.Type != "" {
		q.Set("type", o.Type)
	}
	return q
}

// ListMedias lists producer medias (GET /safevideo/v1/medias).
func (s *SafeVideoService) ListMedias(ctx context.Context, opts ListSafeVideoMediasOptions) ([]SafeVideoMedia, *Response, error) {
	var out []SafeVideoMedia
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"safevideo", "v1", "medias"},
		query:        opts.toQuery(),
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// GetMedia returns details for a single media (GET /safevideo/v1/medias/{id}).
func (s *SafeVideoService) GetMedia(ctx context.Context, id string) (SafeVideoMedia, *Response, error) {
	if err := validatePathSegment(id); err != nil {
		return SafeVideoMedia{}, nil, err
	}
	var out SafeVideoMedia
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"safevideo", "v1", "medias", id},
	}, &out)
	if err != nil {
		return SafeVideoMedia{}, resp, err
	}
	return out, resp, nil
}

// UpdateSafeVideoMediaInput is the request payload for
// PUT /safevideo/v1/medias/{id}.
type UpdateSafeVideoMediaInput struct {
	// Title is the new media title.
	Title string `json:"title"`
	// Description is the new media description.
	Description string `json:"description"`
}

// UpdateMedia updates a media's title and description
// (PUT /safevideo/v1/medias/{id}).
//
// This operation mutates media metadata and is never retried automatically.
func (s *SafeVideoService) UpdateMedia(ctx context.Context, id string, in UpdateSafeVideoMediaInput) (*Response, error) {
	if err := validatePathSegment(id); err != nil {
		return nil, err
	}
	return s.client.do(ctx, requestOptions{
		method:        http.MethodPut,
		pathSegments:  []string{"safevideo", "v1", "medias", id},
		body:          in,
		sideEffecting: true,
	}, nil)
}

// DeleteMedia deletes a media by ID (DELETE /safevideo/v1/medias/{id}).
//
// This operation permanently deletes data and is never retried automatically.
func (s *SafeVideoService) DeleteMedia(ctx context.Context, id string) (*Response, error) {
	if err := validatePathSegment(id); err != nil {
		return nil, err
	}
	return s.client.do(ctx, requestOptions{
		method:        http.MethodDelete,
		pathSegments:  []string{"safevideo", "v1", "medias", id},
		sideEffecting: true,
	}, nil)
}

// SafeVideoLink represents an embed link returned by SafeVideo embed and
// domain endpoints.
type SafeVideoLink struct {
	// Link is the embed URL.
	Link string `json:"link"`
}

// GetMediaEmbed returns the embed link for a media
// (GET /safevideo/v1/medias/{id}/embed).
func (s *SafeVideoService) GetMediaEmbed(ctx context.Context, id string) (SafeVideoLink, *Response, error) {
	if err := validatePathSegment(id); err != nil {
		return SafeVideoLink{}, nil, err
	}
	var out SafeVideoLink
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"safevideo", "v1", "medias", id, "embed"},
	}, &out)
	if err != nil {
		return SafeVideoLink{}, resp, err
	}
	return out, resp, nil
}

// SetSafeVideoDomainsInput is the request payload for
// PUT /safevideo/v1/medias/{id}/domains.
type SetSafeVideoDomainsInput struct {
	// Domains lists the allowed embed domain URIs.
	Domains []string `json:"domains"`
}

// SetMediaDomains configures the allowed embed domains for a media
// (PUT /safevideo/v1/medias/{id}/domains).
//
// This operation mutates access restrictions and is never retried automatically.
func (s *SafeVideoService) SetMediaDomains(ctx context.Context, id string, in SetSafeVideoDomainsInput) (SafeVideoLink, *Response, error) {
	if err := validatePathSegment(id); err != nil {
		return SafeVideoLink{}, nil, err
	}
	var out SafeVideoLink
	resp, err := s.client.do(ctx, requestOptions{
		method:        http.MethodPut,
		pathSegments:  []string{"safevideo", "v1", "medias", id, "domains"},
		body:          in,
		sideEffecting: true,
	}, &out)
	if err != nil {
		return SafeVideoLink{}, resp, err
	}
	return out, resp, nil
}

// DeleteMediaDomains removes allowed domain restrictions for a media
// (DELETE /safevideo/v1/medias/{id}/domains).
//
// This operation permanently deletes domain restrictions and is never retried
// automatically.
func (s *SafeVideoService) DeleteMediaDomains(ctx context.Context, id string) (*Response, error) {
	if err := validatePathSegment(id); err != nil {
		return nil, err
	}
	return s.client.do(ctx, requestOptions{
		method:        http.MethodDelete,
		pathSegments:  []string{"safevideo", "v1", "medias", id, "domains"},
		sideEffecting: true,
	}, nil)
}
