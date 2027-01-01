# Auth (ClickUp SDK para Go)

Troca códigos OAuth por tokens, consulta o usuário autenticado e lista workspaces autorizados.

### Auth.ExchangeOAuthCode

Troca o código temporário recebido no retorno do fluxo OAuth 2.0 por um token de acesso do ClickUp.

**Quando usar:** Use no servidor logo após o navegador da pessoa retornar do endereço de autorização, para concluir o login e salvar o token com segurança.

**Rota da API:** `POST /v2/oauth/token`

```go
func (s *AuthService) ExchangeOAuthCode(ctx context.Context, req AuthExchangeOAuthCodeRequest) (AuthExchangeOAuthCodeResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.ClientID` | `StringID` | Não | Identificador do aplicativo OAuth registrado no ClickUp. |
| `req.ClientSecret` | `Secret` | Não | Segredo confidencial do aplicativo OAuth. |
| `req.Code` | `string` | Não | Código de autorização temporário recebido na URL de redirecionamento. |

**Retorno:** `(AuthExchangeOAuthCodeResponse, *Response, error)`. O token de acesso protegido contra vazamento em logs, pronto para autenticar futuras chamadas, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `AccessToken` | `Secret` | Token de acesso OAuth usado para autenticar chamadas em nome do usuário. |

**Erros para tratar:**

- `ErrBadRequest`: O código de autorização expirou, já foi usado ou não corresponde ao aplicativo informado. Inicie o fluxo de autorização novamente.
- `ErrUnauthorized`: O identificador ou o segredo do aplicativo OAuth não foi aceito pelo ClickUp. Confira as credenciais do aplicativo.
- `ErrServer`: O servidor do ClickUp enfrentou uma instabilidade momentânea ao emitir o token. Tente repetir o fluxo em seguida.
- `ErrForbidden`: O token autenticado não tem permissão para acessar este workspace, espaço ou recurso (HTTP 403). Revise os escopos OAuth ou as permissões do usuário no ClickUp.
- `ErrNotFound`: O recurso informado não existe ou não está visível para o usuário autenticado (HTTP 404). Confirme o identificador da tarefa, lista, documento ou workspace.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrRateLimited`: Limite de requisições da API do ClickUp atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter ou RateLimit.Reset antes de fazer nova chamada.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.
- `ErrWriteResponseUnreadable`: O ClickUp aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso no ClickUp antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.Auth.ExchangeOAuthCode(ctx, clickup.AuthExchangeOAuthCodeRequest{
	ClientID:     "app_client_01",
	ClientSecret: clickup.NewSecret("secret_exemplo_123"),
	Code:         "codigo_autorizacao_xyz",
})
if err != nil {
	return err
}
fmt.Println(!res.AccessToken.IsZero())
```

### Auth.GetAuthorizedUser

Consulta o perfil da conta dona do token atualmente configurado no cliente.

**Quando usar:** Use para validar se um token está funcionando logo após conectar a integração e exibir o nome ou e-mail do usuário autenticado.

**Rota da API:** `GET /v2/user`

```go
func (s *AuthService) GetAuthorizedUser(ctx context.Context) (AuthorizedUserResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |

**Retorno:** `(AuthorizedUserResponse, *Response, error)`. Os dados do usuário autenticado, incluindo identificador, nome, e-mail, fuso horário e preferências básicas, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `User` | `User` | Perfil completo do usuário dono das credenciais usadas na requisição. |

**Erros para tratar:**

- `ErrUnauthorized`: O token configurado é inválido ou foi revogado. Peça um novo token à pessoa.
- `ErrRateLimited`: Muitas chamadas em pouco tempo. Aguarde antes de consultar novamente.
- `ErrServer`: Erro interno temporário no ClickUp. Tente novamente em instantes.
- `ErrBadRequest`: O ClickUp recusou os dados enviados (HTTP 400). Revise os parâmetros obrigatórios, tipos de campo e códigos ECODE ou Message no APIError antes de tentar novamente.
- `ErrForbidden`: O token autenticado não tem permissão para acessar este workspace, espaço ou recurso (HTTP 403). Revise os escopos OAuth ou as permissões do usuário no ClickUp.
- `ErrNotFound`: O recurso informado não existe ou não está visível para o usuário autenticado (HTTP 404). Confirme o identificador da tarefa, lista, documento ou workspace.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.
- `ErrWriteResponseUnreadable`: O ClickUp aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso no ClickUp antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.Auth.GetAuthorizedUser(ctx)
if err != nil {
	return err
}
fmt.Println(res.User.ID, res.User.Email)
```

### Auth.GetOIDCJWKS

Obtém o conjunto público de chaves criptográficas do ClickUp usadas para verificar assinaturas de tokens OpenID Connect.

**Quando usar:** Use ao validar localmente a assinatura de um token de identidade emitido pelo ClickUp sem precisar enviar credenciais nesta chamada.

**Rota da API:** `GET /api/v3/utils/oidc/jwks`

```go
func (s *AuthService) GetOIDCJWKS(ctx context.Context) (AuthGetOIDCJWKSResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |

**Retorno:** `(AuthGetOIDCJWKSResponse, *Response, error)`. A lista de chaves públicas com identificador, algoritmo, uso e parâmetros RSA para conferência de assinatura, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Keys` | `[]AuthGetOIDCJWKSResponseKey` | Lista de chaves públicas disponíveis para validação criptográfica. |

**Erros para tratar:**

- `ErrRateLimited`: Limite temporário de requisições excedido. Armazene as chaves em cache local e aguarde antes de consultar novamente.
- `ErrServer`: Instabilidade no servidor ao servir as chaves públicas. Tente novamente em seguida.
- `ErrBadRequest`: O ClickUp recusou os dados enviados (HTTP 400). Revise os parâmetros obrigatórios, tipos de campo e códigos ECODE ou Message no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou expirado (HTTP 401). Verifique as credenciais configuradas ou renove o token OAuth antes de repetir.
- `ErrForbidden`: O token autenticado não tem permissão para acessar este workspace, espaço ou recurso (HTTP 403). Revise os escopos OAuth ou as permissões do usuário no ClickUp.
- `ErrNotFound`: O recurso informado não existe ou não está visível para o usuário autenticado (HTTP 404). Confirme o identificador da tarefa, lista, documento ou workspace.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.
- `ErrWriteResponseUnreadable`: O ClickUp aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso no ClickUp antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.Auth.GetOIDCJWKS(ctx)
if err != nil {
	return err
}
fmt.Println(len(res.Keys))
```

### Auth.GetOIDCUserInfo

Consulta via GET os dados de identidade OpenID Connect do usuário autenticado, conforme os escopos autorizados.

**Quando usar:** Use após a autenticação OAuth com escopos OpenID para obter identificador, nome, foto e e-mail verificado do usuário.

**Rota da API:** `GET /api/v3/users/userinfo`

```go
func (s *AuthService) GetOIDCUserInfo(ctx context.Context) (AuthGetOIDCUserInfoResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |

**Retorno:** `(AuthGetOIDCUserInfoResponse, *Response, error)`. As informações de identidade disponíveis para os escopos concedidos, como identificador de sujeito, nome, avatar e e-mail, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Sub` | `string` | Identificador do usuário no ClickUp representado como texto. |
| `Name` | `string` | Nome completo de exibição do usuário; exige o escopo de perfil. |
| `GivenName` | `string` | Primeiro nome do usuário; exige o escopo de perfil. |
| `FamilyName` | `string` | Sobrenome do usuário, ou vazio quando desconhecido; exige o escopo de perfil. |
| `Picture` | `string` | Endereço da foto de perfil do usuário, ausente quando não há avatar; exige o escopo de perfil. |
| `Email` | `string` | Endereço de e-mail do usuário; exige o escopo de e-mail. |
| `EmailVerified` | `bool` | Indica se o endereço de e-mail foi verificado; exige o escopo de e-mail. |

**Erros para tratar:**

- `ErrUnauthorized`: O token OAuth não foi aceito ou não tem escopo OpenID válido. Refaça a autorização com os escopos necessários.
- `ErrForbidden`: O token não possui permissão para ler os dados de perfil solicitados.
- `ErrRateLimited`: Limite de chamadas atingido. Espere antes de tentar novamente.
- `ErrBadRequest`: O ClickUp recusou os dados enviados (HTTP 400). Revise os parâmetros obrigatórios, tipos de campo e códigos ECODE ou Message no APIError antes de tentar novamente.
- `ErrNotFound`: O recurso informado não existe ou não está visível para o usuário autenticado (HTTP 404). Confirme o identificador da tarefa, lista, documento ou workspace.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.
- `ErrWriteResponseUnreadable`: O ClickUp aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso no ClickUp antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.Auth.GetOIDCUserInfo(ctx)
if err != nil {
	return err
}
fmt.Println(res.Sub, res.Email)
```

### Auth.PostOIDCUserInfo

Consulta via POST os dados de identidade OpenID Connect do usuário autenticado, seguindo a alternativa prevista pelo padrão OIDC.

**Quando usar:** Use quando sua arquitetura ou proxy exigir a consulta ao endpoint de perfil OIDC pelo método POST em vez de GET.

**Rota da API:** `POST /api/v3/users/userinfo`

```go
func (s *AuthService) PostOIDCUserInfo(ctx context.Context) (AuthGetOIDCUserInfoResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |

**Retorno:** `(AuthGetOIDCUserInfoResponse, *Response, error)`. As informações de identidade do usuário conforme os escopos concedidos, como identificador, nome, avatar e e-mail, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Sub` | `string` | Identificador do usuário no ClickUp representado como texto. |
| `Name` | `string` | Nome completo de exibição do usuário; exige o escopo de perfil. |
| `GivenName` | `string` | Primeiro nome do usuário; exige o escopo de perfil. |
| `FamilyName` | `string` | Sobrenome do usuário, ou vazio quando desconhecido; exige o escopo de perfil. |
| `Picture` | `string` | Endereço da foto de perfil do usuário, ausente quando não há avatar; exige o escopo de perfil. |
| `Email` | `string` | Endereço de e-mail do usuário; exige o escopo de e-mail. |
| `EmailVerified` | `bool` | Indica se o endereço de e-mail foi verificado; exige o escopo de e-mail. |

**Erros para tratar:**

- `ErrUnauthorized`: O token OAuth foi rejeitado ou não inclui o escopo OpenID exigido.
- `ErrForbidden`: A credencial não tem autorização para acessar este endpoint.
- `ErrRateLimited`: A cota temporária de requisições foi ultrapassada. Aguarde antes de repetir.
- `ErrBadRequest`: O ClickUp recusou os dados enviados (HTTP 400). Revise os parâmetros obrigatórios, tipos de campo e códigos ECODE ou Message no APIError antes de tentar novamente.
- `ErrNotFound`: O recurso informado não existe ou não está visível para o usuário autenticado (HTTP 404). Confirme o identificador da tarefa, lista, documento ou workspace.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.
- `ErrWriteResponseUnreadable`: O ClickUp aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso no ClickUp antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.Auth.PostOIDCUserInfo(ctx)
if err != nil {
	return err
}
fmt.Println(res.Sub, res.Name)
```

