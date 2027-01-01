package hubspot

import (
	"context"
	"errors"
	"iter"
	"net/url"
	"strconv"
)

// MaxSearchResults is the hard maximum number of results HubSpot's CRM Search
// API can return for a single query.
const MaxSearchResults = 10000

// ErrSearchLimitReached is returned by search iterators when the HubSpot CRM
// Search API reaches its 10,000-result cap and more results exist beyond the
// cap.
var ErrSearchLimitReached = errors.New("hubspot: search reached 10000 result limit")

// Paging holds cursor pagination links returned by HubSpot list and search
// endpoints.
type Paging struct {
	// Next holds the cursor and link for the next page, if any.
	Next *PagingLink `json:"next,omitzero"`
	// Prev holds the cursor and link for the previous page, if any.
	Prev *PrevPagingLink `json:"prev,omitzero"`
}

// PagingLink represents the next-page cursor returned by HubSpot.
type PagingLink struct {
	// After is the opaque cursor passed as the "after" parameter to fetch the
	// next page.
	After string `json:"after"`
	// Link is the optional URL for the next page.
	Link string `json:"link,omitzero"`
}

// PrevPagingLink represents the previous-page cursor returned by HubSpot.
type PrevPagingLink struct {
	// Before is the opaque cursor for the previous page.
	Before string `json:"before"`
	// Link is the optional URL for the previous page.
	Link string `json:"link,omitzero"`
}

// Page holds a single page of items returned by a HubSpot cursor-paginated
// list endpoint.
type Page[T any] struct {
	// Results contains the resources returned in this page.
	Results []T `json:"results"`
	// Paging holds cursor links for subsequent or previous pages.
	Paging *Paging `json:"paging,omitzero"`
}

// NextCursor returns the next-page "after" cursor, or empty when no further
// pages exist.
func (p Page[T]) NextCursor() string {
	if p.Paging == nil || p.Paging.Next == nil {
		return ""
	}
	return p.Paging.Next.After
}

// ListOptions configures cursor pagination for list endpoints.
type ListOptions struct {
	// Limit is the maximum number of items requested per page (up to 100 on
	// most HubSpot endpoints). Zero uses the server default.
	Limit int
	// After is the opaque pagination cursor from a previous [Page.NextCursor].
	After string
}

// toQuery encodes opts into URL query parameters using HubSpot's "limit" and
// "after" names.
func (o ListOptions) toQuery() url.Values {
	q := url.Values{}
	if o.Limit > 0 {
		q.Set("limit", strconv.Itoa(o.Limit))
	}
	if o.After != "" {
		q.Set("after", o.After)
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
		if opts.After != "" {
			seen[opts.After] = struct{}{}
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
			next := page.NextCursor()
			if next == "" {
				return
			}
			if _, repeated := seen[next]; repeated {
				yield(zero, errors.New("hubspot: pagination cursor repeated"))
				return
			}
			seen[next] = struct{}{}
			cur.After = next
		}
	}
}
