# `runtime/mcp` — Servidores MCP Seguros e Modulares

Framework central do SDK (pacote raiz **`sdkmcp`**) para construir servidores **Model Context Protocol (MCP)** com transportes STDIO e Streamable HTTP + OAuth 2.1, permissões em duas camadas, confirmação vinculada à prévia e testes 100% offline.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/runtime/mcp
go get github.com/promovaweb/go-sdk/runtime/mcp/store/sqlite
```

Import path: `github.com/promovaweb/go-sdk/runtime/mcp` (SQLite opcional em `runtime/mcp/store/sqlite`, sem CGO).

## Quando Usar e Integrações

- **Servidores MCP STDIO ou HTTP**: expor ferramentas, resources, prompts e completions para agentes.
- **Multi-conta e segurança**: isolar contas por usuário (`mcp/accounts`), propagar `identity.Actor` e `tenant.FromContext`.
- **Integrações recomendadas**:
  - `core/identity` e `core/tenant`: autenticação por requisição e escopo multi-tenant.
  - `runtime/server`: montar handlers Streamable HTTP e OAuth 2.1.
  - `runtime/mcp/mcptest`: suíte de testes offline com gravação de prévias (`RecordPreviews`).

## Exemplo Completo de Uso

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
		IsolatedGroups: []string{"saidas"},
		Tools: []sdkmcp.Tool{
			{
				Name:        "listar_cobrancas",
				Description: "Lista cobranças recentes.",
				Group:       "cobrancas",
				Default:     true,
				Permission:  sdkmcp.PermissionRead,
				InputSchema: json.RawMessage(`{
					"type": "object",
					"properties": {"limit": {"type": "integer", "minimum": 1, "maximum": 50}}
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
						Items: []map[string]any{{"id": "pay_001"}},
						Total: 1,
					}, nil
				},
			},
		},
	}

	srv, err := sdkmcp.New(
		sdkmcp.WithBranding(sdkmcp.Branding{Name: "financeiro-mcp", Version: "1.0.0"}),
		sdkmcp.WithModule(mod),
	)
	if err != nil {
		log.Fatal(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	log.Fatal(srv.RunStdio(ctx))
}
```

## Principais Tipos, Opções e Pipeline

### Construção e Permissões

- `sdkmcp.New(opts...)`: `WithBranding`, `WithModule`, `WithGroups`, `WithIncludeDefault`, `WithAllGroups`, `AllowWrite`, `AllowDelete`, `AllowBulkWrite`, `RequireElicitationForBulk`.
- `Module`: `Name`, `Description`, `Permissions`, `IsolatedGroups` (nunca entra em `WithAllGroups()`), `Tools`.
- `Tool`: `Name`, `Description`, `Group`, `Default`, `Permission` (`PermissionRead`, `PermissionWrite`, `PermissionDelete`), `BulkWrite`, `RequireConfirmation`, `InputSchema`, `Annotations`, `Preview`, `ShouldConfirm`, `RateLimit`, `Handler`.
- `ToolCall`: leitores tipados (`RequiredString`, `StringPtr`, `Int`, `RequiredInt`, `Date`, `RejectUnusedArgs`).
- Execução: `RunStdio(ctx)`, `RunTransport(ctx, t)`, `ConnectStdio(ctx, cmd)`, `Catalog()`, `CallTool(ctx, ...)`.

### Pipeline de Segurança

1. **Identidade por requisição**: HTTP exige `TokenInfo` (sem isso retorna `CodeUnauthorized`); STDIO usa `auth.MethodEnv`.
2. **Permissões**: interseção `Server.Permissions` ∩ `Module.Permissions` ∩ escopos de `auth.Identity`.
3. **Validação**: `InputSchema` estrito via `jsonschema-go` (`CodeInvalidArguments`).
4. **Confirmação**: Elicitation ou `confirm_token` (`cfm_...`, TTL `2m`) vinculado ao hash da prévia (`CodePreviewChanged`).
5. **Resiliência e limites**: rate limit (`CodeRateLimited`), recovery de panic (`CodeInternalError`) e truncamento acima de `32 KiB`.

## Persistência SQLite

- Efêmero/testes: `mcp/store/memory`.
- Local sem CGO: `sqlite.Open("/var/lib/app/mcp.db")` em `runtime/mcp/store/sqlite`.

## Verificação Offline

```bash
cd runtime/mcp && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

## Referências

- README: https://github.com/promovaweb/go-sdk/blob/main/runtime/mcp/README.md
- Guia completo: https://github.com/promovaweb/go-sdk/blob/main/docs/modules/mcp.md
