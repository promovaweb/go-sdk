# Usar `modules/activitylog`

O módulo `github.com/promovaweb/go-sdk/modules/activitylog` fornece trilha de auditoria imutável multi-tenant com builder fluente, capturando automaticamente `identity.Actor` e `tenant.FromContext`.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/modules/activitylog
```

## Registro de Eventos (`Logger` + `Builder`)

- Crie o logger com `activitylog.NewLogger(store, opts...)`.
- Opções: `WithDefaultLogName`, `WithClock`, `WithIDGenerator`.
- Use o builder fluente: `logger.Log(ctx).InLog("billing").PerformedOn("invoice", "inv_1").Event("paid").WithProperties(props).WithDiff(oldMap, newMap).Write("Fatura paga")`.
- `Write` exige tenant válido no `ctx` (fail-closed, retorna `tenant.ErrMissingTenant`) e descrição não vazia (`ErrEmptyDescription`).
- `CauserID` e `CauserType` são preenchidos automaticamente por `identity.FromContext(ctx)`, podendo ser sobrescritos com `CausedBy(actor)`.

## Consulta e Armazenamento (`Store` + `MemoryStore`)

- `logger.Query(ctx, activitylog.Query{...})` exige tenant no `ctx` e filtra por `LogName`, `Event`, `SubjectType`, `SubjectID`, `CauserID`, `From`, `To`, `Limit` e `Offset`.
- `activitylog.NewMemoryStore()` entrega um `Store` append-only, thread-safe e isolado por `TenantID` para testes e uso em memória.
- `Entry.Clone()` protege contra mutação de `Properties`, `Old` e `New`.

## Verificação

```bash
cd modules/activitylog && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```
