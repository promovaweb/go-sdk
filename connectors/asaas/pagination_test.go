package asaas

import (
	"context"
	"errors"
	"testing"
)

// TestPaginateMultiplePages verifies lazy offset/limit iteration across
// multiple pages, early break, and query encoding.
func TestPaginateMultiplePages(t *testing.T) {
	t.Parallel()

	var calls int
	fetch := func(_ context.Context, opts ListOptions) (Page[string], error) {
		calls++
		switch opts.Offset {
		case 0:
			return Page[string]{
				Object:     "list",
				HasMore:    true,
				TotalCount: 3,
				Limit:      2,
				Offset:     0,
				Data:       []string{"a", "b"},
			}, nil
		case 2:
			return Page[string]{
				Object:     "list",
				HasMore:    false,
				TotalCount: 3,
				Limit:      2,
				Offset:     2,
				Data:       []string{"c"},
			}, nil
		default:
			t.Fatalf("unexpected offset %d", opts.Offset)
			return Page[string]{}, nil
		}
	}

	var got []string
	for item, err := range paginate(context.Background(), ListOptions{Limit: 2}, fetch) {
		if err != nil {
			t.Fatalf("unexpected err: %v", err)
		}
		got = append(got, item)
	}
	if len(got) != 3 || got[0] != "a" || got[1] != "b" || got[2] != "c" {
		t.Fatalf("got %v, want [a b c]", got)
	}
	if calls != 2 {
		t.Fatalf("calls = %d, want 2", calls)
	}

	// Early break must not fetch page 2.
	calls = 0
	for item, err := range paginate(context.Background(), ListOptions{Limit: 2}, fetch) {
		if err != nil {
			t.Fatalf("unexpected err: %v", err)
		}
		if item == "a" {
			break
		}
	}
	if calls != 1 {
		t.Fatalf("calls after early break = %d, want 1", calls)
	}
}

// TestPaginateGuards verifies ErrNoProgress, ErrTooManyPages, invalid bounds,
// and context cancellation.
func TestPaginateGuards(t *testing.T) {
	t.Parallel()

	t.Run("empty page with hasMore true returns ErrNoProgress", func(t *testing.T) {
		t.Parallel()
		var gotErr error
		for _, err := range paginate(context.Background(), ListOptions{}, func(_ context.Context, _ ListOptions) (Page[int], error) {
			return Page[int]{HasMore: true, Data: nil}, nil
		}) {
			gotErr = err
		}
		if !errors.Is(gotErr, ErrNoProgress) {
			t.Fatalf("got err %v, want ErrNoProgress", gotErr)
		}
	})

	t.Run("max pages cap returns ErrTooManyPages", func(t *testing.T) {
		t.Parallel()
		var gotErr error
		for _, err := range paginate(context.Background(), ListOptions{MaxPages: 2}, func(_ context.Context, _ ListOptions) (Page[int], error) {
			return Page[int]{HasMore: true, Data: []int{1}}, nil
		}) {
			if err != nil {
				gotErr = err
			}
		}
		if !errors.Is(gotErr, ErrTooManyPages) {
			t.Fatalf("got err %v, want ErrTooManyPages", gotErr)
		}
	})

	t.Run("limit above 100 rejected", func(t *testing.T) {
		t.Parallel()
		if _, err := (ListOptions{Limit: 101}).toQuery(); err == nil {
			t.Fatal("expected error for limit > 100")
		}
	})

	t.Run("negative offset rejected", func(t *testing.T) {
		t.Parallel()
		if _, err := (ListOptions{Offset: -1}).toQuery(); err == nil {
			t.Fatal("expected error for negative offset")
		}
	})

	t.Run("canceled context stops before fetch", func(t *testing.T) {
		t.Parallel()
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		var gotErr error
		for _, err := range paginate(ctx, ListOptions{}, func(_ context.Context, _ ListOptions) (Page[int], error) {
			t.Fatal("fetch should not be called on canceled context")
			return Page[int]{}, nil
		}) {
			gotErr = err
		}
		if !errors.Is(gotErr, context.Canceled) {
			t.Fatalf("got err %v, want context.Canceled", gotErr)
		}
	})
}
