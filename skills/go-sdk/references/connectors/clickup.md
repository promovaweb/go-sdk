# Connector ClickUp (`connectors/clickup`)

O connector ClickUp integra as APIs v2 e v3 do ClickUp em Go com zero
dependências externas (stdlib pura), cobrindo workspaces, spaces, folders,
lists, tasks, comentários, checklists, tags, custom fields, time tracking,
goals, views, webhooks, docs, chat, ACLs, audit logs e anexos.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/connectors/clickup
```

## Uso do cliente (`connectors/clickup`)

O pacote `clickup` suporta autenticação via Personal API Token ou OAuth 2.0,
retry com backoff, rate limit, paginação com iteradores (`iter.Seq2`), upload
de anexos e verificação de webhooks (`VerifyWebhook`).

```go
package main

import (
	"context"
	"fmt"
	"log"

	clickup "github.com/promovaweb/go-sdk/connectors/clickup"
)

func main() {
	client, err := clickup.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	task, _, err := client.Tasks.Get(context.Background(), "task-123", nil)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(task.Name, task.Status.Status)
}
```

### Variáveis de ambiente

- `CLICKUP_PERSONAL_TOKEN`: Personal API Token (`pk_...`).
- `CLICKUP_OAUTH_TOKEN`: token de acesso OAuth 2.0 (não combine com `CLICKUP_PERSONAL_TOKEN`).
- `CLICKUP_BASE_URL`: sobrescreve a URL base da API.
- `CLICKUP_TIMEOUT`: sobrescreve o timeout por tentativa (formato `time.ParseDuration`, como `30s`).

### Testes offline com `clickuptest`

Use `github.com/promovaweb/go-sdk/connectors/clickup/clickuptest` para subir um
servidor HTTP falso em memória e testar fluxos do cliente sem chamar a API real
do ClickUp. Exemplos executáveis ficam em `examples/basic`, `examples/oauth2` e
`examples/webhook`.

## Verificação

```bash
cd connectors/clickup && go vet ./... && go test -race ./...
```
