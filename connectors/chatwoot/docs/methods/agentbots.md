# AgentBots (Chatwoot SDK para Go)

Cria, lista, atualiza, remove e gerencia bots de atendimento vinculados à conta.

### AgentBots.Create

Cria um bot de atendimento vinculado à conta para receber eventos de conversas em uma URL externa. Esta operação de escrita não é repetida automaticamente em caso de falha.

**Quando usar:** Na implantação de uma automação externa que precisa receber eventos de conversas da conta via webhook dedicado.

**Rota da API:** `POST /api/v1/accounts/{account_id}/agent_bots`

```go
func (s *AccountAgentBotsService) Create(ctx context.Context, accountID int64, in AgentBotCreate) (AgentBot, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `in.Name` | `string` | Sim | Nome de exibição do bot no painel do Chatwoot. |
| `in.Description` | `*string` | Não | Texto explicando o papel ou o comportamento do bot para a equipe. |
| `in.OutgoingURL` | `*string` | Não | URL de webhook para onde o Chatwoot envia os eventos destinados ao bot. |
| `in.Avatar` | `*string` | Não | Conteúdo ou caminho do avatar enviado para representar o bot. |
| `in.AvatarURL` | `*string` | Não | URL pública da imagem usada como avatar do bot. |
| `in.BotType` | `*string` | Não | Tipo de implementação do bot configurado no Chatwoot. |
| `in.BotConfig` | `map[string]any` | Não | Mapa de configurações específicas do tipo de bot escolhido. |
| `in.AccountID` | `*int64` | Não | Identificador numérico da conta à qual o bot fica vinculado, usado principalmente na Platform API. |

**Retorno:** `(AgentBot, *Response, error)`. Devolve o bot criado em AgentBot (incluindo o token de acesso quando retornado pelo servidor), a resposta HTTP e um erro em caso de falha.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica o robô de atendimento. |
| `Name` | `string` | Nome de exibição do robô no painel e nas conversas. |
| `Description` | `string` | Texto que explica a finalidade e o comportamento do robô. |
| `OutgoingURL` | `string` | Endereço web (webhook) para o qual o Chatwoot envia os eventos do robô. |
| `AccountID` | `*int64` | Identificador da conta dona do robô, quando ele é restrito a uma conta específica. |
| `AccessToken` | `Secret` | Token secreto de autenticação do robô na API, quando devolvido pelo servidor. |
| `BotType` | `string` | Texto que identifica o tipo de implementação usada pelo robô. |
| `BotConfig` | `map[string]any` | Mapa opcional com parâmetros específicos da implementação do robô. |
| `Thumbnail` | `string` | Endereço web (URL) da imagem de avatar usada pelo robô. |
| `SystemBot` | `bool` | Indica se o robô é gerenciado internamente pelo próprio sistema. |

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
outgoingURL := "https://app.example.com/webhooks/bot"
bot, _, err := client.AgentBots.Create(ctx, 1, chatwoot.AgentBotCreate{
	Name:        "Bot Triagem",
	OutgoingURL: &outgoingURL,
})
if err != nil {
	return err
}
_ = bot
```

### AgentBots.Delete

Remove permanentemente um bot de atendimento da conta. Esta ação não pode ser desfeita e não é repetida automaticamente em caso de falha.

**Quando usar:** Ao desativar definitivamente um bot legado que não deve mais receber eventos nem permanecer listado na conta.

**Rota da API:** `DELETE /api/v1/accounts/{account_id}/agent_bots/{id}`

```go
func (s *AccountAgentBotsService) Delete(ctx context.Context, accountID, botID int64) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `botID` | `int64` | Sim | Identificador numérico positivo do bot de atendimento que será excluído. |

**Retorno:** `(*Response, error)`. Devolve os metadados da resposta HTTP e um erro se a exclusão falhar.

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
if _, err := client.AgentBots.Delete(ctx, 1, 42); err != nil {
	return err
}
```

### AgentBots.Get

Busca os detalhes de um bot de atendimento específico cadastrado na conta.

**Quando usar:** Para inspecionar a URL de saída ou a configuração atual de um bot específico antes de diagnosticar falhas de entrega.

**Rota da API:** `GET /api/v1/accounts/{account_id}/agent_bots/{id}`

```go
func (s *AccountAgentBotsService) Get(ctx context.Context, accountID, botID int64) (AgentBot, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `botID` | `int64` | Sim | Identificador numérico positivo do bot de atendimento a consultar. |

**Retorno:** `(AgentBot, *Response, error)`. Devolve os dados do bot em AgentBot, os metadados da resposta HTTP e um erro se a consulta falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica o robô de atendimento. |
| `Name` | `string` | Nome de exibição do robô no painel e nas conversas. |
| `Description` | `string` | Texto que explica a finalidade e o comportamento do robô. |
| `OutgoingURL` | `string` | Endereço web (webhook) para o qual o Chatwoot envia os eventos do robô. |
| `AccountID` | `*int64` | Identificador da conta dona do robô, quando ele é restrito a uma conta específica. |
| `AccessToken` | `Secret` | Token secreto de autenticação do robô na API, quando devolvido pelo servidor. |
| `BotType` | `string` | Texto que identifica o tipo de implementação usada pelo robô. |
| `BotConfig` | `map[string]any` | Mapa opcional com parâmetros específicos da implementação do robô. |
| `Thumbnail` | `string` | Endereço web (URL) da imagem de avatar usada pelo robô. |
| `SystemBot` | `bool` | Indica se o robô é gerenciado internamente pelo próprio sistema. |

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
bot, _, err := client.AgentBots.Get(ctx, 1, 42)
if err != nil {
	return err
}
_ = bot
```

### AgentBots.List

Lista todos os bots de atendimento cadastrados na conta.

**Quando usar:** Para montar uma tela de seleção de bots disponíveis ou auditar quais integrações de bot existem na conta.

**Rota da API:** `GET /api/v1/accounts/{account_id}/agent_bots`

```go
func (s *AccountAgentBotsService) List(ctx context.Context, accountID int64) ([]AgentBot, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |

**Retorno:** `([]AgentBot, *Response, error)`. Devolve a lista de bots em []AgentBot, os metadados da resposta HTTP e um erro se a listagem falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica o robô de atendimento. |
| `Name` | `string` | Nome de exibição do robô no painel e nas conversas. |
| `Description` | `string` | Texto que explica a finalidade e o comportamento do robô. |
| `OutgoingURL` | `string` | Endereço web (webhook) para o qual o Chatwoot envia os eventos do robô. |
| `AccountID` | `*int64` | Identificador da conta dona do robô, quando ele é restrito a uma conta específica. |
| `AccessToken` | `Secret` | Token secreto de autenticação do robô na API, quando devolvido pelo servidor. |
| `BotType` | `string` | Texto que identifica o tipo de implementação usada pelo robô. |
| `BotConfig` | `map[string]any` | Mapa opcional com parâmetros específicos da implementação do robô. |
| `Thumbnail` | `string` | Endereço web (URL) da imagem de avatar usada pelo robô. |
| `SystemBot` | `bool` | Indica se o robô é gerenciado internamente pelo próprio sistema. |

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
bots, _, err := client.AgentBots.List(ctx, 1)
if err != nil {
	return err
}
_ = bots
```

### AgentBots.Update

Atualiza os dados ou a URL de webhook de um bot de atendimento da conta. Esta operação de escrita não é repetida automaticamente em caso de falha.

**Quando usar:** Durante uma troca de domínio ou rotação de endpoint em que a URL de saída de um bot precisa apontar para outro servidor.

**Rota da API:** `PATCH /api/v1/accounts/{account_id}/agent_bots/{id}`

```go
func (s *AccountAgentBotsService) Update(ctx context.Context, accountID, botID int64, in AgentBotUpdate) (AgentBot, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `botID` | `int64` | Sim | Identificador numérico positivo do bot de atendimento que será alterado. |
| `in.Name` | `*string` | Não | Novo nome de exibição do bot no Chatwoot. |
| `in.Description` | `*string` | Não | Nova descrição do funcionamento do bot. |
| `in.OutgoingURL` | `*string` | Não | Nova URL de webhook que receberá os eventos do bot. |
| `in.Avatar` | `*string` | Não | Novo conteúdo ou caminho de avatar para o bot. |
| `in.AvatarURL` | `*string` | Não | Nova URL pública da imagem de avatar do bot. |
| `in.BotType` | `*string` | Não | Novo tipo de implementação do bot. |
| `in.BotConfig` | `map[string]any` | Não | Mapa atualizado de configurações específicas do bot. |
| `in.AccountID` | `*int64` | Não | Identificador numérico da conta vinculada ao bot, usado principalmente na Platform API. |

**Retorno:** `(AgentBot, *Response, error)`. Devolve o bot atualizado em AgentBot, os metadados da resposta HTTP e um erro se a alteração falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica o robô de atendimento. |
| `Name` | `string` | Nome de exibição do robô no painel e nas conversas. |
| `Description` | `string` | Texto que explica a finalidade e o comportamento do robô. |
| `OutgoingURL` | `string` | Endereço web (webhook) para o qual o Chatwoot envia os eventos do robô. |
| `AccountID` | `*int64` | Identificador da conta dona do robô, quando ele é restrito a uma conta específica. |
| `AccessToken` | `Secret` | Token secreto de autenticação do robô na API, quando devolvido pelo servidor. |
| `BotType` | `string` | Texto que identifica o tipo de implementação usada pelo robô. |
| `BotConfig` | `map[string]any` | Mapa opcional com parâmetros específicos da implementação do robô. |
| `Thumbnail` | `string` | Endereço web (URL) da imagem de avatar usada pelo robô. |
| `SystemBot` | `bool` | Indica se o robô é gerenciado internamente pelo próprio sistema. |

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
outgoingURL := "https://bot.example.com/v2/events"
bot, _, err := client.AgentBots.Update(ctx, 1, 42, chatwoot.AgentBotUpdate{
	OutgoingURL: &outgoingURL,
})
if err != nil {
	return err
}
_ = bot
```

