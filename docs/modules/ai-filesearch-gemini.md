# `ai/filesearch/gemini` — RAG Gerenciado com Gemini File Search

## Visão Geral e Casos de Uso

O pacote `ai/filesearch/gemini` fornece cliente HTTP e camada de persistência de metadados para a **Gemini File Search API** (RAG/busca vetorial gerenciada), com **isolamento multi-tenant *fail-closed*** via `core/tenant`, deduplicação por SHA-256, citações de grounding (`Citation`) e contabilidade de tokens em inteiros (`Usage`).

- **Termfy Go**: indexa documentação local e realiza consultas RAG com citações verificáveis.
- **Full-Stack Go**: isola `File Search Stores` e documentos por tenant no `MetadataStore`.
- **Laravel Go**: evita reupload de arquivos idênticos usando `UploadResult.Deduplicated`.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/ai/filesearch/gemini
```

Dependência interna: `github.com/promovaweb/go-sdk/core/tenant`.

## Arquitetura e Segurança

- **Isolamento multi-tenant *fail-closed***: todos os documentos carregam `TenantID`; operações respeitam o tenant ativo no `context.Context`.
- **Redação da `APIKey`**: `APIError` nunca expõe a chave de API nas mensagens de erro.
- **Deduplicação por conteúdo**: calcula `SHA256` dos bytes enviados para evitar indexação duplicada.
- **Cópias defensivas**: `Document.Clone()` clona o mapa `Metadata` para uso concorrente seguro.

## Exemplos Completos de Código em Go

### Exemplo 1: Estrutura de upload e consulta RAG

```go
package main

import (
	"fmt"

	"github.com/promovaweb/go-sdk/ai/filesearch/gemini"
)

func main() {
	upload := gemini.UploadRequest{
		StoreName:   "fileSearchStores/demo",
		DisplayName: "manual.md",
		MIMEType:    "text/markdown",
		Data:        []byte("# Manual\nUse core/tenant para isolamento."),
		Metadata:    map[string]string{"category": "docs"},
	}

	query := gemini.QueryRequest{
		Model:      gemini.DefaultModel,
		Prompt:     "Qual pacote usar para isolamento multi-tenant?",
		StoreNames: []string{"fileSearchStores/demo"},
	}

	fmt.Println("upload:", upload.DisplayName, "query model:", query.Model)
}
```

## Referência Completa da API

### Constantes, status e erros sentinela

- `DefaultBaseURL = "https://generativelanguage.googleapis.com"`.
- `DefaultModel = "gemini-2.5-flash"`.
- `DefaultMIMEType = "application/octet-stream"`.
- `DocumentStatus`: `StatusPending`, `StatusActive`, `StatusFailed`, `StatusDeleted`.
- `ErrEmptyAPIKey`, `ErrNilStore`, `ErrNotFound`, `ErrInvalidRequest`, `ErrNoStores`.

### Tipos principais

- `Document`: `{ID, TenantID, StoreName, RemoteFileName, DisplayName, MIMEType, SizeBytes, SHA256, Status, Metadata, CreatedAt, UpdatedAt}` com `Clone()`.
- `ListFilter`: `{StoreName, Status, SHA256, Limit, Offset}`.
- `Store`: `{Name, DisplayName, CreateTime, UpdateTime}`.
- `UploadRequest`, `UploadResult` (`{Document, Deduplicated}`).
- `QueryRequest`, `QueryResponse` (`{Text, Model, Citations, Usage}`).
- `Citation`: `{Title, URI, Text, StoreName, DocumentName, Confidence}`.
- `Usage`: `{PromptTokens, CandidatesTokens, TotalTokens}`.
- `APIError`: `{StatusCode, Code, Message, Err}` com `Error()`.

## Testes Offline

```bash
cd ai && go test -race ./filesearch/gemini/...
```

- Use o `MetadataStore` em memória (`store.go`) e `httptest.NewServer` para testar upload, deduplicação por SHA-256, isolamento entre tenants e citações de grounding.
