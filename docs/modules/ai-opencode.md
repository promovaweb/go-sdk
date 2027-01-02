# Módulo `ai/provider/opencode`

O módulo `github.com/promovaweb/go-sdk/ai/provider/opencode` fornece o provedor **OpenCode** para a camada de IA do `go-sdk`, implementando `ai.Provider` e `ai.StreamProvider` com biblioteca padrão pura do Go.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/ai/provider/opencode
```

- **Import path:** `github.com/promovaweb/go-sdk/ai/provider/opencode`
- **Go:** `1.27+`
- **Dependências:** `github.com/promovaweb/go-sdk/ai` (sem dependências externas).

---

## Modos de Operação

### 1. Cliente HTTP (`New`)

Conecta a um servidor OpenCode local ou remoto (padrão `http://127.0.0.1:4096`):

- **Modo Sessão (`ModeSession`, padrão):** cria ou reutiliza sessão via `POST /session`, envia mensagens via `POST /session/{id}/message` e consome eventos SSE em `GET /event` para `Stream`.
- **Modo OpenAI (`ModeOpenAI` / `WithOpenAICompatible(true)`):** envia requisições síncronas e em streaming SSE para `/v1/chat/completions`, com suporte a ferramentas (`Tools`/`ToolCalls`) e `JSONSchema`.
- **Autenticação e Segurança:** suporta `WithBasicAuth` e `WithBearerToken` usando `ai.Secret`. Todos os erros retornam `*ai.ProviderError` com redação automática de tokens e senhas, marcando HTTP 429 e 5xx como `Retryable`.

### 2. Runner CLI (`NewCLIClient`)

Aciona o binário `opencode` em modo headless (`opencode run --format json`) para automações sem servidor HTTP:

- **Injeção de Executor:** a interface `CommandRunner` (implementação padrão `ExecRunner`) permite substituir a execução real por um `FakeRunner` em testes offline.
- **Saída NDJSON:** interpreta eventos `text` e `step_finish` (com contadores inteiros de tokens em `ai.Usage`), além de suportar cancelamento via `context.Context` e redação de segredos em `stderr`.

---

## Integração com `ai.Router`

Tanto `*opencode.Client` quanto `*opencode.CLIClient` podem ser registrados diretamente no `ai.NewRouter(...)` para fallback ordenado e contabilização de uso via `WithUsageHook`.

---

## Testes Offline

```bash
cd ai/provider/opencode && go vet ./... && go test -race -v ./...
```
