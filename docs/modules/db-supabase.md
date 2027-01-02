# `infra/db/driver/supabase`

Driver Supabase para o **Promovaweb Go SDK**. Oferece acesso tanto via **API REST PostgREST** (`Client`, `QueryBuilder`, `RPC`, `WithUserJWT`) quanto via **conexão Postgres direta** (`postgres.go`) para uso com `database/sql` e `infra/db.Migrator`.

## Visão Geral e Casos de Uso

Use `infra/db/driver/supabase` quando você precisa de:

- Operações CRUD e `RPC` em Go puro contra o PostgREST do Supabase.
- Propagação de JWT do usuário (`WithUserJWT`) para respeitar políticas de **Row Level Security (RLS)**.
- Conexão Postgres direta quando precisar de transações longas e `infra/db.Migrator`.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/infra/db/driver/supabase
```

Nenhuma dependência nativa de sistema é necessária para o cliente PostgREST.

## Exemplos Completos de Código em Go

### 1. CRUD via PostgREST com `Client` e `WithUserJWT`

```go
package main

import (
	"context"
	"os"

	"github.com/promovaweb/go-sdk/infra/db/driver/supabase"
)

type Task struct {
	ID    string `json:"id,omitempty"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

func createAndFetchTask(ctx context.Context, userJWT string) ([]Task, error) {
	client, err := supabase.NewClient(
		supabase.APIConfig{
			URL:    os.Getenv("SUPABASE_URL"),
			APIKey: os.Getenv("SUPABASE_ANON_KEY"),
		},
		supabase.WithSchema("public"),
	)
	if err != nil {
		return nil, err
	}

	userClient := client.WithUserJWT(userJWT)
	var created []Task
	if err := userClient.Insert(ctx, "tasks", Task{Title: "Revisar docs"}, &created); err != nil {
		return nil, err
	}

	var tasks []Task
	err = userClient.From("tasks").Eq("done", "false").Execute(ctx, &tasks)
	return tasks, err
}
```

### 2. Chamando uma função SQL via `RPC`

```go
package main

import (
	"context"

	"github.com/promovaweb/go-sdk/infra/db/driver/supabase"
)

func computeSummary(ctx context.Context, client *supabase.Client, tenantID string) (map[string]any, error) {
	var out map[string]any
	err := client.RPC(ctx, "tenant_summary", map[string]any{"p_tenant_id": tenantID}, &out)
	return out, err
}
```

## Referência Completa da API

### Tipos principais

- `APIConfig`: configuração da API Supabase (`URL`, `APIKey`).
- `Option`: opção funcional para `NewClient`.
- `Client`: cliente PostgREST com suporte a `WithUserJWT`, `From`, `Insert`, `Update`, `Delete` e `RPC`.
- `QueryBuilder`: construtor fluente de filtros PostgREST.

### Opções

- `WithHTTPClient(hc *http.Client) Option`
- `WithSchema(schema string) Option`
- `WithBearerToken(token string) Option`
- `WithTimeout(d time.Duration) Option`

### Métodos de `Client`

- `NewClient(cfg APIConfig, opts ...Option) (*Client, error)`
- `(c *Client) WithUserJWT(token string) *Client`
- `(c *Client) From(table string) *QueryBuilder`
- `(c *Client) Insert(ctx context.Context, table string, body any, out any) error`
- `(c *Client) Update(ctx context.Context, table string, filters map[string]string, body any, out any) error`
- `(c *Client) Delete(ctx context.Context, table string, filters map[string]string) error`
- `(c *Client) RPC(ctx context.Context, fn string, params any, out any) error`

## Testes Offline

A suíte do driver testa validação de configuração, queries, erros PostgREST e propagação de JWT com servidor HTTP simulado:

```bash
go test -race ./infra/db/driver/supabase/...
```

## Links Relacionados

- Núcleo `infra/db`: [`db.md`](db.md)
- Storage Supabase: [`storage-supabase.md`](storage-supabase.md)
- Fila Supabase: [`queue-supabase.md`](queue-supabase.md)
