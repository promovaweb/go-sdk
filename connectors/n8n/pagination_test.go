package n8n

import (
	"context"
	"errors"
	"testing"
)

// TestPaginate verifies cursor pagination across multiple pages, early break,
// repeated-cursor loop detection, limit validation, and fetch errors.
func TestPaginate(t *testing.T) {
	if err := (ListOptions{Limit: 251}).validate(); err == nil {
		t.Fatal("expected error for limit > 250")
	}
	if err := (ListOptions{Limit: -1}).validate(); err == nil {
		t.Fatal("expected error for limit < 0")
	}
	if err := (ListOptions{Limit: 100}).validate(); err != nil {
		t.Fatalf("valid limit error = %v", err)
	}

	q := (ListOptions{Limit: 50, Cursor: "cur_1"}).toQuery()
	if q.Get("limit") != "50" || q.Get("cursor") != "cur_1" {
		t.Fatalf("toQuery() = %v", q)
	}

	// Multi-page iteration
	pages := map[string]Page[string]{
		"":   {Data: []string{"a", "b"}, NextCursor: "c1"},
		"c1": {Data: []string{"c"}, NextCursor: ""},
	}
	var got []string
	for v, err := range paginate(context.Background(), ListOptions{}, func(_ context.Context, lo ListOptions) (Page[string], error) {
		return pages[lo.Cursor], nil
	}) {
		if err != nil {
			t.Fatalf("paginate error = %v", err)
		}
		got = append(got, v)
	}
	if len(got) != 3 || got[0] != "a" || got[2] != "c" {
		t.Fatalf("got = %v", got)
	}

	// Early stop
	count := 0
	for _, err := range paginate(context.Background(), ListOptions{}, func(_ context.Context, lo ListOptions) (Page[string], error) {
		return pages[lo.Cursor], nil
	}) {
		if err != nil {
			t.Fatal(err)
		}
		count++
		if count == 1 {
			break
		}
	}
	if count != 1 {
		t.Fatalf("count = %d, want 1", count)
	}

	// Repeated cursor loop protection
	var loopErr error
	for _, err := range paginate(context.Background(), ListOptions{Cursor: "start"}, func(_ context.Context, _ ListOptions) (Page[string], error) {
		return Page[string]{Data: []string{"x"}, NextCursor: "start"}, nil
	}) {
		if err != nil {
			loopErr = err
		}
	}
	if loopErr == nil {
		t.Fatal("expected repeated cursor error")
	}

	// Fetch error propagation
	wantErr := errors.New("boom")
	var gotErr error
	for _, err := range paginate(context.Background(), ListOptions{}, func(_ context.Context, _ ListOptions) (Page[string], error) {
		return Page[string]{}, wantErr
	}) {
		if err != nil {
			gotErr = err
		}
	}
	if !errors.Is(gotErr, wantErr) {
		t.Fatalf("gotErr = %v, want %v", gotErr, wantErr)
	}
}
