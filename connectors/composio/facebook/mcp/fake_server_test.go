package facebookmcp_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
)

// fakeFacebookServer simulates Composio Platform API v3.1 connected accounts
// and Facebook Graph tool executions entirely in memory.
type fakeFacebookServer struct {
	// server is the underlying httptest.Server.
	server *httptest.Server
	// mu protects configurable state and recorded requests.
	mu sync.Mutex
	// ownerUserID is the user_id returned for ca_alice_fb (empty simulates missing user_id).
	ownerUserID string
	// toolkitSlug is the toolkit slug returned for ca_alice_fb.
	toolkitSlug string
	// failNextSlug forces a failure on the next call to the specified slug.
	failNextSlug string
	// failNextStatus is the HTTP status code for failNextSlug (default 500).
	failNextStatus int
	// failNextBody is an optional raw JSON error body for failNextSlug.
	failNextBody string
	// customResponse overrides the JSON data payload returned for a specific slug.
	customResponse map[string]string
	// pageNameOverride overrides the Page name returned by FACEBOOK_GET_PAGE_DETAILS.
	pageNameOverride string
	// postMessageOverride overrides the post message returned by FACEBOOK_GET_POST.
	postMessageOverride string
	// commentMessageOverride overrides the comment message returned by FACEBOOK_GET_COMMENT.
	commentMessageOverride string
	// executedSlugs records executed tool slugs in order.
	executedSlugs []string
}

// newFakeFacebookServer starts a new fake Composio + Facebook server.
func newFakeFacebookServer() *fakeFacebookServer {
	f := &fakeFacebookServer{
		ownerUserID:    "user_alice",
		toolkitSlug:    "facebook",
		customResponse: make(map[string]string),
	}
	f.server = httptest.NewServer(http.HandlerFunc(f.handle))
	return f
}

// Close shuts down the fake HTTP server.
func (f *fakeFacebookServer) Close() {
	f.server.Close()
}

// URL returns the base URL of the fake HTTP server.
func (f *fakeFacebookServer) URL() string {
	return f.server.URL
}

// setCustomResponse configures a raw JSON data payload for slug.
func (f *fakeFacebookServer) setCustomResponse(slug, rawJSON string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if rawJSON == "" {
		delete(f.customResponse, slug)
		return
	}
	f.customResponse[slug] = rawJSON
}

// setFailNext configures the next call to slug to fail with status and body.
func (f *fakeFacebookServer) setFailNext(slug string, status int, body string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.failNextSlug = slug
	f.failNextStatus = status
	f.failNextBody = body
}

// resetSlugs clears recorded executed slugs.
func (f *fakeFacebookServer) resetSlugs() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.executedSlugs = nil
}

// slugs returns a copy of recorded executed slugs.
func (f *fakeFacebookServer) slugs() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]string, len(f.executedSlugs))
	copy(out, f.executedSlugs)
	return out
}

// handle routes Composio connected_accounts and Facebook tools/execute requests.
func (f *fakeFacebookServer) handle(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/api/v3.1/connected_accounts") {
		f.handleConnectedAccounts(w, r)
		return
	}
	if r.Method == http.MethodPost && strings.Contains(r.URL.Path, "/api/v3.1/tools/execute/") {
		slug := strings.TrimPrefix(r.URL.Path, "/api/v3.1/tools/execute/")
		f.handleToolExecute(w, r, slug)
		return
	}
	w.WriteHeader(http.StatusNotFound)
	_, _ = w.Write([]byte(`{"error":{"message":"not found"}}`))
}

// handleConnectedAccounts responds to GET /api/v3.1/connected_accounts.
func (f *fakeFacebookServer) handleConnectedAccounts(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	owner := f.ownerUserID
	tk := f.toolkitSlug
	f.mu.Unlock()

	q := r.URL.Query()
	reqCA := q.Get("connected_account_ids")
	if reqCA != "" && reqCA != "ca_alice_fb" {
		_ = json.NewEncoder(w).Encode(map[string]any{"items": []any{}})
		return
	}
	item := map[string]any{
		"id":      "ca_alice_fb",
		"user_id": owner,
		"status":  "ACTIVE",
		"toolkit": map[string]any{"slug": tk},
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"items": []any{item}})
}

// handleToolExecute responds to POST /api/v3.1/tools/execute/{slug}.
func (f *fakeFacebookServer) handleToolExecute(w http.ResponseWriter, r *http.Request, slug string) {
	var body struct {
		Arguments map[string]any `json:"arguments"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)

	f.mu.Lock()
	f.executedSlugs = append(f.executedSlugs, slug)
	failSlug := f.failNextSlug
	failStatus := f.failNextStatus
	failBody := f.failNextBody
	if failSlug == slug {
		f.failNextSlug = ""
		f.failNextStatus = 0
		f.failNextBody = ""
	}
	override, hasOverride := f.customResponse[slug]
	pageNameOv := f.pageNameOverride
	postMsgOv := f.postMessageOverride
	commentMsgOv := f.commentMessageOverride
	f.mu.Unlock()

	if failSlug == slug {
		if failStatus == 0 {
			failStatus = http.StatusInternalServerError
		}
		w.WriteHeader(failStatus)
		if failBody != "" {
			_, _ = w.Write([]byte(failBody))
			return
		}
		_, _ = w.Write([]byte(`{"error":{"message":"forced failure"}}`))
		return
	}

	if hasOverride {
		_, _ = w.Write([]byte(`{"log_id":"log_custom","successful":true,"data":` + override + `}`))
		return
	}

	switch slug {
	case "FACEBOOK_GET_CURRENT_USER":
		writeToolSuccess(w, "log_me", map[string]any{
			"id":    "usr_100",
			"name":  "Alice Manager\u200B",
			"email": "alice@example.com",
		})
	case "FACEBOOK_LIST_MANAGED_PAGES":
		writeToolSuccess(w, "log_pages", map[string]any{
			"data": []map[string]any{
				{
					"id":           "12345",
					"name":         "Acme Page\u200B",
					"category":     "Software",
					"access_token": "EAAGm0PX4ZCpsBA1234567890secretPageToken",
					"tasks":        []string{"MANAGE", "CREATE_CONTENT"},
				},
			},
		})
	case "FACEBOOK_GET_PAGE_DETAILS":
		pageID, _ := body.Arguments["page_id"].(string)
		pageName := "Acme Page\u200B"
		if pageNameOv != "" {
			pageName = pageNameOv
		}
		writeToolSuccess(w, "log_page", map[string]any{
			"id":              pageID,
			"name":            pageName,
			"category":        "Software",
			"about":           "Tools EAAGm0PX4ZCpsBA1234567890secretInBio",
			"link":            "https://facebook.com/acme",
			"access_token":    "EAAGm0PX4ZCpsBA9999999999neverExpose",
			"fan_count":       1500,
			"followers_count": 1600,
			"is_published":    true,
		})
	case "FACEBOOK_GET_PAGE_POSTS":
		writeToolSuccess(w, "log_posts", map[string]any{
			"data": []map[string]any{
				{
					"id":            "12345_1",
					"message":       "Launch announcement\u202E",
					"created_time":  "2027-01-01T12:00:00+0000",
					"updated_time":  "2027-01-01T12:05:00+0000",
					"permalink_url": "https://facebook.com/12345/posts/1",
					"is_published":  true,
					"from":          map[string]any{"id": "12345", "name": "Acme Page"},
				},
			},
		})
	case "FACEBOOK_GET_POST":
		postID, _ := body.Arguments["post_id"].(string)
		postMsg := "Post body\u200B sk-proj-abcdefghijklmnopqrstuvwxyz123456"
		if postMsgOv != "" {
			postMsg = postMsgOv
		}
		isPublished := !strings.Contains(postID, "sched")
		postData := map[string]any{
			"id":            postID,
			"message":       postMsg,
			"created_time":  "2027-01-01T12:00:00+0000",
			"permalink_url": "https://facebook.com/12345/posts/1",
			"is_published":  isPublished,
			"from":          map[string]any{"id": "12345", "name": "Acme Page"},
			"comments": map[string]any{
				"summary": map[string]any{"total_count": 7},
			},
		}
		if !isPublished {
			postData["scheduled_publish_time"] = 1800000000
		}
		writeToolSuccess(w, "log_post", postData)
	case "FACEBOOK_GET_COMMENT":
		commentID, _ := body.Arguments["comment_id"].(string)
		commentMsg := "Original comment text"
		if commentMsgOv != "" {
			commentMsg = commentMsgOv
		}
		from := map[string]any{"id": "u_9", "name": "Bob Reader"}
		if strings.HasPrefix(commentID, "c_page") {
			from = map[string]any{"id": "12345", "name": "Acme Page"}
		}
		writeToolSuccess(w, "log_comment", map[string]any{
			"id":            commentID,
			"message":       commentMsg,
			"is_hidden":     false,
			"comment_count": 3,
			"object":        map[string]any{"id": "12345_1"},
			"from":          from,
		})
	case "FACEBOOK_GET_SCHEDULED_POSTS":
		writeToolSuccess(w, "log_sched", map[string]any{
			"data": []map[string]any{
				{
					"id":                     "12345_sched_1",
					"message":                "Scheduled update\u200B",
					"scheduled_publish_time": 1800000000,
					"is_published":           false,
				},
			},
		})
	case "FACEBOOK_GET_COMMENTS":
		writeToolSuccess(w, "log_comments", map[string]any{
			"data": []map[string]any{
				{
					"id":            "c_1",
					"message":       "Great post\u200B!",
					"created_time":  "2027-01-01T13:00:00+0000",
					"like_count":    4,
					"comment_count": 1,
					"from":          map[string]any{"id": "u_9", "name": "Bob Reader"},
				},
			},
		})
	case "FACEBOOK_GET_PAGE_INSIGHTS":
		writeToolSuccess(w, "log_page_ins", map[string]any{
			"data": []map[string]any{
				{
					"id":          "12345/insights/page_impressions/day",
					"name":        "page_impressions",
					"period":      "day",
					"title":       "Daily Impressions\u200B",
					"description": "Total impressions",
					"values":      []map[string]any{{"value": 420, "end_time": "2027-01-01T08:00:00+0000"}},
				},
			},
		})
	case "FACEBOOK_GET_POST_INSIGHTS":
		writeToolSuccess(w, "log_post_ins", map[string]any{
			"data": []map[string]any{
				{
					"id":          "12345_1/insights/post_impressions/lifetime",
					"name":        "post_impressions",
					"period":      "lifetime",
					"title":       "Post Impressions\u200B",
					"description": "Lifetime post impressions",
					"values":      []map[string]any{{"value": 150}},
				},
			},
		})
	case "FACEBOOK_GET_PAGE_CONVERSATIONS":
		writeToolSuccess(w, "log_convs", map[string]any{
			"data": []map[string]any{
				{
					"id":            "t_9001",
					"snippet":       "Hello support\u200B",
					"link":          "/12345/inbox/t_9001",
					"updated_time":  "2027-01-01T14:00:00+0000",
					"message_count": 3,
					"unread_count":  1,
					"participants": map[string]any{
						"data": []map[string]any{
							{"id": "u_77", "name": "Carol Customer"},
						},
					},
				},
			},
		})
	case "FACEBOOK_GET_CONVERSATION_MESSAGES":
		convID, _ := body.Arguments["conversation_id"].(string)
		writeToolSuccess(w, "log_msgs", map[string]any{
			"conversation_id": convID,
			"data": []map[string]any{
				{
					"id":           "m_1",
					"message":      "Hi, my token is EAAGm0PX4ZCpsBA1234567890userLeak\u200B",
					"created_time": "2027-01-01T14:01:00+0000",
					"from":         map[string]any{"id": "u_77", "name": "Carol Customer"},
				},
			},
		})
	case "FACEBOOK_UPDATE_POST":
		writeToolSuccess(w, "log_upd_post", map[string]any{
			"success": true,
		})
	case "FACEBOOK_RESCHEDULE_POST":
		writeToolSuccess(w, "log_resched", map[string]any{
			"success": true,
		})
	case "FACEBOOK_CREATE_COMMENT":
		writeToolSuccess(w, "log_new_comment", map[string]any{
			"id": "c_new_100",
		})
	case "FACEBOOK_UPDATE_COMMENT":
		writeToolSuccess(w, "log_upd_comment", map[string]any{
			"success": true,
		})
	case "FACEBOOK_CREATE_POST":
		writeToolSuccess(w, "log_pub_post", map[string]any{
			"id": "12345_pub_99",
		})
	case "FACEBOOK_CREATE_PHOTO_POST":
		writeToolSuccess(w, "log_pub_photo", map[string]any{
			"id":      "photo_99",
			"post_id": "12345_photo_99",
		})
	case "FACEBOOK_SEND_MESSAGE":
		writeToolSuccess(w, "log_send_msg", map[string]any{
			"recipient_id": body.Arguments["recipient_id"],
			"message_id":   "m_sent_500",
		})
	case "FACEBOOK_DELETE_POST":
		writeToolSuccess(w, "log_del_post", map[string]any{
			"success": true,
		})
	case "FACEBOOK_DELETE_COMMENT":
		writeToolSuccess(w, "log_del_comment", map[string]any{
			"success": true,
		})
	default:
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"error":{"message":"unknown tool"}}`))
	}
}

// writeToolSuccess writes a standard Composio successful tool execution JSON response.
func writeToolSuccess(w http.ResponseWriter, logID string, data any) {
	_ = json.NewEncoder(w).Encode(map[string]any{
		"log_id":     logID,
		"successful": true,
		"data":       data,
	})
}
