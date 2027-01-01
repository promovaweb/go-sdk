package chatwoot

import (
	"context"
	"iter"
	"net/url"
	"strconv"
)

// Page holds a single page of items returned by a page-numbered list endpoint.
type Page[T any] struct {
	// Items contains the resources returned in this page.
	Items []T `json:"items"`
	// Page is the 1-based page number of this result.
	Page int `json:"page"`
	// TotalCount is the total number of matching items reported by the server,
	// when available.
	TotalCount int `json:"total_count,omitempty"`
	// HasMore reports whether another page may exist after this one.
	HasMore bool `json:"has_more"`
}

// PageOptions configures 1-based page pagination for list endpoints.
type PageOptions struct {
	// Page is the 1-based page number to request. Values <= 0 request page 1.
	Page int
}

// applyPage sets the "page" query parameter when page > 0.
func applyPage(q url.Values, page int) {
	if page > 0 {
		q.Set("page", strconv.Itoa(page))
	}
}

// paginatePages returns an [iter.Seq2] iterator that walks all pages produced
// by fetch starting from startPage (defaulting to 1 when <= 0), stopping when
// a page returns no items or reports HasMore == false.
func paginatePages[T any](
	ctx context.Context,
	startPage int,
	fetch func(context.Context, int) (Page[T], error),
) iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		var zero T
		pageNum := startPage
		if pageNum < 1 {
			pageNum = 1
		}
		for {
			page, err := fetch(ctx, pageNum)
			if err != nil {
				yield(zero, err)
				return
			}
			for _, item := range page.Items {
				if !yield(item, nil) {
					return
				}
			}
			if !page.HasMore || len(page.Items) == 0 {
				return
			}
			pageNum++
		}
	}
}
