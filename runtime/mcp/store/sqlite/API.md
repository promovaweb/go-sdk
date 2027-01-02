# Referência Completa de API — `github.com/promovaweb/go-sdk/runtime/mcp/store/sqlite`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 1 tipo(s), 1 função(ões), 30 método(s), 0 constante(s), 0 variável(is)

## Pacote `sqlite`

```go
import "github.com/promovaweb/go-sdk/runtime/mcp/store/sqlite"
```

Package sqlite provides a pure-Go SQLite implementation of auth.Store in a
separate Go module so STDIO-only users never download or compile SQLite.

### Tipos

#### `type Store` (struct)

```go
type Store struct {
	// db is the underlying SQLite connection handle.
	db *sql.DB
}
```

Store implements auth.Store backed by a pure-Go SQLite database.

**Construtores:**

```go
func Open(path string) (*Store, error)
```

- **Parâmetros:** `path string`
- **Retornos:** `*Store`, `error`

Open opens or creates the SQLite database at path (or ":memory:") and
initializes the schema. Call Close when finished.

**Métodos:**

```go
func (s *Store) Close() error
```

- **Retornos:** `error`

Close closes the underlying SQLite database.

```go
func (s *Store) ConsumeAuthCode(ctx context.Context, codeHash string, now time.Time) (auth.CodeRecord, error)
```

- **Parâmetros:** `ctx context.Context`, `codeHash string`, `now time.Time`
- **Retornos:** `auth.CodeRecord`, `error`

ConsumeAuthCode atomically validates, marks used, and returns an authorization code
inside a SQLite transaction. If the code was already used, all grants derived
from codeHash are revoked inside the same transaction.

```go
func (s *Store) CountDynamicClients(ctx context.Context) (int, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `int`, `error`

CountDynamicClients returns the number of active dynamically registered clients.

```go
func (s *Store) CountUsers(ctx context.Context) (int, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `int`, `error`

CountUsers returns the number of registered local users.

```go
func (s *Store) DeleteSession(ctx context.Context, tokenHash string) error
```

- **Parâmetros:** `ctx context.Context`, `tokenHash string`
- **Retornos:** `error`

DeleteSession removes a browser login session by its SHA-256 token hash.

```go
func (s *Store) GetAPIKeyByHash(ctx context.Context, keyHash string) (auth.APIKeyRecord, error)
```

- **Parâmetros:** `ctx context.Context`, `keyHash string`
- **Retornos:** `auth.APIKeyRecord`, `error`

GetAPIKeyByHash looks up a header-based API key by its SHA-256 hash.

```go
func (s *Store) GetClient(ctx context.Context, clientID string) (auth.ClientRecord, error)
```

- **Parâmetros:** `ctx context.Context`, `clientID string`
- **Retornos:** `auth.ClientRecord`, `error`

GetClient loads a registered OAuth client by its client ID.

```go
func (s *Store) GetGrantByAccessHash(ctx context.Context, tokenHash string) (auth.GrantRecord, error)
```

- **Parâmetros:** `ctx context.Context`, `tokenHash string`
- **Retornos:** `auth.GrantRecord`, `error`

GetGrantByAccessHash looks up a grant by the SHA-256 hash of its active access token.

```go
func (s *Store) GetGrantByRefreshHash(ctx context.Context, tokenHash string) (auth.GrantRecord, error)
```

- **Parâmetros:** `ctx context.Context`, `tokenHash string`
- **Retornos:** `auth.GrantRecord`, `error`

GetGrantByRefreshHash looks up a grant by the SHA-256 hash of its active refresh token.

```go
func (s *Store) GetSessionByHash(ctx context.Context, tokenHash string) (auth.BrowserSessionRecord, error)
```

- **Parâmetros:** `ctx context.Context`, `tokenHash string`
- **Retornos:** `auth.BrowserSessionRecord`, `error`

GetSessionByHash loads a browser login session by its SHA-256 token hash.

```go
func (s *Store) GetUser(ctx context.Context, username string) (auth.UserRecord, error)
```

- **Parâmetros:** `ctx context.Context`, `username string`
- **Retornos:** `auth.UserRecord`, `error`

GetUser loads a local user by normalized username.

```go
func (s *Store) ListAPIKeys(ctx context.Context, subject string) ([]auth.APIKeyRecord, error)
```

- **Parâmetros:** `ctx context.Context`, `subject string`
- **Retornos:** `[]auth.APIKeyRecord`, `error`

ListAPIKeys returns all API key records owned by subject.

```go
func (s *Store) ListAccounts(ctx context.Context, subject, module string) ([]string, error)
```

- **Parâmetros:** `ctx context.Context`, `subject string`, `module string`
- **Retornos:** `[]string`, `error`

ListAccounts returns the sorted account aliases owned by subject for module.

```go
func (s *Store) PruneUnusedDynamicClients(ctx context.Context, cutoff time.Time) error
```

- **Parâmetros:** `ctx context.Context`, `cutoff time.Time`
- **Retornos:** `error`

PruneUnusedDynamicClients deletes dynamically registered clients never used
whose CreatedAt is before cutoff.

```go
func (s *Store) RevokeAPIKey(ctx context.Context, keyID string, revokedAt time.Time) error
```

- **Parâmetros:** `ctx context.Context`, `keyID string`, `revokedAt time.Time`
- **Retornos:** `error`

RevokeAPIKey marks a header-based API key as revoked immediately.

```go
func (s *Store) RevokeGrant(ctx context.Context, grantID string, revokedAt time.Time) error
```

- **Parâmetros:** `ctx context.Context`, `grantID string`, `revokedAt time.Time`
- **Retornos:** `error`

RevokeGrant marks an authorization grant as revoked immediately.

```go
func (s *Store) RevokeUserGrants(ctx context.Context, subject string, revokedAt time.Time) error
```

- **Parâmetros:** `ctx context.Context`, `subject string`, `revokedAt time.Time`
- **Retornos:** `error`

RevokeUserGrants revokes all authorization grants belonging to subject.

```go
func (s *Store) RevokeUserSessions(ctx context.Context, subject string) error
```

- **Parâmetros:** `ctx context.Context`, `subject string`
- **Retornos:** `error`

RevokeUserSessions removes all browser login sessions belonging to subject.

```go
func (s *Store) RotateGrant(ctx context.Context, p auth.RotateParams) (auth.GrantRecord, bool, error)
```

- **Parâmetros:** `ctx context.Context`, `p auth.RotateParams`
- **Retornos:** `auth.GrantRecord`, `bool`, `error`

RotateGrant atomically validates client, resource, scope narrowing, and max
lifetime inside a SQLite transaction before rotating the refresh token.
Presenting a previously rotated token revokes the entire grant and returns reused=true.

```go
func (s *Store) SaveAPIKey(ctx context.Context, key auth.APIKeyRecord) error
```

- **Parâmetros:** `ctx context.Context`, `key auth.APIKeyRecord`
- **Retornos:** `error`

SaveAPIKey persists a new header-based API key record.

```go
func (s *Store) SaveAccount(ctx context.Context, account auth.AccountRecord) error
```

- **Parâmetros:** `ctx context.Context`, `account auth.AccountRecord`
- **Retornos:** `error`

SaveAccount persists an encrypted external account record.

```go
func (s *Store) SaveAuthCode(ctx context.Context, code auth.CodeRecord) error
```

- **Parâmetros:** `ctx context.Context`, `code auth.CodeRecord`
- **Retornos:** `error`

SaveAuthCode persists a single-use authorization code.

```go
func (s *Store) SaveClient(ctx context.Context, client auth.ClientRecord) error
```

- **Parâmetros:** `ctx context.Context`, `client auth.ClientRecord`
- **Retornos:** `error`

SaveClient persists a new or updated OAuth client registration.

```go
func (s *Store) SaveGrant(ctx context.Context, grant auth.GrantRecord) error
```

- **Parâmetros:** `ctx context.Context`, `grant auth.GrantRecord`
- **Retornos:** `error`

SaveGrant persists a new authorization grant. If the originating authorization
code was already replayed concurrently, SaveGrant rejects the grant with auth.ErrForbidden.

```go
func (s *Store) SaveSession(ctx context.Context, session auth.BrowserSessionRecord) error
```

- **Parâmetros:** `ctx context.Context`, `session auth.BrowserSessionRecord`
- **Retornos:** `error`

SaveSession persists a browser login session.

```go
func (s *Store) SaveUser(ctx context.Context, user auth.UserRecord) error
```

- **Parâmetros:** `ctx context.Context`, `user auth.UserRecord`
- **Retornos:** `error`

SaveUser persists a new local user, returning auth.ErrConflict on duplicate username.

```go
func (s *Store) SetUserDisabled(ctx context.Context, username string, disabled bool) error
```

- **Parâmetros:** `ctx context.Context`, `username string`, `disabled bool`
- **Retornos:** `error`

SetUserDisabled enables or disables login for username.

```go
func (s *Store) TouchAPIKeyLastUsed(ctx context.Context, keyID string, usedAt time.Time) error
```

- **Parâmetros:** `ctx context.Context`, `keyID string`, `usedAt time.Time`
- **Retornos:** `error`

TouchAPIKeyLastUsed updates the LastUsedAt timestamp of an API key.

```go
func (s *Store) TouchClientLastUsed(ctx context.Context, clientID string, usedAt time.Time) error
```

- **Parâmetros:** `ctx context.Context`, `clientID string`, `usedAt time.Time`
- **Retornos:** `error`

TouchClientLastUsed updates LastUsedAt for clientID.

```go
func (s *Store) UpdateUserPassword(ctx context.Context, username, passwordHash string) error
```

- **Parâmetros:** `ctx context.Context`, `username string`, `passwordHash string`
- **Retornos:** `error`

UpdateUserPassword replaces the Argon2id password hash of username.

