# Primeiros passos

## Requisitos

- Go 1.26.0 ou superior.
- Credenciais OAuth 2.0 criadas em **Ferramentas > Credenciais Developers** no painel da Hotmart (credenciais de Produção e Sandbox são distintas).

## Instalação

```bash
go get github.com/promovaweb/hotmart-sdk-go
```

## Primeira chamada

```go
src, err := hotmart.ClientCredentials(hotmart.ClientCredentialsConfig{
	ClientID:     os.Getenv("HOTMART_CLIENT_ID"),
	ClientSecret: hotmart.NewSecret(os.Getenv("HOTMART_CLIENT_SECRET")),
})
if err != nil {
	return err
}

client, err := hotmart.NewClient(
	hotmart.WithSandbox(),
	hotmart.WithAuth(hotmart.TokenAuth(src)),
)
if err != nil {
	return err
}

me, resp, err := client.User.Me(ctx)
if err != nil {
	return err
}
fmt.Println(resp.StatusCode, me.UCode, me.Name)
```
