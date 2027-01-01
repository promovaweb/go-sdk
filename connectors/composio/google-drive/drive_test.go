package drive

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
)

// newTestClient creates a drive Client backed by an httptest server.
func newTestClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)

	base, err := composio.NewClient(
		composio.WithAPIKey(composio.NewSecret("test-api-key")),
		composio.WithBaseURL(srv.URL),
	)
	if err != nil {
		t.Fatalf("composio.NewClient: %v", err)
	}
	c, err := NewClient(base)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	return c
}

// setTempDirEnv points os.TempDir at dir across Linux, macOS, and Windows.
func setTempDirEnv(t *testing.T, dir string) {
	t.Helper()
	t.Setenv("TMPDIR", dir)
	t.Setenv("TMP", dir)
	t.Setenv("TEMP", dir)
}

// assertNoLeftoverUploadTempFiles fails the test if dir still contains any drive-upload-* temp files.
func assertNoLeftoverUploadTempFiles(t *testing.T, dir string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("os.ReadDir(%q): %v", dir, err)
	}
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), "drive-upload-") {
			t.Fatalf("leftover temp file found in %s: %s", dir, e.Name())
		}
	}
}

// TestClientOptionsAndDecode verifies client options, Version, ToolResult.Decode, and execute error paths.
func TestClientOptionsAndDecode(t *testing.T) {
	t.Parallel()

	if _, err := NewClient(nil); err == nil {
		t.Fatal("expected error for nil base client")
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"successful":true,"data":{"ok":true},"log_id":"log_1"}`))
	}))
	defer srv.Close()

	base, err := composio.NewClient(
		composio.WithAPIKey(composio.NewSecret("test-key")),
		composio.WithBaseURL(srv.URL),
	)
	if err != nil {
		t.Fatalf("NewClient base: %v", err)
	}

	if _, optErr := NewClient(base, nil); optErr == nil {
		t.Fatal("expected error for nil option")
	}
	if _, optErr := NewClient(base, WithVersion(" ")); optErr == nil {
		t.Fatal("expected error for empty version")
	}
	if _, optErr := NewClient(base, WithConnectedAccountID(" ")); optErr == nil {
		t.Fatal("expected error for empty connected account id")
	}
	if _, optErr := NewClient(base, WithUserID(" ")); optErr == nil {
		t.Fatal("expected error for empty user id")
	}

	c, err := NewClient(base, WithVersion("20261228_01"), WithConnectedAccountID("ca_1"), WithUserID("usr_1"))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	if c.Version() != "20261228_01" {
		t.Fatalf("Version = %q, want 20261228_01", c.Version())
	}

	var dst map[string]any
	if decErr := (ToolResult{}).Decode(&dst); decErr == nil {
		t.Fatal("expected error decoding empty ToolResult")
	}
	if decErr := (ToolResult{Data: json.RawMessage(`{"id":"1"}`)}).Decode(&dst); decErr != nil || dst["id"] != "1" {
		t.Fatalf("Decode object failed: err=%v dst=%v", decErr, dst)
	}
	if decErr := (ToolResult{Data: json.RawMessage(`"{\"id\":\"2\"}"`)}).Decode(&dst); decErr != nil || dst["id"] != "2" {
		t.Fatalf("Decode quoted JSON failed: err=%v dst=%v", decErr, dst)
	}

	if _, _, execErr := c.execute(context.Background(), SlugFindFile, make(chan int)); execErr == nil {
		t.Fatal("expected marshal error for unsupported arg type")
	}

	errClient := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"successful":false,"error":"File not found","data":{"error":{"code":404}},"log_id":"log_err"}`))
	})
	res, _, execErr := errClient.FindFile(context.Background(), FindFileParams{})
	if !errors.Is(execErr, ErrProviderAPI) || res.LogID != "log_err" || len(res.Data) == 0 {
		t.Fatalf("expected ErrProviderAPI with LogID and Data, got err=%v res=%+v", execErr, res)
	}
}

// TestAllToolMethodsValidationAndExecution exercises all 105 generated tool methods and their required-field guards.
func TestAllToolMethodsValidationAndExecution(t *testing.T) {
	t.Parallel()

	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"successful":true,"data":{"id":"ok"},"log_id":"log_ok"}`))
	})

	clientType := reflect.TypeOf(c)
	ctxType := reflect.TypeOf((*context.Context)(nil)).Elem()
	resType := reflect.TypeOf(ToolResult{})
	respType := reflect.TypeOf((*composio.Response)(nil))
	errType := reflect.TypeOf((*error)(nil)).Elem()

	count := 0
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
		count++
		paramType := mt.In(2)

		filled := buildFilledParams(paramType)
		out := m.Func.Call([]reflect.Value{reflect.ValueOf(c), reflect.ValueOf(context.Background()), filled})
		if !out[2].IsNil() {
			t.Fatalf("%s happy path failed: %v", m.Name, out[2].Interface())
		}

		for fIdx := range paramType.NumField() {
			sf := paramType.Field(fIdx)
			tag := sf.Tag.Get("json")
			if strings.Contains(tag, "omitzero") || strings.Contains(tag, "omitempty") {
				continue
			}
			partial := reflect.New(paramType).Elem()
			partial.Set(filled)
			partial.Field(fIdx).Set(reflect.Zero(sf.Type))
			_ = m.Func.Call([]reflect.Value{reflect.ValueOf(c), reflect.ValueOf(context.Background()), partial})

			if sf.Type.Kind() == reflect.Slice && sf.Type != reflect.TypeOf(json.RawMessage(nil)) {
				emptySlice := reflect.New(paramType).Elem()
				emptySlice.Set(filled)
				emptySlice.Field(fIdx).Set(reflect.MakeSlice(sf.Type, 0, 0))
				_ = m.Func.Call([]reflect.Value{reflect.ValueOf(c), reflect.ValueOf(context.Background()), emptySlice})
			}
		}
	}
	if count != 105 {
		t.Fatalf("tested %d tool methods, want 105", count)
	}
}

// failingReader is an io.Reader that always returns err.
type failingReader struct {
	// err is the error returned on every Read call.
	err error
}

// Read returns the configured error.
func (f failingReader) Read([]byte) (int, error) {
	return 0, f.err
}

// failingSeeker wraps a bytes.Reader and fails on the Nth Seek call.
type failingSeeker struct {
	// r is the underlying bytes reader.
	r *bytes.Reader
	// failOnSeek is the 1-based Seek call index that returns an error.
	failOnSeek int
	// seekCount tracks how many times Seek has been called.
	seekCount int
}

// Read delegates to the underlying bytes reader.
func (f *failingSeeker) Read(p []byte) (int, error) {
	return f.r.Read(p)
}

// Seek delegates to the underlying reader unless failOnSeek is reached.
func (f *failingSeeker) Seek(offset int64, whence int) (int64, error) {
	f.seekCount++
	if f.seekCount == f.failOnSeek {
		return 0, errors.New("seek failed")
	}
	return f.r.Seek(offset, whence)
}

// nonSeekableReader hides io.Seeker from an underlying io.Reader.
type nonSeekableReader struct {
	// r is the wrapped reader.
	r io.Reader
}

// Read delegates to the wrapped reader.
func (n nonSeekableReader) Read(p []byte) (int, error) {
	return n.r.Read(p)
}

// failingWriter is an io.Writer that always fails.
type failingWriter struct{}

// Write returns a simulated disk-full error.
func (failingWriter) Write([]byte) (int, error) {
	return 0, errors.New("disk full")
}

// shortWriter writes fewer bytes than requested without returning an error.
type shortWriter struct{}

// Write reports one fewer byte written than len(p) with nil error.
func (shortWriter) Write(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	return len(p) - 1, nil
}

// slowWriter pauses during Write to verify destination write time is excluded from idle timeout.
type slowWriter struct {
	// delay is how long each Write sleeps.
	delay time.Duration
	// buf accumulates written bytes.
	buf bytes.Buffer
}

// Write sleeps for delay and appends p to buf.
func (s *slowWriter) Write(p []byte) (int, error) {
	time.Sleep(s.delay)
	return s.buf.Write(p)
}

// TestUploadStream verifies streaming upload, 5 MiB auto-resumable switch, size/MD5 handling, spool cleanup, and error paths.
func TestUploadStream(t *testing.T) {
	t.Run("validation errors", func(t *testing.T) {
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {})
		if _, err := c.UploadStream(context.Background(), UploadStreamRequest{}); err == nil {
			t.Fatal("expected error for missing name")
		}
		if _, err := c.UploadStream(context.Background(), UploadStreamRequest{Name: "a.txt"}); err == nil {
			t.Fatal("expected error for missing mime type")
		}
		if _, err := c.UploadStream(context.Background(), UploadStreamRequest{Name: "a.txt", MIMEType: "text/plain"}); err == nil {
			t.Fatal("expected error for nil body")
		}
		if _, err := c.UploadStream(context.Background(), UploadStreamRequest{
			Name: "a.txt", MIMEType: "text/plain", Body: strings.NewReader("x"), ContentLength: -1,
		}); err == nil {
			t.Fatal("expected error for negative content length")
		}
	})

	t.Run("streams seekable body, computes MD5, and calls UploadFile", func(t *testing.T) {
		var uploadedBody []byte
		var putHasAuth bool
		putSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("x-api-key") != "" || r.Header.Get("Authorization") != "" {
				putHasAuth = true
			}
			uploadedBody, _ = io.ReadAll(r.Body)
			w.WriteHeader(http.StatusOK)
		}))
		defer putSrv.Close()

		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch {
			case strings.HasSuffix(r.URL.Path, "/files/upload/request"):
				_, _ = w.Write([]byte(`{"id":"up_1","key":"s3/key/1","new_presigned_url":"` + putSrv.URL + `/put"}`))
			case strings.HasSuffix(r.URL.Path, "/"+SlugUploadFile):
				_, _ = w.Write([]byte(`{"successful":true,"data":{"id":"drv_1","name":"doc.txt","mimeType":"text/plain","webViewLink":"https://drive.google.com/file/d/drv_1"},"log_id":"log_up1"}`))
			default:
				w.WriteHeader(http.StatusNotFound)
			}
		})

		res, err := c.UploadStream(context.Background(), UploadStreamRequest{
			Name:     "doc.txt",
			MIMEType: "text/plain",
			Body:     bytes.NewReader([]byte("hello drive")),
			FolderID: "folder_1",
		})
		if err != nil {
			t.Fatalf("UploadStream error = %v", err)
		}
		if putHasAuth {
			t.Fatal("PutPresigned leaked auth headers")
		}
		if string(uploadedBody) != "hello drive" {
			t.Fatalf("uploaded body = %q, want hello drive", string(uploadedBody))
		}
		if res.FileID != "drv_1" || res.S3Key != "s3/key/1" || res.WebViewLink == "" {
			t.Fatalf("unexpected UploadStreamResult: %+v", res)
		}
	})

	t.Run("auto-switches to resumable upload above 5 MiB before RequestUpload", func(t *testing.T) {
		var reqToolSlug string
		var execResumable bool
		putSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = io.Copy(io.Discard, r.Body)
			w.WriteHeader(http.StatusOK)
		}))
		defer putSrv.Close()

		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch {
			case strings.HasSuffix(r.URL.Path, "/files/upload/request"):
				var reqBody struct {
					ToolSlug string `json:"tool_slug"`
				}
				_ = json.NewDecoder(r.Body).Decode(&reqBody)
				reqToolSlug = reqBody.ToolSlug
				_, _ = w.Write([]byte(`{"id":"up_big","key":"s3/key/big","new_presigned_url":"` + putSrv.URL + `/put"}`))
			case strings.HasSuffix(r.URL.Path, "/"+SlugResumableUpload):
				execResumable = true
				_, _ = w.Write([]byte(`{"successful":true,"data":{"id":"drv_big"},"log_id":"log_big"}`))
			default:
				w.WriteHeader(http.StatusNotFound)
			}
		})

		bigLen := MaxSimpleUploadBytes + 1
		res, err := c.UploadStream(context.Background(), UploadStreamRequest{
			Name:          "large.bin",
			MIMEType:      "application/octet-stream",
			Body:          nonSeekableReader{r: io.LimitReader(bytes.NewReader(make([]byte, bigLen)), bigLen)},
			ContentLength: bigLen,
			MD5:           "00000000000000000000000000000000",
		})
		if err != nil {
			t.Fatalf("large UploadStream error = %v", err)
		}
		if reqToolSlug != SlugResumableUpload || !execResumable || res.FileID != "drv_big" {
			t.Fatalf("expected auto-resumable: reqToolSlug=%q execResumable=%v res=%+v", reqToolSlug, execResumable, res)
		}
	})

	t.Run("non-seekable body spools to temp file and cleans up on success and error", func(t *testing.T) {
		tmpDir := t.TempDir()
		setTempDirEnv(t, tmpDir)

		var uploadedBody []byte
		putSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			uploadedBody, _ = io.ReadAll(r.Body)
			w.WriteHeader(http.StatusOK)
		}))
		defer putSrv.Close()

		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch {
			case strings.HasSuffix(r.URL.Path, "/files/upload/request"):
				_, _ = w.Write([]byte(`{"id":"up_2","key":"s3/key/2","newPresignedUrl":"` + putSrv.URL + `/put"}`))
			case strings.HasSuffix(r.URL.Path, "/"+SlugResumableUpload):
				_, _ = w.Write([]byte(`{"successful":true,"data":{"file":{"id":"drv_2"}},"log_id":"log_up2"}`))
			default:
				w.WriteHeader(http.StatusNotFound)
			}
		})

		res, err := c.UploadStream(context.Background(), UploadStreamRequest{
			Name:      "stream.bin",
			MIMEType:  "application/octet-stream",
			Body:      nonSeekableReader{r: strings.NewReader("streamed-bytes")},
			Resumable: true,
		})
		if err != nil {
			t.Fatalf("UploadStream resumable error = %v", err)
		}
		if string(uploadedBody) != "streamed-bytes" || res.FileID != "drv_2" || res.Name != "stream.bin" || res.MIMEType != "application/octet-stream" {
			t.Fatalf("unexpected result: %+v body=%q", res, string(uploadedBody))
		}

		// MD5 provided without ContentLength still discovers exact size (non-seekable via temp spool, seekable via Seek).
		if _, err := c.UploadStream(context.Background(), UploadStreamRequest{
			Name:      "md5-only-nonseek.bin",
			MIMEType:  "application/octet-stream",
			Body:      nonSeekableReader{r: strings.NewReader("abc")},
			MD5:       "900150983cd24fb0d6963f7d28e17f72",
			Resumable: true,
		}); err != nil {
			t.Fatalf("MD5 without size (non-seekable) error = %v", err)
		}
		if _, err := c.UploadStream(context.Background(), UploadStreamRequest{
			Name:      "md5-only-seek.bin",
			MIMEType:  "application/octet-stream",
			Body:      bytes.NewReader([]byte("abc")),
			MD5:       "900150983cd24fb0d6963f7d28e17f72",
			Resumable: true,
		}); err != nil {
			t.Fatalf("MD5 without size (seekable) error = %v", err)
		}

		// Spool error when reader fails.
		if _, err := c.UploadStream(context.Background(), UploadStreamRequest{
			Name:     "bad.bin",
			MIMEType: "application/octet-stream",
			Body:     failingReader{err: errors.New("read boom")},
		}); err == nil {
			t.Fatal("expected spool read error")
		}

		assertNoLeftoverUploadTempFiles(t, tmpDir)
	})

	t.Run("missing presigned URL, content length mismatch, and missing file id warning", func(t *testing.T) {
		tmpDir := t.TempDir()
		setTempDirEnv(t, tmpDir)

		putSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = io.Copy(io.Discard, r.Body)
			w.WriteHeader(http.StatusOK)
		}))
		defer putSrv.Close()

		// Missing presigned URL must fail (never silently skip PutPresigned).
		cNoPresigned := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"id":"up_3","key":"s3/key/3"}`))
		})
		if _, err := cNoPresigned.UploadStream(context.Background(), UploadStreamRequest{
			Name: "a.txt", MIMEType: "text/plain", Body: strings.NewReader("abc"), MD5: "abc", ContentLength: 3,
		}); !errors.Is(err, ErrMissingResultField) {
			t.Fatalf("expected ErrMissingResultField for missing presigned url, got %v", err)
		}

		// Missing file id warns to check Drive before retrying and preserves LogID + Raw.
		cMissingID := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			if strings.HasSuffix(r.URL.Path, "/files/upload/request") {
				_, _ = w.Write([]byte(`{"id":"up_3","key":"s3/key/3","new_presigned_url":"` + putSrv.URL + `/put"}`))
				return
			}
			_, _ = w.Write([]byte(`{"successful":true,"data":{"status":"ok"},"log_id":"log_noid"}`))
		})
		resNoID, err := cMissingID.UploadStream(context.Background(), UploadStreamRequest{
			Name: "a.txt", MIMEType: "text/plain", Body: strings.NewReader("abc"), MD5: "abc", ContentLength: 3,
		})
		if !errors.Is(err, ErrMissingResultField) || !strings.Contains(err.Error(), "check before retrying") || resNoID.LogID != "log_noid" || len(resNoID.Raw) == 0 {
			t.Fatalf("expected check-before-retry error with LogID+Raw, got err=%v res=%+v", err, resNoID)
		}

		// Missing S3 key.
		cMissingKey := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"id":"up_4"}`))
		})
		if _, upErr := cMissingKey.UploadStream(context.Background(), UploadStreamRequest{
			Name: "a.txt", MIMEType: "text/plain", Body: strings.NewReader("abc"), MD5: "abc", ContentLength: 3,
		}); !errors.Is(upErr, ErrMissingResultField) {
			t.Fatalf("expected ErrMissingResultField for missing key, got %v", upErr)
		}

		// RequestUpload failure.
		cReqFail := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		})
		if _, upErr := cReqFail.UploadStream(context.Background(), UploadStreamRequest{
			Name: "a.txt", MIMEType: "text/plain", Body: strings.NewReader("abc"), MD5: "abc", ContentLength: 3,
		}); upErr == nil {
			t.Fatal("expected RequestUpload error")
		}

		// PutPresigned failure.
		cPutFail := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"id":"up_5","key":"s3/key/5","new_presigned_url":"http://127.0.0.1:1/fail"}`))
		})
		if _, upErr := cPutFail.UploadStream(context.Background(), UploadStreamRequest{
			Name: "a.txt", MIMEType: "text/plain", Body: strings.NewReader("abc"), MD5: "abc", ContentLength: 3,
		}); upErr == nil {
			t.Fatal("expected PutPresigned error")
		}

		// Tool execution failure preserves LogID and Raw.
		cToolFail := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			if strings.HasSuffix(r.URL.Path, "/files/upload/request") {
				_, _ = w.Write([]byte(`{"id":"up_6","key":"s3/key/6","new_presigned_url":"` + putSrv.URL + `/put"}`))
				return
			}
			_, _ = w.Write([]byte(`{"successful":false,"error":"quota exceeded","data":{"error":{"code":403}},"log_id":"log_q"}`))
		})
		failRes, err := cToolFail.UploadStream(context.Background(), UploadStreamRequest{
			Name: "a.txt", MIMEType: "text/plain", Body: strings.NewReader("abc"), MD5: "abc", ContentLength: 3,
		})
		if !errors.Is(err, ErrProviderAPI) || failRes.LogID != "log_q" || len(failRes.Raw) == 0 {
			t.Fatalf("expected ErrProviderAPI with LogID+Raw, got err=%v res=%+v", err, failRes)
		}

		// ContentLength mismatches (seekable with MD5, seekable without MD5, non-seekable spool).
		if _, _, _, cleanup, err := prepareUploadStream(bytes.NewReader([]byte("abc")), "abc", 10); err == nil {
			if cleanup != nil {
				cleanup()
			}
			t.Fatal("expected mismatch error for seekable with MD5")
		}
		if _, _, _, cleanup, err := prepareUploadStream(bytes.NewReader([]byte("abc")), "", 10); err == nil {
			if cleanup != nil {
				cleanup()
			}
			t.Fatal("expected mismatch error for seekable without MD5")
		}
		if _, _, _, cleanup, err := prepareUploadStream(nonSeekableReader{r: strings.NewReader("abc")}, "", 10); err == nil {
			if cleanup != nil {
				cleanup()
			}
			t.Fatal("expected mismatch error for non-seekable spool")
		}
		assertNoLeftoverUploadTempFiles(t, tmpDir)

		// ReadSeeker measure/rewind/hash errors.
		if _, _, _, _, err := prepareUploadStream(&failingSeeker{r: bytes.NewReader([]byte("x")), failOnSeek: 2}, "abc", 0); err == nil {
			t.Fatal("expected measure error")
		}
		if _, _, _, _, err := prepareUploadStream(&failingSeeker{r: bytes.NewReader([]byte("x")), failOnSeek: 3}, "abc", 0); err == nil {
			t.Fatal("expected rewind error with MD5")
		}
		if _, _, _, _, err := prepareUploadStream(&failingSeeker{r: bytes.NewReader([]byte("x")), failOnSeek: 2}, "", 0); err == nil {
			t.Fatal("expected rewind error without MD5")
		}
		if _, _, _, _, err := prepareUploadStream(struct {
			io.Reader
			io.Seeker
		}{
			Reader: failingReader{err: errors.New("read fail")},
			Seeker: bytes.NewReader([]byte("x")),
		}, "", 0); err == nil {
			t.Fatal("expected hash read error")
		}
	})
}

// TestPrepareUploadStreamTempErrors verifies temp file creation and seek error handling.
func TestPrepareUploadStreamTempErrors(t *testing.T) {
	t.Run("temp seek error cleans up", func(t *testing.T) {
		tmpDir := t.TempDir()
		setTempDirEnv(t, tmpDir)

		orig := seekTempFile
		t.Cleanup(func() { seekTempFile = orig })
		seekTempFile = func(*os.File) error { return errors.New("seek boom") }

		_, _, _, cleanup, err := prepareUploadStream(nonSeekableReader{r: strings.NewReader("x")}, "", 0)
		if cleanup != nil {
			cleanup()
		}
		if err == nil {
			t.Fatal("expected temp seek error")
		}
		assertNoLeftoverUploadTempFiles(t, tmpDir)
	})

	t.Run("invalid TMPDIR", func(t *testing.T) {
		missingDir := filepath.Join(t.TempDir(), "nonexistent", "drive-sdk-test-dir")
		setTempDirEnv(t, missingDir)

		_, _, _, cleanup, err := prepareUploadStream(nonSeekableReader{r: strings.NewReader("x")}, "", 0)
		if cleanup != nil {
			cleanup()
		}
		if err == nil {
			t.Fatal("expected error when temp directory does not exist")
		}
	})
}

// TestDownloadAndDownloadTo verifies Download, DownloadTo, whitespace preservation, base64 decoding, URL validation, idle timeout, slow writer, and short writes.
func TestDownloadAndDownloadTo(t *testing.T) {
	t.Parallel()

	t.Run("Download validation, whitespace preservation, empty file, and base64", func(t *testing.T) {
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch {
			case strings.HasSuffix(r.URL.Path, "/"+SlugExportWorkspaceFile):
				_, _ = w.Write([]byte(`{"successful":true,"data":{"exported_content":"  csv,data\n"},"log_id":"log_exp"}`))
			default:
				_, _ = w.Write([]byte(`{"successful":true,"data":{"downloaded_file_content":{"s3url":"https://signed.example.com/secret?sig=abc","name":"r.pdf","mimetype":"application/pdf","content":"  inline\n"}},"log_id":"log_dl"}`))
			}
		})

		if _, err := c.Download(context.Background(), DownloadRequest{}); err == nil {
			t.Fatal("expected error for missing file id")
		}

		res, err := c.Download(context.Background(), DownloadRequest{FileID: "f_1"})
		if err != nil {
			t.Fatalf("Download error = %v", err)
		}
		if res.Name != "r.pdf" || res.MIMEType != "application/pdf" || res.DownloadURL == "" || string(res.Content) != "  inline\n" {
			t.Fatalf("unexpected DownloadResult: %+v", res)
		}
		if strings.Contains(res.String(), "sig=abc") || strings.Contains(res.String(), "signed.example.com") {
			t.Fatalf("DownloadResult.String() leaked signed URL: %s", res.String())
		}

		exp, err := c.Download(context.Background(), DownloadRequest{FileID: "doc_1", ExportMIMEType: "text/csv"})
		if err != nil || string(exp.Content) != "  csv,data\n" || exp.MIMEType != "text/csv" {
			t.Fatalf("Export Download failed: err=%v res=%+v", err, exp)
		}

		// Empty content string with key present is a valid 0-byte file.
		cZero := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"successful":true,"data":{"downloaded_file_content":""},"log_id":"log_z"}`))
		})
		if zRes, err := cZero.Download(context.Background(), DownloadRequest{FileID: "f_z"}); err != nil || len(zRes.Content) != 0 {
			t.Fatalf("0-byte file failed: err=%v res=%+v", err, zRes)
		}

		// Base64 padded and unpadded decoding, plus invalid base64 error.
		cB64Pad := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"successful":true,"data":{"downloaded_file_content":{"encoding":"base64","content":"aGVsbG8="}},"log_id":"log_b1"}`))
		})
		if bRes, err := cB64Pad.Download(context.Background(), DownloadRequest{FileID: "f_b1"}); err != nil || string(bRes.Content) != "hello" {
			t.Fatalf("base64 padded failed: err=%v content=%q", err, string(bRes.Content))
		}

		cB64Raw := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"successful":true,"data":{"is_base64":true,"content":"aGVsbG8"},"log_id":"log_b2"}`))
		})
		if bRes, err := cB64Raw.Download(context.Background(), DownloadRequest{FileID: "f_b2"}); err != nil || string(bRes.Content) != "hello" {
			t.Fatalf("base64 raw failed: err=%v content=%q", err, string(bRes.Content))
		}

		cB64Bad := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"successful":true,"data":{"is_base64":true,"content":"***not-base64***"},"log_id":"log_b3"}`))
		})
		if _, err := cB64Bad.Download(context.Background(), DownloadRequest{FileID: "f_b3"}); err == nil {
			t.Fatal("expected base64 decode error")
		}

		// String URL and verbatim inline string with leading/trailing spaces.
		cURLStr := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"successful":true,"data":{"downloaded_file_content":"https://signed.example.com/file"}}`))
		})
		if r2, err := cURLStr.Download(context.Background(), DownloadRequest{FileID: "f_2"}); err != nil || r2.DownloadURL == "" {
			t.Fatalf("string URL form failed: err=%v res=%+v", err, r2)
		}

		cInlineStr := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"successful":true,"data":{"downloaded_file_content":"\n  plain text body  \n"}}`))
		})
		if r3, err := cInlineStr.Download(context.Background(), DownloadRequest{FileID: "f_3"}); err != nil || string(r3.Content) != "\n  plain text body  \n" {
			t.Fatalf("inline string form failed: err=%v content=%q", err, string(r3.Content))
		}

		cTopURL := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"successful":true,"data":{"s3url":"https://signed.example.com/top"}}`))
		})
		if r4, err := cTopURL.Download(context.Background(), DownloadRequest{FileID: "f_4"}); err != nil || r4.DownloadURL == "" {
			t.Fatalf("top-level s3url failed: err=%v res=%+v", err, r4)
		}

		// Unrecognized response shapes return ErrUnrecognizedResponse with LogID and Raw.
		cEmpty := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"successful":true,"data":{"name":"empty.bin"},"log_id":"log_unrec1"}`))
		})
		if uRes, err := cEmpty.Download(context.Background(), DownloadRequest{FileID: "f_5"}); !errors.Is(err, ErrUnrecognizedResponse) || uRes.LogID != "log_unrec1" || len(uRes.Raw) == 0 {
			t.Fatalf("expected ErrUnrecognizedResponse with LogID+Raw, got err=%v res=%+v", err, uRes)
		}

		cNonObj := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"successful":true,"data":[1,2,3],"log_id":"log_unrec2"}`))
		})
		if uRes, err := cNonObj.Download(context.Background(), DownloadRequest{FileID: "f_6"}); !errors.Is(err, ErrUnrecognizedResponse) || uRes.LogID != "log_unrec2" || len(uRes.Raw) == 0 {
			t.Fatalf("expected ErrUnrecognizedResponse for non-object, got err=%v res=%+v", err, uRes)
		}

		// Upstream error preserves LogID and Raw.
		cErr := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"successful":false,"error":"File not found","data":{"error":{"code":404}},"log_id":"log_dl_err"}`))
		})
		if eRes, err := cErr.Download(context.Background(), DownloadRequest{FileID: "f_7"}); !errors.Is(err, ErrProviderAPI) || eRes.LogID != "log_dl_err" || len(eRes.Raw) == 0 {
			t.Fatalf("expected ErrProviderAPI with LogID+Raw, got err=%v res=%+v", err, eRes)
		}
	})

	t.Run("DownloadTo streaming, security, header/body timeout, slow writer, and short writes", func(t *testing.T) {
		var sawAuth bool
		fileSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("x-api-key") != "" || r.Header.Get("Authorization") != "" {
				sawAuth = true
			}
			switch r.URL.Path {
			case "/ok":
				w.Header().Set("Content-Length", "11")
				_, _ = w.Write([]byte("hello world"))
			case "/redirect":
				http.Redirect(w, r, "/ok", http.StatusFound)
			case "/fail":
				w.WriteHeader(http.StatusForbidden)
			case "/slow-headers":
				time.Sleep(150 * time.Millisecond)
				w.WriteHeader(http.StatusOK)
			case "/stall":
				w.Header().Set("Content-Length", "100")
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte("part"))
				if fl, ok := w.(http.Flusher); ok {
					fl.Flush()
				}
				time.Sleep(200 * time.Millisecond)
			case "/truncated":
				w.Header().Set("Content-Length", "50")
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte("short"))
			}
		}))
		defer fileSrv.Close()

		makeClient := func(dlURL string) *Client {
			return newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"successful":true,"data":{"s3url":"` + dlURL + `"}}`))
			})
		}

		cOK := makeClient(fileSrv.URL + "/ok?token=SECRET_TOKEN")
		var nilCtx context.Context
		if _, err := cOK.DownloadTo(nilCtx, DownloadRequest{FileID: "f1"}, io.Discard); err == nil {
			t.Fatal("expected error for nil ctx")
		}
		if _, err := cOK.DownloadTo(context.Background(), DownloadRequest{FileID: "f1"}, nil); err == nil {
			t.Fatal("expected error for nil writer")
		}
		if _, err := cOK.DownloadTo(context.Background(), DownloadRequest{}, io.Discard); err == nil {
			t.Fatal("expected error for missing file id")
		}

		// Happy path streaming without auth headers.
		var buf bytes.Buffer
		res, err := cOK.DownloadTo(context.Background(), DownloadRequest{FileID: "f1"}, &buf)
		if err != nil {
			t.Fatalf("DownloadTo error = %v", err)
		}
		if sawAuth {
			t.Fatal("DownloadTo sent auth headers to signed URL")
		}
		if buf.String() != "hello world" || res.BytesWritten != 11 {
			t.Fatalf("got %q (%d bytes)", buf.String(), res.BytesWritten)
		}

		// Slow destination writer must NOT trigger network idle timeout.
		sw := &slowWriter{delay: 70 * time.Millisecond}
		if _, dlErr := cOK.DownloadTo(context.Background(), DownloadRequest{FileID: "f1", IdleTimeout: 40 * time.Millisecond}, sw); dlErr != nil || sw.buf.String() != "hello world" {
			t.Fatalf("slow writer failed: err=%v buf=%q", dlErr, sw.buf.String())
		}

		// Short write without error returns io.ErrShortWrite.
		if _, dlErr := cOK.DownloadTo(context.Background(), DownloadRequest{FileID: "f1"}, shortWriter{}); !errors.Is(dlErr, io.ErrShortWrite) {
			t.Fatalf("expected io.ErrShortWrite for streaming, got %v", dlErr)
		}

		// Writer error while streaming.
		if _, dlErr := cOK.DownloadTo(context.Background(), DownloadRequest{FileID: "f1"}, failingWriter{}); dlErr == nil {
			t.Fatal("expected writer error")
		}

		// Redirect refused without leaking signed URL.
		cRedir := makeClient(fileSrv.URL + "/redirect?token=SECRET_TOKEN")
		if _, dlErr := cRedir.DownloadTo(context.Background(), DownloadRequest{FileID: "f1"}, io.Discard); dlErr == nil || strings.Contains(dlErr.Error(), "SECRET_TOKEN") {
			t.Fatalf("redirect error = %v", dlErr)
		}

		// Non-200 status without leaking signed URL.
		cFail := makeClient(fileSrv.URL + "/fail?token=SECRET_TOKEN")
		if _, dlErr := cFail.DownloadTo(context.Background(), DownloadRequest{FileID: "f1"}, io.Discard); dlErr == nil || strings.Contains(dlErr.Error(), "SECRET_TOKEN") {
			t.Fatalf("non-200 error = %v", dlErr)
		}

		// Idle timeout while waiting for response headers.
		cSlowHdr := makeClient(fileSrv.URL + "/slow-headers?token=SECRET_TOKEN")
		if _, dlErr := cSlowHdr.DownloadTo(context.Background(), DownloadRequest{FileID: "f1", IdleTimeout: 35 * time.Millisecond}, io.Discard); !errors.Is(dlErr, context.DeadlineExceeded) || strings.Contains(dlErr.Error(), "SECRET_TOKEN") {
			t.Fatalf("slow-headers error = %v, want DeadlineExceeded without URL", dlErr)
		}

		// Idle timeout while reading body.
		cStall := makeClient(fileSrv.URL + "/stall?token=SECRET_TOKEN")
		if _, dlErr := cStall.DownloadTo(context.Background(), DownloadRequest{FileID: "f1", IdleTimeout: 35 * time.Millisecond}, io.Discard); !errors.Is(dlErr, context.DeadlineExceeded) || strings.Contains(dlErr.Error(), "SECRET_TOKEN") {
			t.Fatalf("stall error = %v, want DeadlineExceeded without URL", dlErr)
		}

		// Truncated response returns ErrIncompleteDownload without leaking URL.
		cTrunc := makeClient(fileSrv.URL + "/truncated?token=SECRET_TOKEN")
		if _, dlErr := cTrunc.DownloadTo(context.Background(), DownloadRequest{FileID: "f1"}, io.Discard); !errors.Is(dlErr, ErrIncompleteDownload) || strings.Contains(dlErr.Error(), "SECRET_TOKEN") {
			t.Fatalf("truncated error = %v, want ErrIncompleteDownload without URL", dlErr)
		}

		// Inline content (no DownloadURL) + writer error + short write.
		cInline := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"successful":true,"data":{"content":"inline-bytes"}}`))
		})
		var inlineBuf bytes.Buffer
		inRes, err := cInline.DownloadTo(context.Background(), DownloadRequest{FileID: "f1"}, &inlineBuf)
		if err != nil || inlineBuf.String() != "inline-bytes" || inRes.BytesWritten != 12 {
			t.Fatalf("inline DownloadTo failed: err=%v res=%+v", err, inRes)
		}
		if _, dlErr := cInline.DownloadTo(context.Background(), DownloadRequest{FileID: "f1"}, failingWriter{}); dlErr == nil {
			t.Fatal("expected inline writer error")
		}
		if _, dlErr := cInline.DownloadTo(context.Background(), DownloadRequest{FileID: "f1"}, shortWriter{}); !errors.Is(dlErr, io.ErrShortWrite) {
			t.Fatalf("expected io.ErrShortWrite for inline content, got %v", dlErr)
		}

		// URL validation rules (https only, http only for loopback, no userinfo/fragment).
		for _, badURL := range []string{
			"://bad",
			"ftp://bad.example/file?sig=SECRET",
			"http://remote.example.com/file?sig=SECRET",
			"https://user:pass@signed.example.com/file",
			"https://signed.example.com/file#frag",
		} {
			if _, vErr := validateSignedDownloadURL(badURL); vErr == nil || strings.Contains(vErr.Error(), "SECRET") {
				t.Fatalf("validateSignedDownloadURL(%q) = %v, want error without secret", badURL, vErr)
			}
		}
		if !isLoopbackHost("localhost") || !isLoopbackHost("127.0.0.1") || isLoopbackHost("example.com") {
			t.Fatal("unexpected isLoopbackHost result")
		}

		// Context canceled, invalid URL through streamSignedDownload, and helper edge cases.
		if _, invErr := streamSignedDownload(context.Background(), "ftp://bad.example/x?sig=SECRET", io.Discard, time.Second); invErr == nil || strings.Contains(invErr.Error(), "SECRET") {
			t.Fatalf("expected invalid url error without secret, got %v", invErr)
		}
		canceledCtx, cancel := context.WithCancel(context.Background())
		cancel()
		if _, cErr := streamSignedDownload(canceledCtx, fileSrv.URL+"/ok?sig=SECRET", io.Discard, time.Second); !errors.Is(cErr, context.Canceled) || strings.Contains(cErr.Error(), "SECRET") {
			t.Fatalf("canceled error = %v", cErr)
		}
		if sErr := sanitizeDownloadError(context.Background(), errors.New("generic")); sErr == nil {
			t.Fatal("expected generic sanitized error")
		}
		if sErr := sanitizeDownloadError(context.Background(), context.DeadlineExceeded); !errors.Is(sErr, context.DeadlineExceeded) {
			t.Fatalf("expected deadline exceeded, got %v", sErr)
		}
		if sErr := sanitizeDownloadError(context.Background(), &url.Error{Op: "Get", URL: "https://secret.example/x?sig=1", Err: errors.New("conn reset")}); sErr == nil || strings.Contains(sErr.Error(), "secret.example") {
			t.Fatalf("url.Error sanitization failed: %v", sErr)
		}

		var mu sync.Mutex
		var expired bool
		timer := time.NewTimer(time.Second)
		defer timer.Stop()
		if _, cErr := copyStreamWithIdleTimeout(context.Background(), timer, &mu, &expired, strings.NewReader("abc"), 10, io.Discard, time.Second); !errors.Is(cErr, ErrIncompleteDownload) {
			t.Fatalf("expected ErrIncompleteDownload on short EOF, got %v", cErr)
		}
		if _, cErr := copyStreamWithIdleTimeout(context.Background(), timer, &mu, &expired, failingReader{err: errors.New("io boom")}, -1, io.Discard, time.Second); cErr == nil {
			t.Fatal("expected generic read error")
		}
	})
}

// TestSearchMakeFolderAndShare verifies Search, MakeFolder, Share safety opt-ins, and parsing helpers.
func TestSearchMakeFolderAndShare(t *testing.T) {
	t.Parallel()

	t.Run("Search recognized, empty, and unrecognized responses", func(t *testing.T) {
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"successful":true,"data":{"files":[{"id":"f1","name":"a.pdf","mimeType":"application/pdf","parents":["p1"],"size":1024,"trashed":false}],"nextPageToken":"tok_2"},"log_id":"log_s"}`))
		})
		inc := true
		res, err := c.Search(context.Background(), SearchRequest{
			Query:               "name contains 'a'",
			PageSize:            10,
			IncludeSharedDrives: &inc,
		})
		if err != nil {
			t.Fatalf("Search error = %v", err)
		}
		if len(res.Files) != 1 || res.Files[0].ID != "f1" || res.Files[0].Size != "1024" || res.NextPageToken != "tok_2" {
			t.Fatalf("unexpected SearchResult: %+v", res)
		}

		// Recognized empty lists succeed.
		for _, payload := range []string{
			`{"successful":true,"data":{"files":[]},"log_id":"log_e1"}`,
			`{"successful":true,"data":{"files":null},"log_id":"log_e2"}`,
			`{"successful":true,"data":{"nextPageToken":"tok_next"},"log_id":"log_e3"}`,
			`{"successful":true,"data":{"next_page_token":"tok_snake"},"log_id":"log_e4"}`,
		} {
			cEmpty := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(payload))
			})
			if rEmpty, eErr := cEmpty.Search(context.Background(), SearchRequest{}); eErr != nil || len(rEmpty.Files) != 0 {
				t.Fatalf("recognized empty payload %s failed: err=%v res=%+v", payload, eErr, rEmpty)
			}
		}

		// Unrecognized shapes and bad list elements return ErrUnrecognizedResponse with LogID + Raw.
		for _, payload := range []string{
			`{"successful":true,"data":[1,2],"log_id":"log_bad1"}`,
			`{"successful":true,"data":{"unexpected":true},"log_id":"log_bad2"}`,
			`{"successful":true,"data":{"files":{"not":"array"}},"log_id":"log_bad3"}`,
			`{"successful":true,"data":{"files":["not-an-object"]},"log_id":"log_bad4"}`,
		} {
			cBad := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(payload))
			})
			rBad, bErr := cBad.Search(context.Background(), SearchRequest{})
			if !errors.Is(bErr, ErrUnrecognizedResponse) || rBad.LogID == "" || len(rBad.Raw) == 0 {
				t.Fatalf("expected ErrUnrecognizedResponse with LogID+Raw for %s, got err=%v res=%+v", payload, bErr, rBad)
			}
		}

		cErr := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"successful":false,"error":"forbidden","data":{"error":{"code":403}},"log_id":"log_s_err"}`))
		})
		if eRes, err := cErr.Search(context.Background(), SearchRequest{}); !errors.Is(err, ErrProviderAPI) || eRes.LogID != "log_s_err" || len(eRes.Raw) == 0 {
			t.Fatalf("expected ErrProviderAPI with LogID+Raw, got err=%v res=%+v", err, eRes)
		}
	})

	t.Run("MakeFolder", func(t *testing.T) {
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"successful":true,"data":{"id":"fld_1","parents":["root"]},"log_id":"log_f"}`))
		})
		if _, err := c.MakeFolder(context.Background(), MakeFolderRequest{}); err == nil {
			t.Fatal("expected error for missing folder name")
		}
		res, err := c.MakeFolder(context.Background(), MakeFolderRequest{Name: "Projetos", ParentID: "root"})
		if err != nil || res.FolderID != "fld_1" || res.Name != "Projetos" {
			t.Fatalf("MakeFolder failed: err=%v res=%+v", err, res)
		}

		cNoID := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"successful":true,"data":{"ok":true},"log_id":"log_fnoid"}`))
		})
		noIDRes, err := cNoID.MakeFolder(context.Background(), MakeFolderRequest{Name: "X"})
		if !errors.Is(err, ErrMissingResultField) || !strings.Contains(err.Error(), "check before retrying") || noIDRes.LogID != "log_fnoid" || len(noIDRes.Raw) == 0 {
			t.Fatalf("expected check-before-retry error with LogID+Raw, got err=%v res=%+v", err, noIDRes)
		}

		cErr := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"successful":false,"error":"forbidden","data":{"error":{"code":403}},"log_id":"log_ferr"}`))
		})
		if eRes, err := cErr.MakeFolder(context.Background(), MakeFolderRequest{Name: "X"}); !errors.Is(err, ErrProviderAPI) || eRes.LogID != "log_ferr" || len(eRes.Raw) == 0 {
			t.Fatalf("expected ErrProviderAPI with LogID+Raw, got err=%v res=%+v", err, eRes)
		}
	})

	t.Run("Share", func(t *testing.T) {
		var lastArgs map[string]any
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			var body struct {
				Arguments map[string]any `json:"arguments"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			lastArgs = body.Arguments
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"successful":true,"data":{"id":"perm_1"},"log_id":"log_p"}`))
		})

		if _, err := c.Share(context.Background(), ShareRequest{}); err == nil {
			t.Fatal("expected error for missing file id")
		}
		if _, err := c.Share(context.Background(), ShareRequest{FileID: "f1"}); err == nil {
			t.Fatal("expected error for missing type")
		}
		if _, err := c.Share(context.Background(), ShareRequest{FileID: "f1", Type: "user"}); err == nil {
			t.Fatal("expected error for missing role")
		}
		if _, err := c.Share(context.Background(), ShareRequest{FileID: "f1", Type: "user", Role: "reader"}); err == nil {
			t.Fatal("expected error for missing email")
		}
		if _, err := c.Share(context.Background(), ShareRequest{FileID: "f1", Type: "domain", Role: "reader"}); err == nil {
			t.Fatal("expected error for missing domain")
		}
		if _, err := c.Share(context.Background(), ShareRequest{FileID: "f1", Type: "unknown", Role: "reader"}); err == nil {
			t.Fatal("expected error for invalid type")
		}
		if _, err := c.Share(context.Background(), ShareRequest{FileID: "f1", Type: "anyone", Role: "reader"}); !errors.Is(err, ErrPublicShareRequiresOptIn) {
			t.Fatalf("expected ErrPublicShareRequiresOptIn, got %v", err)
		}
		if _, err := c.Share(context.Background(), ShareRequest{FileID: "f1", Type: "user", Role: "owner", EmailAddress: "alice@example.com"}); !errors.Is(err, ErrOwnershipTransferRequiresOptIn) {
			t.Fatalf("expected ErrOwnershipTransferRequiresOptIn, got %v", err)
		}

		resPub, err := c.Share(context.Background(), ShareRequest{FileID: "f1", Type: "anyone", Role: "reader", AllowPublic: true})
		if err != nil || resPub.PermissionID != "perm_1" || resPub.Type != "anyone" || resPub.Role != "reader" {
			t.Fatalf("public Share failed: err=%v res=%+v", err, resPub)
		}

		// EmailMessage is preserved verbatim without trimming.
		resOwner, err := c.Share(context.Background(), ShareRequest{
			FileID:                 "f1",
			Type:                   "user",
			Role:                   "owner",
			EmailAddress:           "alice@example.com",
			EmailMessage:           "  Ola!\n",
			AllowOwnershipTransfer: true,
		})
		if err != nil || resOwner.PermissionID != "perm_1" {
			t.Fatalf("owner Share failed: err=%v res=%+v", err, resOwner)
		}
		if lastArgs["transfer_ownership"] != true || lastArgs["email_message"] != "  Ola!\n" {
			t.Fatalf("unexpected args: %v", lastArgs)
		}

		if _, err := c.Share(context.Background(), ShareRequest{FileID: "f1", Type: "domain", Role: "reader", Domain: "example.com"}); err != nil {
			t.Fatalf("domain Share failed: %v", err)
		}

		cNoID := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"successful":true,"data":{}}`))
		})
		if _, err := cNoID.Share(context.Background(), ShareRequest{FileID: "f1", Type: "anyone", Role: "reader", AllowPublic: true}); !errors.Is(err, ErrMissingResultField) {
			t.Fatalf("expected ErrMissingResultField, got %v", err)
		}

		cErr := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"successful":false,"error":"forbidden","data":{"error":{"code":403}},"log_id":"log_perr"}`))
		})
		if eRes, err := cErr.Share(context.Background(), ShareRequest{FileID: "f1", Type: "anyone", Role: "reader", AllowPublic: true}); !errors.Is(err, ErrProviderAPI) || eRes.LogID != "log_perr" || len(eRes.Raw) == 0 {
			t.Fatalf("expected ErrProviderAPI with LogID+Raw, got err=%v res=%+v", err, eRes)
		}
	})

	t.Run("parsing helpers edge cases", func(t *testing.T) {
		if unwrapNestedObject(nil) != nil {
			t.Fatal("expected nil for empty raw")
		}
		if parseObject(json.RawMessage(`{invalid`)) != nil {
			t.Fatal("expected nil for invalid JSON object")
		}
		if _, ok := parseRawString(json.RawMessage(`"unterminated`)); ok {
			t.Fatal("expected false for invalid JSON string")
		}
		if _, ok := parseRawString(json.RawMessage(`123`)); ok {
			t.Fatal("expected false for non-string JSON token")
		}
		if parseString(json.RawMessage(`null`)) != "" || parseString(json.RawMessage(`true`)) != "" {
			t.Fatal("expected empty string for null/bool")
		}
		if parseStringSlice(json.RawMessage(`[invalid`)) != nil || parseStringSlice(json.RawMessage(`{}`)) != nil {
			t.Fatal("expected nil for invalid string slice")
		}
		if parseBool(json.RawMessage(`"notbool"`)) {
			t.Fatal("expected false for non-bool")
		}
	})
}
