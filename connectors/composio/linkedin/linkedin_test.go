package linkedin_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
	"github.com/promovaweb/go-sdk/connectors/composio/composiotest"
	linkedin "github.com/promovaweb/go-sdk/connectors/composio/linkedin"
)

// roundTripFunc adapts a function to [http.RoundTripper] for deterministic
// in-memory [synctest] tests without real network sockets.
type roundTripFunc func(*http.Request) (*http.Response, error)

// RoundTrip invokes f(req).
func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

// newInMemoryClient builds a [*composio.Client] backed by an in-memory
// dispatcher handling both tool execution and key-free presigned PUT uploads.
func newInMemoryClient(
	t *testing.T,
	onUpload func(r *http.Request, body []byte),
	dispatch func(slug string, req composio.ToolExecuteRequest) composio.ToolExecuteResponse,
) *composio.Client {
	t.Helper()
	tr := roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.Method == http.MethodPut && strings.HasPrefix(r.URL.Path, "/presigned/") {
			if r.Header.Get(composio.HeaderAPIKey) != "" ||
				r.Header.Get(composio.HeaderOrgAPIKey) != "" ||
				r.Header.Get(composio.HeaderUserAPIKey) != "" {
				return &http.Response{
					StatusCode: http.StatusBadRequest,
					Header:     http.Header{"Content-Type": {"application/json"}},
					Body:       io.NopCloser(strings.NewReader(`{"message":"api key sent to presigned url"}`)),
				}, nil
			}
			b, _ := io.ReadAll(r.Body)
			if onUpload != nil {
				onUpload(r, b)
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     make(http.Header),
				Body:       io.NopCloser(strings.NewReader("")),
			}, nil
		}
		slug := strings.TrimPrefix(r.URL.Path, "/api/v3.1/tools/execute/")
		var req composio.ToolExecuteRequest
		if r.Body != nil {
			_ = json.NewDecoder(r.Body).Decode(&req)
		}
		respObj := dispatch(slug, req)
		b, _ := json.Marshal(respObj)
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": {"application/json"}},
			Body:       io.NopCloser(strings.NewReader(string(b))),
		}, nil
	})
	c, err := composio.NewClient(
		composio.WithBaseURL("https://backend.composio.dev"),
		composio.WithAPIKey(composio.NewSecret("ak_synctest_123456")),
		composio.WithHTTPClient(&http.Client{Transport: tr}),
		composio.WithRetry(composio.NoRetry()),
	)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	return c
}

// populateRequiredFields fills all required fields (those without ",omitzero")
// on a Params struct value so reflection tests exercise both valid and missing
// required parameter paths cleanly.
func populateRequiredFields(v reflect.Value) []int {
	t := v.Type()
	var reqIdx []int
	for i := range t.NumField() {
		f := t.Field(i)
		tag := f.Tag.Get("json")
		if strings.Contains(tag, "omitzero") {
			continue
		}
		fv := v.Field(i)
		switch fv.Kind() {
		case reflect.String:
			fv.SetString("val_1")
			reqIdx = append(reqIdx, i)
		case reflect.Slice:
			if fv.Type() == reflect.TypeFor[json.RawMessage]() {
				fv.Set(reflect.ValueOf(json.RawMessage(`{"k":"v"}`)))
			} else if fv.Type().Elem().Kind() == reflect.String {
				fv.Set(reflect.ValueOf([]string{"a"}))
			} else {
				fv.Set(reflect.ValueOf([]json.RawMessage{json.RawMessage(`{"k":"v"}`)}))
			}
			reqIdx = append(reqIdx, i)
		}
	}
	return reqIdx
}

// TestNewClientOptionsAndImageAttachment validates constructor options,
// ImageFromURN/ImageFromFile JSON marshaling/unmarshaling, and ToolResult.Decode.
func TestNewClientOptionsAndImageAttachment(t *testing.T) {
	t.Parallel()

	srv := composiotest.NewServer(t)
	base := srv.Client()

	if _, err := linkedin.NewClient(nil); err == nil {
		t.Fatal("expected error for nil base client")
	}
	if _, err := linkedin.NewClient(base, nil); err == nil {
		t.Fatal("expected error for nil option")
	}
	if _, err := linkedin.NewClient(base, linkedin.WithVersion(" ")); err == nil {
		t.Fatal("expected error for empty version")
	}
	if _, err := linkedin.NewClient(base, linkedin.WithConnectedAccountID(" ")); err == nil {
		t.Fatal("expected error for empty connected account id")
	}
	if _, err := linkedin.NewClient(base, linkedin.WithUserID(" ")); err == nil {
		t.Fatal("expected error for empty user id")
	}
	if _, err := linkedin.NewClient(base, linkedin.WithPollInterval(0)); err == nil {
		t.Fatal("expected error for zero poll interval")
	}
	if _, err := linkedin.NewClient(base, linkedin.WithMaxPollAttempts(0)); err == nil {
		t.Fatal("expected error for zero max poll attempts")
	}

	li, err := linkedin.NewClient(base)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	if li.Version() != linkedin.DefaultVersion {
		t.Fatalf("Version() = %q, want %q", li.Version(), linkedin.DefaultVersion)
	}

	liCustom, err := linkedin.NewClient(base,
		linkedin.WithVersion("20261231_02"),
		linkedin.WithConnectedAccountID("ca_li_1"),
		linkedin.WithUserID("user_li_1"),
		linkedin.WithPollInterval(time.Second),
		linkedin.WithMaxPollAttempts(5),
	)
	if err != nil {
		t.Fatalf("NewClient(custom) error = %v", err)
	}
	if liCustom.Version() != "20261231_02" {
		t.Fatalf("Version() = %q, want 20261231_02", liCustom.Version())
	}

	// ImageAttachment: URN string, uploaded file object, null, and invalid JSON.
	urnAtt := linkedin.ImageFromURN("urn:li:image:123")
	bURN, err := json.Marshal(urnAtt)
	if err != nil || string(bURN) != `"urn:li:image:123"` {
		t.Fatalf("Marshal(ImageFromURN) = %s, %v", bURN, err)
	}
	fileAtt := linkedin.ImageFromFile("banner.png", "image/png", "s3/key/1")
	bFile, err := json.Marshal(fileAtt)
	if err != nil || !strings.Contains(string(bFile), `"s3key":"s3/key/1"`) {
		t.Fatalf("Marshal(ImageFromFile) = %s, %v", bFile, err)
	}
	var decAtt linkedin.ImageAttachment
	if err := json.Unmarshal([]byte("null"), &decAtt); err != nil {
		t.Fatalf("Unmarshal(null) error = %v", err)
	}
	if err := json.Unmarshal(bURN, &decAtt); err != nil {
		t.Fatalf("Unmarshal(urn) error = %v", err)
	}
	if err := json.Unmarshal(bFile, &decAtt); err != nil {
		t.Fatalf("Unmarshal(file) error = %v", err)
	}
	if err := json.Unmarshal([]byte(`123`), &decAtt); err == nil {
		t.Fatal("expected error unmarshaling number into ImageAttachment")
	}

	var dst map[string]string
	if err := (linkedin.ToolResult{}).Decode(&dst); err == nil {
		t.Fatal("expected error decoding empty ToolResult")
	}
	if err := (linkedin.ToolResult{Data: json.RawMessage(`{"id":"urn:li:person:1"}`)}).Decode(&dst); err != nil || dst["id"] != "urn:li:person:1" {
		t.Fatalf("Decode(object) = %v, %v", dst, err)
	}
	if err := (linkedin.ToolResult{Data: json.RawMessage(`"{\"id\":\"urn:li:person:2\"}"`)}).Decode(&dst); err != nil || dst["id"] != "urn:li:person:2" {
		t.Fatalf("Decode(stringified JSON) = %v, %v", dst, err)
	}
}

// TestAll31LinkedInTools invokes every one of the 31 typed LinkedIn toolkit
// methods via reflection, verifies required parameter validation before
// sending (including video_urn and commentary on CreateVideoPost), and asserts
// pinned toolkit version and connected account ID.
func TestAll31LinkedInTools(t *testing.T) {
	t.Parallel()

	srv := composiotest.NewServer(t)
	var seenCount atomic.Int32
	srv.HandleFunc("POST /api/v3.1/tools/execute/{slug}", func(w http.ResponseWriter, r *http.Request) {
		var req composio.ToolExecuteRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if req.Version != linkedin.DefaultVersion {
			t.Errorf("tool %s sent version %q, want %q", r.PathValue("slug"), req.Version, linkedin.DefaultVersion)
		}
		if req.ConnectedAccountID != "ca_li_1" || req.UserID != "user_li_1" {
			t.Errorf("tool %s missing account/user id: %+v", r.PathValue("slug"), req)
		}
		seenCount.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(composio.ToolExecuteResponse{
			Successful: true,
			LogID:      "log_" + r.PathValue("slug"),
			Data:       json.RawMessage(`{"ok":true}`),
		})
	})

	li, err := linkedin.NewClient(srv.Client(),
		linkedin.WithConnectedAccountID("ca_li_1"),
		linkedin.WithUserID("user_li_1"),
	)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	val := reflect.ValueOf(li)
	typ := val.Type()
	ctxVal := reflect.ValueOf(t.Context())
	toolMethods := 0
	for i := range typ.NumMethod() {
		m := typ.Method(i)
		if m.Name == "Version" || strings.HasPrefix(m.Name, "Publish") || m.Name == "UploadDocumentAndWait" {
			continue
		}
		toolMethods++
		paramPtr := reflect.New(m.Type.In(2))
		reqFields := populateRequiredFields(paramPtr.Elem())

		for _, fi := range reqFields {
			badPtr := reflect.New(m.Type.In(2))
			badPtr.Elem().Set(paramPtr.Elem())
			badPtr.Elem().Field(fi).Set(reflect.Zero(badPtr.Elem().Field(fi).Type()))
			out := val.Method(i).Call([]reflect.Value{ctxVal, badPtr.Elem()})
			if out[2].IsNil() {
				t.Errorf("%s accepted missing required field %s", m.Name, m.Type.In(2).Field(fi).Name)
			}
		}

		out := val.Method(i).Call([]reflect.Value{ctxVal, paramPtr.Elem()})
		if !out[2].IsNil() {
			t.Errorf("%s returned error: %v", m.Name, out[2].Interface())
		}
	}
	if toolMethods != 31 || seenCount.Load() != 31 {
		t.Fatalf("exercised %d tool methods (server saw %d), want 31", toolMethods, seenCount.Load())
	}
}

// TestPublishImageUploadDocumentAndPublishVideoWithSynctest proves:
//   - PublishImagePost streams bytes without API keys, polls until AVAILABLE,
//     and sends the uploaded ImageURN in CreatePost's images array,
//   - UploadDocumentAndWait uploads and waits for AVAILABLE without calling CreatePost,
//   - PublishVideoPost sends the uploaded VideoURN in CreateVideoPost,
//   - JSON-encoded string data and both upload_url/uploadUrl keys are supported,
//   - empty PostID returns ErrPublishResultUncertain.
func TestPublishImageUploadDocumentAndPublishVideoWithSynctest(t *testing.T) {
	t.Parallel()

	t.Run("image_post_attaches_uploaded_urn_in_final_call", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			var uploaded []byte
			var pollCalls atomic.Int32
			var finalPostArgs map[string]any
			uploadURL := "https://uploads.example.com/presigned/li-img.png?sig=abc"

			base := newInMemoryClient(t, func(_ *http.Request, body []byte) {
				uploaded = bytes.Clone(body)
			}, func(slug string, req composio.ToolExecuteRequest) composio.ToolExecuteResponse {
				switch slug {
				case linkedin.SlugInitializeImageUpload:
					// JSON-inside-string response with uploadUrl.
					return composio.ToolExecuteResponse{
						Successful: true,
						Data:       json.RawMessage(`"{\"value\":{\"image\":\"urn:li:image:123\",\"uploadUrl\":\"` + uploadURL + `\"}}"`),
					}
				case linkedin.SlugGetImage:
					if pollCalls.Add(1) == 1 {
						return composio.ToolExecuteResponse{Successful: true, Data: json.RawMessage(`{"status":"PROCESSING"}`)}
					}
					return composio.ToolExecuteResponse{Successful: true, Data: json.RawMessage(`{"status":"AVAILABLE"}`)}
				case linkedin.SlugCreatePost:
					_ = json.Unmarshal(req.Arguments, &finalPostArgs)
					return composio.ToolExecuteResponse{Successful: true, LogID: "log_li_img", Data: json.RawMessage(`{"id":"urn:li:share:999"}`)}
				default:
					return composio.ToolExecuteResponse{Successful: false, Error: "unexpected"}
				}
			})

			li, _ := linkedin.NewClient(base, linkedin.WithPollInterval(2*time.Second), linkedin.WithMaxPollAttempts(5))
			res, err := li.PublishImagePost(t.Context(), linkedin.PublishImagePostRequest{
				Author:      "urn:li:person:abc",
				Commentary:  "Demo image post",
				Body:        bytes.NewReader([]byte("png-bytes")),
				ContentType: "image/png",
			})
			if err != nil {
				t.Fatalf("PublishImagePost() error = %v", err)
			}
			if res.ImageURN != "urn:li:image:123" || res.Status != linkedin.StatusAvailable || res.PostID != "urn:li:share:999" {
				t.Fatalf("PublishImagePost() = %+v", res)
			}
			if string(uploaded) != "png-bytes" {
				t.Fatalf("uploaded = %q, want png-bytes", uploaded)
			}
			imgs, _ := finalPostArgs["images"].([]any)
			if len(imgs) != 1 || imgs[0] != "urn:li:image:123" {
				t.Fatalf("final CreatePost images = %v, want [urn:li:image:123]", finalPostArgs["images"])
			}
		})
	})

	t.Run("upload_document_and_wait_never_publishes", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			uploadURL := "https://uploads.example.com/presigned/deck.pdf?sig=abc"
			var publishCalled atomic.Int32
			docStatus := `{"status":"PROCESSING_FAILED"}`

			base := newInMemoryClient(t, nil, func(slug string, _ composio.ToolExecuteRequest) composio.ToolExecuteResponse {
				switch slug {
				case linkedin.SlugInitializeDocumentUpload:
					return composio.ToolExecuteResponse{
						Successful: true,
						Data:       json.RawMessage(`{"document_urn":"urn:li:document:456","upload_url":"` + uploadURL + `"}`),
					}
				case linkedin.SlugGetDocument:
					return composio.ToolExecuteResponse{Successful: true, Data: json.RawMessage(docStatus)}
				case linkedin.SlugCreatePost:
					publishCalled.Add(1)
					return composio.ToolExecuteResponse{Successful: true, Data: json.RawMessage(`{"id":"should_not_happen"}`)}
				default:
					return composio.ToolExecuteResponse{Successful: false, Error: "unexpected"}
				}
			})

			li, _ := linkedin.NewClient(base, linkedin.WithPollInterval(time.Second), linkedin.WithMaxPollAttempts(3))
			res, err := li.UploadDocumentAndWait(t.Context(), linkedin.UploadDocumentRequest{
				Owner:       "urn:li:organization:777",
				Body:        bytes.NewReader([]byte("pdf-bytes")),
				ContentType: "application/pdf",
			})
			if !errors.Is(err, linkedin.ErrAssetNotReady) || res.DocumentURN != "urn:li:document:456" || res.Status != linkedin.StatusFailed {
				t.Fatalf("UploadDocumentAndWait(FAILED) = %+v, %v", res, err)
			}

			docStatus = `{"status":"AVAILABLE"}`
			okRes, err := li.UploadDocumentAndWait(t.Context(), linkedin.UploadDocumentRequest{
				Owner:       "urn:li:organization:777",
				Body:        bytes.NewReader([]byte("pdf-bytes")),
				ContentType: "application/pdf",
			})
			if err != nil || okRes.DocumentURN != "urn:li:document:456" || okRes.Status != linkedin.StatusAvailable {
				t.Fatalf("UploadDocumentAndWait(ok) = %+v, %v", okRes, err)
			}
			if publishCalled.Load() != 0 {
				t.Fatalf("UploadDocumentAndWait called CreatePost %d times, want 0", publishCalled.Load())
			}
		})
	})

	t.Run("video_post_attaches_urn_handles_uncertain_and_cancel", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			vidStatus := `{"results":{"urn:li:video:321":{"status":"AVAILABLE"}}}`
			pubPayload := `{"post_urn":"urn:li:share:321"}`
			var finalVideoArgs map[string]any
			base := newInMemoryClient(t, nil, func(slug string, req composio.ToolExecuteRequest) composio.ToolExecuteResponse {
				switch slug {
				case linkedin.SlugUploadVideo:
					return composio.ToolExecuteResponse{Successful: true, Data: json.RawMessage(`{"video_urn":"urn:li:video:321"}`)}
				case linkedin.SlugGetVideos:
					return composio.ToolExecuteResponse{Successful: true, Data: json.RawMessage(vidStatus)}
				case linkedin.SlugCreateVideoPost:
					_ = json.Unmarshal(req.Arguments, &finalVideoArgs)
					return composio.ToolExecuteResponse{Successful: true, LogID: "log_vid_ok", Data: json.RawMessage(pubPayload)}
				default:
					return composio.ToolExecuteResponse{Successful: false, Error: "unexpected"}
				}
			})

			li, _ := linkedin.NewClient(base, linkedin.WithPollInterval(time.Second), linkedin.WithMaxPollAttempts(2))
			res, err := li.PublishVideoPost(t.Context(), linkedin.PublishVideoPostRequest{
				Commentary: "Video demo",
				Title:      "Demo",
				UploadParams: linkedin.UploadVideoParams{
					VideoURL: "https://cdn.example.com/v.mp4",
				},
			})
			if err != nil || res.VideoURN != "urn:li:video:321" || res.PostID != "urn:li:share:321" {
				t.Fatalf("PublishVideoPost(ok) = %+v, %v", res, err)
			}
			if finalVideoArgs["video_urn"] != "urn:li:video:321" || finalVideoArgs["commentary"] != "Video demo" {
				t.Fatalf("final CreateVideoPost args = %v", finalVideoArgs)
			}

			// Empty post_id returns ErrPublishResultUncertain.
			pubPayload = `{}`
			if _, err := li.PublishVideoPost(t.Context(), linkedin.PublishVideoPostRequest{Commentary: "Video demo", UploadParams: linkedin.UploadVideoParams{VideoURL: "https://cdn.example.com/v.mp4"}}); !errors.Is(err, linkedin.ErrPublishResultUncertain) {
				t.Fatalf("video empty post_id = %v, want ErrPublishResultUncertain", err)
			}
			pubPayload = `{"post_id":"urn:li:share:321"}`

			vidStatus = `{"status":"WAITING_UPLOAD"}`
			if _, err := li.PublishVideoPost(t.Context(), linkedin.PublishVideoPostRequest{Commentary: "c", UploadParams: linkedin.UploadVideoParams{VideoURL: "https://cdn.example.com/v.mp4"}}); !errors.Is(err, linkedin.ErrAssetNotReady) {
				t.Fatalf("exhausted video = %v, want ErrAssetNotReady", err)
			}

			vidStatus = `{"status":"UNKNOWN"}`
			if _, err := li.PublishVideoPost(t.Context(), linkedin.PublishVideoPostRequest{Commentary: "c", UploadParams: linkedin.UploadVideoParams{VideoURL: "https://cdn.example.com/v.mp4"}}); !errors.Is(err, linkedin.ErrAssetNotReady) {
				t.Fatalf("unknown video status = %v, want ErrAssetNotReady", err)
			}

			vidStatus = `{"status":"PROCESSING"}`
			ctx, cancel := context.WithTimeout(t.Context(), 500*time.Millisecond)
			defer cancel()
			if _, err := li.PublishVideoPost(ctx, linkedin.PublishVideoPostRequest{Commentary: "c", UploadParams: linkedin.UploadVideoParams{VideoURL: "https://cdn.example.com/v.mp4"}}); !errors.Is(err, context.DeadlineExceeded) {
				t.Fatalf("canceled poll = %v, want DeadlineExceeded", err)
			}
		})
	})

	// Input validation errors.
	srv := composiotest.NewServer(t)
	li, _ := linkedin.NewClient(srv.Client())
	if _, err := li.PublishImagePost(t.Context(), linkedin.PublishImagePostRequest{}); err == nil {
		t.Fatal("expected error for missing author")
	}
	if _, err := li.PublishImagePost(t.Context(), linkedin.PublishImagePostRequest{Author: "urn:li:person:1"}); err == nil {
		t.Fatal("expected error for missing commentary")
	}
	if _, err := li.PublishImagePost(t.Context(), linkedin.PublishImagePostRequest{Author: "urn:li:person:1", Commentary: "hi"}); err == nil {
		t.Fatal("expected error for nil image body")
	}
	if _, err := li.UploadDocumentAndWait(t.Context(), linkedin.UploadDocumentRequest{}); err == nil {
		t.Fatal("expected error for missing owner")
	}
	if _, err := li.UploadDocumentAndWait(t.Context(), linkedin.UploadDocumentRequest{Owner: "urn:li:person:1"}); err == nil {
		t.Fatal("expected error for nil document body")
	}
	if _, err := li.PublishVideoPost(t.Context(), linkedin.PublishVideoPostRequest{}); err == nil {
		t.Fatal("expected error for missing commentary")
	}
}

// TestHelperErrorBranches covers every remaining failure branch in
// PublishImagePost, UploadDocumentAndWait, PublishVideoPost, and execute.
func TestHelperErrorBranches(t *testing.T) {
	t.Parallel()

	base0 := newInMemoryClient(t, nil, func(string, composio.ToolExecuteRequest) composio.ToolExecuteResponse {
		return composio.ToolExecuteResponse{Successful: true}
	})
	li0, _ := linkedin.NewClient(base0)
	if _, _, err := li0.CreatePost(t.Context(), linkedin.CreatePostParams{
		Author:       "urn:li:person:1",
		Commentary:   "hi",
		Distribution: json.RawMessage("{invalid"),
	}); err == nil {
		t.Fatal("expected marshal error for invalid json.RawMessage")
	}

	baseFailInit := newInMemoryClient(t, nil, func(string, composio.ToolExecuteRequest) composio.ToolExecuteResponse {
		return composio.ToolExecuteResponse{Successful: false, Error: "init failed"}
	})
	liFailInit, _ := linkedin.NewClient(baseFailInit)
	if _, err := liFailInit.PublishImagePost(t.Context(), linkedin.PublishImagePostRequest{Author: "a", Commentary: "c", Body: bytes.NewReader([]byte("x"))}); err == nil {
		t.Fatal("expected PublishImagePost init error")
	}
	if _, err := liFailInit.UploadDocumentAndWait(t.Context(), linkedin.UploadDocumentRequest{Owner: "a", Body: bytes.NewReader([]byte("x"))}); err == nil {
		t.Fatal("expected UploadDocumentAndWait init error")
	}
	if _, err := liFailInit.PublishVideoPost(t.Context(), linkedin.PublishVideoPostRequest{Commentary: "c", UploadParams: linkedin.UploadVideoParams{VideoURL: "https://cdn.example.com/v.mp4"}}); err == nil {
		t.Fatal("expected PublishVideoPost upload error")
	}

	baseBadJSON := newInMemoryClient(t, nil, func(string, composio.ToolExecuteRequest) composio.ToolExecuteResponse {
		return composio.ToolExecuteResponse{Successful: true, Data: json.RawMessage(`"not-obj"`)}
	})
	liBadJSON, _ := linkedin.NewClient(baseBadJSON)
	if _, err := liBadJSON.PublishImagePost(t.Context(), linkedin.PublishImagePostRequest{Author: "a", Commentary: "c", Body: bytes.NewReader([]byte("x"))}); err == nil {
		t.Fatal("expected PublishImagePost incomplete target error")
	}
	if _, err := liBadJSON.UploadDocumentAndWait(t.Context(), linkedin.UploadDocumentRequest{Owner: "a", Body: bytes.NewReader([]byte("x"))}); err == nil {
		t.Fatal("expected UploadDocumentAndWait incomplete target error")
	}
	if _, err := liBadJSON.PublishVideoPost(t.Context(), linkedin.PublishVideoPostRequest{Commentary: "c", UploadParams: linkedin.UploadVideoParams{VideoURL: "https://cdn.example.com/v.mp4"}}); err == nil {
		t.Fatal("expected PublishVideoPost empty urn error")
	}

	baseBadURL := newInMemoryClient(t, nil, func(slug string, _ composio.ToolExecuteRequest) composio.ToolExecuteResponse {
		switch slug {
		case linkedin.SlugInitializeImageUpload:
			return composio.ToolExecuteResponse{Successful: true, Data: json.RawMessage(`{"image":"urn:li:image:1","uploadUrl":"http://insecure.example.com/u"}`)}
		case linkedin.SlugInitializeDocumentUpload:
			return composio.ToolExecuteResponse{Successful: true, Data: json.RawMessage(`{"document":"urn:li:document:1","uploadUrl":"http://insecure.example.com/u"}`)}
		default:
			return composio.ToolExecuteResponse{Successful: false, Error: "unexpected"}
		}
	})
	liBadURL, _ := linkedin.NewClient(baseBadURL)
	if _, err := liBadURL.PublishImagePost(t.Context(), linkedin.PublishImagePostRequest{Author: "a", Commentary: "c", Body: bytes.NewReader([]byte("x"))}); err == nil {
		t.Fatal("expected PublishImagePost upload error")
	}
	if _, err := liBadURL.UploadDocumentAndWait(t.Context(), linkedin.UploadDocumentRequest{Owner: "a", Body: bytes.NewReader([]byte("x"))}); err == nil {
		t.Fatal("expected UploadDocumentAndWait upload error")
	}

	mode := "poll_fail"
	uploadURL := "https://uploads.example.com/presigned/f?sig=1"
	baseSteps := newInMemoryClient(t, nil, func(slug string, _ composio.ToolExecuteRequest) composio.ToolExecuteResponse {
		switch slug {
		case linkedin.SlugInitializeImageUpload:
			return composio.ToolExecuteResponse{Successful: true, Data: json.RawMessage(`{"image":"urn:li:image:1","uploadUrl":"` + uploadURL + `"}`)}
		case linkedin.SlugInitializeDocumentUpload:
			return composio.ToolExecuteResponse{Successful: true, Data: json.RawMessage(`{"document":"urn:li:document:1","uploadUrl":"` + uploadURL + `"}`)}
		case linkedin.SlugUploadVideo:
			if mode == "vid_key_video" {
				return composio.ToolExecuteResponse{Successful: true, Data: json.RawMessage(`{"video":"urn:li:video:2"}`)}
			}
			if mode == "vid_key_urn" {
				return composio.ToolExecuteResponse{Successful: true, Data: json.RawMessage(`{"urn":"urn:li:video:3"}`)}
			}
			return composio.ToolExecuteResponse{Successful: true, Data: json.RawMessage(`{"video_urn":"urn:li:video:1"}`)}
		case linkedin.SlugGetImage, linkedin.SlugGetDocument, linkedin.SlugGetVideos:
			if mode == "poll_fail" {
				return composio.ToolExecuteResponse{Successful: false, Error: "poll failed"}
			}
			if mode == "poll_bad_json" {
				return composio.ToolExecuteResponse{Successful: true, Data: json.RawMessage(`"bad"`)}
			}
			if mode == "poll_empty_obj" {
				return composio.ToolExecuteResponse{Successful: true, Data: json.RawMessage(`{}`)}
			}
			return composio.ToolExecuteResponse{Successful: true, Data: json.RawMessage(`{"status":"AVAILABLE"}`)}
		case linkedin.SlugCreatePost, linkedin.SlugCreateVideoPost:
			if mode == "pub_bad_json" {
				return composio.ToolExecuteResponse{Successful: true, Data: json.RawMessage(`"bad"`)}
			}
			if mode == "pub_post_id" {
				return composio.ToolExecuteResponse{Successful: true, Data: json.RawMessage(`{"post_id":"urn:li:ugcPost:7"}`)}
			}
			return composio.ToolExecuteResponse{Successful: false, Error: "publish failed"}
		default:
			return composio.ToolExecuteResponse{Successful: false, Error: "unexpected"}
		}
	})
	liSteps, _ := linkedin.NewClient(baseSteps, linkedin.WithPollInterval(time.Millisecond), linkedin.WithMaxPollAttempts(1))

	if _, err := liSteps.PublishImagePost(t.Context(), linkedin.PublishImagePostRequest{Author: "a", Commentary: "c", Body: bytes.NewReader([]byte("x"))}); err == nil {
		t.Fatal("expected PublishImagePost poll error")
	}
	if _, err := liSteps.UploadDocumentAndWait(t.Context(), linkedin.UploadDocumentRequest{Owner: "a", Body: bytes.NewReader([]byte("x"))}); err == nil {
		t.Fatal("expected UploadDocumentAndWait poll error")
	}
	if _, err := liSteps.PublishVideoPost(t.Context(), linkedin.PublishVideoPostRequest{Commentary: "c", UploadParams: linkedin.UploadVideoParams{VideoURL: "https://cdn.example.com/v.mp4"}}); err == nil {
		t.Fatal("expected PublishVideoPost poll error")
	}

	mode = "poll_bad_json"
	if _, err := liSteps.PublishVideoPost(t.Context(), linkedin.PublishVideoPostRequest{Commentary: "c", UploadParams: linkedin.UploadVideoParams{VideoURL: "https://cdn.example.com/v.mp4"}}); !errors.Is(err, linkedin.ErrAssetNotReady) {
		t.Fatalf("poll_bad_json = %v, want ErrAssetNotReady", err)
	}

	mode = "poll_empty_obj"
	if _, err := liSteps.PublishVideoPost(t.Context(), linkedin.PublishVideoPostRequest{Commentary: "c", UploadParams: linkedin.UploadVideoParams{VideoURL: "https://cdn.example.com/v.mp4"}}); !errors.Is(err, linkedin.ErrAssetNotReady) {
		t.Fatalf("poll_empty_obj = %v, want ErrAssetNotReady", err)
	}

	mode = "publish_fail"
	if _, err := liSteps.PublishImagePost(t.Context(), linkedin.PublishImagePostRequest{Author: "a", Commentary: "c", Body: bytes.NewReader([]byte("x"))}); err == nil {
		t.Fatal("expected PublishImagePost publish error")
	}
	if _, err := liSteps.PublishVideoPost(t.Context(), linkedin.PublishVideoPostRequest{Commentary: "c", UploadParams: linkedin.UploadVideoParams{VideoURL: "https://cdn.example.com/v.mp4"}}); err == nil {
		t.Fatal("expected PublishVideoPost publish error")
	}

	mode = "vid_key_video"
	if res, err := liSteps.PublishVideoPost(t.Context(), linkedin.PublishVideoPostRequest{Commentary: "c", UploadParams: linkedin.UploadVideoParams{VideoURL: "https://cdn.example.com/v.mp4"}}); err == nil || res.VideoURN != "urn:li:video:2" {
		t.Fatalf("vid_key_video = %+v, %v", res, err)
	}

	mode = "vid_key_urn"
	if res, err := liSteps.PublishVideoPost(t.Context(), linkedin.PublishVideoPostRequest{Commentary: "c", UploadParams: linkedin.UploadVideoParams{VideoURL: "https://cdn.example.com/v.mp4"}}); err == nil || res.VideoURN != "urn:li:video:3" {
		t.Fatalf("vid_key_urn = %+v, %v", res, err)
	}

	mode = "pub_bad_json"
	if _, err := liSteps.PublishImagePost(t.Context(), linkedin.PublishImagePostRequest{Author: "a", Commentary: "c", Body: bytes.NewReader([]byte("x"))}); !errors.Is(err, linkedin.ErrPublishResultUncertain) {
		t.Fatalf("image pub_bad_json = %v, want ErrPublishResultUncertain", err)
	}
	if _, err := liSteps.PublishVideoPost(t.Context(), linkedin.PublishVideoPostRequest{Commentary: "c", UploadParams: linkedin.UploadVideoParams{VideoURL: "https://cdn.example.com/v.mp4"}}); !errors.Is(err, linkedin.ErrPublishResultUncertain) {
		t.Fatalf("video pub_bad_json = %v, want ErrPublishResultUncertain", err)
	}

	mode = "pub_post_id"
	if res, err := liSteps.PublishVideoPost(t.Context(), linkedin.PublishVideoPostRequest{Commentary: "c", UploadParams: linkedin.UploadVideoParams{VideoURL: "https://cdn.example.com/v.mp4"}}); err != nil || res.PostID != "urn:li:ugcPost:7" {
		t.Fatalf("pub_post_id = %+v, %v", res, err)
	}

	ctx, cancel := context.WithCancel(t.Context())
	baseCancelAfterUpload := newInMemoryClient(t, nil, func(slug string, _ composio.ToolExecuteRequest) composio.ToolExecuteResponse {
		if slug == linkedin.SlugUploadVideo {
			cancel()
			return composio.ToolExecuteResponse{Successful: true, Data: json.RawMessage(`{"video_urn":"urn:li:video:9"}`)}
		}
		return composio.ToolExecuteResponse{Successful: true}
	})
	liCancel, _ := linkedin.NewClient(baseCancelAfterUpload)
	if _, err := liCancel.PublishVideoPost(ctx, linkedin.PublishVideoPostRequest{Commentary: "c", UploadParams: linkedin.UploadVideoParams{VideoURL: "https://cdn.example.com/v.mp4"}}); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled before poll = %v, want context.Canceled", err)
	}
}
