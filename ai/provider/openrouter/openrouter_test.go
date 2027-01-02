package openrouter

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/promovaweb/go-sdk/ai"
)

func TestNewValidationAndName(t *testing.T) {
	if _, err := New(Config{}); !errors.Is(err, ErrMissingAPIKey) {
		t.Fatalf("expected ErrMissingAPIKey, got %v", err)
	}

	client, err := New(Config{APIKey: "sk-or-v1-test-secret-123456"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if client.Name() != "openrouter" {
		t.Fatalf("expected provider name openrouter, got %q", client.Name())
	}
}

func TestChatHeadersAndFallbackModels(t *testing.T) {
	const testKey = "sk-or-v1-supersecretkey999"

	var gotAuth, gotReferer, gotTitle string
	var gotPayload map[string]any

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/chat/completions" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		gotAuth = r.Header.Get("Authorization")
		gotReferer = r.Header.Get("HTTP-Referer")
		gotTitle = r.Header.Get("X-Title")

		if err := json.NewDecoder(r.Body).Decode(&gotPayload); err != nil {
			t.Errorf("decode body: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"id": "gen-123",
			"model": "anthropic/claude-3.5-sonnet",
			"choices": [{
				"finish_reason": "stop",
				"message": {
					"role": "assistant",
					"content": "Ola do OpenRouter!"
				}
			}],
			"usage": {
				"prompt_tokens": 12,
				"completion_tokens": 8,
				"total_tokens": 20
			}
		}`))
	}))
	defer srv.Close()

	client, err := New(Config{
		APIKey:       testKey,
		BaseURL:      srv.URL,
		DefaultModel: "anthropic/claude-3.5-sonnet",
		SiteURL:      "https://app.promovaweb.com",
		AppTitle:     "Promovaweb SDK",
		FallbackModels: []string{
			"anthropic/claude-3.5-sonnet",
			"openai/gpt-4o-mini",
		},
	}, WithHTTPClient(srv.Client()))
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	temp := 0.2
	resp, err := client.Chat(context.Background(), ai.ChatRequest{
		Temperature: &temp,
		MaxTokens:   256,
		Messages: []ai.Message{
			ai.SystemMessage("Seja objetivo."),
			ai.UserMessage("Diga ola."),
		},
	})
	if err != nil {
		t.Fatalf("Chat: %v", err)
	}

	if gotAuth != "Bearer "+testKey {
		t.Errorf("Authorization = %q, want %q", gotAuth, "Bearer "+testKey)
	}
	if gotReferer != "https://app.promovaweb.com" {
		t.Errorf("HTTP-Referer = %q, want %q", gotReferer, "https://app.promovaweb.com")
	}
	if gotTitle != "Promovaweb SDK" {
		t.Errorf("X-Title = %q, want %q", gotTitle, "Promovaweb SDK")
	}

	models, ok := gotPayload["models"].([]any)
	if !ok || len(models) != 2 || models[0] != "anthropic/claude-3.5-sonnet" || models[1] != "openai/gpt-4o-mini" {
		t.Errorf("unexpected models payload: %#v", gotPayload["models"])
	}

	if resp.ID != "gen-123" || resp.Provider != "openrouter" || resp.Model != "anthropic/claude-3.5-sonnet" {
		t.Errorf("unexpected response metadata: %+v", resp)
	}
	if resp.Message.Text() != "Ola do OpenRouter!" {
		t.Errorf("unexpected message text: %q", resp.Message.Text())
	}
	if resp.Usage.InputTokens != 12 || resp.Usage.OutputTokens != 8 || resp.Usage.TotalTokens != 20 {
		t.Errorf("unexpected usage: %+v", resp.Usage)
	}
}

func TestChatToolCalls(t *testing.T) {
	var gotToolsCount int

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req map[string]any
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Errorf("decode body: %v", err)
		}
		if tools, ok := req["tools"].([]any); ok {
			gotToolsCount = len(tools)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"id": "gen-tool-1",
			"model": "openai/gpt-4o",
			"choices": [{
				"finish_reason": "tool_calls",
				"message": {
					"role": "assistant",
					"content": "",
					"tool_calls": [{
						"id": "call_abc123",
						"type": "function",
						"function": {
							"name": "get_weather",
							"arguments": "{\"city\":\"Sao Paulo\"}"
						}
					}]
				}
			}],
			"usage": {"prompt_tokens": 25, "completion_tokens": 14, "total_tokens": 39}
		}`))
	}))
	defer srv.Close()

	client, err := New(Config{
		APIKey:  "sk-or-v1-tools-key-0001",
		BaseURL: srv.URL,
	}, WithHTTPClient(srv.Client()))
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	resp, err := client.Chat(context.Background(), ai.ChatRequest{
		Model: "openai/gpt-4o",
		Messages: []ai.Message{
			ai.UserMessage("Qual a temperatura em Sao Paulo?"),
		},
		Tools: []ai.ToolDefinition{
			{
				Name:        "get_weather",
				Description: "Retorna o clima da cidade",
				Parameters:  json.RawMessage(`{"type":"object","properties":{"city":{"type":"string"}}}`),
			},
		},
	})
	if err != nil {
		t.Fatalf("Chat: %v", err)
	}

	if gotToolsCount != 1 {
		t.Fatalf("expected 1 tool sent, got %d", gotToolsCount)
	}
	if resp.FinishReason != "tool_calls" {
		t.Fatalf("expected finish_reason tool_calls, got %q", resp.FinishReason)
	}
	if len(resp.Message.ToolCalls) != 1 {
		t.Fatalf("expected 1 tool call, got %d", len(resp.Message.ToolCalls))
	}
	tc := resp.Message.ToolCalls[0]
	if tc.ID != "call_abc123" || tc.Name != "get_weather" {
		t.Errorf("unexpected tool call: %+v", tc)
	}
	if string(tc.Arguments) != `{"city":"Sao Paulo"}` {
		t.Errorf("unexpected tool arguments: %s", string(tc.Arguments))
	}
}

func TestStreamSSE(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Accept") != "text/event-stream" {
			t.Errorf("expected Accept text/event-stream, got %q", r.Header.Get("Accept"))
		}

		w.Header().Set("Content-Type", "text/event-stream")
		flusher, _ := w.(http.Flusher)

		events := []string{
			": OPENROUTER PROCESSING\n\n",
			`data: {"choices":[{"delta":{"content":"Ola "}}]}` + "\n\n",
			`data: {"choices":[{"delta":{"content":"mundo!"}}]}` + "\n\n",
			`data: {"choices":[{"finish_reason":"stop","delta":{}}],"usage":{"prompt_tokens":5,"completion_tokens":2,"total_tokens":7}}` + "\n\n",
			"data: [DONE]\n\n",
		}
		for _, ev := range events {
			_, _ = w.Write([]byte(ev))
			if flusher != nil {
				flusher.Flush()
			}
		}
	}))
	defer srv.Close()

	client, err := New(Config{
		APIKey:       "sk-or-v1-stream-key-1234",
		BaseURL:      srv.URL,
		DefaultModel: "openai/gpt-4o-mini",
	}, WithHTTPClient(srv.Client()))
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	ch, err := client.Stream(context.Background(), ai.ChatRequest{
		Messages: []ai.Message{ai.UserMessage("Teste SSE")},
	})
	if err != nil {
		t.Fatalf("Stream: %v", err)
	}

	var sb strings.Builder
	var finishReason string
	var usage *ai.Usage

	for chunk := range ch {
		if chunk.Err != nil {
			t.Fatalf("stream chunk error: %v", chunk.Err)
		}
		sb.WriteString(chunk.Delta)
		if chunk.FinishReason != "" {
			finishReason = chunk.FinishReason
		}
		if chunk.Usage != nil {
			u := *chunk.Usage
			usage = &u
		}
	}

	if sb.String() != "Ola mundo!" {
		t.Errorf("combined delta = %q, want %q", sb.String(), "Ola mundo!")
	}
	if finishReason != "stop" {
		t.Errorf("finishReason = %q, want stop", finishReason)
	}
	if usage == nil || usage.TotalTokens != 7 {
		t.Errorf("unexpected usage: %+v", usage)
	}
}

func TestEmbed(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/embeddings" {
			t.Errorf("expected /embeddings, got %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"model": "openai/text-embedding-3-small",
			"data": [
				{"index": 1, "embedding": [0.3, 0.4]},
				{"index": 0, "embedding": [0.1, 0.2]}
			],
			"usage": {"prompt_tokens": 6, "total_tokens": 6}
		}`))
	}))
	defer srv.Close()

	client, err := New(Config{
		APIKey:  "sk-or-v1-embed-key-5678",
		BaseURL: srv.URL,
	}, WithHTTPClient(srv.Client()))
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	resp, err := client.Embed(context.Background(), ai.EmbedRequest{
		Model:  "openai/text-embedding-3-small",
		Inputs: []string{"primeiro", "segundo"},
	})
	if err != nil {
		t.Fatalf("Embed: %v", err)
	}

	if resp.Provider != "openrouter" || len(resp.Embeddings) != 2 {
		t.Fatalf("unexpected embed response: %+v", resp)
	}
	if resp.Embeddings[0][0] != 0.1 || resp.Embeddings[1][0] != 0.3 {
		t.Errorf("embeddings not sorted by index: %+v", resp.Embeddings)
	}
	if resp.Usage.InputTokens != 6 || resp.Usage.TotalTokens != 6 {
		t.Errorf("unexpected usage: %+v", resp.Usage)
	}
}

func TestListModels(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/models" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"data": [
				{
					"id": "anthropic/claude-3.5-sonnet",
					"name": "Anthropic: Claude 3.5 Sonnet",
					"context_length": 200000,
					"pricing": {"prompt": "0.000003", "completion": "0.000015"}
				},
				{
					"id": "openai/gpt-4o-mini",
					"name": "OpenAI: GPT-4o-mini",
					"context_length": 128000
				}
			]
		}`))
	}))
	defer srv.Close()

	client, err := New(Config{
		APIKey:  "sk-or-v1-models-key-9999",
		BaseURL: srv.URL,
	}, WithHTTPClient(srv.Client()))
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	models, err := client.ListModels(context.Background())
	if err != nil {
		t.Fatalf("ListModels: %v", err)
	}
	if len(models) != 2 {
		t.Fatalf("expected 2 models, got %d", len(models))
	}
	if models[0].ID != "anthropic/claude-3.5-sonnet" || models[0].ContextLength != 200000 {
		t.Errorf("unexpected first model: %+v", models[0])
	}
	if models[1].ID != "openai/gpt-4o-mini" {
		t.Errorf("unexpected second model: %+v", models[1])
	}
}

func TestAPIErrorRedactsAPIKey(t *testing.T) {
	const secretKey = "sk-or-v1-sensitive-leak-test-987654"

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = fmt.Fprintf(w, `{"error":{"code":401,"type":"auth_error","message":"invalid key %s in Bearer %s"}}`, secretKey, secretKey)
	}))
	defer srv.Close()

	client, err := New(Config{
		APIKey:       secretKey,
		BaseURL:      srv.URL,
		DefaultModel: "openai/gpt-4o-mini",
	}, WithHTTPClient(srv.Client()))
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	_, err = client.Chat(context.Background(), ai.ChatRequest{
		Messages: []ai.Message{ai.UserMessage("teste")},
	})
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %T", err)
	}
	if apiErr.StatusCode != http.StatusUnauthorized || apiErr.Code != "401" {
		t.Errorf("unexpected apiErr metadata: %+v", apiErr)
	}
	if apiErr.IsRetryable() {
		t.Errorf("401 should not be retryable")
	}

	errStr := apiErr.Error()
	if strings.Contains(errStr, secretKey) {
		t.Fatalf("APIError leaked secret key: %s", errStr)
	}
	if !strings.Contains(errStr, "[REDACTED]") {
		t.Fatalf("expected [REDACTED] in error message, got: %s", errStr)
	}
}

func TestConcurrencyRace(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/models":
			_, _ = w.Write([]byte(`{"data":[{"id":"openai/gpt-4o-mini"}]}`))
		case "/chat/completions":
			var req map[string]any
			_ = json.NewDecoder(r.Body).Decode(&req)
			if stream, _ := req["stream"].(bool); stream {
				w.Header().Set("Content-Type", "text/event-stream")
				_, _ = w.Write([]byte("data: {\"choices\":[{\"delta\":{\"content\":\"ok\"}}]}\n\ndata: [DONE]\n\n"))
				return
			}
			_, _ = w.Write([]byte(`{"id":"gen-race","model":"openai/gpt-4o-mini","choices":[{"finish_reason":"stop","message":{"role":"assistant","content":"ok"}}],"usage":{"prompt_tokens":1,"completion_tokens":1,"total_tokens":2}}`))
		}
	}))
	defer srv.Close()

	client, err := New(Config{
		APIKey:         "sk-or-v1-race-key-000000",
		BaseURL:        srv.URL,
		DefaultModel:   "openai/gpt-4o-mini",
		SiteURL:        "https://promovaweb.com",
		AppTitle:       "RaceTest",
		FallbackModels: []string{"openai/gpt-4o-mini", "anthropic/claude-3.5-sonnet"},
	}, WithHTTPClient(srv.Client()))
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	const workers = 12
	var wg sync.WaitGroup
	errCh := make(chan error, workers*3)

	for i := range workers {
		wg.Add(3)
		go func(id int) {
			defer wg.Done()
			if _, err := client.Chat(context.Background(), ai.ChatRequest{
				Messages: []ai.Message{ai.UserMessage(fmt.Sprintf("msg %d", id))},
			}); err != nil {
				errCh <- err
			}
		}(i)

		go func() {
			defer wg.Done()
			ch, err := client.Stream(context.Background(), ai.ChatRequest{
				Messages: []ai.Message{ai.UserMessage("stream")},
			})
			if err != nil {
				errCh <- err
				return
			}
			for chunk := range ch {
				if chunk.Err != nil {
					errCh <- chunk.Err
				}
			}
		}()

		go func() {
			defer wg.Done()
			if _, err := client.ListModels(context.Background()); err != nil {
				errCh <- err
			}
		}()
	}

	wg.Wait()
	close(errCh)

	for err := range errCh {
		t.Errorf("concurrent call failed: %v", err)
	}
}
