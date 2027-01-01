package chatwoot

import (
	"context"
	"errors"
	"testing"
)

// TestPaginatePages verifies page-based iter.Seq2 iteration, early stop, and error propagation.
func TestPaginatePages(t *testing.T) {
	pages := map[int]Page[int]{
		1: {Items: []int{1, 2}, Page: 1, TotalCount: 3, HasMore: true},
		2: {Items: []int{3}, Page: 2, TotalCount: 3, HasMore: false},
	}
	var got []int
	for item, err := range paginatePages(context.Background(), 0, func(_ context.Context, p int) (Page[int], error) {
		return pages[p], nil
	}) {
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		got = append(got, item)
	}
	if len(got) != 3 || got[0] != 1 || got[2] != 3 {
		t.Fatalf("unexpected items: %v", got)
	}

	// Early stop by caller.
	count := 0
	for _, err := range paginatePages(context.Background(), 1, func(_ context.Context, p int) (Page[int], error) {
		return pages[p], nil
	}) {
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		count++
		break
	}
	if count != 1 {
		t.Fatalf("want 1 item before break, got %d", count)
	}

	// Fetch error propagates.
	wantErr := errors.New("boom")
	for _, err := range paginatePages(context.Background(), 1, func(_ context.Context, _ int) (Page[int], error) {
		return Page[int]{}, wantErr
	}) {
		if !errors.Is(err, wantErr) {
			t.Fatalf("want %v, got %v", wantErr, err)
		}
	}
}
