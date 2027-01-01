# Billing (Todoist SDK para Go)

Consulta informações de assinatura e cobrança da conta no Todoist.

### Billing.CancelPlanWithRedirectToStripe

Inicia o cancelamento da assinatura paga da conta e gera o endereço do portal do Stripe para concluir o processo, alterando o plano ativo sem repetição automática em caso de falha.

**Quando usar:** Quando o titular da conta confirma que deseja cancelar o plano pago e precisa ser levado ao portal do Stripe para finalizar o cancelamento.

**Rota da API:** `POST /api/v1/payments/cancel_plan_with_redirect_to_stripe`

```go
func (s *BillingService) CancelPlanWithRedirectToStripe(ctx context.Context, params CancelPlanRequest) (BillingPortalURLResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `params.ReasonFlag` | `string` | Não | Código opcional que classifica a razão principal do cancelamento. |
| `params.ReasonText` | `string` | Não | Resumo curto opcional descrevendo por que a assinatura está sendo encerrada. |
| `params.ReasonDescription` | `string` | Não | Explicação detalhada opcional fornecida pelo usuário sobre o motivo do cancelamento. |
| `params.ReturnURL` | `string` | Não | Endereço para o qual o Stripe deve redirecionar o usuário ao sair do portal. |

**Retorno:** `(BillingPortalURLResponse, *Response, error)`. Endereço de redirecionamento para o portal de cobrança do Stripe, resposta HTTP e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `BillingPortalURL` | `string` | Link temporário para abrir o portal de cobrança do Stripe e finalizar o gerenciamento do plano. |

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
portal, _, err := client.Billing.CancelPlanWithRedirectToStripe(ctx, todoist.CancelPlanRequest{
	ReasonFlag:        "too_expensive",
	ReasonText:        "Redução de custos neste trimestre",
	ReasonDescription: "Vamos pausar o uso avançado até revisar o orçamento.",
	ReturnURL:         "https://app.example.com/conta/assinatura",
})
if err != nil {
	return err
}
fmt.Println(portal.BillingPortalURL)
```

### Billing.GetSubscriptionInfo

Consulta os detalhes da assinatura atual do usuário autenticado, incluindo plano, situação, forma de cobrança, expiração e endereços do portal financeiro.

**Quando usar:** Para exibir o status do plano em um painel de conta ou verificar se há portal de cobrança e opção de migração para cobrança anual.

**Rota da API:** `POST /api/v1/payments/get_subscription_info`

```go
func (s *BillingService) GetSubscriptionInfo(ctx context.Context) (SubscriptionInfo, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |

**Retorno:** `(SubscriptionInfo, *Response, error)`. Dados completos da assinatura atual, saldo de crédito em faturas e preço do plano, junto com a resposta HTTP e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Plan` | `string` | Plano ativo da conta, como free, pro, pro_gifted ou pro_legacy. |
| `Status` | `string` | Situação atual da assinatura, como none, autorenew, canceled, expired, trial ou trial_canceled. |
| `ActivationMethod` | `string` | Origem da ativação do plano, como stripe, appstore, playstore, teams ou manual. |
| `ExpirationDate` | `string` | Data e hora previstas para o término da assinatura atual. |
| `HasBillingPortal` | `bool` | Informa se a conta tem acesso ao portal de cobrança. |
| `BillingPortalURL` | `string` | Link para o portal de gestão de faturas e pagamento, se existir. |
| `HasBillingPortalSwitchToAnnual` | `bool` | Sinaliza se existe link direto para troca ao plano anual. |
| `BillingPortalSwitchToAnnualURL` | `string` | Endereço para migrar a assinatura para o ciclo anual, quando disponível. |
| `HasSwitchLegacyToCurrent` | `bool` | Mostra se a conta pode migrar de um plano legado para o plano atual. |
| `InvoiceCreditBalance` | `map[string]int64` | Saldo de crédito em faturas agrupado por código de moeda ISO 4217 em centavos. |
| `PlanPrice` | `*PlanPrice` | Valor e periodicidade do plano vigente quando informados pela API. |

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
sub, _, err := client.Billing.GetSubscriptionInfo(ctx)
if err != nil {
	return err
}
fmt.Println(sub.Plan, sub.Status)
```

### Billing.ReactivatePlan

Reativa uma assinatura cancelada na conta, retomando as cobranças recorrentes no próximo ciclo sem tentar novamente de forma automática se a chamada falhar.

**Quando usar:** Quando o usuário decide manter o plano pago antes do término do período já quitado e quer restaurar a renovação automática.

**Rota da API:** `POST /api/v1/payments/reactivate_plan`

```go
func (s *BillingService) ReactivatePlan(ctx context.Context) (SubscriptionInfo, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |

**Retorno:** `(SubscriptionInfo, *Response, error)`. Situação atualizada da assinatura após a reativação, resposta HTTP e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Plan` | `string` | Plano ativo da conta, como free, pro, pro_gifted ou pro_legacy. |
| `Status` | `string` | Situação atual da assinatura, como none, autorenew, canceled, expired, trial ou trial_canceled. |
| `ActivationMethod` | `string` | Origem da ativação do plano, como stripe, appstore, playstore, teams ou manual. |
| `ExpirationDate` | `string` | Data e hora previstas para o término da assinatura atual. |
| `HasBillingPortal` | `bool` | Informa se a conta tem acesso ao portal de cobrança. |
| `BillingPortalURL` | `string` | Link para o portal de gestão de faturas e pagamento, se existir. |
| `HasBillingPortalSwitchToAnnual` | `bool` | Sinaliza se existe link direto para troca ao plano anual. |
| `BillingPortalSwitchToAnnualURL` | `string` | Endereço para migrar a assinatura para o ciclo anual, quando disponível. |
| `HasSwitchLegacyToCurrent` | `bool` | Mostra se a conta pode migrar de um plano legado para o plano atual. |
| `InvoiceCreditBalance` | `map[string]int64` | Saldo de crédito em faturas agrupado por código de moeda ISO 4217 em centavos. |
| `PlanPrice` | `*PlanPrice` | Valor e periodicidade do plano vigente quando informados pela API. |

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
sub, _, err := client.Billing.ReactivatePlan(ctx)
if err != nil {
	return err
}
fmt.Println(sub.Plan, sub.Status)
```

### Billing.TopUp

Inicia uma sessão de pagamento no Stripe para recarga de créditos de uso medido na conta ou em um espaço de trabalho, gerando uma cobrança financeira sem repetição automática.

**Quando usar:** Quando o saldo de créditos está baixo e o usuário escolhe um valor de recarga para concluir o pagamento no Stripe.

**Rota da API:** `POST /api/v1/usage_billing/top_up`

```go
func (s *BillingService) TopUp(ctx context.Context, params TopUpRequest) (TopUpResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `params.Amount` | `int64` | Sim | Valor obrigatório da recarga na menor unidade inteira da moeda, como 1000 para US$ 10,00. |
| `params.Currency` | `string` | Sim | Código obrigatório da moeda no padrão ISO 4217, como "usd". |
| `params.ReturnURL` | `string` | Sim | Endereço obrigatório para onde o usuário retorna ao concluir o pagamento no Stripe. |
| `params.WorkspaceID` | `*int64` | Não | Identificador opcional do workspace cujo saldo receberá os créditos. |

**Retorno:** `(TopUpResponse, *Response, error)`. Endereço de checkout e identificador da sessão no Stripe, além da resposta HTTP e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CheckoutURL` | `string` | Endereço da página do Stripe Checkout onde o pagamento deve ser finalizado. |
| `SessionID` | `string` | Identificador da sessão de checkout aberta no Stripe. |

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
wsID := int64(42001)
topUp, _, err := client.Billing.TopUp(ctx, todoist.TopUpRequest{
	Amount:      1000,
	Currency:    "usd",
	ReturnURL:   "https://app.example.com/creditos/sucesso",
	WorkspaceID: &wsID,
})
if err != nil {
	return err
}
fmt.Println(topUp.SessionID, topUp.CheckoutURL)
```

### Billing.UsageHistory

Retorna uma página do histórico de débitos e créditos da cobrança por uso medido, com filtros por produto, tipo de lançamento e espaço de trabalho.

**Quando usar:** Para montar o extrato financeiro de recargas, consumos e ajustes de créditos em uma tela de faturamento.

**Rota da API:** `GET /api/v1/usage_billing/history`

```go
func (s *BillingService) UsageHistory(ctx context.Context, opts UsageBillingHistoryOptions) (UsageBillingHistoryResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.Limit` | `int` | Não | Máximo de itens desejados por página, entre 1 e 200; quando zero, usa o padrão de 50. |
| `opts.Cursor` | `string` | Não | Token opaco recebido no campo NextCursor da página anterior para buscar o próximo lote. |
| `opts.Product` | `string` | Não | Identificador do produto cujo histórico de consumo será consultado. |
| `opts.Types` | `string` | Não | Filtro por tipos de movimentação desejados na listagem. |
| `opts.WorkspaceID` | `*int64` | Não | Workspace opcional ao qual a consulta de histórico será restrita. |

**Retorno:** `(UsageBillingHistoryResponse, *Response, error)`. Moeda, lançamentos da página, indicador de mais registros e cursor para continuar a navegação, além da resposta HTTP e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Currency` | `string` | Código ISO 4217 da moeda usada em todos os valores desta página. |
| `Entries` | `[]UsageHistoryEntry` | Lançamentos de crédito, débito ou ajuste incluídos na página atual. |
| `HasMore` | `bool` | Sinaliza se ainda existem registros em páginas seguintes. |
| `NextCursor` | `string` | Cursor opaco usado para buscar a próxima página do histórico. |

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
wsID := int64(42001)
hist, _, err := client.Billing.UsageHistory(ctx, todoist.UsageBillingHistoryOptions{
	ListOptions: todoist.ListOptions{Limit: 20},
	Product:     "ai_assistant",
	Types:       "usage,top_up",
	WorkspaceID: &wsID,
})
if err != nil {
	return err
}
fmt.Println(hist.Currency, len(hist.Entries), hist.HasMore)
```

### Billing.UsageState

Consulta o saldo atual de créditos de uso medido, alertas de saldo baixo, valores mínimos de recarga e se o consumo está liberado ou bloqueado.

**Quando usar:** Antes de disparar operações que consomem créditos ou para avisar o usuário quando o saldo estiver perto do fim.

**Rota da API:** `GET /api/v1/usage_billing/state`

```go
func (s *BillingService) UsageState(ctx context.Context, opts UsageBillingStateOptions) (CreditStateResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.Product` | `string` | Não | Identificador do produto cuja situação de cobrança será consultada. |
| `opts.WorkspaceID` | `*int64` | Não | Workspace opcional para consultar o saldo de uma equipe específica. |

**Retorno:** `(CreditStateResponse, *Response, error)`. Saldo disponível e liquidado, bandeiras de saldo baixo ou esgotado, sugestões de recarga e situação de liberação de uso, mais a resposta HTTP e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Currency` | `string` | Código ISO da moeda usada na cobrança da conta. |
| `AvailableAmount` | `*int64` | Saldo disponível em microdólares, ou nulo quando não aplicável. |
| `AvailableUnits` | `*int64` | Quantidade de unidades de uso ainda disponíveis, ou nulo quando não aplicável. |
| `SettledAmount` | `*int64` | Saldo já liquidado em microdólares, ou nulo quando não aplicável. |
| `SettledUnits` | `*int64` | Unidades de uso correspondentes ao saldo liquidado, ou nulo quando não aplicável. |
| `Depleted` | `bool` | Indica se o saldo disponível foi completamente esgotado. |
| `LowBalance` | `bool` | Indica se o saldo disponível atingiu ou ficou abaixo do limite de alerta. |
| `IsSettledLowBalance` | `bool` | Informa se o saldo já liquidado atingiu ou ficou abaixo do patamar mínimo. |
| `MinTopUpAmount` | `int64` | Menor valor aceito para uma recarga, expresso na menor unidade inteira da moeda. |
| `TopUpPresets` | `[]int64` | Lista de valores sugeridos para recarga rápida na menor unidade inteira da moeda. |
| `UsageAllowed` | `bool` | Informa se o consumo medido está liberado no momento. |
| `UsageBlockReason` | `string` | Motivo pelo qual o consumo está suspenso quando o uso não é permitido. |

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
wsID := int64(42001)
state, _, err := client.Billing.UsageState(ctx, todoist.UsageBillingStateOptions{
	Product:     "ai_assistant",
	WorkspaceID: &wsID,
})
if err != nil {
	return err
}
fmt.Println(state.Currency, state.UsageAllowed, state.LowBalance)
```

### Billing.UsageSummary

Retorna os totais consolidados de consumo e valores cobrados no uso medido, com opção de agrupar o resumo por automação ou por usuário.

**Quando usar:** Para acompanhar quanto cada automação ou membro da equipe gastou em créditos dentro de um intervalo de datas.

**Rota da API:** `GET /api/v1/usage_billing/usage_summary`

```go
func (s *BillingService) UsageSummary(ctx context.Context, opts UsageSummaryOptions) (UsageSummaryResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.Product` | `string` | Não | Identificador do produto cujo consumo será consolidado. |
| `opts.Category` | `string` | Não | Filtro opcional por categoria específica de consumo. |
| `opts.Since` | `string` | Não | Data e hora inicial inclusiva do período consultado. |
| `opts.Until` | `string` | Não | Data e hora final inclusiva do período consultado. |
| `opts.GroupBy` | `string` | Não | Forma de agrupamento das linhas de resumo, aceitando "automation" ou "user". |
| `opts.WorkspaceID` | `*int64` | Não | Workspace opcional para restringir o resumo a uma equipe. |

**Retorno:** `(UsageSummaryResponse, *Response, error)`. Moeda, total cobrado, unidades consumidas, quantidade de execuções e detalhamento por grupo quando solicitado, junto com a resposta HTTP e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Currency` | `string` | Código ISO 4217 da moeda aplicada aos valores. |
| `ChargedAmount` | `int64` | Soma total cobrada no período em microdólares inteiros. |
| `ChargedUnits` | `int64` | Total geral de unidades de consumo tarifadas. |
| `UsageCount` | `int64` | Número total de execuções contabilizadas no período. |
| `Groups` | `[]UsageGroupSummary` | Detalhamento por automação ou por usuário quando um agrupamento é solicitado. |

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
wsID := int64(42001)
summary, _, err := client.Billing.UsageSummary(ctx, todoist.UsageSummaryOptions{
	Product:     "ai_assistant",
	Since:       "2026-01-01T00:00:00Z",
	Until:       "2026-01-31T23:59:59Z",
	GroupBy:     "user",
	WorkspaceID: &wsID,
})
if err != nil {
	return err
}
fmt.Println(summary.Currency, summary.UsageCount, len(summary.Groups))
```

