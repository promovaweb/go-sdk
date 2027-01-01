# Testes com `brevotest`

O pacote `github.com/promovaweb/go-sdk/connectors/brevo/brevotest` fornece um servidor HTTP falso em memória baseado em `httptest.Server`, sem rede e sem disparo real de e-mails, SMS ou WhatsApp.

## Exemplo de uso

```go
func TestMeuServico(t *testing.T) {
	t.Parallel()

	srv := brevotest.NewServer(t)
	client := srv.Client(t)

	acc, _, err := client.Account.Get(t.Context())
	if err != nil {
		t.Fatalf("Account.Get: %v", err)
	}
	if acc.Email == "" {
		t.Fatal("esperava e-mail da conta")
	}
}
```

## Recursos do `brevotest`

- `NewServer(t, opts...)`: encerra automaticamente via `t.Cleanup`; aceita `WithAPIKey` e `WithPartnerKey`.
- `srv.Client(t, opts...)`: devolve `*brevo.Client` apontando para o servidor falso com `NoRetry`.
- `srv.Handle(method, path, handler)`: sobrescreve qualquer rota `/v3/...` para simular cenários específicos de erro ou payload.
- `srv.Requests()`: devolve cópia de todas as requisições recebidas para inspeção de método, caminho, query, cabeçalhos e corpo.
- `brevotest.BearerHeader(secret)` e `brevotest.BasicHeader(user, pass)`: montam cabeçalhos válidos para testar `brevo.VerifyWebhook` e `brevo.ParseWebhook`.
