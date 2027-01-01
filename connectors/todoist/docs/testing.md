# Testes e servidor falso (`todoisttest`)

O pacote `github.com/promovaweb/todoist-sdk-go/todoisttest` fornece um servidor falso em memória (`httptest.Server`) que aplica as regras reais da Todoist API v1:

- recusa caminhos `/api/v1/...` com letras maiúsculas (`404`);
- recusa IDs otimistas iniciados por `tmp-` em rotas REST (`400 Non-base32 digit found`);
- recusa `limit > 200` (`400 INVALID_ARGUMENT`);
- retorna erros no envelope JSON da Todoist API v1 (`WriteTodoistError`);
- permite sobrescrever qualquer rota com `srv.Handle` / `srv.HandleFunc`;
- gera assinaturas válidas de webhook com `todoisttest.SignWebhook(payload, secret, deliveryID)`.

```go
func TestMinhaIntegracao(t *testing.T) {
	srv := todoisttest.NewServer(t,
		todoisttest.WithTasks(todoist.Task{ID: "6task0001", Content: "Demo"}),
	)
	client := srv.Client()

	task, _, err := client.Tasks.Get(context.Background(), "6task0001")
	if err != nil {
		t.Fatal(err)
	}
	if task.Content != "Demo" {
		t.Fatalf("got %q", task.Content)
	}
}
```
