# Usar `config`

O módulo `github.com/promovaweb/go-sdk/core/config` fornece configuração em camadas com precedência determinística (`defaults -> .env -> env -> tenant DB override`), validação no boot, leitores tipados e redação automática de segredos (`go 1.27`, stdlib + `tenant`).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/core/config
```

## Carregamento e Precedência

Ordem crescente de prioridade:

1. `KeySpec.Default` via `WithSchema(...)`
2. `.env` via `WithDotEnv(r)`, `WithDotEnvFile(path)` ou `WithOptionalDotEnvFile(path)` (parser: `ParseDotEnv(r)`)
3. Variáveis de ambiente (`os.Environ()` ou `WithEnvMap(map[string]string)` para testes offline)
4. Override dinâmico por tenant via `WithStore(store)` quando `tenant.FromContext(ctx)` está presente

## Validação, Leitores e Snapshot

- `cfg.Validate(ctx)` valida chaves `Required: true` e retorna `ErrMissingRequired` se alguma faltar.
- Leitores tipados: `Lookup`, `String`, `Int`, `Bool`, `Duration`, `Slice` (separado por vírgula).
- `cfg.Snapshot(ctx)` resolve todas as chaves efetivas e mascara qualquer chave com `Secret: true` como `"[REDACTED]"`.
- Erros sentinela: `ErrMissingRequired`, `ErrKeyNotFound`, `ErrInvalidKey`, `ErrInvalidValue`, `ErrInvalidDotEnv`.

## Stores por Tenant

- Interface `Store`: `Get(ctx, tenantID, key)`, `Set(ctx, tenantID, key, value)`, `Delete(ctx, tenantID, key)`, `List(ctx, tenantID)`.
- `NewMemoryStore()`: store em memória thread-safe.
- `NewSQLStore(db, tableName)`: store sobre `*sql.DB` com `EnsureSchema(ctx)` (tabela padrão `config_overrides`).

## Verificação

```bash
cd config && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```
