# Autenticação e isolamento de credenciais

Cada cliente aceita apenas o tipo de credencial válido para a sua superfície,
tanto em tempo de compilação (`ManagementOption` vs `ProjectOption`) quanto em
tempo de execução.

## Management API (`ManagementClient`)

- **Personal Access Token (PAT)**: passe `WithAccessToken(supabase.NewSecret(pat))`
  ou defina `SUPABASE_ACCESS_TOKEN`. Enviado em `Authorization: Bearer <pat>`.
  Chaves de projeto (`sb_secret_`, `sb_publishable_`) são recusadas.
- **OAuth 2.0**: use `WithAuth(supabase.TokenAuth(source))` com `ClientCredentials`
  ou um `TokenSource` próprio. Em HTTP `401`, o token rejeitado é descartado do
  cache somente se ainda for o token ativo; leituras repetem uma vez com token
  novo e escritas nunca se repetem.

> Ao persistir um `Token` em armazenamento compartilhado (`TokenStore`), use
> `tok.AccessToken.Reveal()` na gravação e `supabase.NewSecret(...)` na leitura:
> chamar `json.Marshal(tok)` grava `"[REDACTED]"`.

## Project APIs (`QueuesClient` e `FunctionsClient`)

- **Chave do projeto (`WithAPIKey` / `SUPABASE_API_KEY`)**: obrigatória.
  Aceita `sb_secret_...`, `sb_publishable_...` ou chaves legadas. É enviada
  **exclusivamente** no cabeçalho `apikey`, nunca em `Authorization`. Tokens de
  conta (`sbp_...`) são recusados.
- **JWT de pessoa usuária (`WithUserToken` / `SUPABASE_USER_TOKEN`)**: opcional.
  Enviado em `Authorization: Bearer <jwt>` para avaliação de RLS. Chaves de API
  e PATs são recusados em `WithUserToken`.

## Tipo `Secret`

Todas as credenciais e campos sensíveis de structs usam `supabase.Secret`:

- `String`, `Format`, `LogValue`, `MarshalText` e `MarshalJSON` sempre emitem `"[REDACTED]"`.
- Campos opcionais em structs usam `json:"...,omitzero"` para omitir valores vazios.
- Use `Reveal()` apenas no ponto de envio ou armazenamento seguro.
