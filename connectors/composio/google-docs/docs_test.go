package docs_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"path"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
	"github.com/promovaweb/go-sdk/connectors/composio/composiotest"
	docs "github.com/promovaweb/go-sdk/connectors/composio/google-docs"
)

// newTestClient creates a docs.Client backed by a composiotest fake server.
func newTestClient(t *testing.T, handler http.HandlerFunc) *docs.Client {
	t.Helper()
	srv := composiotest.NewServer(t)
	srv.HandleFunc("POST /api/v3.1/tools/execute/{slug}", handler)
	base, err := composio.NewClient(
		composio.WithAPIKey(composio.NewSecret("test-api-key")),
		composio.WithBaseURL(srv.URL()),
	)
	if err != nil {
		t.Fatalf("composio.NewClient: %v", err)
	}
	cli, err := docs.NewClient(base, docs.WithConnectedAccountID("ca_docs_test"))
	if err != nil {
		t.Fatalf("docs.NewClient: %v", err)
	}
	return cli
}

// writeExecOK writes a successful Composio tool execution JSON response.
func writeExecOK(t *testing.T, w http.ResponseWriter, logID string, data string) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(composio.ToolExecuteResponse{
		Successful: true,
		Data:       json.RawMessage(data),
		LogID:      logID,
	}); err != nil {
		t.Errorf("encode response: %v", err)
	}
}

// TestNewClientOptionsValidation verifies NewClient and Option error branches.
func TestNewClientOptionsValidation(t *testing.T) {
	t.Parallel()

	if _, err := docs.NewClient(nil); err == nil {
		t.Fatal("expected error for nil composio client")
	}

	srv := composiotest.NewServer(t)
	base, err := composio.NewClient(
		composio.WithAPIKey(composio.NewSecret("test-key")),
		composio.WithBaseURL(srv.URL()),
	)
	if err != nil {
		t.Fatalf("composio.NewClient: %v", err)
	}

	badOpts := []struct {
		name string
		opt  docs.Option
	}{
		{"nil option", nil},
		{"empty version", docs.WithVersion("   ")},
		{"empty connected account id", docs.WithConnectedAccountID("  ")},
		{"empty user id", docs.WithUserID("")},
	}
	for _, tc := range badOpts {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if _, err := docs.NewClient(base, tc.opt); err == nil {
				t.Fatalf("expected error for %s", tc.name)
			}
		})
	}
}

// TestToolResultDecode verifies JSON object, JSON-encoded string, and empty
// payload handling in ToolResult.Decode.
func TestToolResultDecode(t *testing.T) {
	t.Parallel()

	var dst struct {
		ID string `json:"id"`
	}

	// Direct JSON object.
	r1 := docs.ToolResult{Data: json.RawMessage(`{"id":"doc_1"}`)}
	if err := r1.Decode(&dst); err != nil || dst.ID != "doc_1" {
		t.Fatalf("Decode object: id=%q err=%v", dst.ID, err)
	}

	// JSON object encoded inside a JSON string.
	r2 := docs.ToolResult{Data: json.RawMessage(`"{\"id\":\"doc_2\"}"`)}
	if err := r2.Decode(&dst); err != nil || dst.ID != "doc_2" {
		t.Fatalf("Decode quoted JSON: id=%q err=%v", dst.ID, err)
	}

	// Empty data.
	r3 := docs.ToolResult{Data: json.RawMessage("   ")}
	if err := r3.Decode(&dst); err == nil {
		t.Fatal("expected error for empty ToolResult.Data")
	}
}

// TestExecuteMarshalError verifies invalid json.RawMessage fails before HTTP.
func TestExecuteMarshalError(t *testing.T) {
	t.Parallel()

	cli := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		t.Error("unexpected HTTP call on marshal error")
		w.WriteHeader(http.StatusInternalServerError)
	})

	_, _, err := cli.DeleteContentRange(context.Background(), docs.DeleteContentRangeParams{
		DocumentID: "doc_1",
		Range:      json.RawMessage(`{invalid`),
	})
	if err == nil {
		t.Fatal("expected marshal error for invalid json.RawMessage")
	}
}

// TestAllToolsValidationAndExecution exercises every single generated tool
// method (0001 R1, R4): validates missing required fields fail before HTTP,
// empty batch slices are rejected, and valid calls hit the expected slug.
func TestAllToolsValidationAndExecution(t *testing.T) {
	t.Parallel()

	var lastSlug string
	var mu sync.Mutex
	okClient := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		lastSlug = path.Base(r.URL.Path)
		mu.Unlock()
		writeExecOK(t, w, "log_tool", `{"ok":true}`)
	})

	failClient := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("unexpected HTTP call to %s on missing required field", r.URL.Path)
		w.WriteHeader(http.StatusInternalServerError)
	})

	clientType := reflect.TypeOf(okClient)
	ctxType := reflect.TypeOf((*context.Context)(nil)).Elem()
	resType := reflect.TypeOf(docs.ToolResult{})
	respType := reflect.TypeOf((*composio.Response)(nil))
	errType := reflect.TypeOf((*error)(nil)).Elem()
	rawMsgType := reflect.TypeOf(json.RawMessage(nil))

	buildValid := func(pt reflect.Type) reflect.Value {
		v := reflect.New(pt).Elem()
		for i := range pt.NumField() {
			sf := pt.Field(i)
			tag := sf.Tag.Get("json")
			if strings.Contains(tag, ",omitzero") {
				continue
			}
			f := v.Field(i)
			switch {
			case sf.Type == rawMsgType:
				f.Set(reflect.ValueOf(json.RawMessage(`{"k":"v"}`)))
			case sf.Type.Kind() == reflect.String:
				f.SetString("sample")
			case sf.Type.Kind() == reflect.Int64:
				f.SetInt(1)
			case sf.Type.Kind() == reflect.Slice:
				sl := reflect.MakeSlice(sf.Type, 1, 1)
				el := sl.Index(0)
				switch {
				case sf.Type.Elem() == rawMsgType:
					el.Set(reflect.ValueOf(json.RawMessage(`{"req":1}`)))
				case sf.Type.Elem().Kind() == reflect.String:
					el.SetString("a")
				case sf.Type.Elem().Kind() == reflect.Slice:
					inner := reflect.MakeSlice(sf.Type.Elem(), 1, 1)
					inner.Index(0).Set(reflect.ValueOf("cell"))
					el.Set(inner)
				}
				f.Set(sl)
			}
		}
		return v
	}

	toolCount := 0
	for i := range clientType.NumMethod() {
		m := clientType.Method(i)
		mt := m.Type
		if mt.NumIn() != 3 || mt.NumOut() != 3 {
			continue
		}
		if !mt.In(1).Implements(ctxType) || mt.In(2).Kind() != reflect.Struct || !strings.HasSuffix(mt.In(2).Name(), "Params") {
			continue
		}
		if mt.Out(0) != resType || mt.Out(1) != respType || !mt.Out(2).Implements(errType) {
			continue
		}
		toolCount++

		pt := mt.In(2)
		// Valid execution.
		mu.Lock()
		lastSlug = ""
		mu.Unlock()
		out := m.Func.Call([]reflect.Value{
			reflect.ValueOf(okClient),
			reflect.ValueOf(context.Background()),
			buildValid(pt),
		})
		if !out[2].IsNil() {
			t.Fatalf("%s valid call failed: %v", m.Name, out[2].Interface())
		}
		mu.Lock()
		gotSlug := lastSlug
		mu.Unlock()
		if !strings.HasPrefix(gotSlug, "GOOGLEDOCS_") {
			t.Fatalf("%s hit unexpected slug %q", m.Name, gotSlug)
		}

		// Missing each required string/object/array field must fail before HTTP.
		for fi := range pt.NumField() {
			sf := pt.Field(fi)
			tag := sf.Tag.Get("json")
			if strings.Contains(tag, ",omitzero") {
				continue
			}
			if sf.Type.Kind() != reflect.String && sf.Type != rawMsgType && sf.Type.Kind() != reflect.Slice {
				continue
			}
			inVal := buildValid(pt)
			inVal.Field(fi).Set(reflect.Zero(sf.Type))
			res := m.Func.Call([]reflect.Value{
				reflect.ValueOf(failClient),
				reflect.ValueOf(context.Background()),
				inVal,
			})
			if res[2].IsNil() {
				t.Errorf("%s: expected error when required field %s is empty/nil", m.Name, sf.Name)
			}
		}
	}

	if toolCount != 48 {
		t.Fatalf("discovered %d tool methods, want 48", toolCount)
	}

	// Verify empty non-nil batch slices are rejected on batch/delete tools.
	if _, _, err := failClient.UpdateDocument(context.Background(), docs.UpdateDocumentParams{
		DocumentID: "doc_1",
		EditDocs:   []json.RawMessage{},
	}); err == nil {
		t.Fatal("UpdateDocument must reject empty EditDocs batch")
	}
	if _, _, err := failClient.DeleteTableColumn(context.Background(), docs.DeleteTableColumnParams{
		DocumentID: "doc_1",
		Requests:   []json.RawMessage{},
	}); err == nil {
		t.Fatal("DeleteTableColumn must reject empty Requests slice")
	}
}

// TestCreateFromMarkdown verifies happy paths (0001 R5: direct, nested,
// fallback title), validation errors, upstream errors, and missing documentId.
func TestCreateFromMarkdown(t *testing.T) {
	t.Parallel()

	t.Run("validation errors", func(t *testing.T) {
		t.Parallel()
		cli := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
			t.Error("unexpected HTTP call")
			w.WriteHeader(http.StatusInternalServerError)
		})
		if _, _, err := cli.CreateFromMarkdown(context.Background(), docs.CreateFromMarkdownInput{Markdown: "# Hi"}); err == nil {
			t.Fatal("expected error for empty title")
		}
		if _, _, err := cli.CreateFromMarkdown(context.Background(), docs.CreateFromMarkdownInput{Title: "Spec"}); err == nil {
			t.Fatal("expected error for empty markdown")
		}
	})

	t.Run("nested response with derived URL, title fallback, and verbatim markdown", func(t *testing.T) {
		t.Parallel()
		var gotSlug string
		var gotArgs docs.CreateDocumentMarkdownParams
		cli := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			gotSlug = path.Base(r.URL.Path)
			var req composio.ToolExecuteRequest
			_ = json.NewDecoder(r.Body).Decode(&req)
			_ = json.Unmarshal(req.Arguments, &gotArgs)
			writeExecOK(t, w, "log_md_1", `{"response_data":{"documentId":"doc_abc123"}}`)
		})
		rawMD := "  # Pauta\n\n- Item 1  \n"
		res, resp, err := cli.CreateFromMarkdown(context.Background(), docs.CreateFromMarkdownInput{
			Title:    "Pauta da Semana",
			Markdown: rawMD,
		})
		if err != nil {
			t.Fatalf("CreateFromMarkdown: %v", err)
		}
		if resp == nil || gotSlug != docs.SlugCreateDocumentMarkdown {
			t.Fatalf("unexpected slug=%q resp=%v", gotSlug, resp)
		}
		if gotArgs.MarkdownText != rawMD {
			t.Fatalf("MarkdownText was altered: got %q, want %q", gotArgs.MarkdownText, rawMD)
		}
		if res.DocumentID != "doc_abc123" || res.Title != "Pauta da Semana" {
			t.Fatalf("unexpected result: %+v", res)
		}
		if res.URL != "https://docs.google.com/document/d/doc_abc123/edit" {
			t.Fatalf("unexpected URL: %q", res.URL)
		}
	})

	t.Run("unrecognized non-object payload returns ErrUnrecognizedResponse", func(t *testing.T) {
		t.Parallel()
		cli := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
			writeExecOK(t, w, "log_md_unrec", `["unexpected"]`)
		})
		res, _, err := cli.CreateFromMarkdown(context.Background(), docs.CreateFromMarkdownInput{
			Title:    "Doc",
			Markdown: "# Hi",
		})
		if !errors.Is(err, docs.ErrUnrecognizedResponse) {
			t.Fatalf("err = %v, want ErrUnrecognizedResponse", err)
		}
		if res.LogID != "log_md_unrec" || len(res.Raw) == 0 {
			t.Fatalf("expected LogID and Raw preserved: %+v", res)
		}
	})

	t.Run("missing document id returns ErrCreateResultUncertain", func(t *testing.T) {
		t.Parallel()
		cli := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
			writeExecOK(t, w, "log_md_2", `{"title":"Sem ID"}`)
		})
		res, _, err := cli.CreateFromMarkdown(context.Background(), docs.CreateFromMarkdownInput{
			Title:    "Sem ID",
			Markdown: "# Texto",
		})
		if !errors.Is(err, docs.ErrCreateResultUncertain) {
			t.Fatalf("err = %v, want ErrCreateResultUncertain", err)
		}
		if res.LogID != "log_md_2" || len(res.Raw) == 0 {
			t.Fatalf("expected LogID and Raw preserved: %+v", res)
		}
	})

	t.Run("upstream error", func(t *testing.T) {
		t.Parallel()
		cli := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(composio.ToolExecuteResponse{
				Successful: false,
				Error:      "Quota exceeded",
				Data:       json.RawMessage(`{"error":{"code":429}}`),
				LogID:      "log_md_err",
			})
		})
		res, _, err := cli.CreateFromMarkdown(context.Background(), docs.CreateFromMarkdownInput{
			Title:    "Doc",
			Markdown: "# Texto",
		})
		if !errors.Is(err, docs.ErrProviderAPI) {
			t.Fatalf("err = %v, want ErrProviderAPI", err)
		}
		if res.LogID != "log_md_err" || len(res.Raw) == 0 {
			t.Fatalf("expected LogID and Raw on error: %+v", res)
		}
	})
}

// TestFillTemplate verifies copying + replacing, in-place replacing, replies
// parsing, unmatched placeholder warning without PII leak, and error branches.
func TestFillTemplate(t *testing.T) {
	t.Parallel()

	t.Run("validation errors", func(t *testing.T) {
		t.Parallel()
		cli := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
			t.Error("unexpected HTTP call")
			w.WriteHeader(http.StatusInternalServerError)
		})
		cases := []docs.FillTemplateInput{
			{Values: map[string]string{"nome": "Ana"}},
			{TemplateID: "t1", DocumentID: "d1", Values: map[string]string{"nome": "Ana"}},
			{TemplateID: "t1"},
			{TemplateID: "t1", Values: map[string]string{"   ": "Ana"}},
			{TemplateID: "t1", Values: map[string]string{"nome": "Ana", "{{nome}}": "Bia"}},
		}
		for i, in := range cases {
			if _, _, err := cli.FillTemplate(context.Background(), in); err == nil {
				t.Errorf("case %d: expected validation error", i)
			}
		}
	})

	t.Run("copy template and replace placeholders", func(t *testing.T) {
		t.Parallel()
		var order []string
		cli := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			slug := path.Base(r.URL.Path)
			var req composio.ToolExecuteRequest
			_ = json.NewDecoder(r.Body).Decode(&req)
			switch slug {
			case docs.SlugCopyDocument:
				order = append(order, "COPY")
				writeExecOK(t, w, "log_copy", `{"id":"doc_copy_1","name":"Proposta Acme","webViewLink":"https://docs.google.com/document/d/doc_copy_1/edit"}`)
			case docs.SlugReplaceAllText:
				var args docs.ReplaceAllTextParams
				_ = json.Unmarshal(req.Arguments, &args)
				order = append(order, args.FindText)
				if args.FindText == "{{cliente}}" {
					writeExecOK(t, w, "log_rep_1", `{"occurrencesChanged":2}`)
					return
				}
				writeExecOK(t, w, "log_rep_2", `{"replies":[{"replaceAllText":{"occurrencesChanged":1}}]}`)
			default:
				t.Errorf("unexpected slug %s", slug)
			}
		})

		res, _, err := cli.FillTemplate(context.Background(), docs.FillTemplateInput{
			TemplateID: "tpl_123",
			Title:      "Proposta Acme",
			Values: map[string]string{
				"valor":       "R$ 15.000",
				"{{cliente}}": "Acme Ltda",
			},
		})
		if err != nil {
			t.Fatalf("FillTemplate: %v", err)
		}
		if res.DocumentID != "doc_copy_1" || res.Title != "Proposta Acme" {
			t.Fatalf("unexpected res: %+v", res)
		}
		if len(order) != 3 || order[0] != "COPY" || order[1] != "{{cliente}}" || order[2] != "{{valor}}" {
			t.Fatalf("unexpected execution order: %v", order)
		}
		if res.Replaced["{{cliente}}"] != 2 || res.Replaced["{{valor}}"] != 1 || len(res.Unmatched) != 0 {
			t.Fatalf("unexpected counts: replaced=%v unmatched=%v", res.Replaced, res.Unmatched)
		}
	})

	t.Run("unmatched placeholder returns ErrPlaceholdersUnmatched without leaking values", func(t *testing.T) {
		t.Parallel()
		secretValue := "cliente-confidencial@example.com"
		cli := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			var req composio.ToolExecuteRequest
			_ = json.NewDecoder(r.Body).Decode(&req)
			var args docs.ReplaceAllTextParams
			_ = json.Unmarshal(req.Arguments, &args)
			if args.FindText == "MISSING_TAG" {
				writeExecOK(t, w, "log_rep_0", `{"occurrencesChanged":0}`)
				return
			}
			writeExecOK(t, w, "log_rep_1", `{"occurrencesChanged":1}`)
		})

		res, _, err := cli.FillTemplate(context.Background(), docs.FillTemplateInput{
			DocumentID: "doc_in_place",
			RawKeys:    true,
			Values: map[string]string{
				"FOUND_TAG":   "ok",
				"MISSING_TAG": secretValue,
			},
		})
		if !errors.Is(err, docs.ErrPlaceholdersUnmatched) {
			t.Fatalf("err = %v, want ErrPlaceholdersUnmatched", err)
		}
		if strings.Contains(err.Error(), secretValue) {
			t.Fatalf("error leaked replacement value: %q", err.Error())
		}
		if res.DocumentID != "doc_in_place" || len(res.Unmatched) != 1 || res.Unmatched[0] != "MISSING_TAG" {
			t.Fatalf("unexpected result: %+v", res)
		}
	})

	t.Run("self-containing value allowed, unverified and combined unmatched+unverified", func(t *testing.T) {
		t.Parallel()
		// Replacing "Ana" with "Ana Souza" (RawKeys) is permitted because it
		// only contains its own placeholder, not another placeholder.
		cliSelf := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
			writeExecOK(t, w, "log_self", `{"occurrencesChanged":2}`)
		})
		resSelf, _, err := cliSelf.FillTemplate(context.Background(), docs.FillTemplateInput{
			DocumentID: "doc_self",
			RawKeys:    true,
			Values:     map[string]string{"Ana": "Ana Souza"},
		})
		if err != nil || resSelf.Replaced["Ana"] != 2 {
			t.Fatalf("self-containing value failed: res=%+v err=%v", resSelf, err)
		}

		// Unverified only (no count info and negative count).
		cliUnv := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			var req composio.ToolExecuteRequest
			_ = json.NewDecoder(r.Body).Decode(&req)
			var args docs.ReplaceAllTextParams
			_ = json.Unmarshal(req.Arguments, &args)
			switch args.FindText {
			case "{{a}}":
				writeExecOK(t, w, "log_u_a", `{"status":"ok"}`)
			case "{{b}}":
				writeExecOK(t, w, "log_u_b", `{"occurrencesChanged":-1}`)
			default:
				writeExecOK(t, w, "log_u_c", `{"occurrencesChanged":1}`)
			}
		})
		resUnv, _, err := cliUnv.FillTemplate(context.Background(), docs.FillTemplateInput{
			DocumentID: "doc_unv",
			Values:     map[string]string{"a": "1", "b": "2", "c": "3"},
		})
		if !errors.Is(err, docs.ErrReplacementsUnverified) || errors.Is(err, docs.ErrPlaceholdersUnmatched) {
			t.Fatalf("unverified only err = %v, want only ErrReplacementsUnverified", err)
		}
		if len(resUnv.Unverified) != 2 || resUnv.Unverified[0] != "{{a}}" || resUnv.Unverified[1] != "{{b}}" || resUnv.Replaced["{{c}}"] != 1 {
			t.Fatalf("unexpected unverified result: %+v", resUnv)
		}

		// Combined: replies[].replaceAllText without occurrencesChanged (Google zero)
		// + replies without replaceAllText (unverified) -> matches both sentinels.
		cliBoth := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			var req composio.ToolExecuteRequest
			_ = json.NewDecoder(r.Body).Decode(&req)
			var args docs.ReplaceAllTextParams
			_ = json.Unmarshal(req.Arguments, &args)
			if args.FindText == "{{zero}}" {
				writeExecOK(t, w, "log_b_z", `{"replies":[{"replaceAllText":{}}]}`)
				return
			}
			writeExecOK(t, w, "log_b_u", `{"replies":[{}]}`)
		})
		resBoth, _, err := cliBoth.FillTemplate(context.Background(), docs.FillTemplateInput{
			DocumentID: "doc_both",
			Values:     map[string]string{"zero": "0", "unk": "x"},
		})
		if !errors.Is(err, docs.ErrPlaceholdersUnmatched) || !errors.Is(err, docs.ErrReplacementsUnverified) {
			t.Fatalf("combined err = %v, want both ErrPlaceholdersUnmatched and ErrReplacementsUnverified", err)
		}
		if len(resBoth.Unmatched) != 1 || resBoth.Unmatched[0] != "{{zero}}" || len(resBoth.Unverified) != 1 || resBoth.Unverified[0] != "{{unk}}" {
			t.Fatalf("unexpected combined result: %+v", resBoth)
		}
	})

	t.Run("conflicting placeholder value rejected before copy without leaking value", func(t *testing.T) {
		t.Parallel()
		cli := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
			t.Error("unexpected HTTP call when value contains another placeholder")
			w.WriteHeader(http.StatusInternalServerError)
		})
		secretVal := "Acme {{VALOR}} secreto"
		_, _, err := cli.FillTemplate(context.Background(), docs.FillTemplateInput{
			TemplateID: "tpl_1",
			Values: map[string]string{
				"cliente": secretVal,
				"valor":   "R$ 500",
			},
		})
		if !errors.Is(err, docs.ErrConflictingPlaceholderValue) {
			t.Fatalf("err = %v, want ErrConflictingPlaceholderValue", err)
		}
		if strings.Contains(err.Error(), "Acme") || strings.Contains(err.Error(), "VALOR") {
			t.Fatalf("error leaked replacement value: %q", err.Error())
		}
		// MatchCase=true allows different case without conflict, still catches exact match.
		matchCase := true
		_, _, err = cli.FillTemplate(context.Background(), docs.FillTemplateInput{
			TemplateID: "tpl_1",
			MatchCase:  &matchCase,
			Values: map[string]string{
				"cliente": "Acme {{valor}}",
				"valor":   "R$ 500",
			},
		})
		if !errors.Is(err, docs.ErrConflictingPlaceholderValue) {
			t.Fatalf("matchCase exact conflict err = %v, want ErrConflictingPlaceholderValue", err)
		}
	})

	t.Run("partial failure after copy returns DocumentID, Replaced, and Remaining", func(t *testing.T) {
		t.Parallel()
		cli := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			slug := path.Base(r.URL.Path)
			if slug == docs.SlugCopyDocument {
				writeExecOK(t, w, "log_copy_p", `{"documentId":"doc_partial_1","title":"Proposta"}`)
				return
			}
			var req composio.ToolExecuteRequest
			_ = json.NewDecoder(r.Body).Decode(&req)
			var args docs.ReplaceAllTextParams
			_ = json.Unmarshal(req.Arguments, &args)
			if args.FindText == "{{a}}" {
				writeExecOK(t, w, "log_rep_a", `{"occurrencesChanged":1}`)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(composio.ToolExecuteResponse{
				Successful: false,
				Error:      "Quota exceeded",
				Data:       json.RawMessage(`{"error":{"code":429}}`),
				LogID:      "log_rep_b_err",
			})
		})

		res, _, err := cli.FillTemplate(context.Background(), docs.FillTemplateInput{
			TemplateID: "tpl_partial",
			Values: map[string]string{
				"a": "1",
				"b": "2",
				"c": "3",
			},
		})
		if !errors.Is(err, docs.ErrProviderAPI) {
			t.Fatalf("err = %v, want ErrProviderAPI", err)
		}
		if res.DocumentID != "doc_partial_1" || res.Replaced["{{a}}"] != 1 {
			t.Fatalf("expected partial DocumentID and Replaced: %+v", res)
		}
		if len(res.Remaining) != 2 || res.Remaining[0] != "{{b}}" || res.Remaining[1] != "{{c}}" {
			t.Fatalf("Remaining = %v, want [{{b}} {{c}}]", res.Remaining)
		}
		if res.LogID != "log_rep_b_err" || len(res.Raw) == 0 {
			t.Fatalf("expected LogID and Raw preserved on partial error: %+v", res)
		}
	})

	t.Run("unrecognized copy and replace payloads return ErrUnrecognizedResponse", func(t *testing.T) {
		t.Parallel()
		cliCopyUnrec := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
			writeExecOK(t, w, "log_cu", `["bad"]`)
		})
		if _, _, err := cliCopyUnrec.FillTemplate(context.Background(), docs.FillTemplateInput{
			TemplateID: "tpl_1",
			Values:     map[string]string{"a": "1"},
		}); !errors.Is(err, docs.ErrUnrecognizedResponse) {
			t.Fatalf("copy unrecognized err = %v, want ErrUnrecognizedResponse", err)
		}

		cliRepUnrec := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
			writeExecOK(t, w, "log_ru", `["bad"]`)
		})
		res, _, err := cliRepUnrec.FillTemplate(context.Background(), docs.FillTemplateInput{
			DocumentID: "doc_1",
			Values:     map[string]string{"a": "1", "b": "2"},
		})
		if !errors.Is(err, docs.ErrUnrecognizedResponse) {
			t.Fatalf("replace unrecognized err = %v, want ErrUnrecognizedResponse", err)
		}
		if len(res.Remaining) != 2 {
			t.Fatalf("Remaining = %v, want 2 items", res.Remaining)
		}
	})

	t.Run("copy error and missing copy id and replace error", func(t *testing.T) {
		t.Parallel()
		cliCopyErr := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(composio.ToolExecuteResponse{
				Successful: false,
				Error:      "Not found",
				Data:       json.RawMessage(`{"error":{"code":404}}`),
				LogID:      "log_ce",
			})
		})
		if _, _, err := cliCopyErr.FillTemplate(context.Background(), docs.FillTemplateInput{
			TemplateID: "tpl_missing",
			Values:     map[string]string{"a": "b"},
		}); !errors.Is(err, docs.ErrProviderAPI) {
			t.Fatalf("copy err = %v, want ErrProviderAPI", err)
		}

		cliCopyNoID := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
			writeExecOK(t, w, "log_cn", `{"ok":true}`)
		})
		if _, _, err := cliCopyNoID.FillTemplate(context.Background(), docs.FillTemplateInput{
			TemplateID: "tpl_noid",
			Values:     map[string]string{"a": "b"},
		}); !errors.Is(err, docs.ErrCopyResultUncertain) {
			t.Fatalf("copy no id err = %v, want ErrCopyResultUncertain", err)
		}

		cliRepErr := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(composio.ToolExecuteResponse{
				Successful: false,
				Error:      "Forbidden",
				Data:       json.RawMessage(`{"error":{"code":403}}`),
				LogID:      "log_re",
			})
		})
		if _, _, err := cliRepErr.FillTemplate(context.Background(), docs.FillTemplateInput{
			DocumentID: "doc_1",
			Values:     map[string]string{"a": "b"},
		}); !errors.Is(err, docs.ErrProviderAPI) {
			t.Fatalf("replace err = %v, want ErrProviderAPI", err)
		}
	})
}

// TestAppendText verifies appending text, validation errors, and error handling.
func TestAppendText(t *testing.T) {
	t.Parallel()

	var captured docs.InsertTextParams
	cli := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		var req composio.ToolExecuteRequest
		_ = json.NewDecoder(r.Body).Decode(&req)
		_ = json.Unmarshal(req.Arguments, &captured)
		writeExecOK(t, w, "log_append", `{"replies":[{}]}`)
	})

	if _, _, err := cli.AppendText(context.Background(), docs.AppendTextInput{Text: "oi"}); err == nil {
		t.Fatal("expected error for missing document_id")
	}
	if _, _, err := cli.AppendText(context.Background(), docs.AppendTextInput{DocumentID: "doc_1"}); err == nil {
		t.Fatal("expected error for missing text")
	}

	res, _, err := cli.AppendText(context.Background(), docs.AppendTextInput{
		DocumentID: "doc_1",
		Text:       "  texto sem quebra automatica  ",
		TabID:      "t.0",
	})
	if err != nil {
		t.Fatalf("AppendText: %v", err)
	}
	if res.DocumentID != "doc_1" || res.LogID != "log_append" {
		t.Fatalf("unexpected res: %+v", res)
	}
	if captured.TextToInsert != "  texto sem quebra automatica  " {
		t.Fatalf("TextToInsert = %q, want verbatim text without trim or newline", captured.TextToInsert)
	}
	if captured.AppendToEnd == nil || !*captured.AppendToEnd || captured.TabID != "t.0" {
		t.Fatalf("unexpected captured params: %+v", captured)
	}

	cliErr := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(composio.ToolExecuteResponse{
			Successful: false,
			Error:      "Forbidden",
			Data:       json.RawMessage(`{"error":{"code":403}}`),
			LogID:      "log_append_err",
		})
	})
	errRes, _, err := cliErr.AppendText(context.Background(), docs.AppendTextInput{
		DocumentID: "doc_1",
		Text:       "linha",
	})
	if !errors.Is(err, docs.ErrProviderAPI) {
		t.Fatalf("err = %v, want ErrProviderAPI", err)
	}
	if errRes.LogID != "log_append_err" || len(errRes.Raw) == 0 {
		t.Fatalf("expected LogID and Raw on error: %+v", errRes)
	}
}

// TestReadText verifies plaintext extraction (including empty doc), missing
// field error, validation error, and upstream error.
func TestReadText(t *testing.T) {
	t.Parallel()

	cli := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		var req composio.ToolExecuteRequest
		_ = json.NewDecoder(r.Body).Decode(&req)
		var args docs.GetDocumentPlaintextParams
		_ = json.Unmarshal(req.Arguments, &args)
		switch args.DocumentID {
		case "doc_ok":
			writeExecOK(t, w, "log_rt_1", `{"data":{"title":"Ata","plain_text":"  Resumo da reunião\n"}}`)
		case "doc_empty":
			writeExecOK(t, w, "log_rt_2", `{"text":""}`)
		case "doc_missing":
			writeExecOK(t, w, "log_rt_3", `{"title":"Sem texto"}`)
		case "doc_non_object":
			writeExecOK(t, w, "log_rt_4", `["bad"]`)
		default:
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(composio.ToolExecuteResponse{
				Successful: false,
				Error:      "Not found",
				Data:       json.RawMessage(`{"error":{"code":404}}`),
				LogID:      "log_rt_404",
			})
		}
	})

	if _, _, err := cli.ReadText(context.Background(), docs.ReadTextInput{}); err == nil {
		t.Fatal("expected error for empty document_id")
	}

	res, _, err := cli.ReadText(context.Background(), docs.ReadTextInput{DocumentID: "doc_ok"})
	if err != nil || res.Title != "Ata" || res.Text != "  Resumo da reunião\n" {
		t.Fatalf("ReadText ok: res=%+v err=%v", res, err)
	}

	emptyRes, _, err := cli.ReadText(context.Background(), docs.ReadTextInput{DocumentID: "doc_empty"})
	if err != nil || emptyRes.Text != "" {
		t.Fatalf("ReadText empty doc: res=%+v err=%v", emptyRes, err)
	}

	for _, id := range []string{"doc_missing", "doc_non_object"} {
		if _, _, readErr := cli.ReadText(context.Background(), docs.ReadTextInput{DocumentID: id}); !errors.Is(readErr, docs.ErrDocumentTextMissing) || !errors.Is(readErr, docs.ErrUnrecognizedResponse) {
			t.Fatalf("ReadText %s: err=%v, want ErrUnrecognizedResponse+ErrDocumentTextMissing", id, readErr)
		}
	}

	errRes, _, err := cli.ReadText(context.Background(), docs.ReadTextInput{DocumentID: "doc_404"})
	if !errors.Is(err, docs.ErrProviderAPI) {
		t.Fatalf("ReadText 404: err=%v, want ErrProviderAPI", err)
	}
	if errRes.LogID != "log_rt_404" || len(errRes.Raw) == 0 {
		t.Fatalf("expected LogID and Raw on error: %+v", errRes)
	}
}

// TestExportPDF verifies inline base64, data URI, file path, URL, string size,
// missing content error, validation error, and upstream error.
func TestExportPDF(t *testing.T) {
	t.Parallel()

	samplePDF := []byte("%PDF-1.4\nhello")
	b64DataURI := "data:application/pdf;base64," + base64.StdEncoding.EncodeToString(samplePDF)

	cli := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		var req composio.ToolExecuteRequest
		_ = json.NewDecoder(r.Body).Decode(&req)
		var args docs.ExportDocumentPDFParams
		_ = json.Unmarshal(req.Arguments, &args)
		switch args.FileID {
		case "doc_b64":
			writeExecOK(t, w, "log_pdf_1", `{"data":"`+b64DataURI+`","name":"contrato.pdf"}`)
		case "doc_file_local":
			writeExecOK(t, w, "log_pdf_2", `{"file":"/tmp/contrato.pdf","size":"4096"}`)
		case "doc_file_url":
			writeExecOK(t, w, "log_pdf_3", `{"file":"https://files.example.com/contrato.pdf"}`)
		case "doc_bad_b64":
			writeExecOK(t, w, "log_pdf_4", `{"data":"!!!not-base64!!!"}`)
		case "doc_empty_b64":
			writeExecOK(t, w, "log_pdf_5", `{"data":"data:application/pdf;base64,   "}`)
		case "doc_empty_raw":
			writeExecOK(t, w, "log_pdf_6", `null`)
		case "doc_no_data":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"successful":true,"log_id":"log_pdf_7"}`))
		default:
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(composio.ToolExecuteResponse{
				Successful: false,
				Error:      "Forbidden",
				Data:       json.RawMessage(`{"error":{"code":403}}`),
			})
		}
	})

	if _, _, err := cli.ExportPDF(context.Background(), docs.ExportPDFInput{}); err == nil {
		t.Fatal("expected error for empty document_id")
	}

	r1, _, err := cli.ExportPDF(context.Background(), docs.ExportPDFInput{DocumentID: "doc_b64"})
	if err != nil {
		t.Fatalf("ExportPDF b64: %v", err)
	}
	if !bytes.Equal(r1.Data, samplePDF) || r1.MIMEType != "application/pdf" || r1.Size != int64(len(samplePDF)) || r1.FileName != "contrato.pdf" {
		t.Fatalf("unexpected b64 result: %+v", r1)
	}

	r2, _, err := cli.ExportPDF(context.Background(), docs.ExportPDFInput{DocumentID: "doc_file_local", Filename: "out.pdf"})
	if err != nil || r2.FilePath != "/tmp/contrato.pdf" || r2.Size != 4096 || r2.FileName != "out.pdf" {
		t.Fatalf("unexpected local file result: %+v err=%v", r2, err)
	}

	r3, _, err := cli.ExportPDF(context.Background(), docs.ExportPDFInput{DocumentID: "doc_file_url"})
	if err != nil || r3.DownloadURL != "https://files.example.com/contrato.pdf" {
		t.Fatalf("unexpected url result: %+v err=%v", r3, err)
	}
	if s := r3.String(); strings.Contains(s, "files.example.com") || !strings.Contains(s, "HasDownloadURL:true") {
		t.Fatalf("ExportPDFResult.String() leaked URL or missed flag: %q", s)
	}

	for _, id := range []string{"doc_bad_b64", "doc_empty_b64", "doc_empty_raw", "doc_no_data"} {
		if _, _, err := cli.ExportPDF(context.Background(), docs.ExportPDFInput{DocumentID: id}); !errors.Is(err, docs.ErrExportContentMissing) || !errors.Is(err, docs.ErrUnrecognizedResponse) {
			t.Fatalf("%s: err=%v, want ErrUnrecognizedResponse+ErrExportContentMissing", id, err)
		}
	}

	if _, _, err := cli.ExportPDF(context.Background(), docs.ExportPDFInput{DocumentID: "doc_err"}); !errors.Is(err, docs.ErrProviderAPI) {
		t.Fatalf("ExportPDF err: %v, want ErrProviderAPI", err)
	}
}

// shortWriter simulates an io.Writer that returns fewer bytes written than
// provided without returning an error.
type shortWriter struct{}

// Write returns len(p)-1 with a nil error to trigger io.ErrShortWrite.
func (shortWriter) Write(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	return len(p) - 1, nil
}

// errWriter simulates an io.Writer that always fails.
type errWriter struct {
	// err is the fixed error returned by Write.
	err error
}

// Write always returns w.err.
func (w errWriter) Write([]byte) (int, error) {
	return 0, w.err
}

// slowWriter delays each Write to verify destination write time is excluded
// from the network idle timeout.
type slowWriter struct {
	// delay is the sleep duration before writing each chunk.
	delay time.Duration
	// buf collects all bytes written by Write.
	buf bytes.Buffer
}

// Write sleeps for w.delay and appends p to w.buf.
func (w *slowWriter) Write(p []byte) (int, error) {
	time.Sleep(w.delay)
	return w.buf.Write(p)
}

// TestExportPDFTo verifies inline writes, signed URL streaming, security
// checks (https/loopback, no credentials, no redirects, URL redaction),
// size limits (ErrPDFTooLarge), incomplete downloads, and idle timeouts.
func TestExportPDFTo(t *testing.T) {
	t.Parallel()

	pdfPayload := []byte("%PDF-1.4\nstream-body")
	b64Inline := base64.StdEncoding.EncodeToString(pdfPayload)

	// Fake signed download server for happy path and error scenarios.
	dlSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("x-api-key") != "" || r.Header.Get("Authorization") != "" {
			t.Errorf("signed download must not carry credentials: %v", r.Header)
		}
		switch r.URL.Path {
		case "/ok.pdf":
			w.Header().Set("Content-Type", "application/pdf")
			w.Header().Set("Content-Length", strconv.Itoa(len(pdfPayload)))
			_, _ = w.Write(pdfPayload)
		case "/redirect":
			http.Redirect(w, r, "/ok.pdf", http.StatusFound)
		case "/forbidden":
			w.WriteHeader(http.StatusForbidden)
		case "/big-cl":
			w.Header().Set("Content-Length", "99999")
			w.WriteHeader(http.StatusOK)
		case "/big-chunked":
			flusher, _ := w.(http.Flusher)
			w.WriteHeader(http.StatusOK)
			if flusher != nil {
				flusher.Flush()
			}
			_, _ = w.Write(bytes.Repeat([]byte("A"), 64))
		case "/truncated":
			w.Header().Set("Content-Length", "100")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("short"))
		case "/slow-headers":
			time.Sleep(120 * time.Millisecond)
			w.WriteHeader(http.StatusOK)
		case "/slow-body":
			flusher, _ := w.(http.Flusher)
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("part1"))
			if flusher != nil {
				flusher.Flush()
			}
			time.Sleep(120 * time.Millisecond)
			_, _ = w.Write([]byte("part2"))
		case "/two-chunks":
			flusher, _ := w.(http.Flusher)
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("chunk1"))
			if flusher != nil {
				flusher.Flush()
			}
			_, _ = w.Write([]byte("chunk2"))
		}
	}))
	defer dlSrv.Close()

	// Closed server to exercise transport error sanitization.
	closedSrv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	closedURL := closedSrv.URL + "/secret-token-xyz"
	closedSrv.Close()

	localhostURL := strings.Replace(dlSrv.URL, "127.0.0.1", "localhost", 1) + "/ok.pdf"

	cli := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		var req composio.ToolExecuteRequest
		_ = json.NewDecoder(r.Body).Decode(&req)
		var args docs.ExportDocumentPDFParams
		_ = json.Unmarshal(req.Arguments, &args)
		switch args.FileID {
		case "inline":
			writeExecOK(t, w, "log_i", `{"data":"`+b64Inline+`"}`)
		case "filepath_only":
			writeExecOK(t, w, "log_fp", `{"file_path":"/remote/tmp/a.pdf"}`)
		case "url_ok":
			writeExecOK(t, w, "log_u1", `{"s3url":"`+dlSrv.URL+`/ok.pdf"}`)
		case "url_localhost":
			writeExecOK(t, w, "log_ul", `{"s3url":"`+localhostURL+`"}`)
		case "url_redirect":
			writeExecOK(t, w, "log_u2", `{"s3url":"`+dlSrv.URL+`/redirect"}`)
		case "url_403":
			writeExecOK(t, w, "log_u3", `{"s3url":"`+dlSrv.URL+`/forbidden"}`)
		case "url_big_cl":
			writeExecOK(t, w, "log_u4", `{"s3url":"`+dlSrv.URL+`/big-cl"}`)
		case "url_big_chunked":
			writeExecOK(t, w, "log_u5", `{"s3url":"`+dlSrv.URL+`/big-chunked"}`)
		case "url_truncated":
			writeExecOK(t, w, "log_u6", `{"s3url":"`+dlSrv.URL+`/truncated"}`)
		case "url_slow_headers":
			writeExecOK(t, w, "log_u7", `{"s3url":"`+dlSrv.URL+`/slow-headers"}`)
		case "url_slow_body":
			writeExecOK(t, w, "log_u8", `{"s3url":"`+dlSrv.URL+`/slow-body"}`)
		case "url_two_chunks":
			writeExecOK(t, w, "log_u9", `{"s3url":"`+dlSrv.URL+`/two-chunks"}`)
		case "url_closed":
			writeExecOK(t, w, "log_u10", `{"s3url":"`+closedURL+`"}`)
		case "url_bad":
			writeExecOK(t, w, "log_b1", `{"s3url":"://bad"}`)
		case "url_ftp":
			writeExecOK(t, w, "log_b2", `{"s3url":"ftp://example.com/a.pdf"}`)
		case "url_http_remote":
			writeExecOK(t, w, "log_b3", `{"s3url":"http://example.com/a.pdf"}`)
		case "url_userinfo":
			writeExecOK(t, w, "log_b4", `{"s3url":"https://user:pass@example.com/a.pdf"}`)
		case "url_fragment":
			writeExecOK(t, w, "log_b5", `{"s3url":"https://example.com/a.pdf#sec"}`)
		default:
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(composio.ToolExecuteResponse{
				Successful: false,
				Error:      "Not found",
				Data:       json.RawMessage(`{"error":{"code":404}}`),
			})
		}
	})

	// Input validation.
	var buf bytes.Buffer
	var nilCtx context.Context
	if _, _, err := cli.ExportPDFTo(nilCtx, docs.ExportPDFInput{DocumentID: "inline"}, &buf); err == nil {
		t.Fatal("expected error for nil ctx")
	}
	if _, _, err := cli.ExportPDFTo(context.Background(), docs.ExportPDFInput{DocumentID: "inline"}, nil); err == nil {
		t.Fatal("expected error for nil writer")
	}
	if _, _, err := cli.ExportPDFTo(context.Background(), docs.ExportPDFInput{DocumentID: "inline", MaxBytes: -1}, &buf); err == nil {
		t.Fatal("expected error for negative MaxBytes")
	}
	if _, _, err := cli.ExportPDFTo(context.Background(), docs.ExportPDFInput{DocumentID: "missing"}, &buf); !errors.Is(err, docs.ErrProviderAPI) {
		t.Fatalf("upstream err = %v, want ErrProviderAPI", err)
	}

	// Inline writes: ok, too large, writer error, short write.
	buf.Reset()
	res, _, err := cli.ExportPDFTo(context.Background(), docs.ExportPDFInput{DocumentID: "inline"}, &buf)
	if err != nil || !bytes.Equal(buf.Bytes(), pdfPayload) || res.BytesWritten != int64(len(pdfPayload)) {
		t.Fatalf("inline ok: bytes=%q res=%+v err=%v", buf.Bytes(), res, err)
	}
	if _, _, err := cli.ExportPDFTo(context.Background(), docs.ExportPDFInput{DocumentID: "inline", MaxBytes: 5}, &buf); !errors.Is(err, docs.ErrPDFTooLarge) {
		t.Fatalf("inline too large: err=%v, want ErrPDFTooLarge", err)
	}
	if _, _, err := cli.ExportPDFTo(context.Background(), docs.ExportPDFInput{DocumentID: "inline"}, errWriter{err: errors.New("disk full")}); err == nil {
		t.Fatal("expected inline writer error")
	}
	if _, _, err := cli.ExportPDFTo(context.Background(), docs.ExportPDFInput{DocumentID: "inline"}, shortWriter{}); !errors.Is(err, io.ErrShortWrite) {
		t.Fatalf("inline short write: err=%v, want io.ErrShortWrite", err)
	}

	// FilePath only has no downloadable bytes/URL.
	if _, _, err := cli.ExportPDFTo(context.Background(), docs.ExportPDFInput{DocumentID: "filepath_only"}, &buf); !errors.Is(err, docs.ErrExportContentMissing) {
		t.Fatalf("filepath_only: err=%v, want ErrExportContentMissing", err)
	}

	// Streaming happy path (127.0.0.1 and localhost).
	for _, id := range []string{"url_ok", "url_localhost"} {
		buf.Reset()
		r, _, err := cli.ExportPDFTo(context.Background(), docs.ExportPDFInput{DocumentID: id}, &buf)
		if err != nil || !bytes.Equal(buf.Bytes(), pdfPayload) || r.BytesWritten != int64(len(pdfPayload)) {
			t.Fatalf("%s: bytes=%q res=%+v err=%v", id, buf.Bytes(), r, err)
		}
	}

	// Invalid signed URLs.
	for _, id := range []string{"url_bad", "url_ftp", "url_http_remote", "url_userinfo", "url_fragment"} {
		if _, _, err := cli.ExportPDFTo(context.Background(), docs.ExportPDFInput{DocumentID: id}, &buf); err == nil {
			t.Errorf("%s: expected URL validation error", id)
		}
	}

	// Redirect, HTTP 403, Content-Length > MaxBytes, chunked > MaxBytes, truncated.
	if _, _, err := cli.ExportPDFTo(context.Background(), docs.ExportPDFInput{DocumentID: "url_redirect"}, &buf); err == nil {
		t.Fatal("expected redirect error")
	}
	if _, _, err := cli.ExportPDFTo(context.Background(), docs.ExportPDFInput{DocumentID: "url_403"}, &buf); err == nil {
		t.Fatal("expected 403 error")
	}
	if _, _, err := cli.ExportPDFTo(context.Background(), docs.ExportPDFInput{DocumentID: "url_big_cl", MaxBytes: 100}, &buf); !errors.Is(err, docs.ErrPDFTooLarge) {
		t.Fatalf("big-cl: err=%v, want ErrPDFTooLarge", err)
	}
	if _, _, err := cli.ExportPDFTo(context.Background(), docs.ExportPDFInput{DocumentID: "url_big_chunked", MaxBytes: 10}, &buf); !errors.Is(err, docs.ErrPDFTooLarge) {
		t.Fatalf("big-chunked: err=%v, want ErrPDFTooLarge", err)
	}
	if _, _, err := cli.ExportPDFTo(context.Background(), docs.ExportPDFInput{DocumentID: "url_truncated"}, &buf); !errors.Is(err, docs.ErrIncompleteDownload) {
		t.Fatalf("truncated: err=%v, want ErrIncompleteDownload", err)
	}

	// Stream writer error and short write.
	if _, _, err := cli.ExportPDFTo(context.Background(), docs.ExportPDFInput{DocumentID: "url_ok"}, errWriter{err: errors.New("write fail")}); err == nil {
		t.Fatal("expected stream writer error")
	}
	if _, _, err := cli.ExportPDFTo(context.Background(), docs.ExportPDFInput{DocumentID: "url_ok"}, shortWriter{}); !errors.Is(err, io.ErrShortWrite) {
		t.Fatalf("stream short write: err=%v, want io.ErrShortWrite", err)
	}

	// Idle timeout on headers and during body read.
	if _, _, err := cli.ExportPDFTo(context.Background(), docs.ExportPDFInput{DocumentID: "url_slow_headers", IdleTimeout: 30 * time.Millisecond}, &buf); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("slow headers: err=%v, want context.DeadlineExceeded", err)
	}
	if _, _, err := cli.ExportPDFTo(context.Background(), docs.ExportPDFInput{DocumentID: "url_slow_body", IdleTimeout: 30 * time.Millisecond}, &buf); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("slow body: err=%v, want context.DeadlineExceeded", err)
	}

	// Slow local writer must NOT trigger idle timeout.
	sw := &slowWriter{delay: 40 * time.Millisecond}
	if _, _, err := cli.ExportPDFTo(context.Background(), docs.ExportPDFInput{DocumentID: "url_two_chunks", IdleTimeout: 25 * time.Millisecond}, sw); err != nil {
		t.Fatalf("slow writer should not trigger idle timeout: %v", err)
	}

	// Closed server transport error must not leak signed URL.
	if _, _, err := cli.ExportPDFTo(context.Background(), docs.ExportPDFInput{DocumentID: "url_closed"}, &buf); err == nil || strings.Contains(err.Error(), "secret-token-xyz") {
		t.Fatalf("closed server error leaked URL or was nil: %v", err)
	}

	// Canceled context during body read.
	cCtx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if _, _, err := cli.ExportPDFTo(cCtx, docs.ExportPDFInput{DocumentID: "url_slow_body", IdleTimeout: time.Second}, &buf); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("canceled ctx during read: err=%v, want DeadlineExceeded", err)
	}
}

// TestConcurrencyAndNoRetryOnWrite verifies Client is safe for concurrent use
// and write calls are executed at most once even on 5xx responses (0001 R6).
func TestConcurrencyAndNoRetryOnWrite(t *testing.T) {
	t.Parallel()

	var writeCalls atomic.Int32
	cli := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if path.Base(r.URL.Path) == docs.SlugInsertText {
			writeCalls.Add(1)
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"error":"internal"}`))
			return
		}
		writeExecOK(t, w, "log_conc", `{"text":"ok"}`)
	})

	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			res, _, err := cli.ReadText(context.Background(), docs.ReadTextInput{DocumentID: "doc_1"})
			if err != nil || res.Text != "ok" {
				t.Errorf("concurrent ReadText: res=%+v err=%v", res, err)
			}
		}()
	}
	wg.Wait()

	_, _, err := cli.AppendText(context.Background(), docs.AppendTextInput{
		DocumentID: "doc_1",
		Text:       "write once",
	})
	if err == nil {
		t.Fatal("expected error on 500 write response")
	}
	if got := writeCalls.Load(); got != 1 {
		t.Fatalf("write calls = %d, want 1 (writes must never retry)", got)
	}
}
