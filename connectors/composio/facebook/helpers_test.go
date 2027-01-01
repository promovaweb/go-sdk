package facebook

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"
)

// boolPtr returns a pointer to v for optional boolean test inputs.
func boolPtr(v bool) *bool { return &v }

// TestListPages verifies cursor pagination, loop detection, and token redaction.
func TestListPages(t *testing.T) {
	t.Parallel()

	t.Run("validation errors", func(t *testing.T) {
		t.Parallel()
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			t.Error("unexpected HTTP call")
		})
		if _, err := c.ListPages(context.Background(), ListPagesInput{Limit: -1}); err == nil {
			t.Fatal("expected error for negative limit")
		}
		if _, err := c.ListPages(context.Background(), ListPagesInput{MaxPages: -1}); err == nil {
			t.Fatal("expected error for negative max_pages")
		}
		if _, err := c.ListPages(context.Background(), ListPagesInput{MaxItems: -1}); err == nil {
			t.Fatal("expected error for negative max_items")
		}
	})

	t.Run("pagination and token redaction", func(t *testing.T) {
		t.Parallel()
		calls := 0
		secretToken := "EAABsbCS1iHgBA_SUPER_SECRET_PAGE_TOKEN"
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			calls++
			w.Header().Set("Content-Type", "application/json")
			if calls == 1 {
				_, _ = w.Write([]byte(`{
					"successful": true,
					"log_id": "log_p1",
					"data": {
						"response_data": {
							"data": [
								{"id": "101", "name": "Page One", "category": "Software", "access_token": "` + secretToken + `", "tasks": ["MANAGE", "CREATE_CONTENT"]}
							],
							"paging": {
								"cursors": {"after": "cur_2"},
								"next": "https://graph.facebook.com/next"
							}
						}
					}
				}`))
				return
			}
			_, _ = w.Write([]byte(`{
				"successful": true,
				"log_id": "log_p2",
				"data": {
					"data": [
						{"id": "102", "name": "Page Two", "category": "Media", "access_token": "` + secretToken + `"}
					],
					"paging": {"cursors": {"after": "cur_end"}}
				}
			}`))
		})

		res, err := c.ListPages(context.Background(), ListPagesInput{
			UserID: "me",
			Fields: "id,name,category,tasks",
			Limit:  1,
			After:  "cur_0",
		})
		if err != nil {
			t.Fatalf("ListPages: %v", err)
		}
		if len(res.Pages) != 2 || res.Pages[0].ID != "101" || res.Pages[1].ID != "102" {
			t.Fatalf("unexpected pages: %+v", res.Pages)
		}
		if res.NextCursor != "" || res.LogID != "log_p2" {
			t.Fatalf("unexpected metadata: next=%q log=%q", res.NextCursor, res.LogID)
		}
		if len(res.LogIDs) != 2 || res.LogIDs[0] != "log_p1" || res.LogIDs[1] != "log_p2" {
			t.Fatalf("unexpected LogIDs: %v", res.LogIDs)
		}
		if len(res.PageRaw) != 2 {
			t.Fatalf("expected 2 PageRaw entries, got %d", len(res.PageRaw))
		}
		for _, formatted := range []string{
			res.String(),
			res.GoString(),
			fmt.Sprintf("%v", res),
			fmt.Sprintf("%+v", res),
			fmt.Sprintf("%#v", res),
			res.Pages[0].String(),
			res.Pages[0].GoString(),
			fmt.Sprintf("%v", res.Pages[0]),
			fmt.Sprintf("%+v", res.Pages[0]),
			fmt.Sprintf("%#v", res.Pages[0]),
		} {
			if strings.Contains(formatted, secretToken) {
				t.Fatalf("Page access token leaked into formatted output: %s", formatted)
			}
		}
		if !strings.Contains(string(res.Raw), secretToken) {
			t.Fatal("expected Raw to retain upstream payload")
		}
	})

	t.Run("max items and max pages", func(t *testing.T) {
		t.Parallel()
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{
				"successful": true,
				"log_id": "log_m",
				"data": {
					"pages": [{"id":"1","name":"A"},{"id":"2","name":"B"}],
					"next_cursor": "next_1"
				}
			}`))
		})

		res, err := c.ListPages(context.Background(), ListPagesInput{MaxItems: 1})
		if err != nil {
			t.Fatalf("ListPages MaxItems: %v", err)
		}
		// MaxItems stops fetching additional pages without discarding items from the current page.
		if len(res.Pages) != 2 || res.Pages[0].ID != "1" || res.NextCursor != "next_1" {
			t.Fatalf("got %+v, want 2 items from first page with NextCursor=next_1", res)
		}

		res2, err := c.ListPages(context.Background(), ListPagesInput{MaxPages: 1})
		if err != nil {
			t.Fatalf("ListPages MaxPages: %v", err)
		}
		if len(res2.Pages) != 2 || res2.NextCursor != "next_1" {
			t.Fatalf("unexpected MaxPages result: %+v", res2)
		}
	})

	t.Run("cursor loop returns partial results with ErrCursorLoop", func(t *testing.T) {
		t.Parallel()
		calls := 0
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			calls++
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{
				"successful": true,
				"log_id": "log_loop",
				"data": {
					"data": [{"id":"1","name":"Loop Page"}],
					"after": "same_cursor"
				}
			}`))
		})

		res, err := c.ListPages(context.Background(), ListPagesInput{MaxPages: 5})
		if !errors.Is(err, ErrCursorLoop) {
			t.Fatalf("expected ErrCursorLoop, got %v", err)
		}
		if len(res.Pages) != 2 {
			t.Fatalf("expected 2 collected pages before loop stop, got %d", len(res.Pages))
		}
	})

	t.Run("error on second page preserves partial results and never leaks token", func(t *testing.T) {
		t.Parallel()
		calls := 0
		secretToken := "EAABsbCS1iHgBA_ERR_TOKEN"
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			calls++
			w.Header().Set("Content-Type", "application/json")
			if calls == 1 {
				_, _ = w.Write([]byte(`{"successful":true,"log_id":"log_1","data":{"data":[{"id":"1","name":"Ok","access_token":"` + secretToken + `"}],"next_cursor":"c2"}}`))
				return
			}
			_, _ = w.Write([]byte(`{"successful":false,"log_id":"log_2","error":"Meta error (190)","data":{"error":{"code":190},"access_token":"` + secretToken + `"}}`))
		})

		res, err := c.ListPages(context.Background(), ListPagesInput{})
		if !errors.Is(err, ErrProviderAPI) {
			t.Fatalf("expected ErrProviderAPI, got %v", err)
		}
		if strings.Contains(err.Error(), secretToken) || strings.Contains(fmt.Sprintf("%+v", res), secretToken) {
			t.Fatal("Page access token leaked into error or formatted partial result")
		}
		if len(res.Pages) != 1 || res.LogID != "log_2" || len(res.Raw) == 0 {
			t.Fatalf("expected partial pages + error LogID/Raw, got pages=%d log=%q raw=%s", len(res.Pages), res.LogID, string(res.Raw))
		}
	})

	t.Run("unrecognized and malformed payloads", func(t *testing.T) {
		t.Parallel()
		cases := []struct {
			name    string
			payload string
			wantIs  error
		}{
			{"empty raw", `{"successful":true,"log_id":"l0"}`, ErrUnrecognizedResponse},
			{"empty data", `{"successful":true,"log_id":"l1","data":null}`, ErrUnrecognizedResponse},
			{"non-object", `{"successful":true,"log_id":"l2","data":[1,2]}`, ErrUnrecognizedResponse},
			{"missing list key", `{"successful":true,"log_id":"l3","data":{"foo":"bar"}}`, ErrUnrecognizedResponse},
			{"list not array", `{"successful":true,"log_id":"l4","data":{"data":"EAABsbCS1iHgBA_MALFORMED_TOKEN"}}`, nil},
			{"malformed item", `{"successful":true,"log_id":"l5","data":{"data":["EAABsbCS1iHgBA_MALFORMED_TOKEN"]}}`, nil},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set("Content-Type", "application/json")
					_, _ = w.Write([]byte(tc.payload))
				})
				res, err := c.ListPages(context.Background(), ListPagesInput{})
				if err == nil {
					t.Fatal("expected error")
				}
				if tc.wantIs != nil && !errors.Is(err, tc.wantIs) {
					t.Fatalf("got %v, want %v", err, tc.wantIs)
				}
				for _, out := range []string{err.Error(), fmt.Sprintf("%v", res), fmt.Sprintf("%+v", res), fmt.Sprintf("%#v", res)} {
					if strings.Contains(out, "EAABsbCS1iHgBA_MALFORMED_TOKEN") {
						t.Fatalf("token leaked in malformed response handling: %s", out)
					}
				}
			})
		}
	})
}

// TestPublishPost verifies text, single-photo, multi-photo, and scheduled posts.
func TestPublishPost(t *testing.T) {
	fixedNow := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	origNow := nowFunc
	nowFunc = func() time.Time { return fixedNow }
	t.Cleanup(func() { nowFunc = origNow })

	t.Run("validation errors", func(t *testing.T) {
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			t.Error("unexpected HTTP call")
		})
		validSched := fixedNow.Add(30 * time.Minute)
		tooSoon := fixedNow.Add(5 * time.Minute)
		pastTime := fixedNow.Add(-1 * time.Minute)
		zeroTime := time.Time{}

		cases := []PublishPostInput{
			{},
			{PageID: "123"},
			{PageID: "123", Link: "https://example.com"},
			{PageID: "123", PhotoURLs: []string{"https://example.com/a.jpg", "  "}},
			{PageID: "123", PhotoURL: "https://a.jpg", PhotoURLs: []string{"https://b.jpg"}},
			{PageID: "123", Link: "https://example.com", PhotoURL: "https://a.jpg"},
			{PageID: "123", Message: "hi", ScheduledAt: &validSched, Published: boolPtr(true)},
			{PageID: "123", PhotoURLs: []string{"https://a.jpg"}, Published: boolPtr(false)},
			{PageID: "123", PhotoURLs: []string{"https://a.jpg"}, ScheduledAt: &validSched},
			{PageID: "123", Message: "hi", ScheduledAt: &tooSoon},
			{PageID: "123", Message: "hi", ScheduledAt: &zeroTime},
			{PageID: "123", PhotoURL: "https://a.jpg", ScheduledAt: &pastTime},
			{PageID: "123", PhotoURL: "https://a.jpg", ScheduledAt: &zeroTime},
		}
		for i, in := range cases {
			if _, err := c.PublishPost(context.Background(), in); err == nil {
				t.Errorf("case %d: expected validation error", i)
			}
		}

		// Verify schedule errors name the violated limit.
		if _, err := c.PublishPost(context.Background(), PublishPostInput{PageID: "123", Message: "hi", ScheduledAt: &tooSoon}); !errors.Is(err, ErrScheduleOutOfRange) || !strings.Contains(err.Error(), "10 minutes") {
			t.Fatalf("expected 10 minutes message, got %v", err)
		}
		if _, err := c.PublishPost(context.Background(), PublishPostInput{PageID: "123", PhotoURL: "https://a.jpg", ScheduledAt: &pastTime}); !errors.Is(err, ErrScheduleOutOfRange) || !strings.Contains(err.Error(), "future") {
			t.Fatalf("expected future message, got %v", err)
		}
	})

	t.Run("text post preserves whitespace and supports draft/schedule", func(t *testing.T) {
		var lastArgs map[string]any
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			var body struct {
				Arguments map[string]any `json:"arguments"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			lastArgs = body.Arguments
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"successful":true,"log_id":"log_txt","data":{"response_data":{"id":"123_456"}}}`))
		})

		exactMsg := "  Line 1\nLine 2  "
		sched := fixedNow.Add(1 * time.Hour)
		res, err := c.PublishPost(context.Background(), PublishPostInput{
			PageID:      " 123 ",
			Message:     exactMsg,
			Link:        " https://example.com ",
			ScheduledAt: &sched,
		})
		if err != nil {
			t.Fatalf("PublishPost scheduled text: %v", err)
		}
		if res.PostID != "123_456" || res.ScheduledAt == nil || !res.ScheduledAt.Equal(sched) {
			t.Fatalf("unexpected result: %+v", res)
		}
		if lastArgs["message"] != exactMsg {
			t.Fatalf("message trimmed: got %q, want %q", lastArgs["message"], exactMsg)
		}
		if lastArgs["published"] != false {
			t.Fatalf("expected published=false when scheduled, got %v", lastArgs["published"])
		}

		// Text post with explicit Published=false (draft).
		resDraft, err := c.PublishPost(context.Background(), PublishPostInput{
			PageID:    "123",
			Message:   "Draft",
			Published: boolPtr(false),
		})
		if err != nil || resDraft.PostID != "123_456" {
			t.Fatalf("PublishPost draft: res=%+v err=%v", resDraft, err)
		}
	})

	t.Run("single photo and multi-photo posts", func(t *testing.T) {
		var slugs []string
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			slugs = append(slugs, r.URL.Path[strings.LastIndex(r.URL.Path, "/")+1:])
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"successful":true,"log_id":"log_ph","data":{"id":"photo_9","post_id":"123_999"}}`))
		})

		// Photo post accepts any future timestamp (even under 10m), per CREATE_PHOTO_POST docs.
		sched := fixedNow.Add(2 * time.Minute)
		res1, err := c.PublishPost(context.Background(), PublishPostInput{
			PageID:      "123",
			PhotoURL:    "https://example.com/1.jpg",
			Message:     "  Caption  ",
			ScheduledAt: &sched,
		})
		if err != nil || res1.PostID != "123_999" || res1.PhotoID != "photo_9" {
			t.Fatalf("PublishPost scheduled photo: res=%+v err=%v", res1, err)
		}

		res2, err := c.PublishPost(context.Background(), PublishPostInput{
			PageID:    "123",
			PhotoURL:  "https://example.com/2.jpg",
			Published: boolPtr(true),
		})
		if err != nil || res2.PostID != "123_999" {
			t.Fatalf("PublishPost published photo: res=%+v err=%v", res2, err)
		}

		res3, err := c.PublishPost(context.Background(), PublishPostInput{
			PageID:    "123",
			Message:   "Album",
			PhotoURLs: []string{"https://example.com/a.jpg", "https://example.com/b.jpg"},
		})
		if err != nil || res3.PostID != "123_999" {
			t.Fatalf("PublishPost multi-photo: res=%+v err=%v", res3, err)
		}

		if len(slugs) != 3 || slugs[0] != SlugCreatePhotoPost || slugs[1] != SlugCreatePhotoPost || slugs[2] != SlugCreateMultiPhotoPost {
			t.Fatalf("unexpected slugs: %v", slugs)
		}
	})

	t.Run("upstream error and missing id", func(t *testing.T) {
		cErr := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"successful":false,"log_id":"log_fail","error":"Meta error (368)","data":{"error":{"code":368}}}`))
		})
		resErr, err := cErr.PublishPost(context.Background(), PublishPostInput{PageID: "123", Message: "Hi"})
		if !errors.Is(err, ErrProviderAPI) || resErr.LogID != "log_fail" || len(resErr.Raw) == 0 {
			t.Fatalf("expected ErrProviderAPI with LogID/Raw, got res=%+v err=%v", resErr, err)
		}

		for _, payload := range []string{
			`{"successful":true,"log_id":"l0"}`,
			`{"successful":true,"log_id":"l1","data":{}}`,
			`{"successful":true,"log_id":"l2","data":null}`,
			`{"successful":true,"log_id":"l3","data":[1]}`,
		} {
			cNoID := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(payload))
			})
			res, err := cNoID.PublishPost(context.Background(), PublishPostInput{PageID: "123", Message: "Hi"})
			if !errors.Is(err, ErrPublishResultUncertain) || res.LogID == "" {
				t.Fatalf("payload %s: expected ErrPublishResultUncertain, got res=%+v err=%v", payload, res, err)
			}
		}
	})
}

// TestRescheduleScheduledPost verifies schedule window checks and error handling.
func TestRescheduleScheduledPost(t *testing.T) {
	fixedNow := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	origNow := nowFunc
	nowFunc = func() time.Time { return fixedNow }
	t.Cleanup(func() { nowFunc = origNow })

	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"successful":true,"log_id":"log_rs","data":{"success":true}}`))
	})

	if _, err := c.RescheduleScheduledPost(context.Background(), RescheduleScheduledPostInput{}); err == nil {
		t.Fatal("expected error for missing post_id")
	}
	for _, tc := range []struct {
		t    time.Time
		want string
	}{
		{time.Time{}, "10 minutes and 6 months"},
		{fixedNow.Add(5 * time.Minute), "10 minutes"},
		{fixedNow.AddDate(0, 7, 0), "6 months"},
	} {
		_, err := c.RescheduleScheduledPost(context.Background(), RescheduleScheduledPostInput{
			PostID:      "123_456",
			ScheduledAt: tc.t,
		})
		if !errors.Is(err, ErrScheduleOutOfRange) || !strings.Contains(err.Error(), tc.want) {
			t.Fatalf("badTime %v: expected ErrScheduleOutOfRange with %q, got %v", tc.t, tc.want, err)
		}
	}

	target := fixedNow.Add(48 * time.Hour)
	res, err := c.RescheduleScheduledPost(context.Background(), RescheduleScheduledPostInput{
		PageID:      "123",
		PostID:      "123_456",
		ScheduledAt: target,
	})
	if err != nil || res.PostID != "123_456" || !res.ScheduledAt.Equal(target) || res.LogID != "log_rs" {
		t.Fatalf("unexpected result: %+v err=%v", res, err)
	}

	// Upstream error preserves LogID/Raw.
	cErr := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"successful":false,"log_id":"log_rse","error":"Meta error (100)","data":{"error":{"code":100}}}`))
	})
	resErr, err := cErr.RescheduleScheduledPost(context.Background(), RescheduleScheduledPostInput{
		PostID:      "123_456",
		ScheduledAt: target,
	})
	if !errors.Is(err, ErrProviderAPI) || resErr.LogID != "log_rse" {
		t.Fatalf("expected ErrProviderAPI with LogID, got res=%+v err=%v", resErr, err)
	}

	// Unrecognized non-object payload.
	for _, payload := range []string{
		`{"successful":true,"log_id":"l0"}`,
		`{"successful":true,"log_id":"l1","data":null}`,
		`{"successful":true,"log_id":"l2","data":[1,2]}`,
	} {
		cBad := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(payload))
		})
		if _, err := cBad.RescheduleScheduledPost(context.Background(), RescheduleScheduledPostInput{
			PostID:      "123_456",
			ScheduledAt: target,
		}); !errors.Is(err, ErrUnrecognizedResponse) {
			t.Fatalf("payload %s: expected ErrUnrecognizedResponse, got %v", payload, err)
		}
	}
}

// TestReplyComment verifies comment creation, verbatim text, and error handling.
func TestReplyComment(t *testing.T) {
	t.Parallel()

	var sentMsg string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Arguments map[string]any `json:"arguments"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		sentMsg, _ = body.Arguments["message"].(string)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"successful":true,"log_id":"log_c","data":{"response_data":{"id":"cmt_7"}}}`))
	})

	if _, err := c.ReplyComment(context.Background(), ReplyCommentInput{}); err == nil {
		t.Fatal("expected error for missing object_id")
	}
	if _, err := c.ReplyComment(context.Background(), ReplyCommentInput{ObjectID: "123_456"}); err == nil {
		t.Fatal("expected error for missing message")
	}

	exact := "  Thanks!  "
	res, err := c.ReplyComment(context.Background(), ReplyCommentInput{
		PageID:   "123",
		ObjectID: "123_456",
		Message:  exact,
	})
	if err != nil || res.CommentID != "cmt_7" || sentMsg != exact {
		t.Fatalf("unexpected ReplyComment: res=%+v sent=%q err=%v", res, sentMsg, err)
	}

	// Upstream error preserves LogID/Raw.
	cErr := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"successful":false,"log_id":"log_ce","error":"Meta error (200)","data":{"error":{"code":200}}}`))
	})
	resErr, err := cErr.ReplyComment(context.Background(), ReplyCommentInput{ObjectID: "123_456", Message: "Hi"})
	if !errors.Is(err, ErrProviderAPI) || resErr.LogID != "log_ce" {
		t.Fatalf("expected ErrProviderAPI, got res=%+v err=%v", resErr, err)
	}

	// Missing id in response.
	for _, payload := range []string{
		`{"successful":true,"log_id":"l0"}`,
		`{"successful":true,"log_id":"l1","data":null}`,
		`{"successful":true,"log_id":"l2","data":[1]}`,
		`{"successful":true,"log_id":"l3","data":{}}`,
	} {
		cNoID := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(payload))
		})
		if _, err := cNoID.ReplyComment(context.Background(), ReplyCommentInput{ObjectID: "123_456", Message: "Hi"}); !errors.Is(err, ErrCommentResultUncertain) {
			t.Fatalf("payload %s: expected ErrCommentResultUncertain, got %v", payload, err)
		}
	}
}

// TestSendMessenger verifies Messenger text and media delivery.
func TestSendMessenger(t *testing.T) {
	t.Parallel()

	t.Run("validation errors", func(t *testing.T) {
		t.Parallel()
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			t.Error("unexpected HTTP call")
		})
		cases := []SendMessengerInput{
			{},
			{PageID: "123"},
			{PageID: "123", RecipientID: "psid_1"},
			{PageID: "123", RecipientID: "psid_1", Text: "hi", MediaURL: "https://example.com/a.jpg", MediaType: "image"},
			{PageID: "123", RecipientID: "psid_1", Text: "hi", MediaType: "image"},
			{PageID: "123", RecipientID: "psid_1", Text: "hi", IsReusable: boolPtr(true)},
			{PageID: "123", RecipientID: "psid_1", MediaURL: "https://example.com/a.jpg", MediaType: "sticker"},
		}
		for i, in := range cases {
			if _, err := c.SendMessenger(context.Background(), in); err == nil {
				t.Errorf("case %d: expected validation error", i)
			}
		}
	})

	t.Run("text and media messages", func(t *testing.T) {
		t.Parallel()
		var lastText string
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			var body struct {
				Arguments map[string]any `json:"arguments"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			if s, ok := body.Arguments["message_text"].(string); ok {
				lastText = s
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"successful":true,"log_id":"log_msg","data":{"recipient_id":"psid_echo","message_id":"m_1"}}`))
		})

		exact := "  Hello there  "
		res, err := c.SendMessenger(context.Background(), SendMessengerInput{
			PageID:        "123",
			RecipientID:   "psid_1",
			Text:          exact,
			MessagingType: "RESPONSE",
		})
		if err != nil || res.MessageID != "m_1" || res.RecipientID != "psid_echo" || lastText != exact {
			t.Fatalf("unexpected text SendMessenger: res=%+v lastText=%q err=%v", res, lastText, err)
		}

		resMedia, err := c.SendMessenger(context.Background(), SendMessengerInput{
			PageID:      "123",
			RecipientID: "psid_1",
			MediaURL:    "https://example.com/img.png",
			MediaType:   "IMAGE",
			IsReusable:  boolPtr(true),
		})
		if err != nil || resMedia.MessageID != "m_1" {
			t.Fatalf("unexpected media SendMessenger: res=%+v err=%v", resMedia, err)
		}
	})

	t.Run("upstream error and missing message_id", func(t *testing.T) {
		t.Parallel()
		cErr := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"successful":false,"log_id":"log_me","error":"Meta error (10)","data":{"error":{"code":10}}}`))
		})
		resErr, err := cErr.SendMessenger(context.Background(), SendMessengerInput{PageID: "123", RecipientID: "p1", Text: "hi"})
		if !errors.Is(err, ErrProviderAPI) || resErr.LogID != "log_me" {
			t.Fatalf("expected ErrProviderAPI, got res=%+v err=%v", resErr, err)
		}

		cNoID := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"successful":true,"log_id":"log_nid","data":{}}`))
		})
		if _, err := cNoID.SendMessenger(context.Background(), SendMessengerInput{PageID: "123", RecipientID: "p1", Text: "hi"}); !errors.Is(err, ErrMessageResultUncertain) {
			t.Fatalf("expected ErrMessageResultUncertain, got %v", err)
		}
	})
}

// TestPageMetricsSummary verifies Page and post insights aggregation.
func TestPageMetricsSummary(t *testing.T) {
	t.Parallel()

	t.Run("validation errors", func(t *testing.T) {
		t.Parallel()
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			t.Error("unexpected HTTP call")
		})
		if _, err := c.PageMetricsSummary(context.Background(), PageMetricsSummaryInput{}); err == nil {
			t.Fatal("expected error for missing page_id")
		}
		if _, err := c.PageMetricsSummary(context.Background(), PageMetricsSummaryInput{
			PageID:  "123",
			PostIDs: []string{"123_1", "  "},
		}); err == nil {
			t.Fatal("expected error for empty post_id")
		}
		if _, err := c.PageMetricsSummary(context.Background(), PageMetricsSummaryInput{
			PageID:      "123",
			PostMetrics: "post_media_view",
		}); err == nil {
			t.Fatal("expected error when post_metrics is set without post_ids")
		}
	})

	t.Run("page and post metrics success", func(t *testing.T) {
		t.Parallel()
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			if strings.HasSuffix(r.URL.Path, SlugGetPageInsights) {
				_, _ = w.Write([]byte(`{
					"successful": true,
					"log_id": "log_pg",
					"data": {
						"response_data": {
							"data": [
								{"name":"page_follows","period":"day","values":[{"value":42,"end_time":"2027-01-01T00:00:00+0000"}]}
							]
						}
					}
				}`))
				return
			}
			_, _ = w.Write([]byte(`{
				"successful": true,
				"log_id": "log_post",
				"data": {
					"insights": [
						{"name":"post_media_view","period":"lifetime","values":[{"value":120}]}
					]
				}
			}`))
		})

		res, err := c.PageMetricsSummary(context.Background(), PageMetricsSummaryInput{
			PageID:      "123",
			Metrics:     "page_follows",
			Period:      "day",
			PostIDs:     []string{"123_1"},
			PostMetrics: "post_media_view",
		})
		if err != nil {
			t.Fatalf("PageMetricsSummary: %v", err)
		}
		if len(res.PageMetrics) != 1 || res.PageMetrics[0].Name != "page_follows" {
			t.Fatalf("unexpected page metrics: %+v", res.PageMetrics)
		}
		if len(res.PostMetrics["123_1"]) != 1 || res.PostMetrics["123_1"][0].Name != "post_media_view" {
			t.Fatalf("unexpected post metrics: %+v", res.PostMetrics)
		}
	})

	t.Run("errors on page and post calls", func(t *testing.T) {
		t.Parallel()
		cPageErr := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"successful":false,"log_id":"log_pe","error":"Meta error (190)","data":{"error":{"code":190}}}`))
		})
		if res, err := cPageErr.PageMetricsSummary(context.Background(), PageMetricsSummaryInput{PageID: "123"}); !errors.Is(err, ErrProviderAPI) || res.LogID != "log_pe" {
			t.Fatalf("expected ErrProviderAPI, got res=%+v err=%v", res, err)
		}

		// Error on second post preserves PageMetrics, first post metrics, all LogIDs, and FailedPostID.
		postCalls := 0
		cPostErr := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			if strings.HasSuffix(r.URL.Path, SlugGetPageInsights) {
				_, _ = w.Write([]byte(`{"successful":true,"log_id":"l_page","data":{"data":[{"name":"page_follows","period":"day"}]}}`))
				return
			}
			postCalls++
			if postCalls == 1 {
				_, _ = w.Write([]byte(`{"successful":true,"log_id":"l_post1","data":{"data":[{"name":"post_media_view","period":"lifetime"}]}}`))
				return
			}
			_, _ = w.Write([]byte(`{"successful":false,"log_id":"l_post2","error":"Meta error (100)","data":{"error":{"code":100}}}`))
		})
		resMid, err := cPostErr.PageMetricsSummary(context.Background(), PageMetricsSummaryInput{
			PageID:  "123",
			PostIDs: []string{"123_1", "123_2"},
		})
		var pe *ProviderError
		if !errors.Is(err, ErrProviderAPI) || !errors.As(err, &pe) || !strings.Contains(err.Error(), "123_2") {
			t.Fatalf("expected wrapped ErrProviderAPI naming 123_2, got %v", err)
		}
		if resMid.FailedPostID != "123_2" || len(resMid.PageMetrics) != 1 || len(resMid.PostMetrics["123_1"]) != 1 {
			t.Fatalf("expected partial metrics and FailedPostID=123_2, got %+v", resMid)
		}
		if len(resMid.PageRaw) == 0 || len(resMid.PostRaw["123_1"]) == 0 || len(resMid.PostRaw["123_2"]) == 0 {
			t.Fatalf("expected PageRaw and per-post PostRaw preserved, got page=%d post=%d", len(resMid.PageRaw), len(resMid.PostRaw))
		}
		if len(resMid.LogIDs) != 3 || resMid.LogIDs[0] != "l_page" || resMid.LogIDs[1] != "l_post1" || resMid.LogIDs[2] != "l_post2" {
			t.Fatalf("unexpected LogIDs: %v", resMid.LogIDs)
		}

		// Unrecognized post insights payload sets FailedPostID and LogIDs.
		cPostBad := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			if strings.HasSuffix(r.URL.Path, SlugGetPageInsights) {
				_, _ = w.Write([]byte(`{"successful":true,"log_id":"l1","data":{"data":[]}}`))
				return
			}
			_, _ = w.Write([]byte(`{"successful":true,"log_id":"l2","data":{"unknown":1}}`))
		})
		resBad, err := cPostBad.PageMetricsSummary(context.Background(), PageMetricsSummaryInput{
			PageID:  "123",
			PostIDs: []string{"123_1"},
		})
		if !errors.Is(err, ErrUnrecognizedResponse) || resBad.FailedPostID != "123_1" || len(resBad.LogIDs) != 2 {
			t.Fatalf("expected ErrUnrecognizedResponse with FailedPostID and LogIDs, got res=%+v err=%v", resBad, err)
		}
	})

	t.Run("unrecognized and malformed metric payloads", func(t *testing.T) {
		t.Parallel()
		cases := []struct {
			name    string
			payload string
			wantIs  error
		}{
			{"empty raw", `{"successful":true,"log_id":"l0"}`, ErrUnrecognizedResponse},
			{"empty", `{"successful":true,"log_id":"l1","data":null}`, ErrUnrecognizedResponse},
			{"non-object", `{"successful":true,"log_id":"l2","data":[1]}`, ErrUnrecognizedResponse},
			{"missing key", `{"successful":true,"log_id":"l3","data":{"foo":1}}`, ErrUnrecognizedResponse},
			{"not array", `{"successful":true,"log_id":"l4","data":{"data":"bad"}}`, nil},
			{"bad item", `{"successful":true,"log_id":"l5","data":{"data":["bad"]}}`, nil},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set("Content-Type", "application/json")
					_, _ = w.Write([]byte(tc.payload))
				})
				_, err := c.PageMetricsSummary(context.Background(), PageMetricsSummaryInput{PageID: "123"})
				if err == nil {
					t.Fatal("expected error")
				}
				if tc.wantIs != nil && !errors.Is(err, tc.wantIs) {
					t.Fatalf("got %v, want %v", err, tc.wantIs)
				}
			})
		}
	})
}
