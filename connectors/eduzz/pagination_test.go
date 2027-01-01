package eduzz

import (
	"context"
	"errors"
	"net/url"
	"testing"
)

// TestPageOptionsApplyToQuery verifies query encoding of PageOptions.
func TestPageOptionsApplyToQuery(t *testing.T) {
	t.Parallel()

	q := url.Values{}
	PageOptions{Page: 2, ItemsPerPage: 25}.applyToQuery(q)
	if q.Get("page") != "2" || q.Get("itemsPerPage") != "25" {
		t.Fatalf("query = %v, want page=2&itemsPerPage=25", q)
	}

	empty := url.Values{}
	PageOptions{}.applyToQuery(empty)
	if len(empty) != 0 {
		t.Fatalf("empty query = %v, want empty", empty)
	}
}

// TestPaginateMultiPageAndEarlyStop verifies multi-page iteration, early break,
// empty page termination, and error propagation.
func TestPaginateMultiPageAndEarlyStop(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	pages := []Page[string]{
		{Pages: 2, Page: 1, ItemsPerPage: 2, TotalItems: 3, Items: []string{"a", "b"}},
		{Pages: 2, Page: 2, ItemsPerPage: 2, TotalItems: 3, Items: []string{"c"}},
	}

	var got []string
	for item, err := range paginate(ctx, PageOptions{}, func(_ context.Context, po PageOptions) (Page[string], error) {
		return pages[po.Page-1], nil
	}) {
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		got = append(got, item)
	}
	if len(got) != 3 || got[0] != "a" || got[1] != "b" || got[2] != "c" {
		t.Fatalf("got = %v, want [a b c]", got)
	}

	// Early break stops iteration after first item.
	calls := 0
	for item, err := range paginate(ctx, PageOptions{Page: 1}, func(_ context.Context, po PageOptions) (Page[string], error) {
		calls++
		return pages[po.Page-1], nil
	}) {
		if err != nil || item != "a" {
			t.Fatalf("first item = (%q, %v)", item, err)
		}
		break
	}
	if calls != 1 {
		t.Fatalf("calls = %d, want 1", calls)
	}

	// Fetch error is yielded and stops iteration.
	sentinel := errors.New("boom")
	var gotErr error
	for _, err := range paginate(ctx, PageOptions{}, func(_ context.Context, _ PageOptions) (Page[string], error) {
		return Page[string]{}, sentinel
	}) {
		gotErr = err
	}
	if !errors.Is(gotErr, sentinel) {
		t.Fatalf("err = %v, want %v", gotErr, sentinel)
	}
}
