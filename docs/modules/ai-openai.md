# Módulo `ai/provider/openai`

O módulo `github.com/promovaweb/go-sdk/ai/provider/openai` (pacote `openai`) implementa o provedor OpenAI para a camada de IA do `go-sdk`, atendendo integralmente às interfaces `ai.Provider`, `ai.StreamProvider` e `ai.Embedder` sem dependências de terceiros.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/ai/provider/openai
```

- **Import path:** `github.com/promovaweb/go-sdk/ai/provider/openai`
- **Go:** `1.27+`
- **Dependências:** `github.com/promovaweb/go-sdk/ai` e biblioteca padrão do Go.

---

## Configuração e Opções

`openai.New(cfg, opts...)` cria um `*openai.Client` pronto para uso concorrente:

- **`Config.APIKey`**: chave da API OpenAI (obrigatória; armazenada como `ai.Secret`).
- **`Config.BaseURL`**: endpoint base opcional (padrão `https://api.openai.com/v1`), útil para proxies ou endpoints compatíveis.
- **`Config.Organization`**: cabeçalho `OpenAI-Organization` opcional.
- **`Config.DefaultModel`**: modelo utilizado quando `ChatRequest.Model` ou `EmbedRequest.Model` estiver vazio.
- **`WithHTTPClient(*http.Client)`**: opção para injetar um cliente HTTP customizado.

---

## Recursos Suportados

- **Chat Completions (`POST /chat/completions`)**: mensagens multimodais (`text`, `image_url`, `audio`), `Temperature`, `MaxTokens`, `Tools` e `ToolCalls`.
- **Structured Outputs (`response_format`)**: quando `ChatRequest.JSONSchema` é informado, envia `response_format` do tipo `json_schema` com `strict: true`, compatível com `ai.StructuredOutput[T]`.
- **Streaming SSE**: consome eventos `data: ...` até `data: [DONE]`, emitindo `ai.StreamChunk` com `Delta`, `ToolCalls`, `FinishReason` e `Usage` final (`stream_options.include_usage`).
- **Embeddings (`POST /embeddings`)**: ordena os vetores retornados por `index` e devolve `[][]float32` com contabilidade de tokens em `ai.Usage`.
- **Integração com `ai.Router`**: registra-se sob o nome `"openai"` para fallback e hooks de uso.

---

## Tratamento de Erros e Segurança

Erros da API ou de transporte retornam `*openai.APIError`, expondo `StatusCode`, `Type`, `Code`, `Param`, `RequestID`, `Unwrap()` e `Retryable()` (verdadeiro para HTTP 429 e 5xx). A `APIKey` e padrões conhecidos de credenciais são redigidos automaticamente via `ai.RedactSecrets` antes de compor `Message` e `Error()`.

---

## Testes Offline

```bash
cd ai/provider/openai && go vet ./... && go test -race -v ./...
```
