# Primeiros passos

## Requisitos e instalação

O pacote exige Go 1.26.0 ou mais novo e não traz dependências externas.

```bash
go get github.com/promovaweb/go-sdk/connectors/hubspot@latest
```

## Criar o cliente

Existem duas formas de criar um `*hubspot.Client`.

### Pelo ambiente com `NewClientFromEnv`

Use `NewClientFromEnv` quando a aplicação recebe credenciais por variáveis de ambiente (`HUBSPOT_API_KEY`, `HUBSPOT_BASE_URL`, `HUBSPOT_TIMEOUT`).

```bash
export HUBSPOT_API_KEY="sua-chave"
```

```go
client, err := hubspot.NewClientFromEnv()
if err != nil {
	return err
}
```

Se `HUBSPOT_API_KEY` estiver vazia e você não passar `WithAuth`, `NewClientFromEnv` devolve `hubspot.ErrMissingCredentials`. Qualquer opção passada a `NewClientFromEnv` vence a variável equivalente.

### Com opções explícitas em `NewClient`

Use `NewClient` quando a configuração vem de arquivo, flag ou gerenciador de segredos. Ele não lê o ambiente.

```go
client, err := hubspot.NewClient(
	hubspot.WithAuth(hubspot.BearerAuth(hubspot.NewSecret(apiKey))),
	hubspot.WithTimeout(15*time.Second),
)
if err != nil {
	return err
}
```

## Primeira chamada

Os recursos ficam em campos do cliente. `client.Customers` expõe `Get`, `List`, `All`, `Create`, `Update` e `Delete`. Toda chamada recebe `context.Context` como primeiro parâmetro e devolve também `*hubspot.Response` (`StatusCode`, `Header`, `RequestID`).

```go
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	hubspot "github.com/promovaweb/go-sdk/connectors/hubspot"
)

// main runs the example program.
func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	client, err := hubspot.NewClientFromEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	created, resp, err := client.Customers.Create(ctx, hubspot.CustomerCreate{
		Name:  "Ada Lovelace",
		Email: "ada@hubspot.example",
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Printf("criado %s (status=%d, request_id=%s)\n", created.ID, resp.StatusCode, resp.RequestID)
}
```

Um fluxo completo com criação, atualização, listagem e remoção está em `examples/basic/main.go`.

## Próximos passos

- Métodos de autenticação e rotação de chaves: [authentication.md](authentication.md).
- Todas as opções e variáveis: [configuration.md](configuration.md).
- Tratamento de erros e retries: [errors.md](errors.md) e [http.md](http.md).
