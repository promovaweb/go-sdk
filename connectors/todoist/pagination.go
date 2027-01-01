package todoist

import (
	"context"
	"errors"
	"iter"
	"net/url"
	"strconv"
)

// Page holds a single page of results returned by a cursor-paginated Todoist
// API v1 list endpoint.
type Page[T any] struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Results contains the resources returned in this page.
	Results []T `json:"results"`
	// NextCursor is the opaque cursor to request the next page, or empty when no
	// further pages exist.
	NextCursor string `json:"next_cursor,omitempty"`
}

// UnmarshalJSON decodes a [Page] while preserving unknown JSON fields.
func (p *Page[T]) UnmarshalJSON(data []byte) error {
	type alias Page[T]
	return unmarshalWithUnknown(data, (*alias)(p), &p.ExtraFields)
}

// MarshalJSON encodes p while preserving any unknown JSON fields.
func (p Page[T]) MarshalJSON() ([]byte, error) {
	type alias Page[T]
	return marshalWithUnknown(alias(p), p.ExtraFields)
}

// ListOptions configures cursor pagination for Todoist API v1 list endpoints.
// The API defaults to 50 items per page and accepts up to 200.
type ListOptions struct {
	// Limit is the maximum number of items requested per page (1..200). Zero
	// uses the server default (50).
	Limit int
	// Cursor is the opaque pagination cursor from a previous [Page.NextCursor].
	Cursor string
}

// applyQuery encodes opts into q when set.
func (o ListOptions) applyQuery(q url.Values) {
	if o.Limit > 0 {
		q.Set("limit", strconv.Itoa(o.Limit))
	}
	if o.Cursor != "" {
		q.Set("cursor", o.Cursor)
	}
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
			for _, item := range page.Results {
				if !yield(item, nil) {
					return
				}
			}
			if page.NextCursor == "" {
				return
			}
			if _, repeated := seen[page.NextCursor]; repeated {
				yield(zero, errors.New("todoist: pagination cursor repeated"))
				return
			}
			seen[page.NextCursor] = struct{}{}
			cur.Cursor = page.NextCursor
		}
	}
}
