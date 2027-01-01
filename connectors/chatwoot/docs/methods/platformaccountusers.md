# PlatformAccountUsers (Chatwoot SDK para Go)

Gerencia vínculos de usuários em contas por meio da API de Plataforma do Chatwoot.

### PlatformAccountUsers.Create

Vincula um usuário existente a uma conta usando a Platform API, definindo o papel dele na conta. O SDK nunca repete esta operação automaticamente em caso de falha.

**Quando usar:** Durante o provisionamento automatizado de clientes em SaaS multi-tenant, para dar acesso a um usuário em uma conta.

**Rota da API:** `POST /platform/api/v1/accounts/{account_id}/account_users`

```go
func (s *PlatformAccountUsersService) Create(ctx context.Context, accountID int64, in PlatformAccountUserCreate) (PlatformAccountUser, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `in.UserID` | `int64` | Sim | Identificador numérico do usuário que será vinculado à conta. |
| `in.Role` | `AgentRole` | Sim | Papel atribuído ao usuário na conta: agent (agente padrão) ou administrator (administrador da conta). |

**Retorno:** `(PlatformAccountUser, *Response, error)`. Devolve o registro de vínculo criado entre usuário e conta, a resposta HTTP e um erro se a chamada falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `AccountID` | `int64` | Número identificador da conta à qual o usuário está vinculado. |
| `UserID` | `int64` | Número identificador do usuário vinculado à conta. |
| `Role` | `AgentRole` | Papel do usuário na conta: "agent" (agente) ou "administrator" (administrador). |

**Erros para tratar:**

- `ErrBadRequest`: O Chatwoot recusou a requisição por dados inválidos ou faltantes (HTTP 400). Confira os parâmetros obrigatórios e o formato dos campos antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente ou inválido (HTTP 401). Verifique se o api_access_token ou Bearer token está ativo e compatível com a API usada (Aplicação ou Plataforma).
- `ErrForbidden`: O usuário ou bot autenticado não tem permissão para acessar este recurso (HTTP 403). Revise o papel do agente ou o escopo do token de plataforma.
- `ErrNotFound`: O recurso solicitado não foi encontrado no Chatwoot (HTTP 404). Confirme o accountID e o identificador do item antes de prosseguir.
- `ErrConflict`: Conflito com um registro já existente no Chatwoot (HTTP 409). Consulte o item atual para decidir se deve atualizar em vez de criar novamente.
- `ErrUnprocessableEntity`: O Chatwoot recusou os dados por regra de validação (HTTP 422). Leia o campo Message ou Errors do APIError para corrigir o campo rejeitado.
- `ErrRateLimited`: Limite de requisições do servidor Chatwoot atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Erro interno no servidor Chatwoot (HTTP 500 a 599). Para consultas, tente novamente após aguardar; para escritas e envios de mensagem, verifique o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou filtre a consulta se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Chatwoot aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
platform, err := chatwoot.NewPlatformClient(
	chatwoot.WithBaseURL("https://chat.example.com"),
	chatwoot.WithAPIKey(chatwoot.NewSecret("cw-platform-exemplo")),
)
if err != nil {
	return err
}
membership, _, err := platform.AccountUsers.Create(ctx, 1, chatwoot.PlatformAccountUserCreate{
	UserID: 7,
	Role:   chatwoot.AgentRoleAdministrator,
})
if err != nil {
	return err
}
_ = membership
```

### PlatformAccountUsers.Delete

Remove o vínculo de um usuário com a conta via Platform API, revogando o acesso dele à conta. Esta operação destrutiva de permissão nunca é repetida automaticamente em caso de falha.

**Quando usar:** Ao cancelar a licença de um membro em uma conta gerenciada, mantendo o cadastro global do usuário na instalação.

**Rota da API:** `DELETE /platform/api/v1/accounts/{account_id}/account_users`

```go
func (s *PlatformAccountUsersService) Delete(ctx context.Context, accountID, userID int64) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `userID` | `int64` | Sim | Identificador numérico do usuário cujo acesso à conta será removido. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da remoção e um erro se a chamada falhar.

**Erros para tratar:**

- `ErrBadRequest`: O Chatwoot recusou a requisição por dados inválidos ou faltantes (HTTP 400). Confira os parâmetros obrigatórios e o formato dos campos antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente ou inválido (HTTP 401). Verifique se o api_access_token ou Bearer token está ativo e compatível com a API usada (Aplicação ou Plataforma).
- `ErrForbidden`: O usuário ou bot autenticado não tem permissão para acessar este recurso (HTTP 403). Revise o papel do agente ou o escopo do token de plataforma.
- `ErrNotFound`: O recurso solicitado não foi encontrado no Chatwoot (HTTP 404). Confirme o accountID e o identificador do item antes de prosseguir.
- `ErrConflict`: Conflito com um registro já existente no Chatwoot (HTTP 409). Consulte o item atual para decidir se deve atualizar em vez de criar novamente.
- `ErrUnprocessableEntity`: O Chatwoot recusou os dados por regra de validação (HTTP 422). Leia o campo Message ou Errors do APIError para corrigir o campo rejeitado.
- `ErrRateLimited`: Limite de requisições do servidor Chatwoot atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Erro interno no servidor Chatwoot (HTTP 500 a 599). Para consultas, tente novamente após aguardar; para escritas e envios de mensagem, verifique o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou filtre a consulta se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Chatwoot aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
platform, err := chatwoot.NewPlatformClient(
	chatwoot.WithBaseURL("https://chat.example.com"),
	chatwoot.WithAPIKey(chatwoot.NewSecret("cw-platform-exemplo")),
)
if err != nil {
	return err
}
_, err = platform.AccountUsers.Delete(ctx, 1, 7)
if err != nil {
	return err
}
```

### PlatformAccountUsers.List

Lista todos os usuários vinculados a uma conta e seus respectivos papéis pela Platform API.

**Quando usar:** Para conferir quem tem acesso a uma conta específica e qual papel cada pessoa exerce nela.

**Rota da API:** `GET /platform/api/v1/accounts/{account_id}/account_users`

```go
func (s *PlatformAccountUsersService) List(ctx context.Context, accountID int64) ([]PlatformAccountUser, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |

**Retorno:** `([]PlatformAccountUser, *Response, error)`. Devolve a lista de vínculos entre usuários e a conta, a resposta HTTP e um erro se a chamada falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `AccountID` | `int64` | Número identificador da conta à qual o usuário está vinculado. |
| `UserID` | `int64` | Número identificador do usuário vinculado à conta. |
| `Role` | `AgentRole` | Papel do usuário na conta: "agent" (agente) ou "administrator" (administrador). |

**Erros para tratar:**

- `ErrBadRequest`: O Chatwoot recusou a requisição por dados inválidos ou faltantes (HTTP 400). Confira os parâmetros obrigatórios e o formato dos campos antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente ou inválido (HTTP 401). Verifique se o api_access_token ou Bearer token está ativo e compatível com a API usada (Aplicação ou Plataforma).
- `ErrForbidden`: O usuário ou bot autenticado não tem permissão para acessar este recurso (HTTP 403). Revise o papel do agente ou o escopo do token de plataforma.
- `ErrNotFound`: O recurso solicitado não foi encontrado no Chatwoot (HTTP 404). Confirme o accountID e o identificador do item antes de prosseguir.
- `ErrConflict`: Conflito com um registro já existente no Chatwoot (HTTP 409). Consulte o item atual para decidir se deve atualizar em vez de criar novamente.
- `ErrUnprocessableEntity`: O Chatwoot recusou os dados por regra de validação (HTTP 422). Leia o campo Message ou Errors do APIError para corrigir o campo rejeitado.
- `ErrRateLimited`: Limite de requisições do servidor Chatwoot atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Erro interno no servidor Chatwoot (HTTP 500 a 599). Para consultas, tente novamente após aguardar; para escritas e envios de mensagem, verifique o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou filtre a consulta se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Chatwoot aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
platform, err := chatwoot.NewPlatformClient(
	chatwoot.WithBaseURL("https://chat.example.com"),
	chatwoot.WithAPIKey(chatwoot.NewSecret("cw-platform-exemplo")),
)
if err != nil {
	return err
}
members, _, err := platform.AccountUsers.List(ctx, 1)
if err != nil {
	return err
}
_ = members
```

