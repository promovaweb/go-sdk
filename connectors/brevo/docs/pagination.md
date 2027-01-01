# Paginação e processos assíncronos

## Paginação por offset (`iter.Seq2`)

A maioria das listagens da API v3 da Brevo usa `limit` e `offset`. Os métodos `List` retornam a página tipada (`Count` + lista) e os iteradores `All` percorrem todas as páginas automaticamente:

```go
limit := int64(50)
for contact, err := range client.Contacts.All(ctx, &brevo.ContactsListOptions{Limit: &limit}) {
	if err != nil {
		return err
	}
	fmt.Println(contact.ID, contact.Email)
}
```

`Processes.All(ctx, limit)` oferece o mesmo padrão para processos em segundo plano.

## Acompanhamento de processos (`Processes.Wait`)

Importações e exportações (como `Contacts.Import`, `Contacts.Export`, `Companies.Import`, `Deals.Import` e operações em lote de `CustomObjects`) devolvem um `processId`. Use `Processes.Wait` para aguardar a conclusão com intervalo configurável e cancelamento por contexto:

```go
proc, err := client.Processes.Wait(
	ctx,
	processID,
	brevo.WithPollInterval(3*time.Second),
)
if errors.Is(err, brevo.ErrProcessFailed) {
	return fmt.Errorf("processo falhou (%s): %w", proc.Status, err)
}
if err != nil {
	return err
}
fmt.Println("export_url:", proc.ExportURL)
```

Se o processo terminar em `failed` ou `cancelled`, `Wait` devolve o último snapshot do processo junto com um erro que casa com `ErrProcessFailed`.
