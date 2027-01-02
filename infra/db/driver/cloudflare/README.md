# `db/driver/cloudflare` — Driver `database/sql` e Cliente HTTP para Cloudflare D1

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/infra/db/driver/cloudflare.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/infra/db/driver/cloudflare)

O submódulo `db/driver/cloudflare` implementa um driver `database/sql/driver` e um cliente HTTP para o **Cloudflare D1** (`POST /accounts/{account_id}/d1/database/{database_id}/query`), construído **exclusivamente com a biblioteca padrão do Go** (zero CGO e zero dependências externas).

Ele é 100% compatível com `sql.OpenDB(connector)` e com `db.NewMigrator`, preservando a ordem das colunas retornadas pelo D1, redigindo automaticamente o `APIToken` em qualquer erro retornado e suportando uso concorrente seguro em pools `*sql.DB`.

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/infra/db/driver/cloudflare
```

- **Módulo:** `github.com/promovaweb/go-sdk/infra/db/driver/cloudflare`
- **Versão mínima do Go:** `go 1.27`
- **Dependências externas:** nenhuma (biblioteca padrão pura do Go, zero CGO).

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

## Uso com `cloudflare.OpenDB` e `db.NewMigrator`

```go
package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/promovaweb/go-sdk/infra/db"
	"github.com/promovaweb/go-sdk/infra/db/driver/cloudflare"
)

func main() {
	ctx := context.Background()

	conn, err := cloudflare.OpenDB(cloudflare.Config{
		AccountID:  os.Getenv("CF_ACCOUNT_ID"),
		DatabaseID: os.Getenv("CF_D1_DATABASE_ID"),
		APIToken:   os.Getenv("CF_API_TOKEN"),
	})
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		_ = conn.Close()
	}()

	if err := db.HealthCheck(ctx, conn, 5*time.Second); err != nil {
		log.Fatal(err)
	}

	migrator, err := db.NewMigrator(conn, db.WithTableName("schema_migrations"))
	if err != nil {
		log.Fatal(err)
	}

	migrations := []db.Migration{
		{
			Version: "001",
			Name:    "create_users",
			UpSQL:   "CREATE TABLE IF NOT EXISTS users (id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT NOT NULL)",
			DownSQL: "DROP TABLE IF EXISTS users",
		},
		{
			Version: "002",
			Name:    "seed_admin",
			UpFunc: func(txCtx context.Context, tx *sql.Tx) error {
				_, err := tx.ExecContext(txCtx, "INSERT INTO users (name) VALUES (?)", "Admin")
				return err
			},
			DownFunc: func(txCtx context.Context, tx *sql.Tx) error {
				_, err := tx.ExecContext(txCtx, "DELETE FROM users WHERE name = ?", "Admin")
				return err
			},
		},
	}

	applied, err := migrator.Up(ctx, migrations)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Migrações aplicadas no Cloudflare D1: %d\n", applied)
}
```

---

## Uso Direto do Cliente HTTP (`Client.Query`)

```go
client, err := cloudflare.NewClient(cloudflare.Config{
	AccountID:  os.Getenv("CF_ACCOUNT_ID"),
	DatabaseID: os.Getenv("CF_D1_DATABASE_ID"),
	APIToken:   os.Getenv("CF_API_TOKEN"),
})
if err != nil {
	log.Fatal(err)
}

res, err := client.Query(ctx, "INSERT INTO users (name) VALUES (?)", "Ana")
if err != nil {
	log.Fatal(err)
}
fmt.Printf("changes=%d last_row_id=%d\n", res.Meta.Changes, res.Meta.LastRowID)
```

---

## Comportamento de Transações na API REST do D1

A API HTTP REST do Cloudflare D1 (`/d1/database/{database_id}/query`) é *stateless* e executa cada instrução em modo autocommit, rejeitando instruções explícitas `BEGIN TRANSACTION` / `COMMIT` / `ROLLBACK` entre chamadas HTTP distintas.

Para manter compatibilidade total com `db.Migrator`, `db.WithTx` e o pacote padrão `database/sql`:

- `BeginTx` inicia um manipulador de transação lógico na conexão.
- `tx.ExecContext` e `tx.QueryContext` enviam as instruções diretamente ao endpoint `/query`, devolvendo imediatamente `RowsAffected`, `LastInsertId` e resultados de leitura.
- `Commit` e `Rollback` finalizam o ciclo lógico da transação sem emitir comandos SQL inválidos para a API REST (sem rollback remoto de instruções já enviadas em requisições HTTP anteriores).

---

## Referência da API

### Configuração e Construtores

- **`Config`**
  - `AccountID string`: identificador da conta Cloudflare (obrigatório).
  - `DatabaseID string`: UUID do banco Cloudflare D1 (obrigatório).
  - `APIToken string`: token Bearer da Cloudflare com permissão de acesso ao D1 (obrigatório; sempre redigido em erros).
  - `BaseURL string`: URL base da API (padrão `DefaultBaseURL`, `"https://api.cloudflare.com/client/v4"`).
  - `HTTPClient *http.Client`: cliente HTTP opcional (padrão com timeout de `30s`).
- **`NewClient(cfg Config) (*Client, error)`**: valida `cfg` e cria um cliente HTTP thread-safe para o D1.
- **`NewConnector(cfg Config) (*Connector, error)`**: valida `cfg` e retorna um `driver.Connector` pronto para `sql.OpenDB`.
- **`OpenDB(cfg Config) (*sql.DB, error)`**: cria o conector e devolve `*sql.DB` pronto para uso.

### Cliente e Resultados

- **`(c *Client) Query(ctx context.Context, query string, params ...any) (*QueryResult, error)`**: envia `POST /accounts/{account_id}/d1/database/{database_id}/query` com `{"sql": ..., "params": [...]}` e `Authorization: Bearer <token>`.
- **`QueryResult`**
  - `Columns []string`: nomes das colunas na ordem exata retornada pelo D1.
  - `Results []map[string]any`: linhas decodificadas como mapas coluna-valor.
  - `Meta QueryMeta`: metadados (`Changes`, `LastRowID`, `Duration`, `ServedBy`, `ChangedDB`, `SizeAfter`, `RowsRead`, `RowsWritten`).
  - `Success bool`: indica se a execução foi bem-sucedida.

### Driver `database/sql/driver`

- **`Connector`**: implementa `driver.Connector` (`Connect`, `Driver`) e expõe `Client() *Client`.
- **`Driver`**: implementa `driver.Driver`.
- **`Conn`**: implementa `driver.Conn`, `driver.ConnBeginTx`, `driver.ConnPrepareContext`, `driver.ExecerContext`, `driver.QueryerContext`, `driver.Pinger`, `driver.NamedValueChecker`, `driver.SessionResetter` e `driver.Validator`.

### Erros

- `ErrInvalidConfig`: campos obrigatórios (`AccountID`, `DatabaseID` ou `APIToken`) ausentes.
- `ErrClosed`: operação tentada em conexão ou statement encerrado.
- `ErrTxDone`: `Commit` ou `Rollback` chamado após o encerramento da transação.
- `ErrTxActive`: `Begin`/`BeginTx` chamado com outra transação ativa na mesma conexão.
- `*APIError`: erro da API Cloudflare D1 (`StatusCode`, `Code`, `Message`, `Endpoint`), com o valor de `APIToken` sempre substituído por `[REDACTED]`.

---

## Licença

Consulte o arquivo `LICENSE` na raiz do repositório (Licença MIT).

