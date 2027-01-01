# Connector n8n (`connectors/n8n`)

O connector n8n integra a Public API do n8n e o disparo de webhooks em Go com
zero dependências externas, usando apenas a biblioteca padrão.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/connectors/n8n
```

## Cliente Go (`connectors/n8n`)

O pacote `n8n` cobre workflows, execuções, credenciais, tags, projetos,
usuários, variáveis, tabelas de dados, pacotes da comunidade, controle de
versão, auditoria, insights, webhooks e recursos enterprise, com paginação
automática, retry com backoff, rate limit, idempotência e proteção de segredos
(`Secret`).

```go
package main

import (
	"context"
	"fmt"
	"log"

	n8n "github.com/promovaweb/go-sdk/connectors/n8n"
)

func main() {
	client, err := n8n.NewClient(
		n8n.WithBaseURL("https://n8n.example.com"),
		n8n.WithAPIKey(n8n.NewSecret("n8n_api_...")),
	)
	if err != nil {
		log.Fatal(err)
	}

	page, _, err := client.Workflows.List(context.Background(), n8n.WorkflowListOptions{})
	if err != nil {
		log.Fatal(err)
	}
	for _, wf := range page.Data {
		fmt.Println(wf.ID, wf.Name)
	}
}
```

Para disparar webhooks de produção ou teste sem enviar a chave da Public API,
use `client.Webhooks.Call` com autenticação própria do webhook
(`WebhookAuthHeader`, `WebhookAuthBasic` ou `WebhookAuthJWT`).

Para testes 100% offline sem acessar uma instância real do n8n, use o pacote
auxiliar `github.com/promovaweb/go-sdk/connectors/n8n/n8ntest`, que fornece um
servidor HTTP em memória compatível com os endpoints da API.

## Verificação

Execute sempre `go vet ./...` e `go test -race ./...` em `connectors/n8n`.
Todos os testes rodam 100% offline sem chamadas de rede nem leitura de
credenciais locais.
