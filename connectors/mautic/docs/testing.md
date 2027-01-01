# Testes e servidor falso

O pacote `mautictest` fornece um servidor HTTP falso rigoroso em memória para
testes determinísticos sem acesso à rede:

```go
srv := mautictest.NewServer()
defer srv.Close()

client, err := srv.Client()
if err != nil {
	t.Fatal(err)
}

user, _, err := client.Users.Self(context.Background())
if err != nil {
	t.Fatal(err)
}
```

O servidor falso valida autenticação (`Basic` ou `Bearer`), recusa credenciais
na query string, valida corpos JSON, injeta falhas controladas via `FailNext`
e atende todas as 363 rotas da API REST v1, além de expor `SignWebhook` e
`WebhookHeaders` para testar assinaturas `Webhook-Signature`.

Todos os testes dependentes de tempo no SDK usam `testing/synctest`, sem
`time.Sleep` real.
