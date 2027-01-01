# Users (Brevo SDK para Go)

Gerencia usuários convidados, permissões e acessos na conta Brevo.

### Users.CreateCustomRole

Cria um perfil (papel) personalizado de permissões na organização para padronizar o acesso de membros da equipe.

**Quando usar:** Ao definir um conjunto reutilizável de permissões por área, como marketing ou suporte, antes de convidar a equipe.

**Rota da API:** `POST /organization/roles`

```go
func (s *UsersService) CreateCustomRole(ctx context.Context, req CustomRoleParams) (StringIDResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.Name` | `string` | Sim | Nome do perfil personalizado de permissões. |
| `req.AllFeaturesAccess` | `*bool` | Não | Quando verdadeiro, libera acesso completo a todos os recursos disponíveis da organização. |
| `req.Privileges.Feature` | `string` | Sim | Nome do recurso ou módulo da Brevo ao qual o conjunto de permissões se aplica. |
| `req.Privileges.Permissions` | `[]string` | Sim | Lista de permissões concedidas dentro desse recurso. |

**Retorno:** `(StringIDResult, *Response, error)`. Devolve o identificador em texto do perfil criado (StringIDResult), a resposta HTTP e um erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único em formato de texto do recurso criado ou referenciado. |

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.Users.CreateCustomRole(ctx, brevo.CustomRoleParams{
	Name: "Analista de Suporte",
	Privileges: []brevo.CustomRoleParamsPrivilegeItem{
		{Feature: "conversations", Permissions: []string{"view", "reply"}},
	},
})
if err != nil {
	return err
}
fmt.Println(res.ID)
```

### Users.DeleteCustomRole

Exclui permanentemente um perfil personalizado de permissões da organização. Esta ação não pode ser desfeita.

**Quando usar:** Para remover um perfil de acesso sob medida que deixou de ser usado na governança da organização.

**Rota da API:** `DELETE /organization/roles/{roleId}`

```go
func (s *UsersService) DeleteCustomRole(ctx context.Context, roleID string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `roleID` | `string` | Sim | Identificador do perfil personalizado que será excluído. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo e um erro se a operação falhar.

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
resp, err := client.Users.DeleteCustomRole(ctx, "role-suporte-01")
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Users.GetCustomRole

Consulta os detalhes e as permissões de um perfil personalizado específico da organização.

**Quando usar:** Para conferir quais recursos e permissões compõem um perfil personalizado e quantos membros o utilizam.

**Rota da API:** `GET /organization/roles/{roleId}`

```go
func (s *UsersService) GetCustomRole(ctx context.Context, roleID string) (UsersGetCustomRoleResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `roleID` | `string` | Sim | Identificador do perfil personalizado que você deseja consultar. |

**Retorno:** `(UsersGetCustomRoleResult, *Response, error)`. Devolve os dados do perfil personalizado (UsersGetCustomRoleResult), a resposta HTTP e um erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do perfil personalizado. |
| `Name` | `string` | Nome do perfil personalizado exibido na gestão de usuários. |
| `UsersCount` | `int64` | Quantidade de usuários atualmente atribuídos a este perfil. |
| `Privileges` | `[]UsersGetCustomRoleResultPrivilegeItem` | Lista de recursos da plataforma e as permissões concedidas neste perfil. |

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
role, _, err := client.Users.GetCustomRole(ctx, "role-suporte-01")
if err != nil {
	return err
}
fmt.Println(role.Name, role.UsersCount)
```

### Users.GetPermissions

Consulta as permissões atualmente atribuídas a um usuário da organização pelo seu endereço de e-mail.

**Quando usar:** Durante revisões de segurança ou suporte interno, para conferir o nível de acesso atual de um membro específico.

**Rota da API:** `GET /organization/user/{email}/permissions`

```go
func (s *UsersService) GetPermissions(ctx context.Context, email string) (UsersGetPermissionsResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `email` | `string` | Sim | Endereço de e-mail do usuário da organização cujas permissões serão consultadas. |

**Retorno:** `(UsersGetPermissionsResult, *Response, error)`. Devolve as permissões do usuário (UsersGetPermissionsResult), a resposta HTTP e um erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Email` | `string` | Endereço de e-mail do usuário consultado. |
| `Role` | `*UsersGetPermissionsResultRole` | Perfil personalizado ao qual o usuário está vinculado, quando aplicável. |
| `Privileges` | `[]UsersGetCustomRoleResultPrivilegeItem` | Lista de permissões granulares concedidas ao usuário por recurso da plataforma. |
| `Status` | `string` | Situação atual do usuário convidado na organização. |

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
perms, _, err := client.Users.GetPermissions(ctx, "ana@example.com")
if err != nil {
	return err
}
fmt.Println(perms.Email, perms.Status)
```

### Users.ListCustomRoles

Lista os perfis personalizados de permissões cadastrados na organização, com suporte a busca e paginação.

**Quando usar:** Ao exibir ou sincronizar os perfis de permissão cadastrados na conta para atribuí-los a novos usuários.

**Rota da API:** `GET /organization/roles`

```go
func (s *UsersService) ListCustomRoles(ctx context.Context, opts *UsersListCustomRolesOptions) (UsersListCustomRolesResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.Page` | `*int64` | Não | Número da página de resultados que você deseja consultar. |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de perfis personalizados retornados por página. |
| `opts.Search` | `string` | Não | Termo de busca para filtrar os perfis pelo nome. |

**Retorno:** `(UsersListCustomRolesResult, *Response, error)`. Devolve a lista de perfis personalizados encontrados (UsersListCustomRolesResult), a resposta HTTP e um erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Count` | `int64` | Quantidade total de perfis personalizados encontrados. |
| `CurrentPage` | `int64` | Número da página atual retornada na resposta. |
| `TotalPages` | `int64` | Quantidade total de páginas disponíveis para a consulta. |
| `Roles` | `[]UsersListCustomRolesResultRoleItem` | Lista de perfis personalizados desta página. |

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
page := int64(1)
limit := int64(20)
res, _, err := client.Users.ListCustomRoles(ctx, &brevo.UsersListCustomRolesOptions{
	Page:   &page,
	Limit:  &limit,
	Search: "Suporte",
})
if err != nil {
	return err
}
fmt.Println(res.Count)
```

### Users.ListInvited

Lista todos os usuários convidados e ativos vinculados à organização.

**Quando usar:** Para auditar quem já tem acesso ativo e quais convites ainda estão pendentes de aceite na organização.

**Rota da API:** `GET /organization/invited/users`

```go
func (s *UsersService) ListInvited(ctx context.Context) (UsersListInvitedResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |

**Retorno:** `(UsersListInvitedResult, *Response, error)`. Devolve a lista de usuários da organização (UsersListInvitedResult), a resposta HTTP e um erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Users` | `[]UsersListInvitedResultUserItem` | Lista de usuários convidados e seus níveis de acesso. |

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.Users.ListInvited(ctx)
if err != nil {
	return err
}
fmt.Println(len(res.Users))
```

### Users.ResendOrCancelInvitation

Reenvia o e-mail de convite ou cancela um convite pendente de acesso à organização. Quando usada para reenviar, esta operação dispara um novo e-mail real ao usuário convidado.

**Quando usar:** Quando um convidado não recebeu o e-mail de entrada ou quando o convite pendente precisa ser cancelado.

**Rota da API:** `PUT /organization/user/invitation/{action}/{email}`

```go
func (s *UsersService) ResendOrCancelInvitation(ctx context.Context, action string, email string) (UsersRevokePermissionResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `action` | `string` | Sim | Ação a executar sobre o convite pendente (como reenviar ou cancelar). |
| `email` | `string` | Sim | Endereço de e-mail do usuário cujo convite será reenviado ou cancelado. |

**Retorno:** `(UsersRevokePermissionResult, *Response, error)`. Devolve o resultado da ação sobre o convite (UsersRevokePermissionResult), a resposta HTTP e um erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CreditNotes` | `[]string` | Lista de notas de crédito emitidas em decorrência da revogação do acesso. |
| `Status` | `string` | Situação retornada pela operação de revogação na API. |

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.Users.ResendOrCancelInvitation(ctx, "resend", "ana@example.com")
if err != nil {
	return err
}
fmt.Println(res.Status)
```

### Users.RevokePermission

Revoga imediatamente o acesso e as permissões de um usuário na organização, retirando-o da conta.

**Quando usar:** No desligamento de um colaborador ou troca de função, para retirar imediatamente o acesso à conta.

**Rota da API:** `PUT /organization/user/invitation/revoke/{email}`

```go
func (s *UsersService) RevokePermission(ctx context.Context, email string) (UsersRevokePermissionResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `email` | `string` | Sim | Endereço de e-mail do usuário que perderá o acesso à organização. |

**Retorno:** `(UsersRevokePermissionResult, *Response, error)`. Devolve a confirmação da revogação de acesso (UsersRevokePermissionResult), a resposta HTTP e um erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CreditNotes` | `[]string` | Lista de notas de crédito emitidas em decorrência da revogação do acesso. |
| `Status` | `string` | Situação retornada pela operação de revogação na API. |

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.Users.RevokePermission(ctx, "ana@example.com")
if err != nil {
	return err
}
fmt.Println(res.Status)
```

### Users.SendInvitation

Envia um convite por e-mail para um novo usuário entrar na organização com as permissões ou perfil escolhidos. Esta operação dispara um e-mail real de convite ao destinatário.

**Quando usar:** No onboarding de um novo integrante da equipe, liberando acesso com um perfil pronto ou permissões específicas.

**Rota da API:** `POST /organization/user/invitation/send`

```go
func (s *UsersService) SendInvitation(ctx context.Context, req InviteUserParams) (UsersSendInvitationResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.AllFeaturesAccess` | `*bool` | Não | Quando verdadeiro, concede acesso total a todos os recursos da organização. |
| `req.Email` | `string` | Sim | Endereço de e-mail da pessoa que receberá o convite de acesso. |
| `req.Privileges.Feature` | `string` | Não | Nome do recurso da Brevo para o qual você define permissões específicas. |
| `req.Privileges.Permissions` | `[]string` | Não | Lista de permissões atribuídas ao usuário naquele recurso. |
| `req.RoleID` | `string` | Não | Identificador de um perfil personalizado existente para aplicar ao usuário convidado. |

**Retorno:** `(UsersSendInvitationResult, *Response, error)`. Devolve a confirmação do envio do convite (UsersSendInvitationResult), a resposta HTTP e um erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `InvoiceID` | `[]string` | Lista de identificadores de faturas geradas pela inclusão do usuário, quando aplicável. |
| `Status` | `string` | Situação retornada pela operação de envio de convite na API. |

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.Users.SendInvitation(ctx, brevo.InviteUserParams{
	Email:  "ana@example.com",
	RoleID: "role-suporte-01",
})
if err != nil {
	return err
}
fmt.Println(res.Status)
```

### Users.UpdateCustomRole

Atualiza o nome e o conjunto de permissões de um perfil personalizado existente na organização.

**Quando usar:** Para ajustar o nome ou expandir e restringir os recursos permitidos em um perfil personalizado já atribuído.

**Rota da API:** `PUT /organization/roles/{roleId}`

```go
func (s *UsersService) UpdateCustomRole(ctx context.Context, roleID string, req CustomRoleParams) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `roleID` | `string` | Sim | Identificador do perfil personalizado que será atualizado. |
| `req.Name` | `string` | Sim | Novo nome do perfil personalizado. |
| `req.AllFeaturesAccess` | `*bool` | Não | Atualiza se o perfil concede acesso a todos os recursos da organização. |
| `req.Privileges.Feature` | `string` | Sim | Nome do recurso da Brevo cuja permissão está sendo definida. |
| `req.Privileges.Permissions` | `[]string` | Sim | Lista atualizada de permissões permitidas nesse recurso. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo e um erro se a operação falhar.

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
resp, err := client.Users.UpdateCustomRole(ctx, "role-suporte-01", brevo.CustomRoleParams{
	Name: "Suporte Senior",
	Privileges: []brevo.CustomRoleParamsPrivilegeItem{
		{Feature: "conversations", Permissions: []string{"view", "reply", "assign"}},
	},
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Users.UpdatePermission

Atualiza as permissões ou o perfil personalizado de um usuário que já faz parte da organização.

**Quando usar:** Quando um membro muda de área e precisa receber outro perfil ou um novo conjunto de permissões na conta.

**Rota da API:** `POST /organization/user/update/permissions`

```go
func (s *UsersService) UpdatePermission(ctx context.Context, req InviteUserParams) (UsersUpdatePermissionResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.AllFeaturesAccess` | `*bool` | Não | Define se o usuário passa a ter acesso completo a todos os recursos da organização. |
| `req.Email` | `string` | Sim | Endereço de e-mail do usuário cujas permissões serão alteradas. |
| `req.Privileges.Feature` | `string` | Não | Nome do recurso da Brevo ao qual as novas permissões se aplicam. |
| `req.Privileges.Permissions` | `[]string` | Não | Lista atualizada de permissões concedidas ao usuário nesse recurso. |
| `req.RoleID` | `string` | Não | Identificador do perfil personalizado que será associado ao usuário. |

**Retorno:** `(UsersUpdatePermissionResult, *Response, error)`. Devolve a confirmação da atualização de permissões (UsersUpdatePermissionResult), a resposta HTTP e um erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CreditNotes` | `[]string` | Lista de notas de crédito geradas após reduzir ou ajustar o acesso do usuário. |
| `InvoiceID` | `[]string` | Lista de identificadores de faturas geradas após ampliar o acesso do usuário. |
| `Status` | `string` | Situação retornada pela operação de atualização de permissões na API. |

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.Users.UpdatePermission(ctx, brevo.InviteUserParams{
	Email:  "ana@example.com",
	RoleID: "role-marketing-02",
})
if err != nil {
	return err
}
fmt.Println(res.Status)
```

