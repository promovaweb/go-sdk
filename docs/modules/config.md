# Módulo `config`

O módulo `github.com/promovaweb/go-sdk/core/config` implementa configuração unificada em camadas com precedência determinística, validação de chaves obrigatórias no boot, leitores tipados, redação de segredos e overrides dinâmicos por tenant.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/core/config
```

- **Import path:** `github.com/promovaweb/go-sdk/core/config`
- **Go:** `1.27+`
- **Dependências:** `github.com/promovaweb/go-sdk/core/tenant` e biblioteca padrão do Go.

---

## Precedência das Camadas

A resolução de qualquer chave segue sempre a ordem crescente de prioridade:

1. **Defaults (`KeySpec.Default`)**: valores padrão declarados no schema.
2. **Arquivo `.env`**: lido por `ParseDotEnv`, `WithDotEnv`, `WithDotEnvFile` ou `WithOptionalDotEnvFile`.
3. **Variáveis de ambiente**: `os.Environ()` por padrão, ou mapa injetado com `WithEnvMap` para testes isolados.
4. **Override por tenant (`Store`)**: consultado quando `tenant.FromContext(ctx)` retorna um tenant válido.

---

## Parser `.env`

`ParseDotEnv(r io.Reader) (map[string]string, error)` aceita:

- Linhas vazias e comentários iniciados por `#`.
- Prefixo opcional `export KEY=VAL`.
- Espaços ao redor de chaves e valores sem aspas.
- Valores entre aspas simples (`'...'`) tratados literalmente.
- Valores entre aspas duplas (`"..."`) com expansão de `\n`, `\r`, `\t`, `\"` e `\\`.
- Comentários inline após espaço em valores sem aspas ou após o fechamento de aspas.

---

## Schema, Validação e Leitores Tipados

Cada chave pode ser declarada com `KeySpec`:

- `Key`: nome da chave.
- `Default`: valor padrão quando ausente nas camadas superiores.
- `Required`: quando `true`, faz `Validate(ctx)` falhar com `ErrMissingRequired` se o valor estiver vazio ou ausente.
- `Secret`: quando `true`, faz `Snapshot(ctx)` substituir o valor real por `"[REDACTED]"`.
- `Description`: documentação curta da chave.

Leitores disponíveis em `*Config`:

- `Lookup(ctx, key) (string, bool, error)`
- `String(ctx, key) (string, error)`
- `Int(ctx, key) (int, error)`
- `Bool(ctx, key) (bool, error)`
- `Duration(ctx, key) (time.Duration, error)`
- `Slice(ctx, key) ([]string, error)` (separado por vírgula)
- `Snapshot(ctx) (map[string]string, error)`

---

## Overrides Dinâmicos por Tenant

A interface `Store` permite armazenar overrides isolados por `tenantID`:

- `Get(ctx, tenantID, key) (string, bool, error)`
- `Set(ctx, tenantID, key, value) error`
- `Delete(ctx, tenantID, key) error`
- `List(ctx, tenantID) (map[string]string, error)`

Implementações incluídas:

- **`MemoryStore`**: segura para concorrência com `sync.RWMutex`, ideal para testes e cenários em memória.
- **`SQLStore`**: persiste overrides em qualquer `*sql.DB` via `NewSQLStore(db, tableName)` e cria a tabela com `EnsureSchema(ctx)`.

Ambas validam `tenantID` com `tenant.Validate(tenantID)` e rejeitam chaves vazias com `ErrInvalidKey`.
