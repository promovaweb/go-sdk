# Authorization (Todoist SDK para Go)

Troca códigos OAuth por tokens de acesso e revoga autorizações da aplicação no Todoist.

### Authorization.MigratePersonalToken

Troca o token pessoal de API de um usuário por um token de acesso OAuth 2.0 emitido para a sua aplicação, sem enviar o cabeçalho de autenticação padrão nem repetir em caso de falha.

**Quando usar:** Ao migrar integrações antigas que ainda usavam o token pessoal do usuário para credenciais OAuth 2.0 com escopos definidos.

**Rota da API:** `POST /api/v1/access_tokens/migrate_personal_token`

```go
func (s *AuthorizationService) MigratePersonalToken(ctx context.Context, params MigratePersonalTokenRequest) (MigratePersonalTokenResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `params.ClientID` | `string` | Sim | Identificador obrigatório do aplicativo OAuth 2.0 registrado no Todoist. |
| `params.ClientSecret` | `Secret` | Sim | Segredo obrigatório do aplicativo OAuth 2.0, protegido pelo tipo Secret. |
| `params.PersonalToken` | `Secret` | Sim | Token pessoal de API do usuário que será migrado, também protegido em Secret. |
| `params.Scope` | `string` | Sim | Lista obrigatória de escopos OAuth 2.0 solicitados para o novo token. |

**Retorno:** `(MigratePersonalTokenResponse, *Response, error)`. Novo token de acesso protegido contra vazamento em logs, tipo do token e tempo de validade em segundos, junto com a resposta HTTP e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `AccessToken` | `Secret` | Novo token de acesso OAuth 2.0 emitido pelo Todoist, encapsulado em Secret. |
| `TokenType` | `string` | Esquema de autenticação retornado, normalmente "Bearer". |
| `ExpiresIn` | `int64` | Tempo de validade do token em segundos. |

**Erros para tratar:**

- `ErrUnauthorized`: Quando o token pessoal ou as credenciais da aplicação são inválidos.
- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.Authorization.MigratePersonalToken(ctx, todoist.MigratePersonalTokenRequest{
	ClientID:      "app_exemplo_123",
	ClientSecret:  todoist.NewSecret("segredo_cliente_exemplo"),
	PersonalToken: todoist.NewSecret("token_pessoal_exemplo"),
	Scope:         todoist.OAuthScopeDataReadWrite,
})
if err != nil {
	return err
}
fmt.Println(res.TokenType, res.ExpiresIn)
```

### Authorization.Revoke

Invalida imediatamente um token de acesso ou de atualização OAuth 2.0 na conta, encerrando o acesso da integração que o utilizava, sem repetir sozinho em falha de rede.

**Quando usar:** Quando o usuário desconecta a integração dentro da sua aplicação ou ao encerrar uma sessão que não deve mais acessar a conta.

**Rota da API:** `POST /api/v1/revoke`

```go
func (s *AuthorizationService) Revoke(ctx context.Context, params RevokeTokenRequest) (json.RawMessage, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `params.Token` | `Secret` | Sim | Credencial de acesso ou de renovação a ser revogada, encapsulada em Secret. |
| `params.TokenTypeHint` | `string` | Não | Dica opcional para o servidor saber se o valor é access_token ou refresh_token. |

**Retorno:** `(json.RawMessage, *Response, error)`. Corpo bruto devolvido pelo servidor, resposta HTTP e eventual erro.

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
raw, _, err := client.Authorization.Revoke(ctx, todoist.RevokeTokenRequest{
	Token:         todoist.NewSecret("tok_acesso_exemplo_912"),
	TokenTypeHint: "access_token",
})
if err != nil {
	return err
}
fmt.Println(len(raw))
```

### Authorization.RevokeAccessToken

Revoga um token de acesso OAuth 2.0 usando as credenciais da aplicação, cortando o acesso daquele token na conta do usuário sem tentar novamente se ocorrer erro.

**Quando usar:** Para desautorizar tokens no lado do servidor ao excluir a conta de um cliente ou rotacionar credenciais de uma integração OAuth 2.0.

**Rota da API:** `DELETE /api/v1/access_tokens`

```go
func (s *AuthorizationService) RevokeAccessToken(ctx context.Context, params RevokeAccessTokenParams) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `params.ClientID` | `string` | Sim | Identificador público da aplicação OAuth cadastrada no Todoist. |
| `params.ClientSecret` | `Secret` | Sim | Segredo da aplicação OAuth envolvido pelo tipo Secret. |
| `params.AccessToken` | `Secret` | Sim | Token de acesso OAuth que será invalidado, protegido pelo tipo Secret. |

**Retorno:** `(*Response, error)`. Resposta HTTP confirmando a revogação e eventual erro.

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
resp, err := client.Authorization.RevokeAccessToken(ctx, todoist.RevokeAccessTokenParams{
	ClientID:     "app_exemplo_123",
	ClientSecret: todoist.NewSecret("segredo_cliente_exemplo"),
	AccessToken:  todoist.NewSecret("tok_acesso_exemplo_912"),
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

