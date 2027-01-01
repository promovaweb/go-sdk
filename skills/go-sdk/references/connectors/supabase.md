# Connector Supabase (`connectors/supabase`)

O connector Supabase integra as APIs do Supabase em Go com zero dependências
externas (stdlib pura), oferecendo clientes isolados para a Management API
(`ManagementClient`), filas PGMQ (`QueuesClient`) e invocação de Edge Functions
(`FunctionsClient`).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/connectors/supabase
```

## Uso do cliente (`connectors/supabase`)

Cada superfície de API possui seu próprio cliente e transporte isolado, para
que credenciais de conta (Personal Access Token ou OAuth 2.0) e chaves de
projeto (`sb_secret_` ou `sb_publishable_`) nunca sejam compartilhadas. O pacote
inclui retry com backoff, leitura de rate limit, redação de segredos e suporte
a OAuth 2.0.

```go
package main

import (
	"context"
	"fmt"
	"log"

	supabase "github.com/promovaweb/go-sdk/connectors/supabase"
)

func main() {
	client, err := supabase.NewManagementClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	projects, _, err := client.Projects.List(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	for _, p := range projects {
		fmt.Println(p.ID, p.Name)
	}
}
```

### Variáveis de ambiente

- `SUPABASE_ACCESS_TOKEN`: Personal Access Token usado pelo `ManagementClient`.
- `SUPABASE_MANAGEMENT_BASE_URL`: sobrescreve a URL base da Management API.
- `SUPABASE_PROJECT_URL`: URL do projeto Supabase (Cloud ou self-hosted), usada por `QueuesClient` e `FunctionsClient`.
- `SUPABASE_API_KEY`: chave de API do projeto (`sb_secret_` ou `sb_publishable_`).
- `SUPABASE_USER_TOKEN`: JWT opcional de usuário do Supabase Auth.
- `SUPABASE_TIMEOUT`: sobrescreve o timeout por tentativa (formato `time.ParseDuration`, como `30s`).

### Testes offline com `supabasetest`

Use `github.com/promovaweb/go-sdk/connectors/supabase/supabasetest` para subir
um servidor HTTP falso em memória e testar fluxos do cliente sem chamar a API
real do Supabase. Exemplos executáveis ficam em `examples/basic` e
`examples/oauth2`.

## Verificação

```bash
cd connectors/supabase && go vet ./... && go test -race ./...
```
