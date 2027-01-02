# Módulo `modules/activitylog`

O módulo `github.com/promovaweb/go-sdk/modules/activitylog` implementa uma trilha de auditoria imutável e multi-tenant para aplicações Go. Ele integra diretamente `identity.FromContext` e `tenant.Require` para registrar quem executou cada ação, em qual tenant e qual alteração ocorreu.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/modules/activitylog
```

- **Import path:** `github.com/promovaweb/go-sdk/modules/activitylog`
- **Go:** `1.27+`
- **Dependências:** `github.com/promovaweb/go-sdk/core/identity` e `github.com/promovaweb/go-sdk/core/tenant`

---

## Modelo de Dados e Imutabilidade

Cada registro é representado por `Entry`, contendo:

- Identificação: `ID`, `TenantID`, `LogName`, `Event`, `Description`, `CreatedAt`.
- Alvo da ação: `SubjectType` e `SubjectID`.
- Causador: `CauserID` e `CauserType` (`identity.ActorType`).
- Metadados e diff: `Properties`, `Old` e `New` (`map[string]any`).

O método `Entry.Clone()` faz cópia profunda de `Properties`, `Old` e `New` (incluindo mapas e slices aninhados). Tanto `Logger` quanto `MemoryStore` clonam os dados na entrada e na saída, impedindo mutações acidentais entre goroutines.

---

## Segurança e Isolamento Multi-Tenant

1. **Fail-closed sem tenant:** `Logger.Log(ctx).Write(...)` e `Logger.Query(ctx, q)` exigem um tenant válido no contexto via `tenant.Require(ctx)`. Sem tenant, retornam `tenant.ErrMissingTenant`.
2. **Isolamento por tenant no `Store`:** `MemoryStore` particiona registros por `TenantID` validado e nunca mistura resultados de tenants diferentes.
3. **Captura automática de ator:** quando `CausedBy` não é informado, `Write` lê `identity.FromContext(ctx)`. Se não houver ator autenticado, registra `identity.TypeAnonymous`.
4. **Append-only:** o contrato `Store` expõe apenas `Append` e `List`, preservando a trilha de auditoria sem operações de edição ou exclusão.

---

## Builder Fluente

```go
entry, err := logger.Log(ctx).
	InLog("billing").
	PerformedOn("invoice", "inv_1").
	Event("paid").
	WithProperties(map[string]any{"gateway": "stripe"}).
	WithDiff(oldMap, newMap).
	Write("Fatura paga")
```

Opções disponíveis em `NewLogger(store, opts...)`:

- `WithDefaultLogName(name)`: define o canal padrão (padrão `"default"`).
- `WithClock(fn)`: substitui o relógio UTC em testes.
- `WithIDGenerator(fn)`: substitui o gerador de IDs `act_<hex>`.

---

## Consultas e Filtros (`Query`)

`Logger.Query(ctx, q)` aceita filtros combináveis:

- `LogName`, `Event`, `SubjectType`, `SubjectID`, `CauserID`.
- `From` e `To` (`*time.Time`, inclusivos).
- `Offset` e `Limit` para paginação.

---

## Testes Offline

Todos os fluxos de `modules/activitylog` rodam 100% offline usando `MemoryStore`:

```bash
cd modules/activitylog && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```
