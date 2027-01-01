# Agents (Chatwoot SDK para Go)

Adiciona, lista, atualiza e remove agentes humanos da conta no Chatwoot.

### Agents.Create

Adiciona um novo agente ou administrador à conta do Chatwoot. Esta operação de escrita não é repetida automaticamente em caso de falha.

**Quando usar:** No provisionamento automático de colaboradores recém-contratados que precisam entrar na fila de atendimento.

**Rota da API:** `POST /api/v1/accounts/{account_id}/agents`

```go
func (s *AgentsService) Create(ctx context.Context, accountID int64, in AgentCreate) (Agent, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `in.Name` | `string` | Sim | Nome completo do agente exibido na conta. |
| `in.Email` | `string` | Sim | Endereço de e-mail usado para identificar e convidar o agente na conta. |
| `in.Role` | `AgentRole` | Sim | Papel de permissão do usuário na conta: agent (atendente padrão) ou administrator (administrador). |
| `in.Availability` | `AvailabilityStatus` | Não | Status inicial de disponibilidade do agente (por exemplo, online, busy ou offline). |
| `in.AvailabilityStatus` | `AvailabilityStatus` | Não | Campo alternativo para definir o status inicial de disponibilidade do agente (online, busy ou offline). |
| `in.AutoOffline` | `*bool` | Não | Quando ligado (true), ativa a troca automática para o status offline quando o agente fica inativo. |
| `in.CustomRoleID` | `*int64` | Não | Identificador numérico de um papel personalizado de plano Enterprise atribuído ao agente. |

**Retorno:** `(Agent, *Response, error)`. Devolve o agente criado em Agent, os metadados da resposta HTTP e um erro se o cadastro falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica o usuário ou agente na conta. |
| `AccountID` | `int64` | Número que identifica a conta à qual o agente pertence. |
| `Name` | `string` | Nome completo do agente cadastrado na plataforma. |
| `AvailableName` | `string` | Nome público exibido aos clientes durante as conversas. |
| `Email` | `string` | Endereço de e-mail usado pelo agente para acesso e notificações. |
| `Role` | `AgentRole` | Nível de permissão do agente na conta ("agent" para atendente ou "administrator" para administrador). |
| `AvailabilityStatus` | `AvailabilityStatus` | Situação atual de disponibilidade do agente no atendimento ("online", "busy" ou "offline"). |
| `AutoOffline` | `bool` | Indica se o sistema deve colocar o agente como offline automaticamente quando ele fica ausente. |
| `Confirmed` | `bool` | Indica se o agente já confirmou o próprio endereço de e-mail. |
| `Thumbnail` | `string` | Endereço web (URL) da foto de perfil exibida para o agente. |
| `CustomRoleID` | `*int64` | Identificador da função corporativa personalizada atribuída ao agente, quando existe. |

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
agent, _, err := client.Agents.Create(ctx, 1, chatwoot.AgentCreate{
	Name:  "Ana Souza",
	Email: "ana@example.com",
	Role:  chatwoot.AgentRoleAgent,
})
if err != nil {
	return err
}
_ = agent
```

### Agents.Delete

Remove um agente da conta e revoga o acesso dele de forma permanente. Esta ação não pode ser desfeita e não é repetida automaticamente em caso de falha.

**Quando usar:** No desligamento de um colaborador, para encerrar o vínculo dele com a conta via automação de RH.

**Rota da API:** `DELETE /api/v1/accounts/{account_id}/agents/{id}`

```go
func (s *AgentsService) Delete(ctx context.Context, accountID, agentID int64) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `agentID` | `int64` | Sim | Identificador numérico positivo do agente que será removido da conta. |

**Retorno:** `(*Response, error)`. Devolve os metadados da resposta HTTP e um erro se a remoção falhar.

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
if _, err := client.Agents.Delete(ctx, 1, 42); err != nil {
	return err
}
```

### Agents.List

Lista todos os agentes e administradores vinculados à conta.

**Quando usar:** Para mapear nomes, papéis e disponibilidade da equipe antes de distribuir conversas ou sincronizar diretórios internos.

**Rota da API:** `GET /api/v1/accounts/{account_id}/agents`

```go
func (s *AgentsService) List(ctx context.Context, accountID int64) ([]Agent, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |

**Retorno:** `([]Agent, *Response, error)`. Devolve a lista de agentes em []Agent, os metadados da resposta HTTP e um erro se a consulta falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica o usuário ou agente na conta. |
| `AccountID` | `int64` | Número que identifica a conta à qual o agente pertence. |
| `Name` | `string` | Nome completo do agente cadastrado na plataforma. |
| `AvailableName` | `string` | Nome público exibido aos clientes durante as conversas. |
| `Email` | `string` | Endereço de e-mail usado pelo agente para acesso e notificações. |
| `Role` | `AgentRole` | Nível de permissão do agente na conta ("agent" para atendente ou "administrator" para administrador). |
| `AvailabilityStatus` | `AvailabilityStatus` | Situação atual de disponibilidade do agente no atendimento ("online", "busy" ou "offline"). |
| `AutoOffline` | `bool` | Indica se o sistema deve colocar o agente como offline automaticamente quando ele fica ausente. |
| `Confirmed` | `bool` | Indica se o agente já confirmou o próprio endereço de e-mail. |
| `Thumbnail` | `string` | Endereço web (URL) da foto de perfil exibida para o agente. |
| `CustomRoleID` | `*int64` | Identificador da função corporativa personalizada atribuída ao agente, quando existe. |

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
agents, _, err := client.Agents.List(ctx, 1)
if err != nil {
	return err
}
_ = agents
```

### Agents.Update

Altera o papel, a disponibilidade ou o modo offline automático de um agente da conta. Esta operação de escrita não é repetida automaticamente em caso de falha.

**Quando usar:** Ao promover um atendente a administrador ou ajustar a disponibilidade dele conforme a escala de plantão.

**Rota da API:** `PATCH /api/v1/accounts/{account_id}/agents/{id}`

```go
func (s *AgentsService) Update(ctx context.Context, accountID, agentID int64, in AgentUpdate) (Agent, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `agentID` | `int64` | Sim | Identificador numérico positivo do agente que será atualizado. |
| `in.Role` | `*AgentRole` | Não | Novo papel de permissão do agente na conta: agent ou administrator. |
| `in.Availability` | `*AvailabilityStatus` | Não | Novo status de disponibilidade do agente (online, busy ou offline). |
| `in.AutoOffline` | `*bool` | Não | Quando ligado (true), ativa a troca automática para offline; quando desligado (false), desativa esse comportamento. |
| `in.CustomRoleID` | `*int64` | Não | Novo identificador de papel personalizado Enterprise atribuído ao agente. |

**Retorno:** `(Agent, *Response, error)`. Devolve o agente atualizado em Agent, os metadados da resposta HTTP e um erro se a atualização falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica o usuário ou agente na conta. |
| `AccountID` | `int64` | Número que identifica a conta à qual o agente pertence. |
| `Name` | `string` | Nome completo do agente cadastrado na plataforma. |
| `AvailableName` | `string` | Nome público exibido aos clientes durante as conversas. |
| `Email` | `string` | Endereço de e-mail usado pelo agente para acesso e notificações. |
| `Role` | `AgentRole` | Nível de permissão do agente na conta ("agent" para atendente ou "administrator" para administrador). |
| `AvailabilityStatus` | `AvailabilityStatus` | Situação atual de disponibilidade do agente no atendimento ("online", "busy" ou "offline"). |
| `AutoOffline` | `bool` | Indica se o sistema deve colocar o agente como offline automaticamente quando ele fica ausente. |
| `Confirmed` | `bool` | Indica se o agente já confirmou o próprio endereço de e-mail. |
| `Thumbnail` | `string` | Endereço web (URL) da foto de perfil exibida para o agente. |
| `CustomRoleID` | `*int64` | Identificador da função corporativa personalizada atribuída ao agente, quando existe. |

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
role := chatwoot.AgentRoleAdministrator
availability := chatwoot.AvailabilityOnline
agent, _, err := client.Agents.Update(ctx, 1, 42, chatwoot.AgentUpdate{
	Role:         &role,
	Availability: &availability,
})
if err != nil {
	return err
}
_ = agent
```

