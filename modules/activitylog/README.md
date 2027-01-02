# `modules/activitylog`: Trilha de Auditoria Imutável Multi-Tenant

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/modules/activitylog.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/modules/activitylog)

O módulo `modules/activitylog` oferece uma trilha de auditoria imutável e multi-tenant com API fluente para aplicações Go. Ele captura automaticamente o ator (`identity.Actor`) e o tenant (`tenant.FromContext`) presentes no `context.Context`, com política fail-closed para isolamento de tenants e cópias defensivas em todas as leituras e escritas.

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/modules/activitylog
```

- **Módulo:** `github.com/promovaweb/go-sdk/modules/activitylog`
- **Versão mínima do Go:** `go 1.27`
- **Dependências:** `github.com/promovaweb/go-sdk/core/identity` e `github.com/promovaweb/go-sdk/core/tenant`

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

## Exemplo Completo com Builder Fluente

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/modules/activitylog"
	"github.com/promovaweb/go-sdk/core/tenant"
)

func main() {
	store := activitylog.NewMemoryStore()
	logger := activitylog.NewLogger(store)

	ctx := tenant.MustWithTenant(context.Background(), "acme")
	ctx = identity.WithActor(ctx, identity.Actor{
		ID:       "usr_01J9X7",
		Type:     identity.TypeUser,
		TenantID: "acme",
		Name:     "Ana Silva",
	})

	oldState := map[string]any{"status": "open", "paid_at": nil}
	newState := map[string]any{"status": "paid", "paid_at": "2026-05-10T14:30:00Z"}

	entry, err := logger.Log(ctx).
		InLog("billing").
		PerformedOn("invoice", "inv_1").
		Event("paid").
		WithProperties(map[string]any{"gateway": "stripe", "amount_cents": 19900}).
		WithDiff(oldState, newState).
		Write("Fatura paga")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Registro %s salvo para tenant=%s por %s (%s)\n",
		entry.ID, entry.TenantID, entry.CauserID, entry.CauserType)

	entries, err := logger.Query(ctx, activitylog.Query{
		LogName: "billing",
		Event:   "paid",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Total encontrado: %d\n", len(entries))
}
```

---

## Referência da API

### Tipos Principais

- **`Entry`**: registro imutável de auditoria contendo `ID`, `TenantID`, `LogName`, `Event`, `Description`, `SubjectType`, `SubjectID`, `CauserID`, `CauserType` (`identity.ActorType`), `Properties` (`map[string]any`), `Old` (`map[string]any`), `New` (`map[string]any`) e `CreatedAt` (`time.Time`).
- **`(e Entry) Clone() Entry`**: retorna cópia profunda de `Entry`, clonando recursivamente mapas e slices internos de `Properties`, `Old` e `New`.
- **`Query`**: filtros opcionais de consulta (`LogName`, `Event`, `SubjectType`, `SubjectID`, `CauserID`, `From`, `To`, `Limit`, `Offset`).
- **`Store`**: interface append-only com `Append(ctx context.Context, entry Entry) error` e `List(ctx context.Context, tenantID string, q Query) ([]Entry, error)`.
- **`MemoryStore`**: implementação thread-safe (`sync.RWMutex`) em memória, append-only e isolada por `TenantID`. Criada com `NewMemoryStore()`.

### Logger e Opções

- **`NewLogger(store Store, opts ...Option) *Logger`**: cria o logger de auditoria.
- **`WithDefaultLogName(name string) Option`**: define o canal padrão quando `InLog` não é chamado (padrão: `"default"`).
- **`WithClock(fn func() time.Time) Option`**: injeta relógio determinístico para testes.
- **`WithIDGenerator(fn func() string) Option`**: injeta gerador de IDs customizado.
- **`(l *Logger) Log(ctx context.Context) *Builder`**: inicia o builder fluente vinculado ao contexto.
- **`(l *Logger) Query(ctx context.Context, q Query) ([]Entry, error)`**: consulta registros do tenant presente no contexto (fail-closed se o tenant estiver ausente).

### Builder Fluente

- **`InLog(name string) *Builder`**: define o canal lógico do log (ex.: `"billing"`, `"auth"`).
- **`PerformedOn(subjectType, subjectID string) *Builder`**: identifica a entidade alvo da ação.
- **`Event(event string) *Builder`**: define o nome de evento legível por máquina (ex.: `"created"`, `"updated"`, `"paid"`).
- **`CausedBy(actor identity.Actor) *Builder`**: sobrescreve explicitamente o ator causador quando necessário.
- **`WithProperty(key string, value any) *Builder`**: adiciona uma propriedade individual.
- **`WithProperties(props map[string]any) *Builder`**: mescla múltiplas propriedades com cópia defensiva.
- **`WithDiff(oldValues, newValues map[string]any) *Builder`**: registra o estado anterior (`Old`) e posterior (`New`).
- **`Write(description string) (Entry, error)`**: valida descrição e tenant (fail-closed), captura `identity.Actor` do contexto e persiste o `Entry`.

### Migrations SQL & SQLStore

- **`Migrations() fs.FS`**: retorna os arquivos SQL embarcados (`0001_create_activitylog_tables.sql`) compatíveis com `infra/db.Migrator` (PostgreSQL e SQLite).
- **`NewSQLStore(db *sql.DB, opts ...SQLOption) (*SQLStore, error)`**: implementação de `Store` sobre `*sql.DB` em stdlib pura (zero CGO), com isolamento por `TenantID`.
- **`WithPostgresPlaceholders() SQLOption`**: reescreve placeholders `?` para `$1, $2, ...` quando usado com PostgreSQL.

### Erros e Segurança (Fail-Closed)

- **`tenant.ErrMissingTenant` / `tenant.ErrInvalidTenant`**: retornados em `Write`, `Query` e `MemoryStore` sempre que o tenant estiver ausente ou inválido.
- **`ErrNilStore`**: retornado quando o `Logger` é usado sem `Store`.
- **`ErrEmptyDescription`**: retornado quando `Write` recebe descrição vazia.
- **Ator ausente no contexto**: utiliza `identity.Anonymous()` automaticamente sem falhar a gravação, registrando `CauserType: identity.TypeAnonymous`.

---

## Conceitos, Arquitetura e Segurança

### Multi-tenancy Fail-Closed

`Write` e `Query` exigem um tenant válido no `context.Context`, retornando
`tenant.ErrMissingTenant` quando ausente.

### Imutabilidade e Cópias Defensivas

A interface `Store` é append-only (`Append` e `List`). Não há operações de
alteração ou exclusão, garantindo integridade da trilha de auditoria. `Clone()`
realiza cópia profunda de `Properties`, `Old` e `New`.

### Captura Automática de Ator

Quando há um `identity.Actor` no contexto, ele é registrado automaticamente em
`CauserID` e `CauserType`. Na ausência de ator, `identity.Anonymous()` é usado.

---

## Testes Offline

```bash
cd modules/activitylog && go vet ./... && go test -race -v ./...
```

---

## Exportação Laravel

```bash
gosdk migrations export --modules activitylog --format laravel
```

---


---

## Guia de Integração e Boas Práticas

O módulo `modules/activitylog` (`github.com/promovaweb/go-sdk/modules/activitylog`) segue os padrões do Promovaweb Go SDK para facilitar adoção incremental, testes offline e baixo acoplamento entre camadas.

### Operação em Produção

- **Propagação de contexto:** passe sempre um `context.Context` com timeout ou cancelamento explícito nas chamadas de I/O, rede ou subprocessos.
- **Isolamento de credenciais:** carregue tokens, chaves e DSNs de variáveis de ambiente ou cofre de segredos; nunca versione credenciais no repositório.
- **Validação na inicialização:** valide configurações e dependências logo no bootstrap da aplicação para falhar rápido antes de aceitar tráfego.
- **Observabilidade:** registre erros com `fmt.Errorf("...: %w", err)` preservando erros sentinela para checagens com `errors.Is` e `errors.As`.
- **Testes determinísticos:** execute `go vet ./...` e `go test -race ./...` em CI sem depender de serviços externos.

### Resumo de Símbolos Exportados (Extraído do Código)

- **Tipos e interfaces:** `Entry`, `Query`, `Option`, `Logger`, `Builder`, `SQLOption`, `SQLStore`, `Store`, `MemoryStore`.
- **Opções `With*`:** `WithDefaultLogName`, `WithClock`, `WithIDGenerator`, `WithPostgresPlaceholders`.
- **Construtores e funções:** `NewLogger`, `Migrations`, `NewSQLStore`, `NewMemoryStore`.
- **Métodos principais:** `Clone`, `Log`, `Query`, `InLog`, `PerformedOn`, `Event`, `CausedBy`, `WithProperty`, `WithProperties`, `WithDiff`, `Write`, `Append`, `List`.
- **Erros sentinela:** `ErrNilDB`.

### Checklist de Adoção

1. Adicione o módulo com `go get github.com/promovaweb/go-sdk/modules/activitylog`.
2. Defina limites de timeout e retry compatíveis com o SLA do serviço consumidor.
3. Aplique as migrations SQL embutidas via `Migrations()` antes de iniciar os workers.
4. Cubra o caminho feliz e o tratamento de erros com testes offline usando `GOWORK=off go test -race ./...`.

### Comandos Úteis de Verificação

```bash
cd modules/activitylog && GOWORK=off go vet ./...
cd modules/activitylog && GOWORK=off go test -race -count=1 ./...
```

### Compatibilidade com Outros Módulos do SDK

- Integra-se naturalmente com `core/doctor` para verificações de saúde no startup.
- Pode ser combinado com `runtime/events` e `infra/notify` para alertas e auditoria de falhas operacionais.
- Mantém compatibilidade com execução isolada (`GOWORK=off`) e em workspace Go (`go.work`).

---

## Licença

MIT. Consulte o arquivo `LICENSE` na raiz do repositório.

