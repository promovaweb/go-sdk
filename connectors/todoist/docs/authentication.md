# Autenticação e OAuth 2.0

A Todoist API v1 aceita Personal API Token e OAuth 2.0 access token via `Authorization: Bearer <token>`. Todas as credenciais no SDK são encapsuladas em `todoist.Secret`.

## Personal API Token

```go
client, err := todoist.NewClient(
	todoist.WithToken(todoist.NewSecret(token)),
)
```

## Fluxo OAuth 2.0 (Authorization Code + PKCE)

1. Gere o par PKCE e monte a URL de autorização com `state`:

```go
pkce, err := todoist.GeneratePKCE()
authURL, err := todoist.AuthorizeURL(todoist.AuthorizeParams{
	ClientID:      clientID,
	Scopes:        []string{todoist.OAuthScopeDataReadWrite, todoist.OAuthScopeDataDelete},
	State:         csrfState,
	RedirectURI:   "https://suaapp.example/callback",
	AppType:       todoist.OAuthAppConsole, // vírgula; use OAuthAppDynamic para espaço (DCR/MCP)
	CodeChallenge: pkce.Challenge,
	AccessLevel:   todoist.OAuthAccessLevelFull,
})
```

2. Troque o código pelo token em `POST /oauth/access_token`:

```go
tok, err := todoist.ExchangeCode(ctx, todoist.ExchangeCodeParams{
	ClientID:     clientID,
	ClientSecret: todoist.NewSecret(clientSecret),
	Code:         todoist.NewSecret(code),
	RedirectURI:  "https://suaapp.example/callback",
	CodeVerifier: pkce.Verifier,
})
```

3. Use `RefreshTokenSource` para renovação rotativa única por vez (single-flight) e persistência via callback `OnTokenRefresh`:

```go
src, err := todoist.RefreshTokenSource(todoist.RefreshTokenConfig{
	ClientID:     clientID,
	ClientSecret: todoist.NewSecret(clientSecret),
	InitialToken: tok,
	OnTokenRefresh: func(novo todoist.Token) {
		// Persista novo.AccessToken.Reveal() e novo.RefreshToken.Reveal() com segurança.
	},
})
client, err := todoist.NewClient(todoist.WithOAuth2(src))
```

### Descarte após HTTP 401

Quando o servidor responde `401 Unauthorized`, o cliente descarta automaticamente o `AccessToken` em cache no `RefreshTokenSource`. Em requisições `GET` seguras, o SDK renova e tenta mais uma vez; em escritas (`POST`, `PUT`, `PATCH`, `DELETE`), o token é descartado mas a operação nunca é repetida sozinha.

### Revogação e migração

Use `client.Authorization.Revoke` (`POST /api/v1/revoke`), `client.Authorization.RevokeAccessToken` (`DELETE /api/v1/access_tokens`) e `client.Authorization.MigratePersonalToken` (`POST /api/v1/access_tokens/migrate_personal_token`).
