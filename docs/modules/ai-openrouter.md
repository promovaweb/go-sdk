# Módulo `ai/provider/openrouter`

O módulo `github.com/promovaweb/go-sdk/ai/provider/openrouter` fornece o provedor oficial do OpenRouter para a camada `ai` do `go-sdk`, construído exclusivamente com a biblioteca padrão do Go.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/ai/provider/openrouter
```

- **Import path:** `github.com/promovaweb/go-sdk/ai/provider/openrouter`
- **Go:** `1.27+`
- **Dependências:** `github.com/promovaweb/go-sdk/ai` (sem dependências externas).

---

## Interfaces Implementadas

O `*openrouter.Client` implementa integralmente os contratos do pacote `ai`:

- **`ai.Provider`**: `Name()` retorna `"openrouter"` e `Chat(ctx, req)` chama `POST /chat/completions` com suporte a mensagens multimodais, `Tools`, `JSONSchema` e `FallbackModels`.
- **`ai.StreamProvider`**: `Stream(ctx, req)` consome eventos SSE de `POST /chat/completions` com `stream: true`, emitindo `ai.StreamChunk` com `Delta`, `ToolCalls`, `FinishReason` e `Usage`.
- **`ai.Embedder`**: `Embed(ctx, req)` chama `POST /embeddings` e retorna vetores ordenados por índice.

Além dos contratos base, o cliente oferece **`ListModels(ctx)`** para consultar o catálogo `GET /models` do OpenRouter.

---

## Configuração (`Config` e `Option`)

| Campo / Opção | Descrição |
| --- | --- |
| `APIKey` | Chave de autenticação obrigatória enviada em `Authorization: Bearer`. |
| `BaseURL` | URL base da API (padrão: `https://openrouter.ai/api/v1`). |
| `DefaultModel` | Modelo padrão usado quando `req.Model` não é informado. |
| `SiteURL` | Enviado no cabeçalho `HTTP-Referer` quando preenchido. |
| `AppTitle` | Enviado no cabeçalho `X-Title` quando preenchido. |
| `FallbackModels` | Lista enviada no campo `models` para fallback nativo no OpenRouter. |
| `WithHTTPClient` | Injeta um `*http.Client` customizado em `New(cfg, opts...)`. |

---

## Segurança e Tratamento de Erros (`*APIError`)

Todas as falhas HTTP e de transporte retornam `*openrouter.APIError` com:

- **Redação automática**: a `APIKey` configurada e padrões comuns de segredos são substituídos por `[REDACTED]` na mensagem e no erro encadeado (`Unwrap()`).
- **Classificação de retentativa**: `IsRetryable()` identifica status transitórios (`429`, `500`, `502`, `503`, `504`).

---

## Testes Offline

Os testes usam `httptest.NewServer` e não requerem acesso à internet:

```bash
cd ai/provider/openrouter && go vet ./... && go test -race -v ./...
```
