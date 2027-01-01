package mautic

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

// blockingReader blocks forever in Read until unblock is closed.
type blockingReader struct {
	// unblock releases blocked Read calls when closed.
	unblock chan struct{}
}

// Read blocks until b.unblock is closed.
func (b *blockingReader) Read(_ []byte) (int, error) {
	<-b.unblock
	return 0, io.EOF
}

// slowChunkReader delivers chunks with a delay between reads to test idle timeout reset.
type slowChunkReader struct {
	// chunks holds the payload chunks to emit sequentially.
	chunks []string
	// delay is the pause before delivering each chunk.
	delay time.Duration
	// idx tracks the next chunk index.
	idx int
}

// Read sleeps for s.delay and returns the next chunk.
func (s *slowChunkReader) Read(p []byte) (int, error) {
	if s.idx >= len(s.chunks) {
		return 0, io.EOF
	}
	time.Sleep(s.delay)
	n := copy(p, s.chunks[s.idx])
	s.idx++
	return n, nil
}

// TestMultipartUploadSecurityAndCancel verifies header sanitization, cancel responsiveness, and AcceptedWriteError.
func TestMultipartUploadSecurityAndCancel(t *testing.T) {
	var gotContentType string
	var gotContentDisp string
	var gotSubDir string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mr, err := r.MultipartReader()
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		for {
			part, err := mr.NextPart()
			if err == io.EOF {
				break
			}
			if err != nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			if part.FormName() == "subDir" {
				b, _ := io.ReadAll(part)
				gotSubDir = string(b)
				continue
			}
			gotContentType = part.Header.Get("Content-Type")
			gotContentDisp = part.Header.Get("Content-Disposition")
			_, _ = io.Copy(io.Discard, part)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"file":{"name":"ação \"teste\".png","link":"https://mautic.example/media/a.png"}}`))
	}))
	defer srv.Close()

	c, err := NewClient(WithBaseURL(srv.URL), WithAuth(BearerAuth(NewSecret("tok"))))
	if err != nil {
		t.Fatal(err)
	}

	// Accents and quotes in filename + extra field + explicit ContentType.
	res, _, err := c.Files.Upload(context.Background(), FileDirImages, UploadInput{
		Filename:    `ação "teste".png`,
		ContentType: "image/png",
		Body:        strings.NewReader("png-bytes"),
		Fields:      map[string]string{"subDir": "campaigns"},
	})
	if err != nil {
		t.Fatalf("Upload: %v", err)
	}
	if res.File.Link == "" || gotContentType != "image/png" || gotSubDir != "campaigns" {
		t.Fatalf("unexpected upload result: res=%+v ct=%q subDir=%q", res, gotContentType, gotSubDir)
	}
	if !strings.Contains(gotContentDisp, "filename=") {
		t.Fatalf("unexpected Content-Disposition: %q", gotContentDisp)
	}

	// Header injection in ContentType (CRLF) MUST be rejected before sending.
	if _, _, err := c.Files.Upload(context.Background(), FileDirImages, UploadInput{
		Filename:    "a.png",
		ContentType: "image/png\r\nX-Injected: yes",
		Body:        strings.NewReader("x"),
	}); err == nil {
		t.Fatal("expected error for CRLF in ContentType")
	}
	if _, _, err := c.Files.Upload(context.Background(), FileDirImages, UploadInput{
		Filename:    "a.png",
		ContentType: "not a valid media type///",
		Body:        strings.NewReader("x"),
	}); err == nil {
		t.Fatal("expected error for invalid media type")
	}

	// Control characters in Filename and Fields MUST be rejected.
	if _, _, err := c.Files.Upload(context.Background(), FileDirImages, UploadInput{
		Filename: "bad\r\nname.png",
		Body:     strings.NewReader("x"),
	}); err == nil {
		t.Fatal("expected error for control char in filename")
	}
	if _, _, err := c.Files.Upload(context.Background(), FileDirImages, UploadInput{
		Filename: "ok.png",
		Body:     strings.NewReader("x"),
		Fields:   map[string]string{"k": "bad\nval"},
	}); err == nil {
		t.Fatal("expected error for control char in form field")
	}
	if _, _, err := c.Files.Upload(context.Background(), FileDirImages, UploadInput{Filename: "ok.png"}); err == nil {
		t.Fatal("expected error for nil body")
	}
	if _, _, err := c.Files.Upload(context.Background(), FileDirImages, UploadInput{Filename: "ok.png", Body: strings.NewReader("x"), IdleTimeout: -1}); err == nil {
		t.Fatal("expected error for negative idle timeout")
	}
	if _, _, err := c.Files.Upload(nil, FileDirImages, UploadInput{Filename: "ok.png", Body: strings.NewReader("x")}); err == nil { //nolint:staticcheck // testing nil ctx
		t.Fatal("expected error for nil ctx")
	}

	// Cancel returns immediately even when Body.Read is blocked forever!
	synctest.Test(t, func(t *testing.T) {
		br := &blockingReader{unblock: make(chan struct{})}
		defer close(br.unblock)

		hc := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			done := make(chan error, 1)
			go func() {
				_, err := io.Copy(io.Discard, req.Body)
				done <- err
			}()
			select {
			case <-req.Context().Done():
				return nil, req.Context().Err()
			case err := <-done:
				return nil, err
			}
		})}
		c2, _ := NewClient(WithBaseURL("https://mautic.example"), WithHTTPClient(hc))
		ctx, cancel := context.WithCancel(context.Background())
		go func() {
			time.Sleep(50 * time.Millisecond)
			cancel()
		}()
		_, _, err := c2.Files.Upload(ctx, FileDirImages, UploadInput{
			Filename:    "stuck.bin",
			Body:        br,
			IdleTimeout: 5 * time.Second,
		})
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("blocked upload cancel err = %v, want context.Canceled", err)
		}
	})

	// Upload accepted with unreadable 2xx response returns AcceptedWriteError.
	for _, tc := range []struct {
		name string
		body string
		code int
	}{
		{"empty", "", http.StatusCreated},
		{"bad json", "{bad", http.StatusCreated},
		{"too large", strings.Repeat("x", 200), http.StatusCreated},
		{"http 500", `{"errors":[{"code":500,"message":"err"}]}`, http.StatusInternalServerError},
	} {
		hc := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			_, _ = io.Copy(io.Discard, req.Body)
			return &http.Response{
				StatusCode: tc.code,
				Header:     http.Header{"X-Request-Id": {"up-1"}},
				Body:       ioNopCloser(tc.body),
			}, nil
		})}
		c3, _ := NewClient(WithBaseURL("https://mautic.example"), WithHTTPClient(hc), WithMaxResponseBytes(50))
		_, meta, err := c3.Files.Upload(context.Background(), FileDirImages, UploadInput{
			Filename: "f.bin",
			Body:     strings.NewReader("ok"),
		})
		if tc.code >= 500 {
			if !errors.Is(err, ErrServer) {
				t.Fatalf("%s: err = %v, want ErrServer", tc.name, err)
			}
		} else if !errors.Is(err, ErrAcceptedWriteResponse) || meta == nil || meta.RequestID != "up-1" {
			t.Fatalf("%s: err = %v meta = %+v, want ErrAcceptedWriteResponse", tc.name, err, meta)
		}
	}

	// Auth failure on upload.
	cBadAuth, _ := NewClient(WithBaseURL("https://mautic.example"), WithAuth(BearerAuth(Secret{})))
	if _, _, err := cBadAuth.Files.Upload(context.Background(), FileDirImages, UploadInput{
		Filename: "f.bin",
		Body:     strings.NewReader("ok"),
	}); err == nil {
		t.Fatal("expected auth error on upload")
	}
}

// TestStreamDownloadLimitsAndIdleTimeout verifies MaxBytes and idle timeout reset during downloads.
func TestStreamDownloadLimitsAndIdleTimeout(t *testing.T) {
	// Per-call MaxBytes enforces ErrResponseTooLarge.
	hc := &http.Client{Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": {"application/zip"}},
			Body:       ioNopCloser("0123456789ABCDEF"),
		}, nil
	})}
	c, _ := NewClient(WithBaseURL("https://mautic.example"), WithHTTPClient(hc))

	var buf bytes.Buffer
	n, _, err := c.Themes.Download(context.Background(), "blank", &buf, DownloadOptions{MaxBytes: 8})
	if !errors.Is(err, ErrResponseTooLarge) || n != 8 {
		t.Fatalf("Download MaxBytes = (%d, %v), want (8, ErrResponseTooLarge)", n, err)
	}

	// Validation errors.
	if _, _, err := c.Themes.Download(nil, "blank", &buf, DownloadOptions{}); err == nil { //nolint:staticcheck // testing nil ctx
		t.Fatal("expected error for nil ctx")
	}
	if _, _, err := c.Themes.Download(context.Background(), "blank", nil, DownloadOptions{}); err == nil {
		t.Fatal("expected error for nil writer")
	}
	if _, _, err := c.Themes.Download(context.Background(), "blank", &buf, DownloadOptions{MaxBytes: -1}); err == nil {
		t.Fatal("expected error for negative MaxBytes")
	}
	if _, _, err := c.Themes.Download(context.Background(), "blank", &buf, DownloadOptions{IdleTimeout: -1}); err == nil {
		t.Fatal("expected error for negative IdleTimeout")
	}

	// HTTP error status on download.
	hcErr := &http.Client{Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusNotFound,
			Header:     http.Header{},
			Body:       ioNopCloser(`{"errors":[{"code":404,"message":"theme missing"}]}`),
		}, nil
	})}
	cErr, _ := NewClient(WithBaseURL("https://mautic.example"), WithHTTPClient(hcErr))
	if _, _, err := cErr.Themes.Download(context.Background(), "missing", &buf, DownloadOptions{}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("download 404 err = %v, want ErrNotFound", err)
	}

	// Idle timeout resets on every chunk (total transfer 3*400ms = 1.2s > 600ms idle timeout succeeds!).
	synctest.Test(t, func(t *testing.T) {
		hcSlow := &http.Client{Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{},
				Body:       io.NopCloser(&slowChunkReader{chunks: []string{"aaa", "bbb", "ccc"}, delay: 400 * time.Millisecond}),
			}, nil
		})}
		cSlow, _ := NewClient(WithBaseURL("https://mautic.example"), WithHTTPClient(hcSlow))
		var out bytes.Buffer
		written, _, err := cSlow.Themes.Download(context.Background(), "blank", &out, DownloadOptions{
			IdleTimeout: 600 * time.Millisecond,
		})
		if err != nil || written != 9 || out.String() != "aaabbbccc" {
			t.Fatalf("slow chunked download failed: written=%d out=%q err=%v", written, out.String(), err)
		}
	})

	// Idle timeout fires when stream stalls longer than IdleTimeout.
	synctest.Test(t, func(t *testing.T) {
		hcStall := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			<-req.Context().Done()
			return nil, req.Context().Err()
		})}
		cStall, _ := NewClient(WithBaseURL("https://mautic.example"), WithHTTPClient(hcStall))
		var out bytes.Buffer
		_, _, err := cStall.Themes.Download(context.Background(), "blank", &out, DownloadOptions{
			IdleTimeout: 200 * time.Millisecond,
		})
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("stalled download err = %v, want DeadlineExceeded", err)
		}
	})

	// Auth error on download.
	cBadAuth, _ := NewClient(WithBaseURL("https://mautic.example"), WithAuth(BearerAuth(Secret{})))
	if _, _, err := cBadAuth.Themes.Download(context.Background(), "blank", &buf, DownloadOptions{}); err == nil {
		t.Fatal("expected auth error on download")
	}
}

// stallingAfterFirstChunkReader emits one initial chunk so the HTTP request
// begins streaming over the wire, then blocks forever until unblock is closed.
type stallingAfterFirstChunkReader struct {
	// sentFirst tracks whether the initial chunk was already delivered.
	sentFirst bool
	// unblock releases the blocked Read call when closed.
	unblock chan struct{}
}

// Read returns an initial payload chunk once, then blocks until unblock closes.
func (s *stallingAfterFirstChunkReader) Read(p []byte) (int, error) {
	if !s.sentFirst {
		s.sentFirst = true
		return copy(p, "initial-upload-chunk"), nil
	}
	<-s.unblock
	return 0, io.EOF
}

// TestMultipartUploadCancelAfterBodyStarted verifies that canceling ctx after
// the fake server has already received the start of the multipart body
// immediately unblocks Upload even when UploadInput.Body.Read remains stalled.
func TestMultipartUploadCancelAfterBodyStarted(t *testing.T) {
	bodyStarted := make(chan struct{})
	serverRelease := make(chan struct{})
	serverDone := make(chan struct{})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer close(serverDone)
		buf := make([]byte, 64)
		if n, _ := r.Body.Read(buf); n > 0 {
			close(bodyStarted)
		}
		select {
		case <-r.Context().Done():
		case <-serverRelease:
		}
	}))
	defer func() {
		close(serverRelease)
		srv.CloseClientConnections()
		srv.Close()
		<-serverDone
	}()

	c, err := NewClient(WithBaseURL(srv.URL), WithAuth(BearerAuth(NewSecret("tok"))))
	if err != nil {
		t.Fatal(err)
	}

	reader := &stallingAfterFirstChunkReader{unblock: make(chan struct{})}
	defer close(reader.unblock)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	errCh := make(chan error, 1)
	go func() {
		_, _, uploadErr := c.Files.Upload(ctx, FileDirImages, UploadInput{
			Filename:    "stalled.bin",
			ContentType: "application/octet-stream",
			Body:        reader,
			IdleTimeout: 30 * time.Second,
		})
		errCh <- uploadErr
	}()

	select {
	case <-bodyStarted:
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for fake server to receive start of upload body")
	}

	cancel()

	select {
	case uploadErr := <-errCh:
		if !errors.Is(uploadErr, context.Canceled) {
			t.Fatalf("Upload err = %v, want context.Canceled", uploadErr)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Upload deadlocked after context cancellation with stalled reader")
	}
}

// TestMultipartUploadIdleTimeoutAfterBodyStarted verifies that IdleTimeout
// immediately unblocks Upload after the fake server receives the start of the
// multipart body and UploadInput.Body.Read stalls.
func TestMultipartUploadIdleTimeoutAfterBodyStarted(t *testing.T) {
	bodyStarted := make(chan struct{})
	serverRelease := make(chan struct{})
	serverDone := make(chan struct{})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer close(serverDone)
		buf := make([]byte, 64)
		if n, _ := r.Body.Read(buf); n > 0 {
			close(bodyStarted)
		}
		select {
		case <-r.Context().Done():
		case <-serverRelease:
		}
	}))
	defer func() {
		close(serverRelease)
		srv.CloseClientConnections()
		srv.Close()
		<-serverDone
	}()

	c, err := NewClient(WithBaseURL(srv.URL), WithAuth(BearerAuth(NewSecret("tok"))))
	if err != nil {
		t.Fatal(err)
	}

	reader := &stallingAfterFirstChunkReader{unblock: make(chan struct{})}
	defer close(reader.unblock)

	errCh := make(chan error, 1)
	go func() {
		_, _, uploadErr := c.Files.Upload(context.Background(), FileDirImages, UploadInput{
			Filename:    "idle.bin",
			ContentType: "application/octet-stream",
			Body:        reader,
			IdleTimeout: 30 * time.Millisecond,
		})
		errCh <- uploadErr
	}()

	select {
	case <-bodyStarted:
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for fake server to receive start of upload body")
	}

	select {
	case uploadErr := <-errCh:
		if !errors.Is(uploadErr, context.DeadlineExceeded) {
			t.Fatalf("Upload err = %v, want context.DeadlineExceeded", uploadErr)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Upload deadlocked after IdleTimeout with stalled reader")
	}
}
