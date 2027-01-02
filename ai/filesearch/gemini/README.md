# `ai/filesearch/gemini`: Gemini File Search (RAG Gerenciado) + Metadados Locais

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/ai/filesearch/gemini.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/ai/filesearch/gemini)

O módulo `github.com/promovaweb/go-sdk/ai/filesearch/gemini` (pacote `gemini`) implementa a integração completa com a **Gemini File Search API** (busca vetorial / RAG gerenciado) combinada com persistência local de metadados dos documentos enviados, isolamento multi-tenant **fail-closed** via `core/tenant` e deduplicação automática por `SHA-256`.

É construído exclusivamente com a **biblioteca padrão do Go** (incluindo `database/sql`) e `core/tenant`, sem dependências externas.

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

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/ai/filesearch/gemini
```

- **Módulo:** `github.com/promovaweb/go-sdk/ai/filesearch/gemini`
- **Versão mínima do Go:** `go 1.27`
- **Dependências:** `github.com/promovaweb/go-sdk/core/tenant` e biblioteca padrão do Go.

---

## Arquitetura e Segurança

- **Isolamento Multi-Tenant *Fail-Closed*:** todas as operações exigem `tenant.Require(ctx)` e retornam `tenant.ErrMissingTenant` quando o contexto não possui tenant válido.
- **Deduplicação por SHA-256:** `UploadDocument` calcula o hash `SHA-256` antes do envio; se o mesmo conteúdo já estiver indexado para `(tenant, store)`, retorna `Deduplicated: true` sem nova chamada remota.
- **Redação de Credenciais:** `*APIError` redige automaticamente a `APIKey` em mensagens e erros encadeados.
- **Metadados locais:** `SQLMetadataStore` persiste o vínculo entre `tenant_id`, `store_name`, `remote_file_name`, `sha256` e `metadata_json`, permitindo descoberta automática de stores por tenant em consultas RAG.

---

## Exemplos de Uso

### 1. Criar Store, Enviar Documento (com Deduplicação) e Consultar RAG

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

### 2. Persistência SQL com `EnsureSchema`

```go
sqlStore := gemini.NewSQLMetadataStore(db)
if err := sqlStore.EnsureSchema(ctx); err != nil {
	panic(err)
}
```

---

## Referência Completa da API

| Símbolo | Descrição |
| --- | --- |
| `New(cfg Config, store MetadataStore)` | Cria cliente Gemini File Search |
| `Config` | `APIKey`, `DefaultModel`, `BaseURL` |
| `MetadataStore` | Interface de persistência local de documentos |
| `NewMemoryMetadataStore()` | Store em memória *thread-safe* |
| `NewSQLMetadataStore(db *sql.DB)` | Store sobre `database/sql` com `EnsureSchema(ctx)` |
| `CreateStore(ctx, displayName)` | Cria store vetorial remoto |
| `UploadDocument(ctx, UploadRequest)` | Calcula SHA-256, deduplica e envia |
| `Query(ctx, QueryRequest)` | Executa `generateContent` com ferramenta `file_search` e retorna `Citations` e `Usage` |
| `*APIError` | Erro HTTP/API com redação automática da `APIKey` |

---

## Migrations SQL

Este módulo não expõe `Migrations() fs.FS`; em vez disso, `SQLMetadataStore.EnsureSchema(ctx)` cria automaticamente a tabela `ai_filesearch_documents` (`id`, `tenant_id`, `store_name`, `remote_file_name`, `display_name`, `mime_type`, `size_bytes`, `sha256`, `status`, `metadata_json`, `created_at`, `updated_at`).

---

## Testes Offline

```bash
cd ai/filesearch/gemini && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

---


---

## Guia de Integração e Boas Práticas

O módulo `ai/filesearch/gemini` (`github.com/promovaweb/go-sdk/ai/filesearch/gemini`) segue os padrões do Promovaweb Go SDK para facilitar adoção incremental, testes offline e baixo acoplamento entre camadas.

### Operação em Produção

- **Propagação de contexto:** passe sempre um `context.Context` com timeout ou cancelamento explícito nas chamadas de I/O, rede ou subprocessos.
- **Isolamento de credenciais:** carregue tokens, chaves e DSNs de variáveis de ambiente ou cofre de segredos; nunca versione credenciais no repositório.
- **Validação na inicialização:** valide configurações e dependências logo no bootstrap da aplicação para falhar rápido antes de aceitar tráfego.
- **Observabilidade:** registre erros com `fmt.Errorf("...: %w", err)` preservando erros sentinela para checagens com `errors.Is` e `errors.As`.
- **Testes determinísticos:** execute `go vet ./...` e `go test -race ./...` em CI sem depender de serviços externos.

### Resumo de Símbolos Exportados (Extraído do Código)

- **Tipos e interfaces:** `Config`, `Option`, `Client`, `MetadataStore`, `MemoryMetadataStore`, `SQLMetadataStore`, `DocumentStatus`, `Document`, `ListFilter`, `Store`, `UploadRequest`, `UploadResult`, `QueryRequest`, `Citation`, `Usage`, `QueryResponse`, `APIError`.
- **Opções `With*`:** `WithHTTPClient`, `WithClock`.
- **Construtores e funções:** `New`, `NewMemoryMetadataStore`, `NewSQLMetadataStore`.
- **Métodos principais:** `CreateStore`, `DeleteStore`, `UploadDocument`, `ListDocuments`, `DeleteDocument`, `Query`, `SaveDocument`, `GetDocument`, `FindBySHA256`, `EnsureSchema`, `Clone`, `Error`, `Unwrap`, `Retryable`.

### Checklist de Adoção

1. Adicione o módulo com `go get github.com/promovaweb/go-sdk/ai/filesearch/gemini`.
2. Defina limites de timeout e retry compatíveis com o SLA do serviço consumidor.
3. Confirme que não há migrations SQL pendentes para este módulo.
4. Cubra o caminho feliz e o tratamento de erros com testes offline usando `GOWORK=off go test -race ./...`.

### Comandos Úteis de Verificação

```bash
cd ai/filesearch/gemini && GOWORK=off go vet ./...
cd ai/filesearch/gemini && GOWORK=off go test -race -count=1 ./...
```

### Compatibilidade com Outros Módulos do SDK

- Integra-se naturalmente com `core/doctor` para verificações de saúde no startup.
- Pode ser combinado com `runtime/events` e `infra/notify` para alertas e auditoria de falhas operacionais.
- Mantém compatibilidade com execução isolada (`GOWORK=off`) e em workspace Go (`go.work`).

---


### Notas de Manutenção

- Ao adicionar novas opções `With*` ou métodos exportados, atualize este README no mesmo PR.
- Evite dependências externas desnecessárias para manter o tempo de compilação baixo.
- Prefira interfaces pequenas e doubles em memória para testes rápidos e confiáveis.
- Mantenha mensagens de erro claras, acionáveis e em conformidade com o padrão do SDK.
- Revise periodicamente os limites de timeout, tamanho de payload e concorrência.

---

## Licença

Licença MIT. Consulte o arquivo `LICENSE` na raiz do repositório.
