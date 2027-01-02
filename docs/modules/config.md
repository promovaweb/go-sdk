# `core/config` — Configuração em Camadas e Redação de Segredos

## Visão Geral e Casos de Uso

O pacote `core/config` carrega, valida e resolve configurações em 4 camadas determinísticas: **defaults do schema → `.env` → variáveis de ambiente → overrides por tenant (`Store`)**. Chaves marcadas como `Secret: true` são redigidas automaticamente em `Snapshot`.

- **Termfy Go**: carrega configuração de CLIs/TUIs combinando `WithOptionalDotEnvFile(".env")`, variáveis de ambiente e `Validate(ctx)` na inicialização.
- **Full-Stack Go**: usa `WithStore` acoplado ao `core/tenant` para permitir overrides por cliente sem reiniciar o servidor.
- **Laravel Go**: lê valores tipados (`String`, `Int`, `Bool`, `Duration`, `Slice`) com erro explícito em valores malformados (`ErrInvalidValue`) ou ausentes (`ErrKeyNotFound`).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/core/config
```

Dependência interna do SDK: `github.com/promovaweb/go-sdk/core/tenant`.

## Arquitetura e Segurança

A ordem de precedência em `Lookup(ctx, key)` é estrita (da maior para a menor prioridade):

1. Override do tenant ativo no `Store` (somente quando `tenant.FromContext(ctx)` retorna um tenant válido).
2. Variáveis de ambiente (`os.Environ()` ou mapa injetado via `WithEnvMap`).
3. Arquivos/readers `.env` (`WithDotEnv`, `WithDotEnvFile`, `WithOptionalDotEnvFile`).
4. `Default` definido no `KeySpec` do schema.

### Garantias de segurança

- **Redação automática**: `Snapshot(ctx)` substitui o valor de qualquer chave com `Secret: true` por `RedactedValue` (`"[REDACTED]"`).
- **Cancelamento propagado**: `Lookup` e `Snapshot` respeitam `ctx.Err()`.
- **Isolamento em testes**: `WithEnvMap` substitui completamente `os.Environ()`, evitando vazamento de variáveis do host entre testes.
- **Fail-fast na inicialização**: `Validate(ctx)` agrega todas as chaves obrigatórias ausentes ou vazias em uma lista ordenada e retorna erro envolvendo `ErrMissingRequired`.

## Exemplos Completos de Código em Go

### Exemplo 1: Carga completa com schema, `.env` opcional e redação

```go
package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/promovaweb/go-sdk/core/config"
)

func main() {
	ctx := context.Background()
	cfg, err := config.New(
		config.WithSchema(
			config.KeySpec{Key: "APP_PORT", Default: "8080"},
			config.KeySpec{Key: "APP_DEBUG", Default: "false"},
			config.KeySpec{Key: "API_KEY", Required: true, Secret: true},
		),
		config.WithDotEnv(strings.NewReader("API_KEY=sk_demo_123\nAPP_PORT=9090\n")),
	)
	if err != nil {
		panic(err)
	}
	if err := cfg.Validate(ctx); err != nil {
		panic(err)
	}

	port, _ := cfg.Int(ctx, "APP_PORT")
	snap, _ := cfg.Snapshot(ctx)
	fmt.Println("port:", port, "snapshot API_KEY:", snap["API_KEY"]) // [REDACTED]
}
```

### Exemplo 2: Override por tenant com `WithStore` e `core/tenant`

```go
package main

import (
	"context"
	"fmt"

	"github.com/promovaweb/go-sdk/core/config"
	"github.com/promovaweb/go-sdk/core/tenant"
)

func main() {
	store := config.NewMemoryStore()
	ctxAcme := tenant.WithContext(context.Background(), "acme")
	_ = store.Set(ctxAcme, "acme", "MAIL_FROM", "noreply@acme.example")

	cfg, err := config.New(
		config.WithSchema(
			config.KeySpec{Key: "MAIL_FROM", Default: "noreply@app.example"},
		),
		config.WithEnvMap(map[string]string{}),
		config.WithStore(store),
	)
	if err != nil {
		panic(err)
	}

	fromDefault, _ := cfg.String(context.Background(), "MAIL_FROM")
	fromAcme, _ := cfg.String(ctxAcme, "MAIL_FROM")
	fmt.Println("default:", fromDefault, "acme:", fromAcme)
}
```

## Referência Completa da API

### Constantes e erros sentinela

- `RedactedValue = "[REDACTED]"`
- `ErrMissingRequired` — uma ou mais chaves `Required: true` não possuem valor.
- `ErrKeyNotFound` — chave não encontrada em nenhuma camada.
- `ErrInvalidKey` — chave vazia ou inválida.
- `ErrInvalidValue` — falha ao converter valor para `int`, `bool` ou `time.Duration`.
- `ErrInvalidDotEnv` — erro de sintaxe ao fazer parse de `.env`.

### Tipos e construtores

- `KeySpec`: `{Key, Default, Required, Secret, Description}`.
- `Option`:
  - `WithSchema(specs ...KeySpec)`
  - `WithDotEnv(r io.Reader)`
  - `WithDotEnvFile(path string)` (falha se não existir)
  - `WithOptionalDotEnvFile(path string)` (ignora `os.ErrNotExist`)
  - `WithEnvMap(env map[string]string)` (isola de `os.Environ()`)
  - `WithStore(store Store)`
- `NewLoader(opts ...Option) *Loader` e `(*Loader) Load() (*Config, error)`.
- `New(opts ...Option) (*Config, error)`.
- `Config`:
  - `Validate(ctx) error`
  - `Lookup(ctx, key) (string, bool, error)`
  - `String(ctx, key) (string, error)`
  - `Int(ctx, key) (int, error)`
  - `Bool(ctx, key) (bool, error)`
  - `Duration(ctx, key) (time.Duration, error)`
  - `Slice(ctx, key) ([]string, error)` (separado por vírgula, com trim e remoção de vazios)
  - `Snapshot(ctx) (map[string]string, error)` (segredos redigidos)

## Testes Offline

```bash
cd core/config && go test -race ./...
```

- Use `WithEnvMap(map[string]string{...})` e `WithDotEnv(strings.NewReader(...))` para testar precedência sem tocar em arquivos reais ou no ambiente do processo.
- Sempre valide em teste que `Snapshot` mascara chaves `Secret: true` como `config.RedactedValue`.
