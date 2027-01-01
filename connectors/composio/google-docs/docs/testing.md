# Testes com servidor falso

Todos os testes do pacote rodam localmente e de forma determinística usando `composiotest.NewServer` do pacote `github.com/promovaweb/go-sdk/connectors/composio/composiotest`, sem chave de API nem chamadas reais à Composio ou ao Google.

## Exemplo mínimo

```go
srv := composiotest.NewServer(t)
srv.HandleFunc("POST /api/v3.1/tools/execute/{slug}", func(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(composio.ToolExecuteResponse{
		Successful: true,
		Data:       json.RawMessage(`{"text":"Conteúdo de teste"}`),
		LogID:      "log_test",
	})
})

base, err := composio.NewClient(
	composio.WithAPIKey(composio.NewSecret("test-key")),
	composio.WithBaseURL(srv.URL()),
)
cli, err := docs.NewClient(base)
res, _, err := cli.ReadText(context.Background(), docs.ReadTextInput{DocumentID: "doc_1"})
```

## Executando a suíte local

```bash
make test
make check
```
