package asaas

import (
	"context"
	"errors"
	"fmt"
	"iter"
	"net/url"
	"strconv"
)

// Pagination defaults and limits documented by the Asaas API.
const (
	// MaxListLimit is the maximum number of items per page accepted by Asaas
	// list endpoints.
	MaxListLimit = 100
	// DefaultMaxPages is the default safety cap on pages fetched in a single
	// iterator run when [ListOptions.MaxPages] is zero.
	DefaultMaxPages = 10000
)

var (
	// ErrNoProgress is returned by list iterators when the server reports
	// HasMore=true on an empty page, preventing an infinite loop.
	ErrNoProgress = errors.New("asaas: pagination made no progress")
	// ErrTooManyPages is returned by list iterators when iteration reaches
	// [ListOptions.MaxPages] (or [DefaultMaxPages]) without observing
	// HasMore=false.
	ErrTooManyPages = errors.New("asaas: pagination exceeded max pages")
)

// ListOptions configures offset/limit pagination for Asaas list endpoints.
type ListOptions struct {
	// Limit is the maximum number of items requested per page (1 to 100). Zero
	// uses the Asaas default (10) and is omitted from the query string.
	Limit int
	// Offset is the zero-based index of the first item to return.
	Offset int
	// MaxPages caps the number of pages fetched by an All iterator before
	// returning [ErrTooManyPages]. Zero uses [DefaultMaxPages].
	MaxPages int
}

// validate checks that o contains valid non-negative pagination parameters
// within the Asaas API bounds.
func (o ListOptions) validate() error {
	if o.Limit < 0 || o.Limit > MaxListLimit {
		return fmt.Errorf("asaas: limit must be between 0 and %d", MaxListLimit)
	}
	if o.Offset < 0 {
		return errors.New("asaas: offset must be non-negative")
	}
	if o.MaxPages < 0 {
		return errors.New("asaas: max pages must be non-negative")
	}
	return nil
}

// toQuery encodes o into URL query parameters, omitting zero values.
func (o ListOptions) toQuery() (url.Values, error) {
	if err := o.validate(); err != nil {
		return nil, err
	}
	q := url.Values{}
	if o.Limit > 0 {
		q.Set("limit", strconv.Itoa(o.Limit))
	}
	if o.Offset > 0 {
		q.Set("offset", strconv.Itoa(o.Offset))
	}
	return q, nil
}

// Page holds a single offset-paginated response from the Asaas API.
type Page[T any] struct {
	// Object is the Asaas envelope type (typically "list").
	Object string `json:"object"`
	// HasMore reports whether more items are available after this page.
	HasMore bool `json:"hasMore"`
	// TotalCount is the total number of items matching the query.
	TotalCount int `json:"totalCount"`
	// Limit is the page size applied by the server.
	Limit int `json:"limit"`
	// Offset is the zero-based starting position of this page.
	Offset int `json:"offset"`
	// Data holds the items returned in this page.
	Data []T `json:"data"`
}

// paginate returns a lazy [iter.Seq2] iterator that fetches pages via fetch
// starting at opts, advancing Offset by len(page.Data) while HasMore is true.
// An empty page with HasMore=true yields [ErrNoProgress], and exceeding
// MaxPages yields [ErrTooManyPages]. Errors are yielded at most once.
func paginate[T any](
	ctx context.Context,
	opts ListOptions,
	fetch func(context.Context, ListOptions) (Page[T], error),
) iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		var zero T
		if ctx == nil {
			yield(zero, errors.New("asaas: context must not be nil"))
			return
		}
		if err := opts.validate(); err != nil {
			yield(zero, err)
			return
		}

		maxPages := opts.MaxPages
		if maxPages == 0 {
			maxPages = DefaultMaxPages
		}

		cur := opts
		pages := 0
		for {
			if err := ctx.Err(); err != nil {
				yield(zero, err)
				return
			}
			page, err := fetch(ctx, cur)
			if err != nil {
				yield(zero, err)
				return
			}
			pages++

			for _, item := range page.Data {
				if !yield(item, nil) {
					return
				}
			}
			if len(page.Data) == 0 {
				if page.HasMore {
					yield(zero, ErrNoProgress)
				}
				return
			}
			if !page.HasMore {
				return
			}
			if pages >= maxPages {
				yield(zero, ErrTooManyPages)
				return
			}
			cur.Offset += len(page.Data)
		}
	}
}
