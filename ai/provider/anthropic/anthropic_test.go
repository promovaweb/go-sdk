package anthropic_test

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
	"github.com/promovaweb/go-sdk/ai/provider/anthropic"
)

func TestNewValidation(t *testing.T) {
	if _, err := anthropic.New(anthropic.Config{}); !errors.Is(err, anthropic.ErrMissingAPIKey) {
		t.Fatalf("esperado ErrMissingAPIKey, obtido %v", err)
	}
}

func TestChatPromptCachingAndThinking(t *testing.T) {
	const secretKey = "sk-ant-secret-key-999999"

	var gotAPIKey, gotVersion string
	var gotBody map[string]any

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/messages" {
			t.Errorf("path inesperado: %s", r.URL.Path)
		}
		gotAPIKey = r.Header.Get("x-api-key")
		gotVersion = r.Header.Get("anthropic-version")
		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			t.Errorf("decode body: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{
			"id": "msg_01",
			"model": "claude-sonnet-4-20250514",
			"role": "assistant",
			"stop_reason": "end_turn",
			"content": [{"type": "text", "text": "Ola do Claude!"}],
			"usage": {
				"input_tokens": 100,
				"output_tokens": 25,
				"cache_creation_input_tokens": 50,
				"cache_read_input_tokens": 20
			}
		}`)
	}))
	defer srv.Close()

	p, err := anthropic.New(
		anthropic.Config{
			APIKey:       secretKey,
			BaseURL:      srv.URL,
			DefaultModel: "claude-sonnet-4-20250514",
		},
		anthropic.WithPromptCaching(true),
		anthropic.WithThinkingBudget(2048),
	)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	resp, err := p.Chat(context.Background(), ai.ChatRequest{
		Messages: []ai.Message{
			ai.SystemMessage("Voce e um assistente."),
			ai.UserMessage("Ola"),
		},
	})
	if err != nil {
		t.Fatalf("Chat: %v", err)
	}

	if gotAPIKey != secretKey {
		t.Fatalf("header x-api-key esperado %q, obtido %q", secretKey, gotAPIKey)
	}
	if gotVersion != anthropic.DefaultVersion {
		t.Fatalf("header anthropic-version esperado %q, obtido %q", anthropic.DefaultVersion, gotVersion)
	}
	if resp.Provider != anthropic.ProviderName {
		t.Fatalf("provider esperado %q, obtido %q", anthropic.ProviderName, resp.Provider)
	}
	if resp.Message.Text() != "Ola do Claude!" {
		t.Fatalf("texto inesperado: %q", resp.Message.Text())
	}
	if resp.Usage.InputTokens != 170 || resp.Usage.OutputTokens != 25 || resp.Usage.TotalTokens != 195 {
		t.Fatalf("usage inesperado: %+v", resp.Usage)
	}

	thinking, ok := gotBody["thinking"].(map[string]any)
	if !ok || thinking["type"] != "enabled" {
		t.Fatalf("thinking nao enviado corretamente: %#v", gotBody["thinking"])
	}
}

func TestChatToolCalling(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{
			"id": "msg_tool",
			"model": "claude-sonnet-4-20250514",
			"role": "assistant",
			"stop_reason": "tool_use",
			"content": [
				{"type": "tool_use", "id": "toolu_1", "name": "get_weather", "input": {"city": "Sao Paulo"}}
			],
			"usage": {"input_tokens": 30, "output_tokens": 12}
		}`)
	}))
	defer srv.Close()

	p, err := anthropic.New(anthropic.Config{
		APIKey:       "sk-ant-test-12345678",
		BaseURL:      srv.URL,
		DefaultModel: "claude-sonnet-4-20250514",
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	resp, err := p.Chat(context.Background(), ai.ChatRequest{
		Messages: []ai.Message{ai.UserMessage("Qual o clima em Sao Paulo?")},
		Tools: []ai.ToolDefinition{{
			Name:        "get_weather",
			Description: "Retorna o clima",
			Parameters:  json.RawMessage(`{"type":"object","properties":{"city":{"type":"string"}}}`),
		}},
	})
	if err != nil {
		t.Fatalf("Chat: %v", err)
	}
	if len(resp.Message.ToolCalls) != 1 {
		t.Fatalf("esperado 1 tool call, obtido %d", len(resp.Message.ToolCalls))
	}
	tc := resp.Message.ToolCalls[0]
	if tc.ID != "toolu_1" || tc.Name != "get_weather" || !strings.Contains(string(tc.Arguments), "Sao Paulo") {
		t.Fatalf("tool call inesperado: %+v", tc)
	}
}

func TestStreamSSE(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		flusher, _ := w.(http.Flusher)
		events := []string{
			`event: message_start`,
			`data: {"type":"message_start","message":{"id":"msg_s1","model":"claude-sonnet-4-20250514","usage":{"input_tokens":10,"output_tokens":0}}}`,
			``,
			`event: content_block_delta`,
			`data: {"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"Ola "}}`,
			``,
			`event: content_block_delta`,
			`data: {"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"mundo"}}`,
			``,
			`event: message_delta`,
			`data: {"type":"message_delta","delta":{"stop_reason":"end_turn"},"usage":{"output_tokens":5}}`,
			``,
			`event: message_stop`,
			`data: {"type":"message_stop"}`,
			``,
		}
		for _, line := range events {
			fmt.Fprintln(w, line)
		}
		if flusher != nil {
			flusher.Flush()
		}
	}))
	defer srv.Close()

	p, err := anthropic.New(anthropic.Config{
		APIKey:       "sk-ant-stream-12345678",
		BaseURL:      srv.URL,
		DefaultModel: "claude-sonnet-4-20250514",
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	ch, err := p.Stream(context.Background(), ai.ChatRequest{
		Messages: []ai.Message{ai.UserMessage("Diga ola")},
	})
	if err != nil {
		t.Fatalf("Stream: %v", err)
	}

	var sb strings.Builder
	var lastUsage *ai.Usage
	var finish string
	for chunk := range ch {
		if chunk.Err != nil {
			t.Fatalf("chunk erro: %v", chunk.Err)
		}
		sb.WriteString(chunk.Delta)
		if chunk.FinishReason != "" {
			finish = chunk.FinishReason
		}
		if chunk.Usage != nil {
			lastUsage = chunk.Usage
		}
	}

	if sb.String() != "Ola mundo" {
		t.Fatalf("texto concatenado inesperado: %q", sb.String())
	}
	if finish != "end_turn" {
		t.Fatalf("finish_reason esperado end_turn, obtido %q", finish)
	}
	if lastUsage == nil || lastUsage.TotalTokens != 15 {
		t.Fatalf("usage inesperado: %+v", lastUsage)
	}
}

func TestRetryOn429WithRetryAfter(t *testing.T) {
	var attempts atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := attempts.Add(1)
		if n == 1 {
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(http.StatusTooManyRequests)
			fmt.Fprint(w, `{"type":"error","error":{"type":"rate_limit_error","message":"rate limited"}}`)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"id":"msg_ok","model":"claude-sonnet-4-20250514","content":[{"type":"text","text":"ok"}],"stop_reason":"end_turn","usage":{"input_tokens":5,"output_tokens":2}}`)
	}))
	defer srv.Close()

	p, err := anthropic.New(
		anthropic.Config{APIKey: "sk-ant-retry-12345678", BaseURL: srv.URL, DefaultModel: "claude-sonnet-4-20250514"},
		anthropic.WithMaxRetries(2),
		anthropic.WithBaseDelay(5*time.Millisecond),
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
		t.Fatalf("esperado 2 tentativas e texto 'ok', obtido attempts=%d text=%q", attempts.Load(), resp.Message.Text())
	}
}

func TestSecretRedactionOn401And500(t *testing.T) {
	const secretKey = "sk-ant-super-secret-value-987654"

	for _, status := range []int{http.StatusUnauthorized, http.StatusInternalServerError} {
		t.Run(fmt.Sprintf("status_%d", status), func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(status)
				fmt.Fprintf(w, `{"type":"error","error":{"type":"auth_error","message":"invalid key %s"}}`, secretKey)
			}))
			defer srv.Close()

			p, err := anthropic.New(
				anthropic.Config{APIKey: secretKey, BaseURL: srv.URL, DefaultModel: "claude-sonnet-4-20250514"},
				anthropic.WithMaxRetries(0),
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
			var provErr *ai.ProviderError
			if !errors.As(err, &provErr) || provErr.StatusCode != status {
				t.Fatalf("esperado *ai.ProviderError com status %d, obtido %v", status, err)
			}
		})
	}
}

func TestRouterFallbackAndConcurrency(t *testing.T) {
	failSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprint(w, `{"type":"error","error":{"type":"api_error","message":"down"}}`)
	}))
	defer failSrv.Close()

	p, err := anthropic.New(
		anthropic.Config{APIKey: "sk-ant-router-12345678", BaseURL: failSrv.URL, DefaultModel: "claude-sonnet-4-20250514"},
		anthropic.WithMaxRetries(0),
	)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	backup := ai.NewMockProvider("backup").WithChatFunc(func(_ context.Context, req ai.ChatRequest) (ai.ChatResponse, error) {
		return ai.ChatResponse{
			Provider: "backup",
			Model:    req.Model,
			Message:  ai.AssistantMessage("fallback ok"),
		}, nil
	})

	router := ai.NewRouter(p, backup).WithDefaultRoutes(
		ai.Route{Provider: "anthropic", Model: "claude-sonnet-4-20250514"},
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
			if resp.Provider != "backup" || resp.Message.Text() != "fallback ok" {
				t.Errorf("resposta inesperada: %+v", resp)
			}
		}()
	}
	wg.Wait()
}
