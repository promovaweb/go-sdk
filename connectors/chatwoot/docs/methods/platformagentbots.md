# PlatformAgentBots (Chatwoot SDK para Go)

Cria, lista, consulta, atualiza e remove bots globais pela API de Plataforma.

### PlatformAgentBots.Create

Cria um novo bot de atendimento gerenciado no nível de plataforma pela Platform API. O SDK nunca repete esta operação automaticamente em caso de falha.

**Quando usar:** Ao registrar um bot centralizado pela camada de plataforma para atender múltiplas contas ou fluxos gerenciados.

**Rota da API:** `POST /platform/api/v1/agent_bots`

```go
func (s *PlatformAgentBotsService) Create(ctx context.Context, in AgentBotCreate) (AgentBot, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Name` | `string` | Sim | Nome de exibição do bot de atendimento. |
| `in.Description` | `*string` | Não | Descrição opcional explicando o papel do bot. |
| `in.OutgoingURL` | `*string` | Não | Endereço HTTP de webhook para onde o Chatwoot envia os eventos destinados ao bot. |
| `in.Avatar` | `*string` | Não | Conteúdo opcional de imagem de avatar para o bot. |
| `in.AvatarURL` | `*string` | Não | Endereço opcional da imagem de avatar do bot. |
| `in.BotType` | `*string` | Não | Tipo opcional de implementação do bot. |
| `in.BotConfig` | `map[string]any` | Não | Mapa opcional com configurações específicas da implementação do bot. |
| `in.AccountID` | `*int64` | Não | Identificador numérico opcional de uma conta para vincular o bot a ela. |

**Retorno:** `(AgentBot, *Response, error)`. Devolve o bot de atendimento criado, a resposta HTTP e um erro se a chamada falhar.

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
platform, err := chatwoot.NewPlatformClient(
	chatwoot.WithBaseURL("https://chat.example.com"),
	chatwoot.WithAPIKey(chatwoot.NewSecret("cw-platform-exemplo")),
)
if err != nil {
	return err
}
outgoingURL := "https://app.example.com/bot"
bot, _, err := platform.AgentBots.Create(ctx, chatwoot.AgentBotCreate{
	Name:        "Bot Triagem",
	OutgoingURL: &outgoingURL,
})
if err != nil {
	return err
}
_ = bot
```

### PlatformAgentBots.Delete

Exclui permanentemente um bot de atendimento pela Platform API. Esta ação não pode ser desfeita e nunca é repetida automaticamente em caso de falha.

**Quando usar:** Ao aposentar um bot global criado pelo aplicativo de plataforma e revogar sua operação.

**Rota da API:** `DELETE /platform/api/v1/agent_bots/{id}`

```go
func (s *PlatformAgentBotsService) Delete(ctx context.Context, botID int64) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `botID` | `int64` | Sim | Identificador numérico do bot de atendimento que será excluído. |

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
platform, err := chatwoot.NewPlatformClient(
	chatwoot.WithBaseURL("https://chat.example.com"),
	chatwoot.WithAPIKey(chatwoot.NewSecret("cw-platform-exemplo")),
)
if err != nil {
	return err
}
_, err = platform.AgentBots.Delete(ctx, 3)
if err != nil {
	return err
}
```

### PlatformAgentBots.Get

Consulta os dados e a URL de eventos de um bot de atendimento específico pela Platform API.

**Quando usar:** Para conferir o endpoint de webhook ou os dados de um bot global antes de vinculá-lo ou alterá-lo.

**Rota da API:** `GET /platform/api/v1/agent_bots/{id}`

```go
func (s *PlatformAgentBotsService) Get(ctx context.Context, botID int64) (AgentBot, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `botID` | `int64` | Sim | Identificador numérico do bot de atendimento que você quer consultar. |

**Retorno:** `(AgentBot, *Response, error)`. Devolve os detalhes do bot encontrado, a resposta HTTP e um erro se a chamada falhar.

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
platform, err := chatwoot.NewPlatformClient(
	chatwoot.WithBaseURL("https://chat.example.com"),
	chatwoot.WithAPIKey(chatwoot.NewSecret("cw-platform-exemplo")),
)
if err != nil {
	return err
}
bot, _, err := platform.AgentBots.Get(ctx, 3)
if err != nil {
	return err
}
_ = bot
```

### PlatformAgentBots.List

Lista todos os bots de atendimento acessíveis ao aplicativo configurado na Platform API.

**Quando usar:** Para consultar todos os bots sob controle do seu Platform App e evitar cadastros duplicados.

**Rota da API:** `GET /platform/api/v1/agent_bots`

```go
func (s *PlatformAgentBotsService) List(ctx context.Context) ([]AgentBot, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |

**Retorno:** `([]AgentBot, *Response, error)`. Devolve a lista de bots de atendimento, a resposta HTTP e um erro se a chamada falhar.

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
platform, err := chatwoot.NewPlatformClient(
	chatwoot.WithBaseURL("https://chat.example.com"),
	chatwoot.WithAPIKey(chatwoot.NewSecret("cw-platform-exemplo")),
)
if err != nil {
	return err
}
bots, _, err := platform.AgentBots.List(ctx)
if err != nil {
	return err
}
_ = bots
```

### PlatformAgentBots.Update

Atualiza parcialmente nome, descrição, URL de webhook, avatar ou configurações de um bot de atendimento pela Platform API. O SDK nunca repete esta operação automaticamente em caso de falha.

**Quando usar:** Para apontar um bot global para uma nova URL de eventos ou revisar sua descrição.

**Rota da API:** `PATCH /platform/api/v1/agent_bots/{id}`

```go
func (s *PlatformAgentBotsService) Update(ctx context.Context, botID int64, in AgentBotUpdate) (AgentBot, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `botID` | `int64` | Sim | Identificador numérico do bot de atendimento que será atualizado. |
| `in.Name` | `*string` | Não | Novo nome de exibição do bot. |
| `in.Description` | `*string` | Não | Nova descrição do bot. |
| `in.OutgoingURL` | `*string` | Não | Novo endereço HTTP de webhook que receberá os eventos do bot. |
| `in.Avatar` | `*string` | Não | Novo conteúdo opcional de imagem de avatar do bot. |
| `in.AvatarURL` | `*string` | Não | Novo endereço da imagem de avatar do bot. |
| `in.BotType` | `*string` | Não | Novo tipo de implementação do bot. |
| `in.BotConfig` | `map[string]any` | Não | Mapa atualizado de configurações específicas do bot. |
| `in.AccountID` | `*int64` | Não | Novo identificador numérico de conta vinculada ao bot. |

**Retorno:** `(AgentBot, *Response, error)`. Devolve o bot de atendimento atualizado, a resposta HTTP e um erro se a chamada falhar.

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
platform, err := chatwoot.NewPlatformClient(
	chatwoot.WithBaseURL("https://chat.example.com"),
	chatwoot.WithAPIKey(chatwoot.NewSecret("cw-platform-exemplo")),
)
if err != nil {
	return err
}
desc := "Triagem inicial de chamados"
bot, _, err := platform.AgentBots.Update(ctx, 3, chatwoot.AgentBotUpdate{
	Description: &desc,
})
if err != nil {
	return err
}
_ = bot
```

