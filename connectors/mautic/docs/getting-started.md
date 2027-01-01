# Primeiros passos

## Pré-requisito no Mautic

A API REST do Mautic vem desabilitada por padrão. Ative-a em
**Configuration → API Settings** (`API enabled? = Yes`) ou em `config/local.php`
(`'api_enabled' => true`). Para HTTP Basic Auth, habilite também
`Enable HTTP basic auth? = Yes`.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/connectors/mautic
```

## Primeira chamada

```go
client, err := mautic.NewClient(
	mautic.WithBaseURL("https://mautic.suaempresa.com.br"),
	mautic.WithAuth(mautic.BasicAuth("api-user", mautic.NewSecret(password))),
)
if err != nil {
	return err
}

user, resp, err := client.Users.Self(ctx)
if err != nil {
	return err
}
fmt.Println(user.Username, resp.ServerVersion)
```
