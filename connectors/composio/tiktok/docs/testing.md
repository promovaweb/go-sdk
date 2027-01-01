# Testes com servidor falso

Todos os testes rodam sem rede externa e sem chave real da Composio ou do TikTok, usando `httptest.NewServer` (ou `composiotest.Server` da base) com `composio.WithBaseURL(srv.URL)`.

## Exemplo de teste isolado

```go
srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(`{"successful":true,"data":{"status":"SEND_TO_USER_INBOX"},"log_id":"log_1"}`))
}))
defer srv.Close()

base, err := composio.NewClient(
	composio.WithAPIKey(composio.NewSecret("test-key")),
	composio.WithBaseURL(srv.URL),
)
if err != nil {
	t.Fatal(err)
}
client, err := tiktok.NewClient(base)
if err != nil {
	t.Fatal(err)
}

res, err := client.WaitPublishStatus(context.Background(), tiktok.WaitPublishStatusInput{
	PublishID: "pub_123",
})
if err != nil || res.State != tiktok.PublishStateInInbox {
	t.Fatalf("estado inesperado: res=%+v err=%v", res, err)
}
```

## Rodar a suíte localmente

```bash
make check
make cover
make lint
```

Os testes usam `t.Parallel()`, `-race` e `-shuffle=on` e exigem 100% de cobertura no pacote raiz.
