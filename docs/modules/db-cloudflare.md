# `infra/db/driver/cloudflare`

Driver Cloudflare D1 para o **Promovaweb Go SDK**. Implementa `database/sql/driver` sobre a API REST do Cloudflare D1, permitindo usar `*sql.DB` e `infra/db.Migrator` diretamente contra bancos SQLite distribuídos na edge.

## Visão Geral e Casos de Uso

Use `infra/db/driver/cloudflare` quando você precisa de:

- Conectar aplicações Go em servidores tradicionais ou containers ao **Cloudflare D1**.
- Reaproveitar `infra/db.Migrator`, `infra/db.WithTx` e `infra/db.HealthCheck` sobre D1.
- Erros `APIError` com **mascaramento automático do `APIToken`** em mensagens e logs.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/infra/db/driver/cloudflare
```

Nenhuma dependência nativa de sistema é necessária (Go puro + HTTP).

## Exemplos Completos de Código em Go

### 1. Abrindo `*sql.DB` com `OpenDB` e aplicando migrations

```go
package main

import (
	"context"
	"log"
	"os"

	"github.com/promovaweb/go-sdk/infra/db"
	"github.com/promovaweb/go-sdk/infra/db/driver/cloudflare"
)

func main() {
	ctx := context.Background()
	conn, err := cloudflare.OpenDB(cloudflare.Config{
		AccountID:  os.Getenv("CLOUDFLARE_ACCOUNT_ID"),
		DatabaseID: os.Getenv("CLOUDFLARE_D1_DATABASE_ID"),
		APIToken:   os.Getenv("CLOUDFLARE_API_TOKEN"),
	})
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	migrator, err := db.NewMigrator(conn)
	if err != nil {
		log.Fatal(err)
	}
	applied, err := migrator.Up(ctx, []db.Migration{
		{
			Version: "001_init",
			Up:      `CREATE TABLE IF NOT EXISTS items (id TEXT PRIMARY KEY, title TEXT NOT NULL);`,
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("migrations D1 aplicadas: %d", applied)
}
```

### 2. Usando `Client.Query` diretamente para inspeção e metadados

```go
package main

import (
	"context"
	"log"

	"github.com/promovaweb/go-sdk/infra/db/driver/cloudflare"
)

func listItems(ctx context.Context, cfg cloudflare.Config) error {
	client, err := cloudflare.NewClient(cfg)
	if err != nil {
		return err
	}

	res, err := client.Query(ctx, "SELECT id, title FROM items WHERE status = ?", "active")
	if err != nil {
		return err
	}
	log.Printf("retornadas %d linhas (colunas: %v)", len(res.Rows), res.Columns)
	return nil
}
```

## Referência Completa da API

### Tipos principais

- `Config`: credenciais e configuração (`AccountID`, `DatabaseID`, `APIToken`, URL base e cliente HTTP opcional).
- `Client`: cliente HTTP para queries REST no Cloudflare D1.
- `Connector`: implementa `database/sql/driver.Connector`.
- `Driver`: implementa `database/sql/driver.Driver`.
- `Conn`: implementa `database/sql/driver.Conn`, `Ping` e `PrepareContext`.
- `QueryResult`: contém `Columns`, `Rows`, `Values` e `Meta`.
- `QueryMeta`: metadados de execução retornados pelo D1.
- `APIError`: erro estruturado com redaction automática de `APIToken`.

### Funções e Métodos

- `NewClient(cfg Config) (*Client, error)`
- `(c *Client) Query(ctx context.Context, query string, params ...any) (*QueryResult, error)`
- `NewConnector(cfg Config) (*Connector, error)`
- `OpenDB(cfg Config) (*sql.DB, error)`
- `(c *Connector) Connect(ctx context.Context) (driver.Conn, error)`
- `(c *Connector) Driver() driver.Driver`
- `(c *Connector) Client() *Client`

## Testes Offline

Os testes usam `httptest.Server` e `roundTripFunc` para validar validação de config, `Ping`/`Exec`/`Query`/`Scan`, `BeginTx` (commit/rollback), redaction de token e segurança concorrente:

```bash
go test -race ./infra/db/driver/cloudflare/...
```

## Links Relacionados

- Núcleo `infra/db`: [`db.md`](db.md)
- Driver Supabase: [`db-supabase.md`](db-supabase.md)
