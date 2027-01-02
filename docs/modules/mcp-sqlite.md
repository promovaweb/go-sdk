# Módulo `mcp/store/sqlite` (`github.com/promovaweb/go-sdk/runtime/mcp/store/sqlite`)

> **Voltar:** [Índice da Documentação](../README.md) · [Arquitetura](../architecture.md) · [Módulo `mcp`](./mcp.md) · [README do Módulo](../../mcp/store/sqlite/README.md)

O módulo `github.com/promovaweb/go-sdk/runtime/mcp/store/sqlite` (pacote **`sqlite`**) fornece uma implementação persistente, transacional e **100% em Go puro (sem CGO)** da interface `auth.Store` definida em `github.com/promovaweb/go-sdk/runtime/mcp/auth`.

---

## Instalação e Isolamento de Dependências

Requer **Go 1.27+**.

```bash
go get github.com/promovaweb/go-sdk/runtime/mcp/store/sqlite
```

### Por que vive em um módulo próprio?

- O módulo `github.com/promovaweb/go-sdk/runtime/mcp` não importa `modernc.org/sqlite`, mantendo binários STDIO mínimos e rápidos de compilar.
- `mcp/store/sqlite/go.mod` depende apenas de `github.com/promovaweb/go-sdk/runtime/mcp` e `modernc.org/sqlite` — sem Bubble Tea (`tui`), sem Cobra (`cli`) e sem CGO.
- Permite alternar de `memory.New()` (testes/dev) para `sqlite.Open(path)` (produção) trocando uma única linha de código, pois ambos implementam `auth.Store`.

---

## Exemplo Prático Completo

```go
package main

import (
	"context"
	"log"
	"net/http"
	"time"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth/oauth"
	"github.com/promovaweb/go-sdk/runtime/mcp/httpserver"
	"github.com/promovaweb/go-sdk/runtime/mcp/store/sqlite"
)

func main() {
	ctx := context.Background()

	// Abre (ou cria) o arquivo SQLite e executa a migração inicial automaticamente.
	store, err := sqlite.Open("/var/lib/mcp-server/state.db")
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = store.Close() }()

	// Bootstrap de usuário inicial por variáveis de ambiente (não sobrescreve se já houver usuários).
	if _, err := oauth.BootstrapUserFromEnv(ctx, store, "MCP_ADMIN_USER", "MCP_ADMIN_PASS"); err != nil {
		log.Fatal(err)
	}

	srv, err := sdkmcp.New(
		sdkmcp.WithBranding(sdkmcp.Branding{
			Name:    "meu-servidor-mcp",
			Version: "1.0.0",
		}),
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
	})
	if err != nil {
		log.Fatal(err)
	}

	keyMgr := auth.NewKeyManager(store)

	handler, err := httpserver.New(srv, httpserver.Config{
		PublicURL:       "https://mcp.exemplo.com",
		MCPPath:         "/mcp",
		OAuthServer:     oauthSrv,
		EnableAPIKeys:   true,
		APIKeyValidator: keyMgr,
		SessionTimeout:  30 * time.Minute,
	})
	if err != nil {
		log.Fatal(err)
	}

	log.Fatal(http.ListenAndServe(":8080", handler))
}
```

### Uso em testes automatizados

Passe `":memory:"` para criar um banco SQLite efêmero em memória com o mesmo comportamento transacional de produção:

```go
store, err := sqlite.Open(":memory:")
if err != nil {
	t.Fatal(err)
}
t.Cleanup(func() { _ = store.Close() })
```

---

## Configuração Interna e Schema SQL

`sqlite.Open(path)` executa os seguintes passos na abertura:

1. Rejeita `path` vazio ou apenas espaços (`sqlite: database path must not be empty`).
2. Abre a conexão com driver `"sqlite"` (`modernc.org/sqlite`) e aplica `db.SetMaxOpenConns(1)` para serializar escritas sem contenção de lock.
3. Configura `PRAGMA busy_timeout = 5000; PRAGMA foreign_keys = ON;`.
4. Cria tabelas e índices de forma idempotente (`CREATE TABLE IF NOT EXISTS`):

| Tabela | Chave Primária | Conteúdo armazenado |
| --- | --- | --- |
| `users` | `username` (`subject` `UNIQUE`) | Usuários locais, `password_hash` Argon2id, flag `disabled`, `created_at` (Unix UTC). |
| `browser_sessions` | `token_hash` | Sessões de login do fluxo OAuth embutido (nunca o token em claro). |
| `oauth_clients` | `client_id` | Clientes estáticos e dinâmicos (`dynamic`), `secret_hash`, `redirect_uris` (JSON), `token_endpoint_auth_method`, `last_used_at`, `created_at`. |
| `oauth_codes` | `code_hash` | Códigos de autorização de uso único, PKCE `code_challenge`, `resource`, `scopes` (JSON), `expires_at`, flags `used` e `replayed`. |
| `oauth_grants` | `id` | Grants ativos/revogados com índices em `access_token_hash`, `refresh_token_hash` e `auth_code_hash`, além de `max_expires_at` e `revoked_at`. |
| `oauth_used_refresh_tokens` | `refresh_token_hash` | Histórico de refresh tokens já rotacionados, mapeados para `grant_id` para detecção de reuso. |
| `api_keys` | `id` (`key_hash` `UNIQUE`) | Metadados, `key_hash` SHA-256, `scopes` (JSON), `created_at`, `expires_at`, `last_used_at`, `revoked_at`. |
| `accounts` | `(subject, module, alias)` | Credenciais externas cifradas (`encrypted_payload` BLOB) e `updated_at`. |

---

## Garantias Transacionais de Segurança

- **Detecção de replay de authorization code (`ConsumeAuthCode` + `SaveGrant`):**
  - `ConsumeAuthCode` abre uma transação SQLite. Se `used != 0`, marca `replayed = 1` em `oauth_codes`, revoga todos os grants em `oauth_grants` com o mesmo `auth_code_hash`, confirma a transação e retorna `auth.ErrUnauthorized`.
  - `SaveGrant` verifica `replayed` dentro de sua própria transação antes de inserir o grant, retornando `auth.ErrForbidden` se o código tiver sido replayed concorrentemente.
- **Rotação atômica e detecção de reuso de refresh token (`RotateGrant`):**
  - Em uma única transação SQLite, verifica se `params.OldRefreshHash` já existe em `oauth_used_refresh_tokens`. Em caso positivo, revoga imediatamente o grant associado e retorna `(auth.GrantRecord{}, true, auth.ErrUnauthorized)`.
  - Valida revogação, `RefreshExpiresAt`, `MaxExpiresAt`, `ClientID`, `Resource` e impedimento de expansão de escopos (`auth.ErrForbidden`).
  - Limita o novo `RefreshExpiresAt` ao teto `MaxExpiresAt`, registra o hash antigo em `oauth_used_refresh_tokens` e atualiza o grant atomicamente.

---

## Referência Completa da API (`sqlite`)

### Tipo e Ciclo de Vida

```go
type Store struct { /* unexported */ }

func Open(path string) (*Store, error)
func (s *Store) Close() error
```

### Métodos da Interface `auth.Store`

#### Usuários locais
- `GetUser(ctx context.Context, username string) (auth.UserRecord, error)`
- `SaveUser(ctx context.Context, user auth.UserRecord) error`
- `UpdateUserPassword(ctx context.Context, username, passwordHash string) error`
- `SetUserDisabled(ctx context.Context, username string, disabled bool) error`
- `CountUsers(ctx context.Context) (int, error)`

#### Sessões de navegador
- `SaveSession(ctx context.Context, session auth.BrowserSessionRecord) error`
- `GetSessionByHash(ctx context.Context, tokenHash string) (auth.BrowserSessionRecord, error)`
- `DeleteSession(ctx context.Context, tokenHash string) error`
- `RevokeUserSessions(ctx context.Context, subject string) error`

#### Clientes OAuth 2.1
- `GetClient(ctx context.Context, clientID string) (auth.ClientRecord, error)`
- `SaveClient(ctx context.Context, client auth.ClientRecord) error`
- `TouchClientLastUsed(ctx context.Context, clientID string, usedAt time.Time) error`
- `CountDynamicClients(ctx context.Context) (int, error)`
- `PruneUnusedDynamicClients(ctx context.Context, cutoff time.Time) error`

#### Códigos e Grants OAuth 2.1
- `SaveAuthCode(ctx context.Context, code auth.CodeRecord) error`
- `ConsumeAuthCode(ctx context.Context, codeHash string, now time.Time) (auth.CodeRecord, error)`
- `GetGrantByAccessHash(ctx context.Context, tokenHash string) (auth.GrantRecord, error)`
- `GetGrantByRefreshHash(ctx context.Context, tokenHash string) (auth.GrantRecord, error)`
- `SaveGrant(ctx context.Context, grant auth.GrantRecord) error`
- `RotateGrant(ctx context.Context, p auth.RotateParams) (auth.GrantRecord, bool, error)`
- `RevokeGrant(ctx context.Context, grantID string, revokedAt time.Time) error`
- `RevokeUserGrants(ctx context.Context, subject string, revokedAt time.Time) error`

#### Chaves de API (`api_keys`)
- `SaveAPIKey(ctx context.Context, key auth.APIKeyRecord) error`
- `GetAPIKeyByHash(ctx context.Context, keyHash string) (auth.APIKeyRecord, error)`
- `TouchAPIKeyLastUsed(ctx context.Context, keyID string, usedAt time.Time) error`
- `RevokeAPIKey(ctx context.Context, keyID string, revokedAt time.Time) error`
- `ListAPIKeys(ctx context.Context, subject string) ([]auth.APIKeyRecord, error)`

#### Contas externas cifradas (`accounts`)
- `SaveAccount(ctx context.Context, account auth.AccountRecord) error`
- `ListAccounts(ctx context.Context, subject, module string) ([]string, error)`

### Erros Retornados

| Erro | Quando ocorre |
| --- | --- |
| `auth.ErrNotFound` | Consulta sem linhas (`sql.ErrNoRows`) ou `UPDATE` com 0 linhas afetadas (`GetUser`, `UpdateUserPassword`, `SetUserDisabled`, `GetSessionByHash`, `GetClient`, `TouchClientLastUsed`, `ConsumeAuthCode`, `GetGrantByAccessHash`, `GetGrantByRefreshHash`, `RotateGrant`, `RevokeGrant`, `GetAPIKeyByHash`, `TouchAPIKeyLastUsed`, `RevokeAPIKey`). |
| `auth.ErrConflict` | Violação de restrição `UNIQUE` em `SaveUser` (username ou subject duplicado). |
| `auth.ErrUnauthorized` | Código expirado ou replayed em `ConsumeAuthCode`; refresh token expirado, revogado, reutilizado ou com `ClientID`/`Resource` divergente em `RotateGrant`. |
| `auth.ErrForbidden` | `SaveGrant` para código já marcado como `replayed`; tentativa de expandir escopos além do grant original em `RotateGrant`. |
