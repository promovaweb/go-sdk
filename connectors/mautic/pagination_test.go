package mautic

import (
	"context"
	"errors"
	"net/url"
	"testing"
)

// TestListOptionsToQuery verifies query encoding for Mautic list options.
func TestListOptionsToQuery(t *testing.T) {
	q := ListOptions{
		Search:        "email:ada@example.com",
		Start:         10,
		Limit:         25,
		OrderBy:       "date_modified",
		OrderByDir:    OrderDesc,
		PublishedOnly: new(true),
		Minimal:       new(false),
		Extra:         url.Values{"custom": {"1"}},
	}.toQuery()

	for k, want := range map[string]string{
		"search":        "email:ada@example.com",
		"start":         "10",
		"limit":         "25",
		"orderBy":       "date_modified",
		"orderByDir":    "desc",
		"publishedOnly": "true",
		"minimal":       "false",
		"custom":        "1",
	} {
		if got := q.Get(k); got != want {
			t.Errorf("query[%q] = %q, want %q", k, got, want)
		}
	}

	q2 := ListOptions{PublishedOnly: new(false), Minimal: new(true)}.toQuery()
	if q2.Get("publishedOnly") != "false" || q2.Get("minimal") != "true" {
		t.Fatalf("unexpected bool query values: %v", q2)
	}
}

// TestPaginateOffset verifies offset pagination iteration and termination conditions.
func TestPaginateOffset(t *testing.T) {
	t.Run("walks multiple pages", func(t *testing.T) {
		pages := map[int]Page[int]{
			0: {Total: 5, Items: []int{1, 2}},
			2: {Total: 5, Items: []int{3, 4}},
			4: {Total: 5, Items: []int{5}},
		}
		var got []int
		for item, err := range paginate(context.Background(), ListOptions{Limit: 2}, func(_ context.Context, lo ListOptions) (Page[int], error) {
			return pages[lo.Start], nil
		}) {
			if err != nil {
				t.Fatalf("unexpected err: %v", err)
			}
			got = append(got, item)
		}
		if len(got) != 5 || got[4] != 5 {
			t.Fatalf("got = %v, want [1 2 3 4 5]", got)
		}
	})

	t.Run("early break stops iteration", func(t *testing.T) {
		calls := 0
		for item, err := range paginate(context.Background(), ListOptions{Limit: 2}, func(_ context.Context, _ ListOptions) (Page[int], error) {
			calls++
			return Page[int]{Total: 10, Items: []int{1, 2}}, nil
		}) {
			if err != nil {
				t.Fatal(err)
			}
			if item == 1 {
				break
			}
		}
		if calls != 1 {
			t.Fatalf("calls = %d, want 1", calls)
		}
	})

	t.Run("stops on empty page", func(t *testing.T) {
		count := 0
		for _, err := range paginate(context.Background(), ListOptions{Limit: 2}, func(_ context.Context, _ ListOptions) (Page[int], error) {
			return Page[int]{Total: 0, Items: nil}, nil
		}) {
			if err != nil {
				t.Fatal(err)
			}
			count++
		}
		if count != 0 {
			t.Fatalf("count = %d, want 0", count)
		}
	})

	t.Run("stops when short page or total unknown without limit", func(t *testing.T) {
		var got []int
		for item, err := range paginate(context.Background(), ListOptions{Limit: 5}, func(_ context.Context, _ ListOptions) (Page[int], error) {
			return Page[int]{Total: 0, Items: []int{1, 2}}, nil
		}) {
			if err != nil {
				t.Fatal(err)
			}
			got = append(got, item)
		}
		if len(got) != 2 {
			t.Fatalf("got = %v, want 2 items", got)
		}

		got = nil
		for item, err := range paginate(context.Background(), ListOptions{}, func(_ context.Context, _ ListOptions) (Page[int], error) {
			return Page[int]{Total: 0, Items: []int{7}}, nil
		}) {
			if err != nil {
				t.Fatal(err)
			}
			got = append(got, item)
		}
		if len(got) != 1 {
			t.Fatalf("got = %v, want 1 item", got)
		}
	})

	t.Run("propagates fetch error", func(t *testing.T) {
		want := errors.New("boom")
		var gotErr error
		for _, err := range paginate(context.Background(), ListOptions{}, func(_ context.Context, _ ListOptions) (Page[int], error) {
			return Page[int]{}, want
		}) {
			gotErr = err
		}
		if !errors.Is(gotErr, want) {
			t.Fatalf("err = %v, want %v", gotErr, want)
		}
	})
}
