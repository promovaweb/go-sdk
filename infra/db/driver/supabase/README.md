# `db/driver/supabase` — Supabase em Go Puro (Postgres/Pooler + Data API PostgREST)

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/infra/db/driver/supabase.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/infra/db/driver/supabase)

O submódulo `db/driver/supabase` oferece suporte completo ao **Supabase** nos dois modos oficiais, construído **exclusivamente com a biblioteca padrão do Go** (zero CGO e zero dependências externas):

1. **Postgres direto e Supavisor Pooler (`PostgresConfig`, `OpenPostgres`):** montagem segura de DSN com escaping de usuário/senha, `sslmode=require` por padrão, `RedactedDSN()` para logs seguros e suporte a `ModeDirect` (`5432`), `ModeSessionPooler` (`5432`) e `ModeTransactionPooler` (`6543`, habilitando automaticamente protocolo simples para PgBouncer/Supavisor). Compatível com `pgx`, `lib/pq` e `db.Migrator`.
2. **Supabase Data API / PostgREST (`Client`, `QueryBuilder`):** cliente HTTP em `net/http` puro com headers `apikey`, `Authorization: Bearer`, `Accept-Profile` e `Content-Profile`, suporte a `From`/`Select`/filtros/`Order`/`Limit`/`Offset`, `Insert`, `Update`, `Delete`, `RPC`, autenticação por usuário via `WithUserJWT` (Row Level Security) e `APIError` com redação automática de segredos.

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/infra/db/driver/supabase
```

- **Módulo:** `github.com/promovaweb/go-sdk/infra/db/driver/supabase`
- **Versão mínima do Go:** `go 1.27`
- **Dependências externas:** nenhuma (biblioteca padrão pura do Go).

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

## Modo 1: Postgres Direto, Supavisor Pooler e `db.NewMigrator`

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	// Registre o driver Postgres da sua aplicação (ex.: pgx/v5/stdlib ou lib/pq).
	// _ "github.com/jackc/pgx/v5/stdlib"

	"github.com/promovaweb/go-sdk/infra/db"
	"github.com/promovaweb/go-sdk/infra/db/driver/supabase"
)

func main() {
	cfg := supabase.PostgresConfig{
		Mode:            supabase.ModeTransactionPooler,
		ProjectRef:      os.Getenv("SUPABASE_PROJECT_REF"),
		PoolerHost:      os.Getenv("SUPABASE_POOLER_HOST"),
		Password:        os.Getenv("SUPABASE_DB_PASSWORD"),
		ApplicationName: "billing-service",
	}

	// Seguro para registrar em logs: mascara a senha com REDACTED.
	log.Printf("Conectando ao Supabase Postgres: %s", cfg.RedactedDSN())

	conn, err := supabase.OpenPostgres("pgx", cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	// Integração direta com db.NewMigrator (para DDL/migrações, prefira ModeDirect ou ModeSessionPooler).
	migrator, err := db.NewMigrator(conn)
	if err != nil {
		log.Fatal(err)
	}

	applied, err := migrator.Up(context.Background(), []db.Migration{
		{
			Version: "001",
			Name:    "create_orders",
			UpSQL:   "CREATE TABLE IF NOT EXISTS orders (id TEXT PRIMARY KEY, status TEXT NOT NULL)",
			DownSQL: "DROP TABLE IF EXISTS orders",
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Migrações aplicadas: %d\n", applied)
}
```

---

## Modo 2: Data API (PostgREST) e Row Level Security (RLS)

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/promovaweb/go-sdk/infra/db/driver/supabase"
)

type Order struct {
	ID     string `json:"id,omitempty"`
	Status string `json:"status"`
	Total  int    `json:"total"`
}

func main() {
	ctx := context.Background()

	client, err := supabase.NewClient(
		supabase.APIConfig{
			ProjectRef: os.Getenv("SUPABASE_PROJECT_REF"),
			APIKey:     os.Getenv("SUPABASE_ANON_KEY"),
		},
		supabase.WithSchema("public"),
	)
	if err != nil {
		log.Fatal(err)
	}

	// Cria cópia leve autenticada com o JWT do usuário final para respeitar políticas de RLS.
	userClient := client.WithUserJWT(os.Getenv("USER_ACCESS_TOKEN"))

	// Consulta com QueryBuilder.
	var orders []Order
	err = userClient.From("orders").
		Select("id,status,total").
		Eq("status", "paid").
		Gte("total", "1000").
		Order("total", true).
		Limit(20).
		Execute(ctx, &orders)
	if err != nil {
		log.Fatal(err)
	}

	// Inserção com Prefer: return=representation.
	var created []Order
	if err := userClient.Insert(ctx, "orders", Order{Status: "pending", Total: 2500}, &created); err != nil {
		log.Fatal(err)
	}

	// Atualização fail-closed (exige filtros).
	var updated []Order
	err = userClient.Update(ctx, "orders", map[string]string{"id": created[0].ID}, map[string]any{"status": "paid"}, &updated)
	if err != nil {
		log.Fatal(err)
	}

	// Remoção fail-closed (exige filtros).
	if err := userClient.Delete(ctx, "orders", map[string]string{"id": created[0].ID}); err != nil {
		log.Fatal(err)
	}

	// Chamada RPC (POST /rest/v1/rpc/<fn>).
	var stats map[string]any
	if err := userClient.RPC(ctx, "order_summary", map[string]any{"days": 30}, &stats); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Pedidos: %d | Resumo RPC: %+v\n", len(orders), stats)
}
```

---

## Referência da API

### Postgres Direto e Supavisor Pooler

- **`ConnectionMode`**: modo de conexão ao Postgres do Supabase.
  - `ModeDirect`: conecta em `db.<project_ref>.supabase.co:5432`.
  - `ModeSessionPooler`: conecta em `<pooler_host>:5432`.
  - `ModeTransactionPooler`: conecta em `<pooler_host>:6543` com `default_query_exec_mode=simple_protocol` e `prefer_simple_protocol=true`.
- **`PostgresConfig`**:
  - `Mode ConnectionMode`: modo de conexão (padrão `ModeDirect`).
  - `ProjectRef string`: identificador do projeto Supabase.
  - `PoolerHost string`: hostname do Supavisor Pooler.
  - `Port int`: sobrescreve a porta padrão (`5432` ou `6543`).
  - `User string`: usuário Postgres (padrão `"postgres"` no modo direto ou `"postgres.<project_ref>"` nos modos pooler).
  - `Password string`: senha do banco (obrigatória).
  - `Database string`: nome do banco (padrão `"postgres"`).
  - `SSLMode string`: modo SSL (padrão `"require"`).
  - `ApplicationName string`: valor opcional de `application_name`.
  - `Params map[string]string`: parâmetros adicionais na query string.
- **`(c PostgresConfig) BuildDSN() (string, error)`**: valida e monta a URI Postgres com escaping seguro de usuário e senha.
- **`(c PostgresConfig) RedactedDSN() string`**: retorna a URI Postgres com a senha substituída por `REDACTED`.
- **`OpenPostgres(driverName string, cfg PostgresConfig) (*sql.DB, error)`**: monta a DSN e abre `*sql.DB` com o driver informado, redigindo a senha em caso de erro.

### Data API / PostgREST

- **`APIConfig`**:
  - `ProjectURL string`: URL base do projeto (ex.: `"https://<ref>.supabase.co"`).
  - `ProjectRef string`: alternativa a `ProjectURL` (converte para `"https://<ref>.supabase.co"`).
  - `APIKey string`: chave `anon` ou `service_role` (obrigatória).
  - `BearerToken string`: token JWT opcional (padrão utiliza `APIKey`).
  - `Schema string`: schema alvo enviado em `Accept-Profile` e `Content-Profile` (padrão `"public"`).
  - `HTTPClient *http.Client`: cliente HTTP opcional (padrão com timeout de `30s`).
- **`NewClient(cfg APIConfig, opts ...Option) (*Client, error)`**: valida a configuração e cria o cliente seguro para uso concorrente.
- **Opções (`Option`)**:
  - `WithHTTPClient(hc *http.Client)`: injeta um `*http.Client` customizado.
  - `WithSchema(schema string)`: define o schema Postgres.
  - `WithBearerToken(token string)`: define o Bearer token inicial.
  - `WithTimeout(d time.Duration)`: ajusta o timeout do cliente HTTP.
- **`(c *Client) WithUserJWT(token string) *Client`**: retorna cópia leve autenticada com o JWT do usuário final para RLS.
- **`(c *Client) From(table string) *QueryBuilder`**: inicia uma consulta `SELECT` encadeável.
  - `Select(cols string)`: define a projeção de colunas.
  - `Eq(col, val string)`, `Neq`, `Gt`, `Gte`, `Lt`, `Lte`: filtros PostgREST.
  - `Order(col string, desc bool)`: ordenação ascendente ou descendente.
  - `Limit(n int)` e `Offset(n int)`: paginação.
  - `Execute(ctx context.Context, out any) error`: executa `GET /rest/v1/<table>` e decodifica o JSON em `out`.
- **`(c *Client) Insert(ctx context.Context, table string, body any, out any) error`**: envia `POST /rest/v1/<table>` com `Prefer: return=representation`.
- **`(c *Client) Update(ctx context.Context, table string, filters map[string]string, body any, out any) error`**: envia `PATCH /rest/v1/<table>` exigindo filtros (fail-closed).
- **`(c *Client) Delete(ctx context.Context, table string, filters map[string]string) error`**: envia `DELETE /rest/v1/<table>` exigindo filtros (fail-closed).
- **`(c *Client) RPC(ctx context.Context, fn string, params any, out any) error`**: invoca `POST /rest/v1/rpc/<fn>`.

### Erros Exportados

- **`*APIError`**: erro estruturado de respostas HTTP `>= 400` (`StatusCode`, `Code`, `Message`, `Details`, `Hint`, `Body`) com redação automática de `APIKey` e `BearerToken`.
- **Sentinelas Postgres**: `ErrMissingProjectRef`, `ErrMissingPoolerHost`, `ErrMissingPassword`, `ErrInvalidMode`, `ErrMissingDriverName`.
- **Sentinelas Data API**: `ErrMissingProjectURL`, `ErrInvalidProjectURL`, `ErrMissingAPIKey`, `ErrMissingTable`, `ErrMissingFunction`, `ErrMissingFilters`.

---

## Licença

Consulte o arquivo `LICENSE` na raiz do repositório (Licença MIT).

