package brevo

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
	NextCursor string `json:"next_cursor,omitzero"`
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
				yield(zero, errors.New("brevo: pagination cursor repeated"))
				return
			}
			seen[page.NextCursor] = struct{}{}
			cur.Cursor = page.NextCursor
		}
	}
}

// paginateOffset returns an [iter.Seq2] iterator for offset-paginated Brevo
// endpoints. It starts at startOffset, calls fetch with (limit, offset), and
// stops when fetch returns no items, fewer items than limit (when limit > 0),
// or when offset reaches totalCount (when totalCount > 0).
func paginateOffset[T any](
	ctx context.Context,
	limit int64,
	startOffset int64,
	fetch func(ctx context.Context, limit, offset int64) ([]T, int64, error),
) iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		var zero T
		offset := startOffset
		for {
			items, totalCount, err := fetch(ctx, limit, offset)
			if err != nil {
				yield(zero, err)
				return
			}
			if len(items) == 0 {
				return
			}
			for _, item := range items {
				if !yield(item, nil) {
					return
				}
			}
			offset += int64(len(items))
			if totalCount > 0 && offset >= totalCount {
				return
			}
			if limit > 0 && int64(len(items)) < limit {
				return
			}
		}
	}
}
