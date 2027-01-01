package instagram_test

import (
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
	instagram "github.com/promovaweb/go-sdk/connectors/composio/instagram"
)

// roundTripFunc adapts a function to [http.RoundTripper] for deterministic
// in-memory [synctest] tests without real network sockets.
type roundTripFunc func(*http.Request) (*http.Response, error)

// RoundTrip invokes f(req).
func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

// newInMemoryClient builds a [*composio.Client] backed by an in-memory
// tool-execution dispatcher so [synctest.Test] can advance fake time instantly.
func newInMemoryClient(t *testing.T, dispatch func(slug string, req composio.ToolExecuteRequest) composio.ToolExecuteResponse) *composio.Client {
	t.Helper()
	tr := roundTripFunc(func(r *http.Request) (*http.Response, error) {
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

// TestNewClientOptions validates constructor options, default pinned version,
// custom version overrides, and ToolResult.Decode (including JSON-in-string).
func TestNewClientOptions(t *testing.T) {
	t.Parallel()

	srv := composiotest.NewServer(t)
	base := srv.Client()

	if _, err := instagram.NewClient(nil); err == nil {
		t.Fatal("expected error for nil base client")
	}
	if _, err := instagram.NewClient(base, nil); err == nil {
		t.Fatal("expected error for nil option")
	}
	if _, err := instagram.NewClient(base, instagram.WithVersion("  ")); err == nil {
		t.Fatal("expected error for empty version")
	}
	if _, err := instagram.NewClient(base, instagram.WithConnectedAccountID(" ")); err == nil {
		t.Fatal("expected error for empty connected account id")
	}
	if _, err := instagram.NewClient(base, instagram.WithUserID(" ")); err == nil {
		t.Fatal("expected error for empty user id")
	}
	if _, err := instagram.NewClient(base, instagram.WithPollInterval(0)); err == nil {
		t.Fatal("expected error for zero poll interval")
	}
	if _, err := instagram.NewClient(base, instagram.WithMaxPollAttempts(0)); err == nil {
		t.Fatal("expected error for zero max poll attempts")
	}

	ig, err := instagram.NewClient(base)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	if ig.Version() != instagram.DefaultVersion {
		t.Fatalf("Version() = %q, want %q", ig.Version(), instagram.DefaultVersion)
	}

	igCustom, err := instagram.NewClient(base,
		instagram.WithVersion("20261231_01"),
		instagram.WithConnectedAccountID("ca_ig_1"),
		instagram.WithUserID("user_ig_1"),
		instagram.WithPollInterval(time.Second),
		instagram.WithMaxPollAttempts(5),
	)
	if err != nil {
		t.Fatalf("NewClient(custom) error = %v", err)
	}
	if igCustom.Version() != "20261231_01" {
		t.Fatalf("Version() = %q, want 20261231_01", igCustom.Version())
	}

	var dst map[string]string
	if err := (instagram.ToolResult{}).Decode(&dst); err == nil {
		t.Fatal("expected error decoding empty ToolResult")
	}
	if err := (instagram.ToolResult{Data: json.RawMessage(`{"id":"1"}`)}).Decode(&dst); err != nil || dst["id"] != "1" {
		t.Fatalf("Decode(object) = %v, %v", dst, err)
	}
	// JSON serialized inside a JSON string is also decoded cleanly.
	if err := (instagram.ToolResult{Data: json.RawMessage(`"{\"id\":\"2\"}"`)}).Decode(&dst); err != nil || dst["id"] != "2" {
		t.Fatalf("Decode(stringified JSON) = %v, %v", dst, err)
	}
}

// TestAll61InstagramTools invokes every one of the 61 typed Instagram toolkit
// methods via reflection, verifies required parameter validation before
// sending, and asserts pinned toolkit version and connected account ID.
func TestAll61InstagramTools(t *testing.T) {
	t.Parallel()

	srv := composiotest.NewServer(t)
	var seenCount atomic.Int32
	srv.HandleFunc("POST /api/v3.1/tools/execute/{slug}", func(w http.ResponseWriter, r *http.Request) {
		var req composio.ToolExecuteRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if req.Version != instagram.DefaultVersion {
			t.Errorf("tool %s sent version %q, want %q", r.PathValue("slug"), req.Version, instagram.DefaultVersion)
		}
		if req.ConnectedAccountID != "ca_ig_1" || req.UserID != "user_ig_1" {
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

	ig, err := instagram.NewClient(srv.Client(),
		instagram.WithConnectedAccountID("ca_ig_1"),
		instagram.WithUserID("user_ig_1"),
	)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	val := reflect.ValueOf(ig)
	typ := val.Type()
	ctxVal := reflect.ValueOf(t.Context())
	toolMethods := 0
	for i := range typ.NumMethod() {
		m := typ.Method(i)
		if m.Name == "Version" || strings.HasPrefix(m.Name, "Publish") && m.Name != "PublishMedia" {
			continue
		}
		toolMethods++
		paramPtr := reflect.New(m.Type.In(2))
		reqFields := populateRequiredFields(paramPtr.Elem())

		// Verify each required field is rejected locally when zeroed.
		for _, fi := range reqFields {
			badPtr := reflect.New(m.Type.In(2))
			badPtr.Elem().Set(paramPtr.Elem())
			badPtr.Elem().Field(fi).Set(reflect.Zero(badPtr.Elem().Field(fi).Type()))
			out := val.Method(i).Call([]reflect.Value{ctxVal, badPtr.Elem()})
			if out[2].IsNil() {
				t.Errorf("%s accepted missing required field %s", m.Name, m.Type.In(2).Field(fi).Name)
			}
		}

		// Verify valid call succeeds and hits the fake server.
		out := val.Method(i).Call([]reflect.Value{ctxVal, paramPtr.Elem()})
		if !out[2].IsNil() {
			t.Errorf("%s returned error: %v", m.Name, out[2].Interface())
		}
	}
	if toolMethods != 61 || seenCount.Load() != 61 {
		t.Fatalf("exercised %d tool methods (server saw %d), want 61", toolMethods, seenCount.Load())
	}
}

// TestPublishPhotoAndVideoWithSynctest proves multi-step photo and video
// publishing with deterministic synctest polling, inspection of the final
// publish request body, JSON-string data unwrapping, ErrPublishResultUncertain,
// partial progress return on failure, and strict refusal to publish when status
// is not FINISHED.
func TestPublishPhotoAndVideoWithSynctest(t *testing.T) {
	t.Parallel()

	t.Run("photo_always_waits_for_finished_and_sends_creation_id", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			var statusCalls atomic.Int32
			var publishArgs map[string]any
			base := newInMemoryClient(t, func(slug string, req composio.ToolExecuteRequest) composio.ToolExecuteResponse {
				switch slug {
				case instagram.SlugCreateMedia:
					// Return JSON serialized inside a string to prove unwrapToolData works.
					return composio.ToolExecuteResponse{Successful: true, LogID: "log_c", Data: json.RawMessage(`"{\"id\":\"cont_photo_1\"}"`)}
				case instagram.SlugGetPostStatus:
					if statusCalls.Add(1) == 1 {
						return composio.ToolExecuteResponse{Successful: true, Data: json.RawMessage(`{"status_code":"IN_PROGRESS"}`)}
					}
					return composio.ToolExecuteResponse{Successful: true, Data: json.RawMessage(`"{\"status_code\":\"FINISHED\"}"`)}
				case instagram.SlugPublishMedia:
					_ = json.Unmarshal(req.Arguments, &publishArgs)
					return composio.ToolExecuteResponse{Successful: true, LogID: "log_pub", Data: json.RawMessage(`{"id":"media_1"}`)}
				default:
					return composio.ToolExecuteResponse{Successful: false, Error: "unexpected slug"}
				}
			})

			ig, _ := instagram.NewClient(base, instagram.WithPollInterval(2*time.Second), instagram.WithMaxPollAttempts(5))
			res, err := ig.PublishPhoto(t.Context(), instagram.PublishPhotoRequest{
				IGUserID: "17841400000000001",
				ImageURL: "https://cdn.example.com/photo.jpg",
				Caption:  "Demo photo",
				AltText:  "Demo alt text",
			})
			if err != nil {
				t.Fatalf("PublishPhoto() error = %v", err)
			}
			if statusCalls.Load() != 2 {
				t.Fatalf("statusCalls = %d, want 2 (PublishPhoto must always wait for FINISHED)", statusCalls.Load())
			}
			if publishArgs["creation_id"] != "cont_photo_1" || publishArgs["ig_user_id"] != "17841400000000001" {
				t.Fatalf("publish body = %v, want creation_id=cont_photo_1", publishArgs)
			}
			if res.ContainerID != "cont_photo_1" || res.MediaID != "media_1" || res.Status != instagram.StatusFinished || res.PublishLogID != "log_pub" {
				t.Fatalf("PublishPhoto() = %+v", res)
			}
		})
	})

	t.Run("video_never_publishes_when_error_or_not_finished", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			var publishCalled atomic.Int32
			statusPayload := `{"status":"ERROR"}`
			base := newInMemoryClient(t, func(slug string, _ composio.ToolExecuteRequest) composio.ToolExecuteResponse {
				switch slug {
				case instagram.SlugCreateMedia:
					return composio.ToolExecuteResponse{Successful: true, Data: json.RawMessage(`{"creation_id":"cont_vid_1"}`)}
				case instagram.SlugGetPostStatus:
					return composio.ToolExecuteResponse{Successful: true, Data: json.RawMessage(statusPayload)}
				case instagram.SlugPublishMedia:
					publishCalled.Add(1)
					return composio.ToolExecuteResponse{Successful: true, Data: json.RawMessage(`{"id":"should_not_happen"}`)}
				default:
					return composio.ToolExecuteResponse{Successful: false, Error: "unexpected"}
				}
			})

			ig, _ := instagram.NewClient(base, instagram.WithPollInterval(time.Second), instagram.WithMaxPollAttempts(3))
			res, err := ig.PublishVideo(t.Context(), instagram.PublishVideoRequest{
				IGUserID: "17841400000000001",
				VideoURL: "https://cdn.example.com/reel.mp4",
			})
			if !errors.Is(err, instagram.ErrMediaNotReady) {
				t.Fatalf("PublishVideo(ERROR) = %v, want ErrMediaNotReady", err)
			}
			if res.ContainerID != "cont_vid_1" || res.Status != instagram.StatusError {
				t.Fatalf("partial result = %+v, want cont_vid_1/ERROR", res)
			}
			if publishCalled.Load() != 0 {
				t.Fatalf("publish was called %d times on ERROR status, want 0", publishCalled.Load())
			}

			statusPayload = `{"status_code":"IN_PROGRESS"}`
			res2, err := ig.PublishVideo(t.Context(), instagram.PublishVideoRequest{
				IGUserID: "17841400000000001",
				VideoURL: "https://cdn.example.com/reel.mp4",
			})
			if !errors.Is(err, instagram.ErrMediaNotReady) || res2.ContainerID != "cont_vid_1" {
				t.Fatalf("PublishVideo(exhausted) = %+v, %v", res2, err)
			}
			if publishCalled.Load() != 0 {
				t.Fatalf("publish was called %d times on IN_PROGRESS exhaustion, want 0", publishCalled.Load())
			}
		})
	})

	t.Run("video_success_uncertain_id_unknown_status_and_cancel", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			statusPayload := `{"status_code":"FINISHED"}`
			publishPayload := `{"id":"media_v2"}`
			var publishArgs map[string]any
			base := newInMemoryClient(t, func(slug string, req composio.ToolExecuteRequest) composio.ToolExecuteResponse {
				switch slug {
				case instagram.SlugCreateMedia:
					return composio.ToolExecuteResponse{Successful: true, Data: json.RawMessage(`{"id":"cont_v2"}`)}
				case instagram.SlugGetPostStatus:
					return composio.ToolExecuteResponse{Successful: true, Data: json.RawMessage(statusPayload)}
				case instagram.SlugPublishMedia:
					_ = json.Unmarshal(req.Arguments, &publishArgs)
					return composio.ToolExecuteResponse{Successful: true, LogID: "log_v2", Data: json.RawMessage(publishPayload)}
				default:
					return composio.ToolExecuteResponse{Successful: false, Error: "unexpected"}
				}
			})

			ig, _ := instagram.NewClient(base, instagram.WithPollInterval(time.Second), instagram.WithMaxPollAttempts(2))
			res, err := ig.PublishVideo(t.Context(), instagram.PublishVideoRequest{
				IGUserID:  "17841400000000001",
				VideoURL:  "https://cdn.example.com/reel.mp4",
				MediaType: "REELS",
			})
			if err != nil || res.MediaID != "media_v2" || publishArgs["creation_id"] != "cont_v2" {
				t.Fatalf("PublishVideo(ok) = %+v, %v, args=%v", res, err, publishArgs)
			}

			// Empty media_id after publish returns ErrPublishResultUncertain.
			publishPayload = `{}`
			if resUnc, err := ig.PublishVideo(t.Context(), instagram.PublishVideoRequest{IGUserID: "1", VideoURL: "https://cdn.example.com/v.mp4"}); !errors.Is(err, instagram.ErrPublishResultUncertain) || resUnc.ContainerID != "cont_v2" {
				t.Fatalf("empty media_id = %+v, %v, want ErrPublishResultUncertain", resUnc, err)
			}
			if resUnc, err := ig.PublishPhoto(t.Context(), instagram.PublishPhotoRequest{IGUserID: "1", ImageURL: "https://cdn.example.com/p.jpg"}); !errors.Is(err, instagram.ErrPublishResultUncertain) || resUnc.ContainerID != "cont_v2" {
				t.Fatalf("photo empty media_id = %+v, %v, want ErrPublishResultUncertain", resUnc, err)
			}
			publishPayload = `{"id":"media_v2"}`

			statusPayload = `{"status_code":"WEIRD"}`
			if _, err := ig.PublishVideo(t.Context(), instagram.PublishVideoRequest{IGUserID: "1", VideoURL: "https://cdn.example.com/v.mp4"}); !errors.Is(err, instagram.ErrMediaNotReady) {
				t.Fatalf("unknown status = %v, want ErrMediaNotReady", err)
			}

			statusPayload = `{"status_code":"IN_PROGRESS"}`
			ctx, cancel := context.WithTimeout(t.Context(), 500*time.Millisecond)
			defer cancel()
			if _, err := ig.PublishVideo(ctx, instagram.PublishVideoRequest{IGUserID: "1", VideoURL: "https://cdn.example.com/v.mp4"}); !errors.Is(err, context.DeadlineExceeded) {
				t.Fatalf("canceled poll = %v, want DeadlineExceeded", err)
			}
		})
	})
}

// TestPublishCarouselAndEdgeCases exercises multi-step carousel publishing,
// verifies the exact children & creation_id passed to CreateCarousel and
// PublishMedia, tests ErrPublishResultUncertain, partial progress on failure,
// and input validation.
func TestPublishCarouselAndEdgeCases(t *testing.T) {
	t.Parallel()

	srv := composiotest.NewServer(t)
	var childSeq atomic.Int32
	var carouselArgs map[string]any
	var publishArgs map[string]any
	srv.HandleTool(instagram.SlugCreateMedia, func(_ string, _ composio.ToolExecuteRequest) composio.ToolExecuteResponse {
		n := childSeq.Add(1)
		return composio.ToolExecuteResponse{Successful: true, Data: json.RawMessage(`{"id":"child_` + string('0'+n) + `"}`)}
	})
	srv.HandleTool(instagram.SlugGetPostStatus, func(_ string, _ composio.ToolExecuteRequest) composio.ToolExecuteResponse {
		return composio.ToolExecuteResponse{Successful: true, Data: json.RawMessage(`{"status_code":"FINISHED"}`)}
	})
	srv.HandleTool(instagram.SlugCreateCarousel, func(_ string, req composio.ToolExecuteRequest) composio.ToolExecuteResponse {
		_ = json.Unmarshal(req.Arguments, &carouselArgs)
		return composio.ToolExecuteResponse{Successful: true, Data: json.RawMessage(`{"id":"carousel_parent_1"}`)}
	})
	srv.HandleTool(instagram.SlugPublishMedia, func(_ string, req composio.ToolExecuteRequest) composio.ToolExecuteResponse {
		_ = json.Unmarshal(req.Arguments, &publishArgs)
		return composio.ToolExecuteResponse{Successful: true, LogID: "log_car_pub", Data: json.RawMessage(`{"id":"media_car_1"}`)}
	})

	ig, _ := instagram.NewClient(srv.Client(), instagram.WithPollInterval(time.Millisecond), instagram.WithMaxPollAttempts(2))
	res, err := ig.PublishCarousel(t.Context(), instagram.PublishCarouselRequest{
		IGUserID: "17841400000000001",
		Caption:  "Carousel demo",
		Items: []instagram.CarouselItem{
			{ImageURL: "https://cdn.example.com/1.jpg", AltText: "Slide 1"},
			{VideoURL: "https://cdn.example.com/2.mp4"},
		},
	})
	if err != nil {
		t.Fatalf("PublishCarousel() error = %v", err)
	}
	if len(res.ChildContainerIDs) != 2 || res.CarouselContainerID != "carousel_parent_1" || res.MediaID != "media_car_1" {
		t.Fatalf("PublishCarousel() = %+v", res)
	}
	if publishArgs["creation_id"] != "carousel_parent_1" || len(carouselArgs["children"].([]any)) != 2 {
		t.Fatalf("carousel/publish args mismatch: carousel=%v publish=%v", carouselArgs, publishArgs)
	}

	// Empty media_id after carousel publish returns ErrPublishResultUncertain.
	srv.HandleTool(instagram.SlugPublishMedia, func(_ string, _ composio.ToolExecuteRequest) composio.ToolExecuteResponse {
		return composio.ToolExecuteResponse{Successful: true, LogID: "log_car_empty", Data: json.RawMessage(`{}`)}
	})
	if _, carErr := ig.PublishCarousel(t.Context(), instagram.PublishCarouselRequest{
		IGUserID: "17841400000000001",
		Items:    []instagram.CarouselItem{{ImageURL: "1"}, {ImageURL: "2"}},
	}); !errors.Is(carErr, instagram.ErrPublishResultUncertain) {
		t.Fatalf("carousel empty media_id = %v, want ErrPublishResultUncertain", carErr)
	}

	// Partial progress preserved when publish fails.
	srv.HandleTool(instagram.SlugPublishMedia, func(_ string, _ composio.ToolExecuteRequest) composio.ToolExecuteResponse {
		return composio.ToolExecuteResponse{Successful: false, LogID: "log_pub_fail", Error: "Instagram Graph error code 9007"}
	})
	partial, err := ig.PublishCarousel(t.Context(), instagram.PublishCarouselRequest{
		IGUserID: "17841400000000001",
		Items:    []instagram.CarouselItem{{ImageURL: "1"}, {ImageURL: "2"}},
	})
	if !errors.Is(err, composio.ErrProviderError) || len(partial.ChildContainerIDs) != 2 || partial.CarouselContainerID != "carousel_parent_1" {
		t.Fatalf("partial carousel = %+v, %v", partial, err)
	}

	// Validation errors.
	if _, err := ig.PublishPhoto(t.Context(), instagram.PublishPhotoRequest{}); err == nil {
		t.Fatal("expected error for missing ig_user_id")
	}
	if _, err := ig.PublishPhoto(t.Context(), instagram.PublishPhotoRequest{IGUserID: "1"}); err == nil {
		t.Fatal("expected error for missing image_url")
	}
	if _, err := ig.PublishVideo(t.Context(), instagram.PublishVideoRequest{}); err == nil {
		t.Fatal("expected error for missing ig_user_id")
	}
	if _, err := ig.PublishVideo(t.Context(), instagram.PublishVideoRequest{IGUserID: "1"}); err == nil {
		t.Fatal("expected error for missing video_url")
	}
	if _, err := ig.PublishCarousel(t.Context(), instagram.PublishCarouselRequest{}); err == nil {
		t.Fatal("expected error for missing ig_user_id")
	}
	if _, err := ig.PublishCarousel(t.Context(), instagram.PublishCarouselRequest{IGUserID: "1", Items: []instagram.CarouselItem{{ImageURL: "a"}}}); err == nil {
		t.Fatal("expected error for <2 carousel items")
	}
	if _, err := ig.PublishCarousel(t.Context(), instagram.PublishCarouselRequest{IGUserID: "1", Items: []instagram.CarouselItem{{}, {}}}); err == nil {
		t.Fatal("expected error for empty carousel item")
	}
}

// TestHelperErrorBranches covers every remaining failure branch in
// PublishPhoto, PublishVideo, PublishCarousel, and execute.
func TestHelperErrorBranches(t *testing.T) {
	t.Parallel()

	base0 := newInMemoryClient(t, func(string, composio.ToolExecuteRequest) composio.ToolExecuteResponse {
		return composio.ToolExecuteResponse{Successful: true}
	})
	ig0, _ := instagram.NewClient(base0)
	if _, _, err := ig0.UpdateWelcomeFlow(t.Context(), instagram.UpdateWelcomeFlowParams{
		FlowID:             "flow_1",
		WelcomeMessageFlow: []json.RawMessage{json.RawMessage("{invalid")},
	}); err == nil {
		t.Fatal("expected marshal error for invalid json.RawMessage")
	}

	// Pre-canceled context inside waitForContainerReady (canceled right after create).
	canceledCtx, cancel := context.WithCancel(t.Context())
	baseCreateOK := newInMemoryClient(t, func(slug string, _ composio.ToolExecuteRequest) composio.ToolExecuteResponse {
		if slug == instagram.SlugCreateMedia {
			cancel()
			return composio.ToolExecuteResponse{Successful: true, Data: json.RawMessage(`{"id":"c_1"}`)}
		}
		return composio.ToolExecuteResponse{Successful: false, Error: "poll error"}
	})
	igCreateOK, _ := instagram.NewClient(baseCreateOK)
	if _, err := igCreateOK.PublishPhoto(canceledCtx, instagram.PublishPhotoRequest{IGUserID: "1", ImageURL: "https://cdn.example.com/a.jpg"}); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled on pre-poll cancel, got %v", err)
	}

	// Create failure.
	baseFailCreate := newInMemoryClient(t, func(string, composio.ToolExecuteRequest) composio.ToolExecuteResponse {
		return composio.ToolExecuteResponse{Successful: false, Error: "create failed"}
	})
	igFailCreate, _ := instagram.NewClient(baseFailCreate)
	if _, err := igFailCreate.PublishPhoto(t.Context(), instagram.PublishPhotoRequest{IGUserID: "1", ImageURL: "u"}); err == nil {
		t.Fatal("expected PublishPhoto create error")
	}
	if _, err := igFailCreate.PublishVideo(t.Context(), instagram.PublishVideoRequest{IGUserID: "1", VideoURL: "u"}); err == nil {
		t.Fatal("expected PublishVideo create error")
	}
	if _, err := igFailCreate.PublishCarousel(t.Context(), instagram.PublishCarouselRequest{IGUserID: "1", Items: []instagram.CarouselItem{{ImageURL: "1"}, {ImageURL: "2"}}}); err == nil {
		t.Fatal("expected PublishCarousel child create error")
	}

	// Empty container ID (and invalid JSON in Data).
	baseEmptyID := newInMemoryClient(t, func(string, composio.ToolExecuteRequest) composio.ToolExecuteResponse {
		return composio.ToolExecuteResponse{Successful: true, Data: json.RawMessage(`"not-obj"`)}
	})
	igEmptyID, _ := instagram.NewClient(baseEmptyID)
	if _, err := igEmptyID.PublishPhoto(t.Context(), instagram.PublishPhotoRequest{IGUserID: "1", ImageURL: "u"}); err == nil {
		t.Fatal("expected PublishPhoto empty id error")
	}
	if _, err := igEmptyID.PublishVideo(t.Context(), instagram.PublishVideoRequest{IGUserID: "1", VideoURL: "u"}); err == nil {
		t.Fatal("expected PublishVideo empty id error")
	}
	if _, err := igEmptyID.PublishCarousel(t.Context(), instagram.PublishCarouselRequest{IGUserID: "1", Items: []instagram.CarouselItem{{ImageURL: "1"}, {ImageURL: "2"}}}); err == nil {
		t.Fatal("expected PublishCarousel empty child id error")
	}

	// Poll failure, bad status JSON, parent failure, parent empty ID, parent poll failure, publish failure.
	mode := "poll_fail"
	var step atomic.Int32
	baseSteps := newInMemoryClient(t, func(slug string, _ composio.ToolExecuteRequest) composio.ToolExecuteResponse {
		switch slug {
		case instagram.SlugCreateMedia:
			return composio.ToolExecuteResponse{Successful: true, Data: json.RawMessage(`{"id":"c_1"}`)}
		case instagram.SlugGetPostStatus:
			if mode == "poll_fail" {
				return composio.ToolExecuteResponse{Successful: false, Error: "status failed"}
			}
			if mode == "poll_bad_json" {
				return composio.ToolExecuteResponse{Successful: true, Data: json.RawMessage(`"bad"`)}
			}
			if mode == "parent_poll_fail" && step.Add(1) > 2 {
				return composio.ToolExecuteResponse{Successful: false, Error: "parent status failed"}
			}
			return composio.ToolExecuteResponse{Successful: true, Data: json.RawMessage(`{"status_code":"FINISHED"}`)}
		case instagram.SlugCreateCarousel:
			if mode == "parent_fail" {
				return composio.ToolExecuteResponse{Successful: false, Error: "parent failed"}
			}
			if mode == "parent_empty" {
				return composio.ToolExecuteResponse{Successful: true, Data: json.RawMessage(`{}`)}
			}
			return composio.ToolExecuteResponse{Successful: true, Data: json.RawMessage(`{"id":"parent_1"}`)}
		case instagram.SlugPublishMedia:
			return composio.ToolExecuteResponse{Successful: false, Error: "publish failed"}
		default:
			return composio.ToolExecuteResponse{Successful: false, Error: "unexpected"}
		}
	})
	igSteps, _ := instagram.NewClient(baseSteps, instagram.WithPollInterval(time.Millisecond), instagram.WithMaxPollAttempts(1))

	if _, err := igSteps.PublishPhoto(t.Context(), instagram.PublishPhotoRequest{IGUserID: "1", ImageURL: "u"}); err == nil {
		t.Fatal("expected PublishPhoto poll error")
	}
	if _, err := igSteps.PublishCarousel(t.Context(), instagram.PublishCarouselRequest{IGUserID: "1", Items: []instagram.CarouselItem{{ImageURL: "1"}, {ImageURL: "2"}}}); err == nil {
		t.Fatal("expected PublishCarousel child poll error")
	}

	mode = "poll_bad_json"
	if _, err := igSteps.PublishPhoto(t.Context(), instagram.PublishPhotoRequest{IGUserID: "1", ImageURL: "u"}); !errors.Is(err, instagram.ErrMediaNotReady) {
		t.Fatalf("expected ErrMediaNotReady on bad status json, got %v", err)
	}

	mode = "parent_fail"
	if _, err := igSteps.PublishCarousel(t.Context(), instagram.PublishCarouselRequest{IGUserID: "1", Items: []instagram.CarouselItem{{ImageURL: "1"}, {ImageURL: "2"}}}); err == nil {
		t.Fatal("expected parent create error")
	}

	mode = "parent_empty"
	if _, err := igSteps.PublishCarousel(t.Context(), instagram.PublishCarouselRequest{IGUserID: "1", Items: []instagram.CarouselItem{{ImageURL: "1"}, {ImageURL: "2"}}}); err == nil {
		t.Fatal("expected parent empty id error")
	}

	mode = "parent_poll_fail"
	step.Store(0)
	if _, err := igSteps.PublishCarousel(t.Context(), instagram.PublishCarouselRequest{IGUserID: "1", Items: []instagram.CarouselItem{{ImageURL: "1"}, {ImageURL: "2"}}}); err == nil {
		t.Fatal("expected parent poll error")
	}

	mode = "publish_fail"
	if _, err := igSteps.PublishPhoto(t.Context(), instagram.PublishPhotoRequest{IGUserID: "1", ImageURL: "u"}); err == nil {
		t.Fatal("expected PublishPhoto publish error")
	}
	if _, err := igSteps.PublishVideo(t.Context(), instagram.PublishVideoRequest{IGUserID: "1", VideoURL: "u"}); err == nil {
		t.Fatal("expected PublishVideo publish error")
	}
}
