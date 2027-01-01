package notionmcp_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
)

// fakeNotionServer simulates Composio Platform API v3.1 connected accounts and
// Notion tool executions entirely in memory.
type fakeNotionServer struct {
	// server is the underlying httptest.Server.
	server *httptest.Server
	// mu protects configurable state and recorded requests.
	mu sync.Mutex
	// ownerUserID is the user_id returned for ca_alice_notion.
	ownerUserID string
	// toolkitSlug is the toolkit slug returned for ca_alice_notion.
	toolkitSlug string
	// pageTitleOverride overrides the page title returned by NOTION_RETRIEVE_PAGE.
	pageTitleOverride string
	// pageIDOverride overrides the page ID returned by NOTION_RETRIEVE_PAGE.
	pageIDOverride string
	// blockTextOverride overrides the block text returned by NOTION_FETCH_BLOCK_METADATA.
	blockTextOverride string
	// forceUnsuccessful forces successful:false on the next tool call.
	forceUnsuccessful bool
	// publicURLByID sets public_url for specific page or database IDs.
	publicURLByID map[string]string
	// unreadableIDs makes NOTION_RETRIEVE_PAGE and NOTION_FETCH_DATABASE fail for these IDs.
	unreadableIDs map[string]bool
	// mismatchIDByReq overrides the returned ID for specific requested IDs.
	mismatchIDByReq map[string]string
	// parentByPageID overrides the parent object returned by NOTION_RETRIEVE_PAGE.
	parentByPageID map[string]map[string]any
	// databaseOnlyIDs makes NOTION_RETRIEVE_PAGE fail so fetchParentForPreview falls back to database.
	databaseOnlyIDs map[string]bool
	// archivedPageIDs marks page IDs returned with archived=true.
	archivedPageIDs map[string]bool
	// archivedBlockIDs marks block IDs returned with archived=true.
	archivedBlockIDs map[string]bool
	// markdownOverride overrides the markdown string returned by NOTION_GET_PAGE_MARKDOWN.
	markdownOverride string
	// failMarkdown forces NOTION_GET_PAGE_MARKDOWN to fail.
	failMarkdown bool
	// rawMarkdownData overrides the raw data object returned by NOTION_GET_PAGE_MARKDOWN.
	rawMarkdownData json.RawMessage
	// blockChildrenOverride replaces results returned by NOTION_FETCH_BLOCK_CONTENTS.
	blockChildrenOverride []map[string]any
	// blockChildrenSet toggles using blockChildrenOverride (even when empty).
	blockChildrenSet bool
	// blockChildrenHasMore sets has_more on NOTION_FETCH_BLOCK_CONTENTS.
	blockChildrenHasMore bool
	// failBlockChildren forces NOTION_FETCH_BLOCK_CONTENTS to fail.
	failBlockChildren bool
	// rawBlockChildrenData overrides raw data returned by NOTION_FETCH_BLOCK_CONTENTS.
	rawBlockChildrenData json.RawMessage
	// archivedDatabaseIDs marks database IDs returned with archived=true.
	archivedDatabaseIDs map[string]bool
	// noTitleDatabaseIDs marks database IDs whose schema has no title property.
	noTitleDatabaseIDs map[string]bool
	// emptyWriteResp causes write tool responses to omit the returned ID.
	emptyWriteResp bool
	// mismatchWriteID overrides the returned ID on write tool responses.
	mismatchWriteID string
	// appendCallCount tracks NOTION_APPEND_TEXT_BLOCKS invocations.
	appendCallCount int
	// failAppendOnCall makes NOTION_APPEND_TEXT_BLOCKS fail on the Nth call (1-based).
	failAppendOnCall int
	// executedSlugs records executed tool slugs in order.
	executedSlugs []string
}

// newFakeNotionServer starts a new fake Composio + Notion server.
func newFakeNotionServer() *fakeNotionServer {
	f := &fakeNotionServer{
		ownerUserID:     "user_alice",
		toolkitSlug:     "notion",
		publicURLByID:   make(map[string]string),
		unreadableIDs:   make(map[string]bool),
		mismatchIDByReq: make(map[string]string),
		parentByPageID: map[string]map[string]any{
			"pg_1": {"type": "page_id", "page_id": "pg_root"},
		},
		databaseOnlyIDs: map[string]bool{
			"db_1":        true,
			"db_archived": true,
			"db_no_title": true,
		},
		archivedPageIDs: map[string]bool{
			"pg_archived": true,
			"pg_trash_2":  true,
		},
		archivedBlockIDs: map[string]bool{
			"blk_archived": true,
		},
		archivedDatabaseIDs: map[string]bool{
			"db_archived": true,
		},
		noTitleDatabaseIDs: map[string]bool{
			"db_no_title": true,
		},
	}
	f.server = httptest.NewServer(http.HandlerFunc(f.handle))
	return f
}

// Close shuts down the fake HTTP server.
func (f *fakeNotionServer) Close() {
	f.server.Close()
}

// URL returns the base URL of the fake HTTP server.
func (f *fakeNotionServer) URL() string {
	return f.server.URL
}

// handle routes Composio connected_accounts and Notion tools/execute requests.
func (f *fakeNotionServer) handle(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/api/v3.1/connected_accounts") {
		f.mu.Lock()
		owner := f.ownerUserID
		tk := f.toolkitSlug
		f.mu.Unlock()
		_ = json.NewEncoder(w).Encode(map[string]any{
			"items": []any{
				map[string]any{
					"id":      "ca_alice_notion",
					"user_id": owner,
					"status":  "ACTIVE",
					"toolkit": map[string]any{"slug": tk},
				},
			},
		})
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

// handleToolExecute responds to POST /api/v3.1/tools/execute/{slug}.
func (f *fakeNotionServer) handleToolExecute(w http.ResponseWriter, r *http.Request, slug string) {
	var body struct {
		Arguments map[string]any `json:"arguments"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)

	f.mu.Lock()
	f.executedSlugs = append(f.executedSlugs, slug)
	pageTitle := f.pageTitleOverride
	pageIDOver := f.pageIDOverride
	blockText := f.blockTextOverride
	unsucc := f.forceUnsuccessful
	f.forceUnsuccessful = false
	f.mu.Unlock()

	if unsucc {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"successful": false,
			"error":      "notion api rejected request",
			"log_id":     "log_fail_1",
		})
		return
	}

	writeOK := func(data any) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"successful": true,
			"log_id":     "log_notion_1",
			"data":       data,
		})
	}

	switch slug {
	case "NOTION_WHO_AM_I":
		writeOK(map[string]any{"id": "bot_1", "type": "bot", "name": "Workspace Bot"})
	case "NOTION_SEARCH_NOTION_PAGE":
		q, _ := body.Arguments["query"].(string)
		if q == "empty" {
			writeOK(map[string]any{"results": []any{}, "has_more": false})
			return
		}
		hasMore := strings.Contains(q, "more")
		next := ""
		if hasMore {
			next = "cur_2"
		}
		writeOK(map[string]any{
			"results": []map[string]any{
				{
					"id":               "pg_1",
					"object":           "page",
					"url":              "https://www.notion.so/pg_1",
					"archived":         false,
					"last_edited_time": "2027-01-01T12:00:00Z",
					"properties": map[string]any{
						"Name": map[string]any{
							"type":  "title",
							"title": []map[string]any{{"plain_text": "Roadmap Q1"}},
						},
					},
				},
			},
			"has_more":    hasMore,
			"next_cursor": next,
		})
	case "NOTION_RETRIEVE_PAGE":
		reqID, _ := body.Arguments["page_id"].(string)
		f.mu.Lock()
		unreadable := f.unreadableIDs[reqID]
		dbOnly := f.databaseOnlyIDs[reqID]
		mismatch := f.mismatchIDByReq[reqID]
		pubURL := f.publicURLByID[reqID]
		parentObj := f.parentByPageID[reqID]
		isArchived := f.archivedPageIDs[reqID]
		f.mu.Unlock()
		if unreadable || dbOnly {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"successful": false,
				"error":      "object_not_found",
				"log_id":     "log_nf_1",
			})
			return
		}
		retID := reqID
		if mismatch != "" {
			retID = mismatch
		} else if pageIDOver != "" {
			retID = pageIDOver
		}
		title := "Roadmap Q1"
		switch reqID {
		case "pg_root":
			title = "Hub Principal"
		case "pg_dest":
			title = "Arquivo 2027"
		default:
			if pageTitle != "" {
				title = pageTitle
			}
		}
		payload := map[string]any{
			"id":               retID,
			"object":           "page",
			"url":              "https://www.notion.so/" + retID,
			"archived":         isArchived,
			"created_time":     "2027-01-01T10:00:00Z",
			"last_edited_time": "2027-01-01T12:00:00Z",
			"properties": map[string]any{
				"title": map[string]any{
					"type":  "title",
					"title": []map[string]any{{"plain_text": title}},
				},
			},
		}
		if pubURL != "" {
			payload["public_url"] = pubURL
		}
		if parentObj != nil {
			payload["parent"] = parentObj
		}
		writeOK(payload)
	case "NOTION_GET_PAGE_MARKDOWN":
		f.mu.Lock()
		failMD := f.failMarkdown
		mdOver := f.markdownOverride
		rawMD := f.rawMarkdownData
		f.mu.Unlock()
		if failMD {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"successful": false,
				"error":      "markdown unavailable",
				"log_id":     "log_md_err",
			})
			return
		}
		if len(rawMD) > 0 {
			writeOK(rawMD)
			return
		}
		md := "# Roadmap Q1\n\n- Entregar piloto MCP"
		if mdOver != "" {
			md = mdOver
		}
		writeOK(map[string]any{
			"markdown": md,
		})
	case "NOTION_FETCH_BLOCK_CONTENTS":
		f.mu.Lock()
		failCh := f.failBlockChildren
		chSet := f.blockChildrenSet
		chOver := f.blockChildrenOverride
		chMore := f.blockChildrenHasMore
		rawCh := f.rawBlockChildrenData
		f.mu.Unlock()
		if failCh {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"successful": false,
				"error":      "block children unavailable",
				"log_id":     "log_ch_err",
			})
			return
		}
		if len(rawCh) > 0 {
			writeOK(rawCh)
			return
		}
		results := []map[string]any{
			{
				"id":           "blk_child_1",
				"type":         "paragraph",
				"has_children": false,
				"archived":     false,
				"paragraph": map[string]any{
					"rich_text": []map[string]any{{"plain_text": "Primeiro bloco"}},
				},
			},
		}
		if chSet {
			results = chOver
		}
		writeOK(map[string]any{
			"results":  results,
			"has_more": chMore,
		})
	case "NOTION_FETCH_BLOCK_METADATA":
		reqID, _ := body.Arguments["block_id"].(string)
		f.mu.Lock()
		blkArchived := f.archivedBlockIDs[reqID]
		f.mu.Unlock()
		txt := "Paragrafo original"
		if blockText != "" {
			txt = blockText
		}
		writeOK(map[string]any{
			"id":       reqID,
			"type":     "paragraph",
			"archived": blkArchived,
			"paragraph": map[string]any{
				"rich_text": []map[string]any{{"plain_text": txt}},
			},
		})
	case "NOTION_FETCH_DATABASE":
		reqID, _ := body.Arguments["database_id"].(string)
		f.mu.Lock()
		unreadable := f.unreadableIDs[reqID]
		mismatch := f.mismatchIDByReq[reqID]
		pubURL := f.publicURLByID[reqID]
		dbArchived := f.archivedDatabaseIDs[reqID]
		dbNoTitle := f.noTitleDatabaseIDs[reqID]
		f.mu.Unlock()
		if unreadable {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"successful": false,
				"error":      "object_not_found",
				"log_id":     "log_nf_db",
			})
			return
		}
		retID := reqID
		if mismatch != "" {
			retID = mismatch
		}
		props := map[string]any{
			"Nome":   map[string]any{"type": "title"},
			"Status": map[string]any{"type": "select"},
		}
		if dbNoTitle {
			props = map[string]any{
				"Status": map[string]any{"type": "select"},
			}
		}
		payload := map[string]any{
			"id":          retID,
			"object":      "database",
			"url":         "https://www.notion.so/" + retID,
			"archived":    dbArchived,
			"title":       []map[string]any{{"plain_text": "Projetos 2027"}},
			"description": []map[string]any{{"plain_text": "Base principal de projetos"}},
			"properties":  props,
		}
		if pubURL != "" {
			payload["public_url"] = pubURL
		}
		writeOK(payload)
	case "NOTION_QUERY_DATABASE", "NOTION_QUERY_DATABASE_WITH_FILTER":
		writeOK(map[string]any{
			"results": []map[string]any{
				{
					"id":               "row_1",
					"object":           "page",
					"url":              "https://www.notion.so/row_1",
					"archived":         false,
					"last_edited_time": "2027-01-01T12:00:00Z",
					"properties": map[string]any{
						"Nome": map[string]any{
							"type":  "title",
							"title": []map[string]any{{"plain_text": "Projeto Alpha"}},
						},
					},
				},
			},
			"has_more": false,
		})
	case "NOTION_FETCH_COMMENTS":
		writeOK(map[string]any{
			"results": []map[string]any{
				{
					"id":            "cmt_1",
					"discussion_id": "disc_1",
					"created_time":  "2027-01-01T11:00:00Z",
					"rich_text":     []map[string]any{{"plain_text": "Revisado!"}},
				},
			},
			"has_more": false,
		})
	case "NOTION_LIST_USERS":
		writeOK(map[string]any{
			"results": []map[string]any{
				{"id": "usr_1", "type": "person", "name": "Alice"},
			},
			"has_more": false,
		})
	case "NOTION_CREATE_NOTION_PAGE":
		f.mu.Lock()
		emptyW := f.emptyWriteResp
		f.mu.Unlock()
		if emptyW {
			writeOK(map[string]any{"ok": true})
			return
		}
		writeOK(map[string]any{"id": "pg_new", "url": "https://www.notion.so/pg_new"})
	case "NOTION_APPEND_TEXT_BLOCKS":
		f.mu.Lock()
		f.appendCallCount++
		callNum := f.appendCallCount
		failOn := f.failAppendOnCall
		emptyW := f.emptyWriteResp
		f.mu.Unlock()
		if failOn > 0 && callNum == failOn {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"successful": false,
				"error":      "rate limited midway",
				"log_id":     "log_app_fail",
			})
			return
		}
		if emptyW {
			writeOK(map[string]any{"results": []map[string]any{{}}})
			return
		}
		writeOK(map[string]any{"results": []map[string]any{{"id": "blk_new"}}})
	case "NOTION_MOVE_PAGE":
		reqID, _ := body.Arguments["page_id"].(string)
		f.mu.Lock()
		emptyW := f.emptyWriteResp
		misW := f.mismatchWriteID
		f.mu.Unlock()
		if emptyW {
			writeOK(map[string]any{"ok": true})
			return
		}
		if misW != "" {
			writeOK(map[string]any{"id": misW})
			return
		}
		writeOK(map[string]any{"id": reqID})
	case "NOTION_UPDATE_PAGE_MARKDOWN", "NOTION_ARCHIVE_NOTION_PAGE", "NOTION_DELETE_BLOCK":
		writeOK(map[string]any{"ok": true})
	case "NOTION_INSERT_ROW_DATABASE":
		f.mu.Lock()
		emptyW := f.emptyWriteResp
		f.mu.Unlock()
		if emptyW {
			writeOK(map[string]any{"ok": true})
			return
		}
		writeOK(map[string]any{"id": "row_new", "url": "https://www.notion.so/row_new"})
	case "NOTION_CREATE_COMMENT":
		f.mu.Lock()
		emptyW := f.emptyWriteResp
		f.mu.Unlock()
		if emptyW {
			writeOK(map[string]any{"ok": true})
			return
		}
		writeOK(map[string]any{"id": "cmt_new"})
	case "NOTION_DUPLICATE_PAGE":
		f.mu.Lock()
		emptyW := f.emptyWriteResp
		misW := f.mismatchWriteID
		f.mu.Unlock()
		if emptyW {
			writeOK(map[string]any{"ok": true})
			return
		}
		if misW != "" {
			writeOK(map[string]any{"id": misW})
			return
		}
		writeOK(map[string]any{"id": "pg_copy"})
	default:
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"error":{"message":"unknown tool slug"}}`))
	}
}
