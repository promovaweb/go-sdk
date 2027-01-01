package mautic

import (
	"context"
	"iter"
	"net/url"
	"strconv"
)

// Sort directions accepted by Mautic list endpoints.
const (
	// OrderAsc sorts list results in ascending order.
	OrderAsc = "asc"
	// OrderDesc sorts list results in descending order.
	OrderDesc = "desc"
)

// Page holds a single offset-paginated page of items returned by a Mautic REST
// API v1 list endpoint.
type Page[T any] struct {
	// Total is the total number of matching items reported by Mautic.
	Total int
	// Items contains the resources returned in this page, in deterministic order.
	Items []T
}

// ListOptions configures offset pagination, search, sorting, and filtering for
// Mautic REST API v1 list endpoints.
type ListOptions struct {
	// Search is a Mautic search expression (for example, "email:user@example.com").
	Search string
	// Start is the zero-based row offset for pagination.
	Start int
	// Limit is the maximum number of items requested per page. Zero uses the
	// Mautic server default.
	Limit int
	// OrderBy is the column name used to sort results (for example, "date_modified").
	OrderBy string
	// OrderByDir is the sort direction ([OrderAsc] or [OrderDesc]).
	OrderByDir string
	// PublishedOnly filters results to published entities when set.
	PublishedOnly *bool
	// Minimal requests compact entity representations when set.
	Minimal *bool
	// Extra carries optional additional query parameters for endpoint-specific filters.
	Extra url.Values
}

// toQuery encodes o into URL query parameters.
func (o ListOptions) toQuery() url.Values {
	q := url.Values{}
	for k, vals := range o.Extra {
		for _, v := range vals {
			q.Add(k, v)
		}
	}
	if o.Search != "" {
		q.Set("search", o.Search)
	}
	if o.Start > 0 {
		q.Set("start", strconv.Itoa(o.Start))
	}
	if o.Limit > 0 {
		q.Set("limit", strconv.Itoa(o.Limit))
	}
	if o.OrderBy != "" {
		q.Set("orderBy", o.OrderBy)
	}
	if o.OrderByDir != "" {
		q.Set("orderByDir", o.OrderByDir)
	}
	if o.PublishedOnly != nil {
		if *o.PublishedOnly {
			q.Set("publishedOnly", "true")
		} else {
			q.Set("publishedOnly", "false")
		}
	}
	if o.Minimal != nil {
		if *o.Minimal {
			q.Set("minimal", "true")
		} else {
			q.Set("minimal", "false")
		}
	}
	return q
}

// paginate returns an [iter.Seq2] iterator that walks all offset pages produced
// by fetch, stopping when a page returns zero items, when all [Page.Total]
// items have been yielded, or when the caller breaks out of the loop.
func paginate[T any](
	ctx context.Context,
	opts ListOptions,
	fetch func(context.Context, ListOptions) (Page[T], error),
) iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		var zero T
		cur := opts
		for {
			page, err := fetch(ctx, cur)
			if err != nil {
				yield(zero, err)
				return
			}
			if len(page.Items) == 0 {
				return
			}
			for _, item := range page.Items {
				if !yield(item, nil) {
					return
				}
			}
			cur.Start += len(page.Items)
			if page.Total > 0 && cur.Start >= page.Total {
				return
			}
			if cur.Limit > 0 && len(page.Items) < cur.Limit {
				return
			}
			if page.Total == 0 && cur.Limit == 0 {
				return
			}
		}
	}
}
