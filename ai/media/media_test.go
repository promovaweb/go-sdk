package media_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/promovaweb/go-sdk/ai"
	"github.com/promovaweb/go-sdk/ai/media"
)

func makeTestPNG(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	img.Set(0, 0, color.RGBA{R: 255, G: 0, B: 0, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("png.Encode: %v", err)
	}
	return buf.Bytes()
}

func TestOpenAIClient_GenerateImage(t *testing.T) {
	pngBytes := makeTestPNG(t, 4, 3)
	b64 := base64.StdEncoding.EncodeToString(pngBytes)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/images/generations" {
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer sk-test-secret-123" {
			t.Errorf("unexpected Authorization: %q", got)
		}

		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		if body["prompt"] != "um gato astronauta" {
			t.Errorf("unexpected prompt: %v", body["prompt"])
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]any{
				{
					"b64_json":       b64,
					"revised_prompt": "um gato astronauta em estilo realista",
				},
			},
		})
	}))
	defer srv.Close()

	client, err := media.NewOpenAIClient(media.Config{
		APIKey:  ai.Secret("sk-test-secret-123"),
		BaseURL: srv.URL,
	}, media.WithHTTPClient(srv.Client()))
	if err != nil {
		t.Fatalf("NewOpenAIClient: %v", err)
	}

	res, err := client.Generate(context.Background(), media.ImageRequest{
		Prompt: "um gato astronauta",
		Size:   "1024x1024",
	})
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if !bytes.Equal(res.Bytes, pngBytes) {
		t.Fatalf("expected %d png bytes, got %d", len(pngBytes), len(res.Bytes))
	}
	if res.MimeType != "image/png" {
		t.Errorf("expected image/png, got %q", res.MimeType)
	}
	if res.Width != 4 || res.Height != 3 {
		t.Errorf("expected 4x3, got %dx%d", res.Width, res.Height)
	}
	if res.RevisedPrompt != "um gato astronauta em estilo realista" {
		t.Errorf("unexpected revised_prompt: %q", res.RevisedPrompt)
	}
}

func TestOpenAIClient_EditImage(t *testing.T) {
	origPNG := makeTestPNG(t, 2, 2)
	maskPNG := makeTestPNG(t, 2, 2)
	outPNG := makeTestPNG(t, 6, 5)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/images/edits" {
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
		}
		if !strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data;") {
			t.Errorf("expected multipart/form-data, got %q", r.Header.Get("Content-Type"))
		}
		if err := r.ParseMultipartForm(10 << 20); err != nil {
			t.Fatalf("ParseMultipartForm: %v", err)
		}
		if got := r.FormValue("prompt"); got != "adicione um chapeu" {
			t.Errorf("unexpected prompt: %q", got)
		}
		if got := r.FormValue("model"); got != "gpt-image-1" {
			t.Errorf("unexpected model: %q", got)
		}

		imgFile, _, err := r.FormFile("image")
		if err != nil {
			t.Fatalf("FormFile(image): %v", err)
		}
		defer imgFile.Close()
		gotImg, _ := io.ReadAll(imgFile)
		if !bytes.Equal(gotImg, origPNG) {
			t.Errorf("uploaded image mismatch")
		}

		maskFile, _, err := r.FormFile("mask")
		if err != nil {
			t.Fatalf("FormFile(mask): %v", err)
		}
		defer maskFile.Close()
		gotMask, _ := io.ReadAll(maskFile)
		if !bytes.Equal(gotMask, maskPNG) {
			t.Errorf("uploaded mask mismatch")
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]any{
				{"b64_json": base64.StdEncoding.EncodeToString(outPNG)},
			},
		})
	}))
	defer srv.Close()

	client, err := media.NewOpenAIClient(media.Config{
		APIKey:  ai.Secret("sk-edit-key"),
		BaseURL: srv.URL,
	}, media.WithHTTPClient(srv.Client()))
	if err != nil {
		t.Fatalf("NewOpenAIClient: %v", err)
	}

	res, err := client.Edit(context.Background(), media.ImageEditRequest{
		Prompt: "adicione um chapeu",
		Image:  origPNG,
		Mask:   maskPNG,
	})
	if err != nil {
		t.Fatalf("Edit: %v", err)
	}
	if res.Width != 6 || res.Height != 5 || res.MimeType != "image/png" {
		t.Errorf("unexpected edit result: %dx%d %s", res.Width, res.Height, res.MimeType)
	}
}

func TestOpenAIClient_AnalyzeVision(t *testing.T) {
	pngBytes := makeTestPNG(t, 2, 2)
	expectedDataURI := "data:image/png;base64," + base64.StdEncoding.EncodeToString(pngBytes)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/chat/completions" {
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
		}
		var body struct {
			Model    string `json:"model"`
			Messages []struct {
				Role    string `json:"role"`
				Content []struct {
					Type     string `json:"type"`
					Text     string `json:"text"`
					ImageURL *struct {
						URL    string `json:"url"`
						Detail string `json:"detail"`
					} `json:"image_url"`
				} `json:"content"`
			} `json:"messages"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode vision body: %v", err)
		}
		if len(body.Messages) != 1 || len(body.Messages[0].Content) != 2 {
			t.Fatalf("unexpected messages structure: %+v", body.Messages)
		}
		imgPart := body.Messages[0].Content[1]
		if imgPart.Type != "image_url" || imgPart.ImageURL == nil || imgPart.ImageURL.URL != expectedDataURI {
			t.Errorf("unexpected image_url part: %+v", imgPart)
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"model": "gpt-4o-mini",
			"choices": []map[string]any{
				{"message": map[string]any{"content": "Uma imagem vermelha 2x2."}},
			},
			"usage": map[string]any{
				"prompt_tokens":     42,
				"completion_tokens": 8,
				"total_tokens":      50,
			},
		})
	}))
	defer srv.Close()

	client, err := media.NewOpenAIClient(media.Config{
		APIKey:  ai.Secret("sk-vision-key"),
		BaseURL: srv.URL,
	}, media.WithHTTPClient(srv.Client()))
	if err != nil {
		t.Fatalf("NewOpenAIClient: %v", err)
	}

	res, err := client.Analyze(context.Background(), media.VisionRequest{
		Prompt:     "Descreva a imagem",
		ImageBytes: pngBytes,
		Detail:     "low",
	})
	if err != nil {
		t.Fatalf("Analyze: %v", err)
	}
	if res.Text != "Uma imagem vermelha 2x2." {
		t.Errorf("unexpected text: %q", res.Text)
	}
	if res.Usage.InputTokens != 42 || res.Usage.OutputTokens != 8 || res.Usage.TotalTokens != 50 {
		t.Errorf("unexpected usage: %+v", res.Usage)
	}
}

func TestOpenAIClient_TranscribeAudio(t *testing.T) {
	audioData := []byte("fake-mp3-audio-bytes")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/audio/transcriptions" {
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
		}
		if err := r.ParseMultipartForm(10 << 20); err != nil {
			t.Fatalf("ParseMultipartForm: %v", err)
		}
		if got := r.FormValue("model"); got != "gpt-4o-transcribe" {
			t.Errorf("unexpected model: %q", got)
		}
		if got := r.FormValue("language"); got != "pt" {
			t.Errorf("unexpected language: %q", got)
		}
		if got := r.FormValue("response_format"); got != "verbose_json" {
			t.Errorf("unexpected response_format: %q", got)
		}

		f, hdr, err := r.FormFile("file")
		if err != nil {
			t.Fatalf("FormFile(file): %v", err)
		}
		defer f.Close()
		if hdr.Filename != "reuniao.mp3" {
			t.Errorf("unexpected filename: %q", hdr.Filename)
		}
		gotAudio, _ := io.ReadAll(f)
		if !bytes.Equal(gotAudio, audioData) {
			t.Errorf("audio payload mismatch")
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"text":     "Ola mundo. Teste de transcricao.",
			"language": "portuguese",
			"duration": 4.25,
			"segments": []map[string]any{
				{"id": 0, "start": 0.0, "end": 1.8, "text": "Ola mundo."},
				{"id": 1, "start": 1.8, "end": 4.25, "text": "Teste de transcricao."},
			},
		})
	}))
	defer srv.Close()

	client, err := media.NewOpenAIClient(media.Config{
		APIKey:  ai.Secret("sk-transcribe-key"),
		BaseURL: srv.URL,
	}, media.WithHTTPClient(srv.Client()))
	if err != nil {
		t.Fatalf("NewOpenAIClient: %v", err)
	}

	res, err := client.Transcribe(context.Background(), media.TranscribeRequest{
		Model:    "gpt-4o-transcribe",
		Audio:    audioData,
		Filename: "reuniao.mp3",
		Language: "pt",
	})
	if err != nil {
		t.Fatalf("Transcribe: %v", err)
	}
	if res.Text != "Ola mundo. Teste de transcricao." {
		t.Errorf("unexpected text: %q", res.Text)
	}
	if res.Language != "portuguese" || res.DurationSeconds != 4.25 {
		t.Errorf("unexpected metadata: lang=%q dur=%v", res.Language, res.DurationSeconds)
	}
	if len(res.Segments) != 2 || res.Segments[1].End != 4.25 {
		t.Errorf("unexpected segments: %+v", res.Segments)
	}
}

func TestOpenAIClient_SynthesizeSpeech(t *testing.T) {
	expectedAudio := []byte("ID3-fake-mp3-stream")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/audio/speech" {
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode speech body: %v", err)
		}
		if body["input"] != "Bem-vindo ao go-sdk." {
			t.Errorf("unexpected input: %v", body["input"])
		}
		if body["voice"] != "nova" {
			t.Errorf("unexpected voice: %v", body["voice"])
		}
		w.Header().Set("Content-Type", "audio/mpeg")
		_, _ = w.Write(expectedAudio)
	}))
	defer srv.Close()

	client, err := media.NewOpenAIClient(media.Config{
		APIKey:  ai.Secret("sk-tts-key"),
		BaseURL: srv.URL,
	}, media.WithHTTPClient(srv.Client()))
	if err != nil {
		t.Fatalf("NewOpenAIClient: %v", err)
	}

	res, err := client.Synthesize(context.Background(), media.SpeechRequest{
		Input: "Bem-vindo ao go-sdk.",
		Voice: "nova",
	})
	if err != nil {
		t.Fatalf("Synthesize: %v", err)
	}
	if !bytes.Equal(res.Bytes, expectedAudio) {
		t.Errorf("audio bytes mismatch")
	}
	if res.MimeType != "audio/mpeg" {
		t.Errorf("expected audio/mpeg, got %q", res.MimeType)
	}
}

func TestOpenAIClient_APIErrorRedactsAPIKey(t *testing.T) {
	secretKey := "sk-super-secret-value-99999"

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Request-Id", "req_err_123")
		w.WriteHeader(http.StatusTooManyRequests)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"error": map[string]any{
				"message": "Rate limit exceeded for key " + secretKey,
				"type":    "rate_limit_error",
				"code":    "rate_limit_exceeded",
			},
		})
	}))
	defer srv.Close()

	client, err := media.NewOpenAIClient(media.Config{
		APIKey:  ai.Secret(secretKey),
		BaseURL: srv.URL,
	}, media.WithHTTPClient(srv.Client()))
	if err != nil {
		t.Fatalf("NewOpenAIClient: %v", err)
	}

	_, err = client.Generate(context.Background(), media.ImageRequest{Prompt: "teste"})
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	var apiErr *media.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *media.APIError, got %T", err)
	}
	if apiErr.StatusCode != http.StatusTooManyRequests || !apiErr.Retryable() {
		t.Errorf("expected retryable 429, got status=%d retryable=%v", apiErr.StatusCode, apiErr.Retryable())
	}
	if apiErr.RequestID != "req_err_123" {
		t.Errorf("expected request_id req_err_123, got %q", apiErr.RequestID)
	}
	if strings.Contains(apiErr.Message, secretKey) || strings.Contains(apiErr.Error(), secretKey) {
		t.Fatalf("APIKey leaked in error: %s", apiErr.Error())
	}
	if !strings.Contains(apiErr.Message, "[REDACTED]") {
		t.Errorf("expected [REDACTED] in message, got %q", apiErr.Message)
	}
}

func TestMockClient(t *testing.T) {
	mock := media.NewMockClient().
		WithImageResult(media.ImageResult{URL: "https://example.com/img.png", MimeType: "image/png"}).
		WithImageEditResult(media.ImageResult{URL: "https://example.com/edit.png", MimeType: "image/png"}).
		WithVisionResult(media.VisionResult{Text: "descricao mock", Model: "mock-vision"}).
		WithTranscribeResult(media.TranscribeResult{
			Text:            "texto mock",
			Language:        "pt",
			DurationSeconds: 2.5,
			Segments:        []media.TranscribeSegment{{Start: 0, End: 2.5, Text: "texto mock"}},
		}).
		WithSpeechResult(media.SpeechResult{Bytes: []byte("audio"), MimeType: "audio/mpeg"})

	ctx := context.Background()

	img, err := mock.Generate(ctx, media.ImageRequest{Prompt: "sol"})
	if err != nil || img.URL != "https://example.com/img.png" {
		t.Fatalf("unexpected Generate: %+v, %v", img, err)
	}

	edited, err := mock.Edit(ctx, media.ImageEditRequest{Prompt: "lua", Image: []byte("png")})
	if err != nil || edited.URL != "https://example.com/edit.png" {
		t.Fatalf("unexpected Edit: %+v, %v", edited, err)
	}

	vis, err := mock.Analyze(ctx, media.VisionRequest{Prompt: "o que ha aqui?", ImageURL: "https://example.com/img.png"})
	if err != nil || vis.Text != "descricao mock" {
		t.Fatalf("unexpected Analyze: %+v, %v", vis, err)
	}

	tr, err := mock.Transcribe(ctx, media.TranscribeRequest{Audio: []byte("mp3")})
	if err != nil || tr.Text != "texto mock" || len(tr.Segments) != 1 {
		t.Fatalf("unexpected Transcribe: %+v, %v", tr, err)
	}

	sp, err := mock.Synthesize(ctx, media.SpeechRequest{Input: "ola"})
	if err != nil || string(sp.Bytes) != "audio" {
		t.Fatalf("unexpected Synthesize: %+v, %v", sp, err)
	}

	if len(mock.GenerateCalls()) != 1 || len(mock.EditCalls()) != 1 ||
		len(mock.AnalyzeCalls()) != 1 || len(mock.TranscribeCalls()) != 1 ||
		len(mock.SynthesizeCalls()) != 1 {
		t.Fatalf("expected 1 call recorded per method")
	}

	mock.Reset()
	if len(mock.GenerateCalls()) != 0 || len(mock.SynthesizeCalls()) != 0 {
		t.Fatalf("expected calls to be cleared after Reset")
	}
}

func TestConcurrency(t *testing.T) {
	pngBytes := makeTestPNG(t, 1, 1)
	b64 := base64.StdEncoding.EncodeToString(pngBytes)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/images/generations":
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": []map[string]any{{"b64_json": b64}},
			})
		case "/audio/speech":
			w.Header().Set("Content-Type", "audio/mpeg")
			_, _ = w.Write([]byte("mp3"))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	client, err := media.NewOpenAIClient(media.Config{
		APIKey:  ai.Secret("sk-concurrent-key"),
		BaseURL: srv.URL,
	}, media.WithHTTPClient(srv.Client()))
	if err != nil {
		t.Fatalf("NewOpenAIClient: %v", err)
	}

	mock := media.NewMockClient().
		WithImageResult(media.ImageResult{Bytes: pngBytes, MimeType: "image/png"}).
		WithSpeechResult(media.SpeechResult{Bytes: []byte("mp3"), MimeType: "audio/mpeg"})

	const workers = 16
	var wg sync.WaitGroup
	wg.Add(workers * 2)

	for range workers {
		go func() {
			defer wg.Done()
			if _, err := client.Generate(context.Background(), media.ImageRequest{Prompt: "concurrent"}); err != nil {
				t.Errorf("client.Generate: %v", err)
			}
			if _, err := client.Synthesize(context.Background(), media.SpeechRequest{Input: "concurrent"}); err != nil {
				t.Errorf("client.Synthesize: %v", err)
			}
		}()
		go func() {
			defer wg.Done()
			if _, err := mock.Generate(context.Background(), media.ImageRequest{Prompt: "concurrent"}); err != nil {
				t.Errorf("mock.Generate: %v", err)
			}
			if _, err := mock.Synthesize(context.Background(), media.SpeechRequest{Input: "concurrent"}); err != nil {
				t.Errorf("mock.Synthesize: %v", err)
			}
		}()
	}

	wg.Wait()

	if got := len(mock.GenerateCalls()); got != workers {
		t.Errorf("expected %d mock generate calls, got %d", workers, got)
	}
	if got := len(mock.SynthesizeCalls()); got != workers {
		t.Errorf("expected %d mock synthesize calls, got %d", workers, got)
	}
}
