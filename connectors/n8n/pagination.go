package n8n

import (
	"context"
	"errors"
	"iter"
	"net/url"
	"strconv"
)

// maxPageLimit is the maximum page size accepted by n8n cursor-paginated list
// endpoints.
const maxPageLimit = 250

// Page holds a single page of items returned by a cursor-paginated n8n Public
// API list endpoint.
type Page[T any] struct {
	// Data contains the resources returned in this page.
	Data []T `json:"data"`
	// NextCursor is the opaque cursor to request the next page, or empty when no
	// further pages exist.
	NextCursor string `json:"nextCursor,omitempty"`
}

// ListOptions configures cursor pagination for list endpoints.
type ListOptions struct {
	// Limit is the maximum number of items requested per page (1 to 250). Zero
	// uses the server default (typically 100).
	Limit int
	// Cursor is the opaque pagination cursor from a previous [Page.NextCursor].
	Cursor string
}

// toQuery encodes opts into URL query parameters.
func (o ListOptions) toQuery() url.Values {
	q := url.Values{}
	if o.Limit > 0 {
		q.Set("limit", strconv.Itoa(o.Limit))
	}
	if o.Cursor != "" {
		q.Set("cursor", o.Cursor)
	}
	return q
}

// validate checks that Limit is within the n8n API bounds when non-zero.
func (o ListOptions) validate() error {
	if o.Limit < 0 || o.Limit > maxPageLimit {
		return errors.New("n8n: limit must be between 1 and 250")
	}
	return nil
}

// paginate returns an [iter.Seq2] iterator that walks all pages produced by
// fetch, stopping when [Page.NextCursor] is empty or the caller stops
// iterating. It guards against infinite loops by returning an error if the
// server repeats any previously seen cursor.
func paginate[T any](
	ctx context.Context,
	opts ListOptions,
	fetch func(context.Context, ListOptions) (Page[T], error),
) iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		var zero T
		seen := make(map[string]struct{})
		if opts.Cursor != "" {
			seen[opts.Cursor] = struct{}{}
		}

		cur := opts
		for {
			page, err := fetch(ctx, cur)
			if err != nil {
				yield(zero, err)
				return
			}
			for _, item := range page.Data {
				if !yield(item, nil) {
					return
				}
			}
			if page.NextCursor == "" {
				return
			}
			if _, repeated := seen[page.NextCursor]; repeated {
				yield(zero, errors.New("n8n: pagination cursor repeated"))
				return
			}
			seen[page.NextCursor] = struct{}{}
			cur.Cursor = page.NextCursor
		}
	}
}
