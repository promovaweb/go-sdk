# Usar `storage`

O módulo `github.com/promovaweb/go-sdk/infra/storage` fornece contratos para armazenamento de arquivos e objetos, `MemoryStore` thread-safe em memória e `TenantStore` com isolamento multi-tenant *fail-closed* (`go 1.27`, stdlib + `tenant`).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/infra/storage
```

## Contratos e Validação

- Interface `Store`: `Put(ctx, key, r, opts)`, `Get(ctx, key)`, `Stat(ctx, key)`, `Delete(ctx, key)`, `List(ctx, prefix)`.
- Interface opcional `Signer`: `SignedURL(ctx, key, method, ttl) (string, error)`.
- Tipos: `ObjectInfo` (com `Clone()`), `PutOptions` (`ContentType`, `Metadata`, `MaxBytes`).
- Erros sentinela: `ErrNotFound`, `ErrInvalidKey`, `ErrPathTraversal`, `ErrTooLarge`.
- `CleanKey(key)`: normaliza barras e rejeita chave vazia, `\x00`, barra inicial, barra invertida e segmentos `..`.

## Implementações

- `NewMemoryStore()`: store em memória thread-safe com ETag em `SHA-256`, enforcement de `MaxBytes` e cópia defensiva de dados e metadados.
- `NewTenantStore(store)`: wrapper *fail-closed* que exige `tenant.FromContext(ctx)` (retorna `tenant.ErrMissingTenant` se ausente), prefixa chaves com `<tenantID>/` e remove o prefixo em `Put`, `Get`, `Stat` e `List`.

## Verificação

```bash
cd storage && GOWORK=off go mod tidy && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```
