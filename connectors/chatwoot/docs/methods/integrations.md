# Integrations (Chatwoot SDK para Go)

Lista integrações disponíveis e gerencia hooks de aplicativos conectados à conta.

### Integrations.CreateHook

Cria uma nova conexão (hook) de integração para um aplicativo suportado na conta ou em uma caixa de entrada específica. O SDK nunca repete esta operação automaticamente em caso de falha.

**Quando usar:** Ao conectar um serviço externo suportado pelo Chatwoot, como Dialogflow ou Slack, à conta ou a um canal.

**Rota da API:** `POST /api/v1/accounts/{account_id}/integrations/hooks`

```go
func (s *IntegrationsService) CreateHook(ctx context.Context, accountID int64, in IntegrationHookCreate) (IntegrationHook, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `in.AppID` | `string` | Sim | Identificador do aplicativo de integração que será conectado (por exemplo, dialogflow ou slack). |
| `in.InboxID` | `*int64` | Sim | Identificador numérico da caixa de entrada, obrigatório quando a integração funciona por caixa de entrada em vez da conta inteira. |
| `in.Status` | `*bool` | Não | Quando verdadeiro, cria a integração já ativada; quando falso, cria desativada. |
| `in.Settings` | `map[string]any` | Sim | Mapa com os parâmetros específicos exigidos pelo aplicativo de integração. |

**Retorno:** `(IntegrationHook, *Response, error)`. Devolve o hook de integração criado, a resposta HTTP e um erro se a chamada falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica esta instância de integração. |
| `AppID` | `string` | Código do aplicativo de integração ao qual este gancho pertence. |
| `InboxID` | `*int64` | Número da caixa de entrada vinculada, preenchido quando a integração vale apenas para um canal. |
| `AccountID` | `int64` | Número identificador da conta do Chatwoot dona desta configuração. |
| `Status` | `any` | Indica se esta instância de integração está ativa ou desativada. |
| `HookType` | `string` | Indica o escopo da integração: "account" (toda a conta) ou "inbox" (uma caixa de entrada). |
| `Settings` | `json.RawMessage` | Objeto JSON bruto contendo as configurações próprias exigidas pelo aplicativo integrado. |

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
inboxID := int64(10)
hook, _, err := client.Integrations.CreateHook(ctx, 1, chatwoot.IntegrationHookCreate{
	AppID:   "dialogflow",
	InboxID: &inboxID,
	Settings: map[string]any{
		"project_id": "projeto-exemplo",
	},
})
if err != nil {
	return err
}
_ = hook
```

### Integrations.DeleteHook

Exclui permanentemente um hook de integração configurado na conta. Esta operação não pode ser desfeita e nunca é repetida automaticamente em caso de falha.

**Quando usar:** Ao descontinuar uma integração ativa e impedir que o Chatwoot continue enviando eventos para ela.

**Rota da API:** `DELETE /api/v1/accounts/{account_id}/integrations/hooks/{hook_id}`

```go
func (s *IntegrationsService) DeleteHook(ctx context.Context, accountID, hookID int64) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `hookID` | `int64` | Sim | Identificador numérico do hook de integração que será excluído. |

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
_, err := client.Integrations.DeleteHook(ctx, 1, 15)
if err != nil {
	return err
}
```

### Integrations.ListApps

Lista todos os aplicativos de integração disponíveis na conta junto com os hooks já configurados para cada um.

**Quando usar:** Para verificar quais integrações nativas estão habilitadas na conta e obter os IDs dos hooks já instalados.

**Rota da API:** `GET /api/v1/accounts/{account_id}/integrations/apps`

```go
func (s *IntegrationsService) ListApps(ctx context.Context, accountID int64) ([]IntegrationApp, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |

**Retorno:** `([]IntegrationApp, *Response, error)`. Devolve a lista de aplicativos de integração e seus hooks, a resposta HTTP e um erro se a chamada falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Código identificador do aplicativo de integração, como "slack" ou "dialogflow". |
| `Name` | `string` | Nome legível do aplicativo de integração exibido no painel. |
| `Description` | `string` | Texto curto que explica o que esta integração faz. |
| `HookType` | `string` | Define o alcance da integração: se vale para a conta inteira ou apenas para uma caixa de entrada específica. |
| `Enabled` | `bool` | Indica se esta integração está ativada na conta. |
| `AllowMultipleHooks` | `bool` | Indica se a conta pode criar mais de uma configuração (gancho) ao mesmo tempo para este aplicativo. |
| `Hooks` | `[]IntegrationHook` | Lista de instâncias configuradas (ganchos) para este aplicativo de integração. |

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
apps, _, err := client.Integrations.ListApps(ctx, 1)
if err != nil {
	return err
}
_ = apps
```

### Integrations.UpdateHook

Atualiza as configurações ou o estado de ativação de um hook de integração existente. O SDK nunca repete esta operação automaticamente em caso de falha.

**Quando usar:** Para pausar, reativar ou ajustar parâmetros de uma integração conectada sem perder o registro do hook.

**Rota da API:** `PATCH /api/v1/accounts/{account_id}/integrations/hooks/{hook_id}`

```go
func (s *IntegrationsService) UpdateHook(ctx context.Context, accountID, hookID int64, in IntegrationHookUpdate) (IntegrationHook, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `hookID` | `int64` | Sim | Identificador numérico do hook de integração que será modificado. |
| `in.Status` | `*bool` | Não | Quando verdadeiro, ativa o hook de integração; quando falso, desativa o hook. |
| `in.Settings` | `map[string]any` | Sim | Mapa atualizado com os parâmetros específicos do aplicativo de integração. |

**Retorno:** `(IntegrationHook, *Response, error)`. Devolve o hook de integração atualizado, a resposta HTTP e um erro se a chamada falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica esta instância de integração. |
| `AppID` | `string` | Código do aplicativo de integração ao qual este gancho pertence. |
| `InboxID` | `*int64` | Número da caixa de entrada vinculada, preenchido quando a integração vale apenas para um canal. |
| `AccountID` | `int64` | Número identificador da conta do Chatwoot dona desta configuração. |
| `Status` | `any` | Indica se esta instância de integração está ativa ou desativada. |
| `HookType` | `string` | Indica o escopo da integração: "account" (toda a conta) ou "inbox" (uma caixa de entrada). |
| `Settings` | `json.RawMessage` | Objeto JSON bruto contendo as configurações próprias exigidas pelo aplicativo integrado. |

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
enabled := true
hook, _, err := client.Integrations.UpdateHook(ctx, 1, 15, chatwoot.IntegrationHookUpdate{
	Status: &enabled,
	Settings: map[string]any{
		"region": "global",
	},
})
if err != nil {
	return err
}
_ = hook
```

