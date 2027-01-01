# Connector Todoist (`connectors/todoist`)

O connector Todoist integra a API do Todoist em Go com zero dependências
externas (stdlib pura), cobrindo tarefas, projetos, seções, comentários,
etiquetas, lembretes, pastas, workspaces, templates, anexos, billing, usuário,
OAuth 2.0, Sync API e webhooks.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/connectors/todoist
```

## Uso do cliente (`connectors/todoist`)

O pacote `todoist` suporta autenticação via Personal API Token ou OAuth 2.0,
retry com backoff, rate limit, paginação com iteradores (`iter.Seq2`), upload
de arquivos e verificação de webhooks (`VerifyWebhook`).

```go
package main

import (
	"context"
	"fmt"
	"log"

	todoist "github.com/promovaweb/go-sdk/connectors/todoist"
)

func main() {
	client, err := todoist.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	task, _, err := client.Tasks.Get(context.Background(), "task-123")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(task.ID, task.Content)
}
```

### Variáveis de ambiente

- `TODOIST_API_TOKEN`: Personal API Token ou token de acesso OAuth 2.0.
- `TODOIST_BASE_URL`: sobrescreve a URL base da API.
- `TODOIST_TIMEOUT`: sobrescreve o timeout por tentativa (formato `time.ParseDuration`, como `30s`).

### Testes offline com `todoisttest`

Use `github.com/promovaweb/go-sdk/connectors/todoist/todoisttest` para subir um
servidor HTTP falso em memória e testar fluxos do cliente sem chamar a API real
do Todoist. Exemplos executáveis ficam em `examples/basic`, `examples/oauth2` e
`examples/webhook`.

## Verificação

```bash
cd connectors/todoist && go vet ./... && go test -race ./...
```
