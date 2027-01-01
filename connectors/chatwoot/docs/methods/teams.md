# Teams (Chatwoot SDK para Go)

Cria, gerencia e remove equipes de atendimento e seus agentes membros.

### Teams.AddMembers

Adiciona agentes a uma equipe da conta. O SDK nunca repete esta operação automaticamente em caso de falha.

**Quando usar:** Ao integrar novos operadores em uma equipe existente sem remover os membros que já fazem parte dela.

**Rota da API:** `POST /api/v1/accounts/{account_id}/teams/{team_id}/team_members`

```go
func (s *TeamsService) AddMembers(ctx context.Context, accountID, teamID int64, userIDs []int64) ([]Agent, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `teamID` | `int64` | Sim | Identificador numérico da equipe que receberá os novos agentes. |
| `userIDs` | `[]int64` | Sim | Lista de identificadores numéricos dos agentes que serão adicionados à equipe. |

**Retorno:** `([]Agent, *Response, error)`. Devolve a lista atualizada de agentes da equipe, a resposta HTTP e um erro se a chamada falhar.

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
members, _, err := client.Teams.AddMembers(ctx, 1, 4, []int64{7, 8})
if err != nil {
	return err
}
_ = members
```

### Teams.Create

Cria uma nova equipe de atendimento ou vendas na conta. O SDK nunca repete esta operação automaticamente em caso de falha.

**Quando usar:** Ao estruturar uma nova fila funcional, como Financeiro ou Suporte N2, para rotear conversas.

**Rota da API:** `POST /api/v1/accounts/{account_id}/teams`

```go
func (s *TeamsService) Create(ctx context.Context, accountID int64, in TeamCreate) (Team, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `in.Name` | `string` | Sim | Nome de exibição da nova equipe. |
| `in.Description` | `*string` | Não | Texto opcional descrevendo a responsabilidade da equipe. |
| `in.AllowAutoAssign` | `*bool` | Não | Quando verdadeiro, ativa a distribuição automática de conversas entre os agentes da equipe. |
| `in.Icon` | `*string` | Não | Identificador opcional de ícone exibido para a equipe. |
| `in.IconColor` | `*string` | Não | Cor opcional do ícone da equipe em código hexadecimal. |

**Retorno:** `(Team, *Response, error)`. Devolve a equipe criada com seu identificador e configurações, a resposta HTTP e um erro se a chamada falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica a equipe. |
| `AccountID` | `int64` | Número identificador da conta à qual a equipe pertence. |
| `Name` | `string` | Nome da equipe exibido no painel do Chatwoot. |
| `Description` | `string` | Texto descrevendo o foco ou a responsabilidade da equipe. |
| `AllowAutoAssign` | `bool` | Indica se conversas atribuídas a esta equipe podem ser distribuídas automaticamente entre seus membros. |
| `Icon` | `string` | Identificador opcional do ícone exibido para a equipe no painel. |
| `IconColor` | `string` | Cor hexadecimal opcional aplicada ao ícone da equipe. |
| `IsMember` | `bool` | Indica se o usuário autenticado faz parte desta equipe. |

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
autoAssign := true
team, _, err := client.Teams.Create(ctx, 1, chatwoot.TeamCreate{
	Name:            "Financeiro",
	AllowAutoAssign: &autoAssign,
})
if err != nil {
	return err
}
_ = team
```

### Teams.Delete

Exclui permanentemente uma equipe da conta. Esta ação não pode ser desfeita e nunca é repetida automaticamente em caso de falha.

**Quando usar:** Ao encerrar uma equipe desativada na operação para manter a lista de filas organizada.

**Rota da API:** `DELETE /api/v1/accounts/{account_id}/teams/{team_id}`

```go
func (s *TeamsService) Delete(ctx context.Context, accountID, teamID int64) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `teamID` | `int64` | Sim | Identificador numérico da equipe que será excluída permanentemente. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da exclusão e um erro se a chamada falhar.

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
_, err := client.Teams.Delete(ctx, 1, 4)
if err != nil {
	return err
}
```

### Teams.Get

Consulta os detalhes e configurações de uma equipe específica da conta.

**Quando usar:** Para conferir as regras de atribuição automática ou a descrição de uma equipe antes de alterá-la.

**Rota da API:** `GET /api/v1/accounts/{account_id}/teams/{team_id}`

```go
func (s *TeamsService) Get(ctx context.Context, accountID, teamID int64) (Team, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `teamID` | `int64` | Sim | Identificador numérico da equipe que você quer consultar. |

**Retorno:** `(Team, *Response, error)`. Devolve os dados da equipe encontrada, a resposta HTTP e um erro se a chamada falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica a equipe. |
| `AccountID` | `int64` | Número identificador da conta à qual a equipe pertence. |
| `Name` | `string` | Nome da equipe exibido no painel do Chatwoot. |
| `Description` | `string` | Texto descrevendo o foco ou a responsabilidade da equipe. |
| `AllowAutoAssign` | `bool` | Indica se conversas atribuídas a esta equipe podem ser distribuídas automaticamente entre seus membros. |
| `Icon` | `string` | Identificador opcional do ícone exibido para a equipe no painel. |
| `IconColor` | `string` | Cor hexadecimal opcional aplicada ao ícone da equipe. |
| `IsMember` | `bool` | Indica se o usuário autenticado faz parte desta equipe. |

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
team, _, err := client.Teams.Get(ctx, 1, 4)
if err != nil {
	return err
}
_ = team
```

### Teams.List

Lista todas as equipes cadastradas na conta.

**Quando usar:** Para listar as equipes disponíveis na conta em regras de roteamento ou painéis administrativos.

**Rota da API:** `GET /api/v1/accounts/{account_id}/teams`

```go
func (s *TeamsService) List(ctx context.Context, accountID int64) ([]Team, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |

**Retorno:** `([]Team, *Response, error)`. Devolve a lista de equipes da conta, a resposta HTTP e um erro se a chamada falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica a equipe. |
| `AccountID` | `int64` | Número identificador da conta à qual a equipe pertence. |
| `Name` | `string` | Nome da equipe exibido no painel do Chatwoot. |
| `Description` | `string` | Texto descrevendo o foco ou a responsabilidade da equipe. |
| `AllowAutoAssign` | `bool` | Indica se conversas atribuídas a esta equipe podem ser distribuídas automaticamente entre seus membros. |
| `Icon` | `string` | Identificador opcional do ícone exibido para a equipe no painel. |
| `IconColor` | `string` | Cor hexadecimal opcional aplicada ao ícone da equipe. |
| `IsMember` | `bool` | Indica se o usuário autenticado faz parte desta equipe. |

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
teams, _, err := client.Teams.List(ctx, 1)
if err != nil {
	return err
}
_ = teams
```

### Teams.ListMembers

Lista os agentes que fazem parte de uma equipe específica.

**Quando usar:** Para verificar quais agentes pertencem a uma equipe antes de redistribuir escalas ou permissões.

**Rota da API:** `GET /api/v1/accounts/{account_id}/teams/{team_id}/team_members`

```go
func (s *TeamsService) ListMembers(ctx context.Context, accountID, teamID int64) ([]Agent, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `teamID` | `int64` | Sim | Identificador numérico da equipe cujos membros serão listados. |

**Retorno:** `([]Agent, *Response, error)`. Devolve a lista de agentes pertencentes à equipe, a resposta HTTP e um erro se a chamada falhar.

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
members, _, err := client.Teams.ListMembers(ctx, 1, 4)
if err != nil {
	return err
}
_ = members
```

### Teams.RemoveMembers

Remove agentes de uma equipe da conta. Esta operação destrutiva de vínculo nunca é repetida automaticamente em caso de falha.

**Quando usar:** Quando um atendente muda de área e precisa sair de uma equipe mantendo os demais membros ativos.

**Rota da API:** `DELETE /api/v1/accounts/{account_id}/teams/{team_id}/team_members`

```go
func (s *TeamsService) RemoveMembers(ctx context.Context, accountID, teamID int64, userIDs []int64) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `teamID` | `int64` | Sim | Identificador numérico da equipe de onde os agentes serão removidos. |
| `userIDs` | `[]int64` | Sim | Lista de identificadores numéricos dos agentes que serão removidos da equipe. |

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
_, err := client.Teams.RemoveMembers(ctx, 1, 4, []int64{8})
if err != nil {
	return err
}
```

### Teams.Update

Atualiza parcialmente nome, descrição, atribuição automática ou aparência de uma equipe existente. O SDK nunca repete esta operação automaticamente em caso de falha.

**Quando usar:** Para renomear uma equipe, ajustar sua descrição ou ligar e desligar a distribuição automática.

**Rota da API:** `PATCH /api/v1/accounts/{account_id}/teams/{team_id}`

```go
func (s *TeamsService) Update(ctx context.Context, accountID, teamID int64, in TeamUpdate) (Team, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `teamID` | `int64` | Sim | Identificador numérico da equipe que será atualizada. |
| `in.Name` | `*string` | Não | Novo nome de exibição da equipe. |
| `in.Description` | `*string` | Não | Nova descrição da responsabilidade da equipe. |
| `in.AllowAutoAssign` | `*bool` | Não | Quando verdadeiro, ativa a distribuição automática de conversas na equipe; quando falso, desativa. |
| `in.Icon` | `*string` | Não | Novo identificador de ícone exibido para a equipe. |
| `in.IconColor` | `*string` | Não | Nova cor do ícone da equipe em código hexadecimal. |

**Retorno:** `(Team, *Response, error)`. Devolve a equipe atualizada, a resposta HTTP e um erro se a chamada falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica a equipe. |
| `AccountID` | `int64` | Número identificador da conta à qual a equipe pertence. |
| `Name` | `string` | Nome da equipe exibido no painel do Chatwoot. |
| `Description` | `string` | Texto descrevendo o foco ou a responsabilidade da equipe. |
| `AllowAutoAssign` | `bool` | Indica se conversas atribuídas a esta equipe podem ser distribuídas automaticamente entre seus membros. |
| `Icon` | `string` | Identificador opcional do ícone exibido para a equipe no painel. |
| `IconColor` | `string` | Cor hexadecimal opcional aplicada ao ícone da equipe. |
| `IsMember` | `bool` | Indica se o usuário autenticado faz parte desta equipe. |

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
desc := "Cobrança e notas fiscais"
team, _, err := client.Teams.Update(ctx, 1, 4, chatwoot.TeamUpdate{
	Description: &desc,
})
if err != nil {
	return err
}
_ = team
```

### Teams.UpdateMembers

Substitui completamente a lista de agentes de uma equipe pelos usuários informados. O SDK nunca repete esta operação automaticamente em caso de falha.

**Quando usar:** Para sincronizar integralmente os integrantes de uma equipe a partir da escala oficial do seu sistema.

**Rota da API:** `PATCH /api/v1/accounts/{account_id}/teams/{team_id}/team_members`

```go
func (s *TeamsService) UpdateMembers(ctx context.Context, accountID, teamID int64, userIDs []int64) ([]Agent, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `teamID` | `int64` | Sim | Identificador numérico da equipe cuja composição será substituída. |
| `userIDs` | `[]int64` | Sim | Lista completa de identificadores numéricos dos agentes que ficarão na equipe. |

**Retorno:** `([]Agent, *Response, error)`. Devolve a nova lista de agentes pertencentes à equipe, a resposta HTTP e um erro se a chamada falhar.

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
members, _, err := client.Teams.UpdateMembers(ctx, 1, 4, []int64{7})
if err != nil {
	return err
}
_ = members
```

