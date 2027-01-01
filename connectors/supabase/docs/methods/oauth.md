# OAuth (Supabase SDK para Go)

Autorização OAuth 2.0 da Management API, reivindicação de projeto, troca de tokens e revogação.

### OAuth.Authorize

Inicia o fluxo de autorização OAuth 2.0 da Management API para conceder acesso à conta do usuário.

**Quando usar:** Acione no fluxo de integração de parceiros OAuth do Supabase.

**Rota da API:** `GET /v1/oauth/authorize`

```go
func (s *OAuthService) Authorize(ctx context.Context, params *OAuthAuthorizeParams) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `params.ClientID` | `string` | Não | Client ID do aplicativo OAuth. |
| `params.ResponseType` | `string` | Não | Tipo de resposta OAuth (normalmente "code"). |
| `params.RedirectURI` | `string` | Não | URL de redirecionamento cadastrada no aplicativo OAuth. |
| `params.Scope` | `string` | Não | Escopos OAuth solicitados ou concedidos. |
| `params.State` | `string` | Não | Valor de estado em oauth authorize. |
| `params.ResponseMode` | `string` | Não | Modo de entrega da resposta OAuth. |
| `params.CodeChallenge` | `string` | Não | Desafio PKCE (code_challenge) da autorização OAuth. |
| `params.CodeChallengeMethod` | `string` | Não | Método do desafio PKCE (normalmente S256). |
| `params.OrganizationSlug` | `string` | Não | Slug único da organização no Supabase. |
| `params.ProjectRef` | `string` | Não | Referência única (project ref) do projeto consultado. |
| `params.TargetFlow` | `string` | Não | Campo de configuração ou resposta referente a target flow em oauth authorize. |
| `params.IdpHint` | `string` | Não | Campo de configuração ou resposta referente a idp hint em oauth authorize. |
| `params.Resource` | `string` | Não | Campo de configuração ou resposta referente a resource em oauth authorize. |

**Retorno:** `(*Response, error)`. Retorna o *Response HTTP da etapa de autorização.

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
if _, err := mgmt.OAuth.Authorize(ctx, &supabase.OAuthAuthorizeParams{
	ClientID:     "client_exemplo",
	ResponseType: "code",
	RedirectURI:  "https://app.example.com/oauth/callback",
	State:        "estado-csrf-exemplo",
}); err != nil {
	return err
}
```

### OAuth.AuthorizeProjectClaim

Inicia autorização OAuth 2.0 combinada com a transferência de um projeto para uma organização.

**Quando usar:** Use em fluxos de parceiros que transferem projetos criados para a conta do cliente.

**Rota da API:** `GET /v1/oauth/authorize/project-claim`

```go
func (s *OAuthService) AuthorizeProjectClaim(ctx context.Context, params *OAuthAuthorizeProjectClaimParams) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `params.ProjectRef` | `string` | Não | Referência única (project ref) do projeto consultado. |
| `params.ClientID` | `string` | Não | Client ID do aplicativo OAuth. |
| `params.ResponseType` | `string` | Não | Tipo de resposta OAuth (normalmente "code"). |
| `params.RedirectURI` | `string` | Não | URL de redirecionamento cadastrada no aplicativo OAuth. |
| `params.State` | `string` | Não | Valor de estado em oauth authorize project claim. |
| `params.ResponseMode` | `string` | Não | Modo de entrega da resposta OAuth. |
| `params.CodeChallenge` | `string` | Não | Desafio PKCE (code_challenge) da autorização OAuth. |
| `params.CodeChallengeMethod` | `string` | Não | Método do desafio PKCE (normalmente S256). |

**Retorno:** `(*Response, error)`. Retorna o *Response HTTP da autorização de reivindicação.

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
if _, err := mgmt.OAuth.AuthorizeProjectClaim(ctx, &supabase.OAuthAuthorizeProjectClaimParams{
	ProjectRef:   "proj_ref_exemplo",
	ClientID:     "client_exemplo",
	ResponseType: "code",
	RedirectURI:  "https://app.example.com/oauth/callback",
	State:        "estado-csrf-exemplo",
}); err != nil {
	return err
}
```

### OAuth.ExchangeProjectToken

Troca um token de workload (OIDC/federado) por um JWT de curta duração com escopo do projeto.

**Quando usar:** Use em cargas de trabalho federadas (como GitHub Actions ou Kubernetes) para obter credenciais temporárias.

**Rota da API:** `POST /v1/projects/{ref}/oauth/token`

```go
func (s *OAuthService) ExchangeProjectToken(ctx context.Context, ref string, body ProjectOAUTHTokenBody) (*ProjectOAUTHTokenResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `body.Audience` | `*string` | Não | Campo de configuração ou resposta referente a audience em project oauthtoken. |
| `body.GrantType` | `*string` | Não | Tipo de concessão (grant_type) OAuth 2.0. |
| `body.RequestedTokenType` | `*string` | Não | Campo de configuração ou resposta referente a requested token type em project oauthtoken. |
| `body.SubjectToken` | `Secret` | Não | Campo de configuração ou resposta referente a subject token em project oauthtoken. |
| `body.SubjectTokenType` | `*string` | Não | Campo de configuração ou resposta referente a subject token type em project oauthtoken. |

**Retorno:** `(*ProjectOAUTHTokenResponse, *Response, error)`. ProjectOAUTHTokenResponse com o token temporário protegido em Secret.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `AccessToken` | `Secret` | Access token OAuth protegido em Secret. |
| `ExpiresIn` | `int64` | Tempo de validade do token em segundos. |
| `IssuedTokenType` | `string` | Campo de configuração ou resposta referente a issued token type em project oauthtoken. |
| `TokenType` | `string` | Tipo do token emitido (normalmente "bearer"). |

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
gt := "urn:ietf:params:oauth:grant-type:token-exchange"
res, _, err := mgmt.OAuth.ExchangeProjectToken(ctx, "proj_ref_exemplo", supabase.ProjectOAUTHTokenBody{
	GrantType:    &gt,
	SubjectToken: supabase.NewSecret("oidc-token-exemplo"),
})
if err != nil {
	return err
}
fmt.Println(res.ExpiresIn)
```

### OAuth.ExchangeToken

Troca um código de autorização OAuth 2.0 ou refresh token por novos tokens da Management API.

**Quando usar:** Conclua o callback OAuth ou renove o access token do usuário.

**Rota da API:** `POST /v1/oauth/token`

```go
func (s *OAuthService) ExchangeToken(ctx context.Context, body OAUTHTokenBody) (*OAUTHTokenResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `body.Assertion` | `*string` | Não | Campo de configuração ou resposta referente a assertion em oauthtoken. |
| `body.ClientID` | `*string` | Não | Client ID do aplicativo OAuth. |
| `body.ClientSecret` | `Secret` | Não | Client Secret do aplicativo OAuth protegido em Secret. |
| `body.Code` | `*string` | Não | Código retornado ou enviado em oauthtoken. |
| `body.CodeVerifier` | `Secret` | Não | Verificador PKCE protegido em Secret. |
| `body.GrantType` | `*string` | Não | Tipo de concessão (grant_type) OAuth 2.0. |
| `body.RedirectURI` | `*string` | Não | URL de redirecionamento cadastrada no aplicativo OAuth. |
| `body.RefreshToken` | `Secret` | Não | Refresh token OAuth protegido em Secret. |
| `body.Resource` | `*string` | Não | Campo de configuração ou resposta referente a resource em oauthtoken. |
| `body.Scope` | `*string` | Não | Escopos OAuth solicitados ou concedidos. |

**Retorno:** `(*OAUTHTokenResponse, *Response, error)`. OAUTHTokenResponse com AccessToken e RefreshToken em Secret.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `AccessToken` | `Secret` | Access token OAuth protegido em Secret. |
| `ExpiresIn` | `int64` | Tempo de validade do token em segundos. |
| `ProjectRefs` | `[]string` | Campo de configuração ou resposta referente a project refs em oauthtoken. |
| `RefreshToken` | `Secret` | Refresh token OAuth protegido em Secret. |
| `Scope` | `string` | Escopos OAuth solicitados ou concedidos. |
| `TokenType` | `string` | Tipo do token emitido (normalmente "bearer"). |

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
gt := "authorization_code"
cid := "client_exemplo"
code := "codigo_exemplo"
redir := "https://app.example.com/oauth/callback"
res, _, err := mgmt.OAuth.ExchangeToken(ctx, supabase.OAUTHTokenBody{
	GrantType:    &gt,
	ClientID:     &cid,
	ClientSecret: supabase.NewSecret("segredo_exemplo"),
	Code:         &code,
	RedirectURI:  &redir,
})
if err != nil {
	return err
}
fmt.Println(res.ExpiresIn)
```

### OAuth.RevokeToken

Revoga a autorização do aplicativo OAuth e invalida seus tokens associados.

**Quando usar:** Desconecte a conta Supabase do usuário quando ele encerrar a integração.

**Rota da API:** `POST /v1/oauth/revoke`

```go
func (s *OAuthService) RevokeToken(ctx context.Context, body OAUTHRevokeTokenBody) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `body.ClientID` | `string` | Sim | Client ID do aplicativo OAuth. |
| `body.ClientSecret` | `Secret` | Sim | Client Secret do aplicativo OAuth protegido em Secret. |
| `body.RefreshToken` | `Secret` | Sim | Refresh token OAuth protegido em Secret. |

**Retorno:** `(*Response, error)`. Retorna o *Response HTTP confirmando a revogação.

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
if _, err := mgmt.OAuth.RevokeToken(ctx, supabase.OAUTHRevokeTokenBody{
	ClientID:     "client_exemplo",
	ClientSecret: supabase.NewSecret("segredo_exemplo"),
	RefreshToken: supabase.NewSecret("refresh_exemplo"),
}); err != nil {
	return err
}
```

