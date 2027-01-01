package gmail_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
	"github.com/promovaweb/go-sdk/connectors/composio/composiotest"
	gmail "github.com/promovaweb/go-sdk/connectors/composio/gmail"
)

// roundTripFunc adapts a function to http.RoundTripper for in-memory tests.
type roundTripFunc func(*http.Request) (*http.Response, error)

// RoundTrip invokes f(req).
func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

// newInMemoryGmailClient creates a gmail.Client backed by an in-memory HTTP
// round tripper for fast, deterministic tests.
func newInMemoryGmailClient(
	t *testing.T,
	dispatch func(slug string, req composio.ToolExecuteRequest) composio.ToolExecuteResponse,
) *gmail.Client {
	t.Helper()
	tr := roundTripFunc(func(r *http.Request) (*http.Response, error) {
		slug := strings.TrimPrefix(r.URL.Path, "/api/v3.1/tools/execute/")
		var req composio.ToolExecuteRequest
		bodyBytes, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(bodyBytes, &req)
		execResp := dispatch(slug, req)
		raw, _ := json.Marshal(execResp)
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": {"application/json"}},
			Body:       io.NopCloser(bytes.NewReader(raw)),
		}, nil
	})
	base, err := composio.NewClient(
		composio.WithAPIKey(composio.NewSecret("test-key")),
		composio.WithBaseURL("https://composio.test"),
		composio.WithHTTPClient(&http.Client{Transport: tr}),
	)
	if err != nil {
		t.Fatalf("new composio client: %v", err)
	}
	cli, err := gmail.NewClient(base)
	if err != nil {
		t.Fatalf("new gmail client: %v", err)
	}
	return cli
}

// TestNewClientOptionsAndDecode exercises constructor validation, options,
// Version, and ToolResult.Decode edge cases.
func TestNewClientOptionsAndDecode(t *testing.T) {
	t.Parallel()

	if _, err := gmail.NewClient(nil); err == nil {
		t.Fatal("expected error for nil composio client")
	}

	srv := composiotest.NewServer(t)
	base, err := composio.NewClient(
		composio.WithAPIKey(composio.NewSecret("test-key")),
		composio.WithBaseURL(srv.URL()),
	)
	if err != nil {
		t.Fatalf("new base: %v", err)
	}

	if _, err = gmail.NewClient(base, nil); err == nil {
		t.Fatal("expected error for nil option")
	}
	if _, err = gmail.NewClient(base, gmail.WithVersion("  ")); err == nil {
		t.Fatal("expected error for empty version")
	}
	if _, err = gmail.NewClient(base, gmail.WithConnectedAccountID("  ")); err == nil {
		t.Fatal("expected error for empty connected account id")
	}
	if _, err = gmail.NewClient(base, gmail.WithUserID("  ")); err == nil {
		t.Fatal("expected error for empty user id")
	}

	cli, err := gmail.NewClient(base,
		gmail.WithVersion("20261299_00"),
		gmail.WithConnectedAccountID("ca_1"),
		gmail.WithUserID("u_1"),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	if cli.Version() != "20261299_00" {
		t.Fatalf("Version() = %q, want 20261299_00", cli.Version())
	}

	// ToolResult.Decode: empty, object, quoted JSON string.
	var dst map[string]string
	if err := (gmail.ToolResult{}).Decode(&dst); err == nil {
		t.Fatal("expected error decoding empty ToolResult")
	}
	if err := (gmail.ToolResult{Data: json.RawMessage(`{"id":"m1"}`)}).Decode(&dst); err != nil || dst["id"] != "m1" {
		t.Fatalf("Decode object failed: err=%v dst=%v", err, dst)
	}
	quoted, _ := json.Marshal(`{"id":"m2"}`)
	if err := (gmail.ToolResult{Data: quoted}).Decode(&dst); err != nil || dst["id"] != "m2" {
		t.Fatalf("Decode quoted JSON string failed: err=%v dst=%v", err, dst)
	}
	// Quoted plain non-JSON string returns unmarshal error.
	plainStr, _ := json.Marshal("plain text")
	if err := (gmail.ToolResult{Data: plainStr}).Decode(&dst); err == nil {
		t.Fatal("expected error decoding quoted plain string into map")
	}
}

// TestExecuteMarshalError exercises the json.Marshal failure branch in execute
// by passing invalid json.RawMessage into a raw object parameter.
func TestExecuteMarshalError(t *testing.T) {
	t.Parallel()

	cli := newInMemoryGmailClient(t, func(string, composio.ToolExecuteRequest) composio.ToolExecuteResponse {
		t.Fatal("should not reach server on marshal error")
		return composio.ToolExecuteResponse{}
	})
	_, _, err := cli.CreateFilter(context.Background(), gmail.CreateFilterParams{
		Action:   json.RawMessage(`{invalid`),
		Criteria: json.RawMessage(`{"from":"a@b.com"}`),
	})
	if err == nil || !strings.Contains(err.Error(), "encode") {
		t.Fatalf("expected marshal error, got: %v", err)
	}
}

// TestAll63ToolsAndRequiredValidation exercises every generated tool method on
// *Client: happy path execution, required parameter rejection, and optional
// pointer serialization (false/0).
func TestAll63ToolsAndRequiredValidation(t *testing.T) {
	t.Parallel()

	var executed []string
	cli := newInMemoryGmailClient(t, func(slug string, _ composio.ToolExecuteRequest) composio.ToolExecuteResponse {
		executed = append(executed, slug)
		return composio.ToolExecuteResponse{
			Successful: true,
			Data:       json.RawMessage(`{"ok":true}`),
			LogID:      "log_all",
		}
	})

	clientType := reflect.TypeOf(cli)
	ctxType := reflect.TypeOf((*context.Context)(nil)).Elem()
	resType := reflect.TypeOf(gmail.ToolResult{})
	respType := reflect.TypeOf((*composio.Response)(nil))
	errType := reflect.TypeOf((*error)(nil)).Elem()
	rawMsgType := reflect.TypeOf(json.RawMessage(nil))

	toolCount := 0
	for i := range clientType.NumMethod() {
		m := clientType.Method(i)
		mt := m.Type
		if mt.NumIn() != 3 || mt.NumOut() != 3 {
			continue
		}
		if !mt.In(1).Implements(ctxType) || mt.In(2).Kind() != reflect.Struct {
			continue
		}
		if !strings.HasSuffix(mt.In(2).Name(), "Params") {
			continue
		}
		if mt.Out(0) != resType || mt.Out(1) != respType || !mt.Out(2).Implements(errType) {
			continue
		}
		toolCount++
		paramsType := mt.In(2)

		// Build valid params with all required fields filled.
		buildValid := func() reflect.Value {
			v := reflect.New(paramsType).Elem()
			for j := range paramsType.NumField() {
				sf := paramsType.Field(j)
				tag := sf.Tag.Get("json")
				if strings.Contains(tag, ",omitzero") {
					continue
				}
				f := v.Field(j)
				switch {
				case sf.Type == rawMsgType:
					f.Set(reflect.ValueOf(json.RawMessage(`{"k":"v"}`)))
				case sf.Type.Kind() == reflect.String:
					f.SetString("val")
				case sf.Type.Kind() == reflect.Slice:
					sl := reflect.MakeSlice(sf.Type, 1, 1)
					if sf.Type.Elem().Kind() == reflect.String {
						sl.Index(0).SetString("item1")
					}
					f.Set(sl)
				}
			}
			return v
		}

		// 1. Happy path must succeed.
		out := m.Func.Call([]reflect.Value{
			reflect.ValueOf(cli),
			reflect.ValueOf(context.Background()),
			buildValid(),
		})
		if !out[2].IsNil() {
			t.Fatalf("%s happy path failed: %v", m.Name, out[2].Interface())
		}

		// 2. Each required field cleared must fail validation before HTTP call.
		for j := range paramsType.NumField() {
			sf := paramsType.Field(j)
			tag := sf.Tag.Get("json")
			if strings.Contains(tag, ",omitzero") {
				continue
			}
			v := buildValid()
			v.Field(j).Set(reflect.Zero(sf.Type))
			outErr := m.Func.Call([]reflect.Value{
				reflect.ValueOf(cli),
				reflect.ValueOf(context.Background()),
				v,
			})
			if outErr[2].IsNil() {
				t.Fatalf("%s(%s): expected error when required field is zero", m.Name, sf.Name)
			}
		}
	}

	if toolCount != 63 {
		t.Fatalf("discovered %d tool methods, want 63", toolCount)
	}
	if len(executed) != 63 {
		t.Fatalf("executed %d HTTP calls, want 63", len(executed))
	}

	// Verify batch tools reject empty non-nil slices as well.
	if _, _, err := cli.BatchDeleteMessages(context.Background(), gmail.BatchDeleteMessagesParams{
		MessageIDs: []string{},
	}); err == nil {
		t.Fatal("BatchDeleteMessages must reject empty slice")
	}
	if _, _, err := cli.BatchModifyMessages(context.Background(), gmail.BatchModifyMessagesParams{
		MessageIDs: []string{},
	}); err == nil {
		t.Fatal("BatchModifyMessages must reject empty slice")
	}
	if _, _, err := cli.ForwardMessage(context.Background(), gmail.ForwardMessageParams{
		MessageID:  "msg_1",
		Recipients: []string{},
	}); err == nil {
		t.Fatal("ForwardMessage must reject empty recipients slice")
	}

	// Verify optional *bool=false and *int64=0 serialize explicitly without null.
	falseVal := false
	zeroVal := int64(0)
	var capturedArgs map[string]any
	cliCheck := newInMemoryGmailClient(t, func(_ string, req composio.ToolExecuteRequest) composio.ToolExecuteResponse {
		_ = json.Unmarshal(req.Arguments, &capturedArgs)
		return composio.ToolExecuteResponse{Successful: true, Data: json.RawMessage(`{}`), LogID: "log_ptr"}
	})
	if _, _, err := cliCheck.FetchEmails(context.Background(), gmail.FetchEmailsParams{
		IncludeSpamTrash: &falseVal,
		MaxResults:       &zeroVal,
	}); err != nil {
		t.Fatalf("FetchEmails pointer check: %v", err)
	}
	if v, ok := capturedArgs["include_spam_trash"]; !ok || v != false {
		t.Fatalf("include_spam_trash = %#v, want false", v)
	}
	if v, ok := capturedArgs["max_results"]; !ok || v != float64(0) {
		t.Fatalf("max_results = %#v, want 0", v)
	}
}

// TestSendMessageShortcut exercises SendMessage happy path, nested response,
// validation, upstream error, and uncertain result without PII leakage.
func TestSendMessageShortcut(t *testing.T) {
	t.Parallel()

	cli := newInMemoryGmailClient(t, func(slug string, req composio.ToolExecuteRequest) composio.ToolExecuteResponse {
		if slug != gmail.SlugSendEmail {
			t.Fatalf("unexpected slug %s", slug)
		}
		var args map[string]any
		_ = json.Unmarshal(req.Arguments, &args)
		switch args["subject"] {
		case "nested":
			return composio.ToolExecuteResponse{
				Successful: true,
				Data:       json.RawMessage(`{"response_data":{"messageId":"msg_nested","threadId":"th_nested"}}`),
				LogID:      "log_s1",
			}
		case "missing_id":
			return composio.ToolExecuteResponse{
				Successful: true,
				Data:       json.RawMessage(`{"status":"queued"}`),
				LogID:      "log_s2",
			}
		case "fail":
			return composio.ToolExecuteResponse{
				Successful: false,
				Error:      "Gmail quota exceeded",
				LogID:      "log_s3",
			}
		default:
			return composio.ToolExecuteResponse{
				Successful: true,
				Data:       json.RawMessage(`{"id":"msg_1","threadId":"th_1"}`),
				LogID:      "log_s0",
			}
		}
	})

	// Validation: missing recipient, missing subject+body.
	if _, _, err := cli.SendMessage(context.Background(), gmail.SendMessageInput{Subject: "Hi"}); err == nil {
		t.Fatal("expected recipient validation error")
	}
	if _, _, err := cli.SendMessage(context.Background(), gmail.SendMessageInput{To: "secret@example.com"}); err == nil {
		t.Fatal("expected subject/body validation error")
	} else if strings.Contains(err.Error(), "secret@example.com") {
		t.Fatalf("validation error leaked email address: %v", err)
	}

	// Happy path (direct object).
	res, _, err := cli.SendMessage(context.Background(), gmail.SendMessageInput{
		To:      "alice@example.com",
		Subject: "Hello",
		Body:    "Body text",
	})
	if err != nil {
		t.Fatalf("SendMessage: %v", err)
	}
	if res.MessageID != "msg_1" || res.ThreadID != "th_1" || len(res.Raw) == 0 {
		t.Fatalf("unexpected SendMessageResult: %+v", res)
	}

	// Happy path (nested response_data).
	resNested, _, err := cli.SendMessage(context.Background(), gmail.SendMessageInput{
		CC:      []string{"cc@example.com"},
		Subject: "nested",
	})
	if err != nil || resNested.MessageID != "msg_nested" || resNested.ThreadID != "th_nested" {
		t.Fatalf("nested SendMessage failed: err=%v res=%+v", err, resNested)
	}

	// Missing essential ID -> ErrSendResultUncertain.
	resUncertain, _, err := cli.SendMessage(context.Background(), gmail.SendMessageInput{
		To:      "alice@example.com",
		Subject: "missing_id",
	})
	if !errors.Is(err, gmail.ErrSendResultUncertain) || len(resUncertain.Raw) == 0 {
		t.Fatalf("expected ErrSendResultUncertain with Raw, got err=%v res=%+v", err, resUncertain)
	}

	// Upstream provider error.
	if _, _, err := cli.SendMessage(context.Background(), gmail.SendMessageInput{
		To:      "alice@example.com",
		Subject: "fail",
	}); !errors.Is(err, gmail.ErrProviderAPI) {
		t.Fatalf("expected ErrProviderAPI, got %v", err)
	}
}

// TestReplyThreadShortcut exercises ReplyThread happy path, fallback thread ID,
// validation, upstream error, and ErrSendResultUncertain.
func TestReplyThreadShortcut(t *testing.T) {
	t.Parallel()

	cli := newInMemoryGmailClient(t, func(slug string, req composio.ToolExecuteRequest) composio.ToolExecuteResponse {
		if slug != gmail.SlugReplyToThread {
			t.Fatalf("unexpected slug %s", slug)
		}
		var args map[string]any
		_ = json.Unmarshal(req.Arguments, &args)
		switch args["thread_id"] {
		case "th_missing":
			return composio.ToolExecuteResponse{
				Successful: true,
				Data:       json.RawMessage(`{"ok":true}`),
				LogID:      "log_r1",
			}
		case "th_fail":
			return composio.ToolExecuteResponse{
				Successful: false,
				Error:      "Gmail thread not found",
				LogID:      "log_r2",
			}
		default:
			return composio.ToolExecuteResponse{
				Successful: true,
				Data:       json.RawMessage(`{"data":{"message_id":"msg_reply_1"}}`),
				LogID:      "log_r0",
			}
		}
	})

	if _, _, err := cli.ReplyThread(context.Background(), gmail.ReplyThreadInput{Body: "Hi"}); err == nil {
		t.Fatal("expected thread_id error")
	}
	if _, _, err := cli.ReplyThread(context.Background(), gmail.ReplyThreadInput{ThreadID: "th_1"}); err == nil {
		t.Fatal("expected body error")
	}

	res, _, err := cli.ReplyThread(context.Background(), gmail.ReplyThreadInput{
		ThreadID: "th_1",
		Body:     "Thanks!",
	})
	if err != nil {
		t.Fatalf("ReplyThread: %v", err)
	}
	if res.MessageID != "msg_reply_1" || res.ThreadID != "th_1" {
		t.Fatalf("unexpected ReplyThreadResult: %+v", res)
	}

	if _, _, err := cli.ReplyThread(context.Background(), gmail.ReplyThreadInput{
		ThreadID: "th_missing",
		Body:     "Hi",
	}); !errors.Is(err, gmail.ErrSendResultUncertain) {
		t.Fatalf("expected ErrSendResultUncertain, got %v", err)
	}

	if _, _, err := cli.ReplyThread(context.Background(), gmail.ReplyThreadInput{
		ThreadID: "th_fail",
		Body:     "Hi",
	}); !errors.Is(err, gmail.ErrProviderAPI) {
		t.Fatalf("expected ErrProviderAPI, got %v", err)
	}
}

// TestSearchMessagesShortcut exercises SearchMessages parsing, pagination,
// validation, and upstream error propagation.
func TestSearchMessagesShortcut(t *testing.T) {
	t.Parallel()

	cli := newInMemoryGmailClient(t, func(slug string, req composio.ToolExecuteRequest) composio.ToolExecuteResponse {
		if slug != gmail.SlugFetchEmails {
			t.Fatalf("unexpected slug %s", slug)
		}
		var args map[string]any
		_ = json.Unmarshal(req.Arguments, &args)
		if args["query"] == "fail" {
			return composio.ToolExecuteResponse{
				Successful: false,
				Error:      "Gmail rate limit exceeded",
				Data:       json.RawMessage(`{"error":{"code":429}}`),
				LogID:      "log_q_fail",
			}
		}
		if args["query"] == "empty_estimate" {
			return composio.ToolExecuteResponse{
				Successful: true,
				Data:       json.RawMessage(`{"resultSizeEstimate":0}`),
				LogID:      "log_q_empty",
			}
		}
		if args["query"] == "empty_token" {
			return composio.ToolExecuteResponse{
				Successful: true,
				Data:       json.RawMessage(`{"nextPageToken":"tok_only"}`),
				LogID:      "log_q_tok",
			}
		}
		if args["query"] == "unrecognized" {
			return composio.ToolExecuteResponse{
				Successful: true,
				Data:       json.RawMessage(`{"unexpected":true}`),
				LogID:      "log_q_unrec",
			}
		}
		if args["query"] == "non_object" {
			return composio.ToolExecuteResponse{
				Successful: true,
				Data:       json.RawMessage(`[]`),
				LogID:      "log_q_nonobj",
			}
		}
		if args["query"] == "bad_list" {
			return composio.ToolExecuteResponse{
				Successful: true,
				Data:       json.RawMessage(`{"messages":"not-an-array"}`),
				LogID:      "log_q_badlist",
			}
		}
		if args["query"] == "bad_item" {
			return composio.ToolExecuteResponse{
				Successful: true,
				Data:       json.RawMessage(`{"messages":[123]}`),
				LogID:      "log_q_baditem",
			}
		}
		return composio.ToolExecuteResponse{
			Successful: true,
			Data: json.RawMessage(`{
				"messages":[
					{
						"messageId":"m1",
						"threadId":"t1",
						"subject":"Invoice #1",
						"sender":"billing@example.com",
						"to":"me@example.com",
						"messageTimestamp":"2027-01-01T10:00:00Z",
						"snippet":"Attached PDF",
						"labelIds":["INBOX","UNREAD"]
					},
					{
						"id":"m2",
						"subject":"No labels"
					}
				],
				"nextPageToken":"tok_2"
			}`),
			LogID: "log_q1",
		}
	})

	if _, _, err := cli.SearchMessages(context.Background(), gmail.SearchMessagesInput{MaxResults: -1}); err == nil {
		t.Fatal("expected negative max_results error")
	}

	res, _, err := cli.SearchMessages(context.Background(), gmail.SearchMessagesInput{
		Query:      "has:attachment",
		MaxResults: 10,
	})
	if err != nil {
		t.Fatalf("SearchMessages: %v", err)
	}
	if len(res.Messages) != 2 || res.Messages[0].ID != "m1" || res.Messages[0].Subject != "Invoice #1" || len(res.Messages[0].LabelIDs) != 2 || len(res.Messages[1].LabelIDs) != 0 {
		t.Fatalf("unexpected SearchMessagesResult: %+v", res)
	}
	if res.NextPageToken != "tok_2" || len(res.Raw) == 0 {
		t.Fatalf("unexpected pagination/raw: %+v", res)
	}

	resEmpty, _, err := cli.SearchMessages(context.Background(), gmail.SearchMessagesInput{Query: "empty_estimate"})
	if err != nil || len(resEmpty.Messages) != 0 {
		t.Fatalf("empty_estimate SearchMessages failed: err=%v res=%+v", err, resEmpty)
	}
	resTok, _, err := cli.SearchMessages(context.Background(), gmail.SearchMessagesInput{Query: "empty_token"})
	if err != nil || len(resTok.Messages) != 0 || resTok.NextPageToken != "tok_only" {
		t.Fatalf("empty_token SearchMessages failed: err=%v res=%+v", err, resTok)
	}

	for _, q := range []string{"unrecognized", "non_object", "bad_list", "bad_item"} {
		resBad, _, badErr := cli.SearchMessages(context.Background(), gmail.SearchMessagesInput{Query: q})
		if !errors.Is(badErr, gmail.ErrUnrecognizedResponse) || resBad.LogID == "" || len(resBad.Raw) == 0 {
			t.Fatalf("%s: expected ErrUnrecognizedResponse with LogID+Raw, got err=%v res=%+v", q, badErr, resBad)
		}
	}

	if resFail, _, failErr := cli.SearchMessages(context.Background(), gmail.SearchMessagesInput{Query: "fail"}); !errors.Is(failErr, gmail.ErrProviderAPI) || resFail.LogID != "log_q_fail" || len(resFail.Raw) == 0 {
		t.Fatalf("expected ErrProviderAPI with LogID+Raw, got err=%v res=%+v", failErr, resFail)
	}
}

// TestComposeDraftShortcut exercises ComposeDraft happy path with nested
// message object, validation, upstream error, and ErrDraftResultUncertain.
func TestComposeDraftShortcut(t *testing.T) {
	t.Parallel()

	cli := newInMemoryGmailClient(t, func(slug string, req composio.ToolExecuteRequest) composio.ToolExecuteResponse {
		if slug != gmail.SlugCreateDraft {
			t.Fatalf("unexpected slug %s", slug)
		}
		var args map[string]any
		_ = json.Unmarshal(req.Arguments, &args)
		switch args["subject"] {
		case "missing":
			return composio.ToolExecuteResponse{
				Successful: true,
				Data:       json.RawMessage(`{"ok":true}`),
				LogID:      "log_d1",
			}
		case "fail":
			return composio.ToolExecuteResponse{
				Successful: false,
				Error:      "Gmail forbidden",
				LogID:      "log_d2",
			}
		default:
			return composio.ToolExecuteResponse{
				Successful: true,
				Data:       json.RawMessage(`{"id":"fallback_id","draftId":"r_draft_1","message":{"id":"m_draft_1","threadId":"th_draft_1"}}`),
				LogID:      "log_d0",
			}
		}
	})

	if _, _, err := cli.ComposeDraft(context.Background(), gmail.ComposeDraftInput{}); err == nil {
		t.Fatal("expected validation error for empty draft")
	}

	res, _, err := cli.ComposeDraft(context.Background(), gmail.ComposeDraftInput{
		To:      "client@example.com",
		Subject: "Follow-up",
		Body:    "Draft body",
	})
	if err != nil {
		t.Fatalf("ComposeDraft: %v", err)
	}
	if res.DraftID != "r_draft_1" || res.MessageID != "m_draft_1" || res.ThreadID != "th_draft_1" {
		t.Fatalf("unexpected ComposeDraftResult: %+v", res)
	}

	if _, _, err := cli.ComposeDraft(context.Background(), gmail.ComposeDraftInput{Subject: "missing"}); !errors.Is(err, gmail.ErrDraftResultUncertain) {
		t.Fatalf("expected ErrDraftResultUncertain, got %v", err)
	}

	if _, _, err := cli.ComposeDraft(context.Background(), gmail.ComposeDraftInput{Subject: "fail"}); !errors.Is(err, gmail.ErrProviderAPI) {
		t.Fatalf("expected ErrProviderAPI, got %v", err)
	}
}

// TestDownloadAttachmentShortcut exercises inline base64url, padded base64url,
// standard base64, invalid base64, file reference, missing content, validation,
// and upstream errors.
func TestDownloadAttachmentShortcut(t *testing.T) {
	t.Parallel()

	payload := []byte("%PDF-1.4 invoice content +/=")
	rawURL := base64.RawURLEncoding.EncodeToString(payload)
	paddedURL := base64.URLEncoding.EncodeToString([]byte("hi"))
	stdB64 := base64.StdEncoding.EncodeToString([]byte{0xfb, 0xff, 0xfe})
	rawStdB64 := base64.RawStdEncoding.EncodeToString([]byte{0xfb, 0xff})

	cli := newInMemoryGmailClient(t, func(slug string, req composio.ToolExecuteRequest) composio.ToolExecuteResponse {
		if slug != gmail.SlugGetAttachment {
			t.Fatalf("unexpected slug %s", slug)
		}
		var args map[string]any
		_ = json.Unmarshal(req.Arguments, &args)
		switch args["attachment_id"] {
		case "att_rawurl":
			return composio.ToolExecuteResponse{
				Successful: true,
				Data:       json.RawMessage(`{"data":"` + rawURL + `","mimeType":"application/pdf"}`),
				LogID:      "log_a1",
			}
		case "att_padurl":
			return composio.ToolExecuteResponse{
				Successful: true,
				Data:       json.RawMessage(`{"data":"` + paddedURL + `","size":2,"fileName":"note.txt"}`),
				LogID:      "log_a2",
			}
		case "att_std":
			return composio.ToolExecuteResponse{
				Successful: true,
				Data:       json.RawMessage(`{"data":"` + stdB64 + `"}`),
				LogID:      "log_a3",
			}
		case "att_rawstd":
			return composio.ToolExecuteResponse{
				Successful: true,
				Data:       json.RawMessage(`{"data":"` + rawStdB64 + `"}`),
				LogID:      "log_a3b",
			}
		case "att_zero":
			return composio.ToolExecuteResponse{
				Successful: true,
				Data:       json.RawMessage(`{"data":""}`),
				LogID:      "log_a3c",
			}
		case "att_badb64":
			return composio.ToolExecuteResponse{
				Successful: true,
				Data:       json.RawMessage(`{"data":"!!!not-base64!!!"}`),
				LogID:      "log_a4",
			}
		case "att_file":
			return composio.ToolExecuteResponse{
				Successful: true,
				Data:       json.RawMessage(`{"file":"/tmp/downloaded.pdf","size":1234}`),
				LogID:      "log_a5",
			}
		case "att_empty":
			return composio.ToolExecuteResponse{
				Successful: true,
				Data:       json.RawMessage(`{"fileName":"empty.pdf"}`),
				LogID:      "log_a6",
			}
		case "att_nonobj":
			return composio.ToolExecuteResponse{
				Successful: true,
				Data:       json.RawMessage(`[]`),
				LogID:      "log_a7",
			}
		case "att_badjson":
			return composio.ToolExecuteResponse{
				Successful: true,
				Data:       json.RawMessage(`"{invalid"`),
				LogID:      "log_a8",
			}
		default:
			return composio.ToolExecuteResponse{
				Successful: false,
				Error:      "Gmail attachment not found",
				LogID:      "log_afail",
			}
		}
	})

	// Validation errors.
	if _, _, err := cli.DownloadAttachment(context.Background(), gmail.DownloadAttachmentInput{AttachmentID: "a", FileName: "f"}); err == nil {
		t.Fatal("expected message_id error")
	}
	if _, _, err := cli.DownloadAttachment(context.Background(), gmail.DownloadAttachmentInput{MessageID: "m", FileName: "f"}); err == nil {
		t.Fatal("expected attachment_id error")
	}
	if _, _, err := cli.DownloadAttachment(context.Background(), gmail.DownloadAttachmentInput{MessageID: "m", AttachmentID: "a"}); err == nil {
		t.Fatal("expected file_name error")
	}

	// RawURLEncoding inline data.
	res1, _, err := cli.DownloadAttachment(context.Background(), gmail.DownloadAttachmentInput{
		MessageID:    "m1",
		AttachmentID: "att_rawurl",
		FileName:     "invoice.pdf",
	})
	if err != nil || !bytes.Equal(res1.Data, payload) || res1.FileName != "invoice.pdf" || res1.Size != int64(len(payload)) {
		t.Fatalf("att_rawurl failed: err=%v res=%+v", err, res1)
	}

	// URLEncoding padded inline data.
	res2, _, err := cli.DownloadAttachment(context.Background(), gmail.DownloadAttachmentInput{
		MessageID:    "m1",
		AttachmentID: "att_padurl",
		FileName:     "fallback.txt",
	})
	if err != nil || string(res2.Data) != "hi" || res2.FileName != "note.txt" || res2.Size != 2 {
		t.Fatalf("att_padurl failed: err=%v res=%+v", err, res2)
	}

	// Standard base64 inline data (with and without padding) and empty 0-byte attachment.
	res3, _, err := cli.DownloadAttachment(context.Background(), gmail.DownloadAttachmentInput{
		MessageID:    "m1",
		AttachmentID: "att_std",
		FileName:     "bin.dat",
	})
	if err != nil || !bytes.Equal(res3.Data, []byte{0xfb, 0xff, 0xfe}) {
		t.Fatalf("att_std failed: err=%v res=%+v", err, res3)
	}
	resRawStd, _, err := cli.DownloadAttachment(context.Background(), gmail.DownloadAttachmentInput{
		MessageID:    "m1",
		AttachmentID: "att_rawstd",
		FileName:     "bin2.dat",
	})
	if err != nil || !bytes.Equal(resRawStd.Data, []byte{0xfb, 0xff}) {
		t.Fatalf("att_rawstd failed: err=%v res=%+v", err, resRawStd)
	}
	resZero, _, err := cli.DownloadAttachment(context.Background(), gmail.DownloadAttachmentInput{
		MessageID:    "m1",
		AttachmentID: "att_zero",
		FileName:     "empty.txt",
	})
	if err != nil || resZero.Data == nil || len(resZero.Data) != 0 {
		t.Fatalf("att_zero failed: err=%v res=%+v", err, resZero)
	}

	// Invalid base64 returns clear decode error.
	if _, _, err = cli.DownloadAttachment(context.Background(), gmail.DownloadAttachmentInput{
		MessageID:    "m1",
		AttachmentID: "att_badb64",
		FileName:     "bad.pdf",
	}); err == nil {
		t.Fatal("expected decode error for invalid base64")
	}

	// File reference response.
	resFile, _, err := cli.DownloadAttachment(context.Background(), gmail.DownloadAttachmentInput{
		MessageID:    "m1",
		AttachmentID: "att_file",
		FileName:     "doc.pdf",
	})
	if err != nil || resFile.FilePath != "/tmp/downloaded.pdf" || resFile.Size != 1234 {
		t.Fatalf("att_file failed: err=%v res=%+v", err, resFile)
	}

	// Missing content -> ErrAttachmentContentMissing; non-object -> ErrUnrecognizedResponse.
	if _, _, err = cli.DownloadAttachment(context.Background(), gmail.DownloadAttachmentInput{
		MessageID:    "m1",
		AttachmentID: "att_empty",
		FileName:     "x.pdf",
	}); !errors.Is(err, gmail.ErrAttachmentContentMissing) {
		t.Fatalf("att_empty: expected ErrAttachmentContentMissing, got %v", err)
	}
	for _, id := range []string{"att_nonobj", "att_badjson"} {
		if resBad, _, badErr := cli.DownloadAttachment(context.Background(), gmail.DownloadAttachmentInput{
			MessageID:    "m1",
			AttachmentID: id,
			FileName:     "x.pdf",
		}); !errors.Is(badErr, gmail.ErrUnrecognizedResponse) || resBad.LogID == "" {
			t.Fatalf("%s: expected ErrUnrecognizedResponse with LogID, got err=%v res=%+v", id, badErr, resBad)
		}
	}

	// Upstream provider error.
	if _, _, err := cli.DownloadAttachment(context.Background(), gmail.DownloadAttachmentInput{
		MessageID:    "m1",
		AttachmentID: "att_fail",
		FileName:     "x.pdf",
	}); !errors.Is(err, gmail.ErrProviderAPI) {
		t.Fatalf("expected ErrProviderAPI, got %v", err)
	}
}

// errReader is an io.Reader that always returns an error.
type errReader struct{}

// Read returns an error to test attachment body read failures.
func (errReader) Read([]byte) (int, error) {
	return 0, errors.New("read failed")
}

// TestAttachmentsUploadAndSecurity verifies Attachments upload via
// Files.RequestUpload + PutPresigned for SendMessage, ReplyThread, and
// ComposeDraft, including header line-break rejection and no presigned URL
// leakage.
func TestAttachmentsUploadAndSecurity(t *testing.T) {
	t.Parallel()

	var uploadedBodies [][]byte
	var lastAttachmentRaw json.RawMessage
	var lastSubject string
	var lastBody string
	uploadRequests := 0
	failRequestUpload := false
	incompleteUpload := false
	useLegacyURL := false
	failPutPresigned := false

	tr := roundTripFunc(func(r *http.Request) (*http.Response, error) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/api/v3.1/files/upload/request":
			uploadRequests++
			if failRequestUpload {
				return &http.Response{
					StatusCode: http.StatusInternalServerError,
					Header:     http.Header{"Content-Type": {"application/json"}},
					Body:       io.NopCloser(strings.NewReader(`{"message":"upload request failed"}`)),
				}, nil
			}
			var body string
			switch {
			case incompleteUpload:
				body = `{"id":"f1","key":""}`
			case useLegacyURL:
				body = `{"id":"f1","key":"s3/key-legacy","newPresignedUrl":"https://storage.test/presigned/secret-sig-123"}`
			default:
				body = `{"id":"f1","key":"s3/key-1","new_presigned_url":"https://storage.test/presigned/secret-sig-123"}`
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": {"application/json"}},
				Body:       io.NopCloser(strings.NewReader(body)),
			}, nil

		case r.Method == http.MethodPut && strings.HasPrefix(r.URL.Path, "/presigned/"):
			if r.Header.Get(composio.HeaderAPIKey) != "" {
				t.Error("Composio API key must not be sent to presigned URL")
			}
			if failPutPresigned {
				return &http.Response{
					StatusCode: http.StatusForbidden,
					Header:     make(http.Header),
					Body:       io.NopCloser(strings.NewReader("denied")),
				}, nil
			}
			b, _ := io.ReadAll(r.Body)
			uploadedBodies = append(uploadedBodies, b)
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     make(http.Header),
				Body:       io.NopCloser(strings.NewReader("")),
			}, nil

		default:
			var req composio.ToolExecuteRequest
			b, _ := io.ReadAll(r.Body)
			_ = json.Unmarshal(b, &req)
			var args map[string]json.RawMessage
			_ = json.Unmarshal(req.Arguments, &args)
			lastAttachmentRaw = args["attachment"]
			_ = json.Unmarshal(args["subject"], &lastSubject)
			_ = json.Unmarshal(args["body"], &lastBody)
			execResp := composio.ToolExecuteResponse{
				Successful: true,
				Data:       json.RawMessage(`{"id":"ok_1","threadId":"th_1"}`),
				LogID:      "log_att",
			}
			raw, _ := json.Marshal(execResp)
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": {"application/json"}},
				Body:       io.NopCloser(bytes.NewReader(raw)),
			}, nil
		}
	})

	base, err := composio.NewClient(
		composio.WithAPIKey(composio.NewSecret("test-key")),
		composio.WithBaseURL("https://composio.test"),
		composio.WithHTTPClient(&http.Client{Transport: tr}),
	)
	if err != nil {
		t.Fatalf("new composio client: %v", err)
	}
	cli, err := gmail.NewClient(base)
	if err != nil {
		t.Fatalf("new gmail client: %v", err)
	}

	// Single attachment in SendMessage must be serialized as a JSON object (never a JSON string),
	// and user Subject/Body must not be trimmed.
	_, _, err = cli.SendMessage(context.Background(), gmail.SendMessageInput{
		To:      "alice@example.com",
		Subject: "  Invoice  ",
		Body:    "  Attached body\n",
		Attachments: []gmail.AttachmentInput{
			{Name: "invoice.pdf", MIMEType: "application/pdf", Body: strings.NewReader("pdf-bytes")},
		},
	})
	if err != nil {
		t.Fatalf("SendMessage with attachment: %v", err)
	}
	trimmedAtt := bytes.TrimSpace(lastAttachmentRaw)
	if len(trimmedAtt) == 0 || trimmedAtt[0] != '{' || !strings.Contains(string(trimmedAtt), `"s3key":"s3/key-1"`) || len(uploadedBodies) != 1 {
		t.Fatalf("expected JSON object for 1 attachment, got raw=%s uploads=%d", string(lastAttachmentRaw), len(uploadedBodies))
	}
	if lastSubject != "  Invoice  " || lastBody != "  Attached body\n" {
		t.Fatalf("user content was trimmed: subject=%q body=%q", lastSubject, lastBody)
	}

	// Multiple attachments in ReplyThread must be serialized as a JSON array (never a JSON string).
	useLegacyURL = true
	_, _, err = cli.ReplyThread(context.Background(), gmail.ReplyThreadInput{
		ThreadID: "th_1",
		Body:     "Two files",
		Attachments: []gmail.AttachmentInput{
			{Name: "a.txt", MIMEType: "text/plain", Body: strings.NewReader("a")},
			{Name: "b.txt", MIMEType: "text/plain", Body: strings.NewReader("b")},
		},
	})
	if err != nil {
		t.Fatalf("ReplyThread with 2 attachments: %v", err)
	}
	trimmedAtt = bytes.TrimSpace(lastAttachmentRaw)
	if len(trimmedAtt) == 0 || trimmedAtt[0] != '[' || !strings.Contains(string(trimmedAtt), "s3/key-legacy") {
		t.Fatalf("expected JSON array for 2 attachments, got %s", string(lastAttachmentRaw))
	}
	useLegacyURL = false

	// Attachment in ComposeDraft.
	_, _, err = cli.ComposeDraft(context.Background(), gmail.ComposeDraftInput{
		Subject: "Draft with file",
		Attachments: []gmail.AttachmentInput{
			{Name: "notes.txt", MIMEType: "text/plain", Body: strings.NewReader("notes")},
		},
	})
	if err != nil {
		t.Fatalf("ComposeDraft with attachment: %v", err)
	}

	// Validate all attachments before uploading the first, and enforce 20 MiB total limit.
	beforeReqs := uploadRequests
	if _, _, err = cli.SendMessage(context.Background(), gmail.SendMessageInput{
		To:      "a@b.com",
		Subject: "Sub",
		Attachments: []gmail.AttachmentInput{
			{Name: "first.txt", MIMEType: "text/plain", Body: strings.NewReader("ok")},
			{Name: "second.txt", MIMEType: "invalid", Body: strings.NewReader("bad")},
		},
	}); err == nil {
		t.Fatal("expected validation error when second attachment is invalid")
	}
	if uploadRequests != beforeReqs {
		t.Fatalf("partial upload attempted: before=%d after=%d", beforeReqs, uploadRequests)
	}

	oversize := bytes.NewReader(make([]byte, gmail.MaxAttachmentsBytes+1))
	if _, _, err = cli.SendMessage(context.Background(), gmail.SendMessageInput{
		To:      "a@b.com",
		Subject: "Too large",
		Attachments: []gmail.AttachmentInput{
			{Name: "big.bin", MIMEType: "application/octet-stream", Body: oversize},
		},
	}); !errors.Is(err, gmail.ErrAttachmentsTooLarge) {
		t.Fatalf("expected ErrAttachmentsTooLarge, got %v", err)
	}
	if uploadRequests != beforeReqs {
		t.Fatalf("upload attempted for oversize attachment: before=%d after=%d", beforeReqs, uploadRequests)
	}

	// Blank recipients inside CC/BCC/ExtraRecipients and ExtraRecipients without To must be rejected.
	if _, _, err = cli.SendMessage(context.Background(), gmail.SendMessageInput{To: "a@b.com", CC: []string{"  "}, Subject: "Hi"}); err == nil {
		t.Fatal("expected error for blank CC recipient")
	}
	if _, _, err = cli.SendMessage(context.Background(), gmail.SendMessageInput{CC: []string{"c@d.com"}, ExtraRecipients: []string{"e@f.com"}, Subject: "Hi"}); err == nil {
		t.Fatal("expected error for ExtraRecipients without To")
	}

	// Line breaks in subject, recipients, and attachment names must be rejected.
	if _, _, err = cli.SendMessage(context.Background(), gmail.SendMessageInput{To: "a@b.com", Subject: "Hi\r\nBcc:evil@x.com"}); err == nil {
		t.Fatal("expected error for line break in subject")
	}
	if _, _, err = cli.SendMessage(context.Background(), gmail.SendMessageInput{To: "a@b.com\n", Subject: "Hi"}); err == nil {
		t.Fatal("expected error for line break in To")
	}
	if _, _, err = cli.SendMessage(context.Background(), gmail.SendMessageInput{To: "a@b.com", CC: []string{"c@d.com\r"}, Subject: "Hi"}); err == nil {
		t.Fatal("expected error for line break in CC")
	}
	if _, _, err = cli.ReplyThread(context.Background(), gmail.ReplyThreadInput{ThreadID: "th\n1", Body: "Hi"}); err == nil {
		t.Fatal("expected error for line break in ThreadID")
	}
	if _, _, err = cli.ComposeDraft(context.Background(), gmail.ComposeDraftInput{Subject: "Bad\nSubject"}); err == nil {
		t.Fatal("expected error for line break in draft subject")
	}

	// Attachment validation error branches.
	badAttachments := []gmail.AttachmentInput{
		{Name: "bad\nname.pdf", MIMEType: "application/pdf", Body: strings.NewReader("x")},
		{Name: "../evil.pdf", MIMEType: "application/pdf", Body: strings.NewReader("x")},
		{Name: "..", MIMEType: "application/pdf", Body: strings.NewReader("x")},
		{Name: "ok.pdf", MIMEType: "pdf", Body: strings.NewReader("x")},
		{Name: "ok.pdf", MIMEType: "application/pdf", Body: nil},
		{Name: "ok.pdf", MIMEType: "application/pdf", Body: errReader{}},
	}
	for _, bad := range badAttachments {
		if _, _, err = cli.SendMessage(context.Background(), gmail.SendMessageInput{
			To:          "a@b.com",
			Subject:     "Sub",
			Attachments: []gmail.AttachmentInput{bad},
		}); err == nil {
			t.Fatalf("expected validation error for attachment %+v", bad)
		}
	}

	// Upload failure branches across helpers (and verify presigned URL never leaks).
	failRequestUpload = true
	if _, _, err = cli.ReplyThread(context.Background(), gmail.ReplyThreadInput{
		ThreadID:    "th_1",
		Body:        "Hi",
		Attachments: []gmail.AttachmentInput{{Name: "a.pdf", MIMEType: "application/pdf", Body: strings.NewReader("x")}},
	}); err == nil {
		t.Fatal("expected RequestUpload error")
	}
	failRequestUpload = false

	incompleteUpload = true
	if _, _, err = cli.ComposeDraft(context.Background(), gmail.ComposeDraftInput{
		Subject:     "Draft",
		Attachments: []gmail.AttachmentInput{{Name: "a.pdf", MIMEType: "application/pdf", Body: strings.NewReader("x")}},
	}); err == nil {
		t.Fatal("expected incomplete upload target error")
	}
	incompleteUpload = false

	failPutPresigned = true
	if _, _, err = cli.SendMessage(context.Background(), gmail.SendMessageInput{
		To:          "a@b.com",
		Subject:     "Sub",
		Attachments: []gmail.AttachmentInput{{Name: "a.pdf", MIMEType: "application/pdf", Body: strings.NewReader("x")}},
	}); err == nil {
		t.Fatal("expected PutPresigned error")
	} else if strings.Contains(err.Error(), "secret-sig-123") {
		t.Fatalf("PutPresigned error leaked presigned URL: %v", err)
	}
}

// TestDownloadAttachmentSanitizationAndString verifies path traversal
// sanitization on FileName, line-break rejection, and signed URL redaction in
// DownloadAttachmentResult.String.
func TestDownloadAttachmentSanitizationAndString(t *testing.T) {
	t.Parallel()

	cli := newInMemoryGmailClient(t, func(_ string, req composio.ToolExecuteRequest) composio.ToolExecuteResponse {
		var args map[string]any
		_ = json.Unmarshal(req.Arguments, &args)
		switch args["attachment_id"] {
		case "att_traversal":
			return composio.ToolExecuteResponse{
				Successful: true,
				Data:       json.RawMessage(`{"fileName":"../../etc/passwd","s3url":"https://s3.test/bucket/file?X-Amz-Signature=supersecret"}`),
				LogID:      "log_t1",
			}
		case "att_winpath":
			return composio.ToolExecuteResponse{
				Successful: true,
				Data:       json.RawMessage(`{"fileName":"C:\\temp\\dir\\report\u0000.pdf","file":"/var/tmp/report.pdf"}`),
				LogID:      "log_t2",
			}
		default:
			return composio.ToolExecuteResponse{
				Successful: true,
				Data:       json.RawMessage(`{"fileName":"..","file":"/var/tmp/fallback.pdf"}`),
				LogID:      "log_t3",
			}
		}
	})

	if _, _, err := cli.DownloadAttachment(context.Background(), gmail.DownloadAttachmentInput{
		MessageID:    "m1",
		AttachmentID: "a1",
		FileName:     "bad\nname.pdf",
	}); err == nil {
		t.Fatal("expected error for line break in FileName")
	}
	if _, _, err := cli.DownloadAttachment(context.Background(), gmail.DownloadAttachmentInput{
		MessageID:    "m1",
		AttachmentID: "a1",
		FileName:     "..",
	}); err == nil {
		t.Fatal("expected error for dotdot FileName")
	}

	res1, _, err := cli.DownloadAttachment(context.Background(), gmail.DownloadAttachmentInput{
		MessageID:    "m1",
		AttachmentID: "att_traversal",
		FileName:     "safe.pdf",
	})
	if err != nil {
		t.Fatalf("att_traversal: %v", err)
	}
	if res1.FileName != "passwd" || strings.ContainsAny(res1.FileName, `/\`) {
		t.Fatalf("FileName not sanitized to base name: %q", res1.FileName)
	}
	if s := res1.String(); strings.Contains(s, "supersecret") || !strings.Contains(s, "[redacted-url]") {
		t.Fatalf("String() leaked signed URL: %q", s)
	}

	res2, _, err := cli.DownloadAttachment(context.Background(), gmail.DownloadAttachmentInput{
		MessageID:    "m1",
		AttachmentID: "att_winpath",
		FileName:     "safe.pdf",
	})
	if err != nil || res2.FileName != "report.pdf" {
		t.Fatalf("att_winpath failed: err=%v fileName=%q", err, res2.FileName)
	}
	if s := res2.String(); !strings.Contains(s, "/var/tmp/report.pdf") {
		t.Fatalf("String() should preserve non-URL local ref: %q", s)
	}

	res3, _, err := cli.DownloadAttachment(context.Background(), gmail.DownloadAttachmentInput{
		MessageID:    "m1",
		AttachmentID: "att_dotdot",
		FileName:     "safe.pdf",
	})
	if err != nil || res3.FileName != "safe.pdf" {
		t.Fatalf("att_dotdot should fallback to caller FileName: err=%v fileName=%q", err, res3.FileName)
	}
}
