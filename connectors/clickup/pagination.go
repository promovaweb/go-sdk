package clickup

import (
	"context"
	"errors"
	"iter"
)

// CursorPage holds a single page of items returned by a ClickUp API v3
// cursor-paginated list endpoint.
type CursorPage[T any] struct {
	// Items contains the resources returned in this page.
	Items []T `json:"data"`
	// NextCursor is the opaque cursor to request the next page, or empty when no
	// further pages exist.
	NextCursor string `json:"next_cursor,omitempty"`
}

// ListOptions configures opaque cursor pagination for ClickUp API v3 endpoints.
type ListOptions struct {
	// Limit is the maximum number of items requested per page. Zero uses the
	// server default.
	Limit int
	// Cursor is the opaque pagination cursor from a previous response.
	Cursor string
}

// CommentCursor holds the dual cursor required by ClickUp API v2 comment
// endpoints (start timestamp in milliseconds plus start_id of the oldest
// comment returned).
type CommentCursor struct {
	// Start is the Unix epoch millisecond timestamp of the oldest comment from
	// the previous page.
	Start EpochMillis
	// StartID is the identifier of the oldest comment from the previous page.
	StartID StringID
}

// paginateCursor returns an [iter.Seq2] iterator that walks all pages produced
// by fetch using an opaque cursor, stopping when nextCursor is empty or the
// caller stops iterating. It guards against infinite loops by returning an
// error if the server repeats a previously seen cursor.
func paginateCursor[T any](
	ctx context.Context,
	initialCursor string,
	fetch func(context.Context, string) ([]T, string, error),
) iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		var zero T
		seen := make(map[string]struct{})
		if initialCursor != "" {
			seen[initialCursor] = struct{}{}
		}
		cursor := initialCursor
		for {
			items, nextCursor, err := fetch(ctx, cursor)
			if err != nil {
				yield(zero, err)
				return
			}
			for _, item := range items {
				if !yield(item, nil) {
					return
				}
			}
			if nextCursor == "" {
				return
			}
			if _, repeated := seen[nextCursor]; repeated {
				yield(zero, errors.New("clickup: pagination cursor repeated"))
				return
			}
			seen[nextCursor] = struct{}{}
			cursor = nextCursor
		}
	}
}

// paginatePages returns an [iter.Seq2] iterator for ClickUp API v2 0-based
// page endpoints (such as tasks and view tasks) that report completion via
// last_page or an empty page.
func paginatePages[T any](
	ctx context.Context,
	startPage int,
	fetch func(context.Context, int) ([]T, bool, error),
) iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		var zero T
		for page := startPage; ; page++ {
			items, lastPage, err := fetch(ctx, page)
			if err != nil {
				yield(zero, err)
				return
			}
			for _, item := range items {
				if !yield(item, nil) {
					return
				}
			}
			if lastPage || len(items) == 0 {
				return
			}
		}
	}
}

// paginateComments returns an [iter.Seq2] iterator for ClickUp API v2 comment
// endpoints using the dual (start, start_id) cursor derived from the oldest
// comment on each page. It guards against repeated cursor pairs.
func paginateComments[T any](
	ctx context.Context,
	initial CommentCursor,
	fetch func(context.Context, CommentCursor) ([]T, error),
	cursorOf func(T) CommentCursor,
) iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		var zero T
		seen := make(map[CommentCursor]struct{})
		if initial.Start > 0 || initial.StartID != "" {
			seen[initial] = struct{}{}
		}
		cur := initial
		for {
			items, err := fetch(ctx, cur)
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
			next := cursorOf(items[len(items)-1])
			if next.Start == 0 || next.StartID == "" {
				return
			}
			if _, repeated := seen[next]; repeated {
				yield(zero, errors.New("clickup: comment pagination cursor repeated"))
				return
			}
			seen[next] = struct{}{}
			cur = next
		}
	}
}
