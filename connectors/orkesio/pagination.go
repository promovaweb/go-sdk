package orkesio

import (
	"context"
	"errors"
	"iter"
	"net/url"
	"strconv"
)

// Page holds a single page of items returned by a cursor-paginated list
// endpoint.
type Page[T any] struct {
	// Items contains the resources returned in this page.
	Items []T `json:"items"`
	// NextCursor is the opaque cursor to request the next page, or empty when no
	// further pages exist.
	NextCursor string `json:"next_cursor,omitempty"`
	// Total holds the total matching item count when returned by the endpoint
	// (for example, when total=true on GET /chats, GET /leads, GET /contacts/list,
	// or on GET /groups).
	Total *int `json:"total,omitempty"`
	// TotalCapped reports whether Total was capped at the server maximum.
	TotalCapped bool `json:"total_capped,omitempty"`
}

// ListOptions configures cursor pagination for list endpoints.
type ListOptions struct {
	// Limit is the maximum number of items requested per page. Zero uses the
	// server default.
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
			for _, item := range page.Items {
				if !yield(item, nil) {
					return
				}
			}
			if page.NextCursor == "" {
				return
			}
			if _, repeated := seen[page.NextCursor]; repeated {
				yield(zero, errors.New("orkesio: pagination cursor repeated"))
				return
			}
			seen[page.NextCursor] = struct{}{}
			cur.Cursor = page.NextCursor
		}
	}
}
