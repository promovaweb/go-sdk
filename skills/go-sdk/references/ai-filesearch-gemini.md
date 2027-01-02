# `ai/filesearch/gemini` — RAG Gerenciado com Gemini File Search

Cliente HTTP e camada de persistência de metadados para a Gemini File Search API (RAG gerenciado), com isolamento multi-tenant *fail-closed* via `core/tenant`, deduplicação automática por `SHA-256`, citações de grounding (`Citation`) e contabilidade de tokens em inteiros (`Usage`).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/ai/filesearch/gemini
```

Dependência interna: `core/tenant`.

## Quando usar e integrações

- **Quando usar**: indexar documentos (Markdown, PDF, texto) em stores gerenciados com citações verificáveis e evitar reupload de arquivos idênticos no mesmo tenant/store.
- **Integrações recomendadas**:
  - `core/tenant` para isolamento obrigatório em todas as chamadas (*fail-closed*).
  - `ai/agents` via `WithKnowledgeSearcher` para expor busca RAG como `search_knowledge`.

## Exemplo completo de uso

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/promovaweb/go-sdk/ai/filesearch/gemini"
	"github.com/promovaweb/go-sdk/core/tenant"
)

func main() {
	store := gemini.NewMemoryMetadataStore()
	client, err := gemini.New(gemini.Config{
		APIKey:       os.Getenv("GEMINI_API_KEY"),
		DefaultModel: gemini.DefaultModel,
	}, store)
	if err != nil {
		log.Fatal(err)
	}

	ctx := tenant.WithContext(context.Background(), "acme")

	fs, err := client.CreateStore(ctx, "docs-acme")
	if err != nil {
		log.Fatal(err)
	}

	up, err := client.UploadDocument(ctx, gemini.UploadRequest{
		StoreName:   fs.Name,
		DisplayName: "manual.md",
		MIMEType:    "text/markdown",
		Data:        []byte("# Manual\nUse core/tenant para isolamento."),
		Metadata:    map[string]string{"category": "docs"},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("doc=%s deduplicated=%v\n", up.Document.ID, up.Deduplicated)

	resp, err := client.Query(ctx, gemini.QueryRequest{
		Prompt:     "Qual pacote usar para isolamento multi-tenant?",
		StoreNames: []string{fs.Name},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("resposta=%s citations=%d tokens=%d\n",
		resp.Text, len(resp.Citations), resp.Usage.TotalTokens)
}
```

## Referência da API

### Constantes, status e erros sentinela

- `DefaultBaseURL = "https://generativelanguage.googleapis.com"`.
- `DefaultModel = "gemini-2.5-flash"`.
- `DefaultMIMEType = "application/octet-stream"`.
- `DocumentStatus`: `StatusPending`, `StatusActive`, `StatusFailed`, `StatusDeleted`.
- Erros: `ErrEmptyAPIKey`, `ErrNilStore`, `ErrNotFound`, `ErrInvalidRequest`, `ErrNoStores`.
- `*APIError`: `{StatusCode, Code, Message, Err}` com redação automática da `APIKey`.

### Configuração e opções `With*`

- `New(cfg Config, store MetadataStore, opts ...Option) (*Client, error)`
- `Config`: `APIKey`, `BaseURL`, `DefaultModel`.
- `WithHTTPClient(hc *http.Client)` — injeta cliente HTTP customizado (útil com `httptest.NewServer`).
- `WithClock(clock func() time.Time)` — injeta relógio determinístico para testes.

### Operações do `Client` (*fail-closed* via `tenant.Require`)

- `CreateStore(ctx context.Context, displayName string) (Store, error)`
- `DeleteStore(ctx context.Context, storeName string, force bool) error`
- `UploadDocument(ctx context.Context, req UploadRequest) (UploadResult, error)` — calcula `SHA-256` para deduplicação por `(tenant, store)` e faz upload multipart.
- `ListDocuments(ctx context.Context, filter ListFilter) ([]Document, error)` — filtra por `StoreName`, `Status`, `SHA256`, `Limit`, `Offset`.
- `DeleteDocument(ctx context.Context, id string) error` — remove remoto e local.
- `Query(ctx context.Context, req QueryRequest) (QueryResponse, error)` — retorna `Text`, `Model`, `Citations []Citation` e `Usage`.

### MetadataStore e SQLStore

- Interface `MetadataStore`: `SaveDocument`, `GetDocument`, `FindBySHA256`, `ListDocuments`, `DeleteDocument`.
- `NewMemoryMetadataStore()` — em memória, thread-safe, isolado por `TenantID`.
- `NewSQLMetadataStore(db *sql.DB)` — persistência SQL com `EnsureSchema(ctx)` criando a tabela `ai_filesearch_documents`.

## Links

- README: https://github.com/promovaweb/go-sdk/blob/main/ai/filesearch/gemini/README.md
- Guia completo: https://github.com/promovaweb/go-sdk/blob/main/docs/modules/ai-filesearch-gemini.md
