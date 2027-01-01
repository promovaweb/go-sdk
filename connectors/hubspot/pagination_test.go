package hubspot

import (
	"context"
	"errors"
	"strings"
	"testing"
)

// TestPaginateMultiPageEarlyStopErrorAndLoopGuard proves cursor pagination
// across multiple pages, early termination, error propagation, and repeated
// cursor loop protection.
func TestPaginateMultiPageEarlyStopErrorAndLoopGuard(t *testing.T) {
	t.Parallel()

	pages := map[string]Page[string]{
		"":   {Results: []string{"a", "b"}, Paging: &Paging{Next: &PagingLink{After: "c1"}}},
		"c1": {Results: []string{"c"}, Paging: &Paging{Next: &PagingLink{After: "c2"}}},
		"c2": {Results: []string{"d"}},
	}

	var got []string
	for item, err := range paginate(context.Background(), ListOptions{Limit: 2}, func(_ context.Context, opts ListOptions) (Page[string], error) {
		return pages[opts.After], nil
	}) {
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		got = append(got, item)
	}
	if strings.Join(got, ",") != "a,b,c,d" {
		t.Fatalf("got %v, want [a b c d]", got)
	}

	// Early stop.
	var stopped []string
	for item, err := range paginate(context.Background(), ListOptions{}, func(_ context.Context, opts ListOptions) (Page[string], error) {
		return pages[opts.After], nil
	}) {
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		stopped = append(stopped, item)
		if len(stopped) == 2 {
			break
		}
	}
	if len(stopped) != 2 {
		t.Fatalf("stopped len = %d, want 2", len(stopped))
	}

	// Fetch error propagation.
	sentinel := errors.New("boom")
	for _, err := range paginate(context.Background(), ListOptions{After: "start"}, func(_ context.Context, _ ListOptions) (Page[string], error) {
		return Page[string]{}, sentinel
	}) {
		if !errors.Is(err, sentinel) {
			t.Fatalf("error = %v, want sentinel", err)
		}
	}

	// Repeated cursor loop guard.
	var loopErr error
	for _, err := range paginate(context.Background(), ListOptions{}, func(_ context.Context, _ ListOptions) (Page[string], error) {
		return Page[string]{Results: []string{"x"}, Paging: &Paging{Next: &PagingLink{After: "same"}}}, nil
	}) {
		if err != nil {
			loopErr = err
		}
	}
	if loopErr == nil || !strings.Contains(loopErr.Error(), "repeated") {
		t.Fatalf("loopErr = %v, want repeated cursor error", loopErr)
	}
}
