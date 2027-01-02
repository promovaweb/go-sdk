# Usar `modules/timeline`

O módulo `github.com/promovaweb/go-sdk/modules/timeline` fornece feeds cronológicos de eventos, notas e interações por entidade com isolamento multi-tenant, capturando `tenant.FromContext` e `identity.FromContext`.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/modules/timeline
```

## Serviço e Operações (`Service`)

- Crie o serviço com `timeline.NewService(store, opts...)`.
- Opções: `WithClock` e `WithIDGenerator`.
- Métodos: `Append`, `Get`, `List`, `Pin`, `Unpin`, `Archive` e `Delete`.
- Todas as operações exigem tenant válido no `ctx` (fail-closed, retornam `tenant.ErrMissingTenant`).
- `Append` exige `SubjectType`, `SubjectID`, `Kind` e `Title`, gera `ID` (`tl_<hex>`) quando omitido e preenche `ActorID`/`ActorType` via `identity.FromContext(ctx)`.

## Listagem e Armazenamento (`ListOptions`, `Store`, `MemoryStore`)

- `List(ctx, timeline.ListOptions{...})` ordena por `OccurredAt` decrescente e suporta `PinnedFirst`, `SubjectType`, `SubjectID`, `Kinds`, `IncludeArchived`, `Before`, `After` e `Limit`.
- `timeline.NewMemoryStore()` entrega um `Store` thread-safe isolado por `TenantID` com clonagem defensiva de `Item.Metadata`.

## Verificação

```bash
cd modules/timeline && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```
