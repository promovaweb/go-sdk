# Testes na sua aplicação

Os clientes aceitam qualquer `*composio.Client` apontando para um servidor `httptest.NewServer` ou `composiotest.NewServer(t)`, permitindo testar fluxos completos sem chave da Composio e sem acesso à rede:

```go
srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(`{"successful":true,"data":{"id":"123456789012345678","channel_id":"111111111111111111"},"log_id":"log_test"}`))
}))
defer srv.Close()

base, _ := composio.NewClient(
	composio.WithAPIKey(composio.NewSecret("test-key")),
	composio.WithBaseURL(srv.URL),
)
bot, _ := discord.NewBotClient(base)
```

Todos os testes deste repositório rodam 100% offline com `go test -race ./...` e cobertura de 100%.
