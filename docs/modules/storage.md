# Módulo `storage`

O módulo `github.com/promovaweb/go-sdk/infra/storage` fornece uma abstração de armazenamento de arquivos e objetos construída com a biblioteca padrão do Go e `github.com/promovaweb/go-sdk/tenant`, incluindo `MemoryStore` em memória e `TenantStore` com isolamento multi-tenant *fail-closed*.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/infra/storage
```

- **Import path:** `github.com/promovaweb/go-sdk/infra/storage`
- **Go:** `1.27+`
- **Dependências:** `github.com/promovaweb/go-sdk/tenant` e biblioteca padrão do Go.

---

## Contratos e Tipos

- **`Store`**: interface principal com `Put(ctx, key, r, opts)`, `Get(ctx, key)`, `Stat(ctx, key)`, `Delete(ctx, key)` e `List(ctx, prefix)`.
- **`Signer`**: interface opcional com `SignedURL(ctx, key, method, ttl) (string, error)` para emissão de URLs pré-assinadas.
- **`ObjectInfo`**: descreve `Key`, `Size`, `ContentType`, `ETag`, `Metadata` e `UpdatedAt`, com método `Clone()` para cópia defensiva.
- **`PutOptions`**: configura `ContentType`, `Metadata` e o limite máximo em bytes (`MaxBytes`).

Erros sentinela exportados:

- `ErrNotFound`: objeto inexistente.
- `ErrInvalidKey`: chave vazia, apenas espaços, `.` ou contendo caractere nulo (`\x00`).
- `ErrPathTraversal`: tentativa de travessia de diretório (`..`), barra inicial ou barra invertida.
- `ErrTooLarge`: conteúdo excede `PutOptions.MaxBytes`.

---

## Validação de Chaves (`CleanKey`)

`CleanKey(key string) (string, error)` valida e normaliza caminhos antes de qualquer leitura ou escrita:

- Rejeita strings vazias, bytes nulos (`\x00`), barras iniciais (`/` ou `\`) e qualquer segmento `..`.
- Normaliza barras duplicadas (`docs//a.txt` vira `docs/a.txt`) e segmentos `.`.

---

## `MemoryStore`

`NewMemoryStore()` cria uma implementação em memória protegida por `sync.RWMutex`:

- Calcula automaticamente o hash `SHA-256` em hexadecimal como `ETag`.
- Aplica `PutOptions.MaxBytes` antes de persistir o objeto, retornando `ErrTooLarge` se excedido.
- Realiza cópias defensivas dos bytes e do mapa `Metadata` em todas as operações.
- Ordena o resultado de `List` por `Key` de forma determinística.

---

## `TenantStore` (*Fail-Closed*)

`NewTenantStore(store)` encapsula qualquer `Store` garantindo isolamento entre tenants:

- Exige um tenant válido no contexto via `tenant.FromContext(ctx)`; na ausência, falha com `tenant.ErrMissingTenant`.
- Valida a chave com `CleanKey` antes de aplicar o prefixo `<tenantID>/`, impedindo escape de namespace por path traversal.
- Remove o prefixo `<tenantID>/` dos campos `ObjectInfo.Key` retornados por `Put`, `Get`, `Stat` e `List`.
- Delega `SignedURL` ao store subjacente quando este implementa `Signer`.
