# Módulo `modules/timeline`

O módulo `github.com/promovaweb/go-sdk/modules/timeline` implementa feeds cronológicos de eventos, notas e interações por entidade com isolamento multi-tenant para sistemas como CRM, chamados, projetos e prontuários.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/modules/timeline
```

- **Import path:** `github.com/promovaweb/go-sdk/modules/timeline`
- **Go:** `1.27+`
- **Dependências:** `github.com/promovaweb/go-sdk/core/identity` e `github.com/promovaweb/go-sdk/core/tenant`

---

## Modelo de Dados

Cada entrada da linha do tempo é representada por `Item`:

- Identificação e entidade: `ID`, `TenantID`, `SubjectType`, `SubjectID`, `Kind`, `Title`, `Body`.
- Autoria: `ActorID` e `ActorType` (`identity.ActorType`).
- Estado no feed: `Pinned` e `Archived`.
- Metadados e tempo: `Metadata` (`map[string]any`), `OccurredAt` e `CreatedAt`.

O método `Item.Clone()` realiza cópia profunda de `Metadata` (incluindo mapas e slices aninhados). Tanto `Service` quanto `MemoryStore` clonam os dados na escrita e na leitura para evitar mutações acidentais entre goroutines.

---

## Segurança e Isolamento Multi-Tenant

1. **Fail-closed sem tenant:** todas as operações de `Service` (`Append`, `Get`, `List`, `Pin`, `Unpin`, `Archive`, `Delete`) exigem tenant válido via `tenant.FromContext(ctx)`. Quando ausente, retornam `tenant.ErrMissingTenant`.
2. **Isolamento no `Store`:** `MemoryStore` particiona itens por `TenantID` validado e impede leitura, alteração ou exclusão entre tenants distintos.
3. **Captura automática de ator:** em `Append`, quando `ActorID` e `ActorType` não são informados, o serviço lê `identity.FromContext(ctx)`. Sem ator autenticado no contexto, registra `identity.TypeAnonymous`.

---

## Uso do `Service`

```go
svc := timeline.NewService(
	timeline.NewMemoryStore(),
	timeline.WithClock(time.Now),
)

item, err := svc.Append(ctx, timeline.Item{
	SubjectType: "ticket",
	SubjectID:   "tkt_42",
	Kind:        "note",
	Title:       "Retorno do cliente",
	Body:        "Aprovado para próxima etapa.",
})
```

Operações disponíveis:

- `Append(ctx, item)`: valida campos obrigatórios, gera ID (`tl_<hex>`) se vazio, define `CreatedAt`/`OccurredAt` em UTC e persiste o item.
- `Get(ctx, id)`: busca o item pelo ID no tenant atual.
- `List(ctx, opts)`: lista itens ordenados por `OccurredAt` decrescente, com suporte a `PinnedFirst`, `SubjectType`, `SubjectID`, `Kinds`, `IncludeArchived`, `Before`, `After` e `Limit`.
- `Pin(ctx, id)` e `Unpin(ctx, id)`: fixam ou desafixam o item no feed.
- `Archive(ctx, id)`: arquiva o item (oculto por padrão em `List` até `IncludeArchived: true`).
- `Delete(ctx, id)`: remove o item permanentemente.

---

## Testes Offline

```bash
cd modules/timeline && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```
