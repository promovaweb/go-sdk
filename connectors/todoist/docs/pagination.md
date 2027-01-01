# Paginação

A Todoist API v1 usa paginação uniforme por cursor opaco:

- `limit`: padrão `50`, máximo `200` (valores acima de `200` são recusados pela API);
- `cursor`: token opaco retornado em `next_cursor`.

## Página única (`List`)

```go
page, _, err := client.Tasks.List(ctx, todoist.TaskListOptions{
	ListOptions: todoist.ListOptions{Limit: 100},
	ProjectID:   projectID,
})
// Itens em page.Results; próximo cursor em page.NextCursor.
```

## Iteração completa (`All`)

Os métodos `All` devolvem `iter.Seq2[T, error]`, interrompem imediatamente no `break` e retornam erro se o servidor repetir um cursor já visitado:

```go
for task, err := range client.Tasks.All(ctx, todoist.TaskListOptions{ProjectID: projectID}) {
	if err != nil {
		return err
	}
	fmt.Println(task.ID, task.Content)
}
```
