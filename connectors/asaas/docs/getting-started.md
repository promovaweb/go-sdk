# Primeiros passos

Este guia mostra como instalar o módulo, configurar o Sandbox do Asaas
e executar o ciclo completo de um cliente.

## Instalação

O pacote exige Go 1.26.0 ou superior:

```bash
go get github.com/promovaweb/go-sdk/connectors/asaas
```

## Variáveis de ambiente

Para começar no Sandbox, exporte sua chave de homologação (`$aact_hmlg_...`) e
selecione o ambiente:

```bash
export ASAAS_API_KEY="sua-chave-de-sandbox"
export ASAAS_ENVIRONMENT="sandbox"
```

## Primeiro exemplo

```go
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/promovaweb/go-sdk/connectors/asaas"
)

func main() {
	client, err := asaas.NewClientFromEnv(
		asaas.WithApplicationName("minha-aplicacao/1.0"),
		asaas.WithMaxConcurrentGETs(asaas.DefaultMaxConcurrentGETs),
	)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	ctx := context.Background()
	customer, _, err := client.Customers.Create(ctx, asaas.CustomerCreate{
		Name:                 "Maria Silva",
		CPFCNPJ:              "12345678909",
		Email:                new("maria@example.com"),
		NotificationDisabled: new(false),
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Println("Cliente criado:", customer.ID)
}
```

## Próximos passos

- [Autenticação](authentication.md)
- [Transporte HTTP, retries e limites](http.md)
- [Erros](errors.md)
- [Testes e servidor falso](testing.md)
