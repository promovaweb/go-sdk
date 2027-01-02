package gemini_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/ai"
	"github.com/promovaweb/go-sdk/ai/provider/gemini"
)

func TestNewValidation(t *testing.T) {
	if _, err := gemini.New(gemini.Config{}); !errors.Is(err, gemini.ErrMissingAPIKey) {
		t.Fatalf("esperado ErrMissingAPIKey, obtido %v", err)
	}
}

func TestChatMultimodalStructuredAndCachedContent(t *testing.T) {
	const secretKey = "AIzaSySecretKeyForTesting1234567890"
	var gotKey string
	var gotBody map[string]any

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1beta/models/gemini-2.5-flash:generateContent" {
			t.Errorf("path inesperado: %s", r.URL.Path)
		}
		gotKey = r.Header.Get("x-goog-api-key")
		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			t.Errorf("decode body: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{
			"modelVersion": "gemini-2.5-flash",
			"candidates": [{
				"content": {"role": "model", "parts": [{"text": "{\"ok\":true}"}]},
				"finishReason": "STOP"
			}],
			"usageMetadata": {
				"promptTokenCount": 80,
				"candidatesTokenCount": 12,
				"totalTokenCount": 92,
				"cachedContentTokenCount": 40
			}
		}`)
	}))
	defer srv.Close()

	p, err := gemini.New(
		gemini.Config{APIKey: secretKey, BaseURL: srv.URL, DefaultModel: "gemini-2.5-flash"},
		gemini.WithCachedContent("cachedContents/ctx-1"),
	)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	resp, err := p.Chat(context.Background(), ai.ChatRequest{
		Messages: []ai.Message{
			ai.SystemMessage("Retorne JSON."),
			{
				Role: ai.RoleUser,
				Parts: []ai.Part{
					ai.TextPart("Descreva a imagem e o audio"),
					ai.ImageURLPart("https://example.com/foto.jpg"),
					ai.AudioPart("audio/wav", []byte("RIFF")),
				},
			},
		},
		JSONSchema: json.RawMessage(`{"type":"object","properties":{"ok":{"type":"boolean"}}}`),
	})
	if err != nil {
		t.Fatalf("Chat: %v", err)
	}

	if gotKey != secretKey {
		t.Fatalf("header x-goog-api-key esperado %q, obtido %q", secretKey, gotKey)
	}
	if gotBody["cachedContent"] != "cachedContents/ctx-1" {
		t.Fatalf("cachedContent inesperado: %#v", gotBody["cachedContent"])
	}
	if resp.Provider != gemini.ProviderName || resp.Message.Text() != `{"ok":true}` {
		t.Fatalf("resposta inesperada: %+v", resp)
	}
	if resp.Usage.InputTokens != 80 || resp.Usage.OutputTokens != 12 || resp.Usage.TotalTokens != 92 {
		t.Fatalf("usage inesperado: %+v", resp.Usage)
	}
}

func TestChatToolCalling(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{
			"candidates": [{
				"content": {
					"role": "model",
					"parts": [{"functionCall": {"name": "buscar_cep", "args": {"cep": "01001-000"}}}]
				},
				"finishReason": "STOP"
			}],
			"usageMetadata": {"promptTokenCount": 20, "candidatesTokenCount": 10, "totalTokenCount": 30}
		}`)
	}))
	defer srv.Close()

	p, err := gemini.New(gemini.Config{
		APIKey:       "AIzaSyToolsKey1234567890abcdef",
		BaseURL:      srv.URL,
		DefaultModel: "gemini-2.5-flash",
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	resp, err := p.Chat(context.Background(), ai.ChatRequest{
		Messages: []ai.Message{ai.UserMessage("Busque o CEP 01001-000")},
		Tools: []ai.ToolDefinition{{
			Name:        "buscar_cep",
			Description: "Consulta endereco por CEP",
			Parameters:  json.RawMessage(`{"type":"object","properties":{"cep":{"type":"string"}}}`),
		}},
	})
	if err != nil {
		t.Fatalf("Chat: %v", err)
	}
	if len(resp.Message.ToolCalls) != 1 || resp.Message.ToolCalls[0].Name != "buscar_cep" {
		t.Fatalf("tool calls inesperados: %+v", resp.Message.ToolCalls)
	}
}

func TestStreamSSE(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.URL.RawQuery, "alt=sse") {
			t.Errorf("esperado alt=sse na query, obtido %q", r.URL.RawQuery)
		}
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprintln(w, `data: {"candidates":[{"content":{"parts":[{"text":"Ola "}]}}]}`)
		fmt.Fprintln(w)
		fmt.Fprintln(w, `data: {"candidates":[{"content":{"parts":[{"text":"Gemini"}]},"finishReason":"STOP"}],"usageMetadata":{"promptTokenCount":5,"candidatesTokenCount":3,"totalTokenCount":8}}`)
		fmt.Fprintln(w)
	}))
	defer srv.Close()

	p, err := gemini.New(gemini.Config{
		APIKey:       "AIzaSyStreamKey1234567890abcdef",
		BaseURL:      srv.URL,
		DefaultModel: "gemini-2.5-flash",
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	ch, err := p.Stream(context.Background(), ai.ChatRequest{
		Messages: []ai.Message{ai.UserMessage("Oi")},
	})
	if err != nil {
		t.Fatalf("Stream: %v", err)
	}

	var sb strings.Builder
	var lastUsage *ai.Usage
	for chunk := range ch {
		if chunk.Err != nil {
			t.Fatalf("chunk erro: %v", chunk.Err)
		}
		sb.WriteString(chunk.Delta)
		if chunk.Usage != nil {
			lastUsage = chunk.Usage
		}
	}
	if sb.String() != "Ola Gemini" {
		t.Fatalf("texto inesperado: %q", sb.String())
	}
	if lastUsage == nil || lastUsage.TotalTokens != 8 {
		t.Fatalf("usage inesperado: %+v", lastUsage)
	}
}

func TestEmbed(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1beta/models/text-embedding-004:embedContent" {
			t.Errorf("path inesperado: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"embedding": {"values": [0.1, 0.2, 0.3]}}`)
	}))
	defer srv.Close()

	p, err := gemini.New(gemini.Config{
		APIKey:       "AIzaSyEmbedKey1234567890abcdef",
		BaseURL:      srv.URL,
		DefaultModel: "text-embedding-004",
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	resp, err := p.Embed(context.Background(), ai.EmbedRequest{
		Inputs: []string{"go-sdk", "gemini"},
	})
	if err != nil {
		t.Fatalf("Embed: %v", err)
	}
	if len(resp.Embeddings) != 2 || len(resp.Embeddings[0]) != 3 {
		t.Fatalf("embeddings inesperados: %+v", resp.Embeddings)
	}
}

func TestRetryOn429WithRetryAfter(t *testing.T) {
	var attempts atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if attempts.Add(1) == 1 {
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(http.StatusTooManyRequests)
			fmt.Fprint(w, `{"error":{"code":429,"message":"quota exceeded","status":"RESOURCE_EXHAUSTED"}}`)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"candidates":[{"content":{"parts":[{"text":"ok"}]},"finishReason":"STOP"}]}`)
	}))
	defer srv.Close()

	p, err := gemini.New(
		gemini.Config{APIKey: "AIzaSyRetryKey1234567890abcdef", BaseURL: srv.URL, DefaultModel: "gemini-2.5-flash"},
		gemini.WithMaxRetries(2),
		gemini.WithBaseDelay(5*time.Millisecond),
	)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	resp, err := p.Chat(context.Background(), ai.ChatRequest{
		Messages: []ai.Message{ai.UserMessage("ping")},
	})
	if err != nil {
		t.Fatalf("Chat apos retry: %v", err)
	}
	if resp.Message.Text() != "ok" || attempts.Load() != 2 {
		t.Fatalf("esperado 2 tentativas e 'ok', obtido attempts=%d text=%q", attempts.Load(), resp.Message.Text())
	}
}

func TestSecretRedactionOn401And500(t *testing.T) {
	const secretKey = "AIzaSySuperSecretGeminiKey999999"

	for _, status := range []int{http.StatusUnauthorized, http.StatusInternalServerError} {
		t.Run(fmt.Sprintf("status_%d", status), func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(status)
				fmt.Fprintf(w, `{"error":{"code":%d,"message":"failed for https://api.example?key=%s","status":"UNAUTHENTICATED"}}`, status, secretKey)
			}))
			defer srv.Close()

			p, err := gemini.New(
				gemini.Config{APIKey: secretKey, BaseURL: srv.URL, DefaultModel: "gemini-2.5-flash"},
				gemini.WithMaxRetries(0),
			)
			if err != nil {
				t.Fatalf("New: %v", err)
			}

			_, err = p.Chat(context.Background(), ai.ChatRequest{
				Messages: []ai.Message{ai.UserMessage("oi")},
			})
			if err == nil {
				t.Fatalf("esperado erro para status %d", status)
			}
			if strings.Contains(err.Error(), secretKey) {
				t.Fatalf("chave vazou na mensagem de erro: %s", err.Error())
			}
		})
	}
}

func TestRouterFallbackAndConcurrency(t *testing.T) {
	failSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
		fmt.Fprint(w, `{"error":{"code":503,"message":"unavailable","status":"UNAVAILABLE"}}`)
	}))
	defer failSrv.Close()

	p, err := gemini.New(
		gemini.Config{APIKey: "AIzaSyRouterKey1234567890abcdef", BaseURL: failSrv.URL, DefaultModel: "gemini-2.5-flash"},
		gemini.WithMaxRetries(0),
	)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	backup := ai.NewMockProvider("backup").WithChatFunc(func(_ context.Context, req ai.ChatRequest) (ai.ChatResponse, error) {
		return ai.ChatResponse{
			Provider: "backup",
			Model:    req.Model,
			Message:  ai.AssistantMessage("fallback gemini ok"),
		}, nil
	})

	router := ai.NewRouter(p, backup).WithDefaultRoutes(
		ai.Route{Provider: "gemini", Model: "gemini-2.5-flash"},
		ai.Route{Provider: "backup", Model: "mock-1"},
	)

	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			resp, err := router.Chat(context.Background(), ai.ChatRequest{
				Messages: []ai.Message{ai.UserMessage("teste")},
			})
			if err != nil {
				t.Errorf("router Chat erro: %v", err)
				return
			}
			if resp.Provider != "backup" || resp.Message.Text() != "fallback gemini ok" {
				t.Errorf("resposta inesperada: %+v", resp)
			}
		}()
	}
	wg.Wait()
}
