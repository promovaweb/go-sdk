package youtube

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
)

// newTestClient constructs a YouTube client backed by an httptest server.
func newTestClient(t *testing.T, handler http.Handler) *Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)

	base, err := composio.NewClient(composio.WithAPIKey(composio.NewSecret("test-api-key")), composio.WithBaseURL(srv.URL))
	if err != nil {
		t.Fatalf("composio.NewClient() error = %v", err)
	}
	c, err := NewClient(base, WithConnectedAccountID("ca_test"), WithUserID("user_test"))
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	return c
}

// TestClientConstructionAndOptions verifies NewClient validation and options.
func TestClientConstructionAndOptions(t *testing.T) {
	t.Parallel()

	if _, err := NewClient(nil); err == nil {
		t.Fatal("expected error for nil composio client")
	}

	base, err := composio.NewClient(composio.WithAPIKey(composio.NewSecret("test-key")))
	if err != nil {
		t.Fatalf("composio.NewClient() error = %v", err)
	}

	if _, optErr := NewClient(base, nil); optErr == nil {
		t.Fatal("expected error for nil option")
	}
	if _, optErr := NewClient(base, WithVersion("  ")); optErr == nil {
		t.Fatal("expected error for blank version")
	}
	if _, optErr := NewClient(base, WithConnectedAccountID(" ")); optErr == nil {
		t.Fatal("expected error for blank connected account ID")
	}
	if _, optErr := NewClient(base, WithUserID(" ")); optErr == nil {
		t.Fatal("expected error for blank user ID")
	}

	c, err := NewClient(base, WithVersion(" 20261221_00 "), WithConnectedAccountID(" ca_1 "), WithUserID(" u_1 "))
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	if c.Version() != "20261221_00" || c.connectedAccountID != "ca_1" || c.userID != "u_1" {
		t.Fatalf("unexpected client fields: %+v", c)
	}

	if _, _, err := c.execute(context.Background(), SlugSearch, make(chan int)); err == nil {
		t.Fatal("expected marshal error for unsupported argument type")
	}
}

// TestToolResultDecodeAndString verifies ToolResult.Decode and redacted String output.
func TestToolResultDecodeAndString(t *testing.T) {
	t.Parallel()

	var empty ToolResult
	if err := empty.Decode(&map[string]any{}); err == nil {
		t.Fatal("expected error decoding empty ToolResult")
	}
	if empty.String() != "youtube.ToolResult{}" {
		t.Fatalf("unexpected empty String(): %q", empty.String())
	}

	res := ToolResult{
		LogID: "log_abc",
		Data:  json.RawMessage(`"{\"id\":\"vid1\",\"streamName\":\"top-secret-key\"}"`),
	}
	var decoded struct {
		ID string `json:"id"`
	}
	if err := res.Decode(&decoded); err != nil {
		t.Fatalf("Decode() error = %v", err)
	}
	if decoded.ID != "vid1" {
		t.Fatalf("decoded.ID = %q, want vid1", decoded.ID)
	}
	s := res.String()
	if s != "youtube.ToolResult{log_id=log_abc}" || strings.Contains(s, "top-secret-key") {
		t.Fatalf("unexpected String(): %q", s)
	}
}

// TestCreateLiveChatMessageSendsJSONSnippet verifies snippet is encoded as a JSON object.
func TestCreateLiveChatMessageSendsJSONSnippet(t *testing.T) {
	t.Parallel()

	var captured map[string]any
	c := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Errorf("decode body: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"successful":true,"log_id":"log_chat_1","data":{"id":"msg_1"}}`))
	}))

	snippet := json.RawMessage(`{"liveChatId":"lc_1","type":"textMessageEvent","textMessageDetails":{"messageText":"hello"}}`)
	res, _, err := c.CreateLiveChatMessage(context.Background(), CreateLiveChatMessageParams{
		Part:    []string{"snippet"},
		Snippet: snippet,
	})
	if err != nil {
		t.Fatalf("CreateLiveChatMessage() error = %v", err)
	}
	if res.LogID != "log_chat_1" {
		t.Fatalf("LogID = %q, want log_chat_1", res.LogID)
	}
	argsMap, ok := captured["arguments"].(map[string]any)
	if !ok {
		t.Fatalf("arguments not a JSON object: %#v", captured["arguments"])
	}
	if _, isObj := argsMap["snippet"].(map[string]any); !isObj {
		t.Fatalf("snippet must be sent as a JSON object, got %T (%#v)", argsMap["snippet"], argsMap["snippet"])
	}
}

// TestAllGeneratedToolsValidationAndExecution exercises all 113 generated methods.
func TestAllGeneratedToolsValidationAndExecution(t *testing.T) {
	t.Parallel()

	var calls atomic.Int64
	c := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"successful":true,"log_id":"log_gen","data":{"ok":true}}`))
	}))

	clientVal := reflect.ValueOf(c)
	clientType := clientVal.Type()
	ctxVal := reflect.ValueOf(context.Background())

	toolMethods := 0
	for i := 0; i < clientType.NumMethod(); i++ {
		m := clientType.Method(i)
		if m.Type.NumIn() != 3 || m.Type.NumOut() != 3 {
			continue
		}
		paramType := m.Type.In(2)
		if paramType.Kind() != reflect.Struct || !strings.HasSuffix(paramType.Name(), "Params") {
			continue
		}
		toolMethods++

		// Exercise each required field validation one by one.
		full := populateRequiredParams(paramType)
		for fIdx := 0; fIdx < paramType.NumField(); fIdx++ {
			sf := paramType.Field(fIdx)
			if strings.Contains(sf.Tag.Get("json"), "omitzero") {
				continue
			}
			// Only string, json.RawMessage, and slices have validation checks.
			ft := sf.Type
			if ft.Kind() != reflect.String && ft.Kind() != reflect.Slice {
				continue
			}
			partial := reflect.New(paramType).Elem()
			partial.Set(full)
			partial.Field(fIdx).Set(reflect.Zero(ft))

			out := m.Func.Call([]reflect.Value{clientVal, ctxVal, partial})
			if out[2].IsNil() {
				t.Fatalf("%s: expected validation error when %s is zero", m.Name, sf.Name)
			}
		}

		// Execute with all required params populated.
		out := m.Func.Call([]reflect.Value{clientVal, ctxVal, full})
		if !out[2].IsNil() {
			t.Fatalf("%s: unexpected error with populated params: %v", m.Name, out[2].Interface())
		}
	}

	if toolMethods != 113 {
		t.Fatalf("tested %d tool methods, want 113", toolMethods)
	}
	if calls.Load() != 113 {
		t.Fatalf("expected 113 HTTP tool calls, got %d", calls.Load())
	}
}

// populateRequiredParams builds a sample params struct with all required fields set.
func populateRequiredParams(t reflect.Type) reflect.Value {
	v := reflect.New(t).Elem()
	for i := 0; i < t.NumField(); i++ {
		sf := t.Field(i)
		if strings.Contains(sf.Tag.Get("json"), "omitzero") {
			continue
		}
		f := v.Field(i)
		switch sf.Type.Kind() {
		case reflect.String:
			f.SetString("val")
		case reflect.Bool:
			f.SetBool(true)
		case reflect.Int64:
			f.SetInt(1)
		case reflect.Float64:
			f.SetFloat(1.0)
		case reflect.Slice:
			if sf.Type == reflect.TypeOf(json.RawMessage(nil)) {
				f.SetBytes([]byte(`{"ok":true}`))
			} else if sf.Type.Elem().Kind() == reflect.String {
				f.Set(reflect.ValueOf([]string{"a"}))
			} else {
				elem := reflect.MakeSlice(sf.Type, 1, 1)
				elem.Index(0).SetBytes([]byte(`{"ok":true}`))
				f.Set(elem)
			}
		}
	}
	return v
}

// failingReader returns a fixed error on every Read call.
type failingReader struct {
	// err is the error returned by Read.
	err error
}

// Read returns f.err immediately.
func (f failingReader) Read([]byte) (int, error) { return 0, f.err }

// faultySeeker wraps a bytes.Reader with injectable Seek and Read failures.
type faultySeeker struct {
	// r is the underlying byte reader.
	r *bytes.Reader
	// failCur forces SeekCurrent to fail.
	failCur bool
	// failEnd forces SeekEnd to fail.
	failEnd bool
	// failZero forces SeekStart to fail.
	failZero bool
	// failRead forces Read to fail.
	failRead bool
	// curCalls counts SeekStart calls.
	curCalls int
}

// Seek delegates to s.r.Seek unless configured to inject a failure.
func (s *faultySeeker) Seek(offset int64, whence int) (int64, error) {
	if whence == io.SeekCurrent && s.failCur {
		return 0, errors.New("seek current failed")
	}
	if whence == io.SeekEnd && s.failEnd {
		return 0, errors.New("seek end failed")
	}
	if whence == io.SeekStart && s.failZero {
		s.curCalls++
		return 0, errors.New("seek start failed")
	}
	return s.r.Seek(offset, whence)
}

// Read delegates to s.r.Read unless configured to inject a failure.
func (s *faultySeeker) Read(p []byte) (int, error) {
	if s.failRead {
		return 0, errors.New("read failed")
	}
	return s.r.Read(p)
}

// TestUploadVideoStream verifies streaming uploads, default privacy, and multipart mode.
func TestUploadVideoStream(t *testing.T) {
	t.Parallel()

	var uploadedBytes []byte
	var capturedArgs map[string]any
	var capturedSlug string
	var srvURL string

	mux := http.NewServeMux()
	mux.HandleFunc("/api/v3.1/files/upload/request", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintf(w, `{"key":"s3/youtube/vid.mp4","new_presigned_url":"%s/upload-put"}`, srvURL)
	})
	mux.HandleFunc("/upload-put", func(w http.ResponseWriter, r *http.Request) {
		var err error
		uploadedBytes, err = io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("read upload body: %v", err)
		}
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("/api/v3.1/tools/execute/", func(w http.ResponseWriter, r *http.Request) {
		capturedSlug = strings.TrimPrefix(r.URL.Path, "/api/v3.1/tools/execute/")
		var payload struct {
			Arguments map[string]any `json:"arguments"`
		}
		_ = json.NewDecoder(r.Body).Decode(&payload)
		capturedArgs = payload.Arguments
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"successful":true,"log_id":"log_up_1","data":{"video":{"id":"yt_vid_1","snippet":{"title":"  Raw Title  "},"status":{"privacyStatus":"private"}}}}`))
	})

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	srvURL = srv.URL

	base, err := composio.NewClient(composio.WithAPIKey(composio.NewSecret("test-key")), composio.WithBaseURL(srv.URL))
	if err != nil {
		t.Fatalf("composio.NewClient() error = %v", err)
	}
	c, err := NewClient(base)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	// Default privacy must be "private" and title/description preserved verbatim.
	res, err := c.UploadVideoStream(context.Background(), UploadVideoStreamInput{
		FileName:    "demo.mp4",
		MIMEType:    "video/mp4",
		Body:        bytes.NewReader([]byte("video-bytes")),
		Title:       "  Raw Title  ",
		Description: "  Line 1\nLine 2  ",
		CategoryID:  "22",
	})
	if err != nil {
		t.Fatalf("UploadVideoStream() error = %v", err)
	}
	if res.VideoID != "yt_vid_1" || res.PrivacyStatus != PrivacyPrivate || res.S3Key != "s3/youtube/vid.mp4" {
		t.Fatalf("unexpected result: %+v", res)
	}
	if string(uploadedBytes) != "video-bytes" {
		t.Fatalf("uploadedBytes = %q, want video-bytes", string(uploadedBytes))
	}
	if capturedSlug != SlugUploadVideo {
		t.Fatalf("slug = %q, want %q", capturedSlug, SlugUploadVideo)
	}
	if capturedArgs["privacyStatus"] != "private" {
		t.Fatalf("privacyStatus = %v, want private", capturedArgs["privacyStatus"])
	}
	if capturedArgs["title"] != "  Raw Title  " || capturedArgs["description"] != "  Line 1\nLine 2  " {
		t.Fatalf("user content was trimmed: %#v", capturedArgs)
	}
	if !strings.Contains(res.String(), "yt_vid_1") {
		t.Fatalf("unexpected String(): %q", res.String())
	}

	// Multipart upload with omitted privacy must also default to "private",
	// while PrivacyStatus on the result comes strictly from the response.
	res2, err := c.UploadVideoStream(context.Background(), UploadVideoStreamInput{
		FileName:      "demo2.mp4",
		MIMEType:      "video/mp4",
		Body:          io.NopCloser(strings.NewReader("multipart-bytes")),
		ContentLength: int64(len("multipart-bytes")),
		Title:         "Multipart",
		Description:   "Multipart upload description",
		CategoryID:    "22",
		UseMultipart:  true,
		Tags:          []string{"go", "youtube"},
	})
	if err != nil {
		t.Fatalf("UploadVideoStream(multipart) error = %v", err)
	}
	if capturedSlug != SlugMultipartUploadVideo || capturedArgs["privacyStatus"] != PrivacyPrivate || res2.PrivacyStatus != PrivacyPrivate {
		t.Fatalf("unexpected multipart slug/privacy: slug=%q req=%v res=%q", capturedSlug, capturedArgs["privacyStatus"], res2.PrivacyStatus)
	}
	if extractPrivacyStatus(map[string]json.RawMessage{"privacyStatus": json.RawMessage(`"unlisted"`)}) != "unlisted" {
		t.Fatal("expected top-level privacyStatus extraction")
	}
}

// TestUploadVideoStreamValidationAndErrors verifies input validation for UploadVideoStream.
func TestUploadVideoStreamValidationAndErrors(t *testing.T) {
	t.Parallel()

	c := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"successful":true,"log_id":"l","data":{}}`))
	}))

	invalidInputs := []struct {
		name string
		in   UploadVideoStreamInput
		want error
	}{
		{"empty filename", UploadVideoStreamInput{MIMEType: "video/mp4", Body: strings.NewReader("a"), Title: "t", Description: "d", CategoryID: "22"}, nil},
		{"newline filename", UploadVideoStreamInput{FileName: "a\nb.mp4", MIMEType: "video/mp4", Body: strings.NewReader("a"), Title: "t", Description: "d", CategoryID: "22"}, nil},
		{"empty mime", UploadVideoStreamInput{FileName: "a.mp4", Body: strings.NewReader("a"), Title: "t", Description: "d", CategoryID: "22"}, nil},
		{"nil body", UploadVideoStreamInput{FileName: "a.mp4", MIMEType: "video/mp4", Title: "t", Description: "d", CategoryID: "22"}, nil},
		{"negative length", UploadVideoStreamInput{FileName: "a.mp4", MIMEType: "video/mp4", Body: strings.NewReader("a"), ContentLength: -1, Title: "t", Description: "d", CategoryID: "22"}, nil},
		{"blank title", UploadVideoStreamInput{FileName: "a.mp4", MIMEType: "video/mp4", Body: strings.NewReader("a"), Title: "  ", Description: "d", CategoryID: "22"}, nil},
		{"blank description", UploadVideoStreamInput{FileName: "a.mp4", MIMEType: "video/mp4", Body: strings.NewReader("a"), Title: "t", Description: "  ", CategoryID: "22"}, nil},
		{"blank category", UploadVideoStreamInput{FileName: "a.mp4", MIMEType: "video/mp4", Body: strings.NewReader("a"), Title: "t", Description: "d", CategoryID: " "}, nil},
		{"invalid privacy", UploadVideoStreamInput{FileName: "a.mp4", MIMEType: "video/mp4", Body: strings.NewReader("a"), Title: "t", Description: "d", CategoryID: "22", PrivacyStatus: "secret"}, ErrInvalidPrivacyStatus},
		{"length mismatch seeker", UploadVideoStreamInput{FileName: "a.mp4", MIMEType: "video/mp4", Body: bytes.NewReader([]byte("abc")), ContentLength: 10, Title: "t", Description: "d", CategoryID: "22"}, nil},
		{"length mismatch seeker with md5", UploadVideoStreamInput{FileName: "a.mp4", MIMEType: "video/mp4", Body: bytes.NewReader([]byte("abc")), MD5: "abc", ContentLength: 10, Title: "t", Description: "d", CategoryID: "22"}, nil},
		{"length mismatch non-seeker", UploadVideoStreamInput{FileName: "a.mp4", MIMEType: "video/mp4", Body: io.NopCloser(strings.NewReader("abc")), ContentLength: 10, Title: "t", Description: "d", CategoryID: "22"}, nil},
		{"failing non-seeker read", UploadVideoStreamInput{FileName: "a.mp4", MIMEType: "video/mp4", Body: failingReader{err: errors.New("boom")}, Title: "t", Description: "d", CategoryID: "22"}, nil},
	}

	for _, tc := range invalidInputs {
		t.Run(tc.name, func(t *testing.T) {
			_, err := c.UploadVideoStream(context.Background(), tc.in)
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			if tc.want != nil && !errors.Is(err, tc.want) {
				t.Fatalf("error = %v, want %v", err, tc.want)
			}
		})
	}
}

// TestUploadStorageAndResponseErrors verifies storage and tool response error handling.
func TestUploadStorageAndResponseErrors(t *testing.T) {
	t.Parallel()

	t.Run("request upload fails", func(t *testing.T) {
		c := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		}))
		_, err := c.UploadVideoStream(context.Background(), UploadVideoStreamInput{
			FileName: "a.mp4", MIMEType: "video/mp4", Body: bytes.NewReader([]byte("x")), Title: "t", Description: "d", CategoryID: "22",
		})
		if err == nil {
			t.Fatal("expected RequestUpload error")
		}
	})

	t.Run("missing upload key", func(t *testing.T) {
		c := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"key":"","new_presigned_url":"https://example.com/up"}`))
		}))
		_, err := c.UploadVideoStream(context.Background(), UploadVideoStreamInput{
			FileName: "a.mp4", MIMEType: "video/mp4", Body: bytes.NewReader([]byte("x")), Title: "t", Description: "d", CategoryID: "22",
		})
		if !errors.Is(err, ErrMissingResultField) {
			t.Fatalf("expected ErrMissingResultField, got %v", err)
		}
	})

	t.Run("missing presigned url", func(t *testing.T) {
		c := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"key":"k1"}`))
		}))
		_, err := c.UploadVideoStream(context.Background(), UploadVideoStreamInput{
			FileName: "a.mp4", MIMEType: "video/mp4", Body: bytes.NewReader([]byte("x")), Title: "t", Description: "d", CategoryID: "22",
		})
		if !errors.Is(err, ErrMissingResultField) {
			t.Fatalf("expected ErrMissingResultField, got %v", err)
		}
	})

	t.Run("put presigned fails", func(t *testing.T) {
		var srvURL string
		mux := http.NewServeMux()
		mux.HandleFunc("/api/v3.1/files/upload/request", func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = fmt.Fprintf(w, `{"key":"k1","new_presigned_url":"%s/put-fail"}`, srvURL)
		})
		mux.HandleFunc("/put-fail", func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusForbidden)
		})
		srv := httptest.NewServer(mux)
		t.Cleanup(srv.Close)
		srvURL = srv.URL
		base, _ := composio.NewClient(composio.WithAPIKey(composio.NewSecret("k")), composio.WithBaseURL(srv.URL))
		c, _ := NewClient(base)
		_, err := c.UploadVideoStream(context.Background(), UploadVideoStreamInput{
			FileName: "a.mp4", MIMEType: "video/mp4", Body: bytes.NewReader([]byte("x")), Title: "t", Description: "d", CategoryID: "22",
		})
		if err == nil {
			t.Fatal("expected PutPresigned error")
		}
	})

	t.Run("tool error, unrecognized response, and missing video id", func(t *testing.T) {
		var mode atomic.Int32
		var srvURL string
		mux := http.NewServeMux()
		mux.HandleFunc("/api/v3.1/files/upload/request", func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = fmt.Fprintf(w, `{"key":"k1","new_presigned_url":"%s/put-ok"}`, srvURL)
		})
		mux.HandleFunc("/put-ok", func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
		})
		mux.HandleFunc("/api/v3.1/tools/execute/", func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch mode.Load() {
			case 1:
				_, _ = w.Write([]byte(`{"successful":false,"error":"YouTube quota exceeded","log_id":"log_err","data":{"code":403}}`))
			case 2:
				_, _ = w.Write([]byte(`{"successful":true,"log_id":"log_unrec","data":[1,2,3]}`))
			case 3:
				_, _ = w.Write([]byte(`{"successful":true,"log_id":"log_noid","data":{"title":"Only title"}}`))
			case 4:
				_, _ = w.Write([]byte(`{"successful":true,"log_id":"log_fallback","data":{"id":"v_fb"}}`))
			}
		})
		srv := httptest.NewServer(mux)
		t.Cleanup(srv.Close)
		srvURL = srv.URL
		base, _ := composio.NewClient(composio.WithAPIKey(composio.NewSecret("k")), composio.WithBaseURL(srv.URL))
		c, _ := NewClient(base)

		mode.Store(1)
		res, err := c.UploadVideoStream(context.Background(), UploadVideoStreamInput{
			FileName: "a.mp4", MIMEType: "video/mp4", Body: bytes.NewReader([]byte("x")), MD5: "abc", Title: "t", Description: "d", CategoryID: "22",
		})
		if !errors.Is(err, ErrProviderAPI) || res.LogID != "log_err" || len(res.Raw) == 0 {
			t.Fatalf("expected ErrProviderAPI with LogID/Raw, got err=%v res=%+v", err, res)
		}

		mode.Store(2)
		res, err = c.UploadVideoStream(context.Background(), UploadVideoStreamInput{
			FileName: "a.mp4", MIMEType: "video/mp4", Body: bytes.NewReader([]byte("x")), Title: "t", Description: "d", CategoryID: "22",
		})
		if !errors.Is(err, ErrUnrecognizedResponse) || res.LogID != "log_unrec" {
			t.Fatalf("expected ErrUnrecognizedResponse, got err=%v res=%+v", err, res)
		}

		mode.Store(3)
		_, err = c.UploadVideoStream(context.Background(), UploadVideoStreamInput{
			FileName: "a.mp4", MIMEType: "video/mp4", Body: bytes.NewReader([]byte("x")), Title: "t", Description: "d", CategoryID: "22",
		})
		if !errors.Is(err, ErrMissingResultField) {
			t.Fatalf("expected ErrMissingResultField, got %v", err)
		}

		mode.Store(4)
		res, err = c.UploadVideoStream(context.Background(), UploadVideoStreamInput{
			FileName: "a.mp4", MIMEType: "video/mp4", Body: bytes.NewReader([]byte("x")), Title: "FallbackTitle", Description: "d", CategoryID: "22",
		})
		if err != nil || res.Title != "FallbackTitle" {
			t.Fatalf("expected fallback title, got err=%v res=%+v", err, res)
		}
	})
}

// TestPrepareUploadStreamEdgeCases verifies seeker, spooling, limit, and temp dir error paths.
func TestPrepareUploadStreamEdgeCases(t *testing.T) {
	// Not parallel because it modifies package-level seekTempFile and env vars.
	t.Run("seeker failures", func(t *testing.T) {
		if _, _, _, _, err := prepareUploadStream(&faultySeeker{r: bytes.NewReader([]byte("abc")), failEnd: true}, "md5", 0, 0); err == nil {
			t.Fatal("expected seek end error")
		}
		if _, _, _, _, err := prepareUploadStream(&faultySeeker{r: bytes.NewReader([]byte("abc")), failZero: true}, "md5", 0, 0); err == nil {
			t.Fatal("expected seek start error with md5")
		}
		if _, _, _, _, err := prepareUploadStream(&faultySeeker{r: bytes.NewReader([]byte("abc")), failRead: true}, "", 0, 0); err == nil {
			t.Fatal("expected hash read error")
		}
		if _, _, _, _, err := prepareUploadStream(&faultySeeker{r: bytes.NewReader([]byte("abc")), failZero: true}, "", 0, 0); err == nil {
			t.Fatal("expected seek start error without md5")
		}
		// Seeker whose Seek(0, SeekCurrent) fails falls back to temp spool file.
		r, md5Hex, n, cleanup, err := prepareUploadStream(&faultySeeker{r: bytes.NewReader([]byte("abc")), failCur: true}, "fixedmd5", 3, 0)
		if err != nil {
			t.Fatalf("fallback to temp file failed: %v", err)
		}
		defer cleanup()
		if r == nil || md5Hex != "fixedmd5" || n != 3 {
			t.Fatalf("unexpected fallback result: md5=%q n=%d", md5Hex, n)
		}
	})

	t.Run("maxBytes exceeded on seeker and non-seeker", func(t *testing.T) {
		if _, _, _, _, err := prepareUploadStream(bytes.NewReader([]byte("12345")), "md5", 0, 4); !errors.Is(err, ErrCaptionTooLarge) {
			t.Fatalf("expected ErrCaptionTooLarge (seeker+md5), got %v", err)
		}
		if _, _, _, _, err := prepareUploadStream(bytes.NewReader([]byte("12345")), "", 0, 4); !errors.Is(err, ErrCaptionTooLarge) {
			t.Fatalf("expected ErrCaptionTooLarge (seeker), got %v", err)
		}
		if _, _, _, _, err := prepareUploadStream(io.NopCloser(strings.NewReader("12345")), "", 0, 4); !errors.Is(err, ErrCaptionTooLarge) {
			t.Fatalf("expected ErrCaptionTooLarge (non-seeker), got %v", err)
		}
	})

	t.Run("temp file rewind error", func(t *testing.T) {
		orig := seekTempFile
		seekTempFile = func(*os.File) error { return errors.New("rewind failed") }
		t.Cleanup(func() { seekTempFile = orig })

		_, _, _, _, err := prepareUploadStream(io.NopCloser(strings.NewReader("abc")), "", 0, 0)
		if err == nil || !strings.Contains(err.Error(), "rewind upload spool file") {
			t.Fatalf("expected rewind error, got %v", err)
		}
	})

	t.Run("temp dir creation error (Windows-compatible env vars)", func(t *testing.T) {
		badDir := t.TempDir() + "/missing-subdir/nested"
		t.Setenv("TMPDIR", badDir)
		t.Setenv("TMP", badDir)
		t.Setenv("TEMP", badDir)

		_, _, _, _, err := prepareUploadStream(io.NopCloser(strings.NewReader("abc")), "", 0, 0)
		if err == nil || !strings.Contains(err.Error(), "create upload spool file") {
			t.Fatalf("expected spool creation error, got %v", err)
		}
	})
}

// TestSetThumbnail verifies thumbnail validation, happy paths, and error handling.
func TestSetThumbnail(t *testing.T) {
	t.Parallel()

	var respBody atomic.Value
	c := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(respBody.Load().(string)))
	}))

	// Validation errors.
	if _, err := c.SetThumbnail(context.Background(), SetThumbnailInput{VideoID: "", ThumbnailURL: "https://example.com/a.jpg"}); err == nil {
		t.Fatal("expected error for empty VideoID")
	}
	for _, badURL := range []string{"", "http://example.com/a.jpg", "ftp://example.com/a.jpg", "https://example.com/a\nb.jpg", "://bad", "https:///nohost"} {
		if _, err := c.SetThumbnail(context.Background(), SetThumbnailInput{VideoID: "v1", ThumbnailURL: badURL}); !errors.Is(err, ErrInvalidThumbnailURL) {
			t.Fatalf("badURL=%q: expected ErrInvalidThumbnailURL, got %v", badURL, err)
		}
	}

	// Happy paths: items, thumbnails, default, kind, loopback http.
	for _, tc := range []struct {
		name string
		url  string
		body string
	}{
		{"items", "https://example.com/t.jpg", `{"successful":true,"log_id":"l1","data":{"items":[{"default":{"url":"https://i.ytimg.com/1.jpg"}}]}}`},
		{"thumbnails", "http://localhost:8080/t.jpg", `{"successful":true,"log_id":"l2","data":{"thumbnails":{"high":{"url":"https://i.ytimg.com/2.jpg"}}}}`},
		{"default", "http://127.0.0.1:8080/t.jpg", `{"successful":true,"log_id":"l3","data":{"default":{"url":"https://i.ytimg.com/3.jpg"}}}`},
		{"kind", "https://example.com/t.png", `{"successful":true,"log_id":"l4","data":{"kind":"youtube#thumbnailSetResponse"}}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			respBody.Store(tc.body)
			res, err := c.SetThumbnail(context.Background(), SetThumbnailInput{VideoID: "v1", ThumbnailURL: tc.url})
			if err != nil {
				t.Fatalf("SetThumbnail(%s) error = %v", tc.name, err)
			}
			if !strings.Contains(res.String(), "v1") {
				t.Fatalf("unexpected String(): %q", res.String())
			}
		})
	}

	// Tool error preserves LogID & Raw.
	respBody.Store(`{"successful":false,"error":"YouTube forbidden","log_id":"l_err","data":{"code":403}}`)
	res, err := c.SetThumbnail(context.Background(), SetThumbnailInput{VideoID: "v1", ThumbnailURL: "https://example.com/t.jpg"})
	if !errors.Is(err, ErrProviderAPI) || res.LogID != "l_err" || len(res.Raw) == 0 {
		t.Fatalf("expected ErrProviderAPI with LogID/Raw, got err=%v res=%+v", err, res)
	}

	// Malformed items array.
	respBody.Store(`{"successful":true,"log_id":"l_bad","data":{"items":"not-an-array"}}`)
	if _, err := c.SetThumbnail(context.Background(), SetThumbnailInput{VideoID: "v1", ThumbnailURL: "https://example.com/t.jpg"}); err == nil {
		t.Fatal("expected decode error for invalid items")
	}

	// Unrecognized responses (non-object and empty unknown object).
	respBody.Store(`{"successful":true,"log_id":"l_u1","data":[1]}`)
	if _, err := c.SetThumbnail(context.Background(), SetThumbnailInput{VideoID: "v1", ThumbnailURL: "https://example.com/t.jpg"}); !errors.Is(err, ErrUnrecognizedResponse) {
		t.Fatalf("expected ErrUnrecognizedResponse for array, got %v", err)
	}
	respBody.Store(`{"successful":true,"log_id":"l_u2","data":{"unknown":true}}`)
	if _, err := c.SetThumbnail(context.Background(), SetThumbnailInput{VideoID: "v1", ThumbnailURL: "https://example.com/t.jpg"}); !errors.Is(err, ErrUnrecognizedResponse) {
		t.Fatalf("expected ErrUnrecognizedResponse for unknown object, got %v", err)
	}
}

// TestVideoStatsChunkingAndErrors verifies 50-video batching and input validation.
func TestVideoStatsChunkingAndErrors(t *testing.T) {
	t.Parallel()

	var batchSizes []int
	c := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload struct {
			Arguments struct {
				ID []string `json:"id"`
			} `json:"arguments"`
		}
		_ = json.NewDecoder(r.Body).Decode(&payload)
		batchSizes = append(batchSizes, len(payload.Arguments.ID))
		var items []map[string]any
		for _, id := range payload.Arguments.ID {
			items = append(items, map[string]any{
				"id":             id,
				"snippet":        map[string]any{"title": "Title " + id, "channelId": "ch1"},
				"contentDetails": map[string]any{"duration": "PT5M"},
				"statistics":     map[string]any{"viewCount": "100", "likeCount": 10, "commentCount": ""},
			})
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"successful": true,
			"log_id":     fmt.Sprintf("log_b_%d", len(batchSizes)),
			"data":       map[string]any{"items": items},
		})
	}))

	ids := make([]string, 120)
	for i := range ids {
		ids[i] = fmt.Sprintf("vid_%03d", i)
	}
	res, err := c.VideoStats(context.Background(), VideoStatsInput{
		VideoIDs: ids,
		Parts:    []string{"id", "statistics"},
	})
	if err != nil {
		t.Fatalf("VideoStats(120) error = %v", err)
	}
	if len(res.Videos) != 120 || len(batchSizes) != 3 || batchSizes[0] != 50 || batchSizes[1] != 50 || batchSizes[2] != 20 {
		t.Fatalf("unexpected chunking: videos=%d batches=%v", len(res.Videos), batchSizes)
	}
	if res.Videos[0].ViewCount == nil || *res.Videos[0].ViewCount != 100 ||
		res.Videos[0].LikeCount == nil || *res.Videos[0].LikeCount != 10 ||
		res.Videos[0].CommentCount != nil {
		t.Fatalf("unexpected stats item: %+v", res.Videos[0])
	}

	// Missing videos (removed/private), hidden likes/disabled comments (nil vs 0),
	// and duplicate IDs preserve order and correspondence.
	cMissing := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"successful":true,"log_id":"log_miss","data":{"items":[{"id":"v1","statistics":{"viewCount":"0"}}]}}`))
	}))
	resMiss, err := cMissing.VideoStats(context.Background(), VideoStatsInput{
		VideoIDs: []string{"v1", "v_gone", "v1", "v_priv", "v_gone"},
	})
	if err != nil {
		t.Fatalf("VideoStats(missing) error = %v", err)
	}
	if len(resMiss.Videos) != 1 || len(resMiss.Missing) != 2 || resMiss.Missing[0] != "v_gone" || resMiss.Missing[1] != "v_priv" {
		t.Fatalf("unexpected Missing/Videos: videos=%+v missing=%v", resMiss.Videos, resMiss.Missing)
	}
	if resMiss.Videos[0].ViewCount == nil || *resMiss.Videos[0].ViewCount != 0 || resMiss.Videos[0].LikeCount != nil || resMiss.Videos[0].CommentCount != nil {
		t.Fatalf("expected explicit 0 ViewCount and nil LikeCount/CommentCount, got %+v", resMiss.Videos[0])
	}

	// Input validation errors.
	if _, err := c.VideoStats(context.Background(), VideoStatsInput{}); err == nil {
		t.Fatal("expected error for empty VideoIDs")
	}
	if _, err := c.VideoStats(context.Background(), VideoStatsInput{VideoIDs: []string{"v1", " "}}); err == nil {
		t.Fatal("expected error for blank video ID")
	}
	if _, err := c.VideoStats(context.Background(), VideoStatsInput{VideoIDs: []string{"v1"}, Parts: []string{" "}}); err == nil {
		t.Fatal("expected error for blank part")
	}
}

// TestVideoStatsPartialAndParseErrors verifies partial results and parse errors in VideoStats.
func TestVideoStatsPartialAndParseErrors(t *testing.T) {
	t.Parallel()

	// Partial failure on batch 2 returns batch 1 items.
	var callNum atomic.Int32
	c := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if callNum.Add(1) == 1 {
			_, _ = w.Write([]byte(`{"successful":true,"log_id":"b1","data":{"items":[{"id":"v1","statistics":{"viewCount":null}}]}}`))
			return
		}
		_, _ = w.Write([]byte(`{"successful":false,"error":"YouTube quota","log_id":"b2","data":{"code":429}}`))
	}))

	ids := make([]string, 55)
	for i := range ids {
		ids[i] = fmt.Sprintf("v%d", i)
	}
	res, err := c.VideoStats(context.Background(), VideoStatsInput{VideoIDs: ids})
	if !errors.Is(err, ErrProviderAPI) || len(res.Videos) != 1 || len(res.LogIDs) != 2 {
		t.Fatalf("expected partial result with ErrProviderAPI, got err=%v videos=%d logs=%v", err, len(res.Videos), res.LogIDs)
	}

	cUnrec := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"successful":true,"log_id":"u1","data":{"unexpected":true}}`))
	}))
	if _, err := cUnrec.VideoStats(context.Background(), VideoStatsInput{VideoIDs: []string{"v1"}}); !errors.Is(err, ErrUnrecognizedResponse) {
		t.Fatalf("expected ErrUnrecognizedResponse from VideoStats, got %v", err)
	}

	// Parse edge cases.
	for _, tc := range []struct {
		name string
		raw  string
		want error
	}{
		{"non-object", `[1]`, ErrUnrecognizedResponse},
		{"unknown object", `{"foo":1}`, ErrUnrecognizedResponse},
		{"empty kind", `{"kind":"youtube#videoListResponse"}`, nil},
		{"empty pageInfo", `{"pageInfo":{"totalResults":0}}`, nil},
		{"bad items type", `{"items":"nope"}`, errors.New("decode")},
		{"bad item object", `{"items":["nope"]}`, errors.New("decode")},
		{"missing id", `{"items":[{"snippet":{"title":"x"}}]}`, ErrMissingResultField},
		{"bad viewCount", `{"items":[{"id":"v1","statistics":{"viewCount":{}}}]}`, errors.New("viewCount")},
		{"bad likeCount", `{"items":[{"id":"v1","statistics":{"likeCount":"abc"}}]}`, errors.New("likeCount")},
		{"bad commentCount", `{"items":[{"id":"v1","statistics":{"commentCount":true}}]}`, errors.New("commentCount")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, parseErr := parseVideoStatsPage(json.RawMessage(tc.raw))
			if tc.want == nil {
				if parseErr != nil {
					t.Fatalf("unexpected error: %v", parseErr)
				}
				return
			}
			if parseErr == nil {
				t.Fatalf("expected error %v, got nil", tc.want)
			}
			if errors.Is(tc.want, ErrUnrecognizedResponse) || errors.Is(tc.want, ErrMissingResultField) {
				if !errors.Is(parseErr, tc.want) {
					t.Fatalf("got %v, want %v", parseErr, tc.want)
				}
			}
		})
	}
}

// TestListCommentsPaginationAndErrors verifies comment pagination, cursor-repeat detection, and errors.
func TestListCommentsPaginationAndErrors(t *testing.T) {
	t.Parallel()

	t.Run("multi-page with MaxPages and MaxComments", func(t *testing.T) {
		var page atomic.Int32
		c := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch page.Add(1) {
			case 1:
				_, _ = w.Write([]byte(`{"successful":true,"log_id":"p1","data":{"nextPageToken":"tok2","items":[{"id":"t1","snippet":{"videoId":"v1","totalReplyCount":2,"topLevelComment":{"id":"c1","snippet":{"authorDisplayName":"Ana","textOriginal":"Oi","likeCount":3}}}}]}}`))
			case 2:
				_, _ = w.Write([]byte(`{"successful":true,"log_id":"p2","data":{"items":[{"id":"t2","snippet":{"videoId":"v1"}}]}}`))
			}
		}))

		res, err := c.ListComments(context.Background(), ListCommentsInput{
			VideoID:  "v1",
			PageSize: 50,
			MaxPages: 5,
		})
		if err != nil {
			t.Fatalf("ListComments() error = %v", err)
		}
		if len(res.Comments) != 2 || res.PagesFetched != 2 || res.Comments[0].TopLevelCommentID != "c1" || res.Comments[1].TopLevelCommentID != "t2" {
			t.Fatalf("unexpected comments result: %+v", res)
		}
	})

	t.Run("MaxComments cap and default MaxPages", func(t *testing.T) {
		c := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"successful":true,"log_id":"p1","data":{"nextPageToken":"tok2","items":[{"id":"t1"},{"id":"t2"}]}}`))
		}))

		res, err := c.ListComments(context.Background(), ListCommentsInput{
			ChannelID:   "ch1",
			MaxComments: 1,
		})
		if err != nil || len(res.Comments) != 1 || !res.Truncated || res.NextPageToken != "" {
			t.Fatalf("expected Truncated=true and empty NextPageToken when cutting mid-page: err=%v res=%+v", err, res)
		}

		// Exact page boundary keeps NextPageToken and Truncated=false.
		resExact, err := c.ListComments(context.Background(), ListCommentsInput{
			ChannelID:   "ch1",
			MaxComments: 2,
		})
		if err != nil || len(resExact.Comments) != 2 || resExact.Truncated || resExact.NextPageToken != "tok2" {
			t.Fatalf("expected exact boundary to keep NextPageToken: err=%v res=%+v", err, resExact)
		}

		// Default MaxPages=1 stops after page 1 even with nextPageToken.
		res2, err := c.ListComments(context.Background(), ListCommentsInput{
			AllThreadsRelatedToChannelID: "ch1",
		})
		if err != nil || len(res2.Comments) != 2 || res2.PagesFetched != 1 {
			t.Fatalf("unexpected default MaxPages result: err=%v res=%+v", err, res2)
		}
	})

	t.Run("repeated cursor stops and returns already read comments", func(t *testing.T) {
		c := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"successful":true,"log_id":"p_rep","data":{"nextPageToken":"same_tok","items":[{"id":"t1"}]}}`))
		}))

		res, err := c.ListComments(context.Background(), ListCommentsInput{
			VideoID:   "v1",
			PageToken: "same_tok",
			MaxPages:  3,
		})
		if !errors.Is(err, ErrRepeatedPageToken) {
			t.Fatalf("expected ErrRepeatedPageToken, got %v", err)
		}
		if len(res.Comments) != 1 || res.PagesFetched != 1 {
			t.Fatalf("expected already-read comments returned alongside error: %+v", res)
		}
	})

	t.Run("validation, tool error and parse edge cases", func(t *testing.T) {
		c := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"successful":false,"error":"YouTube commentsDisabled","log_id":"l_dis","data":{"code":403}}`))
		}))

		if _, err := c.ListComments(context.Background(), ListCommentsInput{}); err == nil {
			t.Fatal("expected error with no selector")
		}
		if _, err := c.ListComments(context.Background(), ListCommentsInput{VideoID: "v1", ChannelID: "c1"}); err == nil {
			t.Fatal("expected error with multiple selectors")
		}
		if _, err := c.ListComments(context.Background(), ListCommentsInput{VideoID: "v1", PageSize: -1}); err == nil {
			t.Fatal("expected error for negative PageSize")
		}
		if _, err := c.ListComments(context.Background(), ListCommentsInput{VideoID: "v1", MaxPages: -1}); err == nil {
			t.Fatal("expected error for negative MaxPages")
		}
		if _, err := c.ListComments(context.Background(), ListCommentsInput{VideoID: "v1", MaxComments: -1}); err == nil {
			t.Fatal("expected error for negative MaxComments")
		}

		res, err := c.ListComments(context.Background(), ListCommentsInput{VideoID: "v1"})
		if !errors.Is(err, ErrProviderAPI) || len(res.LogIDs) != 1 {
			t.Fatalf("expected ErrProviderAPI with LogID, got err=%v res=%+v", err, res)
		}

		for _, tc := range []struct {
			name string
			raw  string
			want error
		}{
			{"non-object", `[]`, ErrUnrecognizedResponse},
			{"unknown object", `{"foo":1}`, ErrUnrecognizedResponse},
			{"empty nextPageToken", `{"nextPageToken":"t2"}`, nil},
			{"empty kind", `{"kind":"youtube#commentThreadListResponse"}`, nil},
			{"empty pageInfo", `{"pageInfo":{"totalResults":0}}`, nil},
			{"bad items", `{"items":"nope"}`, errors.New("decode")},
			{"bad thread", `{"items":["nope"]}`, errors.New("decode")},
			{"missing id", `{"items":[{"snippet":{}}]}`, ErrMissingResultField},
		} {
			t.Run(tc.name, func(t *testing.T) {
				_, _, parseErr := parseCommentThreadsPage(json.RawMessage(tc.raw))
				if tc.want == nil {
					if parseErr != nil {
						t.Fatalf("unexpected error: %v", parseErr)
					}
					return
				}
				if parseErr == nil {
					t.Fatalf("expected error %v, got nil", tc.want)
				}
			})
		}

		// Also verify ListComments propagates parse errors from server.
		cBad := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"successful":true,"log_id":"l_u","data":{"weird":1}}`))
		}))
		if _, err := cBad.ListComments(context.Background(), ListCommentsInput{VideoID: "v1"}); !errors.Is(err, ErrUnrecognizedResponse) {
			t.Fatalf("expected ErrUnrecognizedResponse, got %v", err)
		}
	})
}

// TestReplyComment verifies verbatim comment replies and response error handling.
func TestReplyComment(t *testing.T) {
	t.Parallel()

	var sentText string
	var body atomic.Value
	c := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var p struct {
			Arguments struct {
				TextOriginal string `json:"textOriginal"`
			} `json:"arguments"`
		}
		_ = json.NewDecoder(r.Body).Decode(&p)
		sentText = p.Arguments.TextOriginal
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body.Load().(string)))
	}))

	if _, err := c.ReplyComment(context.Background(), ReplyCommentInput{ParentID: "", Text: "hi"}); err == nil {
		t.Fatal("expected error for empty ParentID")
	}
	if _, err := c.ReplyComment(context.Background(), ReplyCommentInput{ParentID: "p1", Text: "  "}); err == nil {
		t.Fatal("expected error for blank Text")
	}

	body.Store(`{"successful":true,"log_id":"l_rep","data":{"id":"reply_1"}}`)
	res, err := c.ReplyComment(context.Background(), ReplyCommentInput{ParentID: "c1", Text: "  Exact reply  "})
	if err != nil {
		t.Fatalf("ReplyComment() error = %v", err)
	}
	if sentText != "  Exact reply  " || res.CommentID != "reply_1" {
		t.Fatalf("unexpected reply: sent=%q res=%+v", sentText, res)
	}
	if !strings.Contains(res.String(), "reply_1") || strings.Contains(res.String(), "Exact reply") {
		t.Fatalf("unexpected String(): %q", res.String())
	}

	body.Store(`{"successful":false,"error":"YouTube forbidden","log_id":"l_err","data":{"code":403}}`)
	res, err = c.ReplyComment(context.Background(), ReplyCommentInput{ParentID: "c1", Text: "hi"})
	if !errors.Is(err, ErrProviderAPI) || res.LogID != "l_err" {
		t.Fatalf("expected ErrProviderAPI with LogID, got err=%v res=%+v", err, res)
	}

	body.Store(`{"successful":true,"log_id":"l_u","data":[1]}`)
	if _, err := c.ReplyComment(context.Background(), ReplyCommentInput{ParentID: "c1", Text: "hi"}); !errors.Is(err, ErrUnrecognizedResponse) {
		t.Fatalf("expected ErrUnrecognizedResponse, got %v", err)
	}

	body.Store(`{"successful":true,"log_id":"l_m","data":{"ok":true}}`)
	if _, err := c.ReplyComment(context.Background(), ReplyCommentInput{ParentID: "c1", Text: "hi"}); !errors.Is(err, ErrMissingResultField) {
		t.Fatalf("expected ErrMissingResultField, got %v", err)
	}
}

// TestUploadCaption verifies caption streaming uploads, size limits, and errors.
func TestUploadCaption(t *testing.T) {
	t.Parallel()

	var mode atomic.Int32
	var sentName string
	var srvURL string
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v3.1/files/upload/request", func(w http.ResponseWriter, _ *http.Request) {
		if mode.Load() == 99 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintf(w, `{"key":"s3/cap.srt","new_presigned_url":"%s/put-cap"}`, srvURL)
	})
	mux.HandleFunc("/put-cap", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("/api/v3.1/tools/execute/", func(w http.ResponseWriter, r *http.Request) {
		var p struct {
			Arguments struct {
				Name string `json:"name"`
			} `json:"arguments"`
		}
		_ = json.NewDecoder(r.Body).Decode(&p)
		sentName = p.Arguments.Name
		w.Header().Set("Content-Type", "application/json")
		switch mode.Load() {
		case 0:
			_, _ = w.Write([]byte(`{"successful":true,"log_id":"l_cap","data":{"id":"cap_1"}}`))
		case 1:
			_, _ = w.Write([]byte(`{"successful":false,"error":"YouTube forbidden","log_id":"l_err","data":{"code":403}}`))
		case 2:
			_, _ = w.Write([]byte(`{"successful":true,"log_id":"l_u","data":[1]}`))
		case 3:
			_, _ = w.Write([]byte(`{"successful":true,"log_id":"l_m","data":{"ok":true}}`))
		}
	})

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	srvURL = srv.URL
	base, _ := composio.NewClient(composio.WithAPIKey(composio.NewSecret("k")), composio.WithBaseURL(srv.URL))
	c, _ := NewClient(base)

	// Happy path (default MIME, verbatim Name).
	isDraft := true
	res, err := c.UploadCaption(context.Background(), UploadCaptionInput{
		VideoID:  "v1",
		Language: "pt-BR",
		Name:     "  Português (BR)  ",
		FileName: "legenda.srt",
		Body:     io.NopCloser(strings.NewReader("1\n00:00:00,000 --> 00:00:02,000\nOlá\n")),
		IsDraft:  &isDraft,
	})
	if err != nil {
		t.Fatalf("UploadCaption() error = %v", err)
	}
	if res.CaptionID != "cap_1" || sentName != "  Português (BR)  " {
		t.Fatalf("unexpected caption result: sentName=%q res=%+v", sentName, res)
	}
	if !strings.Contains(res.String(), "cap_1") {
		t.Fatalf("unexpected String(): %q", res.String())
	}

	// Validation errors.
	for _, tc := range []struct {
		name string
		in   UploadCaptionInput
		want error
	}{
		{"empty video", UploadCaptionInput{Language: "en", Name: "EN", FileName: "a.srt", Body: strings.NewReader("x")}, nil},
		{"empty lang", UploadCaptionInput{VideoID: "v1", Name: "EN", FileName: "a.srt", Body: strings.NewReader("x")}, nil},
		{"empty name", UploadCaptionInput{VideoID: "v1", Language: "en", Name: " ", FileName: "a.srt", Body: strings.NewReader("x")}, nil},
		{"empty file", UploadCaptionInput{VideoID: "v1", Language: "en", Name: "EN", Body: strings.NewReader("x")}, nil},
		{"bad mime", UploadCaptionInput{VideoID: "v1", Language: "en", Name: "EN", FileName: "a.srt", MIMEType: "text/plain\n", Body: strings.NewReader("x")}, nil},
		{"nil body", UploadCaptionInput{VideoID: "v1", Language: "en", Name: "EN", FileName: "a.srt"}, nil},
		{"neg len", UploadCaptionInput{VideoID: "v1", Language: "en", Name: "EN", FileName: "a.srt", Body: strings.NewReader("x"), ContentLength: -1}, nil},
		{"too large declared", UploadCaptionInput{VideoID: "v1", Language: "en", Name: "EN", FileName: "a.srt", Body: strings.NewReader("x"), ContentLength: MaxCaptionBytes + 1}, ErrCaptionTooLarge},
		{"len mismatch", UploadCaptionInput{VideoID: "v1", Language: "en", Name: "EN", FileName: "a.srt", Body: bytes.NewReader([]byte("x")), ContentLength: 5}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := c.UploadCaption(context.Background(), tc.in)
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			if tc.want != nil && !errors.Is(err, tc.want) {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
		})
	}

	mode.Store(99)
	if _, err := c.UploadCaption(context.Background(), UploadCaptionInput{VideoID: "v1", Language: "en", Name: "EN", FileName: "a.srt", Body: bytes.NewReader([]byte("x"))}); err == nil {
		t.Fatal("expected storage upload error")
	}

	mode.Store(1)
	if res, err := c.UploadCaption(context.Background(), UploadCaptionInput{VideoID: "v1", Language: "en", Name: "EN", FileName: "a.srt", Body: bytes.NewReader([]byte("x"))}); !errors.Is(err, ErrProviderAPI) || res.LogID != "l_err" {
		t.Fatalf("expected ErrProviderAPI with LogID, got err=%v res=%+v", err, res)
	}

	mode.Store(2)
	if _, err := c.UploadCaption(context.Background(), UploadCaptionInput{VideoID: "v1", Language: "en", Name: "EN", FileName: "a.srt", Body: bytes.NewReader([]byte("x"))}); !errors.Is(err, ErrUnrecognizedResponse) {
		t.Fatalf("expected ErrUnrecognizedResponse, got %v", err)
	}

	mode.Store(3)
	if _, err := c.UploadCaption(context.Background(), UploadCaptionInput{VideoID: "v1", Language: "en", Name: "EN", FileName: "a.srt", Body: bytes.NewReader([]byte("x"))}); !errors.Is(err, ErrMissingResultField) {
		t.Fatalf("expected ErrMissingResultField, got %v", err)
	}
}

// TestParseObjectResponseInvalidJSON verifies parseObjectResponse rejects invalid JSON.
func TestParseObjectResponseInvalidJSON(t *testing.T) {
	t.Parallel()
	if _, ok := parseObjectResponse(json.RawMessage(`{invalid`)); ok {
		t.Fatal("expected false for invalid JSON object")
	}
}
