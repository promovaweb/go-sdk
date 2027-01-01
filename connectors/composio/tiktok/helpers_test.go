package tiktok

import (
	"bytes"
	"context"
	"crypto/md5" //nolint:gosec // Matches Composio Files.RequestUpload MD5 contract in tests.
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

// boolPtr returns a pointer to v for optional boolean parameters in tests.
func boolPtr(v bool) *bool { return &v }

// int64Ptr returns a pointer to v for optional integer parameters in tests.
func int64Ptr(v int64) *int64 { return &v }

// errReader fails on Read.
type errReader struct {
	// err is returned on every Read call.
	err error
}

// Read always returns e.err.
func (e errReader) Read([]byte) (int, error) { return 0, e.err }

// scriptedSeeker simulates Seek/Read failures on an io.ReadSeeker.
type scriptedSeeker struct {
	// data holds the in-memory bytes served by Read.
	data []byte
	// pos tracks the current read offset.
	pos int
	// failSeekAt fails the Nth Seek call when positive.
	failSeekAt int
	// seekCount counts Seek calls made so far.
	seekCount int
	// failRead is returned by Read when non-nil.
	failRead error
}

// Read serves bytes from s.data or returns s.failRead.
func (s *scriptedSeeker) Read(p []byte) (int, error) {
	if s.failRead != nil {
		return 0, s.failRead
	}
	if s.pos >= len(s.data) {
		return 0, io.EOF
	}
	n := copy(p, s.data[s.pos:])
	s.pos += n
	return n, nil
}

// Seek updates s.pos or fails on the configured seek attempt.
func (s *scriptedSeeker) Seek(offset int64, whence int) (int64, error) {
	s.seekCount++
	if s.failSeekAt > 0 && s.seekCount == s.failSeekAt {
		return 0, errors.New("seek failed")
	}
	var next int64
	switch whence {
	case io.SeekStart:
		next = offset
	case io.SeekCurrent:
		next = int64(s.pos) + offset
	case io.SeekEnd:
		next = int64(len(s.data)) + offset
	}
	s.pos = int(next)
	return next, nil
}

// nonSeeker wraps an io.Reader so it does not implement io.ReadSeeker.
type nonSeeker struct {
	// r is the underlying reader.
	r io.Reader
}

// Read delegates to n.r.Read.
func (n nonSeeker) Read(p []byte) (int, error) { return n.r.Read(p) }

// TestUploadVideoStreamValidations verifies input validation for UploadVideoStream.
func TestUploadVideoStreamValidations(t *testing.T) {
	t.Parallel()

	c := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	})
	ctx := context.Background()

	cases := []struct {
		name    string
		in      UploadVideoStreamInput
		wantErr error
	}{
		{"empty filename", UploadVideoStreamInput{MIMEType: "video/mp4", Body: strings.NewReader("x")}, nil},
		{"control filename", UploadVideoStreamInput{FileName: "a\nb.mp4", MIMEType: "video/mp4", Body: strings.NewReader("x")}, nil},
		{"empty mime", UploadVideoStreamInput{FileName: "a.mp4", Body: strings.NewReader("x")}, nil},
		{"nil body", UploadVideoStreamInput{FileName: "a.mp4", MIMEType: "video/mp4"}, nil},
		{"negative content length", UploadVideoStreamInput{FileName: "a.mp4", MIMEType: "video/mp4", Body: strings.NewReader("x"), ContentLength: int64Ptr(-1)}, nil},
		{"chunk too small", UploadVideoStreamInput{FileName: "a.mp4", MIMEType: "video/mp4", Body: strings.NewReader("x"), ChunkSizeBytes: int64Ptr(1024)}, nil},
		{"chunk too large", UploadVideoStreamInput{FileName: "a.mp4", MIMEType: "video/mp4", Body: strings.NewReader("x"), ChunkSizeBytes: int64Ptr(MaxChunkSizeBytes + 1)}, nil},
		{"draft rejects privacy", UploadVideoStreamInput{FileName: "a.mp4", MIMEType: "video/mp4", Body: strings.NewReader("x"), PrivacyLevel: PrivacySelfOnly}, nil},
		{"draft rejects caption", UploadVideoStreamInput{FileName: "a.mp4", MIMEType: "video/mp4", Body: strings.NewReader("x"), Caption: "hi"}, nil},
		{"draft rejects toggles", UploadVideoStreamInput{FileName: "a.mp4", MIMEType: "video/mp4", Body: strings.NewReader("x"), DisableDuet: boolPtr(true)}, nil},
		{"publish invalid privacy", UploadVideoStreamInput{FileName: "a.mp4", MIMEType: "video/mp4", Body: strings.NewReader("x"), Publish: true, PrivacyLevel: "EVERYONE"}, ErrInvalidPrivacyLevel},
		{"publish caption too long utf16", UploadVideoStreamInput{FileName: "a.mp4", MIMEType: "video/mp4", Body: strings.NewReader("x"), Publish: true, PrivacyLevel: PrivacySelfOnly, Caption: strings.Repeat("🔥", MaxCaptionUTF16/2+1)}, nil},
		{"publish negative cover ms", UploadVideoStreamInput{FileName: "a.mp4", MIMEType: "video/mp4", Body: strings.NewReader("x"), Publish: true, PrivacyLevel: PrivacySelfOnly, VideoCoverTimestampMS: int64Ptr(-10)}, nil},
	}

	for _, tc := range cases {
		_, err := c.UploadVideoStream(ctx, tc.in)
		if err == nil {
			t.Fatalf("%s: expected error", tc.name)
		}
		if tc.wantErr != nil && !errors.Is(err, tc.wantErr) {
			t.Fatalf("%s: err = %v, want %v", tc.name, err, tc.wantErr)
		}
	}
}

// TestUploadVideoStreamDraftAndDirectPost verifies draft and direct-post video upload flows.
func TestUploadVideoStreamDraftAndDirectPost(t *testing.T) {
	t.Parallel()

	var uploadedBytes []byte
	storageSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		b, _ := io.ReadAll(r.Body)
		uploadedBytes = b
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(storageSrv.Close)

	var lastArgs map[string]any
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.Contains(r.URL.Path, "/files/upload/request"):
			_, _ = fmt.Fprintf(w, `{"key":"s3/tiktok/video.mp4","new_presigned_url":%q}`, storageSrv.URL+"/put")
		case strings.HasSuffix(r.URL.Path, SlugQueryCreatorInfo):
			_, _ = w.Write([]byte(`{"successful":true,"data":{"privacy_level_options":["SELF_ONLY","FOLLOWER_OF_CREATOR"]},"log_id":"log_creator"}`))
		case strings.HasSuffix(r.URL.Path, SlugUploadVideo):
			var body struct {
				Arguments map[string]any `json:"arguments"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			lastArgs = body.Arguments
			_, _ = w.Write([]byte(`{"successful":true,"data":{"data":{"publish_id":"v_pub_123"}},"log_id":"log_upload"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	// 1. Draft upload via non-seeker stream (spools to temp file, sends explicit publish: false).
	videoData := []byte("fake-mp4-stream-payload")
	res, err := c.UploadVideoStream(context.Background(), UploadVideoStreamInput{
		FileName: "clip.mp4",
		MIMEType: "video/mp4",
		Body:     nonSeeker{r: bytes.NewReader(videoData)},
	})
	if err != nil {
		t.Fatalf("draft UploadVideoStream failed: %v", err)
	}
	if res.PublishID != "v_pub_123" || res.Published || res.LogID != "log_upload" || res.S3Key != "s3/tiktok/video.mp4" {
		t.Fatalf("unexpected draft result: %+v", res)
	}
	if !bytes.Equal(uploadedBytes, videoData) {
		t.Fatalf("uploaded bytes mismatch: got %q", string(uploadedBytes))
	}
	if pubVal, ok := lastArgs["publish"].(bool); !ok || pubVal {
		t.Fatalf("expected explicit publish=false in draft mode, got %v", lastArgs["publish"])
	}
	if strings.Contains(res.String(), "response_data") || res.GoString() != res.String() {
		t.Fatalf("unexpected String/GoString: %q", res.String())
	}

	// 2. Direct post with seeker + explicit MD5 + verbatim caption with leading/trailing spaces.
	sum := md5.Sum(videoData) //nolint:gosec // Test MD5 matches Composio upload contract.
	caption := "  Launch clip 🚀  "
	res2, err := c.UploadVideoStream(context.Background(), UploadVideoStreamInput{
		FileName:              "clip.mp4",
		MIMEType:              "video/mp4",
		Body:                  bytes.NewReader(videoData),
		ContentLength:         int64Ptr(int64(len(videoData))),
		MD5:                   hex.EncodeToString(sum[:]),
		Publish:               true,
		PrivacyLevel:          PrivacySelfOnly,
		Caption:               caption,
		IsAIGC:                boolPtr(true),
		DisableDuet:           boolPtr(true),
		DisableStitch:         boolPtr(false),
		DisableComment:        boolPtr(false),
		BrandContentToggle:    boolPtr(false),
		BrandOrganicToggle:    boolPtr(true),
		VideoCoverTimestampMS: int64Ptr(1000),
		ChunkSizeBytes:        int64Ptr(MinChunkSizeBytes),
	})
	if err != nil {
		t.Fatalf("direct UploadVideoStream failed: %v", err)
	}
	if !res2.Published || len(res2.LogIDs) != 2 || len(res2.Raws) != 2 {
		t.Fatalf("expected 2 LogIDs and 2 Raws, got %+v", res2)
	}
	if lastArgs["caption"] != caption {
		t.Fatalf("caption was trimmed: got %q, want %q", lastArgs["caption"], caption)
	}

	// 3. Direct post with seeker without MD5.
	res3, err := c.UploadVideoStream(context.Background(), UploadVideoStreamInput{
		FileName:     "clip.mp4",
		MIMEType:     "video/mp4",
		Body:         bytes.NewReader(videoData),
		Publish:      true,
		PrivacyLevel: PrivacyFollowerOfCreator,
	})
	if err != nil || res3.PublishID != "v_pub_123" {
		t.Fatalf("seeker without MD5 failed: res=%+v err=%v", res3, err)
	}

	// 4. Direct post rejected when creator does not allow PUBLIC_TO_EVERYONE.
	res4, err := c.UploadVideoStream(context.Background(), UploadVideoStreamInput{
		FileName:     "clip.mp4",
		MIMEType:     "video/mp4",
		Body:         bytes.NewReader(videoData),
		Publish:      true,
		PrivacyLevel: PrivacyPublicToEveryone,
	})
	if !errors.Is(err, ErrPrivacyLevelNotAllowed) || res4.LogID != "log_creator" {
		t.Fatalf("expected ErrPrivacyLevelNotAllowed with creator log_id, got res=%+v err=%v", res4, err)
	}
}

// TestUploadVideoStreamErrorPaths verifies error handling during video upload preparation and execution.
func TestUploadVideoStreamErrorPaths(t *testing.T) {
	t.Parallel()

	t.Run("creator info errors and unrecognized shapes", func(t *testing.T) {
		t.Parallel()
		for _, body := range []string{
			`{"successful":false,"error":"forbidden","data":{"code":403},"log_id":"log_c1"}`,
			`{"successful":true,"data":"not-json","log_id":"log_c2"}`,
			`{"successful":true,"data":{"creator_username":"u"},"log_id":"log_c3"}`,
			`{"successful":true,"data":{"privacy_level_options":"bad"},"log_id":"log_c4"}`,
		} {
			c := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(body))
			})
			_, err := c.UploadVideoStream(context.Background(), UploadVideoStreamInput{
				FileName: "a.mp4", MIMEType: "video/mp4", Body: strings.NewReader("abc"), Publish: true, PrivacyLevel: PrivacySelfOnly,
			})
			if err == nil {
				t.Fatalf("expected error for body %s", body)
			}
		}
	})

	t.Run("stream preparation errors", func(t *testing.T) {
		t.Parallel()
		c := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
		ctx := context.Background()

		// Seeker with MD5: empty, mismatch, seek-end error, rewind error.
		if _, err := c.UploadVideoStream(ctx, UploadVideoStreamInput{FileName: "a.mp4", MIMEType: "video/mp4", Body: bytes.NewReader(nil), MD5: "abc"}); err == nil {
			t.Fatal("expected empty seeker+md5 error")
		}
		if _, err := c.UploadVideoStream(ctx, UploadVideoStreamInput{FileName: "a.mp4", MIMEType: "video/mp4", Body: bytes.NewReader([]byte("ab")), MD5: "abc", ContentLength: int64Ptr(5)}); err == nil {
			t.Fatal("expected mismatch seeker+md5 error")
		}
		if _, err := c.UploadVideoStream(ctx, UploadVideoStreamInput{FileName: "a.mp4", MIMEType: "video/mp4", Body: &scriptedSeeker{data: []byte("ab"), failSeekAt: 2}, MD5: "abc"}); err == nil {
			t.Fatal("expected seek-end error")
		}
		if _, err := c.UploadVideoStream(ctx, UploadVideoStreamInput{FileName: "a.mp4", MIMEType: "video/mp4", Body: &scriptedSeeker{data: []byte("ab"), failSeekAt: 3}, MD5: "abc"}); err == nil {
			t.Fatal("expected rewind error with md5")
		}

		// Seeker without MD5: empty, mismatch, read error, rewind error.
		if _, err := c.UploadVideoStream(ctx, UploadVideoStreamInput{FileName: "a.mp4", MIMEType: "video/mp4", Body: bytes.NewReader(nil)}); err == nil {
			t.Fatal("expected empty seeker error")
		}
		if _, err := c.UploadVideoStream(ctx, UploadVideoStreamInput{FileName: "a.mp4", MIMEType: "video/mp4", Body: bytes.NewReader([]byte("ab")), ContentLength: int64Ptr(9)}); err == nil {
			t.Fatal("expected mismatch seeker error")
		}
		if _, err := c.UploadVideoStream(ctx, UploadVideoStreamInput{FileName: "a.mp4", MIMEType: "video/mp4", Body: &scriptedSeeker{data: []byte("ab"), failRead: errors.New("boom")}}); err == nil {
			t.Fatal("expected read error on seeker")
		}
		if _, err := c.UploadVideoStream(ctx, UploadVideoStreamInput{FileName: "a.mp4", MIMEType: "video/mp4", Body: &scriptedSeeker{data: []byte("ab"), failSeekAt: 2}}); err == nil {
			t.Fatal("expected rewind error without md5")
		}

		// Non-seeker: read error, empty, mismatch, seekTempFile error.
		if _, err := c.UploadVideoStream(ctx, UploadVideoStreamInput{FileName: "a.mp4", MIMEType: "video/mp4", Body: nonSeeker{r: errReader{err: errors.New("read fail")}}}); err == nil {
			t.Fatal("expected spool read error")
		}
		if _, err := c.UploadVideoStream(ctx, UploadVideoStreamInput{FileName: "a.mp4", MIMEType: "video/mp4", Body: nonSeeker{r: bytes.NewReader(nil)}}); err == nil {
			t.Fatal("expected spool empty error")
		}
		if _, err := c.UploadVideoStream(ctx, UploadVideoStreamInput{FileName: "a.mp4", MIMEType: "video/mp4", Body: nonSeeker{r: bytes.NewReader([]byte("ab"))}, ContentLength: int64Ptr(99)}); err == nil {
			t.Fatal("expected spool mismatch error")
		}
		c.seekTempFile = func(*os.File) error { return errors.New("temp seek fail") }
		if _, err := c.UploadVideoStream(ctx, UploadVideoStreamInput{FileName: "a.mp4", MIMEType: "video/mp4", Body: nonSeeker{r: bytes.NewReader([]byte("ab"))}}); err == nil {
			t.Fatal("expected temp seek error")
		}
	})

	t.Run("storage and tool response errors", func(t *testing.T) {
		t.Parallel()
		putSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/fail" {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			w.WriteHeader(http.StatusOK)
		}))
		t.Cleanup(putSrv.Close)

		cases := []struct {
			name       string
			uploadResp string
			uploadCode int
			toolResp   string
			wantErr    error
		}{
			{"request upload http error", `{"error":"bad"}`, http.StatusInternalServerError, "", nil},
			{"missing key", `{"new_presigned_url":"` + putSrv.URL + `/ok"}`, http.StatusOK, "", ErrMissingResultField},
			{"missing presigned url", `{"key":"k"}`, http.StatusOK, "", ErrMissingResultField},
			{"put presigned error", `{"key":"k","new_presigned_url":"` + putSrv.URL + `/fail"}`, http.StatusOK, "", nil},
			{"tool error", `{"key":"k","new_presigned_url":"` + putSrv.URL + `/ok"}`, http.StatusOK, `{"successful":false,"error":"rate limit","data":{"code":429},"log_id":"log_e"}`, ErrProviderAPI},
			{"unrecognized response", `{"key":"k","new_presigned_url":"` + putSrv.URL + `/ok"}`, http.StatusOK, `{"successful":true,"data":"oops","log_id":"log_u"}`, ErrUnrecognizedResponse},
			{"missing publish_id", `{"key":"k","new_presigned_url":"` + putSrv.URL + `/ok"}`, http.StatusOK, `{"successful":true,"data":{"ok":true},"log_id":"log_m"}`, ErrMissingResultField},
		}

		for _, tc := range cases {
			c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				if strings.Contains(r.URL.Path, "/files/upload/request") {
					w.WriteHeader(tc.uploadCode)
					_, _ = w.Write([]byte(tc.uploadResp))
					return
				}
				_, _ = w.Write([]byte(tc.toolResp))
			})
			_, err := c.UploadVideoStream(context.Background(), UploadVideoStreamInput{
				FileName: "a.mp4", MIMEType: "video/mp4", Body: strings.NewReader("video"),
			})
			if err == nil {
				t.Fatalf("%s: expected error", tc.name)
			}
			if tc.wantErr != nil && !errors.Is(err, tc.wantErr) {
				t.Fatalf("%s: err = %v, want %v", tc.name, err, tc.wantErr)
			}
		}
	})
}

// TestUploadVideoStreamTempDirError verifies temp spool file creation failures across OS temp env vars.
func TestUploadVideoStreamTempDirError(t *testing.T) {
	// Not parallel because it mutates temp dir env vars (Windows-safe: TMPDIR, TMP, TEMP).
	badDir := t.TempDir() + "/does-not-exist/sub"
	t.Setenv("TMPDIR", badDir)
	t.Setenv("TMP", badDir)
	t.Setenv("TEMP", badDir)

	c := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	_, err := c.UploadVideoStream(context.Background(), UploadVideoStreamInput{
		FileName: "a.mp4", MIMEType: "video/mp4", Body: nonSeeker{r: strings.NewReader("video")},
	})
	if err == nil {
		t.Fatal("expected temp file creation error")
	}
}

// TestPublishPhotos verifies validation, draft upload, and direct posting for PublishPhotos.
func TestPublishPhotos(t *testing.T) {
	t.Parallel()

	var lastArgs map[string]any
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasSuffix(r.URL.Path, SlugQueryCreatorInfo):
			_, _ = w.Write([]byte(`{"successful":true,"data":{"privacy_level_options":["SELF_ONLY"]},"log_id":"log_ci"}`))
		case strings.HasSuffix(r.URL.Path, SlugPublishPhoto):
			var body struct {
				Arguments map[string]any `json:"arguments"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			lastArgs = body.Arguments
			_, _ = w.Write([]byte(`{"successful":true,"data":{"publish_id":"p_pub_1"},"log_id":"log_photo"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})
	ctx := context.Background()

	// Validation errors.
	if _, err := c.PublishPhotos(ctx, PublishPhotosInput{}); err == nil {
		t.Fatal("expected error for 0 photos")
	}
	tooMany := make([]string, MaxPhotoImages+1)
	for i := range tooMany {
		tooMany[i] = "https://example.com/p.jpg"
	}
	if _, err := c.PublishPhotos(ctx, PublishPhotosInput{PhotoURLs: tooMany}); err == nil {
		t.Fatal("expected error for > 35 photos")
	}
	for _, badURL := range []string{"", "http://example.com/a.jpg", "ftp://example.com/a.jpg", "https://example.com/a\nb.jpg", "://bad"} {
		if _, err := c.PublishPhotos(ctx, PublishPhotosInput{PhotoURLs: []string{badURL}}); !errors.Is(err, ErrInvalidPhotoURL) {
			t.Fatalf("url %q: err = %v, want ErrInvalidPhotoURL", badURL, err)
		}
	}
	if _, err := c.PublishPhotos(ctx, PublishPhotosInput{PhotoURLs: []string{"https://example.com/1.jpg"}, CoverIndex: -1}); err == nil {
		t.Fatal("expected error for negative cover index")
	}
	if _, err := c.PublishPhotos(ctx, PublishPhotosInput{PhotoURLs: []string{"https://example.com/1.jpg"}, CoverIndex: 1}); err == nil {
		t.Fatal("expected error for out-of-range cover index")
	}
	if _, err := c.PublishPhotos(ctx, PublishPhotosInput{PhotoURLs: []string{"https://example.com/1.jpg"}, Title: strings.Repeat("🔥", MaxPhotoTitleUTF16/2+1)}); err == nil {
		t.Fatal("expected error for long title")
	}
	if _, err := c.PublishPhotos(ctx, PublishPhotosInput{PhotoURLs: []string{"https://example.com/1.jpg"}, Description: strings.Repeat("a", MaxPhotoDescriptionUTF16+1)}); err == nil {
		t.Fatal("expected error for long description")
	}
	if _, err := c.PublishPhotos(ctx, PublishPhotosInput{PhotoURLs: []string{"https://example.com/1.jpg"}, Mode: "INVALID"}); !errors.Is(err, ErrInvalidPhotoMode) {
		t.Fatalf("expected ErrInvalidPhotoMode, got %v", err)
	}
	if _, err := c.PublishPhotos(ctx, PublishPhotosInput{PhotoURLs: []string{"https://example.com/1.jpg"}, PrivacyLevel: PrivacySelfOnly}); err == nil {
		t.Fatal("expected error for direct-post option in default MEDIA_UPLOAD mode")
	}
	if _, err := c.PublishPhotos(ctx, PublishPhotosInput{PhotoURLs: []string{"https://example.com/1.jpg"}, Mode: PhotoModeDirectPost, PrivacyLevel: "BAD"}); !errors.Is(err, ErrInvalidPrivacyLevel) {
		t.Fatalf("expected ErrInvalidPrivacyLevel, got %v", err)
	}
	if _, err := c.PublishPhotos(ctx, PublishPhotosInput{PhotoURLs: []string{"https://example.com/1.jpg"}, Mode: PhotoModeDirectPost, PrivacyLevel: PrivacyPublicToEveryone}); !errors.Is(err, ErrPrivacyLevelNotAllowed) {
		t.Fatalf("expected ErrPrivacyLevelNotAllowed, got %v", err)
	}

	// Default MEDIA_UPLOAD with loopback http allowed in tests and verbatim title/description.
	res, err := c.PublishPhotos(ctx, PublishPhotosInput{
		PhotoURLs:   []string{"http://localhost:8080/1.jpg", "http://127.0.0.1:8080/2.jpg"},
		CoverIndex:  1,
		Title:       "  Slides  ",
		Description: "  Body\nline 2  ",
	})
	if err != nil {
		t.Fatalf("MEDIA_UPLOAD PublishPhotos failed: %v", err)
	}
	if res.PublishID != "p_pub_1" || res.Mode != PhotoModeMediaUpload || res.LogID != "log_photo" {
		t.Fatalf("unexpected MEDIA_UPLOAD result: %+v", res)
	}
	if lastArgs["title"] != "  Slides  " || lastArgs["description"] != "  Body\nline 2  " {
		t.Fatalf("title/description trimmed: %v", lastArgs)
	}
	if res.GoString() != res.String() || !strings.Contains(res.String(), "p_pub_1") {
		t.Fatalf("unexpected String/GoString: %q", res.String())
	}

	// DIRECT_POST happy path.
	res2, err := c.PublishPhotos(ctx, PublishPhotosInput{
		PhotoURLs:          []string{"https://verified.example.com/1.jpg"},
		Mode:               PhotoModeDirectPost,
		PrivacyLevel:       PrivacySelfOnly,
		AutoAddMusic:       boolPtr(true),
		DisableComment:     boolPtr(false),
		BrandContentToggle: boolPtr(false),
		BrandOrganicToggle: boolPtr(true),
	})
	if err != nil || len(res2.LogIDs) != 2 || len(res2.Raws) != 2 {
		t.Fatalf("DIRECT_POST failed: res=%+v err=%v", res2, err)
	}

	// Error paths on PublishPhoto response.
	for _, tc := range []struct {
		body    string
		wantErr error
	}{
		{`{"successful":false,"error":"forbidden","data":{"code":403},"log_id":"log_e"}`, ErrProviderAPI},
		{`{"successful":true,"data":"oops","log_id":"log_u"}`, ErrUnrecognizedResponse},
		{`{"successful":true,"data":{"ok":true},"log_id":"log_m"}`, ErrMissingResultField},
	} {
		ce := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(tc.body))
		})
		_, err := ce.PublishPhotos(ctx, PublishPhotosInput{PhotoURLs: []string{"https://verified.example.com/1.jpg"}})
		if !errors.Is(err, tc.wantErr) {
			t.Fatalf("body %s: err = %v, want %v", tc.body, err, tc.wantErr)
		}
	}
}

// TestWaitPublishStatus verifies polling, backoff, in_inbox, ready, failed, and pending states.
func TestWaitPublishStatus(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	// Validation errors.
	cVal := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	if _, err := cVal.WaitPublishStatus(ctx, WaitPublishStatusInput{}); err == nil {
		t.Fatal("expected error for empty publish_id")
	}
	if _, err := cVal.WaitPublishStatus(ctx, WaitPublishStatusInput{PublishID: "p", Timeout: -time.Second}); err == nil {
		t.Fatal("expected error for negative timeout")
	}
	if _, err := cVal.WaitPublishStatus(ctx, WaitPublishStatusInput{PublishID: "p", InitialInterval: -time.Second}); err == nil {
		t.Fatal("expected error for negative interval")
	}
	if _, err := cVal.WaitPublishStatus(ctx, WaitPublishStatusInput{PublishID: "p", MaxAttempts: -1}); err == nil {
		t.Fatal("expected error for negative max attempts")
	}

	// Polling progression with backoff -> PUBLISH_COMPLETE and large int64 post IDs.
	responses := []string{
		`{"successful":true,"data":{"status":"PROCESSING_UPLOAD","uploaded_bytes":1024},"log_id":"l1"}`,
		`{"successful":true,"data":{"status":"PROCESSING_DOWNLOAD"},"log_id":"l2"}`,
		`{"successful":true,"data":{"status":"PUBLISH_COMPLETE","publicaly_available_post_id":[9007199254740993,"9007199254740995"]},"log_id":"l3"}`, //nolint:misspell // TikTok API field spelling.
	}
	idx := 0
	c := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(responses[idx]))
		idx++
	})
	now := time.Date(2027, 1, 1, 10, 0, 0, 0, time.UTC)
	var sleeps []time.Duration
	c.now = func() time.Time { return now }
	c.sleep = func(_ context.Context, d time.Duration) error {
		sleeps = append(sleeps, d)
		now = now.Add(d)
		return nil
	}

	res, err := c.WaitPublishStatus(ctx, WaitPublishStatusInput{PublishID: "pub_1"})
	if err != nil {
		t.Fatalf("WaitPublishStatus failed: %v", err)
	}
	if res.State != PublishStateReady || res.Attempts != 3 || len(res.LogIDs) != 3 || len(res.Raws) != 3 {
		t.Fatalf("unexpected ready result: %+v", res)
	}
	if len(res.PublicPostIDs) != 2 || res.PublicPostIDs[0] != "9007199254740993" || res.PublicPostIDs[1] != "9007199254740995" {
		t.Fatalf("exact int64 post IDs corrupted: %v", res.PublicPostIDs)
	}
	if res.UploadedBytes != nil {
		t.Fatalf("expected nil UploadedBytes when absent in final status, got %v", *res.UploadedBytes)
	}
	if len(sleeps) != 2 || sleeps[0] != 5*time.Second || sleeps[1] != 10*time.Second {
		t.Fatalf("unexpected backoff sleeps: %v", sleeps)
	}
	if res.GoString() != res.String() || !strings.Contains(res.String(), PublishStateReady) {
		t.Fatalf("unexpected String/GoString: %q", res.String())
	}

	// SEND_TO_USER_INBOX -> PublishStateInInbox with nil error.
	cInbox := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"successful":true,"data":{"status":"SEND_TO_USER_INBOX","uploaded_bytes":4096},"log_id":"l_in"}`))
	})
	resInbox, err := cInbox.WaitPublishStatus(ctx, WaitPublishStatusInput{PublishID: "pub_in"})
	if err != nil || resInbox.State != PublishStateInInbox || resInbox.UploadedBytes == nil || *resInbox.UploadedBytes != 4096 {
		t.Fatalf("unexpected inbox result: res=%+v err=%v", resInbox, err)
	}

	// FAILED (with and without reason).
	for _, body := range []string{
		`{"successful":true,"data":{"status":"FAILED","fail_reason":"duration_check_failed"},"log_id":"l_f1"}`,
		`{"successful":true,"data":{"status":"FAILED"},"log_id":"l_f2"}`,
	} {
		cf := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(body))
		})
		rf, failErr := cf.WaitPublishStatus(ctx, WaitPublishStatusInput{PublishID: "pub_f"})
		if !errors.Is(failErr, ErrPublishFailed) || rf.State != PublishStateFailed {
			t.Fatalf("body %s: res=%+v err=%v", body, rf, failErr)
		}
	}

	// MaxAttempts, Timeout, and context cancel while still processing.
	cProc := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"successful":true,"data":{"status":"PROCESSING_MODERATION"},"log_id":"l_p"}`))
	})
	cProc.now = func() time.Time { return now }
	cProc.sleep = func(_ context.Context, d time.Duration) error { now = now.Add(d); return nil }

	rp1, err := cProc.WaitPublishStatus(ctx, WaitPublishStatusInput{PublishID: "p", MaxAttempts: 1})
	if !errors.Is(err, ErrPublishPending) || rp1.State != PublishStateProcessing {
		t.Fatalf("MaxAttempts: res=%+v err=%v", rp1, err)
	}

	// Remaining <= 0 after first sleep.
	cTimeout := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"successful":true,"data":{"status":"PUBLISH_IN_PROGRESS"},"log_id":"l_t"}`))
	})
	tNow := now
	cTimeout.now = func() time.Time { return tNow }
	cTimeout.sleep = func(_ context.Context, d time.Duration) error { tNow = tNow.Add(d); return nil }
	rp2, err := cTimeout.WaitPublishStatus(ctx, WaitPublishStatusInput{PublishID: "p", Timeout: time.Second, InitialInterval: 2 * time.Second})
	if !errors.Is(err, ErrPublishPending) || rp2.State != PublishStateProcessing || rp2.Attempts != 2 {
		t.Fatalf("Timeout: res=%+v err=%v", rp2, err)
	}

	// Sleep canceled by context.
	cCancel := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"successful":true,"data":{"status":"PROCESSING_UPLOAD"},"log_id":"l_c"}`))
	})
	cCancel.sleep = func(_ context.Context, _ time.Duration) error { return context.Canceled }
	rp3, err := cCancel.WaitPublishStatus(ctx, WaitPublishStatusInput{PublishID: "p"})
	if !errors.Is(err, ErrPublishPending) || !errors.Is(err, context.Canceled) || rp3.State != PublishStateProcessing {
		t.Fatalf("Cancel: res=%+v err=%v", rp3, err)
	}

	// Tool error and malformed responses.
	for _, tc := range []struct {
		body    string
		wantErr error
	}{
		{`{"successful":false,"error":"rate limit","data":{"code":429},"log_id":"l_e"}`, ErrProviderAPI},
		{`{"successful":true,"data":"oops","log_id":"l_u1"}`, ErrUnrecognizedResponse},
		{`{"successful":true,"data":{"other":1},"log_id":"l_u2"}`, ErrUnrecognizedResponse},
		{`{"successful":true,"data":{"status":"UNKNOWN_STATE"},"log_id":"l_u3"}`, ErrUnrecognizedResponse},
		{`{"successful":true,"data":{"status":"PUBLISH_COMPLETE","uploaded_bytes":"bad"},"log_id":"l_b1"}`, nil},
		{`{"successful":true,"data":{"status":"PUBLISH_COMPLETE","publicaly_available_post_id":"bad"},"log_id":"l_b2"}`, nil}, //nolint:misspell // TikTok API field spelling.
		{`{"successful":true,"data":{"status":"PUBLISH_COMPLETE","publicaly_available_post_id":[1.5]},"log_id":"l_b3"}`, nil}, //nolint:misspell // TikTok API field spelling.
		{`{"successful":true,"data":{"status":"PUBLISH_COMPLETE","publicaly_available_post_id":[{}]},"log_id":"l_b4"}`, nil},  //nolint:misspell // TikTok API field spelling.
	} {
		ce := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(tc.body))
		})
		_, err := ce.WaitPublishStatus(ctx, WaitPublishStatusInput{PublishID: "p"})
		if err == nil {
			t.Fatalf("body %s: expected error", tc.body)
		}
		if tc.wantErr != nil && !errors.Is(err, tc.wantErr) {
			t.Fatalf("body %s: err = %v, want %v", tc.body, err, tc.wantErr)
		}
	}
}

// TestRecentVideosSummary verifies pagination, mid-page cut, cursor repeat, and batch querying.
func TestRecentVideosSummary(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	// Validation errors.
	cVal := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	for _, in := range []RecentVideosInput{
		{PageSize: -1},
		{MaxPages: -1},
		{MaxVideos: -1},
		{Cursor: int64Ptr(-1)},
		{PageSize: MaxListVideosPageSize + 1},
		{VideoIDs: []string{"1"}, PageSize: 5},
		{VideoIDs: []string{" "}},
	} {
		if _, err := cVal.RecentVideosSummary(ctx, in); err == nil {
			t.Fatalf("expected validation error for %+v", in)
		}
	}

	// Explicit VideoIDs: 22 unique IDs (plus 1 duplicate) -> 2 batches (20 + 2), 1 missing ID, absent metrics stay nil.
	ids := make([]string, 0, 23)
	for i := range 22 {
		ids = append(ids, fmt.Sprintf("90071992547410%02d", i))
	}
	ids = append(ids, ids[0]) // duplicate

	batchCount := 0
	cBatch := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		var body struct {
			Arguments struct {
				VideoIDs []string `json:"video_ids"`
			} `json:"arguments"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		batchCount++
		var videos []map[string]any
		for _, id := range body.Arguments.VideoIDs {
			if id == ids[21] {
				continue // simulate missing video
			}
			v := map[string]any{"id": id, "title": "Video " + id}
			if id == ids[0] {
				v["view_count"] = 1234
				v["like_count"] = "56"
				v["comment_count"] = ""
			}
			videos = append(videos, v)
		}
		resp, _ := json.Marshal(map[string]any{
			"successful": true,
			"data":       map[string]any{"videos": videos},
			"log_id":     fmt.Sprintf("log_q%d", batchCount),
		})
		_, _ = w.Write(resp)
	})
	res, err := cBatch.RecentVideosSummary(ctx, RecentVideosInput{VideoIDs: ids})
	if err != nil {
		t.Fatalf("explicit VideoIDs failed: %v", err)
	}
	if batchCount != 2 || len(res.Videos) != 21 || len(res.MissingIDs) != 1 || res.MissingIDs[0] != ids[21] {
		t.Fatalf("unexpected batch result: batches=%d videos=%d missing=%v", batchCount, len(res.Videos), res.MissingIDs)
	}
	if res.Videos[0].ViewCount == nil || *res.Videos[0].ViewCount != 1234 || res.Videos[0].LikeCount == nil || *res.Videos[0].LikeCount != 56 {
		t.Fatalf("unexpected metrics on video 0: %+v", res.Videos[0])
	}
	if res.Videos[0].CommentCount != nil || res.Videos[0].ShareCount != nil {
		t.Fatalf("absent metrics must be nil, got comment=%v share=%v", res.Videos[0].CommentCount, res.Videos[0].ShareCount)
	}
	if res.GoString() != res.String() || res.Videos[0].GoString() != res.Videos[0].String() {
		t.Fatal("unexpected String/GoString")
	}

	// Partial failure on second batch preserves batch 1 videos, LogIDs, Raws, and identifies failed batch.
	b2 := 0
	cPartial := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		b2++
		if b2 == 1 {
			_, _ = w.Write([]byte(`{"successful":true,"data":{"videos":[{"id":"9007199254741000"}]},"log_id":"log_b1"}`))
			return
		}
		_, _ = w.Write([]byte(`{"successful":false,"error":"rate limit","data":{"code":429},"log_id":"log_b2"}`))
	})
	resP, err := cPartial.RecentVideosSummary(ctx, RecentVideosInput{VideoIDs: ids})
	if !errors.Is(err, ErrProviderAPI) || !strings.Contains(err.Error(), "batch 2") || len(resP.Videos) != 1 || len(resP.LogIDs) != 2 {
		t.Fatalf("partial batch failure: res=%+v err=%v", resP, err)
	}

	// Listing mode: multi-page + dedupe + MaxPages truncation.
	listCall := 0
	cList := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if strings.HasSuffix(r.URL.Path, SlugListVideos) {
			listCall++
			if listCall == 1 {
				_, _ = w.Write([]byte(`{"successful":true,"data":{"videos":[{"id":"101"},{"id":"102"}],"cursor":2000,"has_more":true},"log_id":"ll1"}`))
				return
			}
			_, _ = w.Write([]byte(`{"successful":true,"data":{"videos":[{"id":"102"},{"id":"103"}],"cursor":3000,"has_more":true},"log_id":"ll2"}`))
			return
		}
		_, _ = w.Write([]byte(`{"successful":true,"data":{"videos":[{"id":"101"},{"id":"102"},{"id":"103"}]},"log_id":"lq1"}`))
	})
	resL, err := cList.RecentVideosSummary(ctx, RecentVideosInput{Cursor: int64Ptr(1000), PageSize: 2, MaxPages: 2})
	if err != nil || !resL.Truncated || resL.NextCursor == nil || *resL.NextCursor != 3000 || len(resL.Videos) != 3 || resL.PagesFetched != 2 {
		t.Fatalf("multi-page list failed: res=%+v err=%v", resL, err)
	}

	// Mid-page cut by MaxVideos sets Truncated=true and clears NextCursor.
	cCut := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if strings.HasSuffix(r.URL.Path, SlugListVideos) {
			_, _ = w.Write([]byte(`{"successful":true,"data":{"videos":[{"id":"101"},{"id":"102"},{"id":"103"}],"cursor":2000,"has_more":true},"log_id":"lc1"}`))
			return
		}
		_, _ = w.Write([]byte(`{"successful":true,"data":{"videos":[{"id":"101"},{"id":"102"}]},"log_id":"lq1"}`))
	})
	resCut, err := cCut.RecentVideosSummary(ctx, RecentVideosInput{MaxVideos: 2})
	if err != nil || !resCut.Truncated || resCut.NextCursor != nil || len(resCut.Videos) != 2 {
		t.Fatalf("mid-page cut failed: res=%+v err=%v", resCut, err)
	}

	// Exact boundary cut by MaxVideos preserves NextCursor.
	resExact, err := cCut.RecentVideosSummary(ctx, RecentVideosInput{MaxVideos: 3})
	if err != nil || !resExact.Truncated || resExact.NextCursor == nil || *resExact.NextCursor != 2000 {
		t.Fatalf("exact boundary cut failed: res=%+v err=%v", resExact, err)
	}

	// Repeated cursor stops with ErrRepeatedCursor and returns already-read videos.
	cRep := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"successful":true,"data":{"videos":[{"id":"101"}],"cursor":1000,"has_more":true},"log_id":"lr"}`))
	})
	resRep, err := cRep.RecentVideosSummary(ctx, RecentVideosInput{Cursor: int64Ptr(1000), MaxPages: 3})
	if !errors.Is(err, ErrRepeatedCursor) || len(resRep.Videos) != 1 {
		t.Fatalf("repeated cursor: res=%+v err=%v", resRep, err)
	}

	// Empty recognized list (has_more=false without videos key).
	cEmpty := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"successful":true,"data":{"has_more":false},"log_id":"le"}`))
	})
	resEmpty, err := cEmpty.RecentVideosSummary(ctx, RecentVideosInput{})
	if err != nil || len(resEmpty.Videos) != 0 {
		t.Fatalf("empty list failed: res=%+v err=%v", resEmpty, err)
	}

	// Parse errors on ListVideos and QueryVideos.
	for _, body := range []string{
		`{"successful":false,"error":"forbidden","data":{"code":403},"log_id":"le1"}`,
		`{"successful":true,"data":"bad","log_id":"le2"}`,
		`{"successful":true,"data":{"unknown":1},"log_id":"le3"}`,
		`{"successful":true,"data":{"cursor":"bad","videos":[]},"log_id":"le4"}`,
		`{"successful":true,"data":{"has_more":"bad","videos":[]},"log_id":"le5"}`,
		`{"successful":true,"data":{"videos":"not-array"},"log_id":"le6"}`,
		`{"successful":true,"data":{"videos":["not-obj"]},"log_id":"le7"}`,
		`{"successful":true,"data":{"videos":[{"title":"no-id"}]},"log_id":"le8"}`,
		`{"successful":true,"data":{"videos":[{"id":"1","create_time":"x"}]},"log_id":"le9"}`,
		`{"successful":true,"data":{"videos":[{"id":"1","duration":"x"}]},"log_id":"le10"}`,
		`{"successful":true,"data":{"videos":[{"id":"1","view_count":"x"}]},"log_id":"le11"}`,
		`{"successful":true,"data":{"videos":[{"id":"1","like_count":"x"}]},"log_id":"le12"}`,
		`{"successful":true,"data":{"videos":[{"id":"1","comment_count":"x"}]},"log_id":"le13"}`,
		`{"successful":true,"data":{"videos":[{"id":"1","share_count":[]}]},"log_id":"le14"}`,
	} {
		ce := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(body))
		})
		if _, err := ce.RecentVideosSummary(ctx, RecentVideosInput{}); err == nil {
			t.Fatalf("expected error for list body %s", body)
		}
	}

	// Unrecognized QueryVideos shape.
	for _, body := range []string{
		`{"successful":true,"data":"bad","log_id":"qe1"}`,
		`{"successful":true,"data":{"other":1},"log_id":"qe2"}`,
	} {
		ce := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(body))
		})
		if _, err := ce.RecentVideosSummary(ctx, RecentVideosInput{VideoIDs: []string{"1"}}); !errors.Is(err, ErrUnrecognizedResponse) {
			t.Fatalf("query body %s: err = %v, want ErrUnrecognizedResponse", body, err)
		}
	}
}

// TestLeaveCollab verifies explicit confirmation and execution for LeaveCollab.
func TestLeaveCollab(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	c := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"successful":true,"data":{"error":{"code":"ok"}},"log_id":"log_leave"}`))
	})

	for _, badID := range []string{"", "0", "000", "-1", "abc"} {
		if _, err := c.LeaveCollab(ctx, LeaveCollabInput{ItemID: badID, ConfirmLeave: true}); err == nil {
			t.Fatalf("expected error for bad item_id %q", badID)
		}
	}
	if _, err := c.LeaveCollab(ctx, LeaveCollabInput{ItemID: "7001"}); !errors.Is(err, ErrConfirmationRequired) {
		t.Fatalf("expected ErrConfirmationRequired, got %v", err)
	}

	res, err := c.LeaveCollab(ctx, LeaveCollabInput{ItemID: "7001", ConfirmLeave: true})
	if err != nil || res.ItemID != "7001" || res.LogID != "log_leave" {
		t.Fatalf("LeaveCollab failed: res=%+v err=%v", res, err)
	}
	if res.GoString() != res.String() || !strings.Contains(res.String(), "7001") {
		t.Fatalf("unexpected String/GoString: %q", res.String())
	}

	ce := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"successful":false,"error":"forbidden","data":{"code":403},"log_id":"log_le"}`))
	})
	resE, err := ce.LeaveCollab(ctx, LeaveCollabInput{ItemID: "7001", ConfirmLeave: true})
	if !errors.Is(err, ErrProviderAPI) || resE.LogID != "log_le" {
		t.Fatalf("LeaveCollab error path: res=%+v err=%v", resE, err)
	}
}

// TestHelperEdgeUtilities verifies low-level JSON parsing helpers on edge inputs.
func TestHelperEdgeUtilities(t *testing.T) {
	t.Parallel()

	// parseExactID / parseExactIDList / parseOptionalInt64 / parseOptionalBool edge cases.
	if id, err := parseExactID(nil); err != nil || id != "" {
		t.Fatalf("parseExactID(nil) = %q, %v", id, err)
	}
	if _, err := parseExactID(json.RawMessage(`{bad`)); err == nil {
		t.Fatal("expected error for invalid JSON in parseExactID")
	}
	if ids, err := parseExactIDList(json.RawMessage(`null`)); err != nil || ids != nil {
		t.Fatalf("parseExactIDList(null) = %v, %v", ids, err)
	}
	if v, err := parseOptionalBool(json.RawMessage(`null`)); err != nil || v != nil {
		t.Fatalf("parseOptionalBool(null) = %v, %v", v, err)
	}
	if _, ok := parseObjectResponse(json.RawMessage(`{bad`)); ok {
		t.Fatal("expected false for invalid JSON in parseObjectResponse")
	}
}
