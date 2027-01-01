# Paginação

A API REST v1 do Mautic pagina por deslocamento (`start` e `limit`), além de
aceitar `search`, `orderBy`, `orderByDir` (`OrderAsc` / `OrderDesc`),
`publishedOnly` e `minimal` em `ListOptions`.

## `List` e `All`

```go
for contact, err := range client.Contacts.All(ctx, mautic.ListOptions{
	Search:     "is:published",
	Limit:      50,
	OrderBy:    "date_modified",
	OrderByDir: mautic.OrderDesc,
}) {
	if err != nil {
		return err
	}
	fmt.Println(contact.ID, contact.Fields.String("email"))
}
```

## Listas PHP (`ListMap[T]`)

O Mautic serializa coleções como objeto indexado por ID (`{"12": {...}, "2": {...}}`)
quando há resultados e como array vazio (`[]`) quando não há itens, além de
enviar `total` como número ou texto (`"42"`). `ListMap[T]` e `FlexInt` tratam
todos esses formatos automaticamente, ordenando chaves numéricas em ordem
crescente estável (`2` antes de `12`).
