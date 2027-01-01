# Testes com servidor falso

Todos os testes do pacote e da sua aplicação podem rodar 100% offline com `composiotest.NewServer(t)` de `github.com/promovaweb/go-sdk/connectors/composio/composiotest`, sem chave real e sem risco de enviar e-mails ou apagar mensagens.

## Exemplo de teste unitário

```go
func TestSendMessage(t *testing.T) {
	srv := composiotest.NewServer(t)
	srv.HandleFunc("POST /api/v3.1/tools/execute/{slug}", func(w http.ResponseWriter, r *http.Request) {
		if r.PathValue("slug") != gmail.SlugSendEmail {
			t.Fatalf("slug inesperado: %s", r.PathValue("slug"))
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(composio.ToolExecuteResponse{
			Successful: true,
			LogID:      "log_test",
			Data:       json.RawMessage(`{"id":"msg_1","threadId":"th_1"}`),
		})
	})

	cli, err := gmail.NewClient(srv.Client(), gmail.WithConnectedAccountID("ca_test"))
	if err != nil {
		t.Fatal(err)
	}

	res, _, err := cli.SendMessage(t.Context(), gmail.SendMessageInput{
		To:      "teste@example.com",
		Subject: "Olá",
		Body:    "Teste local",
	})
	if err != nil {
		t.Fatalf("SendMessage: %v", err)
	}
	if res.MessageID != "msg_1" {
		t.Fatalf("MessageID = %q, want msg_1", res.MessageID)
	}
}
```

## Rodando a suíte do pacote

```bash
make test    # testes com -race e -shuffle=on
make cover   # cobertura mínima de 100% no pacote raiz
make check   # formato, vet, testes, comentários, links, readme, specs, skills e tidy
make lint    # golangci-lint
```
