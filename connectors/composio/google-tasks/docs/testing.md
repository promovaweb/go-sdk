# Testes com servidor falso

Todos os testes deste pacote rodam contra o servidor HTTP falso [`composiotest.Server`](https://pkg.go.dev/github.com/promovaweb/go-sdk/connectors/composio/composiotest), sem chamar a API real da Composio nem do Google Tasks e sem exigir credenciais.

## Exemplo de teste unitário

```go
func TestCreateTask(t *testing.T) {
	srv := composiotest.NewServer(t)
	srv.Handle("/api/v3.1/tools/execute/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"successful": true,
			"log_id":     "log_test_1",
			"data": map[string]any{
				"id":     "task_1",
				"title":  "Enviar relatório",
				"due":    "2027-01-15T00:00:00.000Z",
				"status": "needsAction",
			},
		})
	})

	client, err := tasks.NewClient(srv.Client())
	if err != nil {
		t.Fatal(err)
	}

	due, _ := tasks.NewDate(2027, time.January, 15)
	res, err := client.CreateTask(context.Background(), tasks.CreateTaskRequest{
		Title: "Enviar relatório",
		Due:   &due,
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Task.Due == nil || res.Task.Due.String() != "2027-01-15" {
		t.Fatalf("unexpected due date: %v", res.Task.Due)
	}
}
```

## Executando a suíte local

```bash
make test
make cover
make lint
```

- `make test` roda `go test -race -shuffle=on ./...`.
- `make cover` exige **100% de cobertura** no pacote raiz.
- `TestCatalogReflection` confere por reflexão todas as structs `*Params` de `tools.go` contra o catálogo JSON quando `COMPOSIO_TOOLKIT_CATALOG` está definido.
