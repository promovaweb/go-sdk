# `db/driver/cloudflare` — Guia Técnico

Este guia descreve a arquitetura interna do submódulo `github.com/promovaweb/go-sdk/infra/db/driver/cloudflare`, um driver `database/sql/driver` e cliente HTTP em Go puro (`go 1.27`, zero CGO e zero dependências externas) para o **Cloudflare D1**.

---

## Arquitetura e Endpoint REST

O submódulo é dividido em duas camadas independentes:

1. **Cliente HTTP (`Client` em `client.go`):** imutável e seguro para uso concorrente. Encapsula a serialização JSON, autenticação Bearer, interpretação de erros da Cloudflare e decodificação ordenada dos resultados.
2. **Driver `database/sql/driver` (`Connector`, `Driver`, `Conn` em `driver.go`):** conecta o pool `*sql.DB` diretamente ao `Client` via `sql.OpenDB(connector)`.

Todas as consultas são enviadas para:

- `POST {BaseURL}/accounts/{account_id}/d1/database/{database_id}/query`
- Headers: `Authorization: Bearer <APIToken>`, `Content-Type: application/json`, `Accept: application/json`
- Payload: `{"sql": "...", "params": [...]}`

---

## Decodificação de Resultados e Ordem das Colunas

O endpoint `/query` do Cloudflare D1 retorna cada linha como um objeto JSON em `result[0].results`. Em Go, decodificar objetos JSON diretamente em `map[string]any` descartaria a ordem das chaves, quebrando chamadas posicionais como `rows.Scan(&col1, &col2, &col3)`.

Para evitar esse problema:

- Cada objeto de linha é decodificado via `json.NewDecoder` com `UseNumber()`, percorrendo os tokens na ordem exata do payload JSON.
- A ordem das chaves é preservada em `QueryResult.Columns` e usada para preencher a matriz interna posicional consumida por `driver.Rows.Next`.
- Números inteiros JSON são convertidos para `int64` e números decimais para `float64`, respeitando os tipos aceitos por `database/sql/driver.Value`.
- Valores aninhados (objetos ou arrays JSON) são serializados de volta para `[]byte` no `driver.Rows.Next`, permitindo scan seguro em `[]byte` ou `string`.

---

## Normalização de Parâmetros

Antes do envio no array `params`, o cliente normaliza tipos Go comuns para o formato aceito pelo D1:

- `time.Time` é convertido para string UTC em `time.RFC3339Nano`, garantindo compatibilidade direta com `db.Migrator` (que grava e lê `applied_at` nessa convenção).
- `[]byte` é enviado como `string` UTF-8.
- Tipos numéricos inteiros e de ponto flutuante (`int`, `int32`, `int64`, `float32`, `float64`), `bool`, `string` e `nil` são preservados nativamente no JSON.

---

## Transações e Compatibilidade com `db.Migrator`

A API HTTP do Cloudflare D1 não mantém estado de sessão SQL entre requisições HTTP separadas e rejeita `BEGIN TRANSACTION` / `COMMIT` / `ROLLBACK` enviados como SQL avulso.

Por isso, `Conn.BeginTx` adota o modelo de execução direta com ciclo lógico de transação:

- `tx.ExecContext` e `tx.QueryContext` disparam imediatamente contra `/query`, retornando `RowsAffected` (`meta.changes`), `LastInsertId` (`meta.last_row_id`) e linhas consultadas sem atraso.
- `Commit` e `Rollback` encerram o controle local da transação (`inTx = false`) e retornam `ErrTxDone` caso invocados novamente.
- `BeginTx` retorna `ErrTxActive` se já houver uma transação ativa na mesma conexão lógica.
- Esse desenho permite usar `db.NewMigrator`, `db.WithTx` e `db.WithTenantScope` diretamente sobre o D1, mantendo explícita a limitação da API REST quanto a rollback remoto de instruções já executadas.

---

## Segurança e Redação de Credenciais

O campo `Config.APIToken` nunca é exposto em mensagens de erro:

- Falhas HTTP (`status >= 400`), respostas com `"success": false`, JSON malformado e erros de transporte do `*http.Client` passam pela função interna `redact`.
- Qualquer ocorrência do valor bruto ou URL-encoded de `APIToken` é substituída por `[REDACTED]` antes de compor `*APIError` ou qualquer `error` retornado.

---

## Testes 100% Offline

A suíte em `db/driver/cloudflare/cloudflare_test.go` usa `httptest.NewServer` em loopback para validar todo o ciclo sem acesso à rede externa:

- Validação de `Config` (`AccountID`, `DatabaseID`, `APIToken`).
- `OpenDB`, `PingContext` (`SELECT 1`), `ExecContext` (`RowsAffected` e `LastInsertId`) e `QueryContext` (ordem de colunas e tipos mistos).
- `BeginTx`, `Commit`, `Rollback` e `PrepareContext`.
- `*APIError` com envelope de erro Cloudflare, status `200` com `success: false` e falha de transporte, comprovando a redação de `APIToken`.
- Carga concorrente em pool `*sql.DB` com detector `-race`.

Para validar localmente:

```bash
cd db/driver/cloudflare
GOWORK=off go vet ./...
GOWORK=off go test -race -v ./...
```
