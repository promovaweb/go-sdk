# Testes com servidor falso

Todos os testes deste pacote rodam 100% offline usando o servidor falso [`composiotest`](https://pkg.go.dev/github.com/promovaweb/go-sdk/connectors/composio/composiotest) do pacote base, sem chaves reais e sem chamadas de rede externas.

## Exemplo de teste unitário

```go
func TestWriteMessage(t *testing.T) {
	srv := composiotest.NewServer(t)
	srv.HandleTool(slack.SlugSendMessage, func(slug string, req composio.ToolExecuteRequest) composio.ToolExecuteResponse {
		return composio.ToolExecuteResponse{
			Successful: true,
			LogID:      "log_123",
			Data:       json.RawMessage(`{"ok":true,"channel":"C123","ts":"1700000000.000100"}`),
		}
	})

	client, err := slack.NewClient(srv.Client())
	if err != nil {
		t.Fatal(err)
	}

	res, err := client.WriteMessage(context.Background(), slack.WriteMessageRequest{
		Channel:  "C123",
		Markdown: "Deploy concluído.",
	})
	if err != nil || res.TS != "1700000000.000100" {
		t.Fatalf("WriteMessage = (%+v, %v)", res, err)
	}
}
```

## Comandos de validação

```bash
make test    # testes com -race e -shuffle=on
make cover   # exige 100% de cobertura no pacote raiz
make check   # fmt-check, vet, test, comments, links, readme, spec-check, skills-check e tidy
make lint    # golangci-lint
```
