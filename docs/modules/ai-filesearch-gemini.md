# Módulo `ai/filesearch/gemini`

O módulo `github.com/promovaweb/go-sdk/ai/filesearch/gemini` (pacote `gemini`) fornece a camada completa de integração com a **Gemini File Search API** (RAG / busca vetorial gerenciada) e persistência local dos metadados dos documentos enviados, com isolamento multi-tenant fail-closed via `core/tenant` e zero dependências externas.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/ai/filesearch/gemini
```

- **Import path:** `github.com/promovaweb/go-sdk/ai/filesearch/gemini`
- **Go:** `1.27+`
- **Dependências:** `github.com/promovaweb/go-sdk/core/tenant` e biblioteca padrão do Go (`database/sql`, `net/http`, `crypto/sha256`).

---

## Configuração e Opções

`gemini.New(cfg, store, opts...)` cria um `*gemini.Client` seguro para uso concorrente:

- **`Config.APIKey`**: chave da Gemini API (obrigatória; redigida automaticamente em `*gemini.APIError`).
- **`Config.BaseURL`**: endpoint base opcional (padrão `https://generativelanguage.googleapis.com`).
- **`Config.DefaultModel`**: modelo padrão usado em `Query` (padrão `gemini-2.5-flash`).
- **`WithHTTPClient(*http.Client)`**: injeta um cliente HTTP customizado.
- **`WithClock(func() time.Time)`**: injeta função de relógio para timestamps determinísticos.

---

## Persistência de Metadados (`MetadataStore`)

- **`MemoryMetadataStore`**: armazenamento em memória thread-safe com isolamento estrito por `TenantID`.
- **`SQLMetadataStore`**: armazenamento sobre `*sql.DB` com `EnsureSchema(ctx)` criando a tabela `ai_filesearch_documents` (`id`, `tenant_id`, `store_name`, `remote_file_name`, `display_name`, `mime_type`, `size_bytes`, `sha256`, `status`, `metadata_json`, `created_at`, `updated_at`) e índice `(tenant_id, store_name, sha256)`.

---

## Operações Suportadas (Fail-Closed por Tenant)

Todas as operações validam o contexto via `tenant.Require(ctx)`:

- **`CreateStore(ctx, displayName)`**: cria um File Search Store remoto (`POST /v1beta/fileSearchStores`).
- **`DeleteStore(ctx, storeName, force)`**: remove um File Search Store remoto (`DELETE /v1beta/{storeName}`).
- **`UploadDocument(ctx, req)`**: calcula o `SHA-256` do conteúdo, evita reenvio se já existir para o mesmo `(tenant, store)`, envia via `multipart/related` para `:uploadToFileSearchStore` e persiste os metadados no `MetadataStore`.
- **`ListDocuments(ctx, filter)`**: consulta o `MetadataStore` com filtros por `StoreName`, `Status`, `SHA256`, `Limit` e `Offset`.
- **`DeleteDocument(ctx, id)`**: remove o arquivo remoto na Gemini API e exclui o registro local.
- **`Query(ctx, req)`**: executa `POST /v1beta/models/{model}:generateContent` com a ferramenta `file_search` apontando para os stores do tenant e extrai `Text`, `Citations` (grounding chunks e confiança) e `Usage`.

---

## Testes Offline

```bash
cd ai/filesearch/gemini && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```
