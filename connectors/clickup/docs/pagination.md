# Paginação

O ClickUp usa três modelos distintos de paginação, todos expostos como
iteradores `iter.Seq2[T, error]` (Go 1.23+):

## 1. Páginas base-0 (`page=0, 1, ...` + `last_page`) — API v2

Usado em tarefas de lista, busca filtrada no Workspace e tarefas de view (até
100 itens por página):

```go
for task, err := range client.Tasks.All(ctx, listID, nil) {
	if err != nil {
		return err
	}
	fmt.Println(task.ID, task.Name)
}
```

Também disponível em `client.Tasks.AllFiltered(...)` e
`client.Views.AllTasks(...)`.

## 2. Cursor duplo (`start` + `start_id`) — Comentários v2

A API v2 retorna comentários do mais novo para o mais antigo (25 por página) e
exige **ambos** `start` (timestamp Unix em milissegundos do comentário mais
antigo retornado) e `start_id` (ID desse comentário):

```go
for comment, err := range client.Comments.AllTaskComments(ctx, taskID, nil) {
	if err != nil {
		return err
	}
	fmt.Println(comment.ID, comment.CommentText)
}
```

Também disponível em `client.Comments.AllChatViewComments(...)`. O iterador
protege contra loops infinitos retornando erro se o servidor repetir um par
`(start, start_id)` já visitado.

## 3. Cursor opaco (`cursor` / `next_cursor`) — API v3

Usado em Docs, Chat e Attachments v3:

```go
for doc, err := range client.Docs.All(ctx, workspaceID, nil) {
	if err != nil {
		return err
	}
	fmt.Println(doc.ID, doc.Name)
}
```

Também disponível em `client.Chat.AllChannels(...)`,
`client.Chat.AllMessages(...)` e `client.Attachments.All(...)`. Todos os
iteradores de cursor falham se o servidor repetir um cursor já visto.
