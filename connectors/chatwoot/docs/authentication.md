# Autenticação

O Chatwoot possui três superfícies de API com credenciais incompatíveis entre si. Este SDK impõe o isolamento em tempo de compilação usando três clientes separados:

| Cliente | Superfície | Credencial | Cabeçalho |
| --- | --- | --- | --- |
| `Client` | Application API (`/api/v1`, `/api/v2`) | User API Token ou Agent Bot Token | `Authorization: Bearer <token>` (padrão, v4.19.0+) ou `api_access_token` (`WithAPIKey`, legado) |
| `PlatformClient` | Platform API (`/platform/api/v1`) | Platform App Token (Super Admin) | `Authorization: Bearer <token>` ou `api_access_token` (`WithAPIKey`) |
| `PublicClient` | Client API (`/public/api/v1`) | Nenhuma (identificadores no caminho) | Nenhum (qualquer opção de credencial retorna `ErrAuthNotAllowed`) |

## Compatibilidade com instâncias self-hosted antigas

Instâncias Chatwoot `v4.19.0+` aceitam `Authorization: Bearer <token>` (padrão de `WithBearerToken` e `NewClientFromEnv`). Para versões anteriores que exigem `api_access_token` (lembre-se de habilitar `underscores_in_headers on;` no Nginx), use `WithAPIKey(chatwoot.NewSecret(token))` ou `CHATWOOT_AUTH_HEADER=api_key`.

## Proteção de credenciais

Todo token entra encapsulado em `chatwoot.Secret`, que sempre imprime `[REDACTED]` em logs (`slog`), `fmt` e `json.Marshal`. `WithHeader` bloqueia `Authorization` e `api_access_token`. Segredos retornados em respostas (`hmac_token`, `access_token`, `secret`, `hmac_identifier`, `pubsub_token`) também são decodificados diretamente em `Secret`.

## Validação de identidade na Client API (`identifier_hash`)

Quando a inbox habilita validação HMAC (`hmac_mandatory`), calcule o `identifier_hash` com `ComputeIdentifierHash` e passe-o via `PublicCallOptions{IdentifierHash: hash}` nas chamadas da `PublicClient`:

```go
hash, err := chatwoot.ComputeIdentifierHash(contactIdentifier, inbox.HMACToken)
if err != nil {
	return err
}
convs, _, err := pub.Conversations.List(ctx, inboxID, contactIdentifier, chatwoot.PublicCallOptions{
	IdentifierHash: hash,
})
```
