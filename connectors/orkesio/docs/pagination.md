# Paginação

As listas longas da Orkesio paginam por cursor opaco (`limit` e `cursor` na
query string; `next_cursor` na resposta).

Cada recurso paginado oferece:

- `List(ctx, params)` — retorna uma página `Page[T]` com `Items` e `NextCursor`.
- `All(ctx, params)` — retorna um iterador `iter.Seq2[T, error]` que percorre
  todas as páginas até `NextCursor` vir vazio, protegendo contra loop infinito
  caso o servidor repita um cursor.

```go
for chat, err := range client.Chats.All(ctx, orkesio.ChatListParams{
	ListOptions: orkesio.ListOptions{Limit: 50},
}) {
	if err != nil {
		return err
	}
	fmt.Println(chat.ID, chat.Name)
}
```

Listas curtas (inboxes, webhooks, etiquetas, tags, bloqueados, newsletters
seguidas, regiões de proxy) retornam completas em uma única chamada.
