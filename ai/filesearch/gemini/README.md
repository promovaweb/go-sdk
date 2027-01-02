# `ai/filesearch/gemini`: Gemini File Search (RAG Gerenciado) + Metadados Locais

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/ai/filesearch/gemini.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/ai/filesearch/gemini)

O módulo `github.com/promovaweb/go-sdk/ai/filesearch/gemini` (pacote `gemini`) implementa a integração completa com a **Gemini File Search API** (busca vetorial / RAG gerenciado) combinada com persistência local de metadados dos documentos enviados, isolamento multi-tenant **fail-closed** via `core/tenant` e deduplicação automática por `SHA-256`.

É construído exclusivamente com a **biblioteca padrão do Go** (incluindo `database/sql`) e `core/tenant`, sem dependências externas.

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/ai/filesearch/gemini
```

- **Módulo:** `github.com/promovaweb/go-sdk/ai/filesearch/gemini`
- **Versão mínima do Go:** `go 1.27`
- **Dependências:** `github.com/promovaweb/go-sdk/core/tenant` e biblioteca padrão do Go.

---

<!-- apoio:inicio -->
<!-- markdownlint-capture -->
<!-- markdownlint-disable MD013 MD033 -->

## Apoio

Este projeto é aberto e gratuito. Obrigado às empresas que apoiam o trabalho da Promovaweb e ajudam a manter este repositório.

<table>
  <tr>
    <td width="50%" align="center" valign="top">
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=go-sdk" rel="sponsored noopener"><img src="https://media.promovaweb.com/apoiadores/staycloud.png" alt="StayCloud: feche o notebook, seus agentes continuam no servidor. VPS em São Paulo, com acesso root e NVMe."></a><br><br>
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=go-sdk" rel="sponsored noopener"><strong>StayCloud</strong></a><br>
      VPS no Brasil para aplicações e agentes de código.<br>
      <sub>Link de afiliado: a Promovaweb recebe comissão pelas contratações.</sub>
    </td>
    <td width="50%" align="center" valign="top">
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=go-sdk"><img src="https://media.promovaweb.com/apoiadores/orkesio.png" alt="Orkesio: uma chamada de API, mensagem entregue no WhatsApp. API de WhatsApp com suporte humano."></a><br><br>
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=go-sdk"><strong>Orkesio</strong></a><br>
      API para integrar o seu sistema ao WhatsApp.
    </td>
  </tr>
</table>

<!-- markdownlint-restore -->
<!-- apoio:fim -->

## Recursos Principais

- **Isolamento Multi-Tenant Fail-Closed**: todas as operações exigem `tenant.Require(ctx)` e retornam `tenant.ErrMissingTenant` quando o contexto não possui tenant válido.
- **Persistência Local de Metadados (`MetadataStore`)**:
  - `MemoryMetadataStore`: implementação em memória thread-safe isolada por `TenantID`.
  - `SQLMetadataStore`: implementação sobre `*sql.DB` com `EnsureSchema(ctx)` criando a tabela `ai_filesearch_documents` (`id`, `tenant_id`, `store_name`, `remote_file_name`, `display_name`, `mime_type`, `size_bytes`, `sha256`, `status`, `metadata_json`, `created_at`, `updated_at`).
- **Deduplicação por SHA-256**: `UploadDocument` calcula o hash `SHA-256` antes de enviar o arquivo. Se o mesmo conteúdo já estiver indexado para o par `(tenant, store)`, retorna imediatamente `Deduplicated: true` sem nova chamada remota.
- **Consultas RAG com Citações (`Query`)**: executa `generateContent` com a ferramenta `file_search` apontando para os stores do tenant (informados ou descobertos automaticamente via `MetadataStore`) e extrai o texto final, `Citations` (grounding chunks + confiança) e `Usage`.
- **Segurança em Erros (`*APIError`)**: redação automática da `APIKey` em mensagens e erros encadeados.

---

## Exemplo de Uso

```go
package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/promovaweb/go-sdk/ai/filesearch/gemini"
	"github.com/promovaweb/go-sdk/core/tenant"
)

func main() {
	store := gemini.NewMemoryMetadataStore()
	client, err := gemini.New(gemini.Config{
		APIKey:       "sua-api-key",
		DefaultModel: gemini.DefaultModel,
	}, store)
	if err != nil {
		panic(err)
	}

	ctx := tenant.MustWithTenant(context.Background(), "empresa-acme")

	fsStore, err := client.CreateStore(ctx, "Base de Conhecimento")
	if err != nil {
		panic(err)
	}

	up, err := client.UploadDocument(ctx, gemini.UploadRequest{
		StoreName:   fsStore.Name,
		DisplayName: "politica-reembolso.txt",
		MIMEType:    "text/plain",
		Content:     strings.NewReader("Reembolsos são pagos em até 5 dias úteis."),
		Metadata:    map[string]string{"departamento": "financeiro"},
	})
	if err != nil {
		panic(err)
	}
	fmt.Printf("Documento=%s Deduplicated=%v\n", up.Document.ID, up.Deduplicated)

	resp, err := client.Query(ctx, gemini.QueryRequest{
		Prompt: "Qual é o prazo de reembolso?",
	})
	if err != nil {
		panic(err)
	}
	fmt.Printf("Resposta: %s (citações=%d)\n", resp.Text, len(resp.Citations))
}
```

---

## Testes Offline

```bash
cd ai/filesearch/gemini && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

---

## Licença

MIT. Consulte o arquivo `LICENSE` na raiz do repositório.

