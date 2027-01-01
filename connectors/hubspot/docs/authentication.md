# Autenticação

## Private App / Project App (`WithAccessToken`)

Para integrações de um único portal HubSpot, use o token de Private App (ou Project App service key) via `WithAccessToken`:

```go
client, err := hubspot.NewClient(
	hubspot.WithAccessToken(hubspot.NewSecret(os.Getenv("HUBSPOT_ACCESS_TOKEN"))),
)
```

Ou carregue automaticamente de `HUBSPOT_ACCESS_TOKEN` com `NewClientFromEnv()`.

## OAuth 2.0 com renovação (`NewRefreshTokenSource`)

Para apps públicos ou multi-conta, o `access_token` da HubSpot expira a cada 30 minutos. Use `NewRefreshTokenSource` com `TokenAuth`:

```go
store := hubspot.NewMemoryTokenStore(hubspot.Token{})
ts, err := hubspot.NewRefreshTokenSource(hubspot.RefreshTokenConfig{
	ClientID:     os.Getenv("HUBSPOT_CLIENT_ID"),
	ClientSecret: hubspot.NewSecret(os.Getenv("HUBSPOT_CLIENT_SECRET")),
	RefreshToken: hubspot.NewSecret(os.Getenv("HUBSPOT_REFRESH_TOKEN")),
	Store:        store,
})
if err != nil {
	return err
}

client, err := hubspot.NewClient(hubspot.WithAuth(hubspot.TokenAuth(ts)))
```

Características de segurança:

- Apenas uma renovação roda por vez (single-flight); cancelar o contexto de um chamador não aborta a renovação para os demais.
- Em HTTP `401`, o token em cache só é descartado se ainda for igual ao token rejeitado, evitando que um `401` atrasado derrube um token novo. Leituras tentam uma vez com o novo token; escritas nunca se repetem.
- **Cuidado com `TokenStore` compartilhado**: `Secret` sempre serializa como `"[REDACTED]"` em `json.Marshal`. Ao implementar um `TokenStore` próprio (Redis, banco, cofre), extraia os valores com `tok.AccessToken.Reveal()` e `tok.RefreshToken.Reveal()`, grave cifrado e reconstrua com `hubspot.NewSecret(...)` em `Load`. Se um `TokenStore` devolver `"[REDACTED]"`, o SDK recusa com `ErrRedactedToken`.
