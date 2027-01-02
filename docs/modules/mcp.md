# Módulo `mcp` (`github.com/promovaweb/go-sdk/runtime/mcp`)

> **Voltar:** [Índice da Documentação](../README.md) · [Arquitetura](../architecture.md) · [README do Módulo](../../mcp/README.md) · [Store SQLite (`mcp/store/sqlite`)](./mcp-sqlite.md)

O módulo `github.com/promovaweb/go-sdk/runtime/mcp` (pacote raiz **`sdkmcp`**) é o framework central do Promovaweb Go SDK para construir servidores **Model Context Protocol (MCP)** seguros, modulares e testáveis 100% offline.

---

## Instalação e Isolamento de Dependências

Requer **Go 1.27+**.

```bash
go get github.com/promovaweb/go-sdk/runtime/mcp
```

### Isolamento

- `mcp/go.mod` é completamente isolado de `cli` (Cobra) e `tui` (Bubble Tea).
- O pacote raiz `sdkmcp` e os subpacotes `mcp/auth` e `mcp/accounts` não exigem servidor HTTP nem SQLite.
- A persistência em SQLite vive no módulo separado [`github.com/promovaweb/go-sdk/runtime/mcp/store/sqlite`](./mcp-sqlite.md), garantindo que servidores somente STDIO nunca baixem nem compilem SQLite.
- Dependências diretas de `mcp/go.mod`:
  - `github.com/modelcontextprotocol/go-sdk`
  - `github.com/google/jsonschema-go`
  - `github.com/golang-jwt/jwt/v5`
  - `golang.org/x/crypto`
  - `github.com/promovaweb/go-sdk/core/identity` (stdlib pura)
  - `github.com/promovaweb/go-sdk/core/tenant` (stdlib pura)

---

## Pipeline de Execução de uma Ferramenta

Toda invocação de ferramenta — via **STDIO**, **Streamable HTTP** ou **`Server.CallTool` in-process** — percorre exatamente o mesmo pipeline em `sdkmcp.Server`:

1. **Autenticação por requisição (`resolveCaller`):**
   - Em **HTTP**, a identidade vem obrigatoriamente de `RequestExtra.TokenInfo` preenchido por requisição pelo `httpserver` (nunca congelado na abertura da sessão). Requisições HTTP sem `TokenInfo` são sempre recusadas com `CodeUnauthorized`.
   - Em **in-process / testes**, aceita `auth.IdentityFromContext(ctx)` ou `identity.FromContext(ctx)` autenticado.
   - Em **STDIO local** (`RunStdio`, `RunTransport`, `ConnectStdio`), atribui identidade `Subject: "local"`, `Method: auth.MethodEnv`.
   - Enriquece o `context.Context` via `auth.EnrichContext(ctx, id)` (propagando `auth.Identity`, `identity.Actor` e `tenant.FromContext`).
2. **Decodificação estrita de argumentos:** preserva números exatos com `json.Number`, extrai e remove `confirm_token`, valida que `account` (se presente) é `string`.
3. **Permissões em duas camadas (`effectivePermissions`):** interseção de `Server.Permissions` ∩ `Module.Permissions` ∩ escopos de `auth.Identity` (para `Method != MethodEnv`). A mesma verificação filtra `tools/list` e bloqueia `tools/call` (`CodePermissionDenied`, `CodeBulkWriteDisabled`, `CodeBulkDestructiveDisabled`).
4. **Validação de `InputSchema`:** rejeita campos obrigatórios ausentes, campos desconhecidos (quando `additionalProperties` e `patternProperties` não estão declarados) e violações de tipo/restrições via `jsonschema-go` sem ecoar os valores recebidos (`CodeInvalidArguments`).
5. **Confirmação humana (quando aplicável):** dispara para `PermissionDelete`, `BulkDestructive`, `BulkWrite`, `RequireConfirmation: true`, `DestructiveHint: true` ou `ShouldConfirm(ctx, call) == true`.
   - **MCP Elicitation (clientes com suporte a form):** usa `InputRequests`/`RequestState` (SEP-2322) em clientes com protocolo `>= 2026-07-28`, ou `session.Elicit` em clientes anteriores. Revalida o hash da prévia antes de executar; divergências retornam `CodePreviewChanged`.
   - **Fallback `confirm_token`:** se o cliente não suporta Elicitation (e não bloqueado por `RequireElicitationForBulk()`), emite prévia + token `cfm_...` de uso único (TTL padrão `2m`), vinculado a `(subject, clientID, toolName, account, hash(args), hash(preview))`.
6. **Rate limit por ferramenta (`Tool.RateLimit`):** janela deslizante opcional com `MaxUnits`, `Window`, `KeyFunc` e `CostFunc` (`CodeRateLimited`).
7. **Execução com recuperação de panic:** panics em `Handler`, `Preview`, `ShouldConfirm`, `KeyFunc` ou `CostFunc` não derrubam o processo; geram `CodeInternalError` com `correlation_id` registrado de forma sanitizada em `stderr`.
8. **Limite de resposta e truncamento:** respostas acima de `MaxResponseBytes` (padrão `32 KiB`) são truncadas com aviso explícito. Em objetos com campo `"items"`, remove itens finais por busca binária, limpa `next_cursor` (para não pular registros) e adiciona `truncated: true`, `omitted_items` e `truncation_notice`.
9. **Tradução de erros e telemetria:** erros passam por `ErrorTranslator` (se configurado), mantendo `*ToolError` e traduzindo `context.DeadlineExceeded`/`Canceled` para `CodeUpstreamTimeout`. Ao final, emite um `UsageEvent` sanitizado (sem argumentos, retornos ou segredos) ao `UsageRecorder`.

---

## Exemplos Práticos Completos

### 1. Servidor STDIO com Perfis, Grupos e Grupos Isolados

```go
package main

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"os/signal"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
)

func main() {
	mod := sdkmcp.Module{
		Name:           "financeiro",
		Description:    "Consultas e operações financeiras",
		IsolatedGroups: []string{"saidas"}, // Nunca entra em WithAllGroups()
		Tools: []sdkmcp.Tool{
			{
				Name:        "listar_cobrancas",
				Description: "Lista cobranças recentes.",
				Group:       "cobrancas",
				Default:     true,
				Permission:  sdkmcp.PermissionRead,
				InputSchema: json.RawMessage(`{
					"type": "object",
					"properties": {
						"limit": {"type": "integer", "minimum": 1, "maximum": 50}
					}
				}`),
				Annotations: sdkmcp.ReadOnlyAnnotations("Listar cobranças"),
				Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
					limit, err := call.Int("limit")
					if err != nil {
						return nil, err
					}
					if limit == 0 {
						limit = 20
					}
					return sdkmcp.ListResult[map[string]any]{
						Items:   []map[string]any{{"id": "pay_001", "status": "CONFIRMED"}},
						HasMore: false,
						Total:   1,
					}, nil
				},
			},
			{
				Name:                "transferir_pix",
				Description:         "Realiza transferência Pix (grupo isolado).",
				Group:               "saidas",
				Permission:          sdkmcp.PermissionWrite,
				RequireConfirmation: true,
				InputSchema: json.RawMessage(`{
					"type": "object",
					"properties": {
						"chave": {"type": "string", "minLength": 3},
						"valor_centavos": {"type": "integer", "minimum": 1}
					},
					"required": ["chave", "valor_centavos"]
				}`),
				Annotations: sdkmcp.WriteAnnotations("Transferir Pix", false),
				Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
					chave, _ := call.RequiredString("chave")
					valor, _ := call.RequiredInt("valor_centavos")
					return sdkmcp.Preview{
						Summary: "Transferência Pix para " + sdkmcp.QuotePreviewLabel(chave),
						Details: map[string]any{"valor_centavos": valor},
					}, nil
				},
				Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
					return map[string]any{"status": "scheduled"}, nil
				},
			},
		},
	}

	srv, err := sdkmcp.New(
		sdkmcp.WithBranding(sdkmcp.Branding{
			Name:    "financeiro-mcp",
			Version: "1.0.0",
		}),
		sdkmcp.WithModule(mod),
		// Perfil padrão ativa apenas Default=true (financeiro_listar_cobrancas).
		// Para ligar o grupo isolado: sdkmcp.WithGroups("saidas"), sdkmcp.WithIncludeDefault(), sdkmcp.AllowWrite()
	)
	if err != nil {
		log.Fatal(err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	log.Fatal(srv.RunStdio(ctx))
}
```

### 2. Streamable HTTP + OAuth 2.1 (Modos 1, 2 e 3)

#### Modo 1 (OAuth embutido com login/consentimento) e Modo 2 (sessão do app host)

```go
store, err := sqlite.Open("/var/lib/app/mcp.db")
if err != nil {
	log.Fatal(err)
}
defer func() { _ = store.Close() }()

// Modo 1: garante usuário inicial (ou oauth.BootstrapUserFromEnv(ctx, store, "MCP_USER", "MCP_PASS"))
_, _, err = oauth.EnsureUser(ctx, store, "admin", "senha-segura-123")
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
	Texts:             oauth.DefaultTexts(),
	// Modo 2 (descomente para delegar login ao identity.Actor do app host):
	// Authenticator: oauth.ActorAuthenticator("/login"),
	SessionHooks: &oauth.SessionHooks{
		OnGrantIssued:  func(ctx context.Context, g auth.GrantRecord) { log.Printf("grant emitido: %s", g.ID) },
		OnGrantRevoked: func(ctx context.Context, id string) { log.Printf("grant revogado: %s", id) },
	},
})
if err != nil {
	log.Fatal(err)
}

keyMgr := auth.NewKeyManager(store)
h, err := httpserver.New(srv, httpserver.Config{
	PublicURL:       "https://mcp.exemplo.com",
	MCPPath:         "/mcp",
	OAuthServer:     oauthSrv,
	EnableAPIKeys:   true,
	APIKeyValidator: keyMgr,
	TenantExtractor: tenant.HeaderExtractor("X-Tenant-ID"),
	RequireTenant:   false,
	OnSessionStart: func(ctx context.Context, sid string, id auth.Identity) {
		log.Printf("sessão %s aberta por %s", sid, id.Subject)
	},
	OnSessionEnd: func(ctx context.Context, sid string) {
		log.Printf("sessão %s encerrada", sid)
	},
})
if err != nil {
	log.Fatal(err)
}

mux := http.NewServeMux()
h.RegisterRoutes(mux)
```

#### Modo 3 (Provedor OAuth/OIDC Externo via JWKS)

```go
keyFunc, err := oauth.NewJWKSKeyFunc(oauth.JWKSConfig{
	URL:      "https://idp.exemplo.com/.well-known/jwks.json",
	CacheTTL: time.Hour,
})
if err != nil {
	log.Fatal(err)
}

verifier, err := oauth.NewExternalVerifier(oauth.ExternalConfig{
	Issuer:      "https://idp.exemplo.com",
	Audience:    "https://mcp.exemplo.com/mcp",
	AllowedAlgs: []string{"RS256", "ES256", "EdDSA"},
	KeyFunc:     keyFunc,
	ScopeMapper: func(raw []string) []string {
		// Mapeie escopos do provedor externo para auth.Scope*
		return []string{auth.ScopeRead}
	},
})
if err != nil {
	log.Fatal(err)
}

h, err := httpserver.New(srv, httpserver.Config{
	PublicURL:        "https://mcp.exemplo.com",
	MCPPath:          "/mcp",
	ExternalVerifier: verifier,
	ExternalIssuer:   "https://idp.exemplo.com",
})
```

### 3. Resources, ResourceTemplates, Prompts e Completion

```go
srv, err := sdkmcp.New(
	sdkmcp.WithModule(mod),
	sdkmcp.WithResource(sdkmcp.Resource{
		URI:      "config://status",
		Name:     "status",
		MIMEType: "application/json",
		Handler: func(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
			return &mcp.ReadResourceResult{
				Contents: []*mcp.ResourceContents{{
					URI:      req.Params.URI,
					MIMEType: "application/json",
					Text:     `{"ok":true}`,
				}},
			}, nil
		},
	}),
	sdkmcp.WithResourceTemplate(sdkmcp.ResourceTemplate{
		URITemplate: "clientes://{id}",
		Name:        "cliente-por-id",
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
		Name:        "auditoria-conta",
		Description: "Checklist de auditoria de uma conta.",
		Arguments: []sdkmcp.PromptArgument{
			{Name: "account", Description: "Alias da conta", Required: true},
		},
		Handler: func(ctx context.Context, req *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
			acc := req.Params.Arguments["account"]
			return &mcp.GetPromptResult{
				Messages: []*mcp.PromptMessage{{
					Role:    "user",
					Content: &mcp.TextContent{Text: "Audite a conta " + acc},
				}},
			}, nil
		},
	}),
	sdkmcp.WithCompletionHandler(func(ctx context.Context, req *mcp.CompleteRequest) (*mcp.CompleteResult, error) {
		return &mcp.CompleteResult{
			Completion: mcp.CompletionResultDetails{Values: []string{"principal", "sandbox"}},
		}, nil
	}),
)
```

### 4. `Catalog()` e `CallTool` In-Process

```go
// Introspecção completa em ordem determinística:
cat := srv.Catalog()
// cat.Server, cat.Tools, cat.Resources, cat.ResourceTemplates, cat.Prompts, cat.HasCompletion

// Execução in-process (sem STDIO/HTTP, com todo o pipeline de segurança):
ctx := auth.ContextWithIdentity(context.Background(), auth.Identity{
	Subject:  "usr_1",
	TenantID: "tenant_a",
	ClientID: "backend-api",
	Method:   auth.MethodOAuth,
	Scopes:   []string{auth.ScopeRead, auth.ScopeWrite},
})
res, err := srv.CallTool(ctx, "financeiro_listar_cobrancas", map[string]any{"limit": 5})
```

### 5. Prévia Segura com Helpers de Sanitização e `CompareValue`

```go
Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
	subject, _ := call.RequiredString("subject")
	body, _ := call.RequiredString("body")
	cpf, _ := call.String("cpf")

	changes, _ := sdkmcp.FormatPreviewChanges([]sdkmcp.PreviewChange{
		{Field: "Assunto", Before: "Antigo", After: subject},
	})
	summary := strings.Join([]string{
		sdkmcp.FormatPreviewField("CPF", sdkmcp.FormatDocument(cpf, true)),
		strings.Join(changes, "\n"),
		sdkmcp.FormatPreviewBody("CORPO", body),
	}, "\n")

	return sdkmcp.Preview{
		Summary: summary,
		Details: map[string]any{"subject": subject},
		// Deixe CompareValue vazio para hashear Summary + Details inteiros.
	}, nil
}
```

---

## Referência Completa do Pacote Raiz (`sdkmcp`)

### `Server` e Opções

- `New(opts ...Option) (*Server, error)`
- Métodos de `*Server`: `RunStdio`, `RunTransport`, `ConnectStdio`, `CallTool`, `Catalog`, `AddResource`, `AddResourceTemplate`, `AddPrompt`, `MCPServer`, `Branding`, `Permissions`, `RegisteredTools`.
- `Option`: `WithBranding`, `WithPermissions`, `AllowWrite`, `AllowBulkWrite`, `AllowDelete`, `AllowBulkDestructive`, `RequireElicitationForBulk`, `WithModule`, `WithGroups`, `WithAllGroups`, `WithTools`, `WithIncludeDefault`, `WithPrefixPolicy`, `WithMaxResponseBytes`, `WithConfirmTTL`, `WithMaxPendingConfirms`, `WithUsageRecorder`, `WithErrorTranslator`, `WithStderr`, `WithClock`, `WithResource`, `WithResourceTemplate`, `WithPrompt`, `WithCompletionHandler`.

### Estruturas de Módulo, Ferramenta e Permissões

- `PrefixPolicy`: `PrefixAlways`, `PrefixMultiOnly`.
- `Branding`: `Name`, `Version`, `Instructions`, `PrimaryHex`, `LogoURL`, `SupportText`, `TermsURL`, `PrivacyURL`.
- `Module`: `Name`, `Description`, `Tools`, `Groups`, `AllGroups`, `IsolatedGroups`, `EnabledTools`, `IncludeDefault`, `Permissions`, `Accounts`, `Resources`, `ResourceTemplates`, `Prompts`.
- `Tool`: `Name`, `Description`, `Group`, `Default`, `Permission`, `BulkDestructive`, `BulkWrite`, `RequireConfirmation`, `ShouldConfirm`, `RateLimit`, `Preview`, `InputSchema`, `OutputSchema`, `Annotations`, `Handler`.
- `ToolRateLimit`: `MaxUnits`, `Window`, `KeyFunc`, `CostFunc`.
- `ToolCall`: `Tool`, `Module`, `Account`, `Identity`, `Actor`, `TenantID`, `RawArguments`, `Arguments` + métodos `Decode`, `String`, `RequiredString`, `StringPtr`, `Int`, `RequiredInt`, `IntPtr`, `Bool`, `RequiredBool`, `BoolPtr`, `StringSlice`, `Date`, `RequiredDate`, `DatePtr`, `RejectUnusedArgs`.
- `Permission`: `PermissionRead` (`"read"`), `PermissionWrite` (`"write"`), `PermissionDelete` (`"delete"`).
- `Permissions`: `Read`, `Write`, `BulkWrite`, `Delete`, `BulkDestructive` + `DefaultPermissions()`, `Allows`, `AllowsTool`, `Intersect`.
- Helpers de anotações: `BoolPtr`, `ReadOnlyAnnotations`, `WriteAnnotations`, `DestructiveAnnotations`.
- `AccountLister` / `AccountListerFunc`.

### Recursos, Prompts, Catálogo e Respostas

- `Resource`, `ResourceHandler`, `ResourceTemplate`, `Prompt`, `PromptArgument`, `PromptHandler`, `CompletionHandler`.
- `Catalog`, `ToolDescriptor`, `ResourceDescriptor`, `ResourceTemplateDescriptor`, `PromptDescriptor`.
- `ListResult[T any]` (`Items`, `HasMore`, `NextCursor`, `Total`).

### Prévia, Sanitização, Upstream e URLs

- `Preview` (`Summary`, `Details`, `CompareValue`), `PreviewFunc`, `PreviewChange`.
- `UntrustedText` e `Untrusted(source, value string) UntrustedText`.
- `SanitizePreviewLine(s string, maxRunes int) string`, `QuotePreviewLabel(s string) string`, `FormatPreviewSlice(items []string, maxItemRunes int) string`, `FormatPreviewField(label, value string) string`, `FormatPreviewBody(label, body string) string`, `FormatPreviewChanges(changes []PreviewChange) (changed, unchanged []string)`.
- `DigitsOnly(s string) string`, `MaskDocument(raw string) string`, `FormatDocument(raw string, mask bool) string`.
- `IsUncertainOutcome(err error, statusCode int) bool`, `UncertainOutcomeError(err error, statusCode int, checkHint string) error`.
- `MaskSensitiveText(s string) string`, `UpstreamRejectionDetail(items []string, maxRunes int) string`, `UpstreamRejectionError(statusCode int, baseMessage, hint string, details ...string) *ToolError`.
- `IsPublicHost(hostname string) bool`, `ValidatePublicHTTPSURL(fieldName, raw string) (string, error)`, `SanitizeURLForOutput(raw string) string`, `SanitizeIntegrationURL(raw string) (display string, redacted bool)`.

### Telemetria e Erros (`*ToolError`)

- `Outcome`: `OutcomeOK`, `OutcomeDenied`, `OutcomeError`, `OutcomePreview`.
- `UsageEvent`, `UsageRecorder`, `UsageRecorderFunc`, `SlogUsageRecorder(*slog.Logger)`, `ContextWithTransport(ctx, transport)`.
- `ToolError` (`Code`, `Message`, `Hint`, `Retryable`, `CorrelationID`), `NewToolError(code, message, hint)`, `ErrorTranslator`.
- Códigos exportados: `CodeUnauthorized`, `CodePermissionDenied`, `CodeBulkDestructiveDisabled`, `CodeBulkWriteDisabled`, `CodeElicitationRequired`, `CodeConfirmationDeclined`, `CodeConfirmationCancelled`, `CodeConfirmationFailed`, `CodeInvalidConfirmToken`, `CodePreviewChanged`, `CodePreviewTooLarge`, `CodeInvalidArguments`, `CodeAccountNotConfigured`, `CodeAccountRequired`, `CodeAccountNotFound`, `CodeInvalidURL`, `CodeNotFound`, `CodeRateLimited`, `CodeUpstreamUnauthorized`, `CodeUpstreamForbidden`, `CodeUpstreamRejected`, `CodeUncertainOutcome`, `CodeUpstreamTimeout`, `CodeUpstreamError`, `CodeInternalError`.

---

## Referência dos Subpacotes

### `mcp/accounts` (`github.com/promovaweb/go-sdk/runtime/mcp/accounts`)

Registro genérico multiconta em memória, estritamente isolado por `Identity.Subject`:

- `NewRegistry[Cfg, Client](builder Builder[Cfg, Client], opts ...Option) *Registry[Cfg, Client]`
- Opções: `WithServiceName(name)`, `WithListToolName(name)`, `WithAllowedEnvironments(envs...)`.
- Tipos: `Entry[Cfg]` (`Alias`, `Label`, `Environment`, `Config`), `Resolved[Client]` (`Alias`, `Label`, `Environment`, `Client`), `Summary` (`Alias`, `Label`, `Environment`), `Builder[Cfg, Client]`.
- Métodos de `*Registry`:
  - `Register(subject string, entry Entry[Cfg]) error`
  - `Remove(subject, alias string) bool`
  - `HasEnvironment(env string) bool`
  - `List(subject string) []Summary`
  - `ListAccounts(ctx context.Context, subject string) ([]string, error)` (implementa `sdkmcp.AccountLister`)
  - `Resolve(subject, alias string) (Resolved[Client], error)` — retorna `*sdkmcp.ToolError` com `CodeAccountNotConfigured`, `CodeAccountRequired` ou `CodeAccountNotFound` sem nunca cruzar limites de usuário.

### `mcp/auth` (`github.com/promovaweb/go-sdk/runtime/mcp/auth`)

Contratos de identidade, escopos, chaves de API, rate limiter e persistência (sem deps de HTTP/SQLite):

- `Method`: `MethodEnv` (`"env"`), `MethodOAuth` (`"oauth"`), `MethodAPIKey` (`"api_key"`).
- Escopos: `ScopeRead` (`"read"`), `ScopeWrite` (`"write"`), `ScopeBulkWrite` (`"bulk_write"`), `ScopeDelete` (`"delete"`), `ScopeBulkDelete` (`"bulk_delete"`).
- Erros sentinela: `ErrUnauthorized`, `ErrForbidden`, `ErrNotFound`, `ErrConflict`.
- `Identity` (`Subject`, `TenantID`, `ClientID`, `Method`, `Scopes`, `ExpiresAt`) + `Actor()`, `HasScope(scope)`, `Expired(now)`.
- Ponte com `identity`/`tenant`: `IdentityFromActor(actor)`, `EnrichContext(ctx, id)`, `ContextWithIdentity(ctx, id)`, `IdentityFromContext(ctx)`.
- Interfaces: `TokenVerifier`, `APIKeyValidator`, `SessionAuthenticator`, `Store`.
- Registros de persistência: `UserRecord`, `BrowserSessionRecord`, `ClientRecord`, `CodeRecord`, `GrantRecord`, `RotateParams`, `APIKeyRecord`, `AccountRecord`.
- API Keys: `APIKeyPrefix` (`"mcpk_"`), `NewKeyManager(store) *KeyManager` (`WithClock`, `Create`, `ValidateAPIKey`, `Revoke`, `List`).
- Rate limiting: `DefaultMaxRateLimiterEntries` (`10000`), `NewRateLimiter(limit, window) *RateLimiter` (`Hit`, `Reset`).
- Criptografia/PKCE: `RandomSecret`, `SHA256Hex`, `SafeEqual`, `PKCES256`, `IsCodeVerifier`, `IsCodeChallenge`.

### `mcp/auth/oauth` (`github.com/promovaweb/go-sdk/runtime/mcp/auth/oauth`)

Servidor OAuth 2.1 completo (RFC 9728, RFC 8414, RFC 7591, RFC 7009, PKCE S256, CIMD, `private_key_jwt`, Argon2id) e verificador externo:

- Servidor embutido: `NewServer(cfg Config) (*Server, error)`, `ValidatePublicURL(raw string)`.
  - Métodos de `*Server`: `RegisterPreregisteredClient`, `ResourceURL`, `ResourceMetadataURL`, `WWWAuthenticateHeader`, `VerifyToken`, `ProtectedResourceMetadata`, `Handler`, `ServeHTTP`.
  - Integração host (Modo 2): `Authenticator`, `AuthenticatorFunc`, `ActorAuthenticator(loginRedirectURL)`, `SessionHooks`.
  - UI em PT-BR: `Texts`, `DefaultTexts()`.
- Gestão de senhas e usuários (Argon2id 64 MiB, t=3, p=4): `HashPassword`, `VerifyPassword`, `CreateUser`, `ChangePassword` (revoga sessões e grants), `DisableUser` (revoga sessões, grants e API keys), `EnsureUser`, `BootstrapUserFromEnv`.
- Redirect URIs: `ValidRedirectURI`, `MatchRedirectURI` (suporta portas efêmeras em loopback conforme RFC 8252 §7.3).
- CIMD (Client ID Metadata Documents, anti-SSRF): `CIMDMaxBytes`, `CIMDJWKSMaxBytes`, `CIMDTimeout`, `CIMDClient`, `CIMDError`, `IsInternalHost`, `IsCIMDClientID`, `ParseCIMDDocument`, `CIMDResponse`, `CIMDFetch`, `CIMDLookup`, `NewCIMDResolver() *CIMDResolver` (`Resolve`, `FetchJWKS`).
- Modo 3 (provedor externo): `ExternalConfig`, `ScopeMapper`, `NewExternalVerifier(cfg) (*ExternalVerifier, error)` (`VerifyToken`), `JWKSConfig`, `NewJWKSKeyFunc(cfg) (jwt.Keyfunc, error)`.

### `mcp/httpserver` (`github.com/promovaweb/go-sdk/runtime/mcp/httpserver`)

Transporte Streamable HTTP com autenticação obrigatória:

- `New(srv *sdkmcp.Server, cfg Config) (*Handler, error)`.
- `Config`: `PublicURL`, `MCPPath` (padrão `"/mcp"`), `OAuthServer`, `ExternalVerifier`, `ExternalIssuer`, `EnableAPIKeys`, `APIKeyValidator`, `AllowedOrigins`, `SessionTimeout` (padrão `30m`), `MaxSessions` (padrão `4096`), `Stateless`, `JSONResponse`, `TenantExtractor`, `RequireTenant`, `Middleware`, `OnSessionStart`, `OnSessionEnd`, `Now`.
- Métodos de `*Handler`: `ServeHTTP`, `RegisterRoutes(*http.ServeMux)`, `MCPHandler()`, `OAuthHandler()`, `MCPPath()`.
- Rotas registradas por `RegisterRoutes`:
  - `/.well-known/oauth-protected-resource`, `/.well-known/oauth-protected-resource<MCPPath>`, `<MCPPath>/.well-known/oauth-protected-resource`
  - (Quando `OAuthServer != nil`): `/.well-known/oauth-authorization-server`, `/.well-known/openid-configuration`, `/oauth/register`, `/oauth/authorize`, `/oauth/login`, `/oauth/consent`, `/oauth/token`, `/oauth/revoke`
  - `<MCPPath>` (Streamable HTTP protegido).

### `mcp/store/memory` (`github.com/promovaweb/go-sdk/runtime/mcp/store/memory`)

- `memory.New() *Store` — implementação concorrente em memória de `auth.Store` com suporte completo a replay de authorization code e detecção de reuso de refresh token. Ideal para desenvolvimento local e testes offline.

### `mcp/mcptest` (`github.com/promovaweb/go-sdk/runtime/mcp/mcptest`)

Ferramentas de teste 100% offline sobre `mcp.NewInMemoryTransports`:

- Harness: `NewHarness(ctx, srv, opts...) (*Harness, error)`, `WithClientInfo`, `WithElicitation`, `ElicitationHandler`, `ClientSession`, `ListTools`, `CallTool`, `Close`, `DecodeJSONResult`, `RecordingUsage`.
- Asserções de contrato:
  - `AssertAllToolsAnnotated(t, tools)`
  - `AssertNoSecrets(t, output, secrets...)`
  - `AssertCatalogContract(ctx, t, h, cfg CatalogConfig)` (`CatalogEntry`, `RouteProbe`, `RecordedRequest`, `RequestRecorder`)
  - `AssertPreviewCoversInputSchema(ctx, t, mod, cfg PreviewCoverageConfig)` (`PreviewVariant`)
  - `AssertRejectsChangedPreview(ctx, t, srv, cfg ChangedPreviewConfig)`
  - `AssertElicitationShowsFullPreview(ctx, t, srv, cfg FullElicitationConfig)`
  - `RecordPreviews`, `UpdateCatalogPreviews`, `AssertPreviewsMatch` (`PreviewSample`).

### `mcp/tooldocs` (`github.com/promovaweb/go-sdk/runtime/mcp/tooldocs`)

Geração e validação determinística de documentação de ferramentas MCP em português (`tools.pt.json` → `tools.md` + `tools.json`):

- Constantes: `SchemaVersion` (`"1.0.0"`), `DefaultMaxPageBytes` (`409600`).
- Funções: `LoadCatalog`, `Build`, `Skeleton`, `RenderJSON`, `RenderMarkdown`, `RenderMarkdownFiles`, `WriteFiles`, `CheckFiles`, `AssertUpToDate`.
- Tipos: `Config`, `Catalog`, `GroupDoc`, `ToolDoc`, `ParamDoc`, `FieldDoc`, `ReturnDoc`, `ErrorDoc`, `Document`, `GroupSpec`, `ToolSpec`, `ParamSpec`, `EnumValueSpec`, `ConfirmationSpec`.
