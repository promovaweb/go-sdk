# `db/driver/supabase` — Guia Técnico

Este guia detalha a arquitetura e o comportamento interno do submódulo `github.com/promovaweb/go-sdk/infra/db/driver/supabase`, escrito exclusivamente com a biblioteca padrão do Go (`go 1.27`, zero dependências externas e zero CGO).

---

## Arquitetura Dual-Mode

O Supabase expõe dois caminhos oficiais de acesso aos dados, ambos cobertos pelo submódulo de forma independente:

1. **Postgres Direto e Supavisor Pooler (`postgres.go`):**
   - Constrói URIs Postgres padronizadas via `url.URL` e `url.UserPassword`, garantindo escaping seguro de caracteres reservados (`@`, `:`, `/`, `?`, `#`, `%`, espaços) no usuário e na senha.
   - Define `sslmode=require` por padrão, evitando conexões sem TLS por omissão.
   - Abre `*sql.DB` via `OpenPostgres(driverName, cfg)` sem acoplar o submódulo a nenhum driver externo, mantendo compatibilidade direta com `pgx` (`github.com/jackc/pgx/v5/stdlib`), `lib/pq` e utilitários do pacote `db` (`db.NewMigrator`, `db.WithTx`, `db.HealthCheck`, `db.WithTenantScope`).
2. **Data API / PostgREST (`client.go`, `query.go`):**
   - Implementa um cliente HTTP leve em `net/http` puro, sem geração de código e sem dependências de terceiros.
   - Seguro para uso concorrente entre goroutines, com derivação barata de contexto de autenticação por requisição via `WithUserJWT`.

---

## Modos de Conexão Postgres e Supavisor

- **`ModeDirect` (`db.<project_ref>.supabase.co:5432`)**:
  - Conexão direta ao banco Postgres (requer `ProjectRef` e `Password`).
  - Usuário padrão: `"postgres"`.
  - Recomendado para migrações DDL (`db.Migrator`), tarefas administrativas e workloads de longa duração com suporte a IPv6.
- **`ModeSessionPooler` (`<pooler_host>:5432`)**:
  - Conexão via Supavisor em modo de sessão (requer `PoolerHost` e `Password`).
  - Usuário padrão: `"postgres.<project_ref>"` quando `ProjectRef` é informado (ou `"postgres"` caso contrário).
  - Suporta prepared statements e recursos de sessão, sendo alternativa compatível com redes IPv4.
- **`ModeTransactionPooler` (`<pooler_host>:6543`)**:
  - Conexão via Supavisor em modo de transação (requer `PoolerHost` e `Password`).
  - Adiciona automaticamente `default_query_exec_mode=simple_protocol` (para `pgx` v5) e `prefer_simple_protocol=true` (para `pgx` v4 e compatibilidade geral com PgBouncer/Supavisor), evitando falhas de prepared statements entre transações multiplexadas.
  - Parâmetros extras em `PostgresConfig.Params` podem complementar ou sobrescrever valores na query string quando necessário.

---

## Data API (PostgREST), Headers e RLS

Todas as requisições do `Client` utilizam `<baseURL>/rest/v1/...` e enviam:

- `apikey: <APIKey>`
- `Authorization: Bearer <BearerToken>` (usa `APIKey` quando `BearerToken` não é definido)
- `Accept: application/json`
- `Accept-Profile: <Schema>` (em leituras e escritas)
- `Content-Profile: <Schema>` (em escritas `Insert`, `Update`, `Delete` e chamadas `RPC`)
- `Content-Type: application/json` (quando há corpo JSON)

### Row Level Security (RLS) com `WithUserJWT`

O método `client.WithUserJWT(token)` cria uma cópia rasa da struct `Client` substituindo apenas o `bearerToken` e mantendo `baseURL`, `apiKey`, `schema` e `httpClient` compartilhados. Isso permite manter um único `*Client` singleton na aplicação e derivar, sem alocações pesadas nem contenção de locks, um cliente autenticado por usuário em cada requisição HTTP para que o Postgres aplique as políticas de RLS (`auth.uid()`).

### Normalização de Filtros e Proteção Fail-Closed

- Em `Update` e `Delete`, o cliente rejeita mapas de filtros vazios ou nulos com `ErrMissingFilters` antes de disparar qualquer chamada HTTP, prevenindo atualizações ou deleções acidentais de tabela inteira.
- Valores em `filters` sem prefixo de operador PostgREST (como `"42"`) recebem `"eq."` automaticamente (`id=eq.42`). Valores que já possuem operador explícito (como `"gte.10"`, `"in.(1,2)"`, `"ilike.*foo*"`, `"not.is.null"`) são preservados intactos.

---

## Segurança e Redação de Segredos

- **`PostgresConfig.RedactedDSN()`**: reconstrói a DSN substituindo a senha por `REDACTED`, permitindo logar host, porta, modo e parâmetros sem expor credenciais.
- **`OpenPostgres`**: caso `sql.Open` retorne erro contendo a DSN ou a senha, a senha é redigida antes de propagar o erro.
- **`APIError` e erros de transporte**: qualquer resposta HTTP `>= 400` é decodificada no formato padrão do PostgREST (`code`, `message`, `details`, `hint`) e todos os campos (além do `Body` bruto e de eventuais erros de transporte `net/http`) passam pela rotina de redação que substitui ocorrências literais ou URL-encoded de `APIKey` e `BearerToken` por `REDACTED`.

---

## Testes 100% Offline

A suíte em `db/driver/supabase/` não depende de projeto Supabase ativo nem de acesso à internet:

- `postgres_test.go`: valida `BuildDSN` nos 3 modos (`ModeDirect`, `ModeSessionPooler`, `ModeTransactionPooler`), escaping de senha, `RedactedDSN` e `OpenPostgres` com um driver `database/sql/driver` fake em memória.
- `client_test.go`: usa `httptest.NewServer` em loopback para validar `From`/`Select`/filtros/`Order`/`Limit`/`Offset`, `Insert` (`Prefer: return=representation`), `Update`, `Delete` (incluindo fail-closed sem filtros), `RPC`, `WithUserJWT`, redação de segredos em `*APIError` e execução concorrente sob `-race`.

Para executar a validação localmente:

```bash
cd db/driver/supabase
GOWORK=off go vet ./...
GOWORK=off go test -race -v ./...
```
