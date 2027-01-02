package openai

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

	"github.com/promovaweb/go-sdk/ai"
)

func TestNewValidationAndDefaults(t *testing.T) {
	if _, err := New(Config{}); !errors.Is(err, ErrMissingAPIKey) {
		t.Fatalf("esperava ErrMissingAPIKey, obteve %v", err)
	}

	client, err := New(Config{APIKey: "sk-test-1234567890"})
	if err != nil {
		t.Fatalf("New falhou: %v", err)
	}
	if client.Name() != ProviderName {
		t.Fatalf("Name() = %q, esperava %q", client.Name(), ProviderName)
	}
	if client.baseURL != DefaultBaseURL {
		t.Fatalf("baseURL = %q, esperava %q", client.baseURL, DefaultBaseURL)
	}
}

func TestChatBasicAndResponseFormat(t *testing.T) {
	const secretKey = "sk-live-secret-9876543210"
	const orgID = "org-promovaweb"

	var gotAuth, gotOrg, gotPath string
	var gotBody map[string]any

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		gotOrg = r.Header.Get("OpenAI-Organization")
		gotPath = r.URL.Path

		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			t.Errorf("decode request body: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"id": "chatcmpl-001",
			"model": "gpt-4o-mini",
			"choices": [{
				"index": 0,
				"message": {"role": "assistant", "content": "{\"status\":\"ok\"}"},
				"finish_reason": "stop"
			}],
			"usage": {"prompt_tokens": 12, "completion_tokens": 8, "total_tokens": 20}
		}`))
	}))
	defer srv.Close()

	client, err := New(
		Config{
			APIKey:       secretKey,
			BaseURL:      srv.URL + "/",
			Organization: orgID,
			DefaultModel: "gpt-4o-mini",
		},
		WithHTTPClient(srv.Client()),
	)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	temp := 0.2
	resp, err := client.Chat(context.Background(), ai.ChatRequest{
		Messages: []ai.Message{
			ai.SystemMessage("Responda em JSON."),
			ai.UserMessage("Verifique o status."),
		},
		Temperature: &temp,
		MaxTokens:   128,
		JSONSchema:  json.RawMessage(`{"type":"object","properties":{"status":{"type":"string"}},"required":["status"]}`),
	})
	if err != nil {
		t.Fatalf("Chat: %v", err)
	}

	if gotAuth != "Bearer "+secretKey {
		t.Fatalf("Authorization = %q", gotAuth)
	}
	if gotOrg != orgID {
		t.Fatalf("OpenAI-Organization = %q, esperava %q", gotOrg, orgID)
	}
	if gotPath != "/chat/completions" {
		t.Fatalf("path = %q, esperava /chat/completions", gotPath)
	}
	if gotBody["model"] != "gpt-4o-mini" {
		t.Fatalf("model = %v, esperava gpt-4o-mini", gotBody["model"])
	}
	rf, ok := gotBody["response_format"].(map[string]any)
	if !ok || rf["type"] != "json_schema" {
		t.Fatalf("response_format inesperado: %#v", gotBody["response_format"])
	}

	if resp.ID != "chatcmpl-001" || resp.Provider != "openai" || resp.FinishReason != "stop" {
		t.Fatalf("resposta inesperada: %#v", resp)
	}
	if resp.Message.Text() != `{"status":"ok"}` {
		t.Fatalf("content = %q", resp.Message.Text())
	}
	if resp.Usage.InputTokens != 12 || resp.Usage.OutputTokens != 8 || resp.Usage.TotalTokens != 20 {
		t.Fatalf("usage inesperado: %#v", resp.Usage)
	}
}

func TestChatToolCalls(t *testing.T) {
	var gotToolsCount int

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload struct {
			Tools []openAITool `json:"tools"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Errorf("decode body: %v", err)
		}
		gotToolsCount = len(payload.Tools)

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"id": "chatcmpl-tool",
			"model": "gpt-4o",
			"choices": [{
				"index": 0,
				"message": {
					"role": "assistant",
					"content": "",
					"tool_calls": [{
						"id": "call_abc123",
						"type": "function",
						"function": {
							"name": "get_weather",
							"arguments": "{\"city\":\"Curitiba\"}"
						}
					}]
				},
				"finish_reason": "tool_calls"
			}],
			"usage": {"prompt_tokens": 25, "completion_tokens": 15, "total_tokens": 40}
		}`))
	}))
	defer srv.Close()

	client, err := New(Config{APIKey: "sk-tool-key-1234", BaseURL: srv.URL}, WithHTTPClient(srv.Client()))
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	resp, err := client.Chat(context.Background(), ai.ChatRequest{
		Model:    "gpt-4o",
		Messages: []ai.Message{ai.UserMessage("Qual o clima em Curitiba?")},
		Tools: []ai.ToolDefinition{
			{
				Name:        "get_weather",
				Description: "Consulta o clima por cidade",
				Parameters:  json.RawMessage(`{"type":"object","properties":{"city":{"type":"string"}}}`),
			},
		},
	})
	if err != nil {
		t.Fatalf("Chat: %v", err)
	}

	if gotToolsCount != 1 {
		t.Fatalf("tools enviadas = %d, esperava 1", gotToolsCount)
	}
	if resp.FinishReason != "tool_calls" {
		t.Fatalf("finish_reason = %q, esperava tool_calls", resp.FinishReason)
	}
	if len(resp.Message.ToolCalls) != 1 {
		t.Fatalf("esperava 1 tool call, obteve %d", len(resp.Message.ToolCalls))
	}
	tc := resp.Message.ToolCalls[0]
	if tc.ID != "call_abc123" || tc.Name != "get_weather" || string(tc.Arguments) != `{"city":"Curitiba"}` {
		t.Fatalf("tool call inesperada: %#v", tc)
	}
}

func TestStreamSSE(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload struct {
			Stream bool `json:"stream"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Errorf("decode body: %v", err)
		}
		if !payload.Stream {
			t.Errorf("esperava stream=true")
		}

		w.Header().Set("Content-Type", "text/event-stream")
		flusher, _ := w.(http.Flusher)

		events := []string{
			`data: {"id":"chatcmpl-s1","model":"gpt-4o-mini","choices":[{"index":0,"delta":{"role":"assistant","content":"Olá, "},"finish_reason":""}]}`,
			`data: {"id":"chatcmpl-s1","model":"gpt-4o-mini","choices":[{"index":0,"delta":{"content":"mundo!"},"finish_reason":"stop"}]}`,
			`data: {"id":"chatcmpl-s1","model":"gpt-4o-mini","choices":[],"usage":{"prompt_tokens":10,"completion_tokens":4,"total_tokens":14}}`,
			`data: [DONE]`,
		}
		for _, ev := range events {
			_, _ = fmt.Fprintln(w, ev)
			_, _ = fmt.Fprintln(w)
			if flusher != nil {
				flusher.Flush()
			}
		}
	}))
	defer srv.Close()

	client, err := New(Config{APIKey: "sk-stream-key-1234", BaseURL: srv.URL, DefaultModel: "gpt-4o-mini"}, WithHTTPClient(srv.Client()))
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	ch, err := client.Stream(context.Background(), ai.ChatRequest{
		Messages: []ai.Message{ai.UserMessage("Diga olá")},
	})
	if err != nil {
		t.Fatalf("Stream: %v", err)
	}

	var text strings.Builder
	var finishReason string
	var finalUsage *ai.Usage
	for chunk := range ch {
		if chunk.Err != nil {
			t.Fatalf("erro no chunk: %v", chunk.Err)
		}
		text.WriteString(chunk.Delta)
		if chunk.FinishReason != "" {
			finishReason = chunk.FinishReason
		}
		if chunk.Usage != nil {
			u := *chunk.Usage
			finalUsage = &u
		}
	}

	if text.String() != "Olá, mundo!" {
		t.Fatalf("texto acumulado = %q, esperava %q", text.String(), "Olá, mundo!")
	}
	if finishReason != "stop" {
		t.Fatalf("finish_reason = %q, esperava stop", finishReason)
	}
	if finalUsage == nil || finalUsage.TotalTokens != 14 {
		t.Fatalf("usage final inesperado: %#v", finalUsage)
	}
}

func TestEmbed(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/embeddings" {
			t.Errorf("path = %q, esperava /embeddings", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		// Retorna fora de ordem para validar ordenacao por index.
		_, _ = w.Write([]byte(`{
			"model": "text-embedding-3-small",
			"data": [
				{"index": 1, "embedding": [0.3, 0.4]},
				{"index": 0, "embedding": [0.1, 0.2]}
			],
			"usage": {"prompt_tokens": 9, "total_tokens": 9}
		}`))
	}))
	defer srv.Close()

	client, err := New(Config{APIKey: "sk-embed-key-1234", BaseURL: srv.URL}, WithHTTPClient(srv.Client()))
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	resp, err := client.Embed(context.Background(), ai.EmbedRequest{
		Model:  "text-embedding-3-small",
		Inputs: []string{"primeiro", "segundo"},
	})
	if err != nil {
		t.Fatalf("Embed: %v", err)
	}

	if resp.Provider != "openai" || resp.Model != "text-embedding-3-small" {
		t.Fatalf("metadados inesperados: %#v", resp)
	}
	if len(resp.Embeddings) != 2 {
		t.Fatalf("len(Embeddings) = %d, esperava 2", len(resp.Embeddings))
	}
	if resp.Embeddings[0][0] != 0.1 || resp.Embeddings[1][0] != 0.3 {
		t.Fatalf("embeddings fora de ordem: %#v", resp.Embeddings)
	}
	if resp.Usage.InputTokens != 9 || resp.Usage.TotalTokens != 9 {
		t.Fatalf("usage inesperado: %#v", resp.Usage)
	}
}

func TestAPIErrorRedactsAPIKey(t *testing.T) {
	const leakedKey = "sk-proj-super-secret-value-9999"

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("x-request-id", "req_err_429")
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = fmt.Fprintf(w, `{"error":{"message":"Invalid key %s in Authorization: Bearer %s","type":"rate_limit_error","code":"rate_limit_exceeded"}}`, leakedKey, leakedKey)
	}))
	defer srv.Close()

	client, err := New(Config{APIKey: leakedKey, BaseURL: srv.URL, DefaultModel: "gpt-4o-mini"}, WithHTTPClient(srv.Client()))
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	_, err = client.Chat(context.Background(), ai.ChatRequest{
		Messages: []ai.Message{ai.UserMessage("ping")},
	})
	if err == nil {
		t.Fatal("esperava erro HTTP 429")
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("esperava *APIError, obteve %T", err)
	}
	if apiErr.StatusCode != http.StatusTooManyRequests || !apiErr.Retryable() {
		t.Fatalf("APIError inesperado: status=%d retryable=%v", apiErr.StatusCode, apiErr.Retryable())
	}
	if apiErr.RequestID != "req_err_429" || apiErr.Code != "rate_limit_exceeded" {
		t.Fatalf("metadados de erro inesperados: %#v", apiErr)
	}
	if strings.Contains(apiErr.Error(), leakedKey) || strings.Contains(apiErr.Message, leakedKey) {
		t.Fatalf("APIKey vazou no erro: %q", apiErr.Error())
	}
	if !strings.Contains(apiErr.Error(), "[REDACTED]") {
		t.Fatalf("esperava [REDACTED] na mensagem de erro: %q", apiErr.Error())
	}
}

func TestRouterIntegrationAndFallback(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"id": "chatcmpl-router",
			"model": "gpt-4o-mini",
			"choices": [{"index": 0, "message": {"role": "assistant", "content": "atendido pela openai"}, "finish_reason": "stop"}],
			"usage": {"prompt_tokens": 5, "completion_tokens": 5, "total_tokens": 10}
		}`))
	}))
	defer srv.Close()

	failingPrimary := ai.NewMockProvider("primary").WithErrors(errors.New("indisponivel"))
	openaiClient, err := New(Config{APIKey: "sk-router-12345678", BaseURL: srv.URL}, WithHTTPClient(srv.Client()))
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	var hookTokens atomic.Int64
	router := ai.NewRouter(failingPrimary, openaiClient).WithUsageHook(func(_ context.Context, u ai.Usage, _ ai.ChatResponse) {
		hookTokens.Add(u.TotalTokens)
	})

	resp, err := router.ChatWithFallback(
		context.Background(),
		ai.ChatRequest{Messages: []ai.Message{ai.UserMessage("oi")}},
		[]ai.Route{
			{Provider: "primary", Model: "mock-1"},
			{Provider: "openai", Model: "gpt-4o-mini"},
		},
	)
	if err != nil {
		t.Fatalf("ChatWithFallback: %v", err)
	}
	if resp.Provider != "openai" || resp.Message.Text() != "atendido pela openai" {
		t.Fatalf("resposta inesperada: %#v", resp)
	}
	if hookTokens.Load() != 10 {
		t.Fatalf("hookTokens = %d, esperava 10", hookTokens.Load())
	}
}

func TestConcurrencyRace(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/embeddings":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"model":"text-embedding-3-small","data":[{"index":0,"embedding":[0.5,0.6]}],"usage":{"prompt_tokens":2,"total_tokens":2}}`))
		case "/chat/completions":
			var body struct {
				Stream bool `json:"stream"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			if body.Stream {
				w.Header().Set("Content-Type", "text/event-stream")
				_, _ = w.Write([]byte("data: {\"id\":\"s\",\"model\":\"gpt-4o-mini\",\"choices\":[{\"index\":0,\"delta\":{\"content\":\"ok\"},\"finish_reason\":\"stop\"}]}\n\ndata: [DONE]\n\n"))
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"id":"c","model":"gpt-4o-mini","choices":[{"index":0,"message":{"role":"assistant","content":"ok"},"finish_reason":"stop"}],"usage":{"prompt_tokens":1,"completion_tokens":1,"total_tokens":2}}`))
		}
	}))
	defer srv.Close()

	client, err := New(Config{APIKey: "sk-race-12345678", BaseURL: srv.URL, DefaultModel: "gpt-4o-mini"}, WithHTTPClient(srv.Client()))
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	const workers = 12
	var wg sync.WaitGroup
	errCh := make(chan error, workers*3)

	for range workers {
		wg.Add(3)
		go func() {
			defer wg.Done()
			if _, err := client.Chat(context.Background(), ai.ChatRequest{Messages: []ai.Message{ai.UserMessage("hi")}}); err != nil {
				errCh <- err
			}
		}()
		go func() {
			defer wg.Done()
			ch, err := client.Stream(context.Background(), ai.ChatRequest{Messages: []ai.Message{ai.UserMessage("hi")}})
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
			if _, err := client.Embed(context.Background(), ai.EmbedRequest{Model: "text-embedding-3-small", Inputs: []string{"texto"}}); err != nil {
				errCh <- err
			}
		}()
	}

	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatalf("erro em execucao concorrente: %v", err)
	}
}
