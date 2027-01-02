package ollama_test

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
	"github.com/promovaweb/go-sdk/ai/provider/ollama"
)

func TestChatAndOptionalAPIKey(t *testing.T) {
	const proxyToken = "sk-ollama-proxy-secret-99999"
	var gotAuth string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/chat" {
			t.Errorf("path inesperado: %s", r.URL.Path)
		}
		gotAuth = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{
			"model": "llama3.2",
			"message": {"role": "assistant", "content": "Ola do Ollama!"},
			"done": true,
			"done_reason": "stop",
			"prompt_eval_count": 40,
			"eval_count": 15
		}`)
	}))
	defer srv.Close()

	p, err := ollama.New(ollama.Config{
		BaseURL:      srv.URL,
		APIKey:       proxyToken,
		DefaultModel: "llama3.2",
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	resp, err := p.Chat(context.Background(), ai.ChatRequest{
		Messages: []ai.Message{ai.UserMessage("Oi")},
	})
	if err != nil {
		t.Fatalf("Chat: %v", err)
	}
	if gotAuth != "Bearer "+proxyToken {
		t.Fatalf("Authorization esperado Bearer ..., obtido %q", gotAuth)
	}
	if resp.Provider != ollama.ProviderName || resp.Message.Text() != "Ola do Ollama!" {
		t.Fatalf("resposta inesperada: %+v", resp)
	}
	if resp.Usage.InputTokens != 40 || resp.Usage.OutputTokens != 15 || resp.Usage.TotalTokens != 55 {
		t.Fatalf("usage inesperado: %+v", resp.Usage)
	}
}

func TestChatToolCalling(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{
			"model": "qwen2.5",
			"message": {
				"role": "assistant",
				"content": "",
				"tool_calls": [{"function": {"name": "somar", "arguments": {"a": 2, "b": 3}}}]
			},
			"done": true,
			"done_reason": "stop",
			"prompt_eval_count": 20,
			"eval_count": 8
		}`)
	}))
	defer srv.Close()

	p, err := ollama.New(ollama.Config{BaseURL: srv.URL, DefaultModel: "qwen2.5"})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	resp, err := p.Chat(context.Background(), ai.ChatRequest{
		Messages: []ai.Message{ai.UserMessage("Quanto e 2 + 3?")},
		Tools: []ai.ToolDefinition{{
			Name:        "somar",
			Description: "Soma dois numeros",
			Parameters:  json.RawMessage(`{"type":"object","properties":{"a":{"type":"number"},"b":{"type":"number"}}}`),
		}},
	})
	if err != nil {
		t.Fatalf("Chat: %v", err)
	}
	if len(resp.Message.ToolCalls) != 1 || resp.Message.ToolCalls[0].Name != "somar" {
		t.Fatalf("tool calls inesperados: %+v", resp.Message.ToolCalls)
	}
}

func TestStreamNDJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/x-ndjson")
		fmt.Fprintln(w, `{"model":"llama3.2","message":{"role":"assistant","content":"Ola "},"done":false}`)
		fmt.Fprintln(w, `{"model":"llama3.2","message":{"role":"assistant","content":"VPS"},"done":true,"done_reason":"stop","prompt_eval_count":10,"eval_count":4}`)
	}))
	defer srv.Close()

	p, err := ollama.New(ollama.Config{BaseURL: srv.URL, DefaultModel: "llama3.2"})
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
	for chunk := range ch {
		if chunk.Err != nil {
			t.Fatalf("chunk erro: %v", chunk.Err)
		}
		sb.WriteString(chunk.Delta)
		if chunk.Usage != nil {
			lastUsage = chunk.Usage
		}
	}
	if sb.String() != "Ola VPS" {
		t.Fatalf("texto inesperado: %q", sb.String())
	}
	if lastUsage == nil || lastUsage.TotalTokens != 14 {
		t.Fatalf("usage inesperado: %+v", lastUsage)
	}
}

func TestEmbed(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/embed" {
			t.Errorf("path inesperado: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"model":"nomic-embed-text","embeddings":[[0.5,0.25],[0.1,0.9]],"prompt_eval_count":6}`)
	}))
	defer srv.Close()

	p, err := ollama.New(ollama.Config{BaseURL: srv.URL, DefaultModel: "nomic-embed-text"})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	resp, err := p.Embed(context.Background(), ai.EmbedRequest{
		Inputs: []string{"go-sdk", "ollama"},
	})
	if err != nil {
		t.Fatalf("Embed: %v", err)
	}
	if len(resp.Embeddings) != 2 || resp.Usage.InputTokens != 6 {
		t.Fatalf("embed inesperado: %+v", resp)
	}
}

func TestRetryOn429WithRetryAfter(t *testing.T) {
	var attempts atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if attempts.Add(1) == 1 {
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(http.StatusTooManyRequests)
			fmt.Fprint(w, `{"error":"too many requests"}`)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"model":"llama3.2","message":{"role":"assistant","content":"ok"},"done":true}`)
	}))
	defer srv.Close()

	p, err := ollama.New(
		ollama.Config{BaseURL: srv.URL, DefaultModel: "llama3.2"},
		ollama.WithMaxRetries(2),
		ollama.WithBaseDelay(5*time.Millisecond),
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
	const secretKey = "sk-ollama-secret-token-777777"

	for _, status := range []int{http.StatusUnauthorized, http.StatusInternalServerError} {
		t.Run(fmt.Sprintf("status_%d", status), func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(status)
				fmt.Fprintf(w, `{"error":"unauthorized Bearer %s"}`, secretKey)
			}))
			defer srv.Close()

			p, err := ollama.New(
				ollama.Config{BaseURL: srv.URL, APIKey: secretKey, DefaultModel: "llama3.2"},
				ollama.WithMaxRetries(0),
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
		w.WriteHeader(http.StatusBadGateway)
		fmt.Fprint(w, `{"error":"upstream down"}`)
	}))
	defer failSrv.Close()

	p, err := ollama.New(
		ollama.Config{BaseURL: failSrv.URL, DefaultModel: "llama3.2"},
		ollama.WithMaxRetries(0),
	)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	backup := ai.NewMockProvider("backup").WithChatFunc(func(_ context.Context, req ai.ChatRequest) (ai.ChatResponse, error) {
		return ai.ChatResponse{
			Provider: "backup",
			Model:    req.Model,
			Message:  ai.AssistantMessage("fallback ollama ok"),
		}, nil
	})

	router := ai.NewRouter(p, backup).WithDefaultRoutes(
		ai.Route{Provider: "ollama", Model: "llama3.2"},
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
			if resp.Provider != "backup" || resp.Message.Text() != "fallback ollama ok" {
				t.Errorf("resposta inesperada: %+v", resp)
			}
		}()
	}
	wg.Wait()
}
