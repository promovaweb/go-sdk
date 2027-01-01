# Autenticação

O ClickUp aceita dois mecanismos de autenticação distintos. O SDK mantém os
dois separados para evitar envio de cabeçalho incorreto e retorna
`ErrConflictingCredentials` se ambos forem configurados ao mesmo tempo.

## Personal API Token

Enviado no header `Authorization: pk_...` **sem** prefixo `Bearer`:

```go
client, err := clickup.NewClient(
	clickup.WithPersonalToken(clickup.NewSecret(os.Getenv("CLICKUP_PERSONAL_TOKEN"))),
)
```

Personal tokens não expiram e permanecem válidos até serem regenerados no
painel do ClickUp.

## OAuth 2.0 (Authorization Code)

Enviado no header `Authorization: Bearer <access_token>`:

```go
client, err := clickup.NewClient(
	clickup.WithOAuthToken(clickup.NewSecret(accessToken)),
)
```

Para iniciar o fluxo no navegador, gere a URL com `AuthorizeURL`, que exige
`client_id`, `redirect_uri` e `state` (proteção contra CSRF):

```go
authURL, err := clickup.AuthorizeURL(clientID, redirectURI, csrfState)
```

Depois de validar o `state` no callback, troque o `code` pelo `access_token`:

```go
tok, _, err := client.Auth.ExchangeOAuthCode(ctx, clickup.AuthExchangeOAuthCodeRequest{
	ClientID:     clickup.StringID(clientID),
	ClientSecret: clickup.NewSecret(clientSecret),
	Code:         code,
})
// tok.AccessToken é do tipo Secret; use tok.AccessToken.Reveal() ao persistir em cofre seguro.
```

A API do ClickUp não possui `refresh_token` nem expiração automática para
tokens OAuth; por isso o SDK não implementa renovação automática.

## Tipo `Secret`

Todas as credenciais e campos sensíveis de pedido ou resposta (`access_token`,
`client_secret`, `editor_token`, `secret`, `token`) usam `clickup.Secret`.
Qualquer formatação (`fmt`, `slog`, `MarshalText`, `MarshalJSON`) emite
`[REDACTED]`. Use `Reveal()` apenas onde o valor real for estritamente
necessário.
