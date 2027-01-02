# `core/config` — Configuração em Camadas

Carrega, valida e resolve configurações em 4 camadas determinísticas: **defaults do schema → `.env` → variáveis de ambiente → overrides por tenant (`Store`)**. Inclui leitores tipados, fail-fast no boot e redação automática de segredos em `Snapshot`.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/core/config
```

Import path: `github.com/promovaweb/go-sdk/core/config` (depende de `core/tenant`).

## Quando Usar e Integrações

- **CLIs e servidores**: carregar `.env` opcional, sobrescrever com variáveis de ambiente e validar chaves obrigatórias no boot.
- **Apps multi-tenant**: ativar `WithStore` para permitir overrides por tenant resolvidos via `tenant.FromContext(ctx)`.
- **Integrações recomendadas**:
  - `core/tenant`: identifica o tenant ativo para aplicar overrides.
  - `core/doctor`: valida chaves de ambiente antes da inicialização.
  - `infra/db`: persiste overrides por tenant via `NewSQLStore`.

## Exemplo Completo de Uso

```go
package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/promovaweb/go-sdk/core/config"
	"github.com/promovaweb/go-sdk/core/tenant"
)

func main() {
	store := config.NewMemoryStore()
	ctxAcme := tenant.WithContext(context.Background(), "acme")
	_ = store.Set(ctxAcme, "acme", "MAIL_FROM", "noreply@acme.example")

	cfg, err := config.New(
		config.WithSchema(
			config.KeySpec{Key: "APP_PORT", Default: "8080"},
			config.KeySpec{Key: "APP_DEBUG", Default: "false"},
			config.KeySpec{Key: "MAIL_FROM", Default: "noreply@app.example"},
			config.KeySpec{Key: "API_KEY", Required: true, Secret: true},
		),
		config.WithDotEnv(strings.NewReader("API_KEY=sk_demo_123\nAPP_PORT=9090\n")),
		config.WithEnvMap(map[string]string{"APP_DEBUG": "true"}),
		config.WithStore(store),
	)
	if err != nil {
		panic(err)
	}
	if err := cfg.Validate(ctxAcme); err != nil {
		panic(err)
	}

	port, _ := cfg.Int(ctxAcme, "APP_PORT")
	from, _ := cfg.String(ctxAcme, "MAIL_FROM")
	snap, _ := cfg.Snapshot(ctxAcme)
	fmt.Println("port:", port, "from:", from, "api_key:", snap["API_KEY"])
}
```

## Principais Tipos, Opções e Erros

### Precedência (maior → menor)

1. Override do tenant ativo no `Store` (`tenant.FromContext(ctx)`).
2. Variáveis de ambiente (`os.Environ()` ou mapa via `WithEnvMap`).
3. Arquivo/reader `.env` (`WithDotEnv`, `WithDotEnvFile`, `WithOptionalDotEnvFile`).
4. `KeySpec.Default` do schema.

### Opções de `New` / `NewLoader`

- `WithSchema(specs ...KeySpec)` — `{Key, Default, Required, Secret, Description}`.
- `WithDotEnv(r io.Reader)` — parser `ParseDotEnv(r)`.
- `WithDotEnvFile(path string)` — falha se o arquivo não existir.
- `WithOptionalDotEnvFile(path string)` — ignora `os.ErrNotExist`.
- `WithEnvMap(env map[string]string)` — isola completamente de `os.Environ()` em testes.
- `WithStore(store Store)` — ativa overrides por tenant.

### Leitores e Validação

- `Validate(ctx) error` — agrega todas as chaves obrigatórias ausentes/vazias.
- `Lookup(ctx, key) (string, bool, error)`
- `String(ctx, key)`, `Int(ctx, key)`, `Bool(ctx, key)`, `Duration(ctx, key)`, `Slice(ctx, key)` (separado por vírgula).
- `Snapshot(ctx) (map[string]string, error)` — mascara chaves `Secret: true` como `RedactedValue` (`"[REDACTED]"`).

### Stores por Tenant

- Interface `Store`: `Get(ctx, tenantID, key)`, `Set(ctx, tenantID, key, value)`, `Delete(ctx, tenantID, key)`, `List(ctx, tenantID)`.
- `NewMemoryStore()` — store em memória thread-safe.
- `NewSQLStore(db *sql.DB, tableName string)` — usa `*sql.DB` com `EnsureSchema(ctx)` (tabela padrão `config_overrides`).

### Erros Sentinela

- `ErrMissingRequired`, `ErrKeyNotFound`, `ErrInvalidKey`, `ErrInvalidValue`, `ErrInvalidDotEnv`.

## Verificação Offline

```bash
cd core/config && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

## Referências

- README: https://github.com/promovaweb/go-sdk/blob/main/core/config/README.md
- Guia completo: https://github.com/promovaweb/go-sdk/blob/main/docs/modules/config.md
