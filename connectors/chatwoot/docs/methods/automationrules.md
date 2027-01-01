# AutomationRules (Chatwoot SDK para Go)

Cria, lista, consulta, atualiza e remove regras de automação de atendimento.

### AutomationRules.Create

Cria uma regra de automação na conta para executar ações automáticas quando eventos e condições definidos acontecem. Esta operação de escrita não é repetida automaticamente em caso de falha.

**Quando usar:** Ao versionar regras de triagem como código e publicar automaticamente rotinas que etiquetam ou atribuem novas conversas.

**Rota da API:** `POST /api/v1/accounts/{account_id}/automation_rules`

```go
func (s *AutomationRulesService) Create(ctx context.Context, accountID int64, in AutomationRuleCreate) (AutomationRule, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `in.Name` | `string` | Sim | Nome de exibição da regra de automação no painel. |
| `in.Description` | `*string` | Não | Texto opcional explicando o objetivo da regra de automação. |
| `in.EventName` | `string` | Sim | Nome do evento que aciona a avaliação da regra (por exemplo, conversation_created). |
| `in.Conditions.AttributeKey` | `string` | Sim | Chave do atributo avaliado pela condição da regra (por exemplo, content). |
| `in.Conditions.FilterOperator` | `string` | Sim | Operador de comparação aplicado ao atributo (por exemplo, contains). |
| `in.Conditions.QueryOperator` | `string` | Não | Operador lógico que liga esta condição à próxima: and ou or. |
| `in.Conditions.Values` | `[]any` | Não | Lista de valores comparados com o atributo na condição. |
| `in.Actions.ActionName` | `string` | Sim | Identificador da ação que o Chatwoot executa quando a regra dispara (por exemplo, add_label). |
| `in.Actions.ActionParams` | `[]any` | Não | Lista de parâmetros passados para a ação executada pela regra. |
| `in.Active` | `*bool` | Não | Quando ligado (true), a regra já nasce ativa e passa a disparar nos eventos configurados. |

**Retorno:** `(AutomationRule, *Response, error)`. Devolve a regra criada em AutomationRule, os metadados da resposta HTTP e um erro se a criação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica a regra de automação. |
| `AccountID` | `int64` | Identificador da conta à qual a regra de automação pertence. |
| `Name` | `string` | Nome curto exibido no painel para identificar a regra. |
| `Description` | `string` | Texto explicando o que a regra automatiza na operação. |
| `EventName` | `string` | Nome do evento que dispara a avaliação da regra (por exemplo, "conversation_created"). |
| `Conditions` | `[]AutomationRuleCondition` | Lista de condições que precisam ser verdadeiras para a regra disparar. |
| `Actions` | `[]AutomationRuleAction` | Lista de ações executadas automaticamente quando todas as condições da regra são atendidas. |
| `Active` | `bool` | Indica se a regra de automação está ligada e sendo avaliada nos eventos. |
| `CreatedOn` | `Timestamp` | Carimbo de data e hora de criação (em Unix ou ISO) devolvido pelo Chatwoot. |
| `CreatedAt` | `Timestamp` | Data e hora em que a regra foi criada. |
| `UpdatedAt` | `Timestamp` | Data e hora da última modificação feita na regra. |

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
active := true
rule, _, err := client.AutomationRules.Create(ctx, 1, chatwoot.AutomationRuleCreate{
	Name:      "Etiquetar urgentes",
	EventName: "conversation_created",
	Conditions: []chatwoot.AutomationRuleCondition{
		{
			AttributeKey:   "content",
			FilterOperator: "contains",
			Values:         []any{"urgente"},
		},
	},
	Actions: []chatwoot.AutomationRuleAction{
		{
			ActionName:   "add_label",
			ActionParams: []any{"prioridade"},
		},
	},
	Active: &active,
})
if err != nil {
	return err
}
_ = rule
```

### AutomationRules.Delete

Exclui permanentemente uma regra de automação da conta. Esta ação não pode ser desfeita e não é repetida automaticamente em caso de falha.

**Quando usar:** Para retirar uma automação obsoleta que deixou de fazer sentido após a reestruturação do fluxo de atendimento.

**Rota da API:** `DELETE /api/v1/accounts/{account_id}/automation_rules/{id}`

```go
func (s *AutomationRulesService) Delete(ctx context.Context, accountID, ruleID int64) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `ruleID` | `int64` | Sim | Identificador numérico positivo da regra de automação que será removida. |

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
if _, err := client.AutomationRules.Delete(ctx, 1, 42); err != nil {
	return err
}
```

### AutomationRules.Get

Consulta os detalhes, condições e ações de uma regra de automação específica da conta.

**Quando usar:** Antes de editar ou auditar uma regra específica, para revisar as condições e ações que estão disparando em produção.

**Rota da API:** `GET /api/v1/accounts/{account_id}/automation_rules/{id}`

```go
func (s *AutomationRulesService) Get(ctx context.Context, accountID, ruleID int64) (AutomationRule, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `ruleID` | `int64` | Sim | Identificador numérico positivo da regra de automação a consultar. |

**Retorno:** `(AutomationRule, *Response, error)`. Devolve a regra em AutomationRule, os metadados da resposta HTTP e um erro se a consulta falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica a regra de automação. |
| `AccountID` | `int64` | Identificador da conta à qual a regra de automação pertence. |
| `Name` | `string` | Nome curto exibido no painel para identificar a regra. |
| `Description` | `string` | Texto explicando o que a regra automatiza na operação. |
| `EventName` | `string` | Nome do evento que dispara a avaliação da regra (por exemplo, "conversation_created"). |
| `Conditions` | `[]AutomationRuleCondition` | Lista de condições que precisam ser verdadeiras para a regra disparar. |
| `Actions` | `[]AutomationRuleAction` | Lista de ações executadas automaticamente quando todas as condições da regra são atendidas. |
| `Active` | `bool` | Indica se a regra de automação está ligada e sendo avaliada nos eventos. |
| `CreatedOn` | `Timestamp` | Carimbo de data e hora de criação (em Unix ou ISO) devolvido pelo Chatwoot. |
| `CreatedAt` | `Timestamp` | Data e hora em que a regra foi criada. |
| `UpdatedAt` | `Timestamp` | Data e hora da última modificação feita na regra. |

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
rule, _, err := client.AutomationRules.Get(ctx, 1, 42)
if err != nil {
	return err
}
_ = rule
```

### AutomationRules.List

Lista todas as regras de automação configuradas na conta.

**Quando usar:** Para levantar todas as automações ativas e inativas da conta durante uma revisão de conflitos entre regras.

**Rota da API:** `GET /api/v1/accounts/{account_id}/automation_rules`

```go
func (s *AutomationRulesService) List(ctx context.Context, accountID int64) ([]AutomationRule, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |

**Retorno:** `([]AutomationRule, *Response, error)`. Devolve a lista de regras em []AutomationRule, os metadados da resposta HTTP e um erro se a consulta falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica a regra de automação. |
| `AccountID` | `int64` | Identificador da conta à qual a regra de automação pertence. |
| `Name` | `string` | Nome curto exibido no painel para identificar a regra. |
| `Description` | `string` | Texto explicando o que a regra automatiza na operação. |
| `EventName` | `string` | Nome do evento que dispara a avaliação da regra (por exemplo, "conversation_created"). |
| `Conditions` | `[]AutomationRuleCondition` | Lista de condições que precisam ser verdadeiras para a regra disparar. |
| `Actions` | `[]AutomationRuleAction` | Lista de ações executadas automaticamente quando todas as condições da regra são atendidas. |
| `Active` | `bool` | Indica se a regra de automação está ligada e sendo avaliada nos eventos. |
| `CreatedOn` | `Timestamp` | Carimbo de data e hora de criação (em Unix ou ISO) devolvido pelo Chatwoot. |
| `CreatedAt` | `Timestamp` | Data e hora em que a regra foi criada. |
| `UpdatedAt` | `Timestamp` | Data e hora da última modificação feita na regra. |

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
rules, _, err := client.AutomationRules.List(ctx, 1)
if err != nil {
	return err
}
_ = rules
```

### AutomationRules.Update

Atualiza nome, evento, condições, ações ou ativação de uma regra de automação existente. Esta operação de escrita não é repetida automaticamente em caso de falha.

**Quando usar:** Para pausar rapidamente uma regra com comportamento inesperado ou refinar o nome e os critérios dela.

**Rota da API:** `PATCH /api/v1/accounts/{account_id}/automation_rules/{id}`

```go
func (s *AutomationRulesService) Update(ctx context.Context, accountID, ruleID int64, in AutomationRuleUpdate) (AutomationRule, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `ruleID` | `int64` | Sim | Identificador numérico positivo da regra de automação que será alterada. |
| `in.Name` | `*string` | Não | Novo nome de exibição da regra de automação. |
| `in.Description` | `*string` | Não | Nova descrição da regra de automação. |
| `in.EventName` | `*string` | Não | Novo nome do evento que dispara a regra. |
| `in.Conditions.AttributeKey` | `string` | Sim | Chave do atributo avaliado pela condição (por exemplo, content). |
| `in.Conditions.FilterOperator` | `string` | Sim | Operador de comparação usado na condição (por exemplo, contains). |
| `in.Conditions.QueryOperator` | `string` | Não | Operador lógico que combina esta condição com a próxima: and ou or. |
| `in.Conditions.Values` | `[]any` | Não | Valores comparados com o atributo na condição. |
| `in.Actions.ActionName` | `string` | Sim | Identificador da ação executada quando a regra dispara (por exemplo, add_label). |
| `in.Actions.ActionParams` | `[]any` | Não | Lista de parâmetros passados para cada ação da regra. |
| `in.Active` | `*bool` | Não | Quando ligado (true), ativa a regra; quando desligado (false), pausa a execução automática. |

**Retorno:** `(AutomationRule, *Response, error)`. Devolve a regra atualizada em AutomationRule, os metadados da resposta HTTP e um erro se a atualização falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica a regra de automação. |
| `AccountID` | `int64` | Identificador da conta à qual a regra de automação pertence. |
| `Name` | `string` | Nome curto exibido no painel para identificar a regra. |
| `Description` | `string` | Texto explicando o que a regra automatiza na operação. |
| `EventName` | `string` | Nome do evento que dispara a avaliação da regra (por exemplo, "conversation_created"). |
| `Conditions` | `[]AutomationRuleCondition` | Lista de condições que precisam ser verdadeiras para a regra disparar. |
| `Actions` | `[]AutomationRuleAction` | Lista de ações executadas automaticamente quando todas as condições da regra são atendidas. |
| `Active` | `bool` | Indica se a regra de automação está ligada e sendo avaliada nos eventos. |
| `CreatedOn` | `Timestamp` | Carimbo de data e hora de criação (em Unix ou ISO) devolvido pelo Chatwoot. |
| `CreatedAt` | `Timestamp` | Data e hora em que a regra foi criada. |
| `UpdatedAt` | `Timestamp` | Data e hora da última modificação feita na regra. |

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
active := false
rule, _, err := client.AutomationRules.Update(ctx, 1, 42, chatwoot.AutomationRuleUpdate{
	Active: &active,
})
if err != nil {
	return err
}
_ = rule
```

