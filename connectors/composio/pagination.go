package composio

import (
	"context"
	"errors"
	"iter"
	"net/url"
	"strconv"
)

// Page holds a single page of items returned by a cursor-paginated Composio
// list endpoint.
type Page[T any] struct {
	// Items contains the resources returned in this page.
	Items []T `json:"items"`
	// NextCursor is the opaque cursor to request the next page, or empty when no
	// further pages exist.
	NextCursor string `json:"next_cursor,omitzero"`
	// CurrentPage is the 1-based page number returned by the server, if present.
	CurrentPage int `json:"current_page,omitzero"`
	// TotalItems is the total number of matching items reported by the server.
	TotalItems int `json:"total_items,omitzero"`
	// TotalPages is the total number of pages reported by the server.
	TotalPages int `json:"total_pages,omitzero"`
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
				yield(zero, errors.New("composio: pagination cursor repeated"))
				return
			}
			seen[page.NextCursor] = struct{}{}
			cur.Cursor = page.NextCursor
		}
	}
}
