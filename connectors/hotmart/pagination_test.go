package hotmart

import (
	"context"
	"errors"
	"net/url"
	"strings"
	"testing"
)

// TestPaginationAllAndRepeatedCursor verifies page walking, early break,
// fetch error propagation, and repeated page_token protection.
func TestPaginationAllAndRepeatedCursor(t *testing.T) {
	t.Run("applyToQuery", func(t *testing.T) {
		q := url.Values{}
		ListOptions{MaxResults: 25, PageToken: "tok1", Select: "id,name"}.applyToQuery(q)
		if q.Get("max_results") != "25" || q.Get("page_token") != "tok1" || q.Get("select") != "id,name" {
			t.Fatalf("unexpected query: %v", q)
		}
	})

	t.Run("walks all pages", func(t *testing.T) {
		pages := map[string]Page[string]{
			"":   {Items: []string{"a", "b"}, PageInfo: PageInfo{NextPageToken: "p2"}},
			"p2": {Items: []string{"c"}, PageInfo: PageInfo{}},
		}
		var got []string
		for item, err := range paginate(context.Background(), "", func(_ context.Context, tok string) (Page[string], error) {
			return pages[tok], nil
		}) {
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			got = append(got, item)
		}
		if strings.Join(got, ",") != "a,b,c" {
			t.Fatalf("got %v, want [a b c]", got)
		}
	})

	t.Run("early break stops iteration", func(t *testing.T) {
		calls := 0
		for item, err := range paginate(context.Background(), "start", func(_ context.Context, _ string) (Page[string], error) {
			calls++
			return Page[string]{Items: []string{"a", "b"}, PageInfo: PageInfo{NextPageToken: "next"}}, nil
		}) {
			if err != nil || item != "a" {
				t.Fatalf("got %q, %v", item, err)
			}
			break
		}
		if calls != 1 {
			t.Fatalf("calls = %d, want 1", calls)
		}
	})

	t.Run("fetch error stops iteration", func(t *testing.T) {
		wantErr := errors.New("boom")
		var gotErr error
		for _, err := range paginate(context.Background(), "", func(context.Context, string) (Page[string], error) {
			return Page[string]{}, wantErr
		}) {
			gotErr = err
		}
		if !errors.Is(gotErr, wantErr) {
			t.Fatalf("err = %v, want %v", gotErr, wantErr)
		}
	})

	t.Run("repeated cursor returns error", func(t *testing.T) {
		var gotErr error
		for _, err := range paginate(context.Background(), "p1", func(context.Context, string) (Page[string], error) {
			return Page[string]{Items: []string{"x"}, PageInfo: PageInfo{NextPageToken: "p1"}}, nil
		}) {
			if err != nil {
				gotErr = err
			}
		}
		if gotErr == nil || !strings.Contains(gotErr.Error(), "repeated") {
			t.Fatalf("err = %v, want repeated cursor error", gotErr)
		}
	})
}
