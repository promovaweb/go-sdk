package opencode_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/ai"
	"github.com/promovaweb/go-sdk/ai/provider/opencode"
)

// FakeRunner implementa opencode.CommandRunner para testes 100% offline.
type FakeRunner struct {
	mu    sync.Mutex
	calls []fakeCall
	fn    func(ctx context.Context, name string, args []string, stdin []byte, env []string, dir string) ([]byte, []byte, error)
}

type fakeCall struct {
	Name string
	Args []string
	Env  []string
	Dir  string
}

func (f *FakeRunner) Run(ctx context.Context, name string, args []string, stdin []byte, env []string, dir string) ([]byte, []byte, error) {
	f.mu.Lock()
	f.calls = append(f.calls, fakeCall{
		Name: name,
		Args: append([]string(nil), args...),
		Env:  append([]string(nil), env...),
		Dir:  dir,
	})
	fn := f.fn
	f.mu.Unlock()
	if fn != nil {
		return fn(ctx, name, args, stdin, env, dir)
	}
	return nil, nil, nil
}

func (f *FakeRunner) Calls() []fakeCall {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]fakeCall, len(f.calls))
	copy(out, f.calls)
	return out
}

func TestHTTPSessionChatAndAuth(t *testing.T) {
	const (
		basicUser = "opencode"
		basicPass = "super-secret-pass-999"
	)
	expectedAuth := "Basic " + base64.StdEncoding.EncodeToString([]byte(basicUser+":"+basicPass))

	var createdSessions atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != expectedAuth {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		if got := r.Header.Get("x-opencode-directory"); got != "/workspace/app" {
			http.Error(w, "missing directory header", http.StatusBadRequest)
			return
		}

		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/session":
			createdSessions.Add(1)
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"id":"ses_123"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/session/ses_123/message":
			var body struct {
				Model struct {
					ProviderID string `json:"providerID"`
					ModelID    string `json:"modelID"`
				} `json:"model"`
				System string `json:"system"`
				Agent  string `json:"agent"`
				Parts  []struct {
					Type string `json:"type"`
					Text string `json:"text"`
				} `json:"parts"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			if body.Model.ProviderID != "anthropic" || body.Model.ModelID != "claude-sonnet-4" {
				http.Error(w, "unexpected model spec", http.StatusBadRequest)
				return
			}
			if body.Agent != "build" {
				http.Error(w, "unexpected agent", http.StatusBadRequest)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{
				"info": {
					"id": "msg_01",
					"sessionID": "ses_123",
					"providerID": "anthropic",
					"modelID": "claude-sonnet-4",
					"finish": "stop",
					"tokens": {"input": 42, "output": 18, "total": 60}
				},
				"parts": [
					{"type": "text", "text": "Ola do OpenCode!"}
				]
			}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	client := opencode.New(
		opencode.WithBaseURL(srv.URL),
		opencode.WithBasicAuth(basicUser, basicPass),
		opencode.WithDirectory("/workspace/app"),
		opencode.WithAgent("build"),
		opencode.WithDefaultModel("anthropic/claude-sonnet-4"),
	)

	if client.Name() != "opencode" {
		t.Fatalf("expected provider name opencode, got %q", client.Name())
	}

	resp, err := client.Chat(context.Background(), ai.ChatRequest{
		Messages: []ai.Message{
			ai.SystemMessage("Seja objetivo."),
			ai.UserMessage("Diga ola."),
		},
	})
	if err != nil {
		t.Fatalf("Chat failed: %v", err)
	}
	if createdSessions.Load() != 1 {
		t.Fatalf("expected 1 session created, got %d", createdSessions.Load())
	}
	if resp.ID != "msg_01" || resp.Provider != "opencode" || resp.Model != "anthropic/claude-sonnet-4" {
		t.Fatalf("unexpected response metadata: %+v", resp)
	}
	if resp.Message.Text() != "Ola do OpenCode!" {
		t.Fatalf("unexpected text: %q", resp.Message.Text())
	}
	if resp.Usage.InputTokens != 42 || resp.Usage.OutputTokens != 18 || resp.Usage.TotalTokens != 60 {
		t.Fatalf("unexpected usage: %+v", resp.Usage)
	}
}

func TestHTTPSessionStream(t *testing.T) {
	msgPosted := make(chan struct{}, 1)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/session":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"id":"ses_stream"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/session/ses_stream/message":
			select {
			case msgPosted <- struct{}{}:
			default:
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"info":{"id":"msg_s1"},"parts":[{"type":"text","text":"Ola mundo"}]}`))
		case r.Method == http.MethodGet && r.URL.Path == "/event":
			w.Header().Set("Content-Type", "text/event-stream")
			flusher, ok := w.(http.Flusher)
			if !ok {
				http.Error(w, "streaming unsupported", http.StatusInternalServerError)
				return
			}
			flusher.Flush()

			select {
			case <-msgPosted:
			case <-r.Context().Done():
				return
			case <-time.After(2 * time.Second):
				return
			}

			events := []string{
				`data: {"type":"message.part.updated","properties":{"delta":"Ola ","part":{"sessionID":"ses_stream","type":"text"}}}`,
				`data: {"type":"message.part.updated","properties":{"delta":"mundo","part":{"sessionID":"ses_stream","type":"text"}}}`,
				`data: {"type":"message.updated","properties":{"info":{"sessionID":"ses_stream","tokens":{"input":10,"output":5,"total":15}}}}`,
				`data: {"type":"session.idle","properties":{"sessionID":"ses_stream"}}`,
			}
			for _, ev := range events {
				_, _ = fmt.Fprintln(w, ev)
				_, _ = fmt.Fprintln(w)
				flusher.Flush()
			}
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	client := opencode.New(opencode.WithBaseURL(srv.URL))
	ch, err := client.Stream(context.Background(), ai.ChatRequest{
		Model:    "openai/gpt-5",
		Messages: []ai.Message{ai.UserMessage("Oi")},
	})
	if err != nil {
		t.Fatalf("Stream failed: %v", err)
	}

	var sb strings.Builder
	var finish string
	var usage *ai.Usage
	for chunk := range ch {
		if chunk.Err != nil {
			t.Fatalf("unexpected stream chunk error: %v", chunk.Err)
		}
		sb.WriteString(chunk.Delta)
		if chunk.FinishReason != "" {
			finish = chunk.FinishReason
		}
		if chunk.Usage != nil {
			usage = chunk.Usage
		}
	}

	if sb.String() != "Ola mundo" {
		t.Fatalf("expected streamed text 'Ola mundo', got %q", sb.String())
	}
	if finish != "stop" {
		t.Fatalf("expected finish reason stop, got %q", finish)
	}
	if usage == nil || usage.TotalTokens != 15 {
		t.Fatalf("expected usage total 15, got %+v", usage)
	}
}

func TestHTTPOpenAICompatibleChatAndStream(t *testing.T) {
	const bearer = "oc-token-secret-123456"

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" {
			http.NotFound(w, r)
			return
		}
		if got := r.Header.Get("Authorization"); got != "Bearer "+bearer {
			http.Error(w, "invalid token", http.StatusUnauthorized)
			return
		}

		var payload struct {
			Stream bool `json:"stream"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		if !payload.Stream {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{
				"id": "chatcmpl_1",
				"model": "qwen-2.5-coder",
				"choices": [{
					"finish_reason": "stop",
					"message": {"role": "assistant", "content": "Resposta OpenAI compat"}
				}],
				"usage": {"prompt_tokens": 12, "completion_tokens": 8, "total_tokens": 20}
			}`))
			return
		}

		w.Header().Set("Content-Type", "text/event-stream")
		flusher := w.(http.Flusher)
		chunks := []string{
			`data: {"id":"chatcmpl_s1","choices":[{"delta":{"content":"Parte 1 "}}]}`,
			`data: {"id":"chatcmpl_s1","choices":[{"delta":{"content":"Parte 2"},"finish_reason":"stop"}],"usage":{"prompt_tokens":5,"completion_tokens":4,"total_tokens":9}}`,
			`data: [DONE]`,
		}
		for _, c := range chunks {
			_, _ = fmt.Fprintln(w, c)
			_, _ = fmt.Fprintln(w)
			flusher.Flush()
		}
	}))
	defer srv.Close()

	client := opencode.New(
		opencode.WithBaseURL(srv.URL),
		opencode.WithOpenAICompatible(true),
		opencode.WithBearerToken(bearer),
		opencode.WithDefaultModel("qwen-2.5-coder"),
	)

	resp, err := client.Chat(context.Background(), ai.ChatRequest{
		Messages: []ai.Message{ai.UserMessage("Teste")},
	})
	if err != nil {
		t.Fatalf("OpenAI compat Chat failed: %v", err)
	}
	if resp.Message.Text() != "Resposta OpenAI compat" || resp.Usage.TotalTokens != 20 {
		t.Fatalf("unexpected OpenAI compat response: %+v", resp)
	}

	ch, err := client.Stream(context.Background(), ai.ChatRequest{
		Messages: []ai.Message{ai.UserMessage("Teste stream")},
	})
	if err != nil {
		t.Fatalf("OpenAI compat Stream failed: %v", err)
	}
	var sb strings.Builder
	var lastUsage *ai.Usage
	for chunk := range ch {
		if chunk.Err != nil {
			t.Fatalf("unexpected stream error: %v", chunk.Err)
		}
		sb.WriteString(chunk.Delta)
		if chunk.Usage != nil {
			lastUsage = chunk.Usage
		}
	}
	if sb.String() != "Parte 1 Parte 2" {
		t.Fatalf("expected 'Parte 1 Parte 2', got %q", sb.String())
	}
	if lastUsage == nil || lastUsage.TotalTokens != 9 {
		t.Fatalf("expected usage 9, got %+v", lastUsage)
	}
}

func TestHTTPErrorsAndSecretRedaction(t *testing.T) {
	const (
		secretToken = "sk-opencode-topsecret-987654321"
		basicPass   = "my-basic-password-777"
	)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = fmt.Fprintf(w, `{"error":{"code":"rate_limit","message":"failed with token %s and pass %s"}}`, secretToken, basicPass)
	}))
	defer srv.Close()

	client := opencode.New(
		opencode.WithBaseURL(srv.URL),
		opencode.WithOpenAICompatible(true),
		opencode.WithBearerToken(secretToken),
		opencode.WithBasicAuth("user", basicPass),
	)

	_, err := client.Chat(context.Background(), ai.ChatRequest{
		Model:    "test-model",
		Messages: []ai.Message{ai.UserMessage("ping")},
	})
	if err == nil {
		t.Fatal("expected error on HTTP 429, got nil")
	}

	var pe *ai.ProviderError
	if !errors.As(err, &pe) {
		t.Fatalf("expected *ai.ProviderError, got %T", err)
	}
	if pe.StatusCode != http.StatusTooManyRequests || !pe.Retryable || pe.Code != "rate_limit" {
		t.Fatalf("unexpected ProviderError fields: %+v", pe)
	}
	errStr := err.Error()
	if strings.Contains(errStr, secretToken) || strings.Contains(errStr, basicPass) {
		t.Fatalf("secret leaked in error string: %s", errStr)
	}
	if !strings.Contains(errStr, "[REDACTED]") {
		t.Fatalf("expected [REDACTED] in error string: %s", errStr)
	}
}

func TestCLIRunnerChatAndStream(t *testing.T) {
	runner := &FakeRunner{
		fn: func(ctx context.Context, name string, args []string, stdin []byte, env []string, dir string) ([]byte, []byte, error) {
			ndjson := strings.Join([]string{
				`{"type":"text","sessionID":"ses_cli","part":{"id":"prt_1","type":"text","text":"Resultado "}}`,
				`{"type":"text","sessionID":"ses_cli","part":{"id":"prt_2","type":"text","text":"headless."}}`,
				`{"type":"step_finish","sessionID":"ses_cli","part":{"reason":"stop","tokens":{"input":30,"output":12,"total":42}}}`,
			}, "\n")
			return []byte(ndjson), nil, nil
		},
	}

	client := opencode.NewCLIClient(
		opencode.WithBinary("/usr/local/bin/opencode"),
		opencode.WithCLIDefaultModel("anthropic/claude-sonnet-4"),
		opencode.WithCLISessionID("ses_cli"),
		opencode.WithCLIDir("/tmp/repo"),
		opencode.WithRunner(runner),
	)

	resp, err := client.Chat(context.Background(), ai.ChatRequest{
		Messages: []ai.Message{ai.UserMessage("Resuma o diff")},
	})
	if err != nil {
		t.Fatalf("CLI Chat failed: %v", err)
	}
	if resp.Message.Text() != "Resultado headless." {
		t.Fatalf("unexpected CLI text: %q", resp.Message.Text())
	}
	if resp.Usage.InputTokens != 30 || resp.Usage.OutputTokens != 12 || resp.Usage.TotalTokens != 42 {
		t.Fatalf("unexpected CLI usage: %+v", resp.Usage)
	}

	calls := runner.Calls()
	if len(calls) != 1 {
		t.Fatalf("expected 1 runner call, got %d", len(calls))
	}
	joined := strings.Join(calls[0].Args, " ")
	if calls[0].Name != "/usr/local/bin/opencode" || calls[0].Dir != "/tmp/repo" {
		t.Fatalf("unexpected binary/dir: %+v", calls[0])
	}
	for _, want := range []string{"run --format json", "--model anthropic/claude-sonnet-4", "--session ses_cli", "Resuma o diff"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("expected args %q to contain %q", joined, want)
		}
	}

	ch, err := client.Stream(context.Background(), ai.ChatRequest{
		Messages: []ai.Message{ai.UserMessage("Stream CLI")},
	})
	if err != nil {
		t.Fatalf("CLI Stream failed: %v", err)
	}
	var streamed strings.Builder
	for chunk := range ch {
		if chunk.Err != nil {
			t.Fatalf("unexpected CLI stream error: %v", chunk.Err)
		}
		streamed.WriteString(chunk.Delta)
	}
	if streamed.String() != "Resultado headless." {
		t.Fatalf("unexpected CLI streamed text: %q", streamed.String())
	}
}

func TestCLIRunnerContextCancelAndBinaryError(t *testing.T) {
	t.Run("context canceled", func(t *testing.T) {
		runner := &FakeRunner{
			fn: func(ctx context.Context, name string, args []string, stdin []byte, env []string, dir string) ([]byte, []byte, error) {
				<-ctx.Done()
				return nil, nil, ctx.Err()
			},
		}
		client := opencode.NewCLIClient(opencode.WithRunner(runner))

		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		_, err := client.Chat(ctx, ai.ChatRequest{
			Messages: []ai.Message{ai.UserMessage("cancelar")},
		})
		if err == nil {
			t.Fatal("expected context canceled error, got nil")
		}
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected errors.Is(err, context.Canceled), got %v", err)
		}
	})

	t.Run("binary not found and secret redaction", func(t *testing.T) {
		const cliSecret = "cli-secret-token-555"
		runner := &FakeRunner{
			fn: func(ctx context.Context, name string, args []string, stdin []byte, env []string, dir string) ([]byte, []byte, error) {
				return nil, []byte("fatal: auth failed for " + cliSecret), exec.ErrNotFound
			},
		}
		client := opencode.NewCLIClient(
			opencode.WithRunner(runner),
			opencode.WithCLISecrets(ai.Secret(cliSecret)),
		)

		_, err := client.Chat(context.Background(), ai.ChatRequest{
			Messages: []ai.Message{ai.UserMessage("falhar")},
		})
		if err == nil {
			t.Fatal("expected binary error, got nil")
		}
		if !errors.Is(err, exec.ErrNotFound) {
			t.Fatalf("expected exec.ErrNotFound, got %v", err)
		}
		var pe *ai.ProviderError
		if !errors.As(err, &pe) || pe.Code != "binary_not_found" {
			t.Fatalf("expected ProviderError binary_not_found, got %+v", pe)
		}
		if strings.Contains(err.Error(), cliSecret) {
			t.Fatalf("secret leaked in CLI error: %s", err.Error())
		}
	})
}

func TestConcurrencyRace(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"id": "chatcmpl_race",
			"model": "fast-model",
			"choices": [{"finish_reason": "stop", "message": {"role": "assistant", "content": "ok"}}],
			"usage": {"prompt_tokens": 1, "completion_tokens": 1, "total_tokens": 2}
		}`))
	}))
	defer srv.Close()

	httpClient := opencode.New(
		opencode.WithBaseURL(srv.URL),
		opencode.WithOpenAICompatible(true),
		opencode.WithBearerToken("race-secret-token"),
	)
	cliClient := opencode.NewCLIClient(opencode.WithRunner(&FakeRunner{
		fn: func(ctx context.Context, name string, args []string, stdin []byte, env []string, dir string) ([]byte, []byte, error) {
			return []byte(`{"type":"text","part":{"type":"text","text":"ok"}}`), nil, nil
		},
	}))

	const workers = 12
	var wg sync.WaitGroup
	errCh := make(chan error, workers*2)

	for range workers {
		wg.Add(2)
		go func() {
			defer wg.Done()
			resp, err := httpClient.Chat(context.Background(), ai.ChatRequest{
				Messages: []ai.Message{ai.UserMessage("ping")},
			})
			if err != nil || resp.Message.Text() != "ok" {
				errCh <- fmt.Errorf("http race failed: resp=%+v err=%v", resp, err)
			}
		}()
		go func() {
			defer wg.Done()
			resp, err := cliClient.Chat(context.Background(), ai.ChatRequest{
				Messages: []ai.Message{ai.UserMessage("ping")},
			})
			if err != nil || resp.Message.Text() != "ok" {
				errCh <- fmt.Errorf("cli race failed: resp=%+v err=%v", resp, err)
			}
		}()
	}

	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatal(err)
	}
}
