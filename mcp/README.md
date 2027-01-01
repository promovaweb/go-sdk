# `mcp` (`sdkmcp`) — Framework para Servidores MCP Seguros em Go

[![Go 1.27+](https://img.shields.io/badge/Go-1.27+-00ADD8?style=flat-square&logo=go&logoColor=white)](https://go.dev/)
[![Licença MIT](https://img.shields.io/badge/Licença-MIT-14E0C8?style=flat-square)](../LICENSE)

Módulo Go independente (`github.com/promovaweb/go-sdk/mcp`, pacote raiz `sdkmcp`) para construir servidores **Model Context Protocol (MCP)** prontos para produção em Go — sobre **STDIO**, **Streamable HTTP** ou **execução in-process** — com segurança por padrão (*fail-closed*), anotações obrigatórias, permissões em duas camadas, confirmação vinculada à prévia, OAuth 2.1 completo, Resources, Prompts, Completion e catálogo introspectável (`Catalog()`).

---

## Visão Geral e Princípios de Segurança

Todo servidor construído com `sdkmcp` impõe, desde a inicialização (`sdkmcp.New`):

- **Validação ansiosa (*eager*):** anotações MCP obrigatórias (`Title`, `DestructiveHint`, `OpenWorldHint`), consistência entre `Permission`/`BulkWrite`/`BulkDestructive` e anotações, compilação de `InputSchema` (JSON Schema), verificação de grupos/ferramentas e bloqueio de duplicatas.
- **Somente leitura por padrão:** `DefaultPermissions()` ativa apenas `Read: true`. Escrita (`AllowWrite`), escrita em massa (`AllowBulkWrite`), exclusão (`AllowDelete`) e exclusão em massa (`AllowBulkDestructive`) começam desativadas.
- **Permissões em duas camadas:** filtradas tanto em `tools/list` quanto revalidadas em `tools/call`, calculando a interseção entre permissões do servidor, permissões opcionais do módulo e escopos da identidade autenticada (`auth.Identity`).
- **Confirmação humana vinculada à prévia:** ações perigosas exigem aprovação via **MCP Elicitation** (incluindo SEP-2322 multi-round-trip para clientes `>= 2026-07-28`) ou fallback de prévia + `confirm_token` descartável vinculado a `(subject, clientID, tool, account, hash(args), hash(preview))`. Se o estado remoto mudar antes da confirmação, nada é executado (`preview_changed`).
- **Sem vazamento de dados:** respostas limitadas por tamanho (`DefaultMaxResponseBytes = 32 KiB`) com truncamento inteligente de listas, erros acionáveis (`*ToolError`) com `correlation_id` para erros internos, sanitização de URLs/segredos e telemetria `UsageEvent` sem argumentos nem credenciais.
- **Autenticação obrigatória em HTTP:** o pacote `mcp/httpserver` **não possui modo HTTP sem autenticação**.

---

## Instalação e Isolamento de Dependências

Requer **Go 1.27+**.

```bash
go get github.com/promovaweb/go-sdk/mcp
```

Para persistência em SQLite (módulo Go separado, opcional):

```bash
go get github.com/promovaweb/go-sdk/mcp/store/sqlite
```

### Isolamento de dependências

O módulo `github.com/promovaweb/go-sdk/mcp` possui `go.mod` próprio e **não depende de Bubble Tea (`tui`), Cobra (`cli`), servidores HTTP de terceiros nem drivers SQLite**:

| Dependência direta em `mcp/go.mod` | Finalidade |
| --- | --- |
| `github.com/modelcontextprotocol/go-sdk` | Implementação oficial do protocolo MCP e Streamable HTTP |
| `github.com/google/jsonschema-go` | Validação estrita de `InputSchema` e `OutputSchema` |
| `github.com/golang-jwt/jwt/v5` | Verificação JWT no modo OAuth externo (`auth/oauth`) |
| `golang.org/x/crypto` | Hash de senhas Argon2id no servidor OAuth embutido (`auth/oauth`) |
| `github.com/promovaweb/go-sdk/identity` | Tipo `identity.Actor` (stdlib pura) |
| `github.com/promovaweb/go-sdk/tenant` | Propagação de tenant (stdlib pura) |

Binários somente STDIO importam apenas `github.com/promovaweb/go-sdk/mcp` (e opcionalmente `mcp/accounts`) sem puxar `modernc.org/sqlite`, `cli` ou `tui`. O driver SQLite puro-Go vive exclusivamente no módulo separado [`mcp/store/sqlite`](./store/sqlite/README.md).

---

## Exemplos Práticos Completos

### 1. Servidor MCP via STDIO

No modo STDIO, apenas frames JSON-RPC vão para `stdout`; logs de diagnóstico e eventos de uso vão exclusivamente para `stderr`.

```go
package main

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"os/signal"

	sdkmcp "github.com/promovaweb/go-sdk/mcp"
)

func main() {
	mod := sdkmcp.Module{
		Name:        "tickets",
		Description: "Consulta e gestão de chamados",
		Tools: []sdkmcp.Tool{
			{
				Name:        "list",
				Description: "Lista chamados abertos com paginação.",
				Group:       "tickets",
				Default:     true,
				Permission:  sdkmcp.PermissionRead,
				InputSchema: json.RawMessage(`{
					"type": "object",
					"properties": {
						"limit": {"type": "integer", "minimum": 1, "maximum": 100}
					}
				}`),
				Annotations: sdkmcp.ReadOnlyAnnotations("Listar chamados"),
				Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
					limit, err := call.Int("limit")
					if err != nil {
						return nil, err
					}
					if limit == 0 {
						limit = 20
					}
					return sdkmcp.ListResult[map[string]any]{
						Items:   []map[string]any{{"id": "TCK-101", "status": "open"}},
						HasMore: false,
						Total:   1,
					}, nil
				},
			},
		},
	}

	srv, err := sdkmcp.New(
		sdkmcp.WithBranding(sdkmcp.Branding{
			Name:         "tickets-mcp",
			Version:      "1.0.0",
			Instructions: "Use tickets_list para consultar chamados abertos.",
		}),
		sdkmcp.WithModule(mod),
	)
	if err != nil {
		log.Fatal(err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	if err := srv.RunStdio(ctx); err != nil {
		log.Fatal(err)
	}
}
```

---

### 2. Servidor Streamable HTTP + OAuth 2.1 (com persistência SQLite ou Memória)

O `httpserver.Handler` exige autenticação OAuth 2.1 (embutida nos Modos 1 e 2 ou externa no Modo 3), valida `Host` e `Origin`, recusa credenciais na query string e isola sessões MCP (`Mcp-Session-Id`) por `(subject, clientID, method)`.

```go
package main

import (
	"context"
	"log"
	"net/http"
	"time"

	sdkmcp "github.com/promovaweb/go-sdk/mcp"
	"github.com/promovaweb/go-sdk/mcp/auth"
	"github.com/promovaweb/go-sdk/mcp/auth/oauth"
	"github.com/promovaweb/go-sdk/mcp/httpserver"
	"github.com/promovaweb/go-sdk/mcp/store/memory"
	"github.com/promovaweb/go-sdk/tenant"
)

func main() {
	ctx := context.Background()
	store := memory.New() // Em produção, use sqlite.Open("/var/lib/app/mcp.db")

	// Cria usuário local inicial (Modo 1: login/consentimento embutidos).
	if _, _, err := oauth.EnsureUser(ctx, store, "admin", "senha-segura-min-8"); err != nil {
		log.Fatal(err)
	}

	srv, err := sdkmcp.New(
		sdkmcp.WithBranding(sdkmcp.Branding{
			Name:       "minha-api-mcp",
			Version:    "1.0.0",
			PrimaryHex: "#00ADD8",
		}),
		sdkmcp.AllowWrite(),
		sdkmcp.WithModule(meuModulo),
	)
	if err != nil {
		log.Fatal(err)
	}

	perms := srv.Permissions()
	oauthSrv, err := oauth.NewServer(oauth.Config{
		PublicURL:         "https://mcp.exemplo.com",
		MCPPath:           "/mcp",
		Store:             store,
		ServerPermissions: &perms,
		Branding:          srv.Branding(),
		// Modo 2 (opcional): reaproveitar sessão de login do app host:
		// Authenticator: oauth.ActorAuthenticator("/login"),
	})
	if err != nil {
		log.Fatal(err)
	}

	// API Keys opcionais (somente via header Authorization: Bearer mcpk_...).
	keyMgr := auth.NewKeyManager(store)

	handler, err := httpserver.New(srv, httpserver.Config{
		PublicURL:       "https://mcp.exemplo.com",
		MCPPath:         "/mcp",
		OAuthServer:     oauthSrv,
		EnableAPIKeys:   true,
		APIKeyValidator: keyMgr,
		TenantExtractor: tenant.HeaderExtractor("X-Tenant-ID"),
		SessionTimeout:  30 * time.Minute,
	})
	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	handler.RegisterRoutes(mux) // Registra /.well-known/*, /oauth/* e /mcp

	log.Fatal(http.ListenAndServe(":8080", mux))
}
```

> **Modo 3 (Provedor OAuth/OIDC externo):** configure `oauth.NewJWKSKeyFunc` + `oauth.NewExternalVerifier` e informe `ExternalVerifier` + `ExternalIssuer` em `httpserver.Config` no lugar de `OAuthServer`.

---

### 3. Resources, ResourceTemplates, Prompts e Completion

Recursos estáticos, templates RFC 6570, prompts e `completion/complete` podem ser registrados no nível do módulo (`Module.Resources`, `Module.ResourceTemplates`, `Module.Prompts`), via `Option` (`WithResource`, `WithResourceTemplate`, `WithPrompt`, `WithCompletionHandler`) ou dinamicamente após `New` (`AddResource`, `AddResourceTemplate`, `AddPrompt`). Todos passam por autenticação e enriquecimento de contexto (`auth.Identity`, `identity.Actor` e `tenant`).

```go
srv, err := sdkmcp.New(
	sdkmcp.WithModule(mod),
	sdkmcp.WithResource(sdkmcp.Resource{
		URI:         "docs://guia-rapido",
		Name:        "guia-rapido",
		Title:       "Guia Rápido",
		Description: "Instruções operacionais do sistema.",
		MIMEType:    "text/markdown",
		Handler: func(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
			return &mcp.ReadResourceResult{
				Contents: []*mcp.ResourceContents{{
					URI:      req.Params.URI,
					MIMEType: "text/markdown",
					Text:     "# Guia Rápido\nUse `tickets_list` para consultar chamados.",
				}},
			}, nil
		},
	}),
	sdkmcp.WithResourceTemplate(sdkmcp.ResourceTemplate{
		URITemplate: "tickets://{id}",
		Name:        "ticket-by-id",
		Description: "Lê detalhes de um chamado pelo ID.",
		MIMEType:    "application/json",
		Handler: func(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
			return &mcp.ReadResourceResult{
				Contents: []*mcp.ResourceContents{{
					URI:      req.Params.URI,
					MIMEType: "application/json",
					Text:     `{"uri":"` + req.Params.URI + `"}`,
				}},
			}, nil
		},
	}),
	sdkmcp.WithPrompt(sdkmcp.Prompt{
		Name:        "resumir-chamado",
		Title:       "Resumir Chamado",
		Description: "Gera um resumo executivo de um chamado.",
		Arguments: []sdkmcp.PromptArgument{
			{Name: "id", Description: "ID do chamado", Required: true},
		},
		Handler: func(ctx context.Context, req *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
			id := req.Params.Arguments["id"]
			return &mcp.GetPromptResult{
				Description: "Resumo do chamado " + id,
				Messages: []*mcp.PromptMessage{{
					Role:    "user",
					Content: &mcp.TextContent{Text: "Resuma o chamado " + id + " e liste próximos passos."},
				}},
			}, nil
		},
	}),
	sdkmcp.WithCompletionHandler(func(ctx context.Context, req *mcp.CompleteRequest) (*mcp.CompleteResult, error) {
		return &mcp.CompleteResult{
			Completion: mcp.CompletionResultDetails{
				Values: []string{"TCK-101", "TCK-102"},
			},
		}, nil
	}),
)
```

---

### 4. Introspecção com `Catalog()`

`srv.Catalog()` retorna um snapshot imutável (cópia defensiva) em ordem determinística de todas as ferramentas ativas, recursos, templates, prompts e suporte a completion — ideal para gerar endpoints `/api/v1`, especificações OpenAPI ou inspeção em TUI/CLI.

```go
cat := srv.Catalog()
for _, tool := range cat.Tools {
	fmt.Printf("%s [%s] perm=%s confirm=%v\n",
		tool.Name, tool.Module, tool.Permission, tool.RequiresConfirmation)
}
```

---

### 5. Execução In-Process com `CallTool`

`srv.CallTool(ctx, name, args)` executa o pipeline completo do servidor (autenticação via `auth.Identity` ou `identity.Actor` no `ctx`, tenant, permissões em duas camadas, validação de schema, prévia + `confirm_token`, rate limit, recuperação de panic, limite de resposta e telemetria) diretamente em memória, sem serialização STDIO/HTTP.

```go
ctx := auth.ContextWithIdentity(context.Background(), auth.Identity{
	Subject:  "usr_42",
	TenantID: "acme",
	ClientID: "api-interna",
	Method:   auth.MethodOAuth,
	Scopes:   []string{auth.ScopeRead, auth.ScopeWrite},
})

res, err := srv.CallTool(ctx, "tickets_list", map[string]any{"limit": 10})
if err != nil {
	// Erro de lookup (ferramenta inexistente) ou serialização de args.
	log.Fatal(err)
}
if res.IsError {
	// Erro de negócio, permissão ou confirmação (*ToolError serializado).
	log.Printf("erro da ferramenta: %v", res.StructuredContent)
}
```

---

### 6. Prévia + Confirmação Humana (Elicitation e Fallback `confirm_token`)

Ferramentas com `PermissionDelete`, `BulkDestructive`, `BulkWrite`, `RequireConfirmation: true`, `DestructiveHint: true` ou `ShouldConfirm` retornando `true` exigem confirmação humana antes de rodar o `Handler`.

```go
deleteTool := sdkmcp.Tool{
	Name:        "delete",
	Description: "Remove permanentemente um chamado pelo ID.",
	Group:       "tickets",
	Permission:  sdkmcp.PermissionDelete,
	InputSchema: json.RawMessage(`{
		"type": "object",
		"properties": {
			"id": {"type": "string", "minLength": 1}
		},
		"required": ["id"]
	}`),
	Annotations: sdkmcp.DestructiveAnnotations("Excluir chamado", true),
	Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
		id, err := call.RequiredString("id")
		if err != nil {
			return sdkmcp.Preview{}, err
		}
		return sdkmcp.Preview{
			Summary: fmt.Sprintf("Excluir permanentemente o chamado %s.", sdkmcp.QuotePreviewLabel(id)),
			Details: map[string]any{
				"ticket_id": id,
				"impacto":   "Ação irreversível",
			},
		}, nil
	},
	Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
		id, _ := call.RequiredString("id")
		return map[string]any{"deleted": true, "id": id}, nil
	},
}
```

**Fluxo sem MCP Elicitation (fallback `confirm_token`):**
1. Primeira chamada sem `confirm_token` → retorna `status: "confirmation_required"`, `preview`, `prompt_summary`, `confirm_token` (prefixo `cfm_`, TTL padrão `2m`) e `expires_in_seconds`.
2. Segunda chamada com os **mesmos argumentos** + `"confirm_token": "cfm_..."` → o servidor recalcula a prévia, verifica se `(subject, clientID, tool, account, hash(args), hash(preview))` batem e consome o token atomicamente. Se a prévia mudou, retorna `code: "preview_changed"` com nova prévia e novo token, sem executar o handler.

---

## Referência Completa da API (`sdkmcp`)

### Constantes e Versionamento

| Constante | Valor padrão | Descrição |
| --- | --- | --- |
| `Version` | `"0.3.2"` | Versão semântica do módulo `mcp`. |
| `DefaultMaxResponseBytes` | `32 * 1024` (32 KiB) | Tamanho máximo serializado de resposta de ferramenta. |
| `DefaultConfirmTTL` | `2 * time.Minute` | Validade padrão de `confirm_token` e `RequestState`. |
| `DefaultMaxPendingConfirms` | `1024` | Limite em memória de tokens de confirmação pendentes. |
| `MaxConfirmationMessageBytes` | `32 * 1024` (32 KiB) | Limite da mensagem de confirmação (recusa com `preview_too_large` em vez de truncar). |
| `DefaultPreviewLabelMaxRunes` | `60` | Comprimento máximo de rótulos em `QuotePreviewLabel`. |

### Servidor (`Server`) e Construtor

```go
func New(opts ...Option) (*Server, error)
```

| Método | Assinatura | Descrição |
| --- | --- | --- |
| `RunStdio` | `(s *Server) RunStdio(ctx context.Context) error` | Executa o servidor sobre `stdin`/`stdout` (logs apenas em `stderr`). |
| `RunTransport` | `(s *Server) RunTransport(ctx context.Context, transport mcp.Transport) error` | Executa sobre um `mcp.Transport` local e marca a sessão como local. |
| `ConnectStdio` | `(s *Server) ConnectStdio(ctx context.Context, transport mcp.Transport) (*mcp.ServerSession, error)` | Conecta sessão STDIO/local sem bloquear. |
| `CallTool` | `(s *Server) CallTool(ctx context.Context, name string, args map[string]any) (*mcp.CallToolResult, error)` | Invoca uma ferramenta diretamente em memória passando por todo o pipeline. |
| `Catalog` | `(s *Server) Catalog() Catalog` | Retorna snapshot determinístico de ferramentas, recursos, templates e prompts. |
| `AddResource` | `(s *Server) AddResource(r Resource) error` | Registra um recurso MCP estático. |
| `AddResourceTemplate` | `(s *Server) AddResourceTemplate(t ResourceTemplate) error` | Registra um template de recurso RFC 6570. |
| `AddPrompt` | `(s *Server) AddPrompt(p Prompt) error` | Registra um prompt MCP. |
| `MCPServer` | `(s *Server) MCPServer() *mcp.Server` | Expõe o `*mcp.Server` subjacente do SDK oficial. |
| `Branding` | `(s *Server) Branding() Branding` | Retorna a configuração `Branding`. |
| `Permissions` | `(s *Server) Permissions() Permissions` | Retorna o teto de permissões do servidor. |
| `RegisteredTools` | `(s *Server) RegisteredTools() []string` | Lista os nomes expostos das ferramentas ativas em ordem determinística. |

### Opções (`Option`)

| Opção | Descrição |
| --- | --- |
| `WithBranding(b Branding)` | Define nome, versão, instruções e identidade visual (telas OAuth). |
| `WithPermissions(p Permissions)` | Substitui a política de permissões do servidor. |
| `AllowWrite()` | Habilita ferramentas `PermissionWrite`. |
| `AllowBulkWrite()` | Habilita ferramentas `BulkWrite` (requer `Write`). |
| `AllowDelete()` | Habilita ferramentas `PermissionDelete`. |
| `AllowBulkDestructive()` | Habilita ferramentas `BulkDestructive` (requer `Delete`). |
| `RequireElicitationForBulk()` | Exige MCP Elicitation para ações `BulkDestructive`, recusando `confirm_token`. |
| `WithModule(m Module)` | Registra um módulo (ferramentas, recursos, templates e prompts). |
| `WithGroups(groups ...string)` | Ativa ferramentas dos grupos informados em todos os módulos. |
| `WithAllGroups()` | Ativa todos os grupos **não isolados** (`IsolatedGroups` exigem nomeação explícita). |
| `WithTools(names ...string)` | Ativa ferramentas específicas (nome local ou prefixado). |
| `WithIncludeDefault()` | Mantém ferramentas `Default: true` ativas junto a `WithGroups`/`WithTools`. |
| `WithPrefixPolicy(policy PrefixPolicy)` | `PrefixAlways` (padrão) ou `PrefixMultiOnly` (omite prefixo com 1 módulo). |
| `WithMaxResponseBytes(n int)` | Define o teto de resposta (mínimo 256 bytes). |
| `WithConfirmTTL(d time.Duration)` | Define o TTL dos tokens de confirmação. |
| `WithMaxPendingConfirms(n int)` | Define o limite de confirmações pendentes em memória. |
| `WithUsageRecorder(r UsageRecorder)` | Configura o destino dos eventos sanitizados `UsageEvent`. |
| `WithErrorTranslator(fn ErrorTranslator)` | Traduz erros de domínio em `*ToolError`. |
| `WithStderr(w io.Writer)` | Redireciona diagnósticos e logs de correlação (padrão `os.Stderr`). |
| `WithClock(now func() time.Time)` | Injeta relógio customizado (testes determinísticos). |
| `WithResource(r Resource)` | Registra recurso estático na construção do servidor. |
| `WithResourceTemplate(t ResourceTemplate)` | Registra template de recurso na construção do servidor. |
| `WithPrompt(p Prompt)` | Registra prompt na construção do servidor. |
| `WithCompletionHandler(fn CompletionHandler)` | Configura handler para `completion/complete`. |

### Tipos Principais

- **Módulos e Ferramentas:** `Module`, `Tool`, `ToolCall`, `ToolHandler`, `ToolRateLimit`, `PrefixPolicy` (`PrefixAlways`, `PrefixMultiOnly`), `Branding`, `AccountLister`, `AccountListerFunc`.
- **Permissões e Anotações:** `Permission` (`PermissionRead`, `PermissionWrite`, `PermissionDelete`), `Permissions` (`DefaultPermissions()`, `Allows`, `AllowsTool`, `Intersect`), `BoolPtr`, `ReadOnlyAnnotations`, `WriteAnnotations`, `DestructiveAnnotations`.
- **Leitura Tipada de Argumentos (`ToolCall`):** `Decode(dst)`, `String`, `RequiredString`, `StringPtr`, `Int`, `RequiredInt`, `IntPtr`, `Bool`, `RequiredBool`, `BoolPtr`, `StringSlice`, `Date`, `RequiredDate`, `DatePtr`, `RejectUnusedArgs`.
- **Capacidades MCP:** `Resource`, `ResourceHandler`, `ResourceTemplate`, `Prompt`, `PromptArgument`, `PromptHandler`, `CompletionHandler`.
- **Catálogo:** `Catalog`, `ToolDescriptor`, `ResourceDescriptor`, `ResourceTemplateDescriptor`, `PromptDescriptor`.
- **Respostas:** `ListResult[T any]`.
- **Prévia e Sanitização:** `Preview`, `PreviewFunc`, `PreviewChange`, `UntrustedText`, `Untrusted`, `SanitizePreviewLine`, `QuotePreviewLabel`, `FormatPreviewSlice`, `FormatPreviewField`, `FormatPreviewBody`, `FormatPreviewChanges`, `DigitsOnly`, `MaskDocument`, `FormatDocument`.
- **Upstream e Redação:** `IsUncertainOutcome`, `UncertainOutcomeError`, `MaskSensitiveText`, `UpstreamRejectionDetail`, `UpstreamRejectionError`.
- **Validação de URLs (Anti-SSRF):** `IsPublicHost`, `ValidatePublicHTTPSURL`, `SanitizeURLForOutput`, `SanitizeIntegrationURL`.
- **Telemetria:** `Outcome` (`OutcomeOK`, `OutcomeDenied`, `OutcomeError`, `OutcomePreview`), `UsageEvent`, `UsageRecorder`, `UsageRecorderFunc`, `SlogUsageRecorder`, `ContextWithTransport`.

### Erros Exportados (`*ToolError` e Códigos `Code*`)

`ToolError` (`NewToolError(code, message, hint)`) encapsula `Code`, `Message`, `Hint`, `Retryable` e `CorrelationID`:

| Categoria | Códigos |
| --- | --- |
| Autenticação e Permissão | `CodeUnauthorized`, `CodePermissionDenied`, `CodeBulkWriteDisabled`, `CodeBulkDestructiveDisabled` |
| Confirmação e Prévia | `CodeElicitationRequired`, `CodeConfirmationDeclined`, `CodeConfirmationCancelled`, `CodeConfirmationFailed`, `CodeInvalidConfirmToken`, `CodePreviewChanged`, `CodePreviewTooLarge` |
| Argumentos, Contas e URLs | `CodeInvalidArguments`, `CodeAccountNotConfigured`, `CodeAccountRequired`, `CodeAccountNotFound`, `CodeInvalidURL` |
| Upstream e Sistema | `CodeNotFound`, `CodeRateLimited`, `CodeUpstreamUnauthorized`, `CodeUpstreamForbidden`, `CodeUpstreamRejected`, `CodeUncertainOutcome`, `CodeUpstreamTimeout`, `CodeUpstreamError`, `CodeInternalError` |

---

## Subpacotes de `mcp`

| Subpacote | Import Path | Responsabilidade |
| --- | --- | --- |
| `accounts` | `github.com/promovaweb/go-sdk/mcp/accounts` | Registro genérico multiconta isolado por usuário (`Registry[Cfg, Client]`, `NewRegistry`, `Entry`, `Resolved`, `Summary`, `WithServiceName`, `WithListToolName`, `WithAllowedEnvironments`). Implementa `sdkmcp.AccountLister`. |
| `auth` | `github.com/promovaweb/go-sdk/mcp/auth` | Contratos de autenticação sem dependências externas: `Identity`, `Method` (`MethodEnv`, `MethodOAuth`, `MethodAPIKey`), escopos (`ScopeRead`, `ScopeWrite`, `ScopeBulkWrite`, `ScopeDelete`, `ScopeBulkDelete`), `EnrichContext`, `IdentityFromActor`, `TokenVerifier`, `APIKeyValidator`, `SessionAuthenticator`, `Store`, `KeyManager` (`NewKeyManager`, prefixo `mcpk_`), `RateLimiter`, helpers criptográficos (`RandomSecret`, `SHA256Hex`, `SafeEqual`, `PKCES256`, `IsCodeVerifier`, `IsCodeChallenge`) e erros (`ErrUnauthorized`, `ErrForbidden`, `ErrNotFound`, `ErrConflict`). |
| `auth/oauth` | `github.com/promovaweb/go-sdk/mcp/auth/oauth` | Servidor OAuth 2.1 completo (RFC 9728, RFC 8414, RFC 7591 DCR, RFC 7009 Revocation, PKCE S256, CIMD anti-SSRF, `private_key_jwt`, Argon2id, telas HTML em PT-BR customizáveis via `Texts`), ponte de sessão host (`Authenticator`, `ActorAuthenticator`), hooks (`SessionHooks`) e verificador externo (`ExternalVerifier`, `NewJWKSKeyFunc`). |
| `httpserver` | `github.com/promovaweb/go-sdk/mcp/httpserver` | Transporte Streamable HTTP com autenticação obrigatória (`New`, `Config`, `Handler`, `RegisterRoutes`, `MCPHandler`, `OAuthHandler`, `MCPPath`), validação estrita de `Host`/`Origin`, isolamento de `Mcp-Session-Id`, `TenantExtractor`, `Middleware` e hooks `OnSessionStart`/`OnSessionEnd`. |
| `mcptest` | `github.com/promovaweb/go-sdk/mcp/mcptest` | Harness 100% offline em memória (`NewHarness`, `WithElicitation`, `DecodeJSONResult`, `RecordingUsage`) e suíte de contratos (`AssertAllToolsAnnotated`, `AssertNoSecrets`, `AssertCatalogContract`, `AssertPreviewCoversInputSchema`, `AssertRejectsChangedPreview`, `AssertElicitationShowsFullPreview`, `RecordPreviews`, `UpdateCatalogPreviews`, `AssertPreviewsMatch`). |
| `store/memory` | `github.com/promovaweb/go-sdk/mcp/store/memory` | Implementação thread-safe em memória de `auth.Store` (`memory.New()`) para desenvolvimento e testes offline, incluindo detecção de replay de authorization code e rotação de refresh token. |
| `tooldocs` | `github.com/promovaweb/go-sdk/mcp/tooldocs` | Gerador e validador de documentação bilíngue/PT-BR de ferramentas MCP (`LoadCatalog`, `Build`, `Skeleton`, `RenderJSON`, `RenderMarkdown`, `RenderMarkdownFiles`, `WriteFiles`, `CheckFiles`, `AssertUpToDate`), com divisão automática acima de `DefaultMaxPageBytes` (~400 KB). |

Para referência aprofundada de cada subpacote, veja [`docs/modules/mcp.md`](../docs/modules/mcp.md) e [`mcp/store/sqlite/README.md`](./store/sqlite/README.md).

---

<!-- apoio:inicio -->
<!-- markdownlint-capture -->
<!-- markdownlint-disable MD013 MD033 -->

## Apoio

Este projeto é aberto e gratuito. Obrigado às empresas que apoiam o trabalho da Promovaweb e ajudam a manter este repositório.

<table>
  <tr>
    <td width="50%" align="center" valign="top">
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=go-sdk" rel="sponsored noopener"><img src="https://media.promovaweb.com/apoiadores/staycloud.png" alt="StayCloud: feche o notebook, seus agentes continuam no servidor. VPS em São Paulo, com acesso root e NVMe."></a><br><br>
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=go-sdk" rel="sponsored noopener"><strong>StayCloud</strong></a><br>
      VPS no Brasil para aplicações e agentes de código.<br>
      <sub>Link de afiliado: a Promovaweb recebe comissão pelas contratações.</sub>
    </td>
    <td width="50%" align="center" valign="top">
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=go-sdk"><img src="https://media.promovaweb.com/apoiadores/orkesio.png" alt="Orkesio: uma chamada de API, mensagem entregue no WhatsApp. API de WhatsApp com suporte humano."></a><br><br>
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=go-sdk"><strong>Orkesio</strong></a><br>
      API para integrar o seu sistema ao WhatsApp.
    </td>
  </tr>
</table>

<!-- markdownlint-restore -->
<!-- apoio:fim -->

---

## Licença

Distribuído sob a licença [MIT](../LICENSE). Copyright (c) 2027 Promovaweb.
