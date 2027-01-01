package composio

import (
	"context"
	"iter"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// testAllItems returns an [iter.Seq2] iterator over [testItem] pages fetched
// through [Client.do] and [paginate].
func testAllItems(ctx context.Context, c *Client, opts ListOptions) iter.Seq2[testItem, error] {
	return paginate(ctx, opts, func(ctx context.Context, pageOpts ListOptions) (Page[testItem], error) {
		var out Page[testItem]
		_, err := c.do(ctx, requestOptions{
			method:       http.MethodGet,
			pathSegments: []string{"items"},
			query:        pageOpts.toQuery(),
		}, &out)
		if err != nil {
			return Page[testItem]{}, err
		}
		return out, nil
	})
}

// TestPaginationAllAndRepeatedCursor proves that [paginate] walks multiple
// pages, supports early termination, and returns an error when the server
// repeats a cursor instead of looping infinitely.
func TestPaginationAllAndRepeatedCursor(t *testing.T) {
	t.Parallel()

	t.Run("walks_all_pages", func(t *testing.T) {
		t.Parallel()
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch r.URL.Query().Get("cursor") {
			case "":
				_, _ = w.Write([]byte(`{"items":[{"id":"1","name":"A"},{"id":"2","name":"B"}],"next_cursor":"c2"}`))
			case "c2":
				_, _ = w.Write([]byte(`{"items":[{"id":"3","name":"C"}],"next_cursor":""}`))
			default:
				w.WriteHeader(http.StatusBadRequest)
			}
		}))
		t.Cleanup(srv.Close)

		c, err := NewClient(WithBaseURL(srv.URL), WithRetry(NoRetry()))
		if err != nil {
			t.Fatalf("NewClient() error = %v", err)
		}

		var ids []string
		for item, err := range testAllItems(t.Context(), c, ListOptions{Limit: 2}) {
			if err != nil {
				t.Fatalf("testAllItems() error = %v", err)
			}
			ids = append(ids, item.ID)
		}
		if strings.Join(ids, ",") != "1,2,3" {
			t.Fatalf("collected IDs = %v, want [1 2 3]", ids)
		}
	})

	t.Run("early_break_stops_iteration", func(t *testing.T) {
		t.Parallel()
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"items":[{"id":"1"},{"id":"2"}],"next_cursor":"c2"}`))
		}))
		t.Cleanup(srv.Close)

		c, err := NewClient(WithBaseURL(srv.URL), WithRetry(NoRetry()))
		if err != nil {
			t.Fatalf("NewClient() error = %v", err)
		}

		count := 0
		for _, err := range testAllItems(t.Context(), c, ListOptions{}) {
			if err != nil {
				t.Fatalf("testAllItems() error = %v", err)
			}
			count++
			break
		}
		if count != 1 {
			t.Fatalf("count = %d, want 1", count)
		}
	})

	t.Run("repeated_cursor_returns_error", func(t *testing.T) {
		t.Parallel()
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"items":[{"id":"1"}],"next_cursor":"stuck"}`))
		}))
		t.Cleanup(srv.Close)

		c, err := NewClient(WithBaseURL(srv.URL), WithRetry(NoRetry()))
		if err != nil {
			t.Fatalf("NewClient() error = %v", err)
		}

		var gotErr error
		for _, err := range testAllItems(t.Context(), c, ListOptions{}) {
			if err != nil {
				gotErr = err
				break
			}
		}
		if gotErr == nil || !strings.Contains(gotErr.Error(), "cursor repeated") {
			t.Fatalf("All() repeated cursor error = %v, want cursor repeated error", gotErr)
		}
	})

	t.Run("initial_cursor_repeated_returns_error", func(t *testing.T) {
		t.Parallel()
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"items":[{"id":"1"}],"next_cursor":"start"}`))
		}))
		t.Cleanup(srv.Close)

		c, err := NewClient(WithBaseURL(srv.URL), WithRetry(NoRetry()))
		if err != nil {
			t.Fatalf("NewClient() error = %v", err)
		}

		var gotErr error
		for _, err := range testAllItems(t.Context(), c, ListOptions{Cursor: "start"}) {
			if err != nil {
				gotErr = err
				break
			}
		}
		if gotErr == nil || !strings.Contains(gotErr.Error(), "cursor repeated") {
			t.Fatalf("All(Cursor: start) error = %v, want cursor repeated error", gotErr)
		}
	})

	t.Run("fetch_error_yields_error", func(t *testing.T) {
		t.Parallel()
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		}))
		t.Cleanup(srv.Close)

		c, err := NewClient(WithBaseURL(srv.URL), WithRetry(NoRetry()))
		if err != nil {
			t.Fatalf("NewClient() error = %v", err)
		}

		var gotErr error
		for _, err := range testAllItems(t.Context(), c, ListOptions{}) {
			if err != nil {
				gotErr = err
				break
			}
		}
		if gotErr == nil {
			t.Fatal("All() error = nil, want fetch error")
		}
	})
}
