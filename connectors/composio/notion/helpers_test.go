package notion_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"unicode/utf16"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
	"github.com/promovaweb/go-sdk/connectors/composio/composiotest"
	notion "github.com/promovaweb/go-sdk/connectors/composio/notion"
)

// newTestClient constructs a Notion client backed by srv for shortcut tests.
func newTestClient(t *testing.T, srv *composiotest.Server) *notion.Client {
	t.Helper()
	client, err := notion.NewClient(srv.Client(), notion.WithConnectedAccountID("ca_test"))
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	return client
}

// writeExecSuccess writes a successful Composio tool execution response.
func writeExecSuccess(w http.ResponseWriter, logID string, data any) {
	w.Header().Set("Content-Type", "application/json")
	var raw json.RawMessage
	switch v := data.(type) {
	case json.RawMessage:
		raw = v
	default:
		b, _ := json.Marshal(v)
		raw = b
	}
	_ = json.NewEncoder(w).Encode(composio.ToolExecuteResponse{
		Successful: true,
		LogID:      logID,
		Data:       raw,
	})
}

// writeExecFailure writes a failed Composio tool execution response.
func writeExecFailure(w http.ResponseWriter, logID, errMsg string, data any) {
	w.Header().Set("Content-Type", "application/json")
	b, _ := json.Marshal(data)
	_ = json.NewEncoder(w).Encode(composio.ToolExecuteResponse{
		Successful: false,
		LogID:      logID,
		Error:      errMsg,
		Data:       b,
	})
}

// countUTF16 returns the UTF-16 code-unit length of s.
func countUTF16(s string) int {
	n := 0
	for _, r := range s {
		n += utf16.RuneLen(r)
	}
	return n
}

// TestCreateMarkdownPage verifies page creation, verbatim user content,
// tolerant parsing, uncertain results, LogID/Raw on errors, and no automatic
// write retries (Spec 0001: R6).
func TestCreateMarkdownPage(t *testing.T) {
	t.Parallel()

	srv := composiotest.NewServer(t)
	var calls atomic.Int32
	srv.HandleFunc("POST /api/v3.1/tools/execute/{slug}", func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		var req composio.ToolExecuteRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("decode req: %v", err)
		}
		var args map[string]any
		if err := json.Unmarshal(req.Arguments, &args); err != nil {
			t.Fatalf("unmarshal args: %v", err)
		}
		switch args["title"] {
		case "  Direct  ":
			if args["markdown"] != "  # Hello\n" {
				t.Errorf("markdown was trimmed: %q", args["markdown"])
			}
			writeExecSuccess(w, "log_1", map[string]any{
				"id":    "pg_1",
				"url":   "https://notion.so/pg_1",
				"title": "Direct Resp",
			})
		case "Nested":
			writeExecSuccess(w, "log_2", map[string]any{
				"response_data": map[string]any{
					"page_id": "pg_2",
					"url":     "https://notion.so/pg_2",
					"title": []map[string]any{
						{"plain_text": "Nested "},
						{"plain_text": "Title"},
					},
				},
			})
		case "Uncertain":
			writeExecSuccess(w, "log_3", map[string]any{"ok": true})
		default:
			writeExecFailure(w, "log_err", "object_not_found", map[string]any{
				"code":   "object_not_found",
				"status": 404,
			})
		}
	})

	client := newTestClient(t, srv)

	if _, _, err := client.CreateMarkdownPage(context.Background(), notion.CreateMarkdownPageInput{Title: "X"}); err == nil {
		t.Fatal("expected error for missing parent_id")
	}
	if _, _, err := client.CreateMarkdownPage(context.Background(), notion.CreateMarkdownPageInput{ParentID: "p1", Title: "   "}); err == nil {
		t.Fatal("expected error for blank title")
	}

	res, _, err := client.CreateMarkdownPage(context.Background(), notion.CreateMarkdownPageInput{
		ParentID: "parent-1",
		Title:    "  Direct  ",
		Markdown: "  # Hello\n",
		Icon:     "📘",
		Cover:    "https://example.com/cover.png",
	})
	if err != nil {
		t.Fatalf("CreateMarkdownPage() error = %v", err)
	}
	if res.PageID != "pg_1" || res.Title != "Direct Resp" || res.URL != "https://notion.so/pg_1" || res.LogID != "log_1" || len(res.Raw) == 0 {
		t.Fatalf("unexpected result: %+v", res)
	}

	res2, _, err := client.CreateMarkdownPage(context.Background(), notion.CreateMarkdownPageInput{
		ParentID: "parent-1",
		Title:    "Nested",
	})
	if err != nil {
		t.Fatalf("CreateMarkdownPage(Nested) error = %v", err)
	}
	if res2.PageID != "pg_2" || res2.Title != "Nested Title" {
		t.Fatalf("unexpected nested result: %+v", res2)
	}

	res3, _, err := client.CreateMarkdownPage(context.Background(), notion.CreateMarkdownPageInput{
		ParentID: "parent-1",
		Title:    "Uncertain",
	})
	if !errors.Is(err, notion.ErrPageCreateUncertain) {
		t.Fatalf("expected ErrPageCreateUncertain, got %v", err)
	}
	if res3.LogID != "log_3" || len(res3.Raw) == 0 {
		t.Fatalf("expected LogID and Raw preserved on uncertain result: %+v", res3)
	}

	before := calls.Load()
	errRes, _, err := client.CreateMarkdownPage(context.Background(), notion.CreateMarkdownPageInput{
		ParentID: "parent-1",
		Title:    "Fail",
	})
	if !errors.Is(err, notion.ErrProviderAPI) {
		t.Fatalf("expected ErrProviderAPI, got %v", err)
	}
	if errRes.LogID != "log_err" || len(errRes.Raw) == 0 {
		t.Fatalf("expected LogID and Raw preserved on error: %+v", errRes)
	}
	if calls.Load()-before != 1 {
		t.Fatalf("write was retried: calls delta = %d", calls.Load()-before)
	}
}

// TestAppendContentSplitsLosslesslyAndBatches verifies UTF-16 code-unit
// splitting (2,000 / 2,001 / 4,001 units, emojis, accents), 100-block batching,
// After cursor chaining, ErrAppendCursorMissing, and partial progress on error
// (Spec 0001: R5).
func TestAppendContentSplitsLosslesslyAndBatches(t *testing.T) {
	t.Parallel()

	srv := composiotest.NewServer(t)
	var receivedChunks []string
	var batchSizes []int
	var afterValues []string
	var mode string

	srv.HandleFunc("POST /api/v3.1/tools/execute/{slug}", func(w http.ResponseWriter, r *http.Request) {
		batchIdx := len(batchSizes) + 1
		if mode == "fail-second" && batchIdx == 2 {
			writeExecFailure(w, "log_fail_2", "rate_limited", map[string]any{"status": 429, "code": "rate_limited"})
			return
		}
		var req composio.ToolExecuteRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("decode req: %v", err)
		}
		var payload struct {
			BlockID  string `json:"block_id"`
			After    string `json:"after"`
			Children []struct {
				Paragraph struct {
					RichText []struct {
						Text struct {
							Content string `json:"content"`
						} `json:"text"`
					} `json:"rich_text"`
				} `json:"paragraph"`
			} `json:"children"`
		}
		if err := json.Unmarshal(req.Arguments, &payload); err != nil {
			t.Fatalf("unmarshal payload: %v", err)
		}
		batchSizes = append(batchSizes, len(payload.Children))
		afterValues = append(afterValues, payload.After)
		for _, child := range payload.Children {
			for _, rt := range child.Paragraph.RichText {
				if u := countUTF16(rt.Text.Content); u > notion.MaxBlockTextUnits {
					t.Errorf("chunk exceeded %d UTF-16 units: %d", notion.MaxBlockTextUnits, u)
				}
				receivedChunks = append(receivedChunks, rt.Text.Content)
			}
		}
		switch mode {
		case "no-cursor":
			writeExecSuccess(w, "log_nocursor", map[string]any{"ok": true})
		case "non-object":
			writeExecSuccess(w, "log_nonobj", json.RawMessage(`"ok"`))
		case "bad-results":
			writeExecSuccess(w, "log_badres", map[string]any{"results": "bad", "blocks": []map[string]any{{"id": "blk-alt"}}})
		default:
			writeExecSuccess(w, "log_batch", map[string]any{
				"results": []map[string]any{{"id": "blk-first"}, {"id": "blk-last"}},
			})
		}
	})

	client := newTestClient(t, srv)

	// Validation checks.
	if _, _, err := client.AppendContent(context.Background(), notion.AppendContentInput{Text: "hi"}); err == nil {
		t.Fatal("expected error for empty parent_id")
	}
	if _, _, err := client.AppendContent(context.Background(), notion.AppendContentInput{ParentID: "p1", MaxChunkUnits: -1, Text: "hi"}); err == nil {
		t.Fatal("expected error for negative max_chunk_units")
	}
	if _, _, err := client.AppendContent(context.Background(), notion.AppendContentInput{ParentID: "p1", MaxChunkUnits: 2001, Text: "hi"}); err == nil {
		t.Fatal("expected error for max_chunk_units > 2000")
	}
	if _, _, err := client.AppendContent(context.Background(), notion.AppendContentInput{ParentID: "p1", Paragraphs: []string{""}}); err == nil {
		t.Fatal("expected error for empty text and paragraphs")
	}

	// Exact UTF-16 boundary tests: 2000, 2001 (straddling emoji), and 4001 units.
	cases := []struct {
		name       string
		text       string
		wantChunks int
	}{
		{"exact_2000_accents", strings.Repeat("á", 2000), 1},
		{"boundary_2001_emoji", strings.Repeat("a", 1999) + "🚀", 2},
		{"boundary_4001_mixed", strings.Repeat("é🚀", 1333) + "ab", 3}, // 1333*3 + 2 = 4001 UTF-16 units
	}
	for _, tc := range cases {
		receivedChunks = nil
		batchSizes = nil
		afterValues = nil
		mode = ""
		res, _, err := client.AppendContent(context.Background(), notion.AppendContentInput{
			ParentID: "page-utf16",
			Text:     tc.text,
		})
		if err != nil {
			t.Fatalf("%s: AppendContent() error = %v", tc.name, err)
		}
		if res.Chunks != tc.wantChunks || res.NextIndex != tc.wantChunks {
			t.Fatalf("%s: chunks=%d next=%d, want %d", tc.name, res.Chunks, res.NextIndex, tc.wantChunks)
		}
		if got := strings.Join(receivedChunks, ""); got != tc.text {
			t.Fatalf("%s: lossy split (len got=%d want=%d)", tc.name, len(got), len(tc.text))
		}
	}

	// Multi-batch with After chains last returned block ID (never inverts order).
	receivedChunks = nil
	batchSizes = nil
	afterValues = nil
	mode = "bad-results"
	manyParagraphs := make([]string, 105)
	for i := range manyParagraphs {
		manyParagraphs[i] = " p "
	}
	resMulti, _, err := client.AppendContent(context.Background(), notion.AppendContentInput{
		ParentID:      "page-2",
		Paragraphs:    append([]string{""}, manyParagraphs...),
		After:         "blk-0",
		MaxChunkUnits: 10,
	})
	if err != nil {
		t.Fatalf("AppendContent(multi) error = %v", err)
	}
	if resMulti.Chunks != 105 || resMulti.NextIndex != 105 || resMulti.LastBlockID != "blk-alt" || len(batchSizes) != 2 {
		t.Fatalf("unexpected multi result: %+v sizes=%v", resMulti, batchSizes)
	}
	if afterValues[0] != "blk-0" || afterValues[1] != "blk-alt" {
		t.Fatalf("expected chained After cursor, got %v", afterValues)
	}
	if receivedChunks[0] != " p " {
		t.Fatalf("paragraph whitespace was trimmed: %q", receivedChunks[0])
	}

	// Multi-batch with After when response has no block ID -> ErrAppendCursorMissing + progress.
	batchSizes = nil
	afterValues = nil
	mode = "no-cursor"
	resNoCur, _, err := client.AppendContent(context.Background(), notion.AppendContentInput{
		ParentID:   "page-3",
		Paragraphs: manyParagraphs,
		After:      "blk-0",
	})
	if !errors.Is(err, notion.ErrAppendCursorMissing) {
		t.Fatalf("expected ErrAppendCursorMissing, got %v", err)
	}
	if resNoCur.Chunks != 100 || resNoCur.NextIndex != 100 || len(resNoCur.LogIDs) != 1 || len(resNoCur.Raw) == 0 {
		t.Fatalf("expected partial progress on missing cursor: %+v", resNoCur)
	}

	// Non-object response on single batch still succeeds when After is not chained.
	batchSizes = nil
	mode = "non-object"
	if _, _, nonObjErr := client.AppendContent(context.Background(), notion.AppendContentInput{
		ParentID: "page-3b",
		Text:     "ok",
	}); nonObjErr != nil {
		t.Fatalf("unexpected error on non-object single batch: %v", nonObjErr)
	}

	// Multi-batch failure on batch 2 returns progress from batch 1 + failed batch LogID/Raw.
	batchSizes = nil
	afterValues = nil
	mode = "fail-second"
	resPart, _, err := client.AppendContent(context.Background(), notion.AppendContentInput{
		ParentID:   "page-4",
		Paragraphs: manyParagraphs,
		After:      "blk-0",
	})
	if !errors.Is(err, notion.ErrProviderAPI) {
		t.Fatalf("expected ErrProviderAPI, got %v", err)
	}
	if resPart.Chunks != 100 || resPart.NextIndex != 100 || resPart.LastBlockID != "blk-last" || len(resPart.LogIDs) != 2 || len(resPart.Raw) == 0 {
		t.Fatalf("expected partial progress on batch 2 failure: %+v", resPart)
	}

	// StartIndex validation: negative and > total rejected before network.
	if _, _, negErr := client.AppendContent(context.Background(), notion.AppendContentInput{
		ParentID:   "page-4",
		Paragraphs: manyParagraphs,
		StartIndex: -1,
	}); negErr == nil {
		t.Fatal("expected error for negative start_index")
	}
	if _, _, overErr := client.AppendContent(context.Background(), notion.AppendContentInput{
		ParentID:   "page-4",
		Paragraphs: manyParagraphs,
		StartIndex: len(manyParagraphs) + 1,
	}); overErr == nil {
		t.Fatal("expected error for start_index > total blocks")
	}

	// Resume from NextIndex with After = LastBlockID sends only remaining 5 blocks.
	batchSizes = nil
	afterValues = nil
	mode = ""
	resResume, _, resumeErr := client.AppendContent(context.Background(), notion.AppendContentInput{
		ParentID:   "page-4",
		Paragraphs: manyParagraphs,
		After:      resPart.LastBlockID,
		StartIndex: resPart.NextIndex,
	})
	if resumeErr != nil {
		t.Fatalf("AppendContent(resume) error = %v", resumeErr)
	}
	if resResume.Chunks != 5 || resResume.NextIndex != 105 || len(batchSizes) != 1 || batchSizes[0] != 5 {
		t.Fatalf("unexpected resume result: %+v sizes=%v", resResume, batchSizes)
	}
	if len(afterValues) != 1 || afterValues[0] != "blk-last" {
		t.Fatalf("expected resume After=blk-last, got %v", afterValues)
	}

	// StartIndex == total returns success without making any HTTP call.
	batchSizes = nil
	resDone, doneResp, doneErr := client.AppendContent(context.Background(), notion.AppendContentInput{
		ParentID:   "page-4",
		Paragraphs: manyParagraphs,
		StartIndex: resResume.NextIndex,
	})
	if doneErr != nil || doneResp != nil || resDone.Chunks != 0 || resDone.NextIndex != 105 || len(batchSizes) != 0 {
		t.Fatalf("unexpected no-op resume result: %+v resp=%v err=%v batches=%v", resDone, doneResp, doneErr, batchSizes)
	}
}

// TestQueryDatabaseSimple verifies filtered and unfiltered database queries,
// recognized empty lists, and ErrUnrecognizedResponse on malformed payloads.
func TestQueryDatabaseSimple(t *testing.T) {
	t.Parallel()

	srv := composiotest.NewServer(t)
	srv.HandleFunc("POST /api/v3.1/tools/execute/{slug}", func(w http.ResponseWriter, r *http.Request) {
		slug := strings.TrimPrefix(r.URL.Path, "/api/v3.1/tools/execute/")
		var req composio.ToolExecuteRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("decode req: %v", err)
		}
		var body map[string]any
		_ = json.Unmarshal(req.Arguments, &body)

		if slug == notion.SlugQueryDatabaseWithFilter {
			if body["database_id"] == "db-err" {
				writeExecFailure(w, "log_qerr", "not found", map[string]any{"status": 404})
				return
			}
			writeExecSuccess(w, "log_qf", map[string]any{
				"results": []map[string]any{
					{
						"id":  "row-1",
						"url": "https://notion.so/row-1",
						"properties": map[string]any{
							"Name": map[string]any{
								"type":  "title",
								"title": []map[string]any{{"plain_text": "Lead 1"}},
							},
						},
					},
				},
				"next_cursor": "cur_2",
				"has_more":    true,
			})
			return
		}

		switch body["database_id"] {
		case "db-nonobj":
			writeExecSuccess(w, "log_nonobj", json.RawMessage(`"plain string"`))
		case "db-badres":
			writeExecSuccess(w, "log_badres", map[string]any{"results": "not-an-array"})
		case "db-baditem":
			writeExecSuccess(w, "log_baditem", map[string]any{"results": []any{"not-an-object"}})
		case "db-empty":
			writeExecSuccess(w, "log_empty", map[string]any{"results": []any{}, "has_more": false})
		default:
			writeExecSuccess(w, "log_q", map[string]any{
				"results":  []map[string]any{{"id": "row-2", "title": "Row 2"}},
				"has_more": false,
			})
		}
	})

	client := newTestClient(t, srv)

	if _, _, err := client.QueryDatabaseSimple(context.Background(), notion.QueryDatabaseSimpleInput{}); err == nil {
		t.Fatal("expected error for missing database_id")
	}
	if _, _, err := client.QueryDatabaseSimple(context.Background(), notion.QueryDatabaseSimpleInput{
		DatabaseID:    "db-1",
		SortDirection: "sideways",
	}); err == nil {
		t.Fatal("expected error for invalid sort_direction")
	}
	if _, _, err := client.QueryDatabaseSimple(context.Background(), notion.QueryDatabaseSimpleInput{
		DatabaseID: "db-1",
		Filter:     &notion.DatabaseFilter{Property: "Status"},
	}); err == nil {
		t.Fatal("expected error for incomplete filter")
	}
	if _, _, err := client.QueryDatabaseSimple(context.Background(), notion.QueryDatabaseSimpleInput{
		DatabaseID: "db-1",
		Filter: &notion.DatabaseFilter{
			Property:     "Status",
			PropertyType: "select",
			Operator:     "equals",
			Value:        make(chan int),
		},
	}); err == nil {
		t.Fatal("expected error for unmarshalable filter value")
	}

	pageSize := int64(25)
	res, _, err := client.QueryDatabaseSimple(context.Background(), notion.QueryDatabaseSimpleInput{
		DatabaseID: "db-1",
		Filter: &notion.DatabaseFilter{
			Property:     "Status",
			PropertyType: "select",
			Operator:     "equals",
			Value:        "Open",
		},
		SortProperty: "Priority",
		PageSize:     &pageSize,
	})
	if err != nil {
		t.Fatalf("QueryDatabaseSimple(filter) error = %v", err)
	}
	if len(res.Items) != 1 || res.Items[0].ID != "row-1" || res.Items[0].Title != "Lead 1" || !res.HasMore || res.NextCursor != "cur_2" {
		t.Fatalf("unexpected query result: %+v", res)
	}

	if _, _, tsErr := client.QueryDatabaseSimple(context.Background(), notion.QueryDatabaseSimpleInput{
		DatabaseID: "db-1",
		Filter: &notion.DatabaseFilter{
			Property:     "Status",
			PropertyType: "select",
			Operator:     "equals",
			Value:        "Open",
		},
		SortProperty:  "last_edited_time",
		SortDirection: "descending",
	}); tsErr != nil {
		t.Fatalf("QueryDatabaseSimple(timestamp sort) error = %v", tsErr)
	}

	res2, _, err := client.QueryDatabaseSimple(context.Background(), notion.QueryDatabaseSimpleInput{
		DatabaseID:    "db-1",
		SortProperty:  "Name",
		SortDirection: "ascending",
	})
	if err != nil || len(res2.Items) != 1 || res2.Items[0].Title != "Row 2" {
		t.Fatalf("QueryDatabaseSimple(no filter) = %+v, %v", res2, err)
	}

	// Recognized empty list -> nil error.
	resEmpty, _, err := client.QueryDatabaseSimple(context.Background(), notion.QueryDatabaseSimpleInput{DatabaseID: "db-empty"})
	if err != nil || len(resEmpty.Items) != 0 {
		t.Fatalf("db-empty = %+v, %v", resEmpty, err)
	}

	// Unrecognized responses and undecodable items -> ErrUnrecognizedResponse with LogID & Raw.
	for _, dbID := range []string{"db-nonobj", "db-badres", "db-baditem"} {
		badRes, _, badErr := client.QueryDatabaseSimple(context.Background(), notion.QueryDatabaseSimpleInput{DatabaseID: dbID})
		if !errors.Is(badErr, notion.ErrUnrecognizedResponse) {
			t.Fatalf("%s: expected ErrUnrecognizedResponse, got %v", dbID, badErr)
		}
		if badRes.LogID == "" || len(badRes.Raw) == 0 {
			t.Fatalf("%s: expected LogID and Raw preserved: %+v", dbID, badRes)
		}
	}

	errRes, _, err := client.QueryDatabaseSimple(context.Background(), notion.QueryDatabaseSimpleInput{
		DatabaseID: "db-err",
		Filter:     &notion.DatabaseFilter{Property: "A", PropertyType: "title", Operator: "contains", Value: "x"},
	})
	if !errors.Is(err, notion.ErrProviderAPI) || errRes.LogID != "log_qerr" || len(errRes.Raw) == 0 {
		t.Fatalf("expected ErrProviderAPI with LogID/Raw, got %+v, %v", errRes, err)
	}
}

// TestCreateDatabaseItem verifies row insertion, verbatim property values,
// unknown property type passthrough, title/rich_text 2,000 UTF-16 limit,
// content chunking, and uncertain creation error handling.
func TestCreateDatabaseItem(t *testing.T) {
	t.Parallel()

	srv := composiotest.NewServer(t)
	srv.HandleFunc("POST /api/v3.1/tools/execute/{slug}", func(w http.ResponseWriter, r *http.Request) {
		var req composio.ToolExecuteRequest
		_ = json.NewDecoder(r.Body).Decode(&req)
		var body struct {
			DatabaseID string `json:"database_id"`
			Properties []struct {
				Name  string `json:"name"`
				Type  string `json:"type"`
				Value string `json:"value"`
			} `json:"properties"`
			ChildBlocks []json.RawMessage `json:"child_blocks"`
		}
		_ = json.Unmarshal(req.Arguments, &body)
		switch body.DatabaseID {
		case "db-ok":
			if len(body.ChildBlocks) != 2 {
				t.Errorf("expected 2 split child_blocks, got %d", len(body.ChildBlocks))
			}
			if len(body.Properties) != 2 || body.Properties[0].Value != "  New Lead  " || body.Properties[1].Type != "custom_type" {
				t.Errorf("unexpected properties: %+v", body.Properties)
			}
			writeExecSuccess(w, "log_ins", map[string]any{
				"id":  "item-1",
				"url": "https://notion.so/item-1",
			})
		case "db-uncertain":
			writeExecSuccess(w, "log_unc", map[string]any{"status": "created"})
		default:
			writeExecFailure(w, "log_ierr", "validation_error", map[string]any{"status": 400})
		}
	})

	client := newTestClient(t, srv)

	if _, _, err := client.CreateDatabaseItem(context.Background(), notion.CreateDatabaseItemInput{}); err == nil {
		t.Fatal("expected error for missing database_id")
	}
	if _, _, err := client.CreateDatabaseItem(context.Background(), notion.CreateDatabaseItemInput{
		DatabaseID: "db-ok",
		Properties: []notion.PropertyValue{{Name: "Task"}},
	}); err == nil {
		t.Fatal("expected error for property missing type")
	}
	if _, _, err := client.CreateDatabaseItem(context.Background(), notion.CreateDatabaseItemInput{
		DatabaseID: "db-ok",
		Properties: []notion.PropertyValue{{Name: "Notes", Type: "rich_text", Value: strings.Repeat("🚀", 1001)}},
	}); !errors.Is(err, notion.ErrTextTooLong) {
		t.Fatalf("expected ErrTextTooLong for >2000 UTF-16 units, got %v", err)
	}

	res, _, err := client.CreateDatabaseItem(context.Background(), notion.CreateDatabaseItemInput{
		DatabaseID: "db-ok",
		Properties: []notion.PropertyValue{
			{Name: "Name", Type: "title", Value: "  New Lead  "},
			{Name: "Custom", Type: "custom_type", Value: "raw-val"},
		},
		Content: strings.Repeat("a", 1999) + "🚀",
		Icon:    "🔥",
		Cover:   "https://example.com/bg.png",
	})
	if err != nil {
		t.Fatalf("CreateDatabaseItem() error = %v", err)
	}
	if res.ItemID != "item-1" || res.URL != "https://notion.so/item-1" || res.LogID != "log_ins" {
		t.Fatalf("unexpected item result: %+v", res)
	}

	if _, _, uncErr := client.CreateDatabaseItem(context.Background(), notion.CreateDatabaseItemInput{DatabaseID: "db-uncertain"}); !errors.Is(uncErr, notion.ErrItemCreateUncertain) {
		t.Fatalf("expected ErrItemCreateUncertain, got %v", uncErr)
	}

	errRes, _, err := client.CreateDatabaseItem(context.Background(), notion.CreateDatabaseItemInput{DatabaseID: "db-err"})
	if !errors.Is(err, notion.ErrProviderAPI) || errRes.LogID != "log_ierr" || len(errRes.Raw) == 0 {
		t.Fatalf("expected ErrProviderAPI with LogID/Raw, got %+v, %v", errRes, err)
	}
}

// TestSearch verifies search filters, verbatim query, sorting, recognized empty
// lists, and ErrUnrecognizedResponse on malformed payloads.
func TestSearch(t *testing.T) {
	t.Parallel()

	srv := composiotest.NewServer(t)
	srv.HandleFunc("POST /api/v3.1/tools/execute/{slug}", func(w http.ResponseWriter, r *http.Request) {
		var req composio.ToolExecuteRequest
		_ = json.NewDecoder(r.Body).Decode(&req)
		var body map[string]any
		_ = json.Unmarshal(req.Arguments, &body)
		switch body["query"] {
		case "fail":
			writeExecFailure(w, "log_serr", "forbidden", map[string]any{"status": 403})
		case "bad-payload":
			writeExecSuccess(w, "log_sbad", map[string]any{"ok": true})
		case "bad-item":
			writeExecSuccess(w, "log_sbaditem", map[string]any{"results": []any{42}})
		default:
			if body["query"] != "  CRM  " {
				t.Errorf("query was trimmed: %q", body["query"])
			}
			writeExecSuccess(w, "log_search", map[string]any{
				"results": []map[string]any{
					{
						"id":     "db-9",
						"object": "database",
						"url":    "https://notion.so/db-9",
						"title":  []map[string]any{{"plain_text": "CRM"}},
					},
					{
						"id":     "pg-9",
						"object": "page",
						"url":    "https://notion.so/pg-9",
						"title":  12345,
					},
				},
				"next_cursor": "c_next",
				"has_more":    true,
			})
		}
	})

	client := newTestClient(t, srv)

	if _, _, err := client.Search(context.Background(), notion.SearchInput{ObjectType: "block"}); err == nil {
		t.Fatal("expected error for invalid object_type")
	}
	if _, _, err := client.Search(context.Background(), notion.SearchInput{SortDirection: "up"}); err == nil {
		t.Fatal("expected error for invalid sort_direction")
	}

	res, _, err := client.Search(context.Background(), notion.SearchInput{
		Query:            "  CRM  ",
		ObjectType:       "database",
		SortDirection:    "descending",
		FilterProperties: []string{"title"},
	})
	if err != nil {
		t.Fatalf("Search() error = %v", err)
	}
	if len(res.Items) != 2 || res.Items[0].Title != "CRM" || res.Items[1].Title != "" || !res.HasMore || res.NextCursor != "c_next" {
		t.Fatalf("unexpected search result: %+v", res)
	}

	for _, q := range []string{"bad-payload", "bad-item"} {
		badRes, _, badErr := client.Search(context.Background(), notion.SearchInput{Query: q})
		if !errors.Is(badErr, notion.ErrUnrecognizedResponse) || badRes.LogID == "" || len(badRes.Raw) == 0 {
			t.Fatalf("%s: expected ErrUnrecognizedResponse with LogID/Raw, got %+v, %v", q, badRes, badErr)
		}
	}

	errRes, _, err := client.Search(context.Background(), notion.SearchInput{Query: "fail"})
	if !errors.Is(err, notion.ErrProviderAPI) || errRes.LogID != "log_serr" || len(errRes.Raw) == 0 {
		t.Fatalf("expected ErrProviderAPI with LogID/Raw, got %+v, %v", errRes, err)
	}
}
