# Usar `modules/contacts`

O módulo `github.com/promovaweb/go-sdk/modules/contacts` fornece gestão multi-tenant de contatos com normalização, deduplicação por e-mail/telefone, mesclagem (`Merge`) e importação/exportação CSV via `infra/csv`.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/modules/contacts
```

## Fluxo Padrão

1. Anexe o tenant ativo no contexto com `tenant.WithTenant`.
2. Instancie `contacts.NewService(store, opts...)` (use `contacts.NewMemoryStore()` para testes offline).
3. Use `Create`, `UpsertByEmail`, `UpsertByPhone`, `FindByEmail`, `FindByPhone`, `FindByHandle`, `Merge` e `List`.
4. Para carga e extração em massa, utilize `ImportCSV` e `ExportCSV`.

```go
svc := contacts.NewService(contacts.NewMemoryStore())
ctx, err := tenant.WithTenant(context.Background(), "acme")
if err != nil {
	return err
}

c, created, err := svc.UpsertByEmail(ctx, contacts.Contact{
	Name:    "Ana Silva",
	Email:   "Ana@Acme.com",
	Phone:   "+55 (11) 99999-1111",
	Handle:  "@anasilva",
	Company: "Acme",
	Tags:    []string{"vip"},
})
if err != nil {
	return err
}
_ = c
_ = created
```

## Regras Práticas

- **Fail-closed**: nunca chame `Service` sem tenant no contexto; o serviço retorna `tenant.ErrMissingTenant`.
- **Normalização automática**: e-mails são convertidos para minúsculas/trim, telefones mantêm apenas dígitos com `+` opcional e handles recebem prefixo `@` em minúsculas.
- **Deduplicação e mesclagem**: prefira `UpsertByEmail` / `UpsertByPhone` em integrações e `Merge(primaryID, duplicateID)` para unificar contatos duplicados preservando tags e `CustomFields`.
- **CSV seguro**: `ImportCSV` detecta `,` ou `;` e remove BOM UTF-8 automaticamente; `ExportCSV` protege contra CSV Formula Injection por padrão.
