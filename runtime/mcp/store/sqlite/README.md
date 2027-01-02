# `mcp/store/sqlite` (`sqlite`) — Persistência SQLite para `auth.Store`

[![Go 1.27+](https://img.shields.io/badge/Go-1.27+-00ADD8?style=flat-square&logo=go&logoColor=white)](https://go.dev/)
[![Licença MIT](https://img.shields.io/badge/Licença-MIT-14E0C8?style=flat-square)](../../../LICENSE)

Implementação em **Go puro (sem CGO)** do contrato [`auth.Store`](../../auth/auth.go) usando `modernc.org/sqlite`, publicada em um **módulo Go independente** (`github.com/promovaweb/go-sdk/runtime/mcp/store/sqlite`, pacote `sqlite`).

---

## Por que é um Módulo Separado?

Servidores MCP que rodam apenas sobre **STDIO** não precisam baixar, compilar nem embarcar um banco de dados SQLite. Ao manter `mcp/store/sqlite` com `go.mod` próprio:

- Usuários de `github.com/promovaweb/go-sdk/runtime/mcp` em STDIO mantêm binários enxutos.
- Servidores HTTP com OAuth 2.1, sessões de navegador, chaves de API e contas externas cifradas optam explicitamente por persistência durável em disco ou `:memory:`.
- Zero dependência de Bubble Tea (`tui`), Cobra (`cli`) ou CGO (`gcc`/libc nativo).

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

## Instalação

Requer **Go 1.27+**.

```bash
go get github.com/promovaweb/go-sdk/runtime/mcp/store/sqlite
```

### Dependências diretas (`mcp/store/sqlite/go.mod`)

| Dependência | Finalidade |
| --- | --- |
| `github.com/promovaweb/go-sdk/runtime/mcp` | Contrato `auth.Store`, tipos de registro e erros sentinela (`auth.Err*`) |
| `modernc.org/sqlite` | Driver `database/sql` SQLite em Go puro (sem CGO) |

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

	// Abre (ou cria) o banco SQLite e aplica o schema automaticamente.
	// Em testes, utilize sqlite.Open(":memory:").
	store, err := sqlite.Open("/var/lib/meu-mcp/auth.db")
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = store.Close() }()

	// Cria usuário inicial se ainda não existir (ou use oauth.BootstrapUserFromEnv).
	if _, _, err := oauth.EnsureUser(ctx, store, "operador", "senha-forte-123"); err != nil {
		log.Fatal(err)
	}

	// Emite uma API Key persistida (apenas o hash SHA-256 é gravado no SQLite).
	keyMgr := auth.NewKeyManager(store)
	plainKey, rec, err := keyMgr.Create(ctx, "usr_operador", "CI/CD", []string{auth.ScopeRead}, 30*24*time.Hour)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("chave criada id=%s prefixo=%s...", rec.ID, plainKey[:10])

	srv, err := sdkmcp.New(sdkmcp.WithModule(meuModulo))
	if err != nil {
		log.Fatal(err)
	}

	oauthSrv, err := oauth.NewServer(oauth.Config{
		PublicURL: "https://mcp.exemplo.com",
		MCPPath:   "/mcp",
		Store:     store,
		Branding:  srv.Branding(),
	})
	if err != nil {
		log.Fatal(err)
	}

	handler, err := httpserver.New(srv, httpserver.Config{
		PublicURL:       "https://mcp.exemplo.com",
		MCPPath:         "/mcp",
		OAuthServer:     oauthSrv,
		EnableAPIKeys:   true,
		APIKeyValidator: keyMgr,
	})
	if err != nil {
		log.Fatal(err)
	}

	log.Fatal(http.ListenAndServe(":8080", handler))
}
```

---

## Comportamento Interno e Garantias Transacionais

Ao chamar `sqlite.Open(path)`:

1. Valida que `path` não é vazio.
2. Configura `db.SetMaxOpenConns(1)` para serializar escritas de forma segura no SQLite.
3. Aplica `PRAGMA busy_timeout = 5000; PRAGMA foreign_keys = ON;`.
4. Executa migração idempotente (`CREATE TABLE IF NOT EXISTS` e índices) das 7 tabelas:
   - `users` — usuários locais com `password_hash` Argon2id e flag `disabled`.
   - `browser_sessions` — sessões de login do fluxo OAuth embutido (apenas `token_hash` SHA-256).
   - `oauth_clients` — clientes pré-registrados e dinâmicos (DCR) com controle de `last_used_at`.
   - `oauth_codes` — códigos de autorização de uso único com flags `used` e `replayed`.
   - `oauth_grants` — grants OAuth 2.1 com índices em `access_token_hash`, `refresh_token_hash` e `auth_code_hash`.
   - `oauth_used_refresh_tokens` — histórico de refresh tokens já rotacionados para detecção de reuso.
   - `api_keys` — metadados e `key_hash` SHA-256 de chaves de API.
   - `accounts` — payloads cifrados (`encrypted_payload` BLOB) isolados por `(subject, module, alias)`.

### Proteções de segurança transacionais

- **Replay de authorization code (`ConsumeAuthCode`):** dentro de uma única transação SQLite, se o código já foi usado (`used != 0`), marca `replayed = 1`, revoga imediatamente todos os grants derivados (`auth_code_hash = codeHash`) e retorna `auth.ErrUnauthorized`. `SaveGrant` também verifica `replayed` antes de inserir, retornando `auth.ErrForbidden` em caso de corrida concorrente.
- **Reuso de refresh token (`RotateGrant`):** dentro de uma transação SQLite, se `OldRefreshHash` consta em `oauth_used_refresh_tokens`, revoga o grant inteiro e retorna `(auth.GrantRecord{}, true, auth.ErrUnauthorized)`. Também valida atomicamente expiração, `MaxExpiresAt`, `ClientID`, `Resource` e impedimento de expansão de escopos (`auth.ErrForbidden`).

---

## Referência Completa da API (`sqlite`)

### Construtor e Ciclo de Vida

| Função / Método | Assinatura | Descrição |
| --- | --- | --- |
| `Open` | `func Open(path string) (*Store, error)` | Abre/cria o banco SQLite (arquivo ou `":memory:"`), aplica PRAGMAs e cria o schema. |
| `Close` | `func (s *Store) Close() error` | Fecha a conexão `*sql.DB` subjacente. |

### Métodos de `auth.Store` implementados por `*Store`

| Grupo | Métodos |
| --- | --- |
| **Usuários locais** | `GetUser(ctx, username)`, `SaveUser(ctx, user)`, `UpdateUserPassword(ctx, username, passwordHash)`, `SetUserDisabled(ctx, username, disabled)`, `CountUsers(ctx)` |
| **Sessões de navegador** | `SaveSession(ctx, session)`, `GetSessionByHash(ctx, tokenHash)`, `DeleteSession(ctx, tokenHash)`, `RevokeUserSessions(ctx, subject)` |
| **Clientes OAuth** | `GetClient(ctx, clientID)`, `SaveClient(ctx, client)`, `TouchClientLastUsed(ctx, clientID, usedAt)`, `CountDynamicClients(ctx)`, `PruneUnusedDynamicClients(ctx, cutoff)` |
| **Códigos OAuth** | `SaveAuthCode(ctx, code)`, `ConsumeAuthCode(ctx, codeHash, now)` |
| **Grants OAuth** | `GetGrantByAccessHash(ctx, tokenHash)`, `GetGrantByRefreshHash(ctx, tokenHash)`, `SaveGrant(ctx, grant)`, `RotateGrant(ctx, params)`, `RevokeGrant(ctx, grantID, revokedAt)`, `RevokeUserGrants(ctx, subject, revokedAt)` |
| **API Keys** | `SaveAPIKey(ctx, key)`, `GetAPIKeyByHash(ctx, keyHash)`, `TouchAPIKeyLastUsed(ctx, keyID, usedAt)`, `RevokeAPIKey(ctx, keyID, revokedAt)`, `ListAPIKeys(ctx, subject)` |
| **Contas externas** | `SaveAccount(ctx, account)`, `ListAccounts(ctx, subject, module)` |

### Erros Retornados

`*Store` traduz condições de banco para os erros sentinela de `github.com/promovaweb/go-sdk/runtime/mcp/auth`:

- `auth.ErrNotFound`: registro ausente (`sql.ErrNoRows` ou `RowsAffected() == 0`).
- `auth.ErrConflict`: violação de unicidade em `SaveUser`.
- `auth.ErrUnauthorized`: código expirado/reutilizado, refresh token expirado/revogado/reutilizado ou incompatibilidade de `ClientID`/`Resource`.
- `auth.ErrForbidden`: tentativa de salvar grant de código já replayed ou tentativa de expandir escopos durante `RotateGrant`.

Para guia detalhado de operação e referência de schema, veja [`docs/modules/mcp-sqlite.md`](../../../docs/modules/mcp-sqlite.md).

---

---

## Licença

Distribuído sob a licença [MIT](../../../LICENSE). Copyright (c) 2027 Promovaweb.

