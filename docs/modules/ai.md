# Módulo `ai`

O módulo `github.com/promovaweb/go-sdk/ai` inaugura a camada de IA do `go-sdk` com contratos unificados para LLMs, streaming, embeddings, structured outputs, roteamento com fallback e contabilidade de uso em inteiros (`int64`), utilizando exclusivamente a biblioteca padrão do Go.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/ai
```

- **Import path:** `github.com/promovaweb/go-sdk/ai`
- **Go:** `1.27+`
- **Dependências:** nenhuma (biblioteca padrão pura do Go).

---

## Contratos e Tipos

- **`Provider`**: interface principal com `Name() string` e `Chat(ctx, ChatRequest) (ChatResponse, error)`.
- **`StreamProvider`**: interface opcional com `Stream(ctx, ChatRequest) (<-chan StreamChunk, error)`.
- **`Embedder`**: interface de embeddings com `Embed(ctx, EmbedRequest) (EmbedResponse, error)`.
- **`Message` e `Part`**: suportam `RoleSystem`, `RoleUser`, `RoleAssistant` e `RoleTool`, conteúdo multimodal (`PartText`, `PartImageURL`, `PartAudio`) e chamadas de ferramentas (`ToolDefinition` e `ToolCall`).
- **`Usage`**: contabiliza `InputTokens`, `OutputTokens`, `TotalTokens` e `CostMicroCents` em `int64` (sem `float64`), evitando erros de arredondamento ao integrar com `modules/credits`.

---

## Structured Output

`StructuredOutput[T any](ctx, provider, req) (T, ChatResponse, error)` executa a chamada de chat, extrai o JSON da resposta (removendo cercas markdown como ` ```json ` quando retornadas pelo modelo) e decodifica o payload em `T`.

- Em conteúdo vazio ou JSON inválido, retorna erro envolvendo `ErrInvalidJSON`.
- Quando `provider == nil`, retorna `ErrNilProvider`.

---

## Roteamento com Fallback e Hooks de Uso

`NewRouter(providers ...Provider)` registra provedores e permite:

- **`ChatWithFallback(ctx, req, routes)`**: percorre `[]Route` em ordem, aplicando o `Model` da rota e avançando para o próximo destino em caso de falha. Se o contexto for cancelado, interrompe imediatamente.
- **`WithUsageHook(func(ctx, Usage, ChatResponse))`**: executa callbacks após cada resposta bem-sucedida, pronto para conectar contabilidade de tokens e microcentavos a `modules/credits`.
- **`MockProvider`**: provedor thread-safe em memória para testes 100% offline de `Chat`, `Stream`, `Embed`, `StructuredOutput` e `Router`.

---

## Segurança de Credenciais (`Secret` e `ProviderError`)

- **`Secret`**: mascara valores em `fmt`, `log/slog` (`LogValue`), `MarshalText` e `MarshalJSON` com `"[REDACTED]"`.
- **`ProviderError`**: redige automaticamente segredos explícitos e padrões comuns de chaves de API tanto em `Message` quanto no erro subjacente retornado por `Error()`, preservando `Unwrap()` para `errors.Is` e `errors.As`.

---

## Testes Offline

```bash
cd ai && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```
