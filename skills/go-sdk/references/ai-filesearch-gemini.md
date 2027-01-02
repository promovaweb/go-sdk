# Usar `ai/filesearch/gemini`

O módulo `github.com/promovaweb/go-sdk/ai/filesearch/gemini` (pacote `gemini`) implementa RAG gerenciado com a Gemini File Search API e persistência local de metadados por tenant (`go 1.27`, stdlib pura + `core/tenant`).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/ai/filesearch/gemini
```

## Configuração e Stores

- `gemini.New(Config{APIKey, BaseURL, DefaultModel}, store, opts...)` com `WithHTTPClient` e `WithClock`.
- Padrões: `DefaultBaseURL = "https://generativelanguage.googleapis.com"`, `DefaultModel = "gemini-2.5-flash"`.
- `MetadataStore`:
  - `NewMemoryMetadataStore()`: em memória, thread-safe, isolado por `TenantID`.
  - `NewSQLMetadataStore(db)`: sobre `*sql.DB` com `EnsureSchema(ctx)` criando a tabela `ai_filesearch_documents`.

## Operações (Fail-Closed via `tenant.Require`)

- `CreateStore(ctx, displayName)` e `DeleteStore(ctx, storeName, force)`.
- `UploadDocument(ctx, UploadRequest)`: calcula `SHA-256` para deduplicação por `(tenant, store)`, faz upload multipart para `:uploadToFileSearchStore` e salva metadados no `MetadataStore`.
- `ListDocuments(ctx, ListFilter)`: filtra por `StoreName`, `Status`, `SHA256`, `Limit` e `Offset`.
- `DeleteDocument(ctx, id)`: remove o documento remoto e o registro local.
- `Query(ctx, QueryRequest)`: chama `:generateContent` com tool `file_search` (usando `StoreNames` ou resolvendo os stores ativos do tenant) e retorna `Text`, `Citations` e `Usage`.
- Segurança: `*APIError` redige automaticamente a `APIKey`.

## Verificação

```bash
cd ai/filesearch/gemini && GOWORK=off go mod tidy && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```
