package slack

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/connectors/composio/composiotest"
)

// nonSeekReader wraps an io.Reader without exposing io.Seeker.
type nonSeekReader struct {
	// r is the underlying reader.
	r io.Reader
}

// Read delegates to the underlying reader.
func (n nonSeekReader) Read(p []byte) (int, error) { return n.r.Read(p) }

// errReader always returns err on Read.
type errReader struct {
	// err is the error returned by Read.
	err error
}

// Read always returns e.err.
func (e errReader) Read([]byte) (int, error) { return 0, e.err }

// failRewindSeeker succeeds on initial size seeks and fails on rewind.
type failRewindSeeker struct {
	// calls counts Seek invocations.
	calls int
}

// Read returns io.EOF immediately.
func (f *failRewindSeeker) Read([]byte) (int, error) { return 0, io.EOF }

// Seek simulates a rewind failure on the third call.
func (f *failRewindSeeker) Seek(offset int64, whence int) (int64, error) {
	f.calls++
	if f.calls == 1 {
		return 0, nil
	}
	if f.calls == 2 {
		return 5, nil
	}
	return 0, errors.New("seek back failed")
}

// shortWriter writes fewer bytes than provided without returning an error.
type shortWriter struct{}

// Write returns a short byte count to trigger io.ErrShortWrite.
func (shortWriter) Write(p []byte) (int, error) {
	if len(p) > 1 {
		return len(p) - 1, nil
	}
	return 0, nil
}

// errWriter always fails Write with err.
type errWriter struct {
	// err is the error returned by Write.
	err error
}

// Write always returns e.err.
func (e errWriter) Write([]byte) (int, error) { return 0, e.err }

// slowWriter pauses before writing to verify destination writes do not trigger idle timeouts.
type slowWriter struct {
	// delay is the artificial pause per Write call.
	delay time.Duration
	// buf accumulates written bytes.
	buf bytes.Buffer
}

// Write sleeps for s.delay before writing p into s.buf.
func (s *slowWriter) Write(p []byte) (int, error) {
	time.Sleep(s.delay)
	return s.buf.Write(p)
}

// roundTripFunc adapts a function to http.RoundTripper.
type roundTripFunc func(*http.Request) (*http.Response, error)

// RoundTrip executes f(r).
func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// TestUploadStreamValidationsAndSuccess verifies UploadStream validation and streaming paths.
func TestUploadStreamValidationsAndSuccess(t *testing.T) {
	// Ensure temp files respect Windows and Unix temp env vars and clean up cleanly.
	tmpDir := t.TempDir()
	t.Setenv("TMPDIR", tmpDir)
	t.Setenv("TMP", tmpDir)
	t.Setenv("TEMP", tmpDir)

	var uploadedBytes []byte
	uploadSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		uploadedBytes, _ = io.ReadAll(r.Body)
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(uploadSrv.Close)

	srv := composiotest.NewServer(t)

	var lastCompleteArgs map[string]any
	srv.HandleFunc("POST /api/v3.1/tools/execute/"+SlugReserveFileUpload, func(w http.ResponseWriter, r *http.Request) {
		writeToolOK(w, "log_res", fmt.Sprintf(`{"ok":true,"file_id":"F123","upload_url":%q}`, uploadSrv.URL+"/upload?token=SECRET_UPLOAD_TOK"))
	})
	srv.HandleFunc("POST /api/v3.1/tools/execute/"+SlugCompleteExternalFileUpload, func(w http.ResponseWriter, r *http.Request) {
		lastCompleteArgs = decodeExecuteArgs(t, r)
		writeToolOK(w, "log_comp", `{"ok":true,"files":[{"id":"F123"}]}`)
	})

	c := newTestClient(t, srv)

	// Validation errors before calling API.
	if _, err := c.UploadStream(context.Background(), UploadStreamRequest{Body: strings.NewReader("x")}); err == nil {
		t.Fatal("expected error for empty filename")
	}
	if _, err := c.UploadStream(context.Background(), UploadStreamRequest{Filename: "a.txt"}); err == nil {
		t.Fatal("expected error for nil body")
	}
	if _, err := c.UploadStream(context.Background(), UploadStreamRequest{Filename: "a.txt", Body: strings.NewReader("x"), ContentLength: -1}); err == nil {
		t.Fatal("expected error for negative content_length")
	}
	if _, err := c.UploadStream(context.Background(), UploadStreamRequest{Filename: "a.txt", Body: strings.NewReader("x"), AltText: strings.Repeat("a", 1001)}); err == nil {
		t.Fatal("expected error for alt_text > 1000 runes")
	}
	if _, err := c.UploadStream(context.Background(), UploadStreamRequest{Filename: "a.txt", Body: strings.NewReader("x"), InitialComment: "olá <!subteam^S1>"}); !errors.Is(err, ErrBroadcastMentionNotAllowed) {
		t.Fatalf("expected ErrBroadcastMentionNotAllowed, got %v", err)
	}
	many := make([]string, 101)
	for i := range many {
		many[i] = "C1"
	}
	if _, err := c.UploadStream(context.Background(), UploadStreamRequest{Filename: "a.txt", Body: strings.NewReader("x"), Channels: many}); err == nil {
		t.Fatal("expected error for >100 channels")
	}
	if _, err := c.UploadStream(context.Background(), UploadStreamRequest{Filename: "a.txt", Body: strings.NewReader("x"), Channels: []string{"C1", " "}}); err == nil {
		t.Fatal("expected error for blank channel in list")
	}
	if _, err := c.UploadStream(context.Background(), UploadStreamRequest{Filename: "a.txt", Body: strings.NewReader("x"), ThreadTS: "1700.1"}); err == nil {
		t.Fatal("expected error for thread_ts without channels")
	}
	if _, err := c.UploadStream(context.Background(), UploadStreamRequest{Filename: "a.txt", Body: strings.NewReader("x"), Channels: []string{"C1"}, ThreadTS: "bad"}); err == nil {
		t.Fatal("expected error for invalid thread_ts")
	}
	if _, err := c.UploadStream(context.Background(), UploadStreamRequest{Filename: "a.txt", Body: strings.NewReader("")}); err == nil {
		t.Fatal("expected error for empty ReadSeeker body")
	}
	if _, err := c.UploadStream(context.Background(), UploadStreamRequest{Filename: "a.txt", Body: strings.NewReader("abc"), ContentLength: 10}); err == nil {
		t.Fatal("expected error for mismatched ReadSeeker content_length")
	}
	if _, err := c.UploadStream(context.Background(), UploadStreamRequest{Filename: "a.txt", Body: &failRewindSeeker{}}); err == nil {
		t.Fatal("expected error for failing ReadSeeker rewind")
	}
	if _, err := c.UploadStream(context.Background(), UploadStreamRequest{Filename: "a.txt", Body: nonSeekReader{strings.NewReader("")}}); err == nil {
		t.Fatal("expected error for empty non-seekable body")
	}
	if _, err := c.UploadStream(context.Background(), UploadStreamRequest{Filename: "a.txt", Body: nonSeekReader{strings.NewReader("abc")}, ContentLength: 9}); err == nil {
		t.Fatal("expected error for mismatched spool content_length")
	}
	if _, err := c.UploadStream(context.Background(), UploadStreamRequest{Filename: "a.txt", Body: errReader{errors.New("boom")}}); err == nil {
		t.Fatal("expected error for failing reader")
	}

	// Success with ReadSeeker + single channel + ThreadTS + verbatim InitialComment.
	payload := "  conteúdo exato\n"
	res, err := c.UploadStream(context.Background(), UploadStreamRequest{
		Filename:               "relatorio.txt",
		Body:                   strings.NewReader(payload),
		ContentLength:          int64(len(payload)),
		Title:                  "Relatório",
		Channels:               []string{"C123"},
		ThreadTS:               "1700000000.000001",
		InitialComment:         "  segue <!here>  ",
		AllowBroadcastMentions: true,
	})
	if err != nil {
		t.Fatalf("UploadStream ReadSeeker: %v", err)
	}
	if string(uploadedBytes) != payload || res.FileID != "F123" || len(res.LogIDs) != 2 {
		t.Fatalf("unexpected upload result: bytes=%q res=%+v", string(uploadedBytes), res)
	}
	if lastCompleteArgs["channel_id"] != "C123" || lastCompleteArgs["initial_comment"] != "  segue <!here>  " {
		t.Fatalf("unexpected complete args: %v", lastCompleteArgs)
	}
	// Secret upload URL must never appear in String()/GoString().
	if s := fmt.Sprintf("%v %#v", res, res); strings.Contains(s, "SECRET_UPLOAD_TOK") || strings.Contains(s, "http") {
		t.Fatalf("String/GoString leaked upload URL: %s", s)
	}

	// Success with non-seekable reader (spools to temp file) + multiple channels.
	resMulti, err := c.UploadStream(context.Background(), UploadStreamRequest{
		Filename: "dados.bin",
		Body:     nonSeekReader{bytes.NewReader([]byte("bin-data"))},
		Channels: []string{"C1", "C2"},
	})
	if err != nil || resMulti.FileID != "F123" || lastCompleteArgs["channels"] != "C1,C2" {
		t.Fatalf("UploadStream spool multi-channel failed: err=%v res=%+v args=%v", err, resMulti, lastCompleteArgs)
	}

	// Verify temp spool error paths cleanly.
	origCreate := createTempFile
	createTempFile = func() (*os.File, error) { return nil, errors.New("disk full") }
	_, errCreate := c.UploadStream(context.Background(), UploadStreamRequest{Filename: "a.txt", Body: nonSeekReader{strings.NewReader("x")}})
	createTempFile = origCreate
	if errCreate == nil {
		t.Fatal("expected error when createTempFile fails")
	}

	origSeek := seekTempFile
	seekTempFile = func(*os.File) error { return errors.New("seek fail") }
	_, errSeek := c.UploadStream(context.Background(), UploadStreamRequest{Filename: "a.txt", Body: nonSeekReader{strings.NewReader("x")}})
	seekTempFile = origSeek
	if errSeek == nil {
		t.Fatal("expected error when seekTempFile fails")
	}
}

// TestUploadStreamErrorsAndSecretURLRedaction verifies upload error handling and secret URL redaction.
func TestUploadStreamErrorsAndSecretURLRedaction(t *testing.T) {
	srv := composiotest.NewServer(t)

	const secretTok = "SUPER_SECRET_UPLOAD_TOKEN_999"
	reserveMode := "https_bad_net"
	completeMode := "err"

	srv.HandleFunc("POST /api/v3.1/tools/execute/"+SlugReserveFileUpload, func(w http.ResponseWriter, r *http.Request) {
		switch reserveMode {
		case "err":
			writeToolErr(w, "log_re", "invalid_auth", `{"ok":false,"error":"invalid_auth"}`)
		case "nonobj":
			writeToolOK(w, "log_rn", `[]`)
		case "missing":
			writeToolOK(w, "log_rm", `{"ok":true}`)
		case "http_non_local":
			writeToolOK(w, "log_rh", `{"ok":true,"file_id":"F1","upload_url":"http://files.slack.com/up?t=`+secretTok+`"}`)
		case "bad_url":
			writeToolOK(w, "log_rb", `{"ok":true,"file_id":"F1","upload_url":"://bad?t=`+secretTok+`"}`)
		case "https_bad_net":
			writeToolOK(w, "log_rnet", `{"ok":true,"file_id":"F1","upload_url":"https://files.slack.com/up?t=`+secretTok+`"}`)
		}
	})
	srv.HandleFunc("POST /api/v3.1/tools/execute/"+SlugCompleteExternalFileUpload, func(w http.ResponseWriter, r *http.Request) {
		switch completeMode {
		case "err":
			writeToolErr(w, "log_ce", "not_in_channel", `{"ok":false,"error":"not_in_channel"}`)
		case "nonobj":
			writeToolOK(w, "log_cn", `[]`)
		case "uncertain":
			writeToolOK(w, "log_cu", `{"ok":false}`)
		case "ok_only":
			writeToolOK(w, "log_co", `{"ok":true}`)
		case "direct_id":
			writeToolOK(w, "log_cd", `{"file_id":"F_FINAL"}`)
		}
	})

	c := newTestClient(t, srv)

	// Network failure during POST must NOT leak secret upload URL or token.
	c.transferClient = &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			return nil, errors.New("connection reset")
		}),
	}
	resNet, err := c.UploadStream(context.Background(), UploadStreamRequest{Filename: "a.txt", Body: strings.NewReader("hi")})
	if err == nil || strings.Contains(err.Error(), secretTok) || strings.Contains(err.Error(), "files.slack.com") {
		t.Fatalf("upload network error leaked secret URL or was nil: %v", err)
	}
	if resNet.FileID != "F1" {
		t.Fatalf("expected reserved FileID preserved, got %+v", resNet)
	}

	// HTTP 500 during POST must NOT leak secret URL.
	c.transferClient = &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusInternalServerError,
				Body:       io.NopCloser(strings.NewReader("internal")),
			}, nil
		}),
	}
	if _, err500 := c.UploadStream(context.Background(), UploadStreamRequest{Filename: "a.txt", Body: strings.NewReader("hi")}); err500 == nil || strings.Contains(err500.Error(), secretTok) {
		t.Fatalf("upload HTTP 500 leaked secret or was nil: %v", err500)
	}

	// HTTP non-loopback upload URL rejected without leaking secret.
	reserveMode = "http_non_local"
	if _, errHTTP := c.UploadStream(context.Background(), UploadStreamRequest{Filename: "a.txt", Body: strings.NewReader("hi")}); errHTTP == nil || strings.Contains(errHTTP.Error(), secretTok) {
		t.Fatalf("http upload URL error leaked secret or was nil: %v", errHTTP)
	}

	// Malformed upload URL rejected without leaking secret.
	reserveMode = "bad_url"
	if _, errBad := c.UploadStream(context.Background(), UploadStreamRequest{Filename: "a.txt", Body: strings.NewReader("hi")}); errBad == nil || strings.Contains(errBad.Error(), secretTok) {
		t.Fatalf("malformed upload URL error leaked secret or was nil: %v", errBad)
	}

	// Reserve errors / unrecognized payloads.
	reserveMode = "err"
	if _, errRes := c.UploadStream(context.Background(), UploadStreamRequest{Filename: "a.txt", Body: strings.NewReader("hi")}); !errors.Is(errRes, ErrProviderAPI) {
		t.Fatalf("expected ErrProviderAPI, got %v", errRes)
	}
	reserveMode = "nonobj"
	if _, errNonObj := c.UploadStream(context.Background(), UploadStreamRequest{Filename: "a.txt", Body: strings.NewReader("hi")}); !errors.Is(errNonObj, ErrUnrecognizedResponse) {
		t.Fatalf("expected ErrUnrecognizedResponse, got %v", errNonObj)
	}
	reserveMode = "missing"
	if _, errMiss := c.UploadStream(context.Background(), UploadStreamRequest{Filename: "a.txt", Body: strings.NewReader("hi")}); !errors.Is(errMiss, ErrUnrecognizedResponse) {
		t.Fatalf("expected ErrUnrecognizedResponse, got %v", errMiss)
	}

	// Complete step failures and variants.
	reserveMode = "https_bad_net"
	c.transferClient = &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(""))}, nil
		}),
	}
	completeMode = "err"
	resCE, err := c.UploadStream(context.Background(), UploadStreamRequest{Filename: "a.txt", Body: strings.NewReader("hi")})
	if !errors.Is(err, ErrProviderAPI) || resCE.FileID != "F1" || !strings.Contains(err.Error(), "check Slack before retrying") {
		t.Fatalf("expected complete error with FileID and retry warning, got err=%v res=%+v", err, resCE)
	}
	completeMode = "nonobj"
	if _, err := c.UploadStream(context.Background(), UploadStreamRequest{Filename: "a.txt", Body: strings.NewReader("hi")}); !errors.Is(err, ErrUploadResultUncertain) {
		t.Fatalf("expected ErrUploadResultUncertain, got %v", err)
	}
	completeMode = "uncertain"
	if _, err := c.UploadStream(context.Background(), UploadStreamRequest{Filename: "a.txt", Body: strings.NewReader("hi")}); !errors.Is(err, ErrUploadResultUncertain) {
		t.Fatalf("expected ErrUploadResultUncertain, got %v", err)
	}
	completeMode = "ok_only"
	if resOK, err := c.UploadStream(context.Background(), UploadStreamRequest{Filename: "a.txt", Body: strings.NewReader("hi")}); err != nil || resOK.FileID != "F1" {
		t.Fatalf("expected success with ok:true fallback, got err=%v res=%+v", err, resOK)
	}
	completeMode = "direct_id"
	if resID, err := c.UploadStream(context.Background(), UploadStreamRequest{Filename: "a.txt", Body: strings.NewReader("hi")}); err != nil || resID.FileID != "F_FINAL" {
		t.Fatalf("expected success with direct file_id, got err=%v res=%+v", err, resID)
	}

	// Direct coverage of sanitizeSecretURLError non-url.Error path and NewRequest error.
	if err := sanitizeSecretURLError(errors.New("plain"), "pfx"); !strings.Contains(err.Error(), "pfx: plain") {
		t.Fatalf("unexpected sanitizeSecretURLError: %v", err)
	}
	if err := c.postUploadBytes(context.Background(), "http://127.0.0.1/\x7f", strings.NewReader("a"), 1); err == nil {
		t.Fatal("expected build upload request error")
	}
}

// TestDownloadTo verifies DownloadTo opt-in, timeouts, short writes, and error paths.
func TestDownloadTo(t *testing.T) {
	fileContent := "  linha 1\nlinha 2  \n"
	var dlMu sync.Mutex
	dlMode := "ok"
	setDLMode := func(m string) {
		dlMu.Lock()
		dlMode = m
		dlMu.Unlock()
	}
	getDLMode := func() string {
		dlMu.Lock()
		defer dlMu.Unlock()
		return dlMode
	}
	dlSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch getDLMode() {
		case "ok":
			w.WriteHeader(http.StatusOK)
			_, _ = io.WriteString(w, fileContent)
		case "http500":
			w.WriteHeader(http.StatusInternalServerError)
		case "hang_headers":
			select {
			case <-r.Context().Done():
			case <-time.After(2 * time.Second):
			}
		case "hang_body":
			w.WriteHeader(http.StatusOK)
			_, _ = io.WriteString(w, "part")
			if f, ok := w.(http.Flusher); ok {
				f.Flush()
			}
			select {
			case <-r.Context().Done():
			case <-time.After(2 * time.Second):
			}
		}
	}))
	t.Cleanup(dlSrv.Close)

	srv := composiotest.NewServer(t)

	toolMode := "nested_file"
	srv.HandleFunc("POST /api/v3.1/tools/execute/"+SlugDownloadFile, func(w http.ResponseWriter, r *http.Request) {
		switch toolMode {
		case "nested_file":
			writeToolOK(w, "log_dl", fmt.Sprintf(`{"ok":true,"file":{"name":"doc.txt","mimetype":"text/plain","s3url":%q}}`, dlSrv.URL+"/public/SECRET_PUBLIC"))
		case "err":
			writeToolErr(w, "log_dl_err", "file_not_found", `{"ok":false,"error":"file_not_found"}`)
		case "nonobj":
			writeToolOK(w, "log_dl_no", `[]`)
		case "nourl":
			writeToolOK(w, "log_dl_nu", `{"ok":true}`)
		case "http_remote":
			writeToolOK(w, "log_dl_hr", `{"ok":true,"s3url":"http://example.com/file.txt"}`)
		case "localhost":
			localURL := strings.Replace(dlSrv.URL, "127.0.0.1", "localhost", 1)
			writeToolOK(w, "log_dl_lh", fmt.Sprintf(`{"ok":true,"filename":"doc.txt","s3url":%q}`, localURL))
		}
	})

	c := newTestClient(t, srv)

	// Validations & mandatory opt-in.
	if _, err := c.DownloadTo(context.Background(), DownloadFileRequest{AllowPublicURL: true}, &bytes.Buffer{}); err == nil {
		t.Fatal("expected error for empty file_id")
	}
	if _, err := c.DownloadTo(context.Background(), DownloadFileRequest{FileID: "F1", AllowPublicURL: true}, nil); err == nil {
		t.Fatal("expected error for nil writer")
	}
	if _, err := c.DownloadTo(context.Background(), DownloadFileRequest{FileID: "F1"}, &bytes.Buffer{}); !errors.Is(err, ErrPublicExposureRequired) {
		t.Fatalf("expected ErrPublicExposureRequired, got %v", err)
	}

	// Success preserves exact bytes and omits public URL from String()/GoString().
	var buf bytes.Buffer
	res, err := c.DownloadTo(context.Background(), DownloadFileRequest{FileID: "F1", AllowPublicURL: true}, &buf)
	if err != nil {
		t.Fatalf("DownloadTo: %v", err)
	}
	if buf.String() != fileContent || res.BytesWritten != int64(len(fileContent)) || res.Filename != "doc.txt" || res.Mimetype != "text/plain" {
		t.Fatalf("unexpected DownloadTo output: buf=%q res=%+v", buf.String(), res)
	}
	if s := fmt.Sprintf("%v %#v", res, res); strings.Contains(s, "SECRET_PUBLIC") || strings.Contains(s, "http") {
		t.Fatalf("String/GoString leaked public URL: %s", s)
	}

	// Localhost http allowed in tests; slow dst writer must NOT trigger idle timeout.
	toolMode = "localhost"
	c.downloadIdleTimeout = 50 * time.Millisecond
	sw := &slowWriter{delay: 80 * time.Millisecond}
	if _, err := c.DownloadTo(context.Background(), DownloadFileRequest{FileID: "F1", AllowPublicURL: true}, sw); err != nil {
		t.Fatalf("slow writer should not trip idle timeout: %v", err)
	}

	// Idle timeout waiting for headers.
	toolMode = "nested_file"
	setDLMode("hang_headers")
	if _, err := c.DownloadTo(context.Background(), DownloadFileRequest{FileID: "F1", AllowPublicURL: true}, &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "timed out") {
		t.Fatalf("expected header idle timeout, got %v", err)
	}

	// Idle timeout mid-body.
	setDLMode("hang_body")
	if _, err := c.DownloadTo(context.Background(), DownloadFileRequest{FileID: "F1", AllowPublicURL: true}, &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "timed out") {
		t.Fatalf("expected body idle timeout, got %v", err)
	}

	// HTTP 500 from download URL.
	c.downloadIdleTimeout = 0 // covers default fallback
	setDLMode("http500")
	if _, err := c.DownloadTo(context.Background(), DownloadFileRequest{FileID: "F1", AllowPublicURL: true}, &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "HTTP 500") {
		t.Fatalf("expected HTTP 500 error, got %v", err)
	}

	// Short write and writer error.
	setDLMode("ok")
	if _, err := c.DownloadTo(context.Background(), DownloadFileRequest{FileID: "F1", AllowPublicURL: true}, shortWriter{}); !errors.Is(err, io.ErrShortWrite) {
		t.Fatalf("expected io.ErrShortWrite, got %v", err)
	}
	if _, err := c.DownloadTo(context.Background(), DownloadFileRequest{FileID: "F1", AllowPublicURL: true}, errWriter{errors.New("disk err")}); err == nil {
		t.Fatal("expected writer error")
	}

	// Tool errors and unrecognized payloads.
	toolMode = "err"
	if _, err := c.DownloadTo(context.Background(), DownloadFileRequest{FileID: "F1", AllowPublicURL: true}, &bytes.Buffer{}); !errors.Is(err, ErrProviderAPI) {
		t.Fatalf("expected ErrProviderAPI, got %v", err)
	}
	toolMode = "nonobj"
	if _, err := c.DownloadTo(context.Background(), DownloadFileRequest{FileID: "F1", AllowPublicURL: true}, &bytes.Buffer{}); !errors.Is(err, ErrUnrecognizedResponse) {
		t.Fatalf("expected ErrUnrecognizedResponse, got %v", err)
	}
	toolMode = "nourl"
	if _, err := c.DownloadTo(context.Background(), DownloadFileRequest{FileID: "F1", AllowPublicURL: true}, &bytes.Buffer{}); !errors.Is(err, ErrUnrecognizedResponse) {
		t.Fatalf("expected ErrUnrecognizedResponse, got %v", err)
	}
	toolMode = "http_remote"
	if _, err := c.DownloadTo(context.Background(), DownloadFileRequest{FileID: "F1", AllowPublicURL: true}, &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "https") {
		t.Fatalf("expected https scheme error, got %v", err)
	}

	// Incomplete download (ContentLength > actual bytes) and transport read error.
	c.transferClient = &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode:    http.StatusOK,
				ContentLength: 100,
				Body:          io.NopCloser(strings.NewReader("short")),
			}, nil
		}),
	}
	if _, err := c.streamDownloadURL(context.Background(), "https://files.slack.com/f", &bytes.Buffer{}); !errors.Is(err, ErrIncompleteDownload) {
		t.Fatalf("expected ErrIncompleteDownload, got %v", err)
	}

	c.transferClient = &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(errReader{errors.New("stream broken")}),
			}, nil
		}),
	}
	if _, err := c.streamDownloadURL(context.Background(), "https://files.slack.com/f", &bytes.Buffer{}); err == nil {
		t.Fatal("expected stream read error")
	}

	c.transferClient = &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			return nil, errors.New("dial failed")
		}),
	}
	if _, err := c.streamDownloadURL(context.Background(), "https://files.slack.com/f", &bytes.Buffer{}); err == nil {
		t.Fatal("expected dial error")
	}

	if _, err := c.streamDownloadURL(context.Background(), "https://files.slack.com/\x7f", &bytes.Buffer{}); err == nil {
		t.Fatal("expected invalid URL request build error")
	}
}
