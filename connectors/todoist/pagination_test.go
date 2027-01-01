package todoist

import (
	"context"
	"errors"
	"testing"
)

// TestPaginateMultiPageStopAndCycleDetection exercises paginate across
// multiple pages, early break, fetch errors, and repeated cursor detection.
func TestPaginateMultiPageStopAndCycleDetection(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	// Multi-page iteration.
	pages := map[string]Page[string]{
		"":   {Results: []string{"a", "b"}, NextCursor: "c1"},
		"c1": {Results: []string{"c"}, NextCursor: ""},
	}
	var got []string
	for item, err := range paginate(ctx, ListOptions{Limit: 2}, func(_ context.Context, lo ListOptions) (Page[string], error) {
		return pages[lo.Cursor], nil
	}) {
		if err != nil {
			t.Fatalf("paginate error = %v", err)
		}
		got = append(got, item)
	}
	if len(got) != 3 || got[0] != "a" || got[2] != "c" {
		t.Fatalf("got = %v", got)
	}

	// Early break stops iteration cleanly.
	count := 0
	for _, err := range paginate(ctx, ListOptions{Cursor: "start"}, func(_ context.Context, _ ListOptions) (Page[string], error) {
		return Page[string]{Results: []string{"x", "y"}, NextCursor: "next"}, nil
	}) {
		if err != nil {
			t.Fatal(err)
		}
		count++
		break
	}
	if count != 1 {
		t.Fatalf("expected early break after 1 item, got %d", count)
	}

	// Fetch error is yielded.
	var sawErr error
	for _, err := range paginate(ctx, ListOptions{}, func(_ context.Context, _ ListOptions) (Page[string], error) {
		return Page[string]{}, errors.New("fetch failed")
	}) {
		sawErr = err
	}
	if sawErr == nil {
		t.Fatal("expected fetch error")
	}

	// Repeated cursor yields an error to prevent infinite loops.
	var cycleErr error
	for _, err := range paginate(ctx, ListOptions{}, func(_ context.Context, _ ListOptions) (Page[string], error) {
		return Page[string]{Results: []string{"loop"}, NextCursor: "same"}, nil
	}) {
		if err != nil {
			cycleErr = err
		}
	}
	if cycleErr == nil {
		t.Fatal("expected repeated cursor error")
	}
}
