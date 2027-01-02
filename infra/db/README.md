# `db` — Migrações, Transações Seguras, Health Check e Guarda Multi-Tenant em Go Puro

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/db.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/infra/db)

O pacote `db` fornece um migrador leve de esquema, gerenciamento de transações com rollback automático em erro ou panic, health check com timeout e guarda multi-tenant fail-closed sobre `database/sql`, construído **exclusivamente com a biblioteca padrão do Go** (zero CGO e zero dependências externas).

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/infra/db
```

- **Módulo:** `github.com/promovaweb/go-sdk/infra/db`
- **Versão mínima do Go:** `go 1.27`
- **Dependências externas:** nenhuma (biblioteca padrão pura do Go sobre `database/sql`).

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

## Uso Básico: Migrações

```go
package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"

	"github.com/promovaweb/go-sdk/infra/db"
)

func runMigrations(ctx context.Context, conn *sql.DB) error {
	migrator, err := db.NewMigrator(conn, db.WithTableName("schema_migrations"))
	if err != nil {
		return err
	}

	migrations := []db.Migration{
		{
			Version: "001",
			Name:    "create_users",
			UpSQL:   "CREATE TABLE users (id TEXT PRIMARY KEY, tenant_id TEXT NOT NULL)",
			DownSQL: "DROP TABLE users",
		},
		{
			Version: "002",
			Name:    "seed_admin",
			UpFunc: func(ctx context.Context, tx *sql.Tx) error {
				_, err := tx.ExecContext(ctx, "INSERT INTO users (id, tenant_id) VALUES (?, ?)", "usr_1", "acme")
				return err
			},
			DownFunc: func(ctx context.Context, tx *sql.Tx) error {
				_, err := tx.ExecContext(ctx, "DELETE FROM users WHERE id = ?", "usr_1")
				return err
			},
		},
	}

	applied, err := migrator.Up(ctx, migrations)
	if err != nil {
		return err
	}
	fmt.Printf("Migrações aplicadas: %d\n", applied)
	return nil
}

func main() {
	var conn *sql.DB // inicializado com o driver SQL da sua aplicação
	if err := runMigrations(context.Background(), conn); err != nil {
		log.Fatal(err)
	}
}
```

---

## Transações, Health Check e Guarda Multi-Tenant

```go
// Health check com timeout explícito.
if err := db.HealthCheck(ctx, conn, 2*time.Second); err != nil {
	return err
}

// Transação com commit automático e rollback em erro ou panic.
err := db.WithTx(ctx, conn, nil, func(txCtx context.Context, tx *sql.Tx) error {
	_, err := tx.ExecContext(txCtx, "INSERT INTO audit_logs (action) VALUES (?)", "login")
	return err
})

// Escopo multi-tenant fail-closed: valida o tenant antes de abrir a transação.
err = db.WithTenantScope(ctx, conn, "acme", func(txCtx context.Context, tx *sql.Tx, tenantID string) error {
	_, err := tx.ExecContext(txCtx, "INSERT INTO orders (tenant_id, total) VALUES (?, ?)", tenantID, 1500)
	return err
})
```

---

## Referência da API

### Tipos Exportados

- **`Migration`**
  - `Version string`: identificador de ordenação da migração (obrigatório e único).
  - `Name string`: nome descritivo persistido na tabela de controle.
  - `UpSQL string`: instrução SQL executada ao aplicar a migração.
  - `DownSQL string`: instrução SQL executada ao reverter a migração.
  - `UpFunc func(ctx context.Context, tx *sql.Tx) error`: função Go executada ao aplicar (tem precedência sobre `UpSQL`).
  - `DownFunc func(ctx context.Context, tx *sql.Tx) error`: função Go executada ao reverter (tem precedência sobre `DownSQL`).
- **`MigrationRecord`**
  - `Version string`: versão aplicada.
  - `Name string`: nome registrado.
  - `AppliedAt time.Time`: instante UTC em que a migração foi gravada.
- **`Migrator`**
  - Gerencia a tabela de controle e executa migrações de forma atômica sobre `*sql.DB`.
- **`MigratorOption`**
  - `WithTableName(name string)`: define o nome da tabela de controle (padrão `"schema_migrations"`, validado apenas com `[a-zA-Z0-9_]`).
  - `WithClock(fn func() time.Time)`: injeta relógio customizado para `AppliedAt`.
- **`TenantScope`**
  - Encapsula um `tenantID` validado via `NewTenantScope(tenantID)` e expõe `TenantID()` e `Exec(ctx, conn, fn)`.

### Funções e Métodos Principais

- **`NewMigrator(conn *sql.DB, opts ...MigratorOption) (*Migrator, error)`**: cria um migrador validando a conexão e o nome da tabela.
- **`(m *Migrator) TableName() string`**: retorna o nome validado da tabela de controle.
- **`(m *Migrator) EnsureTable(ctx context.Context) error`**: cria a tabela de controle caso não exista.
- **`(m *Migrator) Applied(ctx context.Context) ([]MigrationRecord, error)`**: lista migrações aplicadas ordenadas por `Version`.
- **`(m *Migrator) Pending(ctx context.Context, migrations []Migration) ([]Migration, error)`**: retorna migrações ainda não aplicadas, ordenadas por `Version`.
- **`(m *Migrator) Up(ctx context.Context, migrations []Migration) (int, error)`**: valida duplicidades, ordena por `Version` e aplica cada migração pendente em transação atômica.
- **`(m *Migrator) Down(ctx context.Context, migrations []Migration, steps int) (int, error)`**: reverte até `steps` migrações aplicadas em ordem inversa, cada uma em transação atômica.
- **`WithTx(ctx context.Context, conn *sql.DB, opts *sql.TxOptions, fn func(ctx context.Context, tx *sql.Tx) error) error`**: abre transação, faz `Commit` em sucesso e `Rollback` automático em erro ou panic (re-lançando o panic após o rollback).
- **`HealthCheck(ctx context.Context, conn *sql.DB, timeout time.Duration) error`**: executa `PingContext` respeitando o timeout informado.
- **`RequireTenant(tenantID string) (string, error)`**: valida `tenantID` em modo fail-closed (não vazio, até 128 caracteres, apenas `[a-zA-Z0-9._-]`, sem `..`).
- **`WithTenantScope(ctx context.Context, conn *sql.DB, tenantID string, fn func(ctx context.Context, tx *sql.Tx, tenantID string) error) error`**: valida o tenant antes de abrir a transação e executa `fn` dentro de `WithTx`.

### Erros Sentinela

- `ErrNilDB`: conexão `*sql.DB` nula.
- `ErrNilFunc`: função de callback nula.
- `ErrInvalidTableName`: nome da tabela de migrações vazio, maior que 128 caracteres ou fora de `[a-zA-Z0-9_]`.
- `ErrInvalidMigration`: migração com `Version` vazio ou sem `UpSQL`/`UpFunc`.
- `ErrDuplicateMigration`: duas migrações com a mesma `Version`.
- `ErrMigrationNotFound`: versão aplicada não encontrada na lista enviada ao `Down`.
- `ErrNoDownMigration`: migração sem `DownSQL` nem `DownFunc` durante `Down`.
- `ErrInvalidSteps`: `steps <= 0` informado em `Down`.
- `ErrInvalidTimeout`: `timeout < 0` informado em `HealthCheck`.
- `ErrMissingTenant`: `tenantID` vazio.
- `ErrInvalidTenant`: `tenantID` fora do padrão seguro.

---


---

## Guia de Integração e Boas Práticas

O módulo `infra/db` (`github.com/promovaweb/go-sdk/infra/db`) segue os padrões do Promovaweb Go SDK para facilitar adoção incremental, testes offline e baixo acoplamento entre camadas.

### Operação em Produção

- **Propagação de contexto:** passe sempre um `context.Context` com timeout ou cancelamento explícito nas chamadas de I/O, rede ou subprocessos.
- **Isolamento de credenciais:** carregue tokens, chaves e DSNs de variáveis de ambiente ou cofre de segredos; nunca versione credenciais no repositório.
- **Validação na inicialização:** valide configurações e dependências logo no bootstrap da aplicação para falhar rápido antes de aceitar tráfego.
- **Observabilidade:** registre erros com `fmt.Errorf("...: %w", err)` preservando erros sentinela para checagens com `errors.Is` e `errors.As`.
- **Testes determinísticos:** execute `go vet ./...` e `go test -race ./...` em CI sem depender de serviços externos.

### Resumo de Símbolos Exportados (Extraído do Código)

- **Tipos e interfaces:** `Migration`, `MigrationRecord`, `MigratorOption`, `Migrator`, `TenantScope`.
- **Opções `With*`:** `WithTx`, `WithTableName`, `WithClock`, `WithTenantScope`.
- **Construtores e funções:** `HealthCheck`, `NewMigrator`, `NewTenantScope`, `RequireTenant`.
- **Métodos principais:** `TableName`, `EnsureTable`, `Applied`, `Pending`, `Up`, `Down`, `TenantID`, `Exec`.

### Checklist de Adoção

1. Adicione o módulo com `go get github.com/promovaweb/go-sdk/infra/db`.
2. Defina limites de timeout e retry compatíveis com o SLA do serviço consumidor.
3. Confirme que não há migrations SQL pendentes para este módulo.
4. Cubra o caminho feliz e o tratamento de erros com testes offline usando `GOWORK=off go test -race ./...`.

### Comandos Úteis de Verificação

```bash
cd infra/db && GOWORK=off go vet ./...
cd infra/db && GOWORK=off go test -race -count=1 ./...
```

### Compatibilidade com Outros Módulos do SDK

- Integra-se naturalmente com `core/doctor` para verificações de saúde no startup.
- Pode ser combinado com `runtime/events` e `infra/notify` para alertas e auditoria de falhas operacionais.
- Mantém compatibilidade com execução isolada (`GOWORK=off`) e em workspace Go (`go.work`).

---

## Licença

Consulte o arquivo `LICENSE` na raiz do repositório (Licença MIT).

