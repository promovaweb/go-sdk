package linkedinmcp_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
)

// fakeLinkedInServer simulates Composio Platform API v3.1 connected accounts
// and LinkedIn tool executions entirely in memory.
type fakeLinkedInServer struct {
	// server is the underlying httptest.Server.
	server *httptest.Server
	// mu protects configurable state and recorded requests.
	mu sync.Mutex
	// ownerUserID is the user_id returned for ca_alice_li (empty simulates missing user_id).
	ownerUserID string
	// toolkitSlug is the toolkit slug returned for ca_alice_li.
	toolkitSlug string
	// failNextSlug forces a failure on the next call to the specified slug.
	failNextSlug string
	// failNextStatus is the HTTP status code for failNextSlug (default 500).
	failNextStatus int
	// failNextBody is an optional raw JSON error body for failNextSlug.
	failNextBody string
	// customResponse overrides the JSON data payload returned for a specific slug.
	customResponse map[string]string
	// profileNameOverride overrides the member name returned by LINKEDIN_GET_MY_INFO.
	profileNameOverride string
	// postCommentaryOverride overrides the post commentary returned by LINKEDIN_GET_POST_CONTENT.
	postCommentaryOverride string
	// commentTextOverride overrides the embedded comment text returned by LINKEDIN_GET_POST_CONTENT.
	commentTextOverride string
	// omitComments omits embedded comments from LINKEDIN_GET_POST_CONTENT when true.
	omitComments bool
	// executedSlugs records executed tool slugs in order.
	executedSlugs []string
	// lastArgs records the most recent arguments map sent to each tool slug.
	lastArgs map[string]map[string]any
}

// newFakeLinkedInServer starts a new fake Composio + LinkedIn server.
func newFakeLinkedInServer() *fakeLinkedInServer {
	f := &fakeLinkedInServer{
		ownerUserID:    "user_alice",
		toolkitSlug:    "linkedin",
		customResponse: make(map[string]string),
		lastArgs:       make(map[string]map[string]any),
	}
	f.server = httptest.NewServer(http.HandlerFunc(f.handle))
	return f
}

// Close shuts down the fake HTTP server.
func (f *fakeLinkedInServer) Close() {
	f.server.Close()
}

// URL returns the base URL of the fake HTTP server.
func (f *fakeLinkedInServer) URL() string {
	return f.server.URL
}

// setCustomResponse configures a raw JSON data payload for slug.
func (f *fakeLinkedInServer) setCustomResponse(slug, rawJSON string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if rawJSON == "" {
		delete(f.customResponse, slug)
		return
	}
	f.customResponse[slug] = rawJSON
}

// setFailNext configures the next call to slug to fail with status and body.
func (f *fakeLinkedInServer) setFailNext(slug string, status int, body string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.failNextSlug = slug
	f.failNextStatus = status
	f.failNextBody = body
}

// resetSlugs clears recorded executed slugs.
func (f *fakeLinkedInServer) resetSlugs() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.executedSlugs = nil
}

// slugs returns a copy of recorded executed slugs.
func (f *fakeLinkedInServer) slugs() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]string, len(f.executedSlugs))
	copy(out, f.executedSlugs)
	return out
}

// lastArguments returns the most recent arguments map sent to slug.
func (f *fakeLinkedInServer) lastArguments(slug string) map[string]any {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.lastArgs[slug]
}

// handle routes Composio connected_accounts and LinkedIn tools/execute requests.
func (f *fakeLinkedInServer) handle(w http.ResponseWriter, r *http.Request) {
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
func (f *fakeLinkedInServer) handleConnectedAccounts(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	owner := f.ownerUserID
	tk := f.toolkitSlug
	f.mu.Unlock()

	if reqCA := r.URL.Query().Get("connected_account_ids"); reqCA != "" && reqCA != "ca_alice_li" {
		_ = json.NewEncoder(w).Encode(map[string]any{"items": []any{}})
		return
	}
	item := map[string]any{
		"id":      "ca_alice_li",
		"user_id": owner,
		"status":  "ACTIVE",
		"toolkit": map[string]any{"slug": tk},
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"items": []any{item}})
}

// handleToolExecute responds to POST /api/v3.1/tools/execute/{slug}.
func (f *fakeLinkedInServer) handleToolExecute(w http.ResponseWriter, r *http.Request, slug string) {
	var body struct {
		Arguments map[string]any `json:"arguments"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)

	f.mu.Lock()
	f.executedSlugs = append(f.executedSlugs, slug)
	f.lastArgs[slug] = body.Arguments
	failSlug := f.failNextSlug
	failStatus := f.failNextStatus
	failBody := f.failNextBody
	if failSlug == slug {
		f.failNextSlug = ""
		f.failNextStatus = 0
		f.failNextBody = ""
	}
	override, hasOverride := f.customResponse[slug]
	profNameOv := f.profileNameOverride
	postCommOv := f.postCommentaryOverride
	commTextOv := f.commentTextOverride
	omitComments := f.omitComments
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
	case "LINKEDIN_GET_MY_INFO":
		name := "Alice Silva\u200B"
		if profNameOv != "" {
			name = profNameOv
		}
		writeToolSuccess(w, "log_me", map[string]any{
			"sub":      "abc123",
			"name":     name,
			"headline": "Engineering Lead AQSecretToken1234567890abcd",
			"email":    "alice@example.com",
		})
	case "LINKEDIN_GET_COMPANY_INFO":
		writeToolSuccess(w, "log_company", map[string]any{
			"elements": []map[string]any{
				{
					"organization": "urn:li:organization:99001",
					"role":         "ADMINISTRATOR",
					"state":        "APPROVED",
					"name":         "Acme Tech\u200B",
					"description":  "Cloud tools sk-proj-abcdefghijklmnopqrstuvwxyz123456",
				},
				{
					"organization": "urn:li:organization:99002",
					"role":         "ANALYST",
					"state":        "APPROVED",
					"name":         "Read Only Org",
				},
			},
			"paging": map[string]any{"total": 2, "start": 0, "count": 20},
		})
	case "LINKEDIN_GET_NETWORK_SIZE":
		orgID, _ := body.Arguments["organization_id"].(string)
		writeToolSuccess(w, "log_net", map[string]any{
			"organization":    orgID,
			"firstDegreeSize": 4200,
		})
	case "LINKEDIN_GET_ORG_PAGE_STATS":
		writeToolSuccess(w, "log_page_stats", map[string]any{
			"elements": []map[string]any{
				{"totalPageStatistics": map[string]any{"views": map[string]any{"allPageViews": map[string]any{"pageViews": 310}}}},
			},
			"paging": map[string]any{"total": 1},
		})
	case "LINKEDIN_GET_SHARE_STATS":
		writeToolSuccess(w, "log_share_stats", map[string]any{
			"elements": []map[string]any{
				{"totalShareStatistics": map[string]any{"impressionCount": 1250, "clickCount": 84}},
			},
			"paging": map[string]any{"total": 1},
		})
	case "LINKEDIN_GET_POST_CONTENT":
		postID, _ := body.Arguments["post_id"].(string)
		comm := "Launch update\u202E sk-proj-abcdefghijklmnopqrstuvwxyz123456"
		if postCommOv != "" {
			comm = postCommOv
		}
		commentText := "Real comment from LinkedIn API"
		if commTextOv != "" {
			commentText = commTextOv
		}
		payload := map[string]any{
			"id":         postID,
			"author":     "urn:li:person:abc123",
			"visibility": "PUBLIC",
			"commentary": comm,
		}
		if !omitComments {
			payload["comments"] = []map[string]any{
				{
					"id":        "cmt_1",
					"actorName": "Bob Costa",
					"message":   map[string]any{"text": commentText},
				},
			}
		}
		writeToolSuccess(w, "log_post", payload)
	case "LINKEDIN_LIST_REACTIONS":
		writeToolSuccess(w, "log_reactions", map[string]any{
			"elements": []map[string]any{
				{
					"reactionType": "LIKE",
					"actor":        "urn:li:person:bob42",
					"actorName":    "Bob Costa\u200B",
				},
			},
			"paging": map[string]any{"total": 1},
		})
	case "LINKEDIN_GET_PERSON":
		personID, _ := body.Arguments["person_id"].(string)
		writeToolSuccess(w, "log_person", map[string]any{
			"id":                 personID,
			"localizedFirstName": "Bob\u200B",
			"localizedLastName":  "Costa",
			"localizedHeadline":  "Product Manager",
		})
	case "LINKEDIN_CREATE_LINKED_IN_POST":
		writeToolSuccess(w, "log_create_post", map[string]any{
			"id": "urn:li:ugcPost:777",
		})
	case "LINKEDIN_CREATE_ARTICLE_OR_URL_SHARE":
		writeToolSuccess(w, "log_article_share", map[string]any{
			"id": "urn:li:share:888",
		})
	case "LINKEDIN_CREATE_COMMENT_ON_POST":
		writeToolSuccess(w, "log_create_comment", map[string]any{
			"id": "urn:li:comment:999",
		})
	case "LINKEDIN_DELETE_POST":
		postURN, _ := body.Arguments["post_urn"].(string)
		writeToolSuccess(w, "log_del_post", map[string]any{
			"id":      postURN,
			"deleted": true,
		})
	case "LINKEDIN_DELETE_COMMENT":
		commentID, _ := body.Arguments["comment_id"].(string)
		writeToolSuccess(w, "log_del_comment", map[string]any{
			"id":      commentID,
			"deleted": true,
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
