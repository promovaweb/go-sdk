package eduzz

import (
	"context"
	"iter"
	"net/url"
	"strconv"
)

// Page holds a single page of items returned by a page-numbered Eduzz list
// endpoint.
type Page[T any] struct {
	// Pages is the total number of available pages.
	Pages int `json:"pages"`
	// Page is the current 1-based page number.
	Page int `json:"page"`
	// ItemsPerPage is the number of items requested per page.
	ItemsPerPage int `json:"itemsPerPage"`
	// TotalItems is the total number of matching items across all pages.
	TotalItems int `json:"totalItems"`
	// Items contains the resources returned in this page.
	Items []T `json:"items"`
}

// PageOptions configures 1-based page pagination for list endpoints.
type PageOptions struct {
	// Page is the 1-based page number to request. Zero uses the server default.
	Page int
	// ItemsPerPage is the maximum number of items per page. Zero uses the server
	// default.
	ItemsPerPage int
}

// applyToQuery writes non-zero pagination parameters into q.
func (o PageOptions) applyToQuery(q url.Values) {
	if o.Page > 0 {
		q.Set("page", strconv.Itoa(o.Page))
	}
	if o.ItemsPerPage > 0 {
		q.Set("itemsPerPage", strconv.Itoa(o.ItemsPerPage))
	}
}

// paginate returns an [iter.Seq2] iterator that walks all pages produced by
// fetch, stopping when the last page is reached, an empty page is returned, or
// the caller stops iterating.
func paginate[T any](
	ctx context.Context,
	start PageOptions,
	fetch func(context.Context, PageOptions) (Page[T], error),
) iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		var zero T
		cur := start
		if cur.Page <= 0 {
			cur.Page = 1
		}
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
			if len(page.Items) == 0 || (page.Pages > 0 && cur.Page >= page.Pages) || page.Pages == 0 {
				return
			}
			cur.Page++
		}
	}
}
