package hotmart

import (
	"context"
	"errors"
	"iter"
	"net/url"
	"strconv"
)

// PageInfo holds cursor pagination metadata returned by Hotmart list endpoints.
type PageInfo struct {
	// TotalResults is the total number of matching items, when reported by the
	// endpoint.
	TotalResults int `json:"total_results,omitempty"`
	// NextPageToken is the opaque cursor for fetching the next page, or empty on
	// the last page.
	NextPageToken string `json:"next_page_token,omitempty"`
	// PrevPageToken is the opaque cursor for fetching the previous page, if any.
	PrevPageToken string `json:"prev_page_token,omitempty"`
	// ResultsPerPage is the number of results returned per page.
	ResultsPerPage int `json:"results_per_page,omitempty"`
}

// Page holds a single page of items returned by a cursor-paginated Hotmart
// list endpoint.
type Page[T any] struct {
	// Items contains the resources returned in this page.
	Items []T `json:"items"`
	// PageInfo holds pagination metadata including NextPageToken.
	PageInfo PageInfo `json:"page_info"`
}

// ListOptions configures cursor pagination and custom response field selection
// for Hotmart list endpoints.
type ListOptions struct {
	// MaxResults is the maximum number of items requested per page
	// ("max_results"). Zero uses the server default.
	MaxResults int
	// PageToken is the opaque cursor from a previous [PageInfo.NextPageToken]
	// ("page_token").
	PageToken string
	// Select is an optional comma-separated list of fields for Hotmart Custom
	// Response filtering ("select").
	Select string
}

// applyToQuery writes non-zero pagination and select options into q.
func (o ListOptions) applyToQuery(q url.Values) {
	if o.MaxResults > 0 {
		q.Set("max_results", strconv.Itoa(o.MaxResults))
	}
	if o.PageToken != "" {
		q.Set("page_token", o.PageToken)
	}
	if o.Select != "" {
		q.Set("select", o.Select)
	}
}

// paginate returns an [iter.Seq2] iterator that walks all pages produced by
// fetch, stopping when [PageInfo.NextPageToken] is empty or the caller stops
// iterating. It guards against infinite loops by returning an error if the
// server repeats any previously seen cursor.
func paginate[T any](
	ctx context.Context,
	initialToken string,
	fetch func(context.Context, string) (Page[T], error),
) iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		var zero T
		seen := make(map[string]struct{})
		if initialToken != "" {
			seen[initialToken] = struct{}{}
		}

		token := initialToken
		for {
			page, err := fetch(ctx, token)
			if err != nil {
				yield(zero, err)
				return
			}
			for _, item := range page.Items {
				if !yield(item, nil) {
					return
				}
			}
			next := page.PageInfo.NextPageToken
			if next == "" {
				return
			}
			if _, repeated := seen[next]; repeated {
				yield(zero, errors.New("hotmart: pagination cursor repeated"))
				return
			}
			seen[next] = struct{}{}
			token = next
		}
	}
}
