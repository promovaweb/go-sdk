package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

func TestMockProviderChatStreamEmbed(t *testing.T) {
	mock := NewMockProvider("test-llm").
		WithResponses(ChatResponse{
			ID:           "resp_1",
			Message:      AssistantMessage("ola mundo"),
			FinishReason: "stop",
			Usage: Usage{
				InputTokens:    10,
				OutputTokens:   5,
				TotalTokens:    15,
				CostMicroCents: 250,
			},
		})

	temp := 0.2
	req := ChatRequest{
		Model:       "gpt-test",
		Messages:    []Message{UserMessage("diga ola")},
		Temperature: &temp,
		Metadata:    map[string]string{"req_id": "1"},
	}

	resp, err := mock.Chat(context.Background(), req)
	if err != nil {
		t.Fatalf("Chat retornou erro inesperado: %v", err)
	}
	if resp.Provider != "test-llm" || resp.Model != "gpt-test" {
		t.Fatalf("metadados inesperados: provider=%q model=%q", resp.Provider, resp.Model)
	}
	if resp.Message.Text() != "ola mundo" {
		t.Fatalf("esperava 'ola mundo', obteve %q", resp.Message.Text())
	}
	if mock.CallCount() != 1 {
		t.Fatalf("esperava 1 chamada, obteve %d", mock.CallCount())
	}

	// Mutacao externa apos chamada nao deve afetar o historico salvo.
	req.Metadata["req_id"] = "mutado"
	if got := mock.Calls()[0].Metadata["req_id"]; got != "1" {
		t.Fatalf("copia defensiva falhou: esperava '1', obteve %q", got)
	}

	// Streaming padrao baseado em Chat.
	mock.WithResponses(ChatResponse{
		Message:      AssistantMessage("chunk-1"),
		FinishReason: "stop",
		Usage:        Usage{InputTokens: 3, OutputTokens: 2, TotalTokens: 5, CostMicroCents: 100},
	})
	stream, err := mock.Stream(context.Background(), ChatRequest{Model: "gpt-test"})
	if err != nil {
		t.Fatalf("Stream retornou erro inesperado: %v", err)
	}
	var collected strings.Builder
	var lastUsage *Usage
	for chunk := range stream {
		if chunk.Err != nil {
			t.Fatalf("chunk com erro inesperado: %v", chunk.Err)
		}
		collected.WriteString(chunk.Delta)
		if chunk.Usage != nil {
			lastUsage = chunk.Usage
		}
	}
	if collected.String() != "chunk-1" {
		t.Fatalf("esperava 'chunk-1', obteve %q", collected.String())
	}
	if lastUsage == nil || lastUsage.CostMicroCents != 100 {
		t.Fatalf("usage inesperado no stream: %+v", lastUsage)
	}

	// Embedder padrao offline.
	embResp, err := mock.Embed(context.Background(), EmbedRequest{
		Model:  "embed-1",
		Inputs: []string{"go", "sdk"},
	})
	if err != nil {
		t.Fatalf("Embed retornou erro inesperado: %v", err)
	}
	if len(embResp.Embeddings) != 2 {
		t.Fatalf("esperava 2 vetores, obteve %d", len(embResp.Embeddings))
	}

	mock.Reset()
	if mock.CallCount() != 0 {
		t.Fatalf("esperava 0 chamadas apos Reset, obteve %d", mock.CallCount())
	}
}

func TestStructuredOutput(t *testing.T) {
	type classification struct {
		Intent     string   `json:"intent"`
		Confidence int      `json:"confidence"`
		Tags       []string `json:"tags"`
	}

	t.Run("JSON puro", func(t *testing.T) {
		p := NewMockProvider("mock").WithResponses(ChatResponse{
			ID:      "r1",
			Message: AssistantMessage(`{"intent":"billing","confidence":95,"tags":["invoice","urgent"]}`),
			Usage:   Usage{InputTokens: 20, OutputTokens: 12, TotalTokens: 32, CostMicroCents: 400},
		})

		got, resp, err := StructuredOutput[classification](context.Background(), p, ChatRequest{
			Model:    "model-a",
			Messages: []Message{UserMessage("classifique")},
		})
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}
		if got.Intent != "billing" || got.Confidence != 95 || len(got.Tags) != 2 {
			t.Fatalf("resultado inesperado: %+v", got)
		}
		if resp.ID != "r1" {
			t.Fatalf("esperava resp.ID='r1', obteve %q", resp.ID)
		}
	})

	t.Run("JSON em bloco markdown json", func(t *testing.T) {
		raw := "Aqui esta o resultado:\n```json\n{\"intent\":\"support\",\"confidence\":88,\"tags\":[\"bug\"]}\n```\nObrigado!"
		p := NewMockProvider("mock").WithResponses(ChatResponse{
			Message: AssistantMessage(raw),
		})

		got, _, err := StructuredOutput[classification](context.Background(), p, ChatRequest{
			Model:    "model-a",
			Messages: []Message{UserMessage("classifique")},
		})
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}
		if got.Intent != "support" || got.Confidence != 88 {
			t.Fatalf("resultado inesperado: %+v", got)
		}
	})

	t.Run("JSON em partes multimodais", func(t *testing.T) {
		p := NewMockProvider("mock").WithResponses(ChatResponse{
			Message: Message{
				Role: RoleAssistant,
				Parts: []Part{
					TextPart("```\n"),
					TextPart(`{"intent":"sales","confidence":77,"tags":[]}`),
					TextPart("\n```"),
				},
			},
		})

		got, _, err := StructuredOutput[classification](context.Background(), p, ChatRequest{
			Model: "model-a",
		})
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}
		if got.Intent != "sales" || got.Confidence != 77 {
			t.Fatalf("resultado inesperado: %+v", got)
		}
	})

	t.Run("JSON invalido retorna ErrInvalidJSON", func(t *testing.T) {
		p := NewMockProvider("mock").WithResponses(ChatResponse{
			Message: AssistantMessage(`{"intent": "broken"`),
		})

		_, _, err := StructuredOutput[classification](context.Background(), p, ChatRequest{
			Model: "model-a",
		})
		if !errors.Is(err, ErrInvalidJSON) {
			t.Fatalf("esperava ErrInvalidJSON, obteve %v", err)
		}
	})

	t.Run("conteudo vazio retorna ErrInvalidJSON", func(t *testing.T) {
		p := NewMockProvider("mock").WithResponses(ChatResponse{
			Message: AssistantMessage("   "),
		})

		_, _, err := StructuredOutput[classification](context.Background(), p, ChatRequest{})
		if !errors.Is(err, ErrInvalidJSON) {
			t.Fatalf("esperava ErrInvalidJSON, obteve %v", err)
		}
	})

	t.Run("provider nil retorna ErrNilProvider", func(t *testing.T) {
		_, _, err := StructuredOutput[classification](context.Background(), nil, ChatRequest{})
		if !errors.Is(err, ErrNilProvider) {
			t.Fatalf("esperava ErrNilProvider, obteve %v", err)
		}
	})
}

func TestRouterFallbackAndUsageHook(t *testing.T) {
	primaryErr := NewProviderError("primary", "fast-1", 429, "rate_limit", "muitas requisicoes", nil).WithRetryable(true)
	primary := NewMockProvider("primary").WithErrors(primaryErr)
	backup := NewMockProvider("backup").WithResponses(ChatResponse{
		ID:           "resp_backup",
		Message:      AssistantMessage("resposta do fallback"),
		FinishReason: "stop",
		Usage: Usage{
			InputTokens:    50,
			OutputTokens:   25,
			TotalTokens:    75,
			CostMicroCents: 1200,
		},
	})

	var hookCalled int
	var hookedUsage Usage
	var hookedResp ChatResponse

	router := NewRouter(primary, backup).WithUsageHook(func(_ context.Context, u Usage, r ChatResponse) {
		hookCalled++
		hookedUsage = u
		hookedResp = r
	})

	routes := []Route{
		{Provider: "missing", Model: "m0"},
		{Provider: "primary", Model: "fast-1"},
		{Provider: "backup", Model: "safe-2"},
	}

	resp, err := router.ChatWithFallback(context.Background(), ChatRequest{
		Messages: []Message{UserMessage("oi")},
	}, routes)
	if err != nil {
		t.Fatalf("ChatWithFallback falhou inesperadamente: %v", err)
	}
	if resp.Provider != "backup" || resp.Model != "safe-2" {
		t.Fatalf("esperava backup/safe-2, obteve %s/%s", resp.Provider, resp.Model)
	}
	if resp.Message.Text() != "resposta do fallback" {
		t.Fatalf("mensagem inesperada: %q", resp.Message.Text())
	}
	if primary.CallCount() != 1 || backup.CallCount() != 1 {
		t.Fatalf("contagem de chamadas inesperada: primary=%d backup=%d", primary.CallCount(), backup.CallCount())
	}
	if hookCalled != 1 {
		t.Fatalf("esperava UsageHook chamado 1 vez, obteve %d", hookCalled)
	}
	if hookedUsage.CostMicroCents != 1200 || hookedResp.ID != "resp_backup" {
		t.Fatalf("dados do hook inesperados: usage=%+v resp=%+v", hookedUsage, hookedResp)
	}
}

func TestRouterErrorsAndContextCancellation(t *testing.T) {
	p1 := NewMockProvider("p1").WithErrors(errors.New("timeout p1"))
	p2 := NewMockProvider("p2").WithErrors(errors.New("503 p2"))

	var hookCalled int
	router := NewRouter(p1, p2).WithUsageHook(func(context.Context, Usage, ChatResponse) {
		hookCalled++
	})

	if _, err := router.ChatWithFallback(context.Background(), ChatRequest{}, nil); !errors.Is(err, ErrNoRoutes) {
		t.Fatalf("esperava ErrNoRoutes, obteve %v", err)
	}

	_, err := router.ChatWithFallback(context.Background(), ChatRequest{}, []Route{
		{Provider: "p1", Model: "m1"},
		{Provider: "p2", Model: "m2"},
	})
	if !errors.Is(err, ErrAllRoutesFailed) {
		t.Fatalf("esperava ErrAllRoutesFailed, obteve %v", err)
	}
	if hookCalled != 0 {
		t.Fatalf("UsageHook nao deve ser chamado quando todas as rotas falham")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = router.ChatWithFallback(ctx, ChatRequest{}, []Route{{Provider: "p1", Model: "m1"}})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("esperava context.Canceled, obteve %v", err)
	}
}

func TestSecretAndProviderErrorRedaction(t *testing.T) {
	apiKey := Secret("my-super-secret-token-987654")

	if got := fmt.Sprintf("%s", apiKey); got != "[REDACTED]" {
		t.Fatalf("Secret.String() vazou: %q", got)
	}
	if got := fmt.Sprintf("%#v", apiKey); strings.Contains(got, "987654") {
		t.Fatalf("Secret.GoString() vazou: %q", got)
	}
	jsonBytes, err := json.Marshal(struct {
		Key Secret `json:"key"`
	}{Key: apiKey})
	if err != nil {
		t.Fatalf("json.Marshal falhou: %v", err)
	}
	if strings.Contains(string(jsonBytes), "987654") {
		t.Fatalf("Secret.MarshalJSON() vazou: %s", string(jsonBytes))
	}

	var logBuf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logBuf, nil))
	logger.Info("config", "api_key", apiKey)
	if strings.Contains(logBuf.String(), "987654") {
		t.Fatalf("Secret.LogValue() vazou no slog: %s", logBuf.String())
	}

	underlying := errors.New("upstream rejected header Bearer sk-live-1234567890abcdef and key " + apiKey.Value())
	perr := NewProviderError(
		"acme-ai",
		"acme-large",
		401,
		"invalid_auth",
		"falha de autenticacao usando chave "+apiKey.Value(),
		underlying,
		apiKey,
	)

	formatted := perr.Error()
	if strings.Contains(formatted, apiKey.Value()) {
		t.Fatalf("ProviderError.Error() vazou segredo explicito: %s", formatted)
	}
	if strings.Contains(formatted, "sk-live-1234567890abcdef") {
		t.Fatalf("ProviderError.Error() vazou padrao de chave sk-: %s", formatted)
	}
	if !strings.Contains(formatted, "[REDACTED]") {
		t.Fatalf("esperava [REDACTED] na mensagem de erro: %s", formatted)
	}
	if !errors.Is(perr, underlying) {
		t.Fatalf("ProviderError.Unwrap() nao preservou erro subjacente")
	}
}

func TestUsageAddAndDefensiveClones(t *testing.T) {
	u := Usage{InputTokens: 10, OutputTokens: 5, TotalTokens: 15, CostMicroCents: 300}.
		Add(Usage{InputTokens: 20, OutputTokens: 10, TotalTokens: 30, CostMicroCents: 600})

	if u.InputTokens != 30 || u.OutputTokens != 15 || u.TotalTokens != 45 || u.CostMicroCents != 900 {
		t.Fatalf("Usage.Add retornou valores incorretos: %+v", u)
	}

	rawAudio := []byte{1, 2, 3}
	part := AudioPart("audio/wav", rawAudio)
	rawAudio[0] = 99
	if part.Data[0] != 1 {
		t.Fatalf("AudioPart nao realizou copia defensiva")
	}
}

func TestRouterConcurrencyRace(t *testing.T) {
	var primaryAttempts atomic.Int64
	primary := NewMockProvider("primary").WithChatFunc(func(_ context.Context, req ChatRequest) (ChatResponse, error) {
		if primaryAttempts.Add(1)%2 == 0 {
			return ChatResponse{}, NewProviderError("primary", req.Model, 503, "unavailable", "temporariamente indisponivel", nil)
		}
		return ChatResponse{
			ID:           "ok-primary",
			Provider:     "primary",
			Model:        req.Model,
			Message:      AssistantMessage(`{"ok":true}`),
			FinishReason: "stop",
			Usage:        Usage{InputTokens: 10, OutputTokens: 4, TotalTokens: 14, CostMicroCents: 100},
		}, nil
	})
	fallback := NewMockProvider("fallback").WithChatFunc(func(_ context.Context, req ChatRequest) (ChatResponse, error) {
		return ChatResponse{
			ID:           "ok-fallback",
			Provider:     "fallback",
			Model:        req.Model,
			Message:      AssistantMessage("```json\n{\"ok\":true}\n```"),
			FinishReason: "stop",
			Usage:        Usage{InputTokens: 12, OutputTokens: 5, TotalTokens: 17, CostMicroCents: 150},
		}, nil
	})

	var totalCost atomic.Int64
	router := NewRouter(primary, fallback).
		WithDefaultRoutes(
			Route{Provider: "primary", Model: "m-primary"},
			Route{Provider: "fallback", Model: "m-fallback"},
		).
		WithUsageHook(func(_ context.Context, u Usage, _ ChatResponse) {
			totalCost.Add(u.CostMicroCents)
		})

	type payload struct {
		OK bool `json:"ok"`
	}

	const workers = 32
	var wg sync.WaitGroup
	wg.Add(workers)
	errCh := make(chan error, workers)

	for i := 0; i < workers; i++ {
		go func(idx int) {
			defer wg.Done()
			got, _, err := StructuredOutput[payload](context.Background(), router, ChatRequest{
				Messages: []Message{UserMessage(fmt.Sprintf("req-%d", idx))},
				Metadata: map[string]string{"worker": fmt.Sprintf("%d", idx)},
			})
			if err != nil {
				errCh <- err
				return
			}
			if !got.OK {
				errCh <- errors.New("esperava ok=true")
			}
		}(i)
	}

	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatalf("erro concorrente: %v", err)
	}
	if totalCost.Load() == 0 {
		t.Fatalf("esperava custo acumulado > 0 no UsageHook")
	}
}
