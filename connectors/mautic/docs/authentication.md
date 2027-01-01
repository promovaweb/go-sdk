# Autenticação

O Mautic 5, 6 e 7 suporta **HTTP Basic Auth** e **OAuth 2.0**. Credenciais
sempre usam o tipo `Secret`, nunca são enviadas na URL e nunca seguem
redirecionamentos para outro endereço.

## HTTP Basic Auth

```go
client, err := mautic.NewClient(
	mautic.WithBaseURL("https://mautic.suaempresa.com.br"),
	mautic.WithAuth(mautic.BasicAuth("api-user", mautic.NewSecret(password))),
)
```

## OAuth 2.0 — Client Credentials

```go
ts, err := mautic.ClientCredentials(mautic.ClientCredentialsConfig{
	TokenURL:     "https://mautic.suaempresa.com.br/oauth/v2/token",
	ClientID:     clientID,
	ClientSecret: mautic.NewSecret(clientSecret),
	OnToken: func(tok mautic.Token) {
		// Opcional: observar ou persistir a emissão do token.
	},
})
client, err := mautic.NewClient(
	mautic.WithBaseURL("https://mautic.suaempresa.com.br"),
	mautic.WithAuth(mautic.TokenAuth(ts)),
)
```

## OAuth 2.0 — Authorization Code e Refresh Token com rotação

1. Gere a URL de autorização com `state` obrigatório via `AuthorizationCodeURL`.
2. Troque o `code` por tokens via `ExchangeAuthorizationCode`.
3. Use `RefreshTokenSource` com callback `OnToken` para receber e persistir o
   novo par (`AccessToken` + `RefreshToken` rotacionado) a cada renovação.

A renovação é single-flight (uma por vez), cancelar o contexto de um chamador
não derruba os demais, respostas HTTP `401` descartam o token em cache
automaticamente — e, em leituras `GET` seguras (sem efeito colateral), o SDK
renova o token e tenta uma única vez novamente; escritas nunca repetem — e
qualquer eco de `client_secret`, `refresh_token`, senha, token Bearer ou
cabeçalho `Basic` (cru, URL-encoded ou Base64) é removido dos erros.

> Dica de servidor: em ambientes PHP-FPM/FastCGI, habilite `CGIPassAuth On`
> (Apache) ou repasse o header `Authorization` (Nginx) caso a instância
> responda `401` mesmo com credenciais corretas.
