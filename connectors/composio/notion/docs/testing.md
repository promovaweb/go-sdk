# Testes com servidor falso

Todos os testes deste pacote rodam contra o servidor HTTP falso `composiotest.Server` do pacote `composio-sdk-go`, sem chave real e sem chamadas externas à rede.

## Exemplo de teste unitário

```go
func TestSearchFake(t *testing.T) {
	srv := composiotest.NewServer(t)
	srv.HandleFunc("POST /api/v3.1/tools/execute/{slug}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(composio.ToolExecuteResponse{
			Successful: true,
			LogID:      "log_test",
			Data:       json.RawMessage(`{"results":[{"id":"pg-1","object":"page","title":"Demo"}],"has_more":false}`),
		})
	})

	client, err := notion.NewClient(srv.Client(), notion.WithConnectedAccountID("ca_test"))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	res, _, err := client.Search(t.Context(), notion.SearchInput{Query: "Demo"})
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(res.Items) != 1 || res.Items[0].ID != "pg-1" {
		t.Fatalf("unexpected items: %+v", res.Items)
	}
}
```

## Executando a suíte completa

```bash
go test -race -cover ./...
```

Para validar os parâmetros de `tools.go` contra o catálogo do toolkit `NOTION`, defina `COMPOSIO_TOOLKIT_CATALOG` apontando para o JSON do catálogo e rode:

```bash
COMPOSIO_TOOLKIT_CATALOG=/caminho/para/notion.json go test -v -run TestCatalogReflection ./...
```
