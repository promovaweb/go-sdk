package docsmcp_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"unicode/utf16"
)

// fakeIndexedParagraph builds a Google Docs paragraph StructuralElement with
// exact UTF-16 startIndex and endIndex values starting at startIdx.
func fakeIndexedParagraph(startIdx int64, runs ...string) (map[string]any, int64) {
	cur := startIdx
	elems := make([]map[string]any, 0, len(runs))
	for _, s := range runs {
		n := int64(len(utf16.Encode([]rune(s))))
		elems = append(elems, map[string]any{
			"startIndex": cur,
			"endIndex":   cur + n,
			"textRun":    map[string]any{"content": s},
		})
		cur += n
	}
	return map[string]any{
		"startIndex": startIdx,
		"endIndex":   cur,
		"paragraph":  map[string]any{"elements": elems},
	}, cur
}

// fakeDocsServer simulates Composio Platform API v3.1 connected accounts and
// Google Docs tool executions entirely in memory.
type fakeDocsServer struct {
	// server is the underlying httptest.Server.
	server *httptest.Server
	// mu protects configurable state and recorded requests.
	mu sync.Mutex
	// ownerUserID is the user_id returned for ca_alice_docs (empty simulates missing user_id).
	ownerUserID string
	// toolkitSlug is the toolkit slug returned for ca_alice_docs.
	toolkitSlug string
	// failConnectedStatus forces an HTTP error on GET /connected_accounts when non-zero.
	failConnectedStatus int
	// failNextSlug forces a failure on the next call to the specified tool slug.
	failNextSlug string
	// failNextStatus is the HTTP status code for failNextSlug (default 500).
	failNextStatus int
	// failNextBody is an optional raw JSON error body for failNextSlug.
	failNextBody string
	// customResponse overrides the JSON data payload returned for a specific slug.
	customResponse map[string]string
	// docTitleOverride overrides the document title returned by GOOGLEDOCS_GET_DOCUMENT_BY_ID.
	docTitleOverride string
	// docBodyOverride overrides the document body text returned by GOOGLEDOCS_GET_DOCUMENT_BY_ID.
	docBodyOverride string
	// executedSlugs records executed tool slugs in order.
	executedSlugs []string
	// lastArguments records the last decoded arguments map per tool slug.
	lastArguments map[string]map[string]any
}

// newFakeDocsServer starts a new fake Composio + Google Docs server.
func newFakeDocsServer() *fakeDocsServer {
	f := &fakeDocsServer{
		ownerUserID:    "user_alice",
		toolkitSlug:    "googledocs",
		customResponse: make(map[string]string),
		lastArguments:  make(map[string]map[string]any),
	}
	f.server = httptest.NewServer(http.HandlerFunc(f.handle))
	return f
}

// Close shuts down the fake HTTP server.
func (f *fakeDocsServer) Close() {
	f.server.Close()
}

// URL returns the base URL of the fake HTTP server.
func (f *fakeDocsServer) URL() string {
	return f.server.URL
}

// setCustomResponse configures a raw JSON data payload for slug.
func (f *fakeDocsServer) setCustomResponse(slug, rawJSON string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if rawJSON == "" {
		delete(f.customResponse, slug)
		return
	}
	f.customResponse[slug] = rawJSON
}

// setFailNext configures the next call to slug to fail with status and body.
func (f *fakeDocsServer) setFailNext(slug string, status int, body string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.failNextSlug = slug
	f.failNextStatus = status
	f.failNextBody = body
}

// resetSlugs clears the recorded executed slugs.
func (f *fakeDocsServer) resetSlugs() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.executedSlugs = nil
}

// slugs returns a copy of recorded executed slugs.
func (f *fakeDocsServer) slugs() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]string, len(f.executedSlugs))
	copy(out, f.executedSlugs)
	return out
}

// handle routes Composio connected_accounts and Google Docs tools/execute requests.
func (f *fakeDocsServer) handle(w http.ResponseWriter, r *http.Request) {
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
func (f *fakeDocsServer) handleConnectedAccounts(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	owner := f.ownerUserID
	tk := f.toolkitSlug
	failStatus := f.failConnectedStatus
	f.mu.Unlock()

	if failStatus != 0 {
		w.WriteHeader(failStatus)
		_, _ = w.Write([]byte(`{"error":{"message":"connected accounts error","code":"ERR"}}`))
		return
	}

	q := r.URL.Query()
	reqCA := q.Get("connected_account_ids")
	if reqCA != "" && reqCA != "ca_alice_docs" {
		_ = json.NewEncoder(w).Encode(map[string]any{"items": []any{}})
		return
	}
	item := map[string]any{
		"id":      "ca_alice_docs",
		"user_id": owner,
		"status":  "ACTIVE",
		"toolkit": map[string]any{"slug": tk},
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"items": []any{item}})
}

// handleToolExecute responds to POST /api/v3.1/tools/execute/{slug}.
func (f *fakeDocsServer) handleToolExecute(w http.ResponseWriter, r *http.Request, slug string) {
	var body struct {
		Arguments map[string]any `json:"arguments"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)

	f.mu.Lock()
	f.executedSlugs = append(f.executedSlugs, slug)
	if body.Arguments != nil {
		f.lastArguments[slug] = body.Arguments
	}
	failSlug := f.failNextSlug
	failStatus := f.failNextStatus
	failBody := f.failNextBody
	if failSlug == slug {
		f.failNextSlug = ""
		f.failNextStatus = 0
		f.failNextBody = ""
	}
	override, hasOverride := f.customResponse[slug]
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
	case "GOOGLEDOCS_SEARCH_DOCUMENTS":
		data := map[string]any{
			"documents": []map[string]any{
				{
					"id":           "doc_1",
					"name":         "Quarterly Report\u200B Bearer eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxMjMifQ.sig1234567890",
					"description":  "Summary notes",
					"mimeType":     "application/vnd.google-apps.document",
					"createdTime":  "2027-01-01T10:00:00Z",
					"modifiedTime": "2027-01-01T12:00:00Z",
					"starred":      true,
					"trashed":      false,
					"webViewLink":  "https://docs.google.com/document/d/doc_1/edit",
					"owners": []map[string]any{
						{
							"displayName":  "Alice\u202E",
							"emailAddress": "alice@example.com",
							"me":           true,
						},
					},
				},
			},
		}
		writeToolSuccess(w, "log_search", data)
	case "GOOGLEDOCS_GET_DOCUMENT_BY_ID":
		docID, _ := body.Arguments["id"].(string)
		includeTabs, _ := body.Arguments["includeTabsContent"].(bool)
		f.mu.Lock()
		title := f.docTitleOverride
		bodyText := f.docBodyOverride
		f.mu.Unlock()
		if title == "" {
			title = "Project Plan\u200B"
		}
		bodyRuns := []string{
			"Hello world\n",
			"Token: sk-proj-abcdefghijklmnopqrstuvwxyz123456\n",
		}
		if bodyText != "" {
			bodyRuns = []string{bodyText}
		}
		bodyPara, _ := fakeIndexedParagraph(1, bodyRuns...)
		hdrPara, _ := fakeIndexedParagraph(0, "Company Confidential Header\n")
		ftrPara, _ := fakeIndexedParagraph(0, "Page Footer Text\n")
		fnPara, _ := fakeIndexedParagraph(0, "Footnote reference detail\n")
		childBodyPara, _ := fakeIndexedParagraph(1, "Nested appendix world note\n")
		childHdrPara, _ := fakeIndexedParagraph(0, "Appendix Header world\n")

		data := map[string]any{
			"documentId": docID,
			"title":      title,
			"revisionId": "rev_42",
		}
		// Per Google Docs API (documents.get):
		// - includeTabsContent=true: content lives ONLY in Document.tabs (legacy root fields are empty).
		// - includeTabsContent=false (default): only the first tab's content lives in the root fields (tabs is empty).
		if includeTabs {
			data["tabs"] = []map[string]any{
				{
					"tabProperties": map[string]any{
						"tabId": "t.0",
						"index": 0,
						"title": "Main Tab\u200D",
					},
					"documentTab": map[string]any{
						"body": map[string]any{
							"content": []map[string]any{
								{"startIndex": 0, "endIndex": 1, "sectionBreak": map[string]any{}},
								bodyPara,
							},
						},
						"headers": map[string]any{
							"kix.hdr1": map[string]any{
								"content": []map[string]any{hdrPara},
							},
						},
						"footers": map[string]any{
							"kix.ftr1": map[string]any{
								"content": []map[string]any{ftrPara},
							},
						},
						"footnotes": map[string]any{
							"kix.fn1": map[string]any{
								"content": []map[string]any{fnPara},
							},
						},
					},
					"childTabs": []map[string]any{
						{
							"tabProperties": map[string]any{
								"tabId": "t.0.1",
								"title": "Nested Appendix",
							},
							"documentTab": map[string]any{
								"body": map[string]any{
									"content": []map[string]any{
										{"startIndex": 0, "endIndex": 1, "sectionBreak": map[string]any{}},
										childBodyPara,
									},
								},
								"headers": map[string]any{
									"kix.hdr2": map[string]any{
										"content": []map[string]any{childHdrPara},
									},
								},
							},
						},
					},
				},
			}
		} else {
			data["body"] = map[string]any{
				"content": []map[string]any{
					{"startIndex": 0, "endIndex": 1, "sectionBreak": map[string]any{}},
					bodyPara,
				},
			}
			data["headers"] = map[string]any{
				"kix.hdr1": map[string]any{
					"content": []map[string]any{hdrPara},
				},
			}
			data["footers"] = map[string]any{
				"kix.ftr1": map[string]any{
					"content": []map[string]any{ftrPara},
				},
			}
			data["footnotes"] = map[string]any{
				"kix.fn1": map[string]any{
					"content": []map[string]any{fnPara},
				},
			}
		}
		writeToolSuccess(w, "log_get_doc", data)
	case "GOOGLEDOCS_GET_DOCUMENT_PLAINTEXT":
		docID, _ := body.Arguments["document_id"].(string)
		data := map[string]any{
			"document_id": docID,
			"title":       "Meeting Notes\u200B",
			"plain_text":  "Agenda item 1\nSecret: ghp_1234567890abcdefghijklmnopqrstuvwxyz1234\n",
		}
		writeToolSuccess(w, "log_read_text", data)
	case "GOOGLEDOCS_GET_DOCUMENT_END_INDEX":
		docID, _ := body.Arguments["document_id"].(string)
		data := map[string]any{
			"document_id": docID,
			"end_index":   128,
		}
		writeToolSuccess(w, "log_end_idx", data)
	case "GOOGLEDOCS_GET_DOCS_DRIVE_FILE_METADATA":
		fileID, _ := body.Arguments["fileId"].(string)
		data := map[string]any{
			"id":           fileID,
			"name":         "Proposal Draft\u200B",
			"description":  "Client proposal",
			"mimeType":     "application/vnd.google-apps.document",
			"createdTime":  "2027-01-01T09:00:00Z",
			"modifiedTime": "2027-01-01T11:30:00Z",
			"size":         "2048",
			"shared":       true,
			"trashed":      false,
			"webViewLink":  "https://docs.google.com/document/d/" + fileID + "/edit",
			"owners": []map[string]any{
				{"displayName": "Alice", "emailAddress": "alice@example.com", "me": true},
			},
		}
		writeToolSuccess(w, "log_meta", data)
	case "GOOGLEDOCS_LIST_DRIVE_ITEM_PERMISSIONS":
		fileID, _ := body.Arguments["fileId"].(string)
		data := map[string]any{
			"fileId": fileID,
			"permissions": []map[string]any{
				{
					"id":           "perm_1",
					"type":         "user",
					"role":         "owner",
					"displayName":  "Alice\u200B",
					"emailAddress": "alice@example.com",
					"deleted":      false,
				},
				{
					"id":     "perm_2",
					"type":   "domain",
					"role":   "reader",
					"domain": "example.com",
				},
			},
		}
		writeToolSuccess(w, "log_perms", data)
	case "GOOGLEDOCS_GET_DOCS_SPREADSHEET_VALUES":
		sheetID, _ := body.Arguments["spreadsheet_id"].(string)
		rng, _ := body.Arguments["range"].(string)
		data := map[string]any{
			"spreadsheetId":  sheetID,
			"range":          rng,
			"majorDimension": "ROWS",
			"values": [][]any{
				{"Metric", "Value"},
				{"API\u200B", "sk-proj-abcdefghijklmnopqrstuvwxyz123456"},
				{"Count", 42, nil},
			},
		}
		writeToolSuccess(w, "log_values", data)
	case "GOOGLEDOCS_LIST_SPREADSHEET_CHARTS":
		sheetID, _ := body.Arguments["spreadsheet_id"].(string)
		data := map[string]any{
			"spreadsheetId": sheetID,
			"charts": []map[string]any{
				{"chartId": 101, "title": "Revenue\u200B", "sheetTitle": "Q1"},
				{"chartId": "chart_b", "title": "Pipeline", "sheetName": "Q2"},
			},
		}
		writeToolSuccess(w, "log_charts", data)
	case "GOOGLEDOCS_CREATE_DOCUMENT", "GOOGLEDOCS_CREATE_DOCUMENT_MARKDOWN":
		title, _ := body.Arguments["title"].(string)
		writeToolSuccess(w, "log_create_doc", map[string]any{
			"documentId": "doc_new_1",
			"title":      title,
		})
	case "GOOGLEDOCS_COPY_DOCUMENT":
		writeToolSuccess(w, "log_copy_doc", map[string]any{
			"documentId": "doc_copy_1",
		})
	case "GOOGLEDOCS_INSERT_TEXT_ACTION":
		docID, _ := body.Arguments["document_id"].(string)
		writeToolSuccess(w, "log_insert_text", map[string]any{
			"documentId": docID,
		})
	case "GOOGLEDOCS_REPLACE_ALL_TEXT":
		docID, _ := body.Arguments["document_id"].(string)
		writeToolSuccess(w, "log_replace", map[string]any{
			"documentId":         docID,
			"occurrencesChanged": 3,
		})
	case "GOOGLEDOCS_CREATE_TAB":
		docID, _ := body.Arguments["document_id"].(string)
		writeToolSuccess(w, "log_create_tab", map[string]any{
			"documentId": docID,
			"tabId":      "t.new_1",
		})
	case "GOOGLEDOCS_UPDATE_DOCUMENT_MARKDOWN":
		docID, _ := body.Arguments["id"].(string)
		writeToolSuccess(w, "log_update_md", map[string]any{
			"documentId": docID,
		})
	case "GOOGLEDOCS_DELETE_CONTENT_RANGE", "GOOGLEDOCS_DELETE_TAB", "GOOGLEDOCS_DELETE_HEADER", "GOOGLEDOCS_DELETE_FOOTER":
		docID, _ := body.Arguments["document_id"].(string)
		writeToolSuccess(w, "log_delete", map[string]any{
			"documentId": docID,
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
